import { Buffer } from "node:buffer"
import { execFileSync } from "node:child_process"
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  symlinkSync,
  writeFileSync,
} from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"

import type { PluginInput } from "@opencode-ai/plugin"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { registerDeadline, unregisterDeadline } from "../lib/delegation-budget.js"
import type { PreflightDeclaredDependencies } from "../lib/preflight-declared.js"
import { appendHumanDecisions, readState } from "../lib/progress-state.js"
import {
  defaultGitExec,
  failure,
  HUMAN_DECISION_ID_PATTERN,
  success,
  type ToolFailure,
  type ToolResult,
  type ToolSuccess,
} from "../lib/uf-workflow-types.js"
import UfWorkflowPlugin from "../plugins/uf-workflow/index.js"
import { withBun } from "./helpers/bun-runtime.js"
import {
  CONSERVATIVE_COMMAND_BODY_TOKENS,
  createCheckpointTool,
  createClearProgressTool,
  createGitCommitNoEditTool,
  createGitConflictFilesTool,
  createGitFetchTool,
  createGitMergeAbortTool,
  createGitMergeTool,
  createGitPushForceWithLeaseTool,
  createGitPushTool,
  createGitRebaseAbortTool,
  createGitRebaseTool,
  createGetProgressTool,
  createNormalizeModelNameTool,
  createRelaySpecReviewGateTool,
  createPersistUnleashSummaryTool,
  createPreflightDeclaredChecksTool,
  createProjectContextTool,
  createRecordHumanDecisionTool,
  DELEGATION_BYTES_PER_TOKEN,
  DELEGATION_CACHED_PREFIX_TOKENS,
  estimateDelegationFootprint,
  type FootprintEstimatorDependencies,
  processResultFromExecFile,
  createResolveBaseRefTool,
  type GitExec,
  type GitPushData,
  type ProgressState,
  type ProjectContextData,
  type ResolveBaseRefData,
  resolveKey,
  sanitizeSlug,
  type UnleashSummary,
} from "../plugins/uf-workflow/index.js"

// ---------------------------------------------------------------------------
// Envelope helper tests
// ---------------------------------------------------------------------------

describe("success()", () => {
  it("returns { status: 'ok' } without data", () => {
    const result: ToolSuccess = success()
    expect(result).toStrictEqual({ status: "ok" })
    expect(result.data).toBeUndefined()
  })

  it("includes data when provided", () => {
    const result: ToolSuccess<{ count: number }> = success({ count: 42 })
    expect(result).toStrictEqual({ status: "ok", data: { count: 42 } })
  })

  it("carries typed payload through ToolResult union", () => {
    const result: ToolResult<string> = success("hello")
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toBe("hello")
    }
  })
})

describe("failure()", () => {
  it("returns error envelope with retryable defaulting to false", () => {
    const result: ToolFailure = failure("something went wrong")
    expect(result).toStrictEqual({
      status: "error",
      message: "something went wrong",
      retryable: false,
    })
  })

  it("includes retryable and code when provided", () => {
    const result: ToolFailure = failure("timeout", {
      retryable: true,
      code: "ETIMEOUT",
    })
    expect(result).toStrictEqual({
      status: "error",
      message: "timeout",
      retryable: true,
      code: "ETIMEOUT",
    })
  })

  it("omits code when not provided", () => {
    const result = failure("oops", { retryable: true })
    expect(result.code).toBeUndefined()
    expect(result.retryable).toBe(true)
  })

  it("discriminates via status in ToolResult union", () => {
    const result: ToolResult = failure("bad")
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.message).toBe("bad")
      expect(result.retryable).toBe(false)
    }
  })
})

// ---------------------------------------------------------------------------
// Plugin smoke test
// ---------------------------------------------------------------------------

describe("UfWorkflowPlugin", () => {
  it("exports a PluginModule with id and server", () => {
    expect(UfWorkflowPlugin.id).toBe("uf-workflow")
    expect(typeof UfWorkflowPlugin.server).toBe("function")
  })

  it("server resolves and registers resolve_base_ref tool", async () => {
    const fakeInput = {
      directory: "/tmp/fake",
      client: {} as PluginInput["client"],
    } as PluginInput

    // withBun: the model-matrix selection wiring (model-matrix-delegation
    // task 5.2) constructs a Bun-backed YAML parser at registration, the
    // invoke-agent/review-dispatch server() convention.
    const result = await withBun(() => UfWorkflowPlugin.server(fakeInput))
    expect(result).toBeDefined()
    expect(result.tool).toBeDefined()
    expect(Object.keys(result.tool).sort()).toEqual([
      "checkout_pr_head",
      "checkpoint",
      "clear_progress",
      "create_child_issue",
      "fetch_unresolved_thread_count",
      "file_feedback_issue",
      "find_backstop_candidates",
      "format_unleash_demo",
      "format_unleash_exit",
      "get_progress",
      "git_commit_no_edit",
      "git_conflict_files",
      "git_fetch",
      "git_merge",
      "git_merge_abort",
      "git_push",
      "git_push_force_with_lease",
      "git_rebase",
      "git_rebase_abort",
      "mark_task_complete",
      "normalize_model_name",
      "parse_tasks",
      "post_feedback_replies",
      "post_issue_comment",
      "record_human_decision",
      "relay_spec_review_gate",
      "resolve_accepted_review_threads",
      "resolve_base_ref",
      "resolve_clarification",
      "resolve_review_thread",
      "review_head_root",
      "scan_clarifications",
      "scan_conflict_markers",
      "uf_delegate_command",
      "uf_preflight_declared_checks",
      "uf_unleash_branch_gate",
      "uf_unleash_detect_resume",
      "uf_unleash_resolve_issue",
      "uf_unleash_route_decision",
      "uf_workflow_project_context",
      "write_feedback_triage_artifact",
      "write_unleash_summary",
    ])
  })

  it("registers uf_preflight_declared_checks with the documented mode argument", async () => {
    const fakeInput = {
      directory: "/tmp/fake",
      client: {} as PluginInput["client"],
    } as PluginInput

    const result = await withBun(() => UfWorkflowPlugin.server(fakeInput))

    // DE-007 Layer 1: pre-flight Phase 2b passes the consuming command's
    // execution policy, plus the PR-mode root and base_sha
    // (review-head-preflight design D6).
    const args = result.tool.uf_preflight_declared_checks.args
    expect(Object.keys(args)).toEqual(["mode", "root", "base_sha"])
    const mode = args.mode as unknown as { safeParse: (value: unknown) => { success: boolean } }
    for (const value of ["hard-gate", "ci-aware", "soft-gate"]) {
      expect(mode.safeParse(value).success).toBe(true)
    }
    expect(mode.safeParse("advisory").success).toBe(false)
  })

  it.each([
    // Shapes observed from execFile under Node 24 and Bun 1.4.
    ["success", null, { exitCode: 0, timedOut: false }],
    ["ordinary exit", Object.assign(new Error("Command failed"), { code: 3, killed: false, signal: null }), { exitCode: 3, timedOut: false }],
    ["timeout kill", Object.assign(new Error("Command failed"), { code: null, killed: true, signal: "SIGTERM" }), { exitCode: 124, timedOut: true }],
    [
      "output-limit kill",
      Object.assign(new Error("stdout maxBuffer length exceeded"), { code: "ERR_CHILD_PROCESS_STDIO_MAXBUFFER" }),
      { exitCode: 1, timedOut: false },
    ],
  ] as const)("maps an execFile %s onto a ProcessResult", (_label, error, expected) => {
    const result = processResultFromExecFile(error, "out", "")
    expect({ exitCode: result.exitCode, timedOut: result.timedOut }).toEqual(expected)
    if (_label === "output-limit kill") {
      expect(result.output).toBe("out\n[output limit exceeded: stdout maxBuffer length exceeded]")
    }
  })

  it("reports PREFLIGHT_DECLARED_FAILED when check execution throws", async () => {
    // The catch-all: a rejection from the process layer (not a config
    // error, which maps to INVALID_PREFLIGHT_CONFIG before any check
    // runs) must surface as non-retryable PREFLIGHT_DECLARED_FAILED.
    const deps: PreflightDeclaredDependencies = {
      readText: async () => '{"version":1,"checks":[{"name":"boom","run":"boom.sh"}]}',
      fileExists: () => true,
      isExecutable: () => true,
      parseYaml: (text) => JSON.parse(text),
      pathEnv: "/usr/bin:/bin",
      git: () => {
        throw new Error("git must not run for a check without paths")
      },
      runProcess: async () => {
        throw new Error("spawn EACCES")
      },
      makeTempDir: async () => "/tmp/uf-preflight-declared-test",
      removeDir: async () => {},
    }
    const preflightTool = createPreflightDeclaredChecksTool("/fake/project", deps)
    const result = await (
      preflightTool as {
        execute: (args: { mode: string }, ctx: { sessionID: string }) => Promise<{ output: string }>
      }
    ).execute({ mode: "hard-gate" }, { sessionID: "test-session" })
    const parsed = JSON.parse(result.output) as ToolFailure
    expect(parsed.status).toBe("error")
    expect(parsed.code).toBe("PREFLIGHT_DECLARED_FAILED")
    expect(parsed.retryable).toBe(false)
    expect(parsed.message).toContain("spawn EACCES")
  })

  it("registers uf_delegate_command with the documented argument contract", async () => {
    const fakeInput = {
      directory: "/tmp/fake",
      client: {} as PluginInput["client"],
    } as PluginInput

    const result = await withBun(() => UfWorkflowPlugin.server(fakeInput))

    // DE-007 Layer 1 (delegation-skill-enforcement task 4.2): the
    // registered args must match the documented contract — the eight
    // pre-change parameters plus task_classification, skill, and
    // skill_absent_reason (task 1.1), plus the four model-matrix selection
    // parameters model, variant, profile, and pack (model-matrix-
    // delegation task 5.1, UF-FR-002), plus the orchestrator-relay
    // human_decisions envelope (synthetic-compaction-continue-prompt-rec
    // task 2.2, SYNTH-001/006). The registration-surface suite
    // proves args is the zod raw shape the host validates input through;
    // this pin holds the key set itself to the documented contract, so a
    // parameter added to the input schema but not the registration
    // surface (or vice versa) fails here.
    expect(Object.keys(result.tool.uf_delegate_command.args).sort()).toEqual([
      "agent",
      "checkpoint_step",
      "command_path",
      "expected_artifact",
      "feature_dir",
      "human_decisions",
      "idle_timeout",
      "model",
      "pack",
      "phase",
      "profile",
      "prompt",
      "skill",
      "skill_absent_reason",
      "task_classification",
      "timeout",
      "variant",
    ])
  })
})

// ---------------------------------------------------------------------------
// resolve_base_ref tool tests
// ---------------------------------------------------------------------------

/** Helper to invoke the tool and parse its JSON output. */
async function invokeResolveBaseRef(exec: GitExec): Promise<ToolResult<ResolveBaseRefData>> {
  const resolveBaseRefTool = createResolveBaseRefTool(exec, "/fake/project")
  // The tool() return type has an execute method; invoke it with
  // empty args and a minimal context.
  const result = await (resolveBaseRefTool as { execute: (args: Record<string, never>, ctx: { sessionID: string }) => Promise<{ output: string }> })
    .execute({}, { sessionID: "test-session" })
  return JSON.parse(result.output) as ToolResult<ResolveBaseRefData>
}

describe("resolve_base_ref", () => {
  it("returns upstream/main when it resolves", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.startsWith("merge-base")) return ""
      if (cmd.includes("rev-parse") && cmd.includes("HEAD")) return "head456def789"
      if (cmd.includes("upstream/main")) return "abc123def456"
      throw new Error("not found")
    }

    const result = await invokeResolveBaseRef(mockExec)
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toStrictEqual({
        ref: "upstream/main",
        sha: "abc123def456",
        source: "upstream/main",
        head_sha: "head456def789",
        diverged: false,
      })
    }
  })

  it("falls back to origin/main when upstream/main fails", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.startsWith("merge-base")) return ""
      if (cmd.includes("rev-parse") && cmd.includes("HEAD")) return "head456def789"
      if (cmd.includes("upstream/main")) throw new Error("not found")
      if (cmd.includes("origin/main")) return "def789abc012"
      throw new Error("not found")
    }

    const result = await invokeResolveBaseRef(mockExec)
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toStrictEqual({
        ref: "origin/main",
        sha: "def789abc012",
        source: "origin/main",
        head_sha: "head456def789",
        diverged: false,
      })
    }
  })

  it("falls back to main when remote-tracking refs fail", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.startsWith("merge-base")) return ""
      if (cmd.includes("rev-parse") && cmd.includes("HEAD")) return "head456def789"
      if (cmd.includes("upstream/main")) throw new Error("not found")
      if (cmd.includes("origin/main")) throw new Error("not found")
      if (cmd.includes("main")) return "789012abc345"
      throw new Error("not found")
    }

    const result = await invokeResolveBaseRef(mockExec)
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toStrictEqual({
        ref: "main",
        sha: "789012abc345",
        source: "main",
        head_sha: "head456def789",
        diverged: false,
      })
    }
  })

  it("flags divergence when the base is not an ancestor of HEAD", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.startsWith("merge-base")) throw new Error("not an ancestor")
      if (cmd.includes("rev-parse") && cmd.includes("HEAD")) return "head456def789"
      if (cmd.includes("upstream/main")) return "abc123def456"
      throw new Error("not found")
    }

    const result = await invokeResolveBaseRef(mockExec)
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toStrictEqual({
        ref: "upstream/main",
        sha: "abc123def456",
        source: "upstream/main",
        head_sha: "head456def789",
        diverged: true,
      })
    }
  })

  it("returns failure when no ref resolves", async () => {
    const mockExec: GitExec = () => {
      throw new Error("not found")
    }

    const result = await invokeResolveBaseRef(mockExec)
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.retryable).toBe(false)
      expect(result.code).toBe("NO_BASE_REF")
      expect(result.message).toContain("No resolvable base ref found")
      expect(result.message).toContain("upstream/main")
      expect(result.message).toContain("origin/main")
      expect(result.message).toContain("main")
    }
  })

  it("skips candidates that return empty string", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.includes("upstream/main")) return ""
      if (cmd.includes("origin/main")) return "nonempty123"
      throw new Error("not found")
    }

    const result = await invokeResolveBaseRef(mockExec)
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.source).toBe("origin/main")
    }
  })

  it("passes cwd to the executor", async () => {
    const capturedCwds: string[] = []
    const mockExec: GitExec = (args: string[], cwd: string) => {
      capturedCwds.push(cwd)
      const cmd = args.join(" ")
      if (cmd.includes("upstream/main")) return "sha123"
      throw new Error("not found")
    }

    const resolveBaseRefTool = createResolveBaseRefTool(mockExec, "/my/project")
    await (resolveBaseRefTool as { execute: (args: Record<string, never>, ctx: { sessionID: string }) => Promise<{ output: string }> })
      .execute({}, { sessionID: "test-session" })

    expect(capturedCwds.length).toBeGreaterThan(0)
    expect(capturedCwds[0]).toBe("/my/project")
  })
})

// ---------------------------------------------------------------------------
// uf_workflow_project_context tool tests (DE-001 extraction, DE-007
// seam verification — review round 2 of PR #1534)
// ---------------------------------------------------------------------------

/** Helper to invoke the tool and parse its JSON output. */
async function invokeProjectContext(
  cwd: string,
  fileExists: (path: string) => boolean,
): Promise<ToolResult<ProjectContextData>> {
  const projectContextTool = createProjectContextTool(cwd, fileExists)
  const result = await (projectContextTool as { execute: (args: Record<string, never>, ctx: { sessionID: string }) => Promise<{ output: string }> })
    .execute({}, { sessionID: "test-session" })
  return JSON.parse(result.output) as ToolResult<ProjectContextData>
}

describe("uf_workflow_project_context", () => {
  // DE-007 Layer 1 (registration surface) is pinned by the
  // "server resolves and registers resolve_base_ref tool" test above:
  // uf_workflow_project_context appears in the registered tool map.

  // DE-007 Layer 2: documented output shape — the golden envelope the
  // uf.run-pipeline-plan guardrail block and disk-handoff row defer to.
  it("returns applyUFOnlyRules true when the project root contains internal/scaffold/assets/", async () => {
    const result = await invokeProjectContext("/fake/project", (path) =>
      path === join("/fake/project", "internal/scaffold/assets"),
    )
    expect(result.status).toBe("ok")
    expect(result.data).toEqual({ scaffoldAssets: true, applyUFOnlyRules: true })
  })

  // DE-007 Layer 3 negative test: a root without the directory derives
  // applyUFOnlyRules false from the tool, never from prose re-derivation.
  it("returns applyUFOnlyRules false for a non-uf project root", async () => {
    const result = await invokeProjectContext("/fake/project", () => false)
    expect(result.status).toBe("ok")
    expect(result.data).toEqual({ scaffoldAssets: false, applyUFOnlyRules: false })
  })

  // Write→read round-trip against the real filesystem: an empty temp
  // root reports false; creating internal/scaffold/assets/ flips the
  // tool's answer without any prose change.
  it("round-trips the filesystem state into the returned booleans", async () => {
    const root = mkdtempSync(join(tmpdir(), "uf-project-context-"))
    try {
      const before = await invokeProjectContext(root, existsSync)
      expect(before.status).toBe("ok")
      expect(before.data).toEqual({ scaffoldAssets: false, applyUFOnlyRules: false })

      mkdirSync(join(root, "internal/scaffold/assets"), { recursive: true })
      const after = await invokeProjectContext(root, existsSync)
      expect(after.status).toBe("ok")
      expect(after.data).toEqual({ scaffoldAssets: true, applyUFOnlyRules: true })
    } finally {
      rmSync(root, { recursive: true, force: true })
    }
  })

  // Error contract: a probe failure surfaces as PROBE_ERROR, never a
  // silent boolean (adversary round-2 finding on the prose check).
  it("surfaces a probe failure as PROBE_ERROR, never a silent boolean", async () => {
    const result = await invokeProjectContext("/fake/project", () => {
      throw new Error("EACCES: permission denied")
    })
    expect(result.status).toBe("error")
    expect(result.code).toBe("PROBE_ERROR")
    expect(result.retryable).toBe(false)
    expect(result.message).toContain("EACCES")
  })
})

// ---------------------------------------------------------------------------
// sanitizeSlug tests (FR-004)
// ---------------------------------------------------------------------------

describe("sanitizeSlug()", () => {
  it("replaces / with -", () => {
    expect(sanitizeSlug("opsx/my-branch")).toBe("opsx-my-branch")
  })

  it("strips non-allowed characters", () => {
    expect(sanitizeSlug("feat/add @stuff!")).toBe("feat-addstuff")
  })

  it("preserves dots and underscores", () => {
    expect(sanitizeSlug("v1.2_beta")).toBe("v1.2_beta")
  })

  it("truncates to 100 characters", () => {
    const long = "a".repeat(150)
    expect(sanitizeSlug(long).length).toBe(100)
  })

  it("throws on empty result after sanitization", () => {
    expect(() => sanitizeSlug("@@@")).toThrow("empty slug")
  })

  it("collapses dot runs", () => {
    expect(sanitizeSlug("a..b...c")).toBe("a.b.c")
  })
})

// ---------------------------------------------------------------------------
// resolveKey tests (FR-004)
// ---------------------------------------------------------------------------

describe("resolveKey()", () => {
  it("returns sanitized explicit key when provided", () => {
    const exec: GitExec = () => {
      throw new Error("should not be called")
    }
    expect(resolveKey(exec, "/tmp", "my/custom-key")).toBe("my-custom-key")
  })

  it("ignores empty string explicit key and auto-detects branch", () => {
    const exec: GitExec = () => "main"
    expect(resolveKey(exec, "/tmp", "")).toBe("main")
  })

  it("auto-detects branch from git when no explicit key", () => {
    const exec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.includes("--abbrev-ref")) return "feature/my-branch"
      throw new Error("unexpected command")
    }
    expect(resolveKey(exec, "/tmp")).toBe("feature-my-branch")
  })

  it("throws on detached HEAD without explicit key", () => {
    const exec: GitExec = () => "HEAD"
    expect(() => resolveKey(exec, "/tmp")).toThrow("Detached HEAD")
  })
})

// ---------------------------------------------------------------------------
// Checkpoint tool helpers
// ---------------------------------------------------------------------------

/** Mock git exec that always returns a fixed branch name. */
const branchExec: GitExec = () => "opsx-test-branch"

/** Invoke a tool factory result with typed args and parse JSON output. */
async function invokeTool<T = unknown>(
  toolInstance: unknown,
  args: Record<string, unknown>,
): Promise<ToolResult<T>> {
  const result = await (
    toolInstance as {
      execute: (
        args: Record<string, unknown>,
        ctx: { sessionID: string },
      ) => Promise<{ output: string }>
    }
  ).execute(args, { sessionID: "test-session" })
  return JSON.parse(result.output) as ToolResult<T>
}

/**
 * Checkpoint tool phase response: the state plus the response-only
 * tool-rendered line (PTB-FR-004 / DE-003). The line never persists
 * to the state file, so get_progress results do not carry it.
 */
type PhaseCheckpointResponse = ProgressState & { phase_checkpoint_line?: string }

// ---------------------------------------------------------------------------
// checkpoint tool tests (FR-001)
//
// Fixture steps use declared uf.unleash step names (clarify, plan,
// implement-phase-N): since SYNTH-003 (synthetic-compaction-continue-prompt-rec
// task 4.1) the checkpoint tool rejects undeclared step names under command
// uf.unleash, and these mechanics fixtures exercise the tool's recording
// contract, not the declared-step predicate (that gate's wiring tests live in
// human-decisions-store.test.ts; its comprehensive matrix is the SYNTH-003
// describe below).
// ---------------------------------------------------------------------------

describe("checkpoint tool (FR-001)", () => {
  let tmpDir: string

  beforeEach(() => {
    tmpDir = mkdtempSync(join(tmpdir(), "uf-checkpoint-"))
  })

  afterEach(() => {
    rmSync(tmpDir, { recursive: true, force: true })
    // The delegation-budget registry is module-global; the derivation
    // tests register a budget for the fixed invokeTool session id, so
    // it must be cleared to keep it from leaking into later tests.
    unregisterDeadline("test-session")
  })

  it("creates new state on first call", async () => {
    const result = await invokeTool<ProgressState>(
      createCheckpointTool(branchExec, tmpDir),
      { command: "uf.unleash", step: "clarify" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as ProgressState
      expect(s.command).toBe("uf.unleash")
      expect(s.current_step).toBe("clarify")
      expect(s.completed_steps).toEqual(["clarify"])
      expect(s.data).toEqual({})
      expect(s.created_at).toBeTruthy()
      expect(s.updated_at).toBeTruthy()
    }
  })

  it("appends steps on subsequent calls", async () => {
    const cp = createCheckpointTool(branchExec, tmpDir)
    await invokeTool(cp, { command: "uf.unleash", step: "clarify" })
    const result = await invokeTool<ProgressState>(cp, {
      command: "uf.unleash",
      step: "plan",
    })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as ProgressState
      expect(s.current_step).toBe("plan")
      expect(s.completed_steps).toEqual(["clarify", "plan"])
    }
  })

  it("duplicate step is idempotent (FR-001)", async () => {
    const cp = createCheckpointTool(branchExec, tmpDir)
    await invokeTool(cp, { command: "uf.unleash", step: "clarify" })
    const result = await invokeTool<ProgressState>(cp, {
      command: "uf.unleash",
      step: "clarify",
    })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect((result.data as ProgressState).completed_steps).toEqual([
        "clarify",
      ])
    }
  })

  it("shallow merges data via Object.assign (D3)", async () => {
    const cp = createCheckpointTool(branchExec, tmpDir)
    await invokeTool(cp, {
      command: "uf.unleash",
      step: "clarify",
      data: JSON.stringify({ a: 1 }),
    })
    const result = await invokeTool<ProgressState>(cp, {
      command: "uf.unleash",
      step: "plan",
      data: JSON.stringify({ b: 2 }),
    })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect((result.data as ProgressState).data).toEqual({ a: 1, b: 2 })
    }
  })

  it("creates files with 0o600 permissions (FR-005)", async () => {
    await invokeTool(createCheckpointTool(branchExec, tmpDir), {
      command: "uf.unleash",
      step: "clarify",
    })
    const fp = join(
      tmpDir,
      ".uf",
      "progress",
      "opsx-test-branch",
      "uf.unleash.json",
    )
    const stats = statSync(fp)
    expect(stats.mode & 0o777).toBe(0o600)
  })

  it("creates directories with 0o700 permissions (FR-005)", async () => {
    await invokeTool(createCheckpointTool(branchExec, tmpDir), {
      command: "uf.unleash",
      step: "clarify",
    })
    const dir = join(tmpDir, ".uf", "progress", "opsx-test-branch")
    const stats = statSync(dir)
    expect(stats.mode & 0o777).toBe(0o700)
  })

  it("uses explicit key when provided", async () => {
    const result = await invokeTool<ProgressState>(
      createCheckpointTool(branchExec, tmpDir),
      { command: "uf.unleash", step: "clarify", key: "custom-key" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect((result.data as ProgressState).key).toBe("custom-key")
    }
  })

  it("returns failure on invalid JSON data", async () => {
    const result = await invokeTool(
      createCheckpointTool(branchExec, tmpDir),
      { command: "uf.unleash", step: "clarify", data: "not-json" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("CHECKPOINT_ERROR")
    }
  })

  it("rejects a non-object phase with a shape error instead of implement-phase-undefined (issue #936)", async () => {
    const result = await invokeTool<ProgressState>(
      createCheckpointTool(branchExec, tmpDir),
      { command: "uf.unleash", step: "implement", phase: 5 },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("INVALID_INPUT")
      expect(result.message).toContain("phase")
      expect(result.message).not.toContain("undefined")
    }
  })

  it("records a phase-scoped checkpoint with verdict and inventory", async () => {
    const result = await invokeTool<ProgressState>(
      createCheckpointTool(branchExec, tmpDir),
      {
        command: "uf.unleash",
        step: "implement-phase-4",
        phase: {
          number: 4,
          verdict: "green",
          inventory: [{ name: "TestX", classification: "pre-existing" }],
        },
      },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as ProgressState
      expect(s.completed_steps).toEqual(["implement-phase-4"])
      expect(s.phases?.["4"]?.verdict).toBe("green")
      expect(s.phases?.["4"]?.inventory).toEqual([
        { name: "TestX", classification: "pre-existing" },
      ])
      expect(s.phases?.["4"]?.recorded_at).toBeTruthy()
    }
  })

  it("round-trips a phase-scoped record through get_progress", async () => {
    const cp = createCheckpointTool(branchExec, tmpDir)
    await invokeTool(cp, {
      command: "uf.unleash",
      step: "implement-phase-2",
      phase: {
        number: 2,
        verdict: "green",
        inventory: [
          { name: "TestTLS", classification: "environmental" },
          { name: "TestPath", classification: "pre-existing" },
        ],
      },
    })
    const result = await invokeTool<ProgressState>(
      createGetProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as ProgressState
      expect(s.current_step).toBe("implement-phase-2")
      expect(s.completed_steps).toEqual(["implement-phase-2"])
      expect(s.phases?.["2"]?.verdict).toBe("green")
      expect(s.phases?.["2"]?.inventory).toEqual([
        { name: "TestTLS", classification: "environmental" },
        { name: "TestPath", classification: "pre-existing" },
      ])
    }
  })

  it("derives remaining_ms from the delegation-budget registry and round-trips it through get_progress (PTB-FR-004)", async () => {
    // DE-001: the remaining budget is tool-derived. The registry entry
    // for the invoking session resolves the deadline (a depth-0 hit
    // never touches the client) and the fixed clock pins the derived
    // value. The agent-supplied remaining_ms below must never reach the
    // record — the schema strips it, and only the derived value
    // persists.
    registerDeadline("test-session", 1_440_000)
    const cp = createCheckpointTool(branchExec, tmpDir, {
      client: {} as unknown as PluginInput["client"],
      now: () => 1_000_000,
    })
    const recorded = await invokeTool<PhaseCheckpointResponse>(cp, {
      command: "uf.unleash",
      step: "implement-phase-3",
      phase: { number: 3, verdict: "green", inventory: [], remaining_ms: 1 },
    })
    expect(recorded.status).toBe("ok")
    if (recorded.status === "ok") {
      // DE-003: the line is tool-rendered with the exact derived value.
      expect(recorded.data?.phase_checkpoint_line).toBe(
        "Phase 3 checkpoint: green (remaining budget: ~440000ms)",
      )
    }
    const result = await invokeTool<PhaseCheckpointResponse>(createGetProgressTool(branchExec, tmpDir), {
      command: "uf.unleash",
    })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as PhaseCheckpointResponse
      expect(s.phases?.["3"]?.verdict).toBe("green")
      expect(s.phases?.["3"]?.remaining_ms).toBe(440_000)
      // The rendered line is response-only; it never persists to state.
      expect(s.phase_checkpoint_line).toBeUndefined()
    }
  })

  it("drops remaining_ms when the phase record is re-recorded after the budget is unregistered", async () => {
    registerDeadline("test-session", 1_440_000)
    const cp = createCheckpointTool(branchExec, tmpDir, {
      client: {} as unknown as PluginInput["client"],
      now: () => 1_000_000,
    })
    await invokeTool(cp, {
      command: "uf.unleash",
      step: "implement-phase-3",
      phase: { number: 3, verdict: "green", inventory: [] },
    })
    // Unbudgeted re-record: no registry entry resolves for the session,
    // so the derived field is absent and the clause drops.
    unregisterDeadline("test-session")
    const result = await invokeTool<PhaseCheckpointResponse>(cp, {
      command: "uf.unleash",
      step: "implement-phase-3",
      phase: { number: 3, verdict: "green", inventory: [] },
    })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as PhaseCheckpointResponse
      expect(s.phases?.["3"]?.remaining_ms).toBeUndefined()
      // Re-recording without a derived remaining budget drops the clause.
      expect(s.phase_checkpoint_line).toBe("Phase 3 checkpoint: green")
    }
  })

  it("omits the budget clause when the derived remaining budget is zero (PTB-FR-004)", async () => {
    // The deadline sits exactly at the fixed clock, so the derived
    // value floors to zero — persisted as absent, never as a zero, so
    // the persisted schema stays positive-only.
    registerDeadline("test-session", 1_000_000)
    const result = await invokeTool<PhaseCheckpointResponse>(
      createCheckpointTool(branchExec, tmpDir, {
        client: {} as unknown as PluginInput["client"],
        now: () => 1_000_000,
      }),
      {
        command: "uf.unleash",
        step: "implement-phase-3",
        phase: { number: 3, verdict: "green", inventory: [] },
      },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as PhaseCheckpointResponse
      expect(s.phases?.["3"]?.remaining_ms).toBeUndefined()
      expect(s.phase_checkpoint_line).toBe("Phase 3 checkpoint: green")
    }
  })

  it("re-recording a phase replaces its record and stays step-idempotent", async () => {
    const cp = createCheckpointTool(branchExec, tmpDir)
    await invokeTool(cp, {
      command: "uf.unleash",
      step: "implement-phase-4",
      phase: {
        number: 4,
        verdict: "failed",
        inventory: [{ name: "TestA", classification: "change-caused" }],
      },
    })
    const result = await invokeTool<ProgressState>(cp, {
      command: "uf.unleash",
      step: "implement-phase-4",
      phase: { number: 4, verdict: "green", inventory: [] },
    })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as ProgressState
      expect(s.completed_steps).toEqual(["implement-phase-4"])
      expect(s.phases?.["4"]?.verdict).toBe("green")
      expect(s.phases?.["4"]?.inventory).toEqual([])
    }
  })

  it("defaults an omitted inventory to an empty list", async () => {
    const result = await invokeTool<ProgressState>(
      createCheckpointTool(branchExec, tmpDir),
      {
        command: "uf.unleash",
        step: "implement-phase-1",
        phase: { number: 1, verdict: "green" },
      },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect((result.data as ProgressState).phases?.["1"]?.inventory).toEqual([])
    }
  })

  it("rejects a phase record whose step is not implement-phase-<n>", async () => {
    const result = await invokeTool(
      createCheckpointTool(branchExec, tmpDir),
      {
        command: "uf.unleash",
        step: "clarify",
        phase: { number: 4, verdict: "green", inventory: [] },
      },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("CHECKPOINT_ERROR")
      expect(result.message).toContain("implement-phase-4")
    }
  })
})

// ---------------------------------------------------------------------------
// checkpoint declared-step enforcement matrix (SYNTH-003, task 4.3)
//
// The comprehensive SYNTH-003 matrix through the checkpoint tool's rejection
// envelope: under command uf.unleash an undeclared step name — the incident's
// checklist-override-phase8-9, or any made-up name, override-shaped or not —
// rejects with undeclared_step and persists nothing, unless a valid
// human_decision_ref naming a recorded decision_id authorizes it (the
// SYNTH-001 escape hatch). The normal declared steps record untouched, and
// another command's checkpoint never passes through the uf.unleash predicate
// (HARDEN-002 command keying). The implement-phase-N pattern edges
// (implement-phase-0, implement-phase-01, …) are pinned by the task 4.1
// suite in human-decisions-store.test.ts and are not duplicated here; the
// writer-surface lockstep enumeration lives in unleash-step-lockstep.test.ts.
// ---------------------------------------------------------------------------

describe("checkpoint declared-step enforcement matrix (SYNTH-003, task 4.3)", () => {
  let tmpDir: string

  beforeEach(() => {
    tmpDir = mkdtempSync(join(tmpdir(), "uf-declared-steps-"))
  })

  afterEach(() => {
    rmSync(tmpDir, { recursive: true, force: true })
  })

  it("rejects the incident's checklist-override-phase8-9 without a ref and persists nothing", async () => {
    const result = await invokeTool(createCheckpointTool(branchExec, tmpDir), {
      command: "uf.unleash",
      step: "checklist-override-phase8-9",
    })

    expect(result.status).toBe("error")
    if (result.status !== "error") return
    expect(result.code).toBe("undeclared_step")
    expect(result.retryable).toBe(false)
    // The envelope names the offending step and the command whose declared
    // step set it missed.
    expect(result.message).toContain("checklist-override-phase8-9")
    expect(result.message).toContain("uf.unleash")
    // Rejected before any state write: no progress persists for the step.
    expect(readState(tmpDir, "opsx-test-branch", "uf.unleash")).toBeNull()
  })

  it("accepts checklist-override-phase8-9 when a valid human_decision_ref authorizes it", async () => {
    // The SYNTH-001 escape hatch: seed a real recorded human decision the
    // way the tasks 2.4-2.5 suite does (an orchestrator-relay append through
    // the record store), then cite its machine-stamped decision_id.
    const stamped = await appendHumanDecisions(tmpDir, "opsx-test-branch", [
      {
        source: "orchestrator-relay",
        question: "Record the phase 8-9 checklist override step?",
        answer: "Yes, record it.",
      },
    ])
    const ref = stamped[0]?.decision_id
    expect(ref).toBeDefined()
    expect(HUMAN_DECISION_ID_PATTERN.test(ref ?? "")).toBe(true)

    const result = await invokeTool<ProgressState>(
      createCheckpointTool(branchExec, tmpDir),
      {
        command: "uf.unleash",
        step: "checklist-override-phase8-9",
        human_decision_ref: ref,
      },
    )

    expect(result.status).toBe("ok")
    const state = readState(tmpDir, "opsx-test-branch", "uf.unleash")
    expect(state?.completed_steps).toContain("checklist-override-phase8-9")
    // The authorizing reference is stamped into the recorded data as
    // provenance — the same anti-spoofing discipline SYNTH-001 applies to
    // gate overrides.
    expect(state?.data.human_decision_ref).toBe(ref)
  })

  it("rejects an undeclared non-override step name (strict predicate)", async () => {
    // Rejection is not limited to override-shaped step names: any name
    // outside the declared set rejects identically.
    const result = await invokeTool(createCheckpointTool(branchExec, tmpDir), {
      command: "uf.unleash",
      step: "totally-made-up-step",
    })

    expect(result.status).toBe("error")
    if (result.status !== "error") return
    expect(result.code).toBe("undeclared_step")
    expect(result.retryable).toBe(false)
    expect(result.message).toContain("totally-made-up-step")
    expect(readState(tmpDir, "opsx-test-branch", "uf.unleash")).toBeNull()
  })

  it("records the normal declared steps without any ref", async () => {
    const cp = createCheckpointTool(branchExec, tmpDir)
    // One representative of each declared family: a user-facing pipeline
    // step, the implement-phase-N pattern family, the plugin's machinery
    // steps, and the command prose's gate/budget steps.
    const declaredSteps = [
      "implement",
      "implement-phase-2",
      "branch-safety-gate",
      "tier-routing",
      "quick-pre-flight",
    ]
    for (const step of declaredSteps) {
      const result = await invokeTool<ProgressState>(cp, {
        command: "uf.unleash",
        step,
      })
      expect(result.status, step).toBe("ok")
    }
    const state = readState(tmpDir, "opsx-test-branch", "uf.unleash")
    expect(state?.completed_steps).toEqual(declaredSteps)
  })

  it("does not apply the uf.unleash predicate to uf.review-council's phase-1a-preflight", async () => {
    // Command keying (HARDEN-002): another command carries its own step
    // vocabulary — phase-1a-preflight is undeclared under the uf.unleash
    // allowlist and is not an override data key, yet records fine.
    const result = await invokeTool(createCheckpointTool(branchExec, tmpDir), {
      command: "uf.review-council",
      step: "phase-1a-preflight",
    })

    expect(result.status).toBe("ok")
    const state = readState(tmpDir, "opsx-test-branch", "uf.review-council")
    expect(state?.completed_steps).toContain("phase-1a-preflight")
  })
})

// ---------------------------------------------------------------------------
// get_progress tool tests (FR-002)
// ---------------------------------------------------------------------------

describe("get_progress tool (FR-002)", () => {
  let tmpDir: string

  beforeEach(() => {
    tmpDir = mkdtempSync(join(tmpdir(), "uf-getprogress-"))
  })

  afterEach(() => {
    rmSync(tmpDir, { recursive: true, force: true })
  })

  it("returns null when no state exists", async () => {
    const result = await invokeTool(
      createGetProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toBeNull()
    }
  })

  it("returns full state after checkpoint", async () => {
    await invokeTool(createCheckpointTool(branchExec, tmpDir), {
      command: "uf.unleash",
      step: "clarify",
    })
    const result = await invokeTool<ProgressState>(
      createGetProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      const s = result.data as ProgressState
      expect(s.command).toBe("uf.unleash")
      expect(s.completed_steps).toEqual(["clarify"])
    }
  })
})

// ---------------------------------------------------------------------------
// clear_progress tool tests (FR-003)
// ---------------------------------------------------------------------------

describe("clear_progress tool (FR-003)", () => {
  let tmpDir: string

  beforeEach(() => {
    tmpDir = mkdtempSync(join(tmpdir(), "uf-clearprogress-"))
  })

  afterEach(() => {
    rmSync(tmpDir, { recursive: true, force: true })
  })

  it("deletes existing state file", async () => {
    await invokeTool(createCheckpointTool(branchExec, tmpDir), {
      command: "uf.unleash",
      step: "clarify",
    })
    const clearResult = await invokeTool(
      createClearProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(clearResult.status).toBe("ok")
    // Verify file is gone by reading progress
    const getResult = await invokeTool(
      createGetProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(getResult.status).toBe("ok")
    if (getResult.status === "ok") {
      expect(getResult.data).toBeNull()
    }
  })

  it("is idempotent when no state file exists", async () => {
    const result = await invokeTool(
      createClearProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("ok")
  })

  it("returns failure on error during clear", async () => {
    // Use a failing exec to trigger error in resolveKey
    const failExec: GitExec = () => {
      throw new Error("git not found")
    }
    const result = await invokeTool(
      createClearProgressTool(failExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("CLEAR_PROGRESS_ERROR")
      expect(result.message).toContain("git not found")
    }
  })
})

// ---------------------------------------------------------------------------
// get_progress error path tests
// ---------------------------------------------------------------------------

describe("get_progress error paths", () => {
  let tmpDir: string

  beforeEach(() => {
    tmpDir = mkdtempSync(join(tmpdir(), "uf-getprogress-err-"))
  })

  afterEach(() => {
    rmSync(tmpDir, { recursive: true, force: true })
  })

  it("returns failure when resolveKey throws", async () => {
    const failExec: GitExec = () => {
      throw new Error("git not found")
    }
    const result = await invokeTool(
      createGetProgressTool(failExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GET_PROGRESS_ERROR")
      expect(result.message).toContain("git not found")
    }
  })
})

// ---------------------------------------------------------------------------
// Symlink defense tests (FR-005)
// ---------------------------------------------------------------------------

describe("symlink defense (FR-005)", () => {
  let tmpDir: string

  beforeEach(() => {
    tmpDir = mkdtempSync(join(tmpdir(), "uf-symlink-"))
  })

  afterEach(() => {
    rmSync(tmpDir, { recursive: true, force: true })
  })

  it("checkpoint refuses to write into symlinked directory", async () => {
    // Create a real target directory and a symlink to it
    const realDir = join(tmpDir, "real-progress")
    const symlinkDir = join(tmpDir, ".uf", "progress", "opsx-test-branch")
    mkdirSync(realDir, { recursive: true })
    mkdirSync(join(tmpDir, ".uf", "progress"), { recursive: true })
    symlinkSync(realDir, symlinkDir)

    const result = await invokeTool(
      createCheckpointTool(branchExec, tmpDir),
      { command: "uf.unleash", step: "clarify" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.message).toContain("symlinked directory")
    }
  })

  it("clear_progress refuses to delete symlinked state file", async () => {
    const progressDir = join(tmpDir, ".uf", "progress", "opsx-test-branch")
    mkdirSync(progressDir, { recursive: true, mode: 0o700 })
    const realFile = join(tmpDir, "real-state.json")
    writeFileSync(realFile, "{}")
    symlinkSync(realFile, join(progressDir, "uf.unleash.json"))

    const result = await invokeTool(
      createClearProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.message).toContain("symlinked state file")
    }
  })

  it("get_progress refuses to read symlinked state file", async () => {
    // First create a real state file
    const progressDir = join(tmpDir, ".uf", "progress", "opsx-test-branch")
    mkdirSync(progressDir, { recursive: true, mode: 0o700 })
    const realFile = join(tmpDir, "real-state.json")
    writeFileSync(
      realFile,
      JSON.stringify({
        command: "test",
        branch: "opsx-test-branch",
        key: "opsx-test-branch",
        current_step: "step-0",
        completed_steps: ["step-0"],
        data: {},
        created_at: "2026-01-01T00:00:00.000Z",
        updated_at: "2026-01-01T00:00:00.000Z",
      }),
    )
    // Create symlink where the state file would be
    symlinkSync(realFile, join(progressDir, "uf.unleash.json"))

    const result = await invokeTool(
      createGetProgressTool(branchExec, tmpDir),
      { command: "uf.unleash" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.message).toContain("symlinked state file")
    }
  })
})

// ---------------------------------------------------------------------------
// write_unleash_summary tool tests (FR-001 through FR-005 of the
// persist-unleash-summary change, adjusted to the merged contract).
//
// The merge of persist-unleash-summary (origin/main) and
// unleash-deterministic-tools (this branch) deduplicated the two Step 10
// summary writers into write_unleash_summary as the mechanism of record;
// the unleash-pipeline-hardening change then removed the redundant
// persist_unleash_summary registration so the tool map lists exactly one
// summary tool. createPersistUnleashSummaryTool remains the exported
// compatibility factory delegating to that single implementation, and
// these tests exercise the merged contract through it (the full
// eight-parameter payload) and the merged failure taxonomy (DETACHED_HEAD,
// SUMMARY_DIR_IS_SYMLINK, SUMMARY_PATH_IS_SYMLINK, SUMMARY_WRITE_ERROR
// instead of the original single PERSIST_UNLEASH_SUMMARY_ERROR catch-all).
// ---------------------------------------------------------------------------

describe("write_unleash_summary (persist_unleash_summary compatibility factory)", () => {
  let tmpDir: string

  beforeEach(() => {
    tmpDir = mkdtempSync(join(tmpdir(), "uf-unleash-summary-"))
  })

  afterEach(() => {
    rmSync(tmpDir, { recursive: true, force: true })
  })

  /** Mock git exec reporting a slash branch to exercise slug sanitization. */
  const opsxBranchExec: GitExec = () => "opsx/my-change"

  /** Valid full payload: the three demo sections plus the merged workflow metadata. */
  const validArgs = {
    change_name: "my-change",
    tier: "openspec",
    feature_dir: "openspec/changes/my-change/",
    review_verdicts: {
      spec_review: { verdict: "APPROVE", iterations: 1 },
      code_review: { verdict: "APPROVE WITH ADVISORIES", iterations: 2 },
    },
    learnings_stored: [".uf/dewey/learnings/persist-unleash-summary-20261016T080000-jay-flowers.md"],
    whatWasBuilt: "Implemented the persist_unleash_summary tool",
    howToVerify: "Run `make plugin-test` and confirm the suite passes",
    testResults: "All prior tests still pass; new tool tests added",
  }

  /** Artifact path the `opsx/my-change` branch slug resolves to under cwd. */
  const artifactPath = (cwd: string): string =>
    join(cwd, ".uf", "artifacts", "unleash-summary", "opsx-my-change.json")

  it("writes the artifact at the sanitized branch slug with schema fields and provenance", async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date("2026-01-01T00:00:00.000Z"))
    try {
      const captured: Array<{ args: string[]; cwd: string }> = []
      const mockExec: GitExec = (args: string[], cwd: string) => {
        captured.push({ args, cwd })
        return "opsx/my-change"
      }

      const result = await invokeTool<{ path: string; branch: string }>(
        createPersistUnleashSummaryTool(mockExec, tmpDir),
        validArgs,
      )

      expect(result.status).toBe("ok")
      if (result.status === "ok") {
        expect(result.data?.path).toBe(artifactPath(tmpDir))
        expect(result.data?.branch).toBe("opsx/my-change")
      }
      // Branch detection runs exactly one rev-parse with the injected cwd.
      expect(captured).toEqual([
        { args: ["rev-parse", "--abbrev-ref", "HEAD"], cwd: tmpDir },
      ])

      const raw = readFileSync(artifactPath(tmpDir), "utf-8")
      // Write format is pretty JSON with a trailing newline (FR-003).
      expect(raw.endsWith("\n")).toBe(true)
      const artifact = JSON.parse(raw) as UnleashSummary
      expect(artifact.whatWasBuilt).toBe(validArgs.whatWasBuilt)
      expect(artifact.howToVerify).toBe(validArgs.howToVerify)
      expect(artifact.testResults).toBe(validArgs.testResults)
      expect(artifact.artifact_type).toBe("unleash-summary")
      expect(artifact.schema_version).toBe(1)
      expect(artifact.branch).toBe("opsx/my-change")
      expect(artifact.timestamp).toBe("2026-01-01T00:00:00.000Z")
    } finally {
      vi.useRealTimers()
    }
  })

  it("exposes top-level whatWasBuilt and howToVerify strings (uf_finale_pr_context contract)", async () => {
    await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      validArgs,
    )

    // uf_finale_pr_context reads the file wholesale and finale prose
    // accesses `.whatWasBuilt` / `.howToVerify` directly — flat camelCase
    // content fields with no result-envelope nesting around them.
    const parsed = JSON.parse(
      readFileSync(artifactPath(tmpDir), "utf-8"),
    ) as Record<string, unknown>
    expect(typeof parsed.whatWasBuilt).toBe("string")
    expect(typeof parsed.howToVerify).toBe("string")
    expect(parsed.whatWasBuilt).toBe(validArgs.whatWasBuilt)
    expect(parsed.howToVerify).toBe(validArgs.howToVerify)
    expect(parsed).not.toHaveProperty("data")
    expect(parsed).not.toHaveProperty("status")
  })

  it("creates the artifact directory 0o700 and file 0o600 (FR-005)", async () => {
    await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      validArgs,
    )

    const dir = join(tmpDir, ".uf", "artifacts", "unleash-summary")
    expect(statSync(dir).mode & 0o777).toBe(0o700)
    expect(statSync(artifactPath(tmpDir)).mode & 0o777).toBe(0o600)
  })

  it("overwrites the previous artifact and refreshes the timestamp", async () => {
    vi.useFakeTimers()
    try {
      vi.setSystemTime(new Date("2026-01-01T00:00:00.000Z"))
      const tool = createPersistUnleashSummaryTool(opsxBranchExec, tmpDir)
      await invokeTool(tool, validArgs)

      vi.setSystemTime(new Date("2026-01-02T12:30:45.000Z"))
      const replacement = {
        ...validArgs,
        whatWasBuilt: "Second run supersedes the first",
        howToVerify: "Re-read the artifact and confirm only this content",
        testResults: "Overwrite semantics verified",
      }
      const result = await invokeTool<{ path: string }>(tool, replacement)
      expect(result.status).toBe("ok")

      const artifact = JSON.parse(
        readFileSync(artifactPath(tmpDir), "utf-8"),
      ) as UnleashSummary
      expect(artifact.whatWasBuilt).toBe(replacement.whatWasBuilt)
      expect(artifact.howToVerify).toBe(replacement.howToVerify)
      expect(artifact.testResults).toBe(replacement.testResults)
      expect(artifact.timestamp).toBe("2026-01-02T12:30:45.000Z")
      // Unconditional overwrite: the branch still owns exactly one file.
      expect(
        readdirSync(join(tmpDir, ".uf", "artifacts", "unleash-summary")),
      ).toEqual(["opsx-my-change.json"])
    } finally {
      vi.useRealTimers()
    }
  })

  it("rejects an empty whatWasBuilt without any filesystem side effect", async () => {
    // Validation must precede the git call — this exec fails the test if run.
    const neverCalledExec: GitExec = () => {
      throw new Error("exec must not be called for invalid parameters")
    }
    const result = await invokeTool(
      createPersistUnleashSummaryTool(neverCalledExec, tmpDir),
      { ...validArgs, whatWasBuilt: "" },
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("INVALID_UNLEASH_SUMMARY")
      expect(result.retryable).toBe(false)
      expect(result.message).toContain("whatWasBuilt")
      expect(result.message).toContain("non-empty")
    }
    // FR-004: validate before any side effect — nothing is created at all.
    expect(existsSync(join(tmpDir, ".uf"))).toBe(false)
  })

  it("rejects whitespace-only howToVerify without any filesystem side effect", async () => {
    const result = await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      { ...validArgs, howToVerify: "   \n\t " },
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("INVALID_UNLEASH_SUMMARY")
      expect(result.message).toContain("howToVerify")
    }
    expect(existsSync(join(tmpDir, ".uf"))).toBe(false)
  })

  it("rejects a missing testResults without any filesystem side effect", async () => {
    const result = await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      {
        whatWasBuilt: validArgs.whatWasBuilt,
        howToVerify: validArgs.howToVerify,
      },
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("INVALID_UNLEASH_SUMMARY")
      expect(result.message).toContain("testResults")
    }
    expect(existsSync(join(tmpDir, ".uf"))).toBe(false)
  })

  it("fails on detached HEAD without writing", async () => {
    const detachedExec: GitExec = () => "HEAD"
    const result = await invokeTool(
      createPersistUnleashSummaryTool(detachedExec, tmpDir),
      validArgs,
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      // Merged taxonomy: the branch-derived file name gets a dedicated
      // DETACHED_HEAD code rather than the original catch-all.
      expect(result.code).toBe("DETACHED_HEAD")
      expect(result.message).toContain("Detached HEAD")
    }
    expect(existsSync(join(tmpDir, ".uf"))).toBe(false)
  })

  it("wraps git exec failures as SUMMARY_WRITE_ERROR", async () => {
    const failExec: GitExec = () => {
      throw new Error("git not found")
    }
    const result = await invokeTool(
      createPersistUnleashSummaryTool(failExec, tmpDir),
      validArgs,
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("SUMMARY_WRITE_ERROR")
      expect(result.retryable).toBe(false)
      expect(result.message).toContain("git not found")
    }
    expect(existsSync(join(tmpDir, ".uf"))).toBe(false)
  })

  it("stringifies non-Error operational failures", async () => {
    const failExec: GitExec = () => {
      throw "disk exploded" // eslint-disable-line no-throw-literal
    }
    const result = await invokeTool(
      createPersistUnleashSummaryTool(failExec, tmpDir),
      validArgs,
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("SUMMARY_WRITE_ERROR")
      expect(result.message).toBe("disk exploded")
    }
  })

  it("refuses to write into a symlinked artifact directory", async () => {
    const realDir = join(tmpDir, "real-target")
    const symlinkDir = join(tmpDir, ".uf", "artifacts", "unleash-summary")
    mkdirSync(realDir, { recursive: true })
    mkdirSync(join(tmpDir, ".uf", "artifacts"), { recursive: true })
    symlinkSync(realDir, symlinkDir)

    const result = await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      validArgs,
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      // Merged taxonomy: the directory refusal carries its own code.
      expect(result.code).toBe("SUMMARY_DIR_IS_SYMLINK")
      expect(result.message).toContain("symlinked directory")
    }
    // Nothing was written through the link.
    expect(readdirSync(realDir)).toEqual([])
  })

  it("refuses to overwrite a symlinked artifact file", async () => {
    const dir = join(tmpDir, ".uf", "artifacts", "unleash-summary")
    mkdirSync(dir, { recursive: true })
    const realFile = join(tmpDir, "real-summary.json")
    writeFileSync(realFile, "sentinel")
    symlinkSync(realFile, join(dir, "opsx-my-change.json"))

    const result = await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      validArgs,
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      // Merged taxonomy: the target-file refusal carries its own code.
      expect(result.code).toBe("SUMMARY_PATH_IS_SYMLINK")
      expect(result.message).toContain("symlinked path")
    }
    // The real target behind the link was not modified.
    expect(readFileSync(realFile, "utf-8")).toBe("sentinel")
  })

  it("returns operational failure on non-ENOENT directory stat errors", async () => {
    // `.uf/artifacts` occupied by a regular file makes lstatSync of the
    // artifact directory fail with ENOTDIR instead of ENOENT.
    mkdirSync(join(tmpDir, ".uf"))
    writeFileSync(join(tmpDir, ".uf", "artifacts"), "blocker")

    const result = await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      validArgs,
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("SUMMARY_WRITE_ERROR")
      expect(result.message).toContain("ENOTDIR")
    }
  })

  it("returns operational failure on non-ENOENT file stat errors", async () => {
    // The artifact directory occupied by a regular file makes lstatSync of
    // the artifact file path fail with ENOTDIR instead of ENOENT.
    mkdirSync(join(tmpDir, ".uf", "artifacts"), { recursive: true })
    writeFileSync(join(tmpDir, ".uf", "artifacts", "unleash-summary"), "blocker")

    const result = await invokeTool(
      createPersistUnleashSummaryTool(opsxBranchExec, tmpDir),
      validArgs,
    )

    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("SUMMARY_WRITE_ERROR")
      expect(result.message).toContain("ENOTDIR")
    }
  })
})

// ---------------------------------------------------------------------------
// normalize_model_name tool tests
// ---------------------------------------------------------------------------

describe("normalize_model_name", () => {
  it("strips provider prefix and @-suffix and date suffix", async () => {
    const result = await invokeTool<{ normalized: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "google-vertex-anthropic/claude-sonnet-4-20250514@default" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("claude-sonnet-4")
    }
  })

  it("passes through already-normalized names", async () => {
    const result = await invokeTool<{ normalized: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "claude-sonnet-4" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("claude-sonnet-4")
    }
  })

  it("returns unknown-model with warning for empty input", async () => {
    const result = await invokeTool<{ normalized: string; warning: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("unknown-model")
      expect(result.data?.warning).toBeDefined()
    }
  })

  it("strips trailing single-digit version segments repeatedly", async () => {
    // `-1` is stripped because preceded by digit `4` (chained sub-version).
    // `-4` is preserved because preceded by `e` (part of model name).
    const result = await invokeTool<{ normalized: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "provider/model-name-4-1@v2" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("model-name-4")
    }
  })

  it("strips chained sub-version digits like -4-6", async () => {
    // claude-opus-4-6: `-6` stripped (preceded by `4`),
    // `-4` preserved (preceded by `s`)
    const result = await invokeTool<{ normalized: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "anthropic/claude-opus-4-6-20260101@default" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("claude-opus-4")
    }
  })

  it("handles name with only @-suffix and no provider", async () => {
    const result = await invokeTool<{ normalized: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "gpt-4o@latest" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("gpt-4o")
    }
  })

  it("returns unknown-model for whitespace-only input", async () => {
    const result = await invokeTool<{ normalized: string; warning: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "   " },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("unknown-model")
    }
  })

  it("returns unknown-model for input that normalizes to invalid chars", async () => {
    const result = await invokeTool<{ normalized: string; warning: string }>(
      createNormalizeModelNameTool(),
      { rawModelId: "provider/!!!@suffix" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.normalized).toBe("unknown-model")
      expect(result.data?.warning).toContain("Could not normalize")
    }
  })
})

// ---------------------------------------------------------------------------
// Git operation tool tests
// ---------------------------------------------------------------------------

describe("git_fetch", () => {
  it("executes git fetch with remote and branch", async () => {
    const commands: string[] = []
    const mockExec: GitExec = (args: string[]) => {
      commands.push(args.join(" "))
      return ""
    }
    const result = await invokeTool<{ success: boolean }>(
      createGitFetchTool(mockExec, "/fake"),
      { remote: "origin", branch: "main" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.success).toBe(true)
    }
    expect(commands[0]).toBe("fetch origin main")
  })

  it("executes git fetch with remote only when branch omitted", async () => {
    const commands: string[] = []
    const mockExec: GitExec = (args: string[]) => {
      commands.push(args.join(" "))
      return ""
    }
    const result = await invokeTool<{ success: boolean }>(
      createGitFetchTool(mockExec, "/fake"),
      { remote: "upstream" },
    )
    expect(result.status).toBe("ok")
    expect(commands[0]).toBe("fetch upstream")
  })

  it("returns failure on fetch error", async () => {
    const mockExec: GitExec = () => {
      throw new Error("fatal: could not read from remote")
    }
    const result = await invokeTool(
      createGitFetchTool(mockExec, "/fake"),
      { remote: "origin" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_FETCH_ERROR")
      expect(result.retryable).toBe(true)
    }
  })
})

const OLD_SHA = "1".repeat(40)
const NEW_SHA = "2".repeat(40)

/**
 * Scripted git executor for the push tools: answers the branch probe,
 * rev-parse calls, and push with canned output, recording every call.
 */
function pushExec(options: {
  current?: string
  pushOutput?: string
  trackingSha?: string | null
  pushError?: string
  gitDirError?: string
  upstreamError?: string
}): { exec: GitExec; commands: string[] } {
  const commands: string[] = []
  const exec: GitExec = (args: string[]) => {
    commands.push(args.join(" "))
    if (args[0] === "symbolic-ref") {
      const current = options.current ?? "feat/x"
      if (current === "HEAD") {
        throw new Error("exit status 1")
      }
      return `refs/heads/${current}`
    }
    if (args[0] === "rev-parse" && args[1] === "HEAD") {
      return NEW_SHA
    }
    if (args[0] === "rev-parse" && args[1] === "--verify") {
      if (args[2].startsWith("refs/remotes/")) {
        if (options.trackingSha === null) {
          throw new Error("fatal: Needed a single revision")
        }
        return options.trackingSha ?? OLD_SHA
      }
      if (args[2].startsWith("bad")) {
        throw new Error("fatal: Needed a single revision")
      }
      return OLD_SHA
    }
    if (args[0] === "rev-parse" && args[1] === "--git-dir") {
      if (options.gitDirError !== undefined) {
        throw new Error(options.gitDirError)
      }
      return ".git"
    }
    if (args[0] === "branch") {
      if (options.upstreamError !== undefined) {
        throw new Error(options.upstreamError)
      }
      return ""
    }
    if (args[0] === "push") {
      if (options.pushError !== undefined) {
        throw new Error(options.pushError)
      }
      return options.pushOutput ?? ""
    }
    return ""
  }
  return { exec, commands }
}

const porcelain = (flag: string, ref: string, summary: string) =>
  `To example.com:org/repo.git\n${flag}\tHEAD:${ref}\t${summary}\nDone`

describe("git_push", () => {
  it("pushes HEAD to the named branch with an explicit refspec", async () => {
    const { exec, commands } = pushExec({
      pushOutput: porcelain(" ", "refs/heads/feat/x", "1111111..2222222"),
    })
    const result = await invokeTool<Record<string, unknown>>(
      createGitPushTool(exec, "/fake"),
      { branch: "feat/x" },
    )
    expect(result.status).toBe("ok")
    expect(commands).toContain(`push --porcelain origin ${NEW_SHA}:refs/heads/feat/x`)
    expect(commands).toContain("rev-parse --verify 1111111^{commit}")
    if (result.status === "ok") {
      expect(result.data).toEqual({
        remote: "origin",
        ref: "refs/heads/feat/x",
        old_sha: OLD_SHA,
        new_sha: NEW_SHA,
        updated: true,
      })
    }
  })

  it("sets upstream on the named remote when requested", async () => {
    const { exec, commands } = pushExec({
      pushOutput: porcelain("*", "refs/heads/feat/x", "[new branch]"),
    })
    const result = await invokeTool<Record<string, unknown>>(
      createGitPushTool(exec, "/fake"),
      { setUpstream: true, branch: "feat/x", remote: "upstream" },
    )
    expect(commands).toContain(`push --porcelain upstream ${NEW_SHA}:refs/heads/feat/x`)
    expect(commands).toContain("branch --set-upstream-to=upstream/feat/x feat/x")
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toMatchObject({ remote: "upstream", old_sha: null, updated: true })
    }
  })

  it("reports a warning when the push lands but setting upstream fails", async () => {
    const { exec, commands } = pushExec({
      pushOutput: porcelain("*", "refs/heads/feat/x", "[new branch]"),
      upstreamError: "fatal: the requested upstream does not exist",
    })
    const result = await invokeTool<Record<string, unknown>>(
      createGitPushTool(exec, "/fake"),
      { setUpstream: true, branch: "feat/x" },
    )
    expect(commands).toContain(`push --porcelain origin ${NEW_SHA}:refs/heads/feat/x`)
    expect(commands).toContain("branch --set-upstream-to=origin/feat/x feat/x")
    if (result.status === "ok") {
      expect(result.data?.updated).toBe(true)
      expect(result.data?.warning).toContain("git branch --set-upstream-to=origin/feat/x feat/x")
    } else {
      expect.fail("expected success with a warning")
    }
  })

  it("reports an up-to-date push as not updated", async () => {
    const { exec } = pushExec({
      pushOutput: porcelain("=", "refs/heads/feat/x", "[up to date]"),
    })
    const result = await invokeTool<Record<string, unknown>>(
      createGitPushTool(exec, "/fake"),
      { branch: "feat/x" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toMatchObject({ old_sha: NEW_SHA, new_sha: NEW_SHA, updated: false })
    }
  })

  it("reports a null old_sha when the summary does not resolve", async () => {
    const { exec } = pushExec({
      pushOutput: porcelain(" ", "refs/heads/feat/x", "bad0000..2222222"),
    })
    const unparsed = await invokeTool<Record<string, unknown>>(
      createGitPushTool(exec, "/fake"),
      { branch: "feat/x" },
    )
    expect(unparsed.status).toBe("ok")
    expect(unparsed.data?.old_sha).toBeNull()
    const { exec: noLine } = pushExec({ pushOutput: "Done" })
    const missing = await invokeTool<Record<string, unknown>>(
      createGitPushTool(noLine, "/fake"),
      { branch: "feat/x" },
    )
    expect(missing.status).toBe("ok")
    expect(missing.data?.old_sha).toBeNull()
  })

  it("refuses when the checkout is on a different branch", async () => {
    const { exec, commands } = pushExec({ current: "main" })
    const result = await invokeTool(createGitPushTool(exec, "/fake"), { branch: "feat/x" })
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("BRANCH_MISMATCH")
      expect(result.message).toContain('branch "main"')
    }
    expect(commands.some((c) => c.startsWith("push"))).toBe(false)
  })

  it("distinguishes a git failure from a detached HEAD", async () => {
    const { exec, commands } = pushExec({ current: "HEAD", gitDirError: "fatal: not a git repository" })
    const result = await invokeTool(createGitPushTool(exec, "/fake"), { branch: "feat/x" })
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("BRANCH_MISMATCH")
      expect(result.message).toContain("could not be determined")
      expect(result.message).not.toContain("detached HEAD")
    }
    expect(commands.some((c) => c.startsWith("push"))).toBe(false)
  })

  it("rejects a missing or option-like branch as INVALID_INPUT", async () => {
    const { exec, commands } = pushExec({})
    for (const args of [
      {},
      { branch: "--all" },
      { branch: "a:b" },
      { branch: "HEAD" },
      { branch: "feat x" },
      { branch: "x", remote: "-r" },
      { branch: "x", remote: "/tmp/repo" },
      { branch: "x", remote: "." },
      { branch: "x", remote: ".." },
    ]) {
      const result = await invokeTool(createGitPushTool(exec, "/fake"), args)
      expect(result.status === "error" && result.code).toBe("INVALID_INPUT")
    }
    expect(commands).toEqual([])
  })

  it("returns failure on push error", async () => {
    const { exec } = pushExec({ pushError: "rejected" })
    const result = await invokeTool(createGitPushTool(exec, "/fake"), { branch: "feat/x" })
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_PUSH_ERROR")
    }
  })
})

describe("git_push_force_with_lease", () => {
  it("leases on the remote-tracking ref by default", async () => {
    const { exec, commands } = pushExec({
      pushOutput: porcelain("+", "refs/heads/feat/x", "1111111...2222222 (forced update)"),
    })
    const result = await invokeTool<Record<string, unknown>>(
      createGitPushForceWithLeaseTool(exec, "/fake"),
      { branch: "feat/x" },
    )
    expect(commands).toContain("rev-parse --verify refs/remotes/origin/feat/x")
    expect(commands).toContain(
      `push --porcelain --force-with-lease=refs/heads/feat/x --force-if-includes origin ${NEW_SHA}:refs/heads/feat/x`,
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toEqual({
        remote: "origin",
        ref: "refs/heads/feat/x",
        old_sha: OLD_SHA,
        new_sha: NEW_SHA,
        updated: true,
      })
    }
  })

  it("leases on an explicit expected_sha and remote", async () => {
    const { exec, commands } = pushExec({
      pushOutput: porcelain("+", "refs/heads/feat/x", "1111111...2222222 (forced update)"),
    })
    await invokeTool(createGitPushForceWithLeaseTool(exec, "/fake"), {
      branch: "feat/x",
      remote: "fork",
      expected_sha: "1111111",
    })
    expect(commands).toContain("rev-parse --verify 1111111^{commit}")
    expect(commands).toContain(
      `push --porcelain --force-with-lease=refs/heads/feat/x:${OLD_SHA} fork ${NEW_SHA}:refs/heads/feat/x`,
    )
  })

  it("leases on absence when there is no remote-tracking ref", async () => {
    const { exec, commands } = pushExec({
      trackingSha: null,
      pushOutput: porcelain("*", "refs/heads/feat/x", "[new branch]"),
    })
    const result = await invokeTool<Record<string, unknown>>(
      createGitPushForceWithLeaseTool(exec, "/fake"),
      { branch: "feat/x" },
    )
    expect(commands).toContain(
      `push --porcelain --force-with-lease=refs/heads/feat/x: origin ${NEW_SHA}:refs/heads/feat/x`,
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toMatchObject({ old_sha: null, updated: true })
    }
  })

  it("reports an up-to-date push as not updated", async () => {
    const { exec } = pushExec({
      pushOutput: porcelain("=", "refs/heads/feat/x", "[up to date]"),
    })
    const result = await invokeTool<Record<string, unknown>>(
      createGitPushForceWithLeaseTool(exec, "/fake"),
      { branch: "feat/x" },
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data).toMatchObject({ old_sha: NEW_SHA, updated: false })
    }
  })

  it("refuses a detached HEAD without pushing", async () => {
    const { exec, commands } = pushExec({ current: "HEAD" })
    const result = await invokeTool(createGitPushForceWithLeaseTool(exec, "/fake"), {
      branch: "feat/x",
    })
    if (result.status === "error") {
      expect(result.code).toBe("BRANCH_MISMATCH")
      expect(result.message).toContain("detached HEAD")
    } else {
      expect.fail("expected BRANCH_MISMATCH")
    }
    expect(commands.some((c) => c.startsWith("push"))).toBe(false)
  })

  it("distinguishes a git failure from a detached HEAD", async () => {
    const { exec, commands } = pushExec({ current: "HEAD", gitDirError: "fatal: not a git repository" })
    const result = await invokeTool(createGitPushForceWithLeaseTool(exec, "/fake"), {
      branch: "feat/x",
    })
    if (result.status === "error") {
      expect(result.code).toBe("BRANCH_MISMATCH")
      expect(result.message).toContain("could not be determined")
    } else {
      expect.fail("expected BRANCH_MISMATCH")
    }
    expect(commands.some((c) => c.startsWith("push"))).toBe(false)
  })

  it("refuses an expected_sha unknown locally as EXPECTED_SHA_UNKNOWN without pushing", async () => {
    const { exec, commands } = pushExec({})
    const result = await invokeTool(createGitPushForceWithLeaseTool(exec, "/fake"), {
      branch: "feat/x",
      expected_sha: "bad1234",
    })
    expect(result.status === "error" && result.code).toBe("EXPECTED_SHA_UNKNOWN")
    expect(commands.some((c) => c.startsWith("push"))).toBe(false)
  })

  it("rejects a malformed expected_sha or remote as INVALID_INPUT", async () => {
    const { exec, commands } = pushExec({})
    for (const args of [
      { branch: "feat/x", expected_sha: "not-a-sha" },
      { branch: "feat/x", remote: "/tmp/repo" },
      { branch: "feat/x", remote: "." },
      { branch: "feat/x", remote: ".." },
      { branch: "x y" },
    ]) {
      const result = await invokeTool(createGitPushForceWithLeaseTool(exec, "/fake"), args)
      expect(result.status === "error" && result.code).toBe("INVALID_INPUT")
    }
    expect(commands).toEqual([])
  })

  it("returns failure on force-push error", async () => {
    const { exec } = pushExec({ pushError: "stale info" })
    const result = await invokeTool(createGitPushForceWithLeaseTool(exec, "/fake"), {
      branch: "feat/x",
    })
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_PUSH_FORCE_ERROR")
    }
  })
})

describe("push tools against a real repository", () => {
  let root: string
  beforeEach(() => {
    root = mkdtempSync(join(tmpdir(), "uf-push-real-"))
  })
  afterEach(() => {
    rmSync(root, { recursive: true, force: true })
  })

  it("refuses a switched checkout, then force-pushes and reports SHAs (#947)", async () => {
    const remoteDir = join(root, "remote.git")
    const work = join(root, "work")
    execFileSync("git", ["init", "-q", "--bare", "-b", "main", remoteDir])
    execFileSync("git", ["init", "-q", "-b", "main", work])
    const git = (...args: string[]) => defaultGitExec(args, work)
    git("config", "user.email", "test@example.com")
    git("config", "user.name", "test")
    git("remote", "add", "origin", remoteDir)
    git("commit", "-q", "--allow-empty", "-m", "base")
    git("push", "-q", "origin", "main")
    git("checkout", "-q", "-b", "feat")
    git("commit", "-q", "--allow-empty", "-m", "one")

    const push = await invokeTool<GitPushData>(createGitPushTool(defaultGitExec, work), {
      branch: "feat",
      setUpstream: true,
    })
    const first = git("rev-parse", "HEAD")
    expect(push).toEqual(success({ remote: "origin", ref: "refs/heads/feat", old_sha: null, new_sha: first, updated: true }))
    expect(git("rev-parse", "--abbrev-ref", "feat@{u}")).toBe("origin/feat")

    // Rewrite history, then switch the checkout away as in the incident.
    git("commit", "-q", "--amend", "--allow-empty", "-m", "one (rebased)")
    const rewritten = git("rev-parse", "HEAD")
    git("checkout", "-q", "main")
    const forceTool = createGitPushForceWithLeaseTool(defaultGitExec, work)
    const refused = await invokeTool(forceTool, { branch: "feat" })
    expect(refused.status === "error" && refused.code).toBe("BRANCH_MISMATCH")

    git("checkout", "-q", "feat")
    const forced = await invokeTool<GitPushData>(forceTool, { branch: "feat", expected_sha: first })
    expect(forced).toEqual(success({ remote: "origin", ref: "refs/heads/feat", old_sha: first, new_sha: rewritten, updated: true }))
    expect(defaultGitExec(["rev-parse", "refs/heads/feat"], remoteDir)).toBe(rewritten)

    const noop = await invokeTool<GitPushData>(forceTool, { branch: "feat" })
    expect(noop.status).toBe("ok")
    expect(noop.data?.updated).toBe(false)

    git("commit", "-q", "--allow-empty", "-m", "two")
    const ff = await invokeTool<GitPushData>(createGitPushTool(defaultGitExec, work), { branch: "feat" })
    expect(ff.status).toBe("ok")
    expect(ff.data?.old_sha).toBe(rewritten)

    // A stale lease is rejected rather than overwriting the remote.
    git("commit", "-q", "--amend", "--allow-empty", "-m", "two (rebased)")
    const stale = await invokeTool(forceTool, { branch: "feat", expected_sha: first })
    expect(stale.status === "error" && stale.code).toBe("GIT_PUSH_FORCE_ERROR")
  })

  it("rejects a default-lease force-push after a fetch pulled in a collaborator's commit", async () => {
    const remoteDir = join(root, "remote.git")
    const work = join(root, "work")
    const other = join(root, "other")
    execFileSync("git", ["init", "-q", "--bare", "-b", "main", remoteDir])
    const setup = (dir: string) => {
      const run = (...args: string[]) => defaultGitExec(args, dir)
      run("config", "user.email", "test@example.com")
      run("config", "user.name", "test")
      return run
    }
    execFileSync("git", ["init", "-q", "-b", "main", work])
    const git = setup(work)
    git("remote", "add", "origin", remoteDir)
    git("commit", "-q", "--allow-empty", "-m", "base")
    git("push", "-q", "origin", "main")
    git("checkout", "-q", "-b", "feat")
    git("commit", "-q", "--allow-empty", "-m", "mine")
    git("push", "-q", "-u", "origin", "feat")
    // A same-name tag must not make the branch check ambiguous.
    git("tag", "feat")

    // A collaborator pushes to the shared head branch.
    execFileSync("git", ["clone", "-q", "-b", "feat", remoteDir, other])
    const collab = setup(other)
    collab("commit", "-q", "--allow-empty", "-m", "theirs")
    collab("push", "-q", "origin", "feat")
    const theirs = collab("rev-parse", "HEAD")

    // fix-ci/finale shape: a full fetch, a rebase that does not include
    // the collaborator's commit, then a force-push with the default lease.
    git("fetch", "-q", "origin")
    git("commit", "-q", "--amend", "--allow-empty", "-m", "mine (rebased)")
    const forceTool = createGitPushForceWithLeaseTool(defaultGitExec, work)
    const rejected = await invokeTool(forceTool, { branch: "feat" })
    expect(rejected.status === "error" && rejected.code).toBe("GIT_PUSH_FORCE_ERROR")
    expect(defaultGitExec(["rev-parse", "refs/heads/feat"], remoteDir)).toBe(theirs)

    // Once the collaborator's commit is integrated, the default lease passes.
    git("rebase", "-q", "origin/feat")
    const forced = await invokeTool<GitPushData>(forceTool, { branch: "feat" })
    expect(forced.status === "ok" && forced.data?.old_sha).toBe(theirs)
    expect(forced.status === "ok" && forced.data?.updated).toBe(true)
  })

  it("leases on an explicit expected_sha when no remote-tracking ref exists (fork shape)", async () => {
    const remoteDir = join(root, "remote.git")
    const work = join(root, "work")
    execFileSync("git", ["init", "-q", "--bare", "-b", "main", remoteDir])
    execFileSync("git", ["init", "-q", "-b", "main", work])
    const git = (...args: string[]) => defaultGitExec(args, work)
    git("config", "user.email", "test@example.com")
    git("config", "user.name", "test")
    git("commit", "-q", "--allow-empty", "-m", "base")
    git("push", "-q", remoteDir, "main:refs/heads/feat")
    const headSha = git("rev-parse", "HEAD")
    // The head remote is added after the push, so no tracking ref exists.
    git("remote", "add", "fork", remoteDir)
    git("checkout", "-q", "-b", "feat")
    git("commit", "-q", "--amend", "--allow-empty", "-m", "base (rebased)")
    const forceTool = createGitPushForceWithLeaseTool(defaultGitExec, work)

    const defaulted = await invokeTool(forceTool, { branch: "feat", remote: "fork" })
    expect(defaulted.status === "error" && defaulted.code).toBe("GIT_PUSH_FORCE_ERROR")
    const leased = await invokeTool<GitPushData>(forceTool, { branch: "feat", remote: "fork", expected_sha: headSha })
    expect(leased.status === "ok" && leased.data?.old_sha).toBe(headSha)
  })
})

describe("git_merge", () => {
  it("returns success with conflicted false on clean merge", async () => {
    const mockExec: GitExec = () => "Already up to date."
    const result = await invokeTool<{
      success: boolean
      conflicted: boolean
    }>(createGitMergeTool(mockExec, "/fake"), { ref: "main" })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.success).toBe(true)
      expect(result.data?.conflicted).toBe(false)
    }
  })

  it("detects conflicts and lists conflicting files", async () => {
    let callCount = 0
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      callCount++
      if (cmd.startsWith("merge")) {
        throw new Error("CONFLICT (content): Merge conflict in file.txt")
      }
      if (cmd.includes("--diff-filter=U")) {
        return "file.txt\nsrc/other.ts"
      }
      return ""
    }
    const result = await invokeTool<{
      success: boolean
      conflicted: boolean
      conflictingFiles: string[]
    }>(createGitMergeTool(mockExec, "/fake"), { ref: "feature" })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.success).toBe(false)
      expect(result.data?.conflicted).toBe(true)
      expect(result.data?.conflictingFiles).toStrictEqual([
        "file.txt",
        "src/other.ts",
      ])
    }
  })

  it("returns empty conflictingFiles when diff command also fails", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.startsWith("merge")) {
        throw new Error("CONFLICT in some file")
      }
      // Listing conflicts also fails
      throw new Error("not a git repository")
    }
    const result = await invokeTool<{
      success: boolean
      conflicted: boolean
      conflictingFiles: string[]
    }>(createGitMergeTool(mockExec, "/fake"), { ref: "feature" })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.conflicted).toBe(true)
      expect(result.data?.conflictingFiles).toStrictEqual([])
    }
  })

  it("returns failure for non-conflict errors", async () => {
    const mockExec: GitExec = () => {
      throw new Error("fatal: not a git repository")
    }
    const result = await invokeTool(
      createGitMergeTool(mockExec, "/fake"),
      { ref: "main" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_MERGE_ERROR")
    }
  })
})

describe("git_merge_abort", () => {
  it("executes git merge --abort", async () => {
    const commands: string[] = []
    const mockExec: GitExec = (args: string[]) => {
      commands.push(args.join(" "))
      return ""
    }
    const result = await invokeTool<{ success: boolean }>(
      createGitMergeAbortTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("ok")
    expect(commands[0]).toBe("merge --abort")
  })

  it("returns failure when no merge in progress", async () => {
    const mockExec: GitExec = () => {
      throw new Error("fatal: There is no merge to abort")
    }
    const result = await invokeTool(
      createGitMergeAbortTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_MERGE_ABORT_ERROR")
    }
  })
})

describe("git_rebase", () => {
  it("returns success with conflicted false on clean rebase", async () => {
    const mockExec: GitExec = () => "Successfully rebased"
    const result = await invokeTool<{
      success: boolean
      conflicted: boolean
    }>(createGitRebaseTool(mockExec, "/fake"), { ref: "main" })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.success).toBe(true)
      expect(result.data?.conflicted).toBe(false)
    }
  })

  it("detects conflicts and lists conflicting files", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.startsWith("rebase")) {
        throw new Error("CONFLICT (content): Merge conflict in src/app.ts")
      }
      if (cmd.includes("--diff-filter=U")) {
        return "src/app.ts"
      }
      return ""
    }
    const result = await invokeTool<{
      success: boolean
      conflicted: boolean
      conflictingFiles: string[]
    }>(createGitRebaseTool(mockExec, "/fake"), { ref: "main" })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.success).toBe(false)
      expect(result.data?.conflicted).toBe(true)
      expect(result.data?.conflictingFiles).toStrictEqual(["src/app.ts"])
    }
  })

  it("returns empty conflictingFiles when diff command also fails", async () => {
    const mockExec: GitExec = () => {
      throw new Error("conflict detected")
    }
    const result = await invokeTool<{
      success: boolean
      conflicted: boolean
      conflictingFiles: string[]
    }>(createGitRebaseTool(mockExec, "/fake"), { ref: "main" })
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.conflicted).toBe(true)
      expect(result.data?.conflictingFiles).toStrictEqual([])
    }
  })

  it("returns failure for non-conflict errors", async () => {
    const mockExec: GitExec = () => {
      throw new Error("fatal: not a git repository")
    }
    const result = await invokeTool(
      createGitRebaseTool(mockExec, "/fake"),
      { ref: "main" },
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_REBASE_ERROR")
    }
  })
})

describe("git_rebase_abort", () => {
  it("executes git rebase --abort", async () => {
    const commands: string[] = []
    const mockExec: GitExec = (args: string[]) => {
      commands.push(args.join(" "))
      return ""
    }
    const result = await invokeTool<{ success: boolean }>(
      createGitRebaseAbortTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("ok")
    expect(commands[0]).toBe("rebase --abort")
  })

  it("returns failure when no rebase in progress", async () => {
    const mockExec: GitExec = () => {
      throw new Error("fatal: No rebase in progress")
    }
    const result = await invokeTool(
      createGitRebaseAbortTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_REBASE_ABORT_ERROR")
    }
  })
})

describe("git_conflict_files", () => {
  it("lists conflicting files", async () => {
    const mockExec: GitExec = () => "file1.ts\nfile2.ts\n"
    const result = await invokeTool<{ files: string[] }>(
      createGitConflictFilesTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.files).toStrictEqual(["file1.ts", "file2.ts"])
    }
  })

  it("returns empty array when no conflicts", async () => {
    const mockExec: GitExec = () => ""
    const result = await invokeTool<{ files: string[] }>(
      createGitConflictFilesTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.files).toStrictEqual([])
    }
  })

  it("returns failure on error", async () => {
    const mockExec: GitExec = () => {
      throw new Error("not a git repo")
    }
    const result = await invokeTool(
      createGitConflictFilesTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_CONFLICT_FILES_ERROR")
    }
  })
})

describe("git_commit_no_edit", () => {
  it("commits and returns short SHA", async () => {
    const mockExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd === "commit --no-edit") return "merge commit created"
      if (cmd.includes("rev-parse --short")) return "abc1234"
      return ""
    }
    const result = await invokeTool<{ success: boolean; sha: string }>(
      createGitCommitNoEditTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("ok")
    if (result.status === "ok") {
      expect(result.data?.success).toBe(true)
      expect(result.data?.sha).toBe("abc1234")
    }
  })

  it("returns failure when nothing to commit", async () => {
    const mockExec: GitExec = () => {
      throw new Error("nothing to commit")
    }
    const result = await invokeTool(
      createGitCommitNoEditTool(mockExec, "/fake"),
      {},
    )
    expect(result.status).toBe("error")
    if (result.status === "error") {
      expect(result.code).toBe("GIT_COMMIT_NO_EDIT_ERROR")
    }
  })
})

// ---------------------------------------------------------------------------
// Terminal-write regression tests (Requirement 1, TC-006)
// ---------------------------------------------------------------------------

describe("terminal-write regression (Requirement 1)", () => {
  const throwingExec: GitExec = () => {
    throw new Error("simulated subprocess failure")
  }

  /**
   * Run the given invocations with console methods and stdio streams
   * spied and assert that no terminal writes occurred.
   */
  async function expectNoTerminalWrites(
    run: () => Promise<void>,
  ): Promise<void> {
    const spies = [
      vi.spyOn(console, "log").mockImplementation(() => {}),
      vi.spyOn(console, "error").mockImplementation(() => {}),
      vi.spyOn(console, "info").mockImplementation(() => {}),
      vi.spyOn(console, "warn").mockImplementation(() => {}),
      vi.spyOn(console, "debug").mockImplementation(() => {}),
      vi.spyOn(console, "trace").mockImplementation(() => {}),
      vi.spyOn(process.stdout, "write").mockImplementation(() => true),
      vi.spyOn(process.stderr, "write").mockImplementation(() => true),
    ]
    try {
      await run()
      for (const spy of spies) {
        expect(spy).not.toHaveBeenCalled()
      }
    } finally {
      for (const spy of spies) {
        spy.mockRestore()
      }
    }
  }

  it("git_fetch writes nothing to the terminal", async () => {
    const successExec: GitExec = () => ""
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitFetchTool(successExec, "/fake"), {
        remote: "origin",
        branch: "main",
      })
      await invokeTool(createGitFetchTool(throwingExec, "/fake"), {
        remote: "origin",
      })
    })
  })

  it("git_push writes nothing to the terminal", async () => {
    const successExec: GitExec = () => ""
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitPushTool(successExec, "/fake"), { branch: "x" })
      await invokeTool(createGitPushTool(throwingExec, "/fake"), { branch: "x" })
    })
  })

  it("git_push_force_with_lease writes nothing to the terminal", async () => {
    const successExec: GitExec = () => ""
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitPushForceWithLeaseTool(successExec, "/fake"), { branch: "x" })
      await invokeTool(
        createGitPushForceWithLeaseTool(throwingExec, "/fake"),
        { branch: "x" },
      )
    })
  })

  it("git_merge writes nothing to the terminal", async () => {
    const successExec: GitExec = () => "Already up to date."
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitMergeTool(successExec, "/fake"), {
        ref: "main",
      })
      await invokeTool(createGitMergeTool(throwingExec, "/fake"), {
        ref: "main",
      })
    })
  })

  it("git_merge_abort writes nothing to the terminal", async () => {
    const successExec: GitExec = () => ""
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitMergeAbortTool(successExec, "/fake"), {})
      await invokeTool(createGitMergeAbortTool(throwingExec, "/fake"), {})
    })
  })

  it("git_rebase writes nothing to the terminal", async () => {
    const successExec: GitExec = () => "Successfully rebased"
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitRebaseTool(successExec, "/fake"), {
        ref: "main",
      })
      await invokeTool(createGitRebaseTool(throwingExec, "/fake"), {
        ref: "main",
      })
    })
  })

  it("git_rebase_abort writes nothing to the terminal", async () => {
    const successExec: GitExec = () => ""
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitRebaseAbortTool(successExec, "/fake"), {})
      await invokeTool(createGitRebaseAbortTool(throwingExec, "/fake"), {})
    })
  })

  it("git_conflict_files writes nothing to the terminal", async () => {
    const successExec: GitExec = () => "file1.ts\nfile2.ts"
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitConflictFilesTool(successExec, "/fake"), {})
      await invokeTool(createGitConflictFilesTool(throwingExec, "/fake"), {})
    })
  })

  it("git_commit_no_edit writes nothing to the terminal", async () => {
    const successExec: GitExec = (args: string[]) => {
      const cmd = args.join(" ")
      if (cmd.includes("rev-parse --short")) return "abc1234"
      return ""
    }
    await expectNoTerminalWrites(async () => {
      await invokeTool(createGitCommitNoEditTool(successExec, "/fake"), {})
      await invokeTool(createGitCommitNoEditTool(throwingExec, "/fake"), {})
    })
  })
})

// ---------------------------------------------------------------------------
// Tool args schema exposure regression tests (fix-tool-args-schema-mismatch)
// ---------------------------------------------------------------------------

describe("tool args schema exposure", () => {
  // The plugin SDK's tool() contract only recognizes `args` holding a
  // zod raw shape; a legacy `parameters` key is silently ignored, which
  // leaves `args` undefined — Object.keys() then throws and these tests
  // fail. A dropped or renamed parameter fails the sorted comparison.
  // Constructing a definition never invokes execute, so the injected
  // exec stays unused.

  it("exposes checkpoint as a zod-args tool definition", () => {
    const definition = createCheckpointTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual([
      "command",
      "data",
      "human_decision_ref",
      "key",
      "phase",
      "spec_review_decisions",
      "step",
    ])
  })

  it("exposes get_progress as a zod-args tool definition", () => {
    const definition = createGetProgressTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual(["command", "key"])
  })

  it("exposes clear_progress as a zod-args tool definition", () => {
    const definition = createClearProgressTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual(["command", "key"])
  })

  it("exposes record_human_decision as a zod-args tool definition", () => {
    // DE-007 Layer 1 (synthetic-compaction-continue-prompt-rec task 2.3):
    // the registered argument set matches the documented {source,
    // question, answer, key} contract — callers supply only source,
    // question, and answer plus the optional key override; identity
    // fields (decision_id, recorded_at) are absent because the tool
    // machine-stamps them.
    const definition = createRecordHumanDecisionTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual([
      "answer",
      "key",
      "question",
      "source",
    ])
  })

  it("exposes relay_spec_review_gate as a zod-args tool definition", () => {
    // DE-007 Layer 1 (harden-spec-review-gate task 5.6): the registered
    // argument set matches the documented {command, key} contract.
    const definition = createRelaySpecReviewGateTool(branchExec, "/fake", {
      readText: async () => {
        throw new Error("unused in definition construction")
      },
    })

    expect(Object.keys(definition.args).sort()).toEqual(["command", "key"])
  })

  it("exposes normalize_model_name as a zod-args tool definition", () => {
    const definition = createNormalizeModelNameTool()

    expect(Object.keys(definition.args).sort()).toEqual(["rawModelId"])
  })

  it("exposes git_fetch as a zod-args tool definition", () => {
    const definition = createGitFetchTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual(["branch", "remote"])
  })

  it("exposes git_push as a zod-args tool definition", () => {
    const definition = createGitPushTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual(["branch", "remote", "setUpstream"])
  })

  it("exposes git_push_force_with_lease as a zod-args tool definition", () => {
    const definition = createGitPushForceWithLeaseTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual(["branch", "expected_sha", "remote"])
  })

  it("exposes git_merge as a zod-args tool definition", () => {
    const definition = createGitMergeTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual(["ref"])
  })

  it("exposes git_rebase as a zod-args tool definition", () => {
    const definition = createGitRebaseTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual(["ref"])
  })

  // Declared via zod before this change — kept as a guard so this tool
  // cannot regress to the legacy `parameters` key either.
  it("exposes the summary tool (persist compatibility factory) as a zod-args tool definition (future-regression guard)", () => {
    const definition = createPersistUnleashSummaryTool(branchExec, "/fake")

    expect(Object.keys(definition.args).sort()).toEqual([
      "change_name",
      "feature_dir",
      "howToVerify",
      "learnings_stored",
      "review_verdicts",
      "testResults",
      "tier",
      "whatWasBuilt",
    ])
  })
})

// ---------------------------------------------------------------------------
// estimateDelegationFootprint guard paths (DELEG-FR-001, compaction-storm
// task 3.1). The guarded command-body read is fail-closed: a rejection or
// read failure can never understate the delegation's prompt material,
// because every guard path returns the conservative default (cached
// prefix + the 1 MiB command-file cap over the byte-per-token divisor +
// material tokens). The seam is fully faked (no filesystem) — the
// fakeFootprintSeam pattern from unleash-delegate.test.ts extended with a
// configurable realpath and call recording, so tests can also assert
// which guard fired before the read was attempted.
// ---------------------------------------------------------------------------

describe("estimateDelegationFootprint guard paths (DELEG-FR-001, compaction-storm task 3.1)", () => {
  /** Fake repository root — the faked seams keep every path fictional. */
  const CWD = "/fake/project"

  /** Independent oracle for the documented 4-bytes-per-token estimate. */
  const tokensFor = (text: string): number =>
    Math.ceil(Buffer.byteLength(text, "utf8") / DELEGATION_BYTES_PER_TOKEN)

  /** Conservative default for the given material — what every guard path returns. */
  const conservativeFor = (material: string): number =>
    DELEGATION_CACHED_PREFIX_TOKENS + CONSERVATIVE_COMMAND_BODY_TOKENS + tokensFor(material)

  /**
   * Configurable footprint-estimator seam: serves reads from a files map
   * (ENOENT on misses, mirroring fakeFootprintSeam), delegates realpath to
   * an injectable resolver (identity by default — the fake root is already
   * symlink-free), and records every call so tests can pin guard ordering.
   */
  function recordingSeam(options: {
    readonly files?: Readonly<Record<string, string>>
    readonly resolveReal?: (path: string) => string | null
  } = {}): {
    readonly seams: FootprintEstimatorDependencies
    readonly readCalls: string[]
    readonly realpathCalls: string[]
  } {
    const readCalls: string[] = []
    const realpathCalls: string[] = []
    const files = options.files ?? {}
    const resolveReal = options.resolveReal ?? ((path: string) => path)
    const seams: FootprintEstimatorDependencies = {
      readText: async (path) => {
        readCalls.push(path)
        if (!(path in files)) {
          throw Object.assign(new Error(`ENOENT: no such file or directory, ${path}`), { code: "ENOENT" })
        }
        return files[path]
      },
      realpath: (path) => {
        realpathCalls.push(path)
        return resolveReal(path)
      },
    }
    return { seams, readCalls, realpathCalls }
  }

  // "Run the deploy." is 15 bytes = 4 tokens at 4 bytes/token.
  const MATERIAL = "Run the deploy."
  const COMMAND_PATH = "commands/deploy.md"
  const COMMAND_ABS = join(CWD, COMMAND_PATH)
  // 37 bytes = 10 tokens — small enough that the conservative default
  // (262,144 tokens) dwarfs the measured body, which is what makes the
  // fail-closed comparison in the read-failure test meaningful.
  const COMMAND_BODY = "# Deploy command\n\nRun the deployment."

  it("returns the conservative default and names the path when the command path escapes the root lexically", async () => {
    const { seams, readCalls, realpathCalls } = recordingSeam()

    const result = await estimateDelegationFootprint(CWD, "../outside.md", MATERIAL, seams)

    expect(result.tokens).toBe(conservativeFor(MATERIAL))
    expect(result.fallback).toBe(
      'command path "../outside.md" escapes the repository root; using the conservative default command-body footprint',
    )
    // The lexical guard rejects before any filesystem seam is consulted.
    expect(readCalls).toEqual([])
    expect(realpathCalls).toEqual([])
  })

  it("returns the conservative default when realpath resolves the target outside the real root (symlink escape)", async () => {
    const outside = "/elsewhere/deploy.md"
    const { seams, readCalls } = recordingSeam({
      resolveReal: (path) => (path === COMMAND_ABS ? outside : path),
    })

    const result = await estimateDelegationFootprint(CWD, COMMAND_PATH, MATERIAL, seams)

    expect(result.tokens).toBe(conservativeFor(MATERIAL))
    expect(result.fallback).toBe(
      `command path "${COMMAND_PATH}" resolves outside the repository root (symlink or unresolvable path); using the conservative default command-body footprint`,
    )
    // The symlink guard rejects before the command body is read.
    expect(readCalls).toEqual([])
  })

  it("returns the conservative default when realpath is unresolvable (null root or null target)", async () => {
    const nullRoot = recordingSeam({ resolveReal: () => null })
    const nullRootResult = await estimateDelegationFootprint(CWD, COMMAND_PATH, MATERIAL, nullRoot.seams)

    expect(nullRootResult.tokens).toBe(conservativeFor(MATERIAL))
    expect(nullRootResult.fallback).toBe(
      `command path "${COMMAND_PATH}" resolves outside the repository root (symlink or unresolvable path); using the conservative default command-body footprint`,
    )

    const nullTarget = recordingSeam({
      resolveReal: (path) => (path === CWD ? path : null),
    })
    const nullTargetResult = await estimateDelegationFootprint(CWD, COMMAND_PATH, MATERIAL, nullTarget.seams)

    expect(nullTargetResult.tokens).toBe(conservativeFor(MATERIAL))
    expect(nullTargetResult.fallback).toBe(
      `command path "${COMMAND_PATH}" resolves outside the repository root (symlink or unresolvable path); using the conservative default command-body footprint`,
    )
  })

  it("returns the conservative default carrying the error message on a read failure, never understating the measured footprint", async () => {
    const failed = await estimateDelegationFootprint(
      CWD,
      COMMAND_PATH,
      MATERIAL,
      recordingSeam().seams, // no files — the read throws ENOENT
    )

    expect(failed.tokens).toBe(conservativeFor(MATERIAL))
    expect(failed.fallback).toBe(
      `cannot read command body for footprint estimation: ENOENT: no such file or directory, ${COMMAND_ABS}; using the conservative default command-body footprint`,
    )
    // DE-001 fail-closed property: the guarded result equals the
    // conservative default for the same material and is never smaller —
    // neither than the default nor than a successful measurement of the
    // same command body would have been.
    expect(failed.tokens).toBeGreaterThanOrEqual(conservativeFor(MATERIAL))
    const measured = await estimateDelegationFootprint(
      CWD,
      COMMAND_PATH,
      MATERIAL,
      recordingSeam({ files: { [COMMAND_ABS]: COMMAND_BODY } }).seams,
    )
    expect(failed.tokens).toBeGreaterThanOrEqual(measured.tokens)
  })

  it("measures the command body from disk on the happy path", async () => {
    const { seams, readCalls, realpathCalls } = recordingSeam({ files: { [COMMAND_ABS]: COMMAND_BODY } })

    const result = await estimateDelegationFootprint(CWD, COMMAND_PATH, MATERIAL, seams)

    // Cached prefix (56,000) + command body (37 bytes = 10 tokens) +
    // material (15 bytes = 4 tokens), each measured directly.
    expect(result.tokens).toBe(DELEGATION_CACHED_PREFIX_TOKENS + tokensFor(COMMAND_BODY) + tokensFor(MATERIAL))
    expect(result.fallback).toBeNull()
    // The symlink guard runs before the read: root first, then the target.
    expect(realpathCalls).toEqual([CWD, COMMAND_ABS])
    expect(readCalls).toEqual([COMMAND_ABS])
  })

  it("counts only the cached prefix and material for prompt-only delegations", async () => {
    const { seams, readCalls, realpathCalls } = recordingSeam()

    const result = await estimateDelegationFootprint(CWD, undefined, MATERIAL, seams)

    expect(result.tokens).toBe(DELEGATION_CACHED_PREFIX_TOKENS + tokensFor(MATERIAL))
    expect(result.fallback).toBeNull()
    // Prompt-only delegations never touch the filesystem.
    expect(readCalls).toEqual([])
    expect(realpathCalls).toEqual([])
  })
})
