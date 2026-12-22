import { describe, expect, it } from "vitest"

import InvokeAgentPlugin, { invokeAgent, type InvokeAgentDependencies } from "../plugins/invoke-agent/index.js"
import { executeAgentSessionV2, v2MessageToMessageLike } from "../lib/agent-executor-v2.js"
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
      if (options.messages !== undefined) {
        return options.messages
      }
      const host = parentAssistantMessage(options)
      const child = assistantMessage(options)
      return input.sessionID === "parent-session" ? [host] : [child]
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

  it("reports child message errors with the message name preserved", async () => {
    const fake = fakeV2Session({ childError: { name: "MessageAbortedError", message: "interrupted" } })
    const result = await invokeAgent(explicitInput(), hostContext(), dependencies(fake.session))

    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_message_error")
    expect(result.error?.retryable).toBe(false)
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
        idleTimeoutMilliseconds: 60,
        idlePollMilliseconds: 15,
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
    expect(fake.calls.interrupts.length).toBeGreaterThan(0)
  })

  it("aborts a storming child at the compaction-storm threshold", async () => {
    const storm = stormMessages()
    const fake = fakeV2Session({ hangWait: true, messages: storm })
    const result = await executeAgentSessionV2(
      {
        session: fake.session,
        sessionID: "parent-session",
        directory: "/workspace",
        parentAbort: new AbortController().signal,
        timeoutMilliseconds: 10_000,
        idleTimeoutMilliseconds: 500,
        idlePollMilliseconds: 15,
        stormThreshold: 2,
      },
      "divisor-guard",
      "prompt",
      MODEL,
      undefined,
      true,
      provenance(),
    )
    expect(result.error?.code).toBe("context_thrash")
    expect(result.timeout?.kind).toBe("storm")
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
