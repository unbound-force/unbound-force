import type { ToolContext } from "@opencode-ai/plugin"
import { randomUUID } from "node:crypto"
import { mkdir, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { fileURLToPath } from "node:url"
import { afterEach, describe, expect, it } from "vitest"

import samplePayload from "../../schemas/review-dispatch/samples/sample-review-dispatch.json"
import {
  ReviewDispatchPlugin,
  _getSessionCorrelationMap,
  createConsolidateDispatchTool,
  createFinalizationDependencies,
  finalizeReviewDispatch,
  resolveV1RuntimeVersion,
  type ReviewDispatchPayload,
} from "../plugins/review-dispatch/index.js"
import { withBun } from "./helpers/bun-runtime.js"

// ---------------------------------------------------------------------------
// opencode_version (review-dispatch 1.2.0, port-review-dispatch-v1-v2
// UF-FR-017): the persistence seam is the field's sole writer. It resolves
// the OpenCode host version once per registry (the v2 context exposes it
// directly; the v1 entry reads the plugin runtime package the host versions
// in lockstep), stamps it into every persisted payload after `full`, and
// degrades to absent — never a failed publish — when nothing resolved or
// the value fails the field's shape. Consumers ignore the field.
// ---------------------------------------------------------------------------

const COMMIT = "2222222222222222222222222222222222222222"
const V1_MODULE_URL = "file:///worktree/.opencode/node_modules/@opencode-ai/plugin/dist/index.js"

const cleanupDirs: string[] = []

afterEach(async () => {
  _getSessionCorrelationMap().clear()
  await Promise.all(cleanupDirs.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
})

async function scratchRoot(label: string): Promise<string> {
  const root = join(tmpdir(), `uf-opencode-version-${label}-${randomUUID()}`)
  await mkdir(root, { recursive: true })
  cleanupDirs.push(root)
  return root
}

function payloadFixture(): ReviewDispatchPayload {
  return structuredClone(samplePayload) as unknown as ReviewDispatchPayload
}

function provenance() {
  return { branch: "feature/review-fanout", commit: COMMIT, workflow_id: "review-council-pr-42" }
}

async function readEnvelope(
  artifactPath: string,
): Promise<{ readonly schema_version: string; readonly payload: Record<string, unknown> }> {
  return JSON.parse(await readFile(artifactPath, "utf8")) as {
    schema_version: string
    payload: Record<string, unknown>
  }
}

function noopContext(sessionID: string): ToolContext {
  return {
    sessionID,
    messageID: `msg-${sessionID}`,
    agent: "build",
    directory: "/workspace",
    worktree: "/workspace",
    abort: new AbortController().signal,
    metadata: () => undefined,
    ask: (() => {
      throw new Error("not used")
    }) as ToolContext["ask"],
  }
}

describe("the persistence seam", () => {
  it("stamps the host-resolved version after full on finalize", async () => {
    const root = await scratchRoot("finalize")
    const result = await finalizeReviewDispatch(
      { payload: payloadFixture(), provenance: provenance() },
      createFinalizationDependencies(root, "2.6.6"),
    )

    expect(result.status).toBe("success")
    const envelope = await readEnvelope(result.artifact_path!)
    expect(envelope.schema_version).toBe("1.2.0")
    expect(envelope.payload.opencode_version).toBe("2.6.6")
    // Reader-head placement: the field sits in the identity block, right
    // after `full`, so a head-only read still sees the runtime it ran
    // under.
    const keys = Object.keys(envelope.payload)
    expect(keys.indexOf("opencode_version")).toBe(keys.indexOf("full") + 1)
  })

  it("keeps the field absent when no version resolved", async () => {
    const root = await scratchRoot("unresolved")
    const result = await finalizeReviewDispatch(
      { payload: payloadFixture(), provenance: provenance() },
      createFinalizationDependencies(root),
    )

    expect(result.status).toBe("success")
    const envelope = await readEnvelope(result.artifact_path!)
    expect(envelope.payload).not.toHaveProperty("opencode_version")
  })

  it("drops a malformed host version instead of failing the publish", async () => {
    // "v2.6.6" fails the field's leading-digit shape; the publish degrades
    // to absent rather than writing an artifact its own schema rejects.
    const root = await scratchRoot("malformed")
    const result = await finalizeReviewDispatch(
      { payload: payloadFixture(), provenance: provenance() },
      createFinalizationDependencies(root, "v2.6.6"),
    )

    expect(result.status).toBe("success")
    const envelope = await readEnvelope(result.artifact_path!)
    expect(envelope.payload).not.toHaveProperty("opencode_version")
  })

  it("overrides a caller-supplied value with the seam version", async () => {
    const root = await scratchRoot("override")
    const payload = payloadFixture()
    payload.opencode_version = "9.9.9"
    const result = await finalizeReviewDispatch(
      { payload, provenance: provenance() },
      createFinalizationDependencies(root, "2.6.6"),
    )

    expect(result.status).toBe("success")
    const envelope = await readEnvelope(result.artifact_path!)
    expect(envelope.payload.opencode_version).toBe("2.6.6")
  })

  it("drops a caller-supplied value when the seam resolved none", async () => {
    const root = await scratchRoot("caller-only")
    const payload = payloadFixture()
    payload.opencode_version = "9.9.9"
    const result = await finalizeReviewDispatch(
      { payload, provenance: provenance() },
      createFinalizationDependencies(root),
    )

    expect(result.status).toBe("success")
    const envelope = await readEnvelope(result.artifact_path!)
    expect(envelope.payload).not.toHaveProperty("opencode_version")
  })

  it("stamps the version through consolidate_dispatch's shared dependency set", async () => {
    const root = await scratchRoot("consolidate")
    const correlationId = randomUUID()
    const sessionDir = join(tmpdir(), "opencode", `dispatch-${correlationId}`)
    await mkdir(sessionDir, { recursive: true })
    cleanupDirs.push(sessionDir)
    _getSessionCorrelationMap().set("opencode-version-session", correlationId)

    await writeFile(
      join(sessionDir, "session-metadata.json"),
      JSON.stringify(
        {
          command: "review-council",
          mode: "code",
          full: false,
          input_context: {
            kind: "pr",
            pr_number: 686,
            base_ref: "main",
            base_sha: "a".repeat(40),
            head_ref: "feature",
            head_sha: "b".repeat(40),
          },
          change_profile: {
            kind: "diff",
            lines: 100,
            files: 5,
            components: 2,
            security_sensitive: false,
            user_facing: true,
            categories: ["standard"],
            tier: "standard",
          },
          plan: [
            {
              agent: "divisor-guard",
              decision: "include",
              reason_code: "explicit",
              reason: "Explicitly included",
              source: "explicit",
              sequence: 1,
              read_only: true,
              tier: "standard",
              model: "provider/standard",
              variant: null,
              validation_errors: [],
            },
          ],
          coverage: { preflight_verdict: "PASS", checks_total: 5, checks_passed: 5 },
        },
        null,
        2,
      ),
      "utf8",
    )
    await writeFile(
      join(sessionDir, "run-divisor-guard.json"),
      JSON.stringify(
        {
          correlation_id: correlationId,
          run_id: randomUUID(),
          agent: "divisor-guard",
          source: "explicit",
          sequence: 1,
          status: "success",
          started_at: "2026-10-08T10:00:00.000Z",
          finished_at: "2026-10-08T10:01:00.000Z",
          requested_model: "provider/standard",
          provider: "provider",
          model_id: "standard",
          variant: null,
          resolved_parent_model: null,
          resolved_parent_variant: null,
          reported_model: "provider/standard",
          model_mismatch: false,
          usage: { cost_usd: 0.5, tokens: { input: 1000, output: 500 } },
          error: null,
          workflow_verdict: null,
          findings: [],
          proposals: [],
          text: "review output",
          read_only: true,
        },
        null,
        2,
      ),
      "utf8",
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(root, "1.19.0"))
    const compact = JSON.parse(
      (
        await tool.execute(
          { provenance: { branch: "opsx/opencode-version", commit: "b".repeat(40), workflow_id: "uf.review-council" } },
          noopContext("opencode-version-session"),
        )
      ).output,
    ) as { status: string; artifact_path: string | null }

    expect(compact.status).toBe("success")
    const envelope = await readEnvelope(compact.artifact_path!)
    expect(envelope.payload.opencode_version).toBe("1.19.0")
  })
})

describe("resolveV1RuntimeVersion", () => {
  it("reads the version from the resolved plugin package manifest", async () => {
    const version = await resolveV1RuntimeVersion(
      () => V1_MODULE_URL,
      async (path: string) => {
        // dist/index.js resolves one hop up to the package manifest.
        expect(path).toBe(
          fileURLToPath("file:///worktree/.opencode/node_modules/@opencode-ai/plugin/package.json"),
        )
        return JSON.stringify({ name: "@opencode-ai/plugin", version: "1.19.0" })
      },
    )

    expect(version).toBe("1.19.0")
  })

  it("degrades to undefined when the resolver is unavailable", async () => {
    const version = await resolveV1RuntimeVersion(
      () => {
        throw new Error("import.meta.resolve is unavailable")
      },
      async () => "{}",
    )
    expect(version).toBeUndefined()
  })

  it("degrades to undefined when resolution is not a URL", async () => {
    const version = await resolveV1RuntimeVersion(() => "dist/index.js", async () => "{}")
    expect(version).toBeUndefined()
  })

  it("degrades to undefined when the manifest read fails", async () => {
    const version = await resolveV1RuntimeVersion(
      () => V1_MODULE_URL,
      async () => {
        throw new Error("ENOENT")
      },
    )
    expect(version).toBeUndefined()
  })

  it("degrades to undefined when the manifest has no usable version", async () => {
    expect(
      await resolveV1RuntimeVersion(() => V1_MODULE_URL, async () => JSON.stringify({ name: "@opencode-ai/plugin" })),
    ).toBeUndefined()
    expect(await resolveV1RuntimeVersion(() => V1_MODULE_URL, async () => JSON.stringify({ version: 42 }))).toBeUndefined()
    expect(await resolveV1RuntimeVersion(() => V1_MODULE_URL, async () => "not json")).toBeUndefined()
    expect(await resolveV1RuntimeVersion(() => V1_MODULE_URL, async () => JSON.stringify({ version: "" }))).toBeUndefined()
  })

  it("resolves a schema-valid version or undefined under the default bindings", async () => {
    // Runtime-portable: whether this vitest runtime implements
    // import.meta.resolve decides the branch; both are correct because the
    // field is optional and the degrading path is the contract.
    const version = await resolveV1RuntimeVersion()
    if (version !== undefined) {
      expect(version).toMatch(/^[0-9]/)
      expect(version.length).toBeLessThanOrEqual(64)
    }
  })
})

describe("the v2 host binding", () => {
  interface V2Tool {
    readonly name: string
    readonly execute: (rawInput: unknown, callContext: unknown) => Promise<{ readonly content: string }>
  }

  async function registerV2Tools(
    directory: string,
    context: Record<string, unknown>,
  ): Promise<Map<string, V2Tool>> {
    const registered: V2Tool[] = []
    const fakeContext = {
      location: { directory },
      session: {},
      tool: {
        transform: async (mutate: (editor: { add: (info: V2Tool) => void }) => void) => {
          mutate({
            add: (info) => {
              registered.push(info)
            },
          })
          return { dispose: async () => {} }
        },
      },
      ...context,
    }
    const v2Entry = ReviewDispatchPlugin as unknown as {
      readonly setup: (context: unknown) => Promise<() => Promise<void>>
    }
    // Registry construction parses the reviewer manifest through
    // Bun.YAML; the shared shim covers the Node vitest environment.
    const dispose = await withBun(() => v2Entry.setup(fakeContext))
    await dispose()
    return new Map(registered.map((registration) => [registration.name, registration]))
  }

  const callContext = {
    sessionID: "session-v2",
    messageID: "message-v2",
    agent: "general",
    signal: new AbortController().signal,
  }

  it("stamps context.app.version into finalize artifacts", async () => {
    const root = await scratchRoot("v2-app")
    const tools = await registerV2Tools(root, {
      app: { name: "opencode", version: "2.6.6", channel: "stable" },
    })
    const finalize = tools.get("finalize_review_dispatch")
    expect(finalize).toBeDefined()

    const result = JSON.parse(
      (await finalize!.execute({ payload: payloadFixture(), provenance: provenance() }, callContext)).content,
    ) as { status: string; artifact_path: string | null }

    expect(result.status).toBe("success")
    const envelope = await readEnvelope(result.artifact_path!)
    expect(envelope.schema_version).toBe("1.2.0")
    expect(envelope.payload.opencode_version).toBe("2.6.6")
  })

  it("degrades to absent when the v2 context omits app", async () => {
    const root = await scratchRoot("v2-no-app")
    const tools = await registerV2Tools(root, {})
    const finalize = tools.get("finalize_review_dispatch")
    expect(finalize).toBeDefined()

    const result = JSON.parse(
      (await finalize!.execute({ payload: payloadFixture(), provenance: provenance() }, callContext)).content,
    ) as { status: string; artifact_path: string | null }

    expect(result.status).toBe("success")
    const envelope = await readEnvelope(result.artifact_path!)
    expect(envelope.payload).not.toHaveProperty("opencode_version")
  })
})
