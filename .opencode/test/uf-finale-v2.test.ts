import { beforeAll, beforeEach, describe, expect, it, vi } from "vitest"
import { execFileSync } from "node:child_process"
import {
  existsSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs"
import { z } from "zod"

import type { PluginInput } from "@opencode-ai/plugin"
import type { ToolResult } from "../lib/uf-workflow-types.js"
import UfFinalePlugin from "../plugins/uf-finale/index.js"
import {
  createMockSpawn,
  patchBunSpawn,
  type MockSpawnFn,
  type MockSpawnResponses,
} from "./helpers/gh-spawn-mock.js"

// ---------------------------------------------------------------------------
// v2-path seam verification for the uf-finale dual-entry port
// (openspec phase-1-port-uf-finale-to-run-on-opencod, task 3.1)
//
// DE-007 requires three layers of seam tests when a tool surface moves to a
// new host surface. The v1 suite (uf-finale.test.ts) and the golden suite
// (golden-output-shape.test.ts) already pin the v1 adapter; this sibling
// file — a separate file per design D6, since the v1 suite is 3,288 lines —
// drives the v2 path through a fake host context and verifies:
//
//   Layer 1 — registration surface: `setup()` registers the same nine
//   tools, with the same descriptions, through one `tool.transform` call,
//   and each v2 JSON Schema `input` derives from the same zod shape as the
//   v1 adapter's `args` (v1 zod args vs v2 `z.toJSONSchema` input parity).
//
//   Layer 2 — documented output shape: the v2 wrapper is `{content}` where
//   the v1 adapter's is `{output}`; the JSON envelope inside — the
//   `{status: "ok", data}` / `{status: "error", message, retryable, code?}`
//   discriminated union from lib/uf-workflow-types.ts — carries the
//   documented fields of each of the nine uf.finale.md sites.
//
//   Layer 3 — round-trips: with identical fixtures, the v1 and v2 adapters
//   parse to identical envelope semantics, on ok and error paths alike.
//
// The v2 path closes over `defaultGitExec` (execFileSync) and the
// setup-captured `location.directory` (design D1), so this suite mocks
// `execFileSync` as one subprocess router — git responses key on the
// exact argument-array invocation, gh responses on ordered regexes over
// the joined argv — and records every invocation's `cwd` to pin the
// directory-capture seam. gh poll subprocesses fake through the shared
// Bun.spawn harness (gh-spawn-mock), and `vi.mock("node:fs")`; no real
// binary runs. The v1 comparison leg loads the registry through
// `UfFinalePlugin.server()` — the same registration path a v1 host uses —
// so both majors run against the same mocked subprocess surface.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Module-level mocks (hoisted by vitest)
// ---------------------------------------------------------------------------

vi.mock("node:child_process", () => ({
  execFileSync: vi.fn(),
}))

vi.mock("node:fs", async (importOriginal) => {
  const actual = await importOriginal<typeof import("node:fs")>()
  return {
    ...actual,
    existsSync: vi.fn(),
    readFileSync: vi.fn(),
    writeFileSync: vi.fn(),
    mkdtempSync: vi.fn(),
    rmSync: vi.fn(),
  }
})

// ---------------------------------------------------------------------------
// Fake v2 host
// ---------------------------------------------------------------------------

/** The session directory the fake v2 host reports at setup time. */
const WORKSPACE = "/v2-host/uf-finale-workspace"

/** The nine uf-finale tools, sorted (the v1 suite's expected list). */
const UF_FINALE_TOOLS = [
  "uf_finale_base_state",
  "uf_finale_ci_poll",
  "uf_finale_commit_context",
  "uf_finale_create_pr",
  "uf_finale_pr_context",
  "uf_finale_push_state",
  "uf_finale_return_to_main",
  "uf_finale_stage",
  "uf_finale_startup",
]

/** Parsed envelope carried inside both majors' wrappers. */
type Envelope = ToolResult<Record<string, unknown>>

/**
 * Per-call context a v2 host passes each tool's execute (the ToolContext
 * subset the v2 SDK defines): session identity, a real abort signal, and a
 * progress channel. uf-finale's executes read none of it — they consume
 * only their validated input and the setup-captured directory — so the
 * fakes stay minimal and any accidental read surfaces as a failure.
 */
interface V2CallContext {
  readonly sessionID: string
  readonly messageID: string
  readonly id: string
  readonly signal: AbortSignal
  readonly progress: (update: Record<string, unknown>) => Promise<void>
}

/** One tool registration captured by the fake ToolEditor.add. */
interface RegisteredV2Tool {
  readonly name: string
  readonly description: string
  readonly input: Record<string, unknown>
  readonly execute: (
    input: unknown,
    callContext: V2CallContext,
  ) => Promise<{ content: string }>
}

/** Runtime view of one v1-registered tool from `server()`. */
interface V1RegisteredTool {
  readonly description: string
  readonly args?: Record<string, unknown>
  readonly execute: (
    args: Record<string, unknown>,
    ctx: { sessionID: string },
  ) => Promise<{ output: string }>
}

/** State captured by the fake `tool.transform` during one setup. */
interface FakeTransformState {
  readonly registered: RegisteredV2Tool[]
  transformCalls: number
  disposed: boolean
}

function makeFakeTransformState(): FakeTransformState {
  return { registered: [], transformCalls: 0, disposed: false }
}

/**
 * Build a fake v2 plugin Context. uf-finale's setupV2 reads only
 * `location.directory` and `tool.transform`; the remaining domains stay
 * inert so an accidental read fails loudly instead of silently succeeding.
 */
function fakeSetupContext(state: FakeTransformState) {
  return {
    app: { name: "vitest", version: "0.0.0", channel: "test" },
    location: { directory: WORKSPACE },
    options: {},
    session: {},
    tool: {
      transform: async (
        mutate: (editor: { add: (info: RegisteredV2Tool) => void }) => void,
      ): Promise<{ dispose: () => Promise<void> }> => {
        state.transformCalls += 1
        mutate({
          add: (info) => {
            state.registered.push(info)
          },
        })
        return {
          dispose: async () => {
            state.disposed = true
          },
        }
      },
      reload: async () => {},
      list: async () => [],
      hook: () => {
        throw new Error("uf-finale registers no tool hooks")
      },
    },
  }
}

/** Per-call fake context carrying a real abort signal. */
function v2CallContext(): V2CallContext {
  return {
    sessionID: "session-v2",
    messageID: "message-v2",
    id: "call-v2",
    signal: new AbortController().signal,
    progress: async () => {},
  }
}

/** The v2 half of the dual entry: `Plugin.define` spreads id and setup. */
const v2Entry = UfFinalePlugin as unknown as {
  readonly id: string
  readonly setup: (context: unknown) => Promise<() => Promise<void>>
}

// ---------------------------------------------------------------------------
// Fixture plumbing
// ---------------------------------------------------------------------------

/** One recorded subprocess invocation, for the directory-capture pins. */
interface RecordedInvocation {
  readonly command: string
  readonly cwd: string | undefined
}

const gitInvocations: RecordedInvocation[] = []
const ghInvocations: RecordedInvocation[] = []

/** Responses the shared subprocess router serves for git invocations. */
let gitResponses: Readonly<Record<string, string>> = {}

/** Responses the shared subprocess router serves for gh invocations. */
let ghResponses: ReadonlyArray<readonly [RegExp, string]> = []

/**
 * Install the one execFileSync mock both fixture helpers route through.
 * git invocations look up the exact `git <args joined by spaces>` key in
 * `gitResponses`; gh invocations match ordered regexes over the joined
 * argv against `ghResponses`. Unconfigured invocations throw, and every
 * call records its cwd so the round-trips can pin the setup-captured
 * directory (design D1).
 */
function installSubprocessRouter(): void {
  vi.mocked(execFileSync).mockImplementation(((
    command: string,
    args: readonly string[],
    options?: { cwd?: string },
  ) => {
    const key = `${command} ${args.join(" ")}`
    if (command === "git") {
      gitInvocations.push({ command: key, cwd: options?.cwd })
      const output = gitResponses[key]
      if (output === undefined) {
        throw new Error(`unexpected git invocation: ${key}`)
      }
      return output
    }
    if (command === "gh") {
      ghInvocations.push({ command: key, cwd: options?.cwd })
      for (const [pattern, output] of ghResponses) {
        if (pattern.test(key)) return output
      }
      throw new Error(`unexpected gh invocation: ${key}`)
    }
    throw new Error(`unexpected subprocess invocation: ${key}`)
  }) as unknown as typeof execFileSync)
}

/**
 * Configure execFileSync responses keyed by the exact
 * `git <args joined by spaces>` invocation (the surface defaultGitExec
 * drives). Keys absent from the map throw. Every call records its cwd so
 * the round-trips can pin the setup-captured directory (design D1).
 */
function mockGit(responses: Readonly<Record<string, string>>): void {
  gitInvocations.length = 0
  gitResponses = responses
  installSubprocessRouter()
}

/**
 * Configure execFileSync responses for gh invocations as ordered
 * regex-to-output pairs. gh command strings embed unpredictable temp
 * paths (PR body files), so prefix regexes key the responses. Every call
 * records its cwd.
 */
function mockGh(responses: ReadonlyArray<readonly [RegExp, string]>): void {
  ghInvocations.length = 0
  ghResponses = responses
  installSubprocessRouter()
}

/**
 * Configure the mocked readFileSync with files keyed by path suffix; every
 * other read throws ENOENT, which the fail-soft readers treat as absent.
 */
function mockReadFiles(files: Readonly<Record<string, string>>): void {
  vi.mocked(readFileSync).mockImplementation(((path: unknown) => {
    const p = String(path)
    for (const [suffix, content] of Object.entries(files)) {
      if (p.endsWith(suffix)) return content
    }
    throw Object.assign(new Error(`ENOENT: no such file: ${p}`), {
      code: "ENOENT",
    })
  }) as unknown as typeof readFileSync)
}

/**
 * Install a routed Bun.spawn mock for the duration of `run` and restore
 * the original global afterwards (mirrors the v1 suite's helper).
 */
async function withGhSpawn<T>(
  responses: MockSpawnResponses,
  run: (spawn: MockSpawnFn) => Promise<T>,
): Promise<T> {
  const spawn = createMockSpawn(responses)
  const restore = patchBunSpawn(spawn)
  try {
    return await run(spawn)
  } finally {
    restore()
  }
}

// ---------------------------------------------------------------------------
// Registries and execution helpers
// ---------------------------------------------------------------------------

let v1Registry: Record<string, V1RegisteredTool>
let v2Tools: RegisteredV2Tool[]

beforeAll(async () => {
  const fakeInput = {
    directory: WORKSPACE,
    worktree: WORKSPACE,
    client: {} as PluginInput["client"],
  } as PluginInput
  const hooks = await UfFinalePlugin.server(fakeInput)
  v1Registry = ((hooks as { tool?: Record<string, unknown> }).tool ??
    {}) as unknown as Record<string, V1RegisteredTool>

  const state = makeFakeTransformState()
  await v2Entry.setup(fakeSetupContext(state))
  v2Tools = state.registered
})

beforeEach(() => {
  vi.resetAllMocks()
  gitInvocations.length = 0
  ghInvocations.length = 0
  // Fail closed: any subprocess or file read a fixture does not configure
  // surfaces as a loud test failure instead of returning undefined.
  gitResponses = {}
  ghResponses = []
  installSubprocessRouter()
  vi.mocked(readFileSync).mockImplementation((() => {
    throw new Error("unexpected readFileSync call -- configure mockReadFiles first")
  }) as unknown as typeof readFileSync)
  vi.mocked(existsSync).mockReturnValue(false)
})

/** Look up one v2-registered tool by name. */
function v2Tool(name: string): RegisteredV2Tool {
  const tool = v2Tools.find((candidate) => candidate.name === name)
  if (tool === undefined) {
    throw new Error(`v2 tool ${name} is not registered`)
  }
  return tool
}

/** Execute one tool through the v1 adapter (the `server()` registry). */
async function executeV1(
  name: string,
  args: Record<string, unknown>,
): Promise<{ output: string }> {
  const tool = v1Registry[name]
  if (tool === undefined) {
    throw new Error(`v1 tool ${name} is not registered`)
  }
  return tool.execute(args, { sessionID: "session-v1" })
}

/** Execute one tool through the v2 adapter (the `setup()` registration). */
async function executeV2(
  name: string,
  rawInput: Record<string, unknown>,
): Promise<{ content: string }> {
  return v2Tool(name).execute(rawInput, v2CallContext())
}

/** Assert every recorded git and gh invocation ran in WORKSPACE (D1). */
function expectAllInvocationsInWorkspace(): void {
  for (const invocation of [...gitInvocations, ...ghInvocations]) {
    expect(invocation.cwd).toBe(WORKSPACE)
  }
}

/**
 * Execute one tool through both majors with identical fixtures (Layer 3),
 * pin the wrapper difference (Layer 2), and return both parsed envelopes.
 */
async function roundTrip(
  name: string,
  args: Record<string, unknown> = {},
): Promise<{ readonly v1: Envelope; readonly v2: Envelope }> {
  const v1Result = await executeV1(name, args)
  const v2Result = await executeV2(name, args)
  // Layer 2 wrapper golden: each major wraps the same envelope differently.
  expect(Object.keys(v1Result)).toEqual(["output"])
  expect(Object.keys(v2Result)).toEqual(["content"])
  const v1 = JSON.parse(v1Result.output) as Envelope
  const v2 = JSON.parse(v2Result.content) as Envelope
  // Layer 3: identical semantics on both majors.
  expect(v2).toEqual(v1)
  expectAllInvocationsInWorkspace()
  return { v1, v2 }
}

/** Assert the envelope succeeded and return its data payload. */
function expectOk(envelope: Envelope): Record<string, unknown> {
  expect(envelope.status).toBe("ok")
  if (envelope.status !== "ok") {
    throw new Error("tool envelope reported an error")
  }
  return (envelope.data ?? {}) as Record<string, unknown>
}

/** Assert the envelope failed and return its error fields. */
function expectError(
  envelope: Envelope,
): { message: string; retryable: boolean; code?: string } {
  expect(envelope.status).toBe("error")
  if (envelope.status !== "error") {
    throw new Error("tool envelope reported success")
  }
  return envelope
}

/** Shared 40-hex merge-base SHA (the golden suite's constant). */
const MERGE_BASE = "3".repeat(40)

// ---------------------------------------------------------------------------
// Layer 1 — registration surface
// ---------------------------------------------------------------------------

describe("v2 registration surface (DE-007 Layer 1)", () => {
  it("exposes the dual entry: Plugin.define id and setup alongside the v1 server", () => {
    expect(v2Entry.id).toBe("uf-finale")
    expect(typeof v2Entry.setup).toBe("function")
    expect(typeof UfFinalePlugin.server).toBe("function")
  })

  it("registers exactly nine uf_finale tools through one tool.transform call", () => {
    expect(v2Tools.map((tool) => tool.name).sort()).toEqual(UF_FINALE_TOOLS)
  })

  it("registers the same tool names as the v1 server registry", () => {
    expect(v2Tools.map((tool) => tool.name).sort()).toEqual(
      Object.keys(v1Registry).sort(),
    )
  })

  it("carries each v1 adapter's description unchanged", () => {
    for (const tool of v2Tools) {
      expect(tool.description).toBe(v1Registry[tool.name]?.description)
    }
  })

  it("derives every v2 JSON Schema input from the same zod shape as the v1 args", () => {
    for (const tool of v2Tools) {
      const v1Tool = v1Registry[tool.name]
      expect(v1Tool).toBeDefined()
      const rawShape = (v1Tool?.args ?? {}) as unknown as Parameters<
        typeof z.object
      >[0]
      expect(tool.input).toEqual(z.toJSONSchema(z.object(rawShape)))
    }
  })

  it("documents the create_pr input: required title and body, optional targetRepo", () => {
    const input = v2Tool("uf_finale_create_pr").input as {
      type?: string
      properties?: Record<string, { type?: string; description?: string }>
      required?: string[]
    }
    expect(input.type).toBe("object")
    expect(input.required).toEqual(["title", "body"])
    expect(Object.keys(input.properties ?? {}).sort()).toEqual([
      "body",
      "targetRepo",
      "title",
    ])
    expect(input.properties?.title).toMatchObject({
      type: "string",
      description: "PR title",
    })
    expect(input.properties?.body).toMatchObject({
      type: "string",
      description: "PR body content (Markdown)",
    })
    expect(input.properties?.targetRepo).toMatchObject({
      type: "string",
      description: "Optional target repository (owner/repo) for fork PRs",
    })
  })

  it("returns a cleanup that disposes the registration", async () => {
    const state = makeFakeTransformState()
    const cleanup = await v2Entry.setup(fakeSetupContext(state))
    expect(state.disposed).toBe(false)
    await cleanup()
    expect(state.disposed).toBe(true)
  })
})

// ---------------------------------------------------------------------------
// Layers 2 and 3 — documented output shape and round-trips, per tool
// ---------------------------------------------------------------------------

describe("v2 round-trip: uf_finale_startup", () => {
  it("returns the documented startup envelope through both majors", async () => {
    mockGit({
      "git rev-parse --abbrev-ref HEAD": "opsx/golden",
      // defaultGitExec trims output, so an " M " porcelain line would lose
      // its leading space; the untracked "?? " form survives and parses to
      // ".env" (the golden suite's fixture).
      "git status --porcelain": "?? .env\n",
      "git log @{u}..HEAD --oneline": "abc1234 Add the golden tests\n",
    })

    const { v2 } = await roundTrip("uf_finale_startup")
    expect(expectOk(v2)).toMatchObject({
      branch: "opsx/golden",
      isMain: false,
      branchType: "opsx",
      changeName: "golden",
      hasChanges: true,
      secretCandidates: [".env"],
    })
    expect(
      (expectOk(v2).unpushedCommits as Array<{ sha: string; subject: string }>)
        .length,
    ).toBeGreaterThan(0)
  })

  it("round-trips the STARTUP_ERROR envelope when git fails", async () => {
    // No mockGit: the fail-closed default throws on every git invocation.
    const { v2 } = await roundTrip("uf_finale_startup")
    const failure = expectError(v2)
    expect(failure.code).toBe("STARTUP_ERROR")
    expect(failure.retryable).toBe(false)
  })
})

describe("v2 round-trip: uf_finale_stage", () => {
  it("returns the documented stage envelope through both majors", async () => {
    mockGit({
      "git add -- . :(exclude).uf/dewey/learnings": "",
      "git reset -q -- .uf/dewey/learnings": "",
      "git diff --cached --name-only": "a.ts\nb.ts\n",
    })

    const { v2 } = await roundTrip("uf_finale_stage")
    expect(expectOk(v2)).toEqual({ fileCount: 2, files: ["a.ts", "b.ts"] })
  })
})

describe("v2 round-trip: uf_finale_commit_context", () => {
  it("returns the documented commit-context envelope through both majors", async () => {
    mockGit({
      "git diff --cached --stat": " 2 files changed, 10 insertions(+)",
      "git log -5 --oneline": "abc1234 Add the golden tests\n",
    })

    const { v2 } = await roundTrip("uf_finale_commit_context", {
      rawModelId: "provider/golden-model-4-20260101@default",
    })
    expect(expectOk(v2)).toEqual({
      diffStat: "2 files changed, 10 insertions(+)",
      recentLog: "abc1234 Add the golden tests",
      normalizedModel: "golden-model-4",
    })
  })
})

describe("v2 round-trip: uf_finale_base_state", () => {
  it("returns the documented base-state envelope through both majors", async () => {
    mockGit({
      "git remote": "origin\n",
      "git symbolic-ref refs/remotes/origin/HEAD": "refs/remotes/origin/main\n",
      "git fetch origin main": "",
      "git rev-list origin/main..HEAD --count": "2",
      "git rev-list HEAD..origin/main --count": "3",
    })

    const { v2 } = await roundTrip("uf_finale_base_state")
    expect(expectOk(v2)).toEqual({
      remote: "origin",
      baseBranch: "main",
      baseRef: "origin/main",
      aheadBy: 2,
      behindBy: 3,
    })
  })

  it("round-trips the retryable BASE_SYNC_FETCH failure when the fetch fails offline", async () => {
    // remote and HEAD resolve, but the fetch key is absent so the fetch
    // throws inside the core (the v1 suite's offline fixture).
    mockGit({
      "git remote": "origin\n",
      "git symbolic-ref refs/remotes/origin/HEAD": "refs/remotes/origin/main\n",
    })

    const { v2 } = await roundTrip("uf_finale_base_state")
    const failure = expectError(v2)
    expect(failure.code).toBe("BASE_SYNC_FETCH")
    expect(failure.retryable).toBe(true)
  })
})

describe("v2 round-trip: uf_finale_push_state", () => {
  it("returns the documented push-state envelope through both majors", async () => {
    mockGit({
      "git rev-parse --abbrev-ref @{u}": "origin/main",
      "git rev-list @{u}..HEAD --count": "2",
      "git rev-list HEAD..@{u} --count": "1",
    })

    const { v2 } = await roundTrip("uf_finale_push_state")
    expect(expectOk(v2)).toEqual({
      upstreamExists: true,
      diverged: true,
      aheadBy: 2,
      behindBy: 1,
    })
  })
})

describe("v2 round-trip: uf_finale_pr_context", () => {
  it("returns the documented pr-context envelope through both majors", async () => {
    mockGit({
      "git rev-parse --abbrev-ref HEAD": "opsx/golden",
      "git remote get-url --push origin":
        "https://github.com/unbound-force/unbound-force.git",
      "git merge-base HEAD origin/main": MERGE_BASE,
      [`git log --oneline ${MERGE_BASE}..HEAD`]:
        "abc1234 Add the golden tests",
      [`git diff --stat ${MERGE_BASE}..HEAD`]: " 1 file changed",
    })
    mockGh([
      [
        /^gh pr view --json number,url,title$/,
        JSON.stringify({
          number: 42,
          url: "https://github.com/unbound-force/unbound-force/pull/42",
          title: "Golden tests",
        }),
      ],
      [
        /^gh repo view unbound-force\/unbound-force --json isFork,parent$/,
        JSON.stringify({ isFork: false, parent: null }),
      ],
    ])
    mockReadFiles({
      ".github/PULL_REQUEST_TEMPLATE.md": "## Summary\n\n## Changes\n",
      ".openspec.yaml": "change: golden\noriginating_issue: 732\n",
      "unleash-summary/opsx-golden.json": JSON.stringify({
        change_name: "golden",
        tier: "openspec",
      }),
    })

    const { v2 } = await roundTrip("uf_finale_pr_context")
    expect(expectOk(v2)).toEqual({
      existingPr: {
        number: 42,
        url: "https://github.com/unbound-force/unbound-force/pull/42",
        title: "Golden tests",
      },
      isFork: false,
      forkParent: null,
      templateSections: ["Summary", "Changes"],
      commitLog: [{ sha: "abc1234", subject: "Add the golden tests" }],
      diffStat: "1 file changed",
      originatingIssue: 732,
      unleashSummary: { change_name: "golden", tier: "openspec" },
    })
  })
})

describe("v2 round-trip: uf_finale_create_pr", () => {
  it("returns the documented create envelope through both majors and keeps the temp-file lifecycle", async () => {
    vi.mocked(mkdtempSync).mockReturnValue("/tmp/uf-finale-v2-body")
    vi.mocked(writeFileSync).mockImplementation(() => {})
    vi.mocked(rmSync).mockImplementation(() => {})
    mockGh([
      [
        /^gh pr create --title Add golden tests --body-file /,
        "https://github.com/unbound-force/unbound-force/pull/43\n",
      ],
    ])

    const body = "## Summary\n\nGolden output-shape contract tests."
    const { v2 } = await roundTrip("uf_finale_create_pr", {
      title: "Add golden tests",
      body,
    })
    expect(expectOk(v2)).toEqual({
      number: 43,
      url: "https://github.com/unbound-force/unbound-force/pull/43",
    })
    // Lifecycle pins (v1-suite parity): restricted body-file permissions
    // and best-effort temp-directory cleanup run on the v2 path too.
    expect(writeFileSync).toHaveBeenCalledWith(
      "/tmp/uf-finale-v2-body/pr-body.md",
      body,
      { mode: 0o600 },
    )
    expect(rmSync).toHaveBeenCalledWith("/tmp/uf-finale-v2-body", {
      recursive: true,
      force: true,
    })
  })

  it("round-trips the INVALID_TARGET_REPO failure and performs no side effects", async () => {
    const { v2 } = await roundTrip("uf_finale_create_pr", {
      title: "Add golden tests",
      body: "Body",
      targetRepo: "owner/../evil",
    })
    const failure = expectError(v2)
    expect(failure.code).toBe("INVALID_TARGET_REPO")
    expect(failure.retryable).toBe(false)
    // Step 0 validates before any side effects: no temp dir, no gh call.
    expect(mkdtempSync).not.toHaveBeenCalled()
    expect(execFileSync).not.toHaveBeenCalled()
  })
})

describe("v2 round-trip: uf_finale_ci_poll", () => {
  it("returns the documented pass envelope through both majors and pins the gh pr checks invocation", async () => {
    mockGh([
      [
        /^gh pr view 43 --json mergeable,mergeStateStatus$/,
        JSON.stringify({ mergeable: "MERGEABLE", mergeStateStatus: "CLEAN" }),
      ],
    ])

    const { v2 } = await withGhSpawn(
      {
        "pr checks": {
          stdout: JSON.stringify([
            { name: "ci", state: "SUCCESS", bucket: "pass", link: "https://example.com/ci" },
          ]),
          stderr: "",
          exitCode: 0,
        },
      },
      async (spawn) => {
        const { v2: envelope } = await roundTrip("uf_finale_ci_poll", {
          prNumber: 43,
        })
        expect(expectOk(envelope)).toEqual({
          status: "pass",
          failedChecks: [],
          mergeable: true,
          workflowsConfigured: true,
        })
        // FCP-FR-005 / design D1: the argument-array invocation and the
        // verified gh field list, running in the setup-captured directory
        // with a real abort-signal timeout — never the host process cwd.
        expect(spawn).toHaveBeenCalledWith(
          ["gh", "pr", "checks", "43", "--json", "name,state,bucket,link"],
          expect.objectContaining({
            signal: expect.any(AbortSignal),
            cwd: WORKSPACE,
          }),
        )
        return { v2: envelope }
      },
    )
    expect(v2).toBeDefined()
  })

  it("round-trips the INVALID_PR_NUMBER failure through both majors", async () => {
    const { v2 } = await roundTrip("uf_finale_ci_poll", { prNumber: 0 })
    const failure = expectError(v2)
    expect(failure.code).toBe("INVALID_PR_NUMBER")
    expect(failure.retryable).toBe(false)
    // Validation precedes every subprocess: no merge pre-check, no poll.
    expect(execFileSync).not.toHaveBeenCalled()
  })
})

describe("v2 round-trip: uf_finale_return_to_main", () => {
  it("returns the documented return-to-main envelope through both majors", async () => {
    mockGit({
      "git checkout main": "",
      "git pull": "Already up to date.",
    })

    const { v2 } = await roundTrip("uf_finale_return_to_main")
    expect(expectOk(v2)).toEqual({ success: true })
  })
})
