/**
 * OpenCode v2 executor for Divisor plugin runs (#714, Workstream 1).
 *
 * The v1 path (agent-executor.ts + delegation-budget.ts against the
 * v1 plugin client) stays byte-identical. This module implements the
 * same contract on the v2 plugin API:
 *
 * - child session create: `ctx.session.create({ parentID, title, agent,
 *   model: { id, providerID, variant }, location })` — agent and model
 *   are session properties in v2, not prompt body fields
 * - blocking prompt: `session.prompt` admits an inbox item and does
 *   not block, so the run waits with `session.wait` and reads the
 *   transcript with `session.context`
 * - usage/cost: read directly from the assistant message
 *   (`cost`, `tokens`) — no step-finish part walk
 * - abort: `session.interrupt({ sessionID, resume: false })`
 *   (the v2 API has no `continue` flag; the closed-session form is
 *   `resume: false`)
 * - probes/ancestry: served through a structural adapter mirroring the
 *   v1 `{ data?: … }` envelope, so delegation-budget.ts runs unchanged
 *
 * The v2 client methods accept `{ signal }` as the second argument;
 * every call below threads the linked abort so a timeout or parent
 * cancel rejects the in-flight request instead of leaking the child
 * run.
 */

import type { Plugin as V2Plugin } from "@opencode/plugin"

import {
  ACTIVE_WINDOW_MS,
  DEFAULT_IDLE_POLL_MS,
  type SyntheticTextKind,
  clampToBudget,
  classifySyntheticText,
  idleDeferralExpired,
  probeSubtreeActivity,
  registerDeadline,
  registeredProbeCounters,
  resolveInheritedDeadline,
  selectRunningTool,
  unregisterDeadline,
  unregisterProbeState,
  type RunningToolPart,
  type ProbeClient,
} from "./delegation-budget.js"
import { normalizeStormThreshold } from "./model-matrix.js"
import {
  CLEANUP_ABORT_TIMEOUT_MS,
  errorText,
  failedResult,
  reportedModel,
  StructuralHostModelError,
  type InvocationProvenance,
  type InvocationUsage,
  type InvokeAgentResult,
  type ModelIdentity,
  type TimeoutDetails,
  type TimeoutKind,
} from "./agent-executor.js"

// ── Types ───────────────────────────────────────────────────

export type V2SessionDomain = V2Plugin.Context["session"]
export type V2SessionMessageInfo = Awaited<ReturnType<V2SessionDomain["context"]>>[number]

export interface V2ExecutorDependencies {
  readonly session: V2SessionDomain
  readonly sessionID: string
  readonly directory: string
  readonly parentAbort: AbortSignal
  readonly timeoutMilliseconds: number
  readonly idleTimeoutMilliseconds?: number
  readonly idlePollMilliseconds?: number
  readonly stormThreshold?: number
  readonly checkpointStep?: string
  readonly deferWallClockWhileActive?: boolean
  readonly now?: () => number
}

// ── v2 → MessageLike mapping (probe compatibility) ─────────

interface MappedPart {
  readonly id?: unknown
  readonly type: string
  readonly text?: string
  readonly tool?: string
  readonly state?: {
    readonly status?: unknown
    readonly output?: unknown
    readonly title?: unknown
    readonly metadata?: unknown
  }
}

interface MappedMessage {
  readonly info?: {
    readonly id?: unknown
    readonly role?: unknown
    readonly mode?: unknown
    readonly agent?: unknown
    readonly time?: { readonly completed?: unknown }
    readonly error?: unknown
  }
  readonly parts?: readonly MappedPart[]
}

function toolOutputText(content: ReadonlyArray<{ readonly type: string; readonly text?: string }> | undefined): string | undefined {
  if (content === undefined) {
    return undefined
  }
  const text = content
    .filter((part) => part.type === "text" && typeof part.text === "string")
    .map((part) => part.text as string)
    .join("\n")
  return text.length > 0 ? text : undefined
}

/** Map one v2 session message into the structural shape the probe machinery reads. */
export function v2MessageToMessageLike(message: V2SessionMessageInfo): MappedMessage {
  const base = { id: message.id, time: { completed: "time" in message ? (message.time as { completed?: number }).completed : undefined } }
  switch (message.type) {
    case "assistant": {
      const parts = message.content.map((part): MappedPart => {
        if (part.type === "text") {
          return { type: "text", text: part.text }
        }
        if (part.type === "reasoning") {
          return { type: "reasoning", text: part.text }
        }
        const state = part.state
        const metadata = "metadata" in state ? (state as { metadata?: unknown }).metadata : undefined
        return {
          id: part.id,
          type: "tool",
          tool: part.name,
          state: {
            status: state.status,
            output: state.status === "completed" ? toolOutputText(state.content) : undefined,
            title: undefined,
            metadata,
          },
        }
      })
      return {
        info: {
          ...base,
          role: "assistant",
          agent: message.agent,
          time: { completed: message.time.completed },
          error: message.error,
        },
        parts,
      }
    }
    case "compaction":
      return { info: { ...base, role: "assistant", mode: "compaction" }, parts: [] }
    case "user":
      return { info: { ...base, role: "user" }, parts: [{ type: "text", text: message.text }] }
    case "synthetic":
      return {
        info: { ...base, role: "user", agent: "assistant" },
        parts: [{ type: "text", text: message.text }],
      }
    case "system":
      return { info: { ...base, role: "system" }, parts: [] }
    case "shell":
      return { info: { ...base, role: "user" }, parts: [] }
    default:
      return { info: { ...base, role: "assistant" }, parts: [] }
  }
}

/** Structural v1-envelope adapter over the v2 session domain, for the probe machinery. */
export function createV2ProbeClient(session: V2SessionDomain): ProbeClient {
  return {
    session: {
      get: async ({ path }) => {
        const info = await session.get({ sessionID: path.id })
        return { data: { parentID: info.parentID } }
      },
      messages: async ({ path }) => {
        const messages = await session.context({ sessionID: path.id })
        return { data: messages.map(v2MessageToMessageLike) }
      },
      children: async ({ path }) => {
        const response = await session.list({ parentID: path.id, limit: 33 })
        return {
          data: response.data.map((child) => ({ id: child.id, time: { created: child.time.created } })),
        }
      },
    },
  }
}

// ── v2 final-assistant extraction ───────────────────────────

export interface V2AssistantOutcome {
  readonly text: string
  readonly usage: InvocationUsage | null
  readonly model: string | null
  readonly variant: string | undefined
  readonly finishReason: string | null
  readonly error: unknown
}

function assistantPartsText(content: V2SessionMessageInfo & { readonly type: "assistant" }): string {
  return content.content
    .filter(
      (part): part is Extract<typeof part, { readonly type: "text" }> =>
        part.type === "text" && (part as { ignored?: boolean }).ignored !== true,
    )
    .map((part) => part.text)
    .join("\n\n")
    .trim()
}

/** Extract the final assistant turn and its usage from a v2 context read. */
export function extractV2Assistant(messages: ReadonlyArray<V2SessionMessageInfo>): V2AssistantOutcome {
  let assistant: (V2SessionMessageInfo & { readonly type: "assistant" }) | undefined
  for (let index = messages.length - 1; index >= 0; index -= 1) {
    const message = messages[index]
    if (message.type === "assistant") {
      assistant = message as V2SessionMessageInfo & { readonly type: "assistant" }
      break
    }
  }
  if (assistant === undefined) {
    return { text: "", usage: null, model: null, variant: undefined, finishReason: null, error: undefined }
  }
  const model = reportedModel(assistant.model.providerID, assistant.model.id)
  const text = assistantPartsText(assistant)
  const usage: InvocationUsage | null =
    assistant.cost === undefined && assistant.tokens === undefined
      ? null
      : {
          cost_usd: assistant.cost ?? null,
          tokens: assistant.tokens === undefined ? null : { input: assistant.tokens.input, output: assistant.tokens.output },
        }
  return {
    text,
    usage,
    model,
    variant: assistant.model.variant,
    finishReason: typeof assistant.finish === "string" && assistant.finish.length > 0 ? assistant.finish : null,
    error: assistant.error,
  }
}

/**
 * Introspect the host session's current assistant message to resolve
 * the active host model identity and variant (v2 counterpart of
 * resolveHostModel in agent-executor.ts).
 * @throws {StructuralHostModelError} When the current message is not assistant
 *   or the identity cannot be reported.
 */
export async function resolveHostModelV2(
  session: V2SessionDomain,
  sessionID: string,
  messageID: string,
): Promise<{ readonly identity: ModelIdentity; readonly variant: string | undefined }> {
  const messages = await session.context({ sessionID })
  const message = messages.find((candidate) => candidate.id === messageID)
  if (message === undefined || message.type !== "assistant") {
    throw new StructuralHostModelError(
      "current message is not an assistant message",
      "re-invoke the command so host introspection reads the current assistant turn",
    )
  }
  const assistant = message as V2SessionMessageInfo & { readonly type: "assistant" }
  const combined = reportedModel(assistant.model.providerID, assistant.model.id)
  if (combined === null || combined.length > 256) {
    throw new StructuralHostModelError(
      "current assistant model identity is unavailable",
      "run the command from a provider that reports the active model identity",
    )
  }
  return {
    identity: { providerID: assistant.model.providerID, modelID: assistant.model.id, combined },
    variant: assistant.model.variant,
  }
}

// ── v2 executor ─────────────────────────────────────────────

function syntheticTextName(kind: SyntheticTextKind): string {
  return kind === "compaction-summary" ? "compaction-summary wrapper" : "synthetic continuation prompt"
}

function stormSessionClause(sessionID: string | null): string {
  return sessionID === null ? "in an unidentified session" : `in session ${sessionID}`
}

/**
 * Executes one child agent session against the v2 session domain.
 * Semantics mirror executeAgentSession (agent-executor.ts); see that
 * function's documentation for the budget, idle-watchdog, and
 * compaction-storm contracts.
 */
export async function executeAgentSessionV2(
  deps: V2ExecutorDependencies,
  agent: string,
  promptText: string,
  model: ModelIdentity,
  variant: string | undefined,
  read_only: boolean,
  provenance: InvocationProvenance,
): Promise<InvokeAgentResult> {
  const now = deps.now ?? Date.now
  const startedAt = now()
  const idleMilliseconds = deps.idleTimeoutMilliseconds
  const deferWallClock = deps.deferWallClockWhileActive === true
  const stormThreshold = normalizeStormThreshold(deps.stormThreshold)
  let stormCompactions = 0
  let stormSessionID: string | null = null

  const probeClient = createV2ProbeClient(deps.session)
  const inheritedDeadline = await resolveInheritedDeadline(
    probeClient,
    deps.sessionID,
    deps.directory,
    deps.parentAbort,
  )
  const budget = clampToBudget(deps.timeoutMilliseconds, inheritedDeadline, startedAt)
  const effectiveMilliseconds = budget.effectiveMs

  let lastProgressAt = startedAt
  let lastFingerprintChangeAt = startedAt
  let lastFingerprint: string | null = null
  let probed = false
  let pendingQuestion = false
  let runningTools: readonly RunningToolPart[] = []
  const timeoutDetails = (kind: TimeoutKind, stormSession: string | null = null): TimeoutDetails => {
    const at = now()
    return {
      kind,
      effective_ms: effectiveMilliseconds,
      requested_ms: deps.timeoutMilliseconds,
      budget_clamped: budget.clamped,
      idle_timeout_ms: idleMilliseconds ?? null,
      elapsed_ms: at - startedAt,
      last_progress_ms_ago: probed ? at - lastProgressAt : null,
      child_active: !probed ? null : kind !== "idle" && at - lastProgressAt <= ACTIVE_WINDOW_MS,
      pending_question: pendingQuestion,
      running_tool: selectRunningTool(runningTools),
      storm_session_id: kind === "storm" ? stormSession : null,
    }
  }

  if (budget.exhausted) {
    return {
      ...failedResult(
        provenance,
        "budget_exhausted",
        `parent delegation budget exhausted (${budget.effectiveMs} ms left after the reserve); ` +
          "return to the caller so it can resume from durable state",
        false,
      ),
      timeout: timeoutDetails("budget"),
    }
  }

  const linkedAbort = new AbortController()
  let abortCause: "cancelled" | "timeout" | "idle" | "storm" | null = null
  let childID: string | null = null
  let cleanupAbort = Promise.resolve()

  const abortChild = (): void => {
    if (childID === null) {
      return
    }
    const id = childID
    cleanupAbort = cleanupAbort.then(async () => {
      const cleanupController = new AbortController()
      const cleanupTimeout = setTimeout(() => cleanupController.abort(), CLEANUP_ABORT_TIMEOUT_MS)
      try {
        // v2 has no `continue` flag on interrupt; `resume: false` closes the session.
        await deps.session.interrupt({ sessionID: id, resume: false }, { signal: cleanupController.signal })
      } catch {
        // Cleanup is best-effort because the primary cancellation result remains authoritative.
      } finally {
        clearTimeout(cleanupTimeout)
      }
    })
  }
  const cancelFromParent = (): void => {
    if (abortCause !== null) {
      return
    }
    abortCause = "cancelled"
    linkedAbort.abort(deps.parentAbort.reason)
    abortChild()
  }
  const onWallClockExpired = (): void => {
    if (deferWallClock && probed && now() - lastProgressAt <= ACTIVE_WINDOW_MS) {
      wallClockTimer = setTimeout(onWallClockExpired, ACTIVE_WINDOW_MS)
      return
    }
    if (abortCause === null) {
      abortCause = "timeout"
    }
    linkedAbort.abort(new Error("invoke_agent run timed out"))
    abortChild()
  }
  let wallClockTimer: ReturnType<typeof setTimeout> | undefined = setTimeout(onWallClockExpired, effectiveMilliseconds)

  let sampling = false
  let settled = false
  const sample = async (): Promise<void> => {
    if (settled || sampling || childID === null || abortCause !== null) {
      return
    }
    sampling = true
    try {
      const activity = await probeSubtreeActivity(probeClient, childID, deps.directory, linkedAbort.signal)
      if (activity === null || settled || abortCause !== null) {
        return
      }
      probed = true
      pendingQuestion = activity.pendingQuestion
      runningTools = activity.runningTools
      if (activity.maxSessionCompactionsSinceProgress >= stormThreshold) {
        stormCompactions = activity.maxSessionCompactionsSinceProgress
        stormSessionID = activity.stormSessionID
        abortCause = "storm"
        linkedAbort.abort(new Error("invoke_agent run hit the compaction-storm threshold"))
        abortChild()
        return
      }
      const at = now()
      if (activity.fingerprint !== lastFingerprint) {
        lastFingerprint = activity.fingerprint
        lastProgressAt = at
        lastFingerprintChangeAt = at
        return
      }
      const deferralExpired = idleDeferralExpired(activity.runningTools, idleMilliseconds, lastFingerprintChangeAt, at)
      if (!deferralExpired) {
        lastProgressAt = at
      }
      if (idleMilliseconds !== undefined && at - lastFingerprintChangeAt >= idleMilliseconds && deferralExpired) {
        abortCause = "idle"
        linkedAbort.abort(new Error("invoke_agent run made no progress"))
        abortChild()
      }
    } finally {
      sampling = false
    }
  }
  const probePoll = setInterval(() => void sample(), deps.idlePollMilliseconds ?? DEFAULT_IDLE_POLL_MS)

  if (deps.parentAbort.aborted) {
    cancelFromParent()
  } else {
    deps.parentAbort.addEventListener("abort", cancelFromParent, { once: true })
  }

  const withChild = (result: InvokeAgentResult): InvokeAgentResult =>
    childID !== null ? { ...result, childSessionID: childID } : result

  try {
    const created = await deps.session.create(
      {
        parentID: deps.sessionID,
        title: `${agent} @ ${model.combined}${variant === undefined ? "" : ` (${variant})`}`,
        agent,
        model: { id: model.modelID, providerID: model.providerID, ...(variant === undefined ? {} : { variant }) },
        location: { directory: deps.directory },
      },
      { signal: linkedAbort.signal },
    )
    childID = created.id
    if (childID === null || typeof childID !== "string") {
      return failedResult(provenance, "child_create_failed", "create child session returned no id", true)
    }
    registerDeadline(childID, startedAt + effectiveMilliseconds, idleMilliseconds)
    if (linkedAbort.signal.aborted) {
      abortChild()
      throw linkedAbort.signal.reason
    }

    await deps.session.prompt(
      { sessionID: childID, text: promptText, delivery: "queue" },
      { signal: linkedAbort.signal },
    )
    if (linkedAbort.signal.aborted) {
      throw linkedAbort.signal.reason
    }

    await deps.session.wait({ sessionID: childID }, { signal: linkedAbort.signal })
    // v2 prompt() admits the inbox item and returns immediately; the
    // child is still running. The idle/storm watchdogs gate on
    // `settled`, so only wait() returning means the run finished.
    settled = true
    const messages = await deps.session.context({ sessionID: childID }, { signal: linkedAbort.signal })

    const assistant = extractV2Assistant(messages)
    const childModel = assistant.model
    const mismatch = childModel !== model.combined
    provenance = { ...provenance, reported_child_model: childModel, model_mismatch: mismatch }
    const text = assistant.text
    const usage = assistant.usage
    const finishReason = assistant.finishReason

    if (assistant.error !== undefined) {
      const structured = assistant.error as { name?: string; message?: string; data?: { isRetryable?: boolean } }
      return withChild({
        ...failedResult(
          provenance,
          "child_message_error",
          errorText(structured.message ?? assistant.error),
          typeof structured.data?.isRetryable === "boolean" ? structured.data.isRetryable : structured.name !== "MessageAbortedError",
          "failed",
          text,
          usage,
        ),
        message_error_name: structured.name ?? "unknown",
      })
    }
    if (text.trim().length === 0) {
      const reasonDetail = finishReason === null ? "" : ` (finish reason: ${finishReason})`
      return withChild(
        failedResult(
          provenance,
          "child_empty_response",
          `child returned no final text${reasonDetail}; model=${childModel ?? model.combined}`,
          true,
          "failed",
          text,
          usage,
        ),
      )
    }
    if (mismatch) {
      return withChild(
        failedResult(
          provenance,
          "model_mismatch",
          `child reported ${childModel ?? "an unavailable model"}; expected ${model.combined}`,
          false,
          "failed",
          text,
          usage,
        ),
      )
    }

    const syntheticKind = classifySyntheticText(text)
    if (syntheticKind !== null) {
      const finalSample = await probeSubtreeActivity(probeClient, childID, deps.directory, linkedAbort.signal)
      const accounting = finalSample ?? registeredProbeCounters(childID)
      const compactions = accounting?.maxSessionCompactionsSinceProgress ?? 0
      const stormSession = accounting?.stormSessionID ?? null
      const preserved = text.slice(0, 2_048)
      const structure = syntheticTextName(syntheticKind)
      if (compactions >= stormThreshold) {
        return withChild({
          ...failedResult(
            provenance,
            "context_thrash",
            `invoke_agent final text structurally matches a ${structure} and the storm threshold was met ` +
              `(${compactions} consecutive compaction events with no substantive progress ` +
              `${stormSessionClause(stormSession)}, storm threshold ${stormThreshold}); reclassified from ` +
              `success so the caller can resume from durable state. Preserved final text: ${preserved}`,
            true,
            "failed",
            "",
            usage,
          ),
          timeout: timeoutDetails("storm", stormSession),
          resume: {
            project_path: deps.directory,
            agent_name: agent,
            pending_checkpoint_step: deps.checkpointStep ?? null,
          },
        })
      }
      return withChild(
        failedResult(
          provenance,
          "synthetic_final_text",
          `invoke_agent final text structurally matches a ${structure}, not a real completion; ` +
            `reclassified from success as retryable. Preserved final text: ${preserved}`,
          true,
          "failed",
          "",
          usage,
        ),
      )
    }

    return withChild({ status: "success", text, usage, error: null, provenance, finish_reason: finishReason })
  } catch (error: unknown) {
    if (abortCause === "timeout") {
      return withChild({
        ...failedResult(provenance, "timeout", "invoke_agent run timed out", true),
        timeout: timeoutDetails("wall_clock"),
      })
    }
    if (abortCause === "idle") {
      return withChild({
        ...failedResult(
          provenance,
          "idle_timeout",
          `invoke_agent run made no progress for ${idleMilliseconds} ms`,
          true,
        ),
        timeout: timeoutDetails("idle"),
      })
    }
    if (abortCause === "storm") {
      return withChild({
        ...failedResult(
          provenance,
          "context_thrash",
          `invoke_agent run recorded ${stormCompactions} consecutive compaction events ` +
            `with no substantive progress ${stormSessionClause(stormSessionID)} ` +
            `(storm threshold ${stormThreshold}); aborting so the caller can resume from durable state`,
          true,
        ),
        timeout: timeoutDetails("storm", stormSessionID),
        resume: {
          project_path: deps.directory,
          agent_name: agent,
          pending_checkpoint_step: deps.checkpointStep ?? null,
        },
      })
    }
    if (abortCause === "cancelled") {
      return withChild(failedResult(provenance, "cancelled", "invoke_agent run was cancelled", false, "cancelled"))
    }
    return withChild(failedResult(provenance, "invocation_failed", errorText(error), true))
  } finally {
    settled = true
    if (wallClockTimer !== undefined) {
      clearTimeout(wallClockTimer)
    }
    clearInterval(probePoll)
    if (childID !== null) {
      unregisterDeadline(childID)
      unregisterProbeState(childID)
    }
    deps.parentAbort.removeEventListener("abort", cancelFromParent)
    await cleanupAbort
  }
}
