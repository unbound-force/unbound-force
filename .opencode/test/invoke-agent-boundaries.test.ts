import { mkdtemp, rm, symlink, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import type { PluginInput, ToolContext } from "@opencode-ai/plugin"
import { afterAll, describe, expect, it } from "vitest"

import { invokeAgent, type InvokeAgentDependencies } from "../plugins/invoke-agent/index.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"

type Client = PluginInput["client"]
type CreateOptions = Parameters<Client["session"]["create"]>[0]
type PromptOptions = Parameters<Client["session"]["prompt"]>[0]

interface FakeClientOptions {
  readonly promptThrows?: unknown
  readonly createReturnsNoID?: boolean
}

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

function fakeClient(options: FakeClientOptions = {}): Client {
  const session = {
    create: async (request: CreateOptions): Promise<unknown> => {
      void request
      return { data: options.createReturnsNoID === true ? {} : { id: "child-session" }, error: undefined }
    },
    message: async (): Promise<unknown> => {
      return {
        data: {
          info: { id: "m", sessionID: "s", role: "assistant", providerID: "p", modelID: "m", variant: "active" },
          parts: [],
        },
        error: undefined,
      }
    },
    prompt: async (request: PromptOptions): Promise<unknown> => {
      if (options.promptThrows !== undefined) {
        throw options.promptThrows
      }
      void request
      // Non-empty final text: an empty final response is a
      // child_empty_response failure since RD-FR-059, and this suite's
      // success-path test exercises variant provenance, not emptiness.
      return {
        data: {
          info: { role: "assistant", providerID: "p", modelID: "m" },
          parts: [{ id: "t", sessionID: "child-session", messageID: "m", type: "text", text: "review output", ignored: false }],
        },
        error: undefined,
      }
    },
    abort: async (): Promise<unknown> => ({ data: true, error: undefined }),
  }
  return { session } as unknown as Client
}

function dependencies(client: Client, timeoutMilliseconds = 1_000): InvokeAgentDependencies {
  return {
    client,
    readText: async (): Promise<string> => JSON.stringify(manifestFixture),
    parseYaml: jsonParser,
    timeoutMilliseconds,
  }
}

function toolContext(): ToolContext {
  return {
    sessionID: "parent-session",
    messageID: "message-parent",
    agent: "build",
    directory: "/workspace",
    worktree: "/workspace",
    abort: new AbortController().signal,
    metadata: () => undefined,
    ask: (() => {
      throw new Error("permission prompts are not used")
    }) as ToolContext["ask"],
  }
}

describe("invoke_agent error boundaries", () => {
  it.each([0, -1, 1_800_001, Number.NaN])("rejects an invalid injected timeout %s", async (timeout) => {
    const result = await invokeAgent(
      { agent: "divisor-guard", prompt: "Review.", model: "provider/model" },
      toolContext(),
      dependencies(fakeClient(), timeout),
    )
    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("invalid_invocation")
    expect(result.error?.retryable).toBe(false)
  })

  it("sanitizes a non-string thrown invocation failure into a bounded message", async () => {
    const circular: Record<string, unknown> = {}
    circular.self = circular
    const result = await invokeAgent(
      { agent: "divisor-guard", prompt: "Review.", model: "provider/model" },
      toolContext(),
      dependencies(fakeClient({ promptThrows: circular })),
    )
    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("invocation_failed")
    expect(result.error?.message).toBe("unknown invocation failure")
  })

  it("retains a null requested variant for an explicit model without variant", async () => {
    const result = await invokeAgent(
      { agent: "divisor-guard", prompt: "Review.", model: "p/m" },
      toolContext(),
      dependencies(fakeClient()),
    )
    expect(result.status).toBe("success")
    expect(result.provenance.requested_variant).toBeNull()
  })

  it("fails child creation when the client reports no child id", async () => {
    const result = await invokeAgent(
      { agent: "divisor-guard", prompt: "Review.", model: "provider/model" },
      toolContext(),
      dependencies(fakeClient({ createReturnsNoID: true })),
    )
    expect(result.status).toBe("failed")
    expect(result.error?.code).toBe("child_create_failed")
  })
})

const tempDirs: string[] = []
async function trackedMkdtemp(): Promise<string> {
  const dir = await mkdtemp(join(tmpdir(), "invoke-agent-"))
  tempDirs.push(dir)
  return dir
}

afterAll(async () => {
  await Promise.all(tempDirs.map((dir) => rm(dir, { recursive: true, force: true })))
})

describe("readProjectFile prompt confinement", () => {
  it("reads a file inside the project root", async () => {
    const dir = await trackedMkdtemp()
    await writeFile(join(dir, "ok.txt"), "hello")
    const { readProjectFile } = await import("../plugins/invoke-agent/index.js")
    expect(await readProjectFile(dir, "ok.txt")).toBe("hello")
  })

  it("rejects a ../ escape", async () => {
    const dir = await trackedMkdtemp()
    const { readProjectFile } = await import("../plugins/invoke-agent/index.js")
    await expect(readProjectFile(dir, "../../etc/passwd")).rejects.toThrow("escapes the project directory")
  })

  it("rejects an absolute path outside the root", async () => {
    const dir = await trackedMkdtemp()
    const { readProjectFile } = await import("../plugins/invoke-agent/index.js")
    await expect(readProjectFile(dir, "/etc/passwd")).rejects.toThrow("escapes the project directory")
  })

  it("rejects a symlink whose target escapes the root", async () => {
    const dir = await trackedMkdtemp()
    await symlink("/etc/passwd", join(dir, "link.txt"))
    const { readProjectFile } = await import("../plugins/invoke-agent/index.js")
    await expect(readProjectFile(dir, "link.txt")).rejects.toThrow("escapes the project directory")
  })
})

describe("readProjectFile size bound and fd confinement", () => {
  it("rejects an oversized in-project promptFile", async () => {
    const dir = await trackedMkdtemp()
    await writeFile(join(dir, "big.txt"), Buffer.alloc(4 * 1024 * 1024 + 1, 65))
    const { readProjectFile } = await import("../plugins/invoke-agent/index.js")
    await expect(readProjectFile(dir, "big.txt")).rejects.toThrow("exceeds 4 MiB")
  })

  it("rejects a non-regular file (directory)", async () => {
    const dir = await trackedMkdtemp()
    const { readProjectFile } = await import("../plugins/invoke-agent/index.js")
    await expect(readProjectFile(dir, ".")).rejects.toThrow()
  })
})
