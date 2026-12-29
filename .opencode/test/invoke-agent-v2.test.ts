import { describe, expect, it, vi } from "vitest"

import InvokeAgentPlugin, { invokeAgent, type InvokeAgentDependencies } from "../plugins/invoke-agent/index.js"
import { createV2ProbeClient, executeAgentSessionV2, extractV2Assistant, readV2MessageError, resolveHostModelV2, v2MessageToMessageLike } from "../lib/agent-executor-v2.js"
import { probeSubtreeActivity, registerDeadline, registeredProbeCounters, unregisterDeadline } from "../lib/delegation-budget.js"
import { shapeSyntheticFinalText } from "../lib/agent-executor.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"

type V2Session = InvokeAgentDependencies["v2"] extends infer B
  ? B extends { session: infer S }
    ? S
    : never
  : never

interface FakeCalls {
  readonly creates: unknown[]
  readonly prompts: unknown[]
  readonly waits: unknown[]
  readonly contexts: unknown[]
  readonly interrupts: unknown[]
  readonly gets: unknown[]
  readonly lists: unknown[]
}

interface FakeV2Options {
  readonly contextSeries?: ReadonlyArray<ReadonlyArray<Record<string, unknown>>>
  readonly resolveAfterMs?: number
  readonly parentProvider?: string
  readonly parentModel?: string
  readonly parentVariant?: string
  readonly childProvider?: string
  readonly childModel?: string
  readonly childVariant?: string
  readonly childError?: unknown
  readonly childText?: string
  readonly createError?: unknown
  readonly hangWait?: boolean
  readonly messages?: ReadonlyArray<Record<string, unknown>>
  /** Runs synchronously after each context() resolution, before the executor inspects the messages. */
  readonly afterContext?: () => void
}

function assistantMessage(options: FakeV2Options = {}, messageID = "message-child"): Record<string, unknown> {
  return {
    id: messageID,
    sessionID: "child-session",
    type: "assistant",
    time: { created: 1, completed: 2 },
    agent: "divisor-guard",
    model: {
      id: options.childModel ?? "model",
      providerID: options.childProvider ?? "provider",
      variant: options.childVariant,
    },
    content: [{ type: "text", text: options.childText ?? "review output" }],
    finish: "stop",
    cost: 0.001,
    tokens: { input: 11, output: 7, reasoning: 0, cache: { read: 0, write: 0 } },
    ...(options.childError === undefined ? {} : { error: options.childError }),
  }
}

function parentAssistantMessage(options: FakeV2Options): Record<string, unknown> {
  return {
    id: "message-parent",
    sessionID: "parent-session",
    type: "assistant",
    time: { created: 1, completed: 2 },
    agent: "build",
    model: {
      id: options.parentModel ?? "host-model",
      providerID: options.parentProvider ?? "host-provider",
      variant: options.parentVariant,
    },
    content: [{ type: "text", text: "parent turn" }],
    finish: "stop",
  }
}

function fakeV2Session(options: FakeV2Options = {}): { readonly session: V2Session; readonly calls: FakeCalls } {
  let steps = 0
  const calls: FakeCalls = {
    creates: [],
    prompts: [],
    waits: [],
    contexts: [],
    interrupts: [],
    gets: [],
    lists: [],
  }
  const session = {
    create: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.creates.push(input)
      if (options.createError !== undefined) {
        throw options.createError
      }
      return { id: "child-session" }
    },
    prompt: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.prompts.push(input)
      return { id: "inbox-1" }
    },
    wait: async (input: Record<string, unknown>, requestOptions?: { signal?: AbortSignal }): Promise<void> => {
      calls.waits.push(input)
      if (options.resolveAfterMs !== undefined) {
        await new Promise<void>((resolve) => setTimeout(resolve, options.resolveAfterMs))
        return
      }
      if (options.hangWait === true) {
        await new Promise<void>((_resolve, reject) => {
          requestOptions?.signal?.addEventListener("abort", () => reject(requestOptions.signal?.reason), {
            once: true,
          })
        })
        return
      }
      return
    },
    context: async (input: Record<string, unknown>): Promise<ReadonlyArray<Record<string, unknown>>> => {
      calls.contexts.push(input)
      let resolved: ReadonlyArray<Record<string, unknown>>
      if (options.contextSeries !== undefined) {
        const step = options.contextSeries[Math.min(steps, options.contextSeries.length - 1)]
        steps += 1
        resolved = step
      } else if (options.messages !== undefined) {
        resolved = options.messages
      } else {
        const host = parentAssistantMessage(options)
        const child = assistantMessage(options)
        resolved = input.sessionID === "parent-session" ? [host] : [child]
      }
      options.afterContext?.()
      return resolved
    },
    interrupt: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.interrupts.push(input)
      return {}
    },
    get: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.gets.push(input)
      return { id: String(input.sessionID), parentID: undefined, time: { created: 1 } }
    },
    list: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.lists.push(input)
      return { data: [], cursor: {} }
    },
  }
  return { session: session as unknown as V2Session, calls }
}

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

function dependencies(
  session: V2Session,
  timeoutMilliseconds = 1_000,
  signal = new AbortController().signal,
): InvokeAgentDependencies {
  return {
    client: undefined,
    readText: async (relativePath: string): Promise<string> => {
      if (relativePath !== ".uf/reviewer-capabilities.yaml") {
        throw new Error(`unexpected policy or artifact operation: ${relativePath}`)
      }
      return JSON.stringify(manifestFixture)
    },
    parseYaml: jsonParser,
    timeoutMilliseconds,
    v2: { session, directory: "/workspace", signal },
  }
}

function hostContext(abort: AbortController | AbortSignal = new AbortController()) {
  return {
    sessionID: "parent-session",
    messageID: "message-parent",
    directory: "/workspace",
    abort: abort instanceof AbortController ? abort.signal : abort,
  }
}

function explicitInput(overrides: Readonly<Record<string, unknown>> = {}): Record<string, unknown> {
  return {
    agent: "divisor-guard",
    prompt: "Review this change.",
    model: "provider/model",
    variant: "high",
    ...overrides,
  }
}

describe("invoke_agent v2 execution", () => {
  it("creates a parented child with agent and model, prompts, waits, and reports provenance", async () => {
    const fake = fakeV2Session()
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("success")
    expect(result.text).toBe("review output")
    expect(result.usage).toEqual({ cost_usd: 0.001, tokens: { input: 11, output: 7 } })
    expect(result.provenance).toMatchObject({
      requested_model: "provider/model",
      requested_variant: "high",
      reported_child_model: "provider/model",
      model_mismatch: false,
    })
    expect(fake.calls.creates[0]).toMatchObject({
      parentID: "parent-session",
      agent: "divisor-guard",
      model: { id: "model", providerID: "provider", variant: "high" },
      location: { directory: "/workspace" },
    })
    expect(fake.calls.prompts[0]).toMatchObject({ sessionID: "child-session", text: "Review this change.", delivery: "queue" })
    expect(fake.calls.waits[0]).toMatchObject({ sessionID: "child-session" })
    expect(fake.calls.interrupts).toHaveLength(0)
    expect(result.finish_reason).toBe("stop")
    expect(result.childSessionID).toBe("child-session")
  })

  it("resolves the host model from the v2 context for a host run", async () => {
    const fake = fakeV2Session({ parentProvider: "actual-provider", parentModel: "actual-model", parentVariant: "active" })
    const result = await invokeAgent(
      explicitInput({ model: undefined, variant: undefined }),
      hostContext(),
      dependencies(fake.session),
    )

    expect(result.status).toBe("failed")
    expect(result.provenance).toMatchObject({
      resolved_parent_model: "actual-provider/actual-model",
      resolved_parent_variant: "active",
      reported_child_model: "provider/model",
      model_mismatch: true,
    })
    expect(result.error?.code).toBe("model_mismatch")
  })

  it("fails closed when the host context has no assistant message", async () => {
    const fake = fakeV2Session({
      messages: [{ id: "message-user", type: "user", text: "hi", time: { created: 1 } }],
    })
    const result = await invokeAgent(
      explicitInput({ model: undefined, variant: undefined }),
      hostContext(),
      dependencies(fake.session),
    )

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("host_model_unavailable")
  })

  it("reports a v2-aborted child message error as non-retryable with its type preserved", async () => {
    // Spike R7 shape: an interrupted v2 child ends with finish "error" and
    // error.type "aborted" — the v1 `name`/`data.isRetryable` fields are
    // never sent by v2 (@opencode/schema SessionError.Error).
    const fake = fakeV2Session({ childError: { type: "aborted", message: "interrupted" } })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_message_error")
    expect(result.error?.retryable).toBe(false)
    expect(result.message_error_name).toBe("aborted")
  })

  it("reports a provider child message error as retryable with its type preserved", async () => {
    const fake = fakeV2Session({
      childError: { type: "rate_limited", message: "rate limit exceeded", status: 429, retryAfterMs: 30_000 },
    })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_message_error")
    expect(result.error?.retryable).toBe(true)
    expect(result.message_error_name).toBe("rate_limited")
  })

  it("fails closed on a child message error with an unrecognized shape", async () => {
    const fake = fakeV2Session({ childError: "boom" })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_message_error")
    expect(result.error?.retryable).toBe(true)
    expect(result.message_error_name).toBe("unknown")
  })

  it("narrows malformed child message error fields instead of trusting them", async () => {
    // readV2MessageError must not echo a non-string type or non-number
    // retryAfterMs: a drifted shape degrades to "unknown"/retryable, never
    // to a fabricated identity.
    const fake = fakeV2Session({ childError: { type: 42, message: null, retryAfterMs: "soon" } })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_message_error")
    expect(result.error?.retryable).toBe(true)
    expect(result.message_error_name).toBe("unknown")
  })

  it("reclassifies an aborted child message as the watchdog's cause when the linked abort fired", async () => {
    // Race guard: wait() and context() can both resolve after the linked
    // abort fired (our own interrupt lands in the child as error.type
    // "aborted"); the result must report the abort cause, never
    // child_message_error. The explicit-model run makes exactly one
    // context() call, so the hook fires between the final read and the
    // error classification.
    const controller = new AbortController()
    const fake = fakeV2Session({
      childError: { type: "aborted", message: "interrupted" },
      afterContext: () => controller.abort(new Error("stop")),
    })
    const result = await invokeAgent(
      explicitInput(),
      hostContext(controller),
      dependencies(fake.session, 1_000, controller.signal),
    )

    expect(result.status).toBe("cancelled")
    expect(result.error?.code).toBe("cancelled")
    expect(result.message_error_name).toBeUndefined()
    expect(fake.calls.interrupts[0]).toMatchObject({ sessionID: "child-session", resume: false })
  })

  it("fails closed on an empty final assistant text", async () => {
    const fake = fakeV2Session({ childText: "   " })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_empty_response")
  })

  it("maps a hung wait with an expired wall clock onto a timeout and interrupts the child", async () => {
    const fake = fakeV2Session({ hangWait: true })
    const result = await invokeAgent(
      explicitInput({ timeout: 50 }),
      hostContext(),
      dependencies(fake.session, 1_000),
    )

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("timeout")
    expect(result.childSessionID).toBe("child-session")
    expect(result.timeout?.kind).toBe("wall_clock")
    expect(result.timeout?.budget_clamped).toBe(false)
    expect(result.timeout?.idle_timeout_ms).toBeNull()
    expect(fake.calls.interrupts[0]).toMatchObject({ sessionID: "child-session", resume: false })
  })

  it("maps a parent abort onto cancelled and interrupts the child", async () => {
    const abort = new AbortController()
    const fake = fakeV2Session({ hangWait: true })
    const deps = dependencies(fake.session, 1_000, abort.signal)
    const pending = invokeAgent(explicitInput(), hostContext(abort), deps)
    abort.abort(new Error("stop"))
    const result = await pending
    expect(result.status).toBe("cancelled")
    expect(result.error?.code).toBe("cancelled")
    expect(fake.calls.interrupts[0]).toMatchObject({ sessionID: "child-session", resume: false })
  })

  it("returns invocation_failed when session creation throws", async () => {
    const fake = fakeV2Session({ createError: new Error("boom") })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("invocation_failed")
  })
})

function provenance() {
  return {
    agent: "divisor-guard",
    requested_model: "provider/model",
    requested_variant: null,
    resolved_parent_model: null,
    resolved_parent_variant: null,
    reported_child_model: null,
    model_mismatch: false,
    read_only: true,
  }
}

function compactionMessage(n: number): Record<string, unknown> {
  return { type: "compaction", id: `compaction-${n}`, time: { created: n }, status: "completed", reason: "auto", summary: "s" }
}

function userMarker(n: number): Record<string, unknown> {
  return {
    id: `u${n}`,
    sessionID: "child-session",
    type: "user",
    time: { created: n },
    text: "<system-reminder>\n## Objective\n- keep working\n</system-reminder>",
  }
}

function continuationMessage(n: number): Record<string, unknown> {
  return {
    id: `synthetic-${n}`,
    sessionID: "child-session",
    type: "synthetic",
    time: { created: n },
    text: " continue if you have next steps, or stop and ask for clarification if you are unsure how to proceed.",
  }
}

function stormMessages(): ReadonlyArray<Record<string, unknown>> {
  return [compactionMessage(1), continuationMessage(2), compactionMessage(3)]
}

const MODEL = { providerID: "provider", modelID: "model", combined: "provider/model" }

describe("executeAgentSessionV2 watchdogs", () => {
  it("aborts an idle child after the idle window with no progress", async () => {
    const steady = [compactionMessage(1), continuationMessage(2), compactionMessage(3)]
    const fake = fakeV2Session({ hangWait: true, messages: steady })
    const result = await executeAgentSessionV2(
      {
        session: fake.session,
        sessionID: "parent-session",
        directory: "/workspace",
        parentAbort: new AbortController().signal,
        timeoutMilliseconds: 10_000,
        idleTimeoutMilliseconds: 150,
        idlePollMilliseconds: 25,
      },
      "divisor-guard",
      "prompt",
      MODEL,
      undefined,
      true,
      provenance(),
    )
    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("idle_timeout")
    expect(result.timeout?.kind).toBe("idle")
    expect(result.childSessionID).toBe("child-session")
    expect(fake.calls.interrupts.length).toBeGreaterThan(0)
  })

  it("aborts a storming child at the compaction-storm threshold", async () => {
    vi.useFakeTimers()
    try {
      const series = [
        [compactionMessage(1)],
        [compactionMessage(1), continuationMessage(2)],
        [compactionMessage(1), continuationMessage(2), compactionMessage(3)],
      ]
      const fake = fakeV2Session({ hangWait: true, contextSeries: series })
      const pending = executeAgentSessionV2(
        {
          session: fake.session,
          sessionID: "parent-session",
          directory: "/workspace",
          parentAbort: new AbortController().signal,
          timeoutMilliseconds: 10_000,
          idlePollMilliseconds: 10,
          stormThreshold: 2,
        },
        "divisor-guard",
        "prompt",
        MODEL,
        undefined,
        true,
        provenance(),
      )
      await vi.advanceTimersByTimeAsync(200)
      const result = await pending
      expect(result.error?.code).toBe("context_thrash")
      expect(result.timeout?.kind).toBe("storm")
    } finally {
      vi.useRealTimers()
    }
  })
})

describe("v2MessageToMessageLike robustness", () => {
  it("maps a tool part carrying no state without throwing", () => {
    const mapped = v2MessageToMessageLike({
      id: "m1",
      sessionID: "child-session",
      type: "assistant",
      time: { created: 1, completed: 2 },
      agent: "divisor-guard",
      model: { id: "model", providerID: "provider" },
      content: [{ type: "tool", id: "t1", name: "bash" } as unknown as Record<string, unknown>],
      finish: "stop",
    } as unknown as Parameters<typeof v2MessageToMessageLike>[0])
    expect(mapped.parts?.[0]?.state?.status).toBe("running")
  })
})

describe("invoke_agent dual-entry plugin shape", () => {
  it("exports both the v1 server() entrypoint and the v2 setup handler under one default export", () => {
    expect(InvokeAgentPlugin.id).toBe("invoke-agent")
    expect(typeof (InvokeAgentPlugin as { server?: unknown }).server).toBe("function")
    expect(typeof (InvokeAgentPlugin as { setup?: unknown }).setup).toBe("function")
  })
})


describe("executeAgentSessionV2 failure reclassification", () => {
  it("returns budget_exhausted with the budget timeout kind when a parent deadline is already spent", async () => {
    registerDeadline("parent-session", Date.now() - 1_000, undefined)
    try {
      const fake = fakeV2Session()
      const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))
      expect(result.status).toBe("failed")
      expect(result.error?.code).toBe("budget_exhausted")
      expect(result.timeout?.kind).toBe("budget")
      expect(fake.calls.creates).toHaveLength(0)
    } finally {
      unregisterDeadline("parent-session")
    }
  })

  it("returns child_create_failed when session creation returns no id", async () => {
    const fake = fakeV2Session()
    ;(fake.session as unknown as { create: (input: unknown) => Promise<Record<string, unknown>> }).create = async () => ({})
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))
    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_create_failed")
  })

  it("reclassifies a synthetic continuation-prompt final text as synthetic_final_text", async () => {
    const fake = fakeV2Session({
      childText: "<system-reminder>summary of the compaction</system-reminder>",
    })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))
    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("synthetic_final_text")
    expect(result.error?.retryable).toBe(true)
  })

  it("reclassifies a synthetic final text meeting the storm threshold as context_thrash with a resume envelope", async () => {
    // Seed the child session's probe registry past the storm threshold, then
    // run the shared final-text guard directly: deterministic, no timers.
    const summary = "<system-reminder>\n## Objective\n- keep working\n</system-reminder>"
    const series = [
      [compactionMessage(1)],
      [compactionMessage(1), continuationMessage(2)],
      [compactionMessage(1), continuationMessage(2), compactionMessage(3), continuationMessage(4), userMarker(5)],
    ]
    const fake = fakeV2Session({ contextSeries: series })
    const probeClient = createV2ProbeClient(fake.session)
    const signal = new AbortController().signal
    await probeSubtreeActivity(probeClient, "child-session", "/workspace", signal)
    await probeSubtreeActivity(probeClient, "child-session", "/workspace", signal)
    await probeSubtreeActivity(probeClient, "child-session", "/workspace", signal)

    const accounting = registeredProbeCounters("child-session")
    expect(accounting?.maxSessionCompactionsSinceProgress).toBeGreaterThanOrEqual(3)

    const result = await shapeSyntheticFinalText({
      probeFinal: () => probeSubtreeActivity(probeClient, "child-session", "/workspace", signal),
      childID: "child-session",
      text: summary,
      usage: null,
      provenance: {
        agent: "divisor-guard",
        requested_model: "provider/model",
        requested_variant: null,
        resolved_parent_model: null,
        resolved_parent_variant: null,
        reported_child_model: null,
        model_mismatch: false,
        read_only: true,
      },
      directory: "/workspace",
      agent: "divisor-guard",
      stormThreshold: undefined,
      checkpointStep: undefined,
      timeoutDetails: (kind, storm) => ({
        kind,
        effective_ms: 1,
        requested_ms: 1,
        budget_clamped: false,
        idle_timeout_ms: null,
        elapsed_ms: 0,
        last_progress_ms_ago: null,
        child_active: null,
        pending_question: false,
        running_tool: null,
        storm_session_id: kind === "storm" ? storm ?? null : null,
      }),
      withChild: (r) => ({ ...r, childSessionID: "child-session" }),
    })

    expect(result?.status).toBe("failed")
    expect(result?.error?.code).toBe("context_thrash")
    expect(result?.timeout?.kind).toBe("storm")
    expect(result?.resume).toMatchObject({ project_path: "/workspace", agent_name: "divisor-guard" })
  })
})

describe("v2MessageToMessageLike arms", () => {
  const base = {
    id: "m1",
    sessionID: "child-session",
    time: { created: 1, completed: 2 },
    model: { id: "model", providerID: "provider" },
    agent: "divisor-guard",
    finish: "stop",
  }
  const call = (message: Record<string, unknown>) =>
    v2MessageToMessageLike(message as unknown as Parameters<typeof v2MessageToMessageLike>[0])

  it("projects assistant text and reasoning parts", () => {
    const mapped = call({
      ...base,
      type: "assistant",
      content: [
        { type: "reasoning", text: "thinking" },
        { type: "text", text: "hello" },
      ],
    })
    expect(mapped.parts?.[0]).toMatchObject({ type: "reasoning", text: "thinking" })
    expect(mapped.parts?.[1]).toMatchObject({ type: "text", text: "hello" })
    expect(mapped.info?.role).toBe("assistant")
  })

  it("projects a completed tool part with extracted text output", () => {
    const mapped = call({
      ...base,
      type: "assistant",
      content: [
        {
          type: "tool",
          id: "t1",
          name: "bash",
          state: {
            status: "completed",
            content: [
              { type: "text", text: "line 1" },
              { type: "text", text: "line 2" },
            ],
            metadata: { title: "run" },
          },
        },
      ],
    })
    expect(mapped.parts?.[0]?.tool).toBe("bash")
    expect(mapped.parts?.[0]?.state?.status).toBe("completed")
    expect(mapped.parts?.[0]?.state?.output).toBe("line 1\nline 2")
    expect(mapped.parts?.[0]?.state?.metadata).toEqual({ title: "run" })
  })

  it("projects a shell/error tool part without output", () => {
    const mapped = call({
      ...base,
      type: "assistant",
      content: [
        {
          type: "tool",
          id: "t2",
          name: "edit",
          state: { status: "error", error: { type: "unknown", message: "boom" } },
        },
      ],
    })
    expect(mapped.parts?.[0]?.state?.status).toBe("error")
    expect(mapped.parts?.[0]?.state?.output).toBeUndefined()
  })

  it("projects a compaction message as a compaction marker", () => {
    const mapped = call({ type: "compaction", id: "c1", time: { created: 1 }, status: "completed", reason: "auto", summary: "s" })
    expect(mapped.info?.mode).toBe("compaction")
  })

  it("projects user, synthetic, system and shell messages", () => {
    const user = call({ id: "u1", sessionID: "child-session", type: "user", time: { created: 1 }, text: "hi" })
    expect(user.info?.role).toBe("user")
    expect(user.parts?.[0]?.text).toBe("hi")
    const synthetic = call({ id: "s1", sessionID: "child-session", type: "synthetic", time: { created: 1 }, text: "continue" })
    expect(synthetic.info?.role).toBe("user")
    const system = call({ id: "sys1", sessionID: "child-session", type: "system", time: { created: 1 }, text: "sys" })
    expect(system.info?.role).toBe("system")
    const shell = call({ id: "sh1", sessionID: "child-session", type: "shell", time: { created: 1 } })
    expect(shell.info?.role).toBe("user")
  })

  it("falls back to an empty assistant-shaped message for unknown types", () => {
    const mapped = call({ ...base, type: "idle" })
    expect(mapped.info?.role).toBe("assistant")
    expect(mapped.parts).toEqual([])
  })
})

describe("extractV2Assistant edge arms", () => {
  const base = {
    id: "m1",
    sessionID: "child-session",
    time: { created: 1, completed: 2 },
    agent: "divisor-guard",
    model: { id: "model", providerID: "provider" },
    finish: "stop",
  }
  const callExtract = (messages: ReadonlyArray<Record<string, unknown>>) =>
    extractV2Assistant(messages as unknown as Parameters<typeof extractV2Assistant>[0])

  it("returns null usage when the assistant carries neither cost nor tokens", () => {
    const outcome = callExtract([{ ...base, type: "assistant", content: [{ type: "text", text: "hi" }] }])
    expect(outcome.usage).toBeNull()
  })

  it("maps tokens-absent cost-present assistants to usage with null tokens", () => {
    const outcome = callExtract([{ ...base, type: "assistant", content: [{ type: "text", text: "hi" }], cost: 0.5 }])
    expect(outcome.usage).toEqual({ cost_usd: 0.5, tokens: null })
  })

  it("excludes ignored text parts from the joined text", () => {
    const outcome = callExtract([
      {
        ...base,
        type: "assistant",
        content: [
          { type: "text", text: "shown" },
          { type: "text", text: "hidden", ignored: true },
        ],
      },
    ])
    expect(outcome.text).toBe("shown")
  })

  it("maps a non-string finish to a null finishReason", () => {
    const outcome = callExtract([
      { ...base, type: "assistant", content: [{ type: "text", text: "hi" }], finish: undefined },
    ])
    expect(outcome.finishReason).toBeNull()
  })

  it("resolveHostModelV2 throws StructuralHostModelError when the host identity exceeds 256 chars", async () => {
    const provider = "p".repeat(130)
    const id = "m".repeat(130)
    const fake = fakeV2Session({
      messages: [{ id: "message-parent", type: "assistant", time: { created: 1, completed: 2 }, agent: "build", model: { id, providerID: provider }, content: [], finish: "stop" }],
    })
    await expect(resolveHostModelV2(fake.session, "parent-session", "message-parent")).rejects.toThrow(/identity is unavailable/)
  })

  it("resolveHostModelV2 throws StructuralHostModelError when the current message is not assistant", async () => {
    const fake = fakeV2Session({ messages: [{ id: "u1", type: "user", time: { created: 1 }, text: "hi" }] })
    await expect(resolveHostModelV2(fake.session, "parent-session", "u1")).rejects.toThrow(/assistant/)
  })
})

describe("readV2MessageError", () => {
  it("reads the v2 SessionError shape: type, message, retryAfterMs", () => {
    expect(readV2MessageError({ type: "aborted", message: "interrupted" })).toEqual({
      type: "aborted",
      message: "interrupted",
      retryAfterMs: undefined,
    })
    expect(readV2MessageError({ type: "rate_limited", message: "slow down", status: 429, retryAfterMs: 30_000 })).toEqual({
      type: "rate_limited",
      message: "slow down",
      retryAfterMs: 30_000,
    })
  })

  it("returns an empty shape for non-object errors and drops malformed fields", () => {
    expect(readV2MessageError("boom")).toEqual({})
    expect(readV2MessageError(null)).toEqual({})
    expect(readV2MessageError({ type: 42, message: null, retryAfterMs: "soon" })).toEqual({})
  })
})

describe("createV2ProbeClient", () => {
  function fakeSession() {
    const seen: Array<{ method: string; input: unknown; options?: unknown }> = []
    const session = {
      get: async (input: Record<string, unknown>, opts?: Record<string, unknown>) => {
        seen.push({ method: "get", input, options: opts })
        return { id: "parent-session", parentID: "grandparent", time: { created: 1 } }
      },
      context: async (input: Record<string, unknown>, opts?: Record<string, unknown>) => {
        seen.push({ method: "context", input, options: opts })
        return [
          { id: "m1", type: "user", time: { created: 1 }, text: "a" },
          { id: "m2", type: "assistant", time: { created: 2, completed: 3 }, agent: "x", model: { id: "m", providerID: "p" }, content: [{ type: "text", text: "b" }], finish: "stop" },
          { id: "m3", type: "assistant", time: { created: 4, completed: 5 }, agent: "x", model: { id: "m", providerID: "p" }, content: [{ type: "text", text: "c" }], finish: "stop" },
        ]
      },
      list: async (input: Record<string, unknown>, opts?: Record<string, unknown>) => {
        seen.push({ method: "list", input, options: opts })
        return { data: [{ id: "child-a", time: { created: 11 } }, { id: "child-b", time: { created: 9 } }], cursor: {} }
      },
    }
    return { session, seen }
  }

  it("maps children to id/time.created rows", async () => {
    const { session } = fakeSession()
    const probe = createV2ProbeClient(session as never)
    const result = await probe.session?.children?.({ path: { id: "parent" }, signal: undefined })
    expect(result?.data?.map((child) => child.id)).toEqual(["child-a", "child-b"])
    expect(result?.data?.map((child) => child.time?.created)).toEqual([11, 9])
  })

  it("slices messages to the requested window limit, newest first retained", async () => {
    const { session } = fakeSession()
    const probe = createV2ProbeClient(session as never)
    const narrow = await probe.session?.messages?.({ path: { id: "child-session" }, query: { limit: 2 } })
    expect(narrow?.data?.map((message) => (message as { info?: { id?: string } }).info?.id)).toEqual(["m2", "m3"])
    const wide = await probe.session?.messages?.({ path: { id: "child-session" }, query: { limit: 64 } })
    expect(wide?.data?.length).toBe(3)
    const unlimited = await probe.session?.messages?.({ path: { id: "child-session" } })
    expect(unlimited?.data?.length).toBe(3)
  })

  it("forwards the probe AbortSignal into every v2 call", async () => {
    const { session, seen } = fakeSession()
    const probe = createV2ProbeClient(session as never)
    const controller = new AbortController()
    await probe.session?.get?.({ path: { id: "x" }, signal: controller.signal })
    await probe.session?.messages?.({ path: { id: "x" }, signal: controller.signal })
    await probe.session?.children?.({ path: { id: "x" }, signal: controller.signal })
    for (const entry of seen) {
      expect((entry.options as { signal?: AbortSignal } | undefined)?.signal).toBe(controller.signal)
    }
    expect(seen.map((entry) => entry.method)).toEqual(["get", "context", "list"])
  })

  it("threads window limit and directory are irrelevant to the adapter but limit slices correctly", async () => {
    const { session, seen } = fakeSession()
    const probe = createV2ProbeClient(session as never)
    await probe.session?.messages?.({ path: { id: "child-session" }, query: { directory: "/workspace", limit: 1 } })
    expect(seen[0]?.options).toBeUndefined()
    expect((seen[0]?.input as Record<string, unknown>).sessionID).toBe("child-session")
  })
})
