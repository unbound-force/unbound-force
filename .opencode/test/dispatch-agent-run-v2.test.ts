import type { ToolContext } from "@opencode-ai/plugin"
import { readFile, readdir, rm } from "node:fs/promises"
import { join } from "node:path"
import { describe, expect, it, afterEach } from "vitest"

import {
  dispatchAgentRun,
  executeDispatchRun,
  _getSessionCorrelationMap,
  _getSubmissionStore,
  type DispatchAgentRunDependencies,
  type DispatchAgentRunV2Binding,
} from "../plugins/review-dispatch/index.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"
import matrixFixture from "./fixtures/review-dispatch/matrix.json"
import { UUID_RE, dispatchDir, makeDispatchDirTracker } from "./helpers/aggregate-dispatch-fixtures.js"

// Track dispatch session dirs for cleanup.
const cleanupDirs: string[] = []

afterEach(async () => {
  _getSessionCorrelationMap().clear()
  // Submission-store entries are keyed by child session id; clear them so
  // tests that seed harvested submissions cannot leak into later tests.
  _getSubmissionStore().clear()
  for (const dir of cleanupDirs) {
    try {
      await rm(dir, { recursive: true, force: true })
    } catch {
      // best-effort
    }
  }
  cleanupDirs.length = 0
})

type V2Session = DispatchAgentRunV2Binding["session"]

/** One session-hook registration recorded by the fake session domain. */
interface FakeHookCall {
  readonly name: string
  readonly callback: (input: Record<string, unknown>) => void
  disposed: boolean
}

interface FakeCalls {
  readonly creates: unknown[]
  readonly prompts: unknown[]
  readonly waits: unknown[]
  readonly contexts: unknown[]
  readonly interrupts: unknown[]
  readonly hooks: FakeHookCall[]
}

interface FakeV2Options {
  readonly parentProvider?: string
  readonly parentModel?: string
  readonly parentVariant?: string
  readonly childProvider?: string
  readonly childModel?: string
  readonly childVariant?: string
  readonly childError?: unknown
  readonly childText?: string
  readonly childFinish?: string
  /** When true the child assistant message carries no cost/tokens. */
  readonly childWithoutUsage?: boolean
  /** Extra messages appended after the child assistant message. */
  readonly childExtraMessages?: ReadonlyArray<Record<string, unknown>>
  /** When true, session-hook registration rejects (carriage falls back to the host default). */
  readonly hookRegistrationFails?: boolean
  /** When true, a recorded hook's dispose rejects (disposal is best-effort). */
  readonly hookDisposeFails?: boolean
}

/**
 * Child assistant message echoing the model the executor requested (the
 * matrix fixture's standard profile resolves provider/standard, host-source
 * runs resolve the parent identity) so model-mismatch checks pass; usage is
 * read from cost/tokens per UF-FR-016.
 */
function assistantMessage(options: FakeV2Options = {}, messageID = "message-child"): Record<string, unknown> {
  return {
    id: messageID,
    sessionID: "child-session",
    type: "assistant",
    time: { created: 1, completed: 2 },
    agent: "divisor-guard",
    model: {
      id: options.childModel ?? "standard",
      providerID: options.childProvider ?? "provider",
      variant: options.childVariant,
    },
    content: [{ type: "text", text: options.childText ?? "review output" }],
    finish: options.childFinish ?? "stop",
    ...(options.childWithoutUsage === true ? {} : { cost: 0.001, tokens: { input: 11, output: 7 } }),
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

/**
 * Fake v2 session domain (the invoke-agent-v2 suite's shape): create returns
 * a fixed child id, prompt is non-blocking, wait resolves, and context
 * serves the parent assistant message for the parent session and the child
 * transcript otherwise.
 */
function fakeV2Session(options: FakeV2Options = {}): { readonly session: V2Session; readonly calls: FakeCalls } {
  const calls: FakeCalls = {
    creates: [],
    prompts: [],
    waits: [],
    contexts: [],
    interrupts: [],
    hooks: [],
  }
  const session = {
    create: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.creates.push(input)
      return { id: "child-session" }
    },
    prompt: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.prompts.push(input)
      return { id: "inbox-1" }
    },
    wait: async (input: Record<string, unknown>): Promise<void> => {
      calls.waits.push(input)
    },
    context: async (input: Record<string, unknown>): Promise<ReadonlyArray<Record<string, unknown>>> => {
      calls.contexts.push(input)
      if (input.sessionID === "parent-session") {
        return [parentAssistantMessage(options)]
      }
      const child = assistantMessage(options)
      return [child, ...(options.childExtraMessages ?? [])]
    },
    interrupt: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      calls.interrupts.push(input)
      return {}
    },
    get: async (input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      return { id: String(input.sessionID), parentID: undefined, time: { created: 1 } }
    },
    list: async (_input: Record<string, unknown>): Promise<Record<string, unknown>> => {
      return { data: [], cursor: {} }
    },
    // The context session hook is the temperature transport (UF-FR-019,
    // task 2.5): the fake records registrations the way the real domain
    // applies them, so tests can invoke the handler with a synthetic
    // request and assert what the dispatched provider request carries.
    hook: async (
      name: string,
      callback: (input: Record<string, unknown>) => void,
    ): Promise<{ dispose: () => Promise<void> }> => {
      if (options.hookRegistrationFails === true) {
        throw new Error("hook registration failed")
      }
      const record: FakeHookCall = { name, callback, disposed: false }
      calls.hooks.push(record)
      return {
        dispose: async (): Promise<void> => {
          if (options.hookDisposeFails === true) {
            throw new Error("hook dispose failed")
          }
          record.disposed = true
        },
      }
    },
  }
  return { session: session as unknown as V2Session, calls }
}

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

function makeDeps(
  session: V2Session,
  signal: AbortSignal,
  overrides?: {
    readonly readText?: (path: string) => Promise<string>
    /**
     * Definition text served for the dispatched agent's frontmatter read
     * (`.opencode/agents/divisor-guard.md`); undefined means ENOENT, so
     * runs default to the host temperature exactly like a missing file.
     */
    readonly agentDefinition?: string
  },
): DispatchAgentRunDependencies {
  const readText =
    overrides?.readText ??
    (async (path: string): Promise<string> => {
      if (path === ".uf/review-matrix.yaml") return JSON.stringify(matrixFixture)
      if (path === ".uf/reviewer-capabilities.yaml") return JSON.stringify(manifestFixture)
      if (path === ".uf/review-matrix.override.yaml") {
        const err = new Error("ENOENT") as NodeJS.ErrnoException
        err.code = "ENOENT"
        throw err
      }
      if (path === ".opencode/agents/divisor-guard.md") {
        if (overrides?.agentDefinition === undefined) {
          const err = new Error("ENOENT") as NodeJS.ErrnoException
          err.code = "ENOENT"
          throw err
        }
        return overrides.agentDefinition
      }
      throw new Error(`unexpected read: ${path}`)
    })
  return {
    plannerDependencies: {
      readText,
      parseYaml: jsonParser,
    },
    client: undefined,
    directory: "/workspace",
    v2: { session, signal },
  }
}

function toolContext(abort: AbortSignal): ToolContext {
  return {
    sessionID: "parent-session",
    messageID: "message-parent",
    agent: "build",
    directory: "/workspace",
    worktree: "/workspace",
    abort,
    metadata: () => undefined,
    ask: (() => {
      throw new Error("permission prompts are not used")
    }) as ToolContext["ask"],
  }
}

/** Read and parse the persisted run file for one agent in a dispatch session. */
async function readRunFile(correlationId: string, agent: string): Promise<Record<string, unknown>> {
  const raw = await readFile(join(dispatchDir(correlationId), `run-${agent}.json`), "utf8")
  return JSON.parse(raw) as Record<string, unknown>
}

/** Names of run-*.json files in a dispatch session dir ([] when absent). */
async function listRunFiles(correlationId: string): Promise<string[]> {
  try {
    const entries = await readdir(dispatchDir(correlationId))
    return entries.filter((name) => name.startsWith("run-"))
  } catch {
    // The directory is never created when nothing was persisted for the session.
    return []
  }
}

const trackForCleanup = makeDispatchDirTracker(cleanupDirs)

describe("dispatch_agent_run v2 executor path (UF-FR-016)", () => {
  it("completes a tier-based run through create/prompt/wait/context with usage from the assistant message", async () => {
    const fake = fakeV2Session()
    const controller = new AbortController()
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      makeDeps(fake.session, controller.signal),
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")
    expect(result.text).toBe("review output")
    expect(result.correlation_id).toMatch(UUID_RE)
    expect(result.run_id).toMatch(UUID_RE)
    expect(result.provenance.requested_model).toBe("provider/standard")
    expect(result.provenance.model_mismatch).toBe(false)

    // The v2 fan-out shape (spike R7): non-blocking prompt, wait, context read.
    expect(fake.calls.creates).toHaveLength(1)
    expect(fake.calls.creates[0]).toMatchObject({
      parentID: "parent-session",
      agent: "divisor-guard",
      model: { id: "standard", providerID: "provider", variant: "high" },
      location: { directory: "/workspace" },
    })
    expect(fake.calls.prompts).toHaveLength(1)
    expect(fake.calls.prompts[0]).toMatchObject({
      sessionID: "child-session",
      text: "Review this change.",
      delivery: "queue",
    })
    expect(fake.calls.waits).toHaveLength(1)
    expect(fake.calls.waits[0]).toMatchObject({ sessionID: "child-session" })
    expect(fake.calls.contexts.some((call) => (call as { sessionID: string }).sessionID === "child-session")).toBe(true)

    // Usage/cost come from the assistant message (cost, tokens), and the
    // run file persists the same provenance for consolidate_dispatch.
    expect(result.usage).toEqual({ cost_usd: 0.001, tokens: { input: 11, output: 7 } })
    const runFile = await readRunFile(result.correlation_id, "divisor-guard")
    expect(runFile).toMatchObject({
      correlation_id: result.correlation_id,
      agent: "divisor-guard",
      status: "success",
      provider: "provider",
      model_id: "standard",
      variant: "high",
      usage: { cost_usd: 0.001, tokens: { input: 11, output: 7 } },
      text: "review output",
      read_only: true,
    })
  })

  it("surfaces an interrupted child as finish error / error.type aborted without usage", async () => {
    const fake = fakeV2Session({
      childFinish: "error",
      childError: { type: "aborted", message: "child interrupted" },
      childText: "partial final review text",
      childWithoutUsage: true,
    })
    const controller = new AbortController()
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      makeDeps(fake.session, controller.signal),
    )
    trackForCleanup(result.correlation_id)

    // wait does not throw on an interrupted child (spike R7); the executor
    // must surface the error from the assistant message.
    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_message_error")
    expect(result.error?.retryable).toBe(false)
    expect((result as unknown as { message_error_name?: string }).message_error_name).toBe("aborted")
    expect(result.usage).toBeNull()

    const runFile = await readRunFile(result.correlation_id, "divisor-guard")
    expect(runFile).toMatchObject({
      status: "failed",
      error: { code: "child_message_error", retryable: false },
    })
  })

  it("does not read the synthetic parent message as a second answer", async () => {
    const fake = fakeV2Session({
      childExtraMessages: [
        {
          id: "message-synthetic",
          sessionID: "child-session",
          type: "synthetic",
          time: { created: 3, completed: 4 },
          text: "synthetic completion message that must never become the answer",
        },
      ],
    })
    const controller = new AbortController()
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      makeDeps(fake.session, controller.signal),
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")
    expect(result.text).toBe("review output")
  })

  it("resolves the host model through the v2 session domain for host-source runs", async () => {
    const fake = fakeV2Session({ childProvider: "host-provider", childModel: "host-model" })
    const controller = new AbortController()
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", source: "host" },
      toolContext(controller.signal),
      makeDeps(fake.session, controller.signal),
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")
    expect(result.provenance).toMatchObject({
      requested_model: null,
      resolved_parent_model: "host-provider/host-model",
      model_mismatch: false,
    })
    // The child session carries the parent-resolved model identity.
    expect(fake.calls.creates[0]).toMatchObject({
      model: { id: "host-model", providerID: "host-provider" },
    })
    // Host introspection read the parent transcript through the session domain.
    expect(fake.calls.contexts.some((call) => (call as { sessionID: string }).sessionID === "parent-session")).toBe(true)
  })

  it("inherits the parent model on the v2 advisor fallback when the profile has no model", async () => {
    const emptyProfileMatrix = {
      ...matrixFixture,
      profiles: { ...matrixFixture.profiles, standard: {} },
    }
    const fake = fakeV2Session({ childProvider: "host-provider", childModel: "host-model" })
    const controller = new AbortController()
    const deps = makeDeps(fake.session, controller.signal, {
      readText: async (path: string): Promise<string> => {
        if (path === ".uf/review-matrix.yaml") return JSON.stringify(emptyProfileMatrix)
        if (path === ".uf/reviewer-capabilities.yaml") return JSON.stringify(manifestFixture)
        if (path === ".uf/review-matrix.override.yaml") {
          const err = new Error("ENOENT") as NodeJS.ErrnoException
          err.code = "ENOENT"
          throw err
        }
        throw new Error(`unexpected read: ${path}`)
      },
    })
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard", source: "advisor" },
      toolContext(controller.signal),
      deps,
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")
    expect(result.provenance).toMatchObject({
      requested_model: null,
      resolved_parent_model: "host-provider/host-model",
      resolved_parent_variant: null,
    })
  })

  it("fails closed with no run file when neither a client nor a v2 binding is present", async () => {
    const controller = new AbortController()
    const deps: DispatchAgentRunDependencies = {
      plannerDependencies: {
        readText: async (_path: string): Promise<string> => {
          throw new Error("policies must not load when no binding is present")
        },
        parseYaml: jsonParser,
      },
      client: undefined,
      directory: "/workspace",
    }
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      deps,
    )

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("invalid_invocation")
    expect(result.error?.retryable).toBe(false)
    expect(await listRunFiles(result.correlation_id)).toEqual([])
  })

  it("harvests submissions from a v2 child and reclassifies a post-submission abort to success", async () => {
    const fake = fakeV2Session({
      childFinish: "error",
      childError: { type: "aborted", message: "child interrupted after submissions" },
      childText: "partial final review text",
      childWithoutUsage: true,
    })
    const controller = new AbortController()
    const deps = makeDeps(fake.session, controller.signal)
    _getSubmissionStore().set("child-session", {
      findings: [
        {
          severity: "MEDIUM",
          category: "standard",
          description: "Example finding submitted before the session abort.",
          root_cause: "Example root cause for the submitted finding.",
          file: "src/example.ts",
          line: 42,
        },
      ],
      proposals: [],
    })
    const outcome = await executeDispatchRun(
      {
        agent: "divisor-guard",
        promptText: "Review this change.",
        correlationId: "0b7a0a11-5c1e-4f24-9d2f-3b1111111111",
        sequence: 1,
        readOnly: true,
        timeoutMilliseconds: 600_000,
        source: "explicit",
        tier: "standard",
      },
      toolContext(controller.signal),
      deps,
    )
    trackForCleanup(outcome.correlation_id)

    // RD-FR-026: delivered review work is not bricked by the abort.
    expect(outcome.result.status).toBe("failed")
    expect(outcome.runData?.status).toBe("success")
    expect(outcome.runData?.error).toBeNull()
    expect(outcome.runData?.findings).toHaveLength(1)
    expect(outcome.runData?.post_submission_abort).toMatchObject({
      original_status: "failed",
      error_code: "child_message_error",
    })
    // The harvested submission entry is consumed, not left for later runs.
    expect(_getSubmissionStore().has("child-session")).toBe(false)
  })
})

// UF-FR-019 / port design D6 (task 2.5): on the pinned v2 SDK the session
// API carries no generation options on create or prompt, and the host does
// not apply agent temperature natively (039 FR-012 at port time), so the
// dispatch path itself registers the `context` session hook and writes the
// agent definition's declared temperature into the dispatched request's
// options. These tests assert that carriage through the fake session
// domain's recorded hook registrations.
describe("dispatch_agent_run v2 temperature carriage (UF-FR-019, D6)", () => {
  it("carries the declared temperature on the dispatched agent's primary request and disposes the hook when the run ends", async () => {
    const fake = fakeV2Session()
    const controller = new AbortController()
    const deps = makeDeps(fake.session, controller.signal, {
      agentDefinition: "---\ndescription: Guard\ntemperature: 0.4\n---\nBody\n",
    })
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      deps,
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")

    // Exactly one context-hook registration for the child's lifetime, and
    // the registration is disposed once the run ends.
    expect(fake.calls.hooks).toHaveLength(1)
    const hook = fake.calls.hooks[0]
    expect(hook.name).toBe("context")
    expect(hook.disposed).toBe(true)

    // The dispatched provider request carries the declared temperature:
    // the host invokes the registered handler with the request it is about
    // to send. Assignment (not merge) keeps v1 parity — the agent's
    // declared value wins over any pre-existing option.
    const options: Record<string, unknown> = { temperature: 0.9 }
    hook.callback({
      sessionID: "child-session",
      agent: "divisor-guard",
      kind: "primary",
      model: { id: "standard", providerID: "provider", variant: "high" },
      system: [],
      messages: [],
      options,
    })
    expect(options.temperature).toBe(0.4)
  })

  it("leaves other agents' and non-primary requests at host options", async () => {
    const fake = fakeV2Session()
    const controller = new AbortController()
    const deps = makeDeps(fake.session, controller.signal, {
      agentDefinition: "---\ntemperature: 0.4\n---\nBody\n",
    })
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      deps,
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")
    expect(fake.calls.hooks).toHaveLength(1)
    const hook = fake.calls.hooks[0]

    // A different agent's request keeps its own temperature.
    const otherOptions: Record<string, unknown> = { temperature: 0.9 }
    hook.callback({
      sessionID: "child-session",
      agent: "divisor-architect",
      kind: "primary",
      options: otherOptions,
    })
    expect(otherOptions.temperature).toBe(0.9)

    // Title requests (and other non-primary kinds) keep host options.
    const titleOptions: Record<string, unknown> = {}
    hook.callback({
      sessionID: "child-session",
      agent: "divisor-guard",
      kind: "title",
      options: titleOptions,
    })
    expect(titleOptions.temperature).toBeUndefined()
  })

  it("registers no hook and runs at the host default when the agent declares no temperature", async () => {
    const fake = fakeV2Session()
    const controller = new AbortController()
    const deps = makeDeps(fake.session, controller.signal, {
      agentDefinition: "---\ndescription: Guard with no temperature knob\n---\nBody\n",
    })
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      deps,
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")
    expect(result.text).toBe("review output")
    expect(fake.calls.hooks).toHaveLength(0)
    expect(fake.calls.creates).toHaveLength(1)
  })

  it("keeps the dispatch succeeding at the host default when hook registration fails", async () => {
    const fake = fakeV2Session({ hookRegistrationFails: true })
    const controller = new AbortController()
    const deps = makeDeps(fake.session, controller.signal, {
      agentDefinition: "---\ntemperature: 0.4\n---\nBody\n",
    })
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      deps,
    )
    trackForCleanup(result.correlation_id)

    // Advisory by design (v1 host semantics): a temperature that cannot be
    // carried never fails a dispatch.
    expect(result.status).toBe("success")
    expect(fake.calls.hooks).toHaveLength(0)
    expect(fake.calls.creates).toHaveLength(1)
  })

  it("swallows a failed hook disposal without masking the run's result", async () => {
    const fake = fakeV2Session({ hookDisposeFails: true })
    const controller = new AbortController()
    const deps = makeDeps(fake.session, controller.signal, {
      agentDefinition: "---\ntemperature: 0.4\n---\nBody\n",
    })
    const result = await dispatchAgentRun(
      { agent: "divisor-guard", prompt: "Review this change.", tier: "standard" },
      toolContext(controller.signal),
      deps,
    )
    trackForCleanup(result.correlation_id)

    expect(result.status).toBe("success")
    expect(fake.calls.hooks).toHaveLength(1)
    // The failed disposal was best-effort: the run's result stands.
    expect(fake.calls.hooks[0].disposed).toBe(false)
  })
})
