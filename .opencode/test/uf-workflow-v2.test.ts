// ---------------------------------------------------------------------------
// Cross-major checkpoint/progress file round-trip (openspec change
// port-uf-workflow-v1-v2, task 2.2; UF-FR-009 / design D3).
//
// D3: the checkpoint and progress files are written by shared cores, so a
// format fork between the v1 adapter (`server()` registry, `{output}`
// envelopes) and the v2 adapter (`Plugin.define` setup, `context.tool.
// transform` registrations, `{content}` envelopes) cannot exist. This
// suite proves it by driving the real adapter surfaces:
//
// - Two parallel scratch roots receive the identical logical write
//   sequence — one driven entirely through the v1 adapter, the other
//   entirely through the v2 adapter. Fake timers freeze every
//   machine-stamped timestamp and the node:crypto mock fixes
//   record_human_decision's machine-stamped decision_id, so the persisted
//   bytes are a pure function of the tool inputs.
// - Every write is read back through the OTHER adapter in the same root
//   (v1-write -> v2-read and v2-write -> v1-read), asserting the inner
//   JSON envelopes are byte-identical between majors and that a
//   cross-major read never rewrites or reformats the file (UF-FR-009:
//   resumable without a migration or reformatting step).
// - The two roots' files byte-compare, proving both majors persist the
//   same JSON format at the same on-disk paths.
//
// Surfaces covered (UF-FR-009):
// - state.json — checkpoint / get_progress / clear_progress
// - human-decisions.json — record_human_decision writes; relay_spec_
//   review_gate's escalated-advisory discharge logic reads
// - dispatch artifacts — read path: relay_spec_review_gate parsing
//   .uf/artifacts/dispatch/<correlation>.json
// - spec-review gate records — checkpoint spec_review_decisions writes;
//   relay_spec_review_gate and get_progress reads
// - artifact writers — write_unleash_summary and
//   write_feedback_triage_artifact (no in-plugin reader; the cross-major
//   write byte-equality plus envelope equality is the compatibility
//   proof, the readers live in uf-finale)
//
// No real `git`/`gh` runs. The registry binds defaultGitExec whose
// execFileSync is module-mocked to a fail-closed router (the
// golden-output-shape.test.ts pattern), and every state key is passed
// explicitly so git is exercised only where the tool has no key override
// (write_unleash_summary's branch-derived file name and the feedback
// artifact's progress-clear hook).
//
// Task 3.1 extends this suite with per-tool-group v2-path coverage; the
// registration surface (42 tools, input-schema parity) already lives in
// plugin-load-check.test.ts from task 2.1.
// ---------------------------------------------------------------------------

import { execFileSync } from "node:child_process"
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { dirname, join } from "node:path"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import type { PluginInput } from "@opencode-ai/plugin"

import { registerDeadline, unregisterDeadline } from "../lib/delegation-budget.js"
import { appendSpecReviewIterationToState, type ProgressState } from "../lib/progress-state.js"
import { DISPATCH_ARTIFACT_DIRECTORY } from "../lib/review-dispatch-artifact.js"
import { sanitizeSlug, specReviewFindingIds, type ToolResult } from "../lib/uf-workflow-types.js"
import UfWorkflowPlugin, {
  type RecordHumanDecisionData,
  type RelaySpecReviewGateData,
  TODO_TOOL_NAMES,
  todosDiagnostic,
  todosDiagnosticForHostTools,
} from "../plugins/uf-workflow/index.js"
import { withBun } from "./helpers/bun-runtime.js"
import { installSubprocessRouter } from "./helpers/subprocess-router.js"

// ---------------------------------------------------------------------------
// Module mocks (hoisted)
// ---------------------------------------------------------------------------

// defaultGitExec (execFileSync) is the only real-subprocess seam the
// registry-bound tools can reach; execFile covers the sibling-acquisition
// import. Unconfigured invocations throw so any unexpected shell-out
// surfaces as a loud test failure (golden-output-shape pattern).
vi.mock("node:child_process", () => ({
  execFileSync: vi.fn(),
  execFile: vi.fn(),
}))

// record_human_decision stamps a machine decision_id (UUID v4) into
// human-decisions.json. A fixed value keeps the persisted bytes a pure
// function of the tool inputs, so the adapter-driven roots byte-compare.
// All other crypto exports (randomBytes, createHash, ...) stay real.
const { FIXED_DECISION_ID } = vi.hoisted(() => ({
  FIXED_DECISION_ID: "8ef4f276-3333-4333-8333-333333333333",
}))

vi.mock("node:crypto", async (importOriginal) => {
  const actual = await importOriginal<typeof import("node:crypto")>()
  return {
    ...actual,
    randomUUID: () => FIXED_DECISION_ID,
  }
})

// ---------------------------------------------------------------------------
// Fixtures and constants
// ---------------------------------------------------------------------------

/** Frozen clock: every machine-stamped timestamp reads this instant. */
const FROZEN_NOW = new Date("2026-12-30T12:00:00.000Z")

/** Dispatch-artifact envelope timestamps (before FROZEN_NOW, so an escalated advisory recorded at FROZEN_NOW covers them). */
const ARTIFACT_TS = "2026-12-01T00:00:00.000Z"

/** Explicit state keys keep every state tool off git; slugs are derived below. */
const KEY_PLAIN = "opsx/roundtrip"
const KEY_RC = "opsx/roundtrip-rc"
const KEY_AWA = "opsx/roundtrip-awa"

/** Branch the mocked execFileSync reports (write_unleash_summary derives its file name from it). */
const SUMMARY_BRANCH = "opsx/roundtrip-artifacts"

const CORR_RC = "8ef4f276-1111-4111-8111-111111111111"
const CORR_AWA = "8ef4f276-2222-4222-8222-222222222222"

const MAJORS = ["v1", "v2"] as const
type Major = (typeof MAJORS)[number]

/** One dispatch-artifact finding (payload.findings entry). */
interface ArtifactFinding {
  readonly severity: string
  readonly category: string
  readonly description: string
  readonly root_cause: string
  readonly file: string
  readonly line: number
}

const RC_FINDINGS: readonly ArtifactFinding[] = [
  {
    severity: "HIGH",
    category: "correctness",
    description: "Round-trip high finding one of the REQUEST CHANGES fixture",
    root_cause: "Fixture finding backing the gate-record read path",
    file: "src/roundtrip-a.ts",
    line: 1,
  },
  {
    severity: "MEDIUM",
    category: "correctness",
    description: "Round-trip medium finding two of the REQUEST CHANGES fixture",
    root_cause: "Fixture finding backing the gate-record read path",
    file: "src/roundtrip-b.ts",
    line: 2,
  },
]

const AWA_FINDINGS: readonly ArtifactFinding[] = [
  {
    severity: "MEDIUM",
    category: "advisory-relay",
    description: "Round-trip advisory one of the escalated-advisory fixture",
    root_cause: "Consolidated as an advisory without a relayed human decision",
    file: "specs/roundtrip-advisory-1.md",
    line: 1,
  },
  {
    severity: "LOW",
    category: "advisory-relay",
    description: "Round-trip advisory two of the escalated-advisory fixture",
    root_cause: "Consolidated as an advisory without a relayed human decision",
    file: "specs/roundtrip-advisory-2.md",
    line: 2,
  },
]

/** write_unleash_summary input (openspec tier requires feature_dir). */
const UNLEASH_SUMMARY_INPUT = {
  change_name: "port-uf-workflow-v1-v2",
  tier: "openspec",
  feature_dir: "openspec/changes/port-uf-workflow-v1-v2/",
  review_verdicts: { spec_review: { verdict: "APPROVE", iterations: 1 } },
  learnings_stored: [],
  whatWasBuilt:
    "The uf-workflow plugin's dual-entry port: one shared 42-tool registry behind the v1 server() and v2 transform adapters.",
  howToVerify: "cd .opencode && npx vitest run",
  testResults: "Round-trip suite green alongside the existing v1 suite.",
} as const

/** write_feedback_triage_artifact input: one accepted review item, no replies_result. */
const FEEDBACK_TRIAGE_INPUT = {
  pr_number: 42,
  pr_url: "https://github.com/unbound-force/unbound-force/pull/42",
  branch: SUMMARY_BRANCH,
  commit: "abc1234",
  backlog_item_id: "PR-42",
  dispatch_correlation_id: CORR_RC,
  items: [
    {
      comment_kind: "review",
      comment_id: 11,
      thread_id: "T11",
      reviewer: "alice",
      reviewer_role: "maintainer",
      file: null,
      line: null,
      classification: "data-driven",
      tier: 1,
      evidence: ["the round-trip fixture item"],
      recommendation: "accept",
      decision: "accept",
      decision_reasoning: "accepted for the cross-major round-trip",
      commit_sha: null,
      divisor_agents_used: ["divisor-guard"],
      tier2_unavailable: false,
      conflict_flag: false,
    },
  ],
} as const

// ---------------------------------------------------------------------------
// Shared test infrastructure
// ---------------------------------------------------------------------------

/** Scratch roots tracked for afterEach cleanup. */
const trackedRoots: string[] = []

/** Create an empty scratch root tracked for cleanup. */
function makeRoot(): string {
  const root = mkdtempSync(join(tmpdir(), "uf-rt-"))
  trackedRoots.push(root)
  return root
}

/** Write one file inside a root, creating parent directories. */
function writeIn(root: string, relativePath: string, contents: string): void {
  const target = join(root, relativePath)
  mkdirSync(dirname(target), { recursive: true })
  writeFileSync(target, contents, "utf8")
}

/** Relative state.json path for a key and command (mirrors statePath). */
function stateFileRel(key: string, command: string): string {
  return join(".uf", "progress", sanitizeSlug(key), `${sanitizeSlug(command)}.json`)
}

/** Relative human-decisions.json path for a key (mirrors humanDecisionsPath). */
function humanDecisionsRel(key: string): string {
  return join(".uf", "progress", sanitizeSlug(key), "human-decisions.json")
}

/**
 * Render one review-dispatch artifact envelope (the format
 * relay_spec_review_gate parses from .uf/artifacts/dispatch/). The
 * fixture is identical bytes in every root, so the artifact read path
 * compares across majors and across roots.
 */
function dispatchArtifactJson(
  correlationId: string,
  branch: string,
  verdict: string,
  findings: readonly ArtifactFinding[],
): string {
  return JSON.stringify({
    artifact_type: "review-dispatch",
    schema_version: "1.0.0",
    timestamp: ARTIFACT_TS,
    context: {
      branch,
      commit: "b".repeat(40),
      correlation_id: correlationId,
      workflow_id: "uf.review-council",
    },
    payload: {
      command: "review-council",
      mode: "specs",
      full: false,
      input_context: {
        kind: "pr",
        pr_number: 42,
        base_ref: "main",
        base_sha: "a".repeat(40),
        head_ref: branch,
        head_sha: "b".repeat(40),
      },
      change_profile: {
        kind: "diff",
        lines: 24,
        files: 2,
        components: 1,
        security_sensitive: false,
        user_facing: false,
        categories: ["standard"],
        tier: "standard",
      },
      plan_version: 1,
      plan: [],
      runs: [],
      coverage: { preflight_verdict: "PASS", checks_total: 1, checks_passed: 1 },
      findings: findings.map((finding) => ({
        severity: finding.severity,
        category: finding.category,
        description: finding.description,
        root_cause: finding.root_cause,
        file: finding.file,
        line: finding.line,
        action: "act-now",
        value_reason: "round-trip fixture",
        effort: "S",
        run_ids: ["run-1"],
      })),
      advisories: [],
      proposals: [],
      verdict,
      verdict_reason: "Round-trip fixture verdict",
      run_counts: { total: 1, success: 1, failed: 0, skipped: 0, budget_skipped: 0, limit_skipped: 0, cancelled: 0 },
      workflow_result: { kind: "council", value: verdict },
      correlation_id: correlationId,
    },
  })
}

/**
 * Seed one spec-review gate scenario (the shared write surface
 * consolidate_dispatch uses): the dispatch artifact first, then the
 * matching iteration — the shared core records the iteration with the
 * frozen clock, and the matching correlation keeps it a single
 * iteration against the healing pass.
 */
function seedGate(
  root: string,
  correlationId: string,
  key: string,
  verdict: string,
  findings: readonly ArtifactFinding[],
): void {
  writeIn(
    root,
    join(DISPATCH_ARTIFACT_DIRECTORY, `${correlationId}.json`),
    dispatchArtifactJson(correlationId, key, verdict, findings),
  )
  appendSpecReviewIterationToState(root, key, {
    verdict,
    correlation_id: correlationId,
    finding_count: findings.length,
    finding_ids: specReviewFindingIds(findings.length),
  })
}

/** Configure execFileSync: report SUMMARY_BRANCH for the branch probe, fail closed on anything else. */
function installGitRouter(): void {
  vi.mocked(execFileSync).mockReset()
  vi.mocked(execFileSync).mockImplementation(((command: string, args: readonly string[]) => {
    const invocation = `${command} ${args.join(" ")}`
    if (invocation === "git rev-parse --abbrev-ref HEAD") return SUMMARY_BRANCH
    throw new Error(`unexpected subprocess invocation: ${invocation}`)
  }) as unknown as typeof execFileSync)
}

beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(FROZEN_NOW)
  installGitRouter()
})

afterEach(() => {
  vi.useRealTimers()
  for (const root of trackedRoots.splice(0)) rmSync(root, { recursive: true, force: true })
})

// ---------------------------------------------------------------------------
// Adapter drivers — the real registration surfaces of both majors
// ---------------------------------------------------------------------------

/** Runtime view of one v1-registered tool (server() registry entry). */
interface V1Tool {
  readonly execute: (
    args: Record<string, unknown>,
    context: Record<string, unknown>,
  ) => Promise<{ readonly output: string } | string>
}

/** Runtime view of one v2-registered tool (transform registration). */
interface V2Tool {
  readonly name: string
  readonly input: unknown
  readonly execute: (
    rawInput: unknown,
    callContext: Record<string, unknown>,
  ) => Promise<{ readonly content: string }>
}

/** Both majors' tool maps against one root. */
interface Adapters {
  readonly v1: Record<string, V1Tool>
  readonly v2: Record<string, V2Tool>
}

/** Minimal per-call context the shared cores read on v1. */
function v1CallContext(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    sessionID: "roundtrip-session-v1",
    messageID: "roundtrip-message-v1",
    agent: "build",
    directory: "/workspace",
    worktree: "/workspace",
    abort: new AbortController().signal,
    metadata: () => undefined,
    ask: (() => {
      throw new Error("permission prompts are not used")
    }) as unknown as () => never,
    ...overrides,
  }
}

/** Minimal per-call context the v2 wrapper adapts onto the v1 shape. */
function v2CallContext(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    sessionID: "roundtrip-session-v2",
    messageID: "roundtrip-message-v2",
    agent: "build",
    signal: new AbortController().signal,
    ...overrides,
  }
}

/**
 * Configurable v2 host-domain fakes for loadAdapters (task 3.1). The
 * defaults reproduce the task-2.2 fake context exactly; each option
 * swaps in one seam the todos diagnostic or the session-bound tools
 * read.
 */
interface FakeV2HostOptions {
  /**
   * Effective names the host tool.list() reports. Undefined (the
   * default) leaves the list method off the fake tool domain — the
   * pre-diagnostic setup shape whose detection fails open to null.
   */
  readonly hostTools?: readonly string[]
  /** tool.list() rejects instead of returning (the fail-open branch). */
  readonly listThrows?: boolean
  /** v2 session domain; defaults to the bare task-2.2 fake. */
  readonly session?: Record<string, unknown>
}

/**
 * Load both majors' registries against one root: the v1 server()
 * registration and the v2 setup() transform registration, the same two
 * entry points the OpenCode hosts drive. Both must expose the same tool
 * set — one registry, two adapters (D2).
 */
async function loadAdapters(root: string, options: FakeV2HostOptions = {}): Promise<Adapters> {
  const v1Hooks = await withBun(() =>
    UfWorkflowPlugin.server({
      directory: root,
      worktree: root,
      client: {} as PluginInput["client"],
    } as PluginInput),
  )
  const v1 = (v1Hooks.tool ?? {}) as unknown as Record<string, V1Tool>

  const registered: V2Tool[] = []
  // The fake tool domain carries the transform registration plus, when
  // the test configures one, a host tool list for the todos-diagnostic
  // probe (UF-FR-010 / D4). Without options the domain has no list
  // method, so detectTodosDiagnosticV2 fails open to null — the exact
  // shape every task-2.2 test drove.
  const fakeTool: Record<string, unknown> = {
    transform: async (mutate: {
      add: (info: V2Tool) => void
    }): Promise<{ dispose: () => Promise<void> }> => {
      mutate({
        add: (info) => {
          registered.push(info)
        },
      })
      return { dispose: async () => {} }
    },
  }
  if (options.listThrows === true) {
    fakeTool.list = async (): Promise<never> => {
      throw new Error("host tool list is unavailable")
    }
  } else if (options.hostTools !== undefined) {
    const hostTools = options.hostTools
    fakeTool.list = async (): Promise<Array<{ readonly name: string }>> =>
      hostTools.map((name) => ({ name }))
  }
  const fakeV2Context = {
    location: { directory: root },
    session: options.session ?? {},
    model: undefined,
    tool: fakeTool,
  }
  const v2Entry = UfWorkflowPlugin as unknown as {
    readonly id: string
    readonly setup: (context: unknown) => Promise<() => Promise<void>>
  }
  expect(v2Entry.id).toBe("uf-workflow")
  await withBun(() => v2Entry.setup(fakeV2Context))
  const v2 = Object.fromEntries(registered.map((tool) => [tool.name, tool])) as Record<string, V2Tool>

  // One registry, two adapters: the same tool set on both majors.
  expect(Object.keys(v2).sort()).toEqual(Object.keys(v1).sort())
  return { v1, v2 }
}

/**
 * Execute one tool through one major's adapter and return the inner
 * envelope string — v1's `output` or v2's `content`. The two strings are
 * directly comparable: the wrapper must not alter the envelope.
 * `contextOverrides` replaces per-call context fields (sessionID,
 * messageID, signal) for the seam tests that pin them.
 */
async function callRaw(
  adapters: Adapters,
  major: Major,
  name: string,
  args: Record<string, unknown>,
  contextOverrides: Record<string, unknown> = {},
): Promise<string> {
  if (major === "v1") {
    const tool = adapters.v1[name]
    if (tool === undefined) throw new Error(`v1 tool ${name} is not registered`)
    const result = await tool.execute(args, v1CallContext(contextOverrides))
    return typeof result === "string" ? result : result.output
  }
  const tool = adapters.v2[name]
  if (tool === undefined) throw new Error(`v2 tool ${name} is not registered`)
  const result = await tool.execute(args, v2CallContext(contextOverrides))
  return result.content
}

/** Parse an envelope string and assert it is the ok branch. */
function expectOk<T>(raw: string): ToolResult<T> {
  const envelope = JSON.parse(raw) as ToolResult<T>
  expect(envelope.status, `expected ok envelope, received: ${raw}`).toBe("ok")
  return envelope
}

/** The other major: the cross-major read driver. */
function otherMajor(major: Major): Major {
  return major === "v1" ? "v2" : "v1"
}

// ---------------------------------------------------------------------------
// Round-trip scenarios
// ---------------------------------------------------------------------------

describe("cross-major checkpoint/progress file round-trip (UF-FR-009 / D3)", () => {
  it("state.json: checkpoint writes on one major read back identically on the other, in both directions", async () => {
    const roots: Record<Major, string> = { v1: makeRoot(), v2: makeRoot() }
    const stateRel = stateFileRel(KEY_PLAIN, "uf.review-council")
    const writes: Record<Major, string[]> = { v1: [], v2: [] }
    const reads: Record<Major, string> = { v1: "", v2: "" }

    for (const major of MAJORS) {
      const root = roots[major]
      const adapters = await loadAdapters(root)
      const other = otherMajor(major)

      // Writes through this major's adapter (data merge + step append
      // make the state non-trivial).
      writes[major] = [
        await callRaw(adapters, major, "checkpoint", {
          command: "uf.review-council",
          step: "plan",
          key: KEY_PLAIN,
          data: JSON.stringify({ theme: "cross-major round-trip" }),
        }),
        await callRaw(adapters, major, "checkpoint", {
          command: "uf.review-council",
          step: "tasks",
          key: KEY_PLAIN,
        }),
      ]
      for (const raw of writes[major]) expectOk<ProgressState>(raw)

      // Cross-major read: the other major must see the same state, and
      // both majors' read envelopes must be byte-identical strings.
      const viaOther = await callRaw(adapters, other, "get_progress", {
        command: "uf.review-council",
        key: KEY_PLAIN,
      })
      const viaSame = await callRaw(adapters, major, "get_progress", {
        command: "uf.review-council",
        key: KEY_PLAIN,
      })
      expect(viaOther).toBe(viaSame)
      reads[major] = viaOther

      // The read envelope's state equals the persisted bytes exactly.
      const progress = expectOk<ProgressState>(viaOther)
      const persisted = JSON.parse(readFileSync(join(root, stateRel), "utf8")) as ProgressState
      expect(progress.data).toStrictEqual(persisted)
      expect(progress.data?.completed_steps).toEqual(["plan", "tasks"])
      expect(progress.data?.current_step).toBe("tasks")
      expect((progress.data?.data as Record<string, unknown> | undefined)?.theme).toBe(
        "cross-major round-trip",
      )

      // A cross-major read must not rewrite or reformat the file.
      const before = readFileSync(join(root, stateRel), "utf8")
      await callRaw(adapters, other, "get_progress", { command: "uf.review-council", key: KEY_PLAIN })
      expect(readFileSync(join(root, stateRel), "utf8")).toBe(before)
    }

    // Write and read envelopes are identical across majors (v1-write dir
    // vs v2-write dir) — the inner JSON envelope never forks.
    expect(writes.v1).toEqual(writes.v2)
    expect(reads.v1).toBe(reads.v2)

    // The persisted bytes are identical across the two roots.
    expect(readFileSync(join(roots.v1, stateRel), "utf8")).toBe(
      readFileSync(join(roots.v2, stateRel), "utf8"),
    )

    // Cross-major delete: the other major clears the state (clear
    // happens through the read major, not the write major).
    for (const major of MAJORS) {
      const root = roots[major]
      const adapters = await loadAdapters(root)
      const cleared = expectOk<{ cleared: boolean }>(
        await callRaw(adapters, otherMajor(major), "clear_progress", {
          command: "uf.review-council",
          key: KEY_PLAIN,
        }),
      )
      expect(cleared.data?.cleared).toBe(true)
      expect(existsSync(join(root, stateRel))).toBe(false)
      const gone = expectOk<ProgressState | null>(
        await callRaw(adapters, major, "get_progress", {
          command: "uf.review-council",
          key: KEY_PLAIN,
        }),
      )
      expect(gone.data).toBeNull()
    }
  })

  it("spec-review gate records and dispatch artifacts: decisions written on one major relay identically on the other", async () => {
    const roots: Record<Major, string> = { v1: makeRoot(), v2: makeRoot() }
    const stateRel = stateFileRel(KEY_RC, "uf.unleash")
    const pausedRelays: Record<Major, string> = { v1: "", v2: "" }
    const adjudications: Record<Major, string> = { v1: "", v2: "" }
    const decidedRelays: Record<Major, string> = { v1: "", v2: "" }

    for (const major of MAJORS) {
      const root = roots[major]
      // Identical fixture seeding in both roots (shared core, frozen clock).
      seedGate(root, CORR_RC, KEY_RC, "REQUEST CHANGES", RC_FINDINGS)
      const adapters = await loadAdapters(root)
      const other = otherMajor(major)

      // Pre-decision: both majors read the same paused gate — the
      // dispatch-artifact read path plus the gate-record read path.
      const pausedViaWrite = await callRaw(adapters, major, "relay_spec_review_gate", {
        command: "uf.unleash",
        key: KEY_RC,
      })
      const pausedViaRead = await callRaw(adapters, other, "relay_spec_review_gate", {
        command: "uf.unleash",
        key: KEY_RC,
      })
      expect(pausedViaWrite).toBe(pausedViaRead)
      pausedRelays[major] = pausedViaRead
      const paused = expectOk<RelaySpecReviewGateData>(pausedViaRead)
      expect(paused.data?.gate_paused).toBe(true)
      expect(paused.data?.undecided_finding_ids).toEqual(["1", "2"])
      expect(paused.data?.relay).toContain(RC_FINDINGS[0].description)
      expect(paused.data?.relay).toContain(`(${RC_FINDINGS[0].file}:${RC_FINDINGS[0].line})`)

      // Adjudicate through the write major: checkpoint's
      // spec_review_decisions is the gate-record write surface (step
      // "plan" is in the HARDEN-002 gate allowlist).
      adjudications[major] = await callRaw(adapters, major, "checkpoint", {
        command: "uf.unleash",
        step: "plan",
        key: KEY_RC,
        spec_review_decisions: [
          {
            finding_id: "1",
            decision: "apply",
            fix_reference: "specs/uf-workflow/spec.md UF-FR-009 cross-major resume",
          },
          {
            finding_id: "2",
            decision: "override",
            reason: "accepted: duplicate of finding 1 in the round-trip fixture",
          },
        ],
      })
      expectOk<ProgressState>(adjudications[major])

      // The other major reads the decided gate from the same files.
      decidedRelays[major] = await callRaw(adapters, other, "relay_spec_review_gate", {
        command: "uf.unleash",
        key: KEY_RC,
      })
      const decided = expectOk<RelaySpecReviewGateData>(decidedRelays[major])
      expect(decided.data?.gate_paused).toBe(false)
      expect(decided.data?.relay).toBeNull()
      expect(decided.data?.iteration).toBe(1)
      expect(decided.data?.verdict).toBe("REQUEST CHANGES")
      expect(decided.data?.correlation_id).toBe(CORR_RC)
      expect(decided.data?.finding_count).toBe(2)
      expect(decided.data?.undecided_finding_ids).toEqual([])

      // get_progress through the other major returns the healed state:
      // the step checkpoint plus the record with its decision set.
      const progress = expectOk<ProgressState>(
        await callRaw(adapters, other, "get_progress", { command: "uf.unleash", key: KEY_RC }),
      )
      expect(progress.data?.completed_steps).toEqual(["plan"])
      const record = (progress.data?.data as Record<string, unknown> | undefined)?.["spec-review"] as
        | {
            decisions?: { decisions?: readonly { finding_id: string; decision: string }[] }
            overrides?: readonly { finding_id: string; reason: string }[]
          }
        | undefined
      expect(record?.decisions?.decisions).toEqual([
        { finding_id: "1", decision: "apply", fix_reference: "specs/uf-workflow/spec.md UF-FR-009 cross-major resume" },
        { finding_id: "2", decision: "override", reason: "accepted: duplicate of finding 1 in the round-trip fixture" },
      ])
      expect(record?.overrides).toEqual([
        { finding_id: "2", reason: "accepted: duplicate of finding 1 in the round-trip fixture" },
      ])

      // The cross-major reads left the file untouched (the healing pass
      // had nothing unrecorded to write back).
      const before = readFileSync(join(root, stateRel), "utf8")
      await callRaw(adapters, other, "get_progress", { command: "uf.unleash", key: KEY_RC })
      await callRaw(adapters, other, "relay_spec_review_gate", { command: "uf.unleash", key: KEY_RC })
      expect(readFileSync(join(root, stateRel), "utf8")).toBe(before)
    }

    // Envelopes identical across majors.
    expect(pausedRelays.v1).toBe(pausedRelays.v2)
    expect(adjudications.v1).toBe(adjudications.v2)
    expect(decidedRelays.v1).toBe(decidedRelays.v2)

    // The persisted gate-record state is identical across the two roots.
    expect(readFileSync(join(roots.v1, stateRel), "utf8")).toBe(
      readFileSync(join(roots.v2, stateRel), "utf8"),
    )
  })

  it("human-decisions.json: a decision recorded on one major discharges the relay on the other", async () => {
    const roots: Record<Major, string> = { v1: makeRoot(), v2: makeRoot() }
    const decisionsRel = humanDecisionsRel(KEY_AWA)
    const stateRel = stateFileRel(KEY_AWA, "uf.unleash")
    const pausedRelays: Record<Major, string> = { v1: "", v2: "" }
    const recorded: Record<Major, string> = { v1: "", v2: "" }
    const advancements: Record<Major, string> = { v1: "", v2: "" }
    const discharged: Record<Major, string> = { v1: "", v2: "" }

    for (const major of MAJORS) {
      const root = roots[major]
      seedGate(root, CORR_AWA, KEY_AWA, "APPROVE WITH ADVISORIES", AWA_FINDINGS)
      const adapters = await loadAdapters(root)
      const other = otherMajor(major)

      // The AWA latest pauses the relay on both majors — artifact-sourced
      // advisory list, no per-finding adjudication.
      const pausedViaWrite = await callRaw(adapters, major, "relay_spec_review_gate", {
        command: "uf.unleash",
        key: KEY_AWA,
      })
      const pausedViaRead = await callRaw(adapters, other, "relay_spec_review_gate", {
        command: "uf.unleash",
        key: KEY_AWA,
      })
      expect(pausedViaWrite).toBe(pausedViaRead)
      pausedRelays[major] = pausedViaRead
      const paused = expectOk<RelaySpecReviewGateData>(pausedViaRead)
      expect(paused.data?.gate_paused).toBe(true)
      expect(paused.data?.verdict).toBe("APPROVE WITH ADVISORIES")
      expect(paused.data?.relay).toContain("escalated advisory (SYNTH-004)")
      expect(paused.data?.relay).toContain(AWA_FINDINGS[0].description)

      // record_human_decision through the write major: the only in-plugin
      // write surface of human-decisions.json.
      recorded[major] = await callRaw(adapters, major, "record_human_decision", {
        source: "question-tool",
        question: "Proceed past the escalated advisory consolidating the round-trip fixture?",
        answer: "Yes — the advisories are fixture content; proceed to implement.",
        key: KEY_AWA,
      })
      const entry = expectOk<RecordHumanDecisionData>(recorded[major])
      expect(entry.data?.decision_id).toBe(FIXED_DECISION_ID)
      expect(entry.data?.recorded_at).toBe(FROZEN_NOW.toISOString())

      // The advancement checkpoint cites the decision id through the same
      // major (SYNTH-004: the hold accepts a recorded covering ref and
      // stamps it into the state as provenance).
      advancements[major] = await callRaw(adapters, major, "checkpoint", {
        command: "uf.unleash",
        step: "implement",
        key: KEY_AWA,
        human_decision_ref: FIXED_DECISION_ID,
      })
      expectOk<ProgressState>(advancements[major])

      // The other major's relay discharge logic reads BOTH
      // state.data.human_decision_ref and human-decisions.json
      // (escalatedAdvisoryDischarged) — the cross-major read of the
      // human-decision record.
      discharged[major] = await callRaw(adapters, other, "relay_spec_review_gate", {
        command: "uf.unleash",
        key: KEY_AWA,
      })
      const relay = expectOk<RelaySpecReviewGateData>(discharged[major])
      expect(relay.data?.gate_paused).toBe(false)
      expect(relay.data?.relay).toBeNull()
      expect(relay.data?.verdict).toBe("APPROVE WITH ADVISORIES")
      expect(relay.data?.correlation_id).toBe(CORR_AWA)

      // get_progress through the other major shows the stamped
      // provenance and the recorded step.
      const progress = expectOk<ProgressState>(
        await callRaw(adapters, other, "get_progress", { command: "uf.unleash", key: KEY_AWA }),
      )
      expect(progress.data?.completed_steps).toEqual(["implement"])
      expect(
        (progress.data?.data as Record<string, unknown> | undefined)?.human_decision_ref,
      ).toBe(FIXED_DECISION_ID)
    }

    // Envelopes identical across majors.
    expect(pausedRelays.v1).toBe(pausedRelays.v2)
    expect(recorded.v1).toBe(recorded.v2)
    expect(advancements.v1).toBe(advancements.v2)
    expect(discharged.v1).toBe(discharged.v2)

    // The persisted human-decision record and the uf.unleash state are
    // identical across the two roots.
    expect(readFileSync(join(roots.v1, decisionsRel), "utf8")).toBe(
      readFileSync(join(roots.v2, decisionsRel), "utf8"),
    )
    expect(readFileSync(join(roots.v1, stateRel), "utf8")).toBe(
      readFileSync(join(roots.v2, stateRel), "utf8"),
    )
  })

  it("artifact writers: write_unleash_summary and write_feedback_triage_artifact persist byte-identical files through both majors", async () => {
    const roots: Record<Major, string> = { v1: makeRoot(), v2: makeRoot() }
    const summaryRel = join(".uf", "artifacts", "unleash-summary", `${sanitizeSlug(SUMMARY_BRANCH)}.json`)
    const triageRel = join(".uf", "artifacts", "feedback-triage", "pr-42-round-1.json")
    const summaries: Record<Major, string> = { v1: "", v2: "" }
    const triages: Record<Major, string> = { v1: "", v2: "" }

    for (const major of MAJORS) {
      const adapters = await loadAdapters(roots[major])

      // write_unleash_summary derives its file name from the mocked git
      // branch; the payload itself is input-driven plus the frozen
      // server-stamped timestamp.
      summaries[major] = await callRaw(
        adapters,
        major,
        "write_unleash_summary",
        UNLEASH_SUMMARY_INPUT as unknown as Record<string, unknown>,
      )
      expectOk<{ path: string; bytes: number; branch: string }>(summaries[major])

      // write_feedback_triage_artifact renders round 1 (fresh store) and
      // clears the (absent, idempotent) uf.address-feedback state through
      // the branch-keyed path.
      triages[major] = await callRaw(
        adapters,
        major,
        "write_feedback_triage_artifact",
        FEEDBACK_TRIAGE_INPUT as unknown as Record<string, unknown>,
      )
      expectOk<{ path: string; round: number; bytes: number }>(triages[major])
    }

    // The persisted bytes are identical across the two roots — both
    // majors write the same artifact format at the same relative paths.
    expect(readFileSync(join(roots.v1, summaryRel), "utf8")).toBe(
      readFileSync(join(roots.v2, summaryRel), "utf8"),
    )
    expect(readFileSync(join(roots.v1, triageRel), "utf8")).toBe(
      readFileSync(join(roots.v2, triageRel), "utf8"),
    )

    // The artifacts parse and carry the expected envelope identity (the
    // readers live in uf-finale; here the JSON payload itself is the
    // read-back).
    const summary = JSON.parse(readFileSync(join(roots.v1, summaryRel), "utf8")) as Record<string, unknown>
    expect(summary.artifact_type).toBe("unleash-summary")
    expect(summary.changeName).toBe(UNLEASH_SUMMARY_INPUT.change_name)
    expect(summary.timestamp).toBe(FROZEN_NOW.toISOString())
    const triage = JSON.parse(readFileSync(join(roots.v1, triageRel), "utf8")) as {
      payload?: { pr_number?: number; round?: number }
    }
    expect(triage.payload?.pr_number).toBe(42)
    expect(triage.payload?.round).toBe(1)

    // Envelope equality across majors modulo the absolute root path each
    // envelope reports in `path` (and embeds in the feedback summary
    // line) — the only dir-dependent bytes either envelope carries.
    const normalizeRoot = (raw: string, root: string): string => raw.split(root).join("<root>")
    expect(normalizeRoot(summaries.v1, roots.v1)).toBe(normalizeRoot(summaries.v2, roots.v2))
    expect(normalizeRoot(triages.v1, roots.v1)).toBe(normalizeRoot(triages.v2, roots.v2))
  })
})

// ---------------------------------------------------------------------------
// Todos diagnostic + per-tool-group v2 seams (task 3.1; UF-FR-010 / D4,
// DE-007 layer 3 / UF-FR-012)
//
// The v2 adapter's two remaining behavioral seams, driven through the
// real registration surfaces:
//
// - The setup-time todos diagnostic (UF-FR-010 / D4): every branch of
//   detectTodosDiagnosticV2 — rendered (host list without either alias),
//   satisfied (todo present), unobserved (no tool.list), and fail-open
//   (list rejecting) — threaded into the two todo-tracking tools'
//   success envelopes, with the no-diagnostic shapes proven
//   byte-identical to the v1 adapter (the pre-diagnostic shape).
// - One representative per tool group (DE-007 layer 3): git ops,
//   unleash gates, review threads, host-binding-dependent tools, and
//   the no-arg utilities, each driven through both majors with
//   byte-identical envelopes and pinned documented shapes. The
//   host-binding representatives double as the v2 delegation-surface
//   proof: uf_delegate_command spawns through the fake v2 session
//   domain, and checkpoint's budget probe narrows through
//   createV2ProbeClient (v2-shaped session.get calls, per-call signal).
//
// No real git/gh runs: the per-test subprocess router (helpers/
// subprocess-router.ts, the golden fail-closed pattern) serves every
// invocation, and any unconfigured one throws.
// ---------------------------------------------------------------------------

/** One recorded fake-session call: the request input plus its options. */
interface RecordedSessionCall {
  readonly input: Record<string, unknown>
  readonly options: unknown
}

/** Recorded calls of one fake v2 session domain. */
interface FakeSessionCalls {
  readonly creates: RecordedSessionCall[]
  readonly prompts: RecordedSessionCall[]
  readonly waits: RecordedSessionCall[]
  readonly contexts: RecordedSessionCall[]
  readonly gets: RecordedSessionCall[]
  readonly lists: RecordedSessionCall[]
  readonly interrupts: RecordedSessionCall[]
}

/** Configuration for one fake v2 session domain. */
interface FakeSessionOptions {
  /** sessionID -> parentID the get() endpoint reports. */
  readonly parentOf?: Readonly<Record<string, string | undefined>>
  /** id create() returns — the spawned child session's identity. */
  readonly childID?: string
  /** Final assistant text the child's context read serves. */
  readonly childText?: string
}

/**
 * Fake v2 session domain (the invoke-agent-v2.test.ts pattern): the
 * create/prompt/wait/context/interrupt/get/list surface the v2 executor
 * drives, recording every call so the tests can pin the v2-shaped
 * request narrowing (sessionID inputs, per-call signal options). The
 * child context read serves an assistant message reporting
 * provider/model — the same identity an explicit selection carries — so
 * the delegation envelope stays deterministic under the frozen clock.
 */
function fakeSessionDomain(options: FakeSessionOptions = {}): {
  readonly session: Record<string, unknown>
  readonly calls: FakeSessionCalls
} {
  const childID = options.childID ?? "v2-child-session"
  const parentOf = options.parentOf ?? {}
  const childMessage = {
    id: "message-child",
    sessionID: childID,
    type: "assistant",
    time: { created: 1, completed: 2 },
    agent: "cobalt-crush-dev",
    model: { id: "model", providerID: "provider" },
    content: [{ type: "text", text: options.childText ?? "review output" }],
    finish: "stop",
    cost: 0.001,
    tokens: { input: 11, output: 7, reasoning: 0, cache: { read: 0, write: 0 } },
  }
  const calls: FakeSessionCalls = {
    creates: [],
    prompts: [],
    waits: [],
    contexts: [],
    gets: [],
    lists: [],
    interrupts: [],
  }
  const record =
    (list: RecordedSessionCall[]) =>
    (input: Record<string, unknown>, requestOptions?: unknown): void => {
      list.push({ input, options: requestOptions ?? null })
    }
  const session: Record<string, unknown> = {
    create: async (input: Record<string, unknown>, requestOptions?: unknown) => {
      record(calls.creates)(input, requestOptions)
      return { id: childID }
    },
    prompt: async (input: Record<string, unknown>, requestOptions?: unknown) => {
      record(calls.prompts)(input, requestOptions)
      return { id: "inbox-1" }
    },
    wait: async (input: Record<string, unknown>, requestOptions?: unknown): Promise<void> => {
      record(calls.waits)(input, requestOptions)
    },
    context: async (input: Record<string, unknown>, requestOptions?: unknown) => {
      record(calls.contexts)(input, requestOptions)
      return input.sessionID === childID ? [childMessage] : []
    },
    interrupt: async (input: Record<string, unknown>, requestOptions?: unknown) => {
      record(calls.interrupts)(input, requestOptions)
      return {}
    },
    get: async (input: Record<string, unknown>, requestOptions?: unknown) => {
      record(calls.gets)(input, requestOptions)
      const id = String(input.sessionID)
      return { id, parentID: parentOf[id], time: { created: 1 } }
    },
    list: async (input: Record<string, unknown>, requestOptions?: unknown) => {
      record(calls.lists)(input, requestOptions)
      return { data: [], cursor: {} }
    },
  }
  return { session, calls }
}

describe("todos diagnostic (UF-FR-010 / D4)", () => {
  it("exposes both aliases and renders the canonical diagnostic when neither is registered", () => {
    // v1 registers the tool as `todowrite`; v2 names it `todo` behind
    // experimental.todo — detection and the message both read this list.
    expect(TODO_TOOL_NAMES).toEqual(["todowrite", "todo"])

    const diagnostic = todosDiagnostic(TODO_TOOL_NAMES)
    expect(todosDiagnosticForHostTools([])).toBe(diagnostic)
    expect(todosDiagnosticForHostTools(["read", "bash", "edit"])).toBe(diagnostic)

    // The canonical message names the missing tools, the config fix, the
    // doctor verification, and the all-tools-stay-registered guarantee.
    expect(diagnostic).toContain("(todowrite/todo)")
    expect(diagnostic).toContain('"experimental": { "todo": true }')
    expect(diagnostic).toContain("uf doctor")
    expect(diagnostic).toContain("All uf-workflow tools stay registered")
  })

  it("todosDiagnosticForHostTools returns null when either alias is registered", () => {
    expect(todosDiagnosticForHostTools(["todowrite"])).toBeNull()
    expect(todosDiagnosticForHostTools(["read", "todo", "bash"])).toBeNull()
    expect(todosDiagnosticForHostTools(["read", "todowrite", "todo"])).toBeNull()
  })

  it("threads the diagnostic into uf_unleash_detect_resume when the host tool list lacks both aliases", async () => {
    const root = makeRoot()
    installSubprocessRouter({
      git: {
        "git rev-parse --abbrev-ref HEAD": "opsx/roundtrip-resume",
        "git rev-parse HEAD": "5".repeat(40),
      },
    })
    const adapters = await loadAdapters(root, { hostTools: ["read", "bash"] })

    const raw = await callRaw(adapters, "v2", "uf_unleash_detect_resume", { workflow_tier: "quick" })
    const envelope = expectOk<{
      step_statuses: Record<string, boolean>
      resume_from: string | null
      all_complete: boolean
      unchecked_count: number | null
      checkpoint_claims: Record<string, boolean>
      todos_diagnostic: string
    }>(raw)

    // The canonical diagnostic rides the envelope as its last data key.
    expect(envelope.data?.todos_diagnostic).toBe(todosDiagnostic(TODO_TOOL_NAMES))
    expect(Object.keys(envelope.data ?? {}).sort()).toEqual([
      "all_complete",
      "checkpoint_claims",
      "resume_from",
      "step_statuses",
      "todos_diagnostic",
      "unchecked_count",
    ])

    // Otherwise the quick tier's documented shape is unchanged (D2/D6):
    // the spec steps are done by definition, neither claim-backed step
    // is claimed, and resume lands at implement.
    expect(envelope.data?.step_statuses).toEqual({
      clarify: true,
      plan: true,
      tasks: true,
      spec_review: true,
      implement: false,
      code_review: false,
    })
    expect(envelope.data?.resume_from).toBe("implement")
    expect(envelope.data?.all_complete).toBe(false)
    expect(envelope.data?.unchecked_count).toBeNull()
    expect(envelope.data?.checkpoint_claims).toEqual({
      spec_review: false,
      code_review: false,
      implement: false,
      quick_pre_flight: false,
    })
  })

  it("keeps the detect_resume envelope byte-identical to the pre-diagnostic shape when the host registers the todo tool", async () => {
    const root = makeRoot()
    installSubprocessRouter({
      git: {
        "git rev-parse --abbrev-ref HEAD": "opsx/roundtrip-resume",
        "git rev-parse HEAD": "5".repeat(40),
      },
    })
    const baseline = await loadAdapters(root)
    const withTodo = await loadAdapters(root, { hostTools: ["read", "todowrite"] })
    const withoutTodo = await loadAdapters(root, { hostTools: ["read", "bash"] })

    const viaV1 = await callRaw(baseline, "v1", "uf_unleash_detect_resume", { workflow_tier: "quick" })
    const viaV2NoList = await callRaw(baseline, "v2", "uf_unleash_detect_resume", { workflow_tier: "quick" })
    const viaV2WithTodo = await callRaw(withTodo, "v2", "uf_unleash_detect_resume", { workflow_tier: "quick" })
    const viaV2WithoutTodo = await callRaw(withoutTodo, "v2", "uf_unleash_detect_resume", {
      workflow_tier: "quick",
    })

    // A satisfied or unobserved dependency renders nothing: v1 (which
    // has no host tool list at all) and both no-diagnostic v2 setups
    // agree byte for byte.
    expect(viaV2NoList).toBe(viaV1)
    expect(viaV2WithTodo).toBe(viaV1)

    // The diagnostic envelope differs from the pre-change shape only by
    // the appended key.
    const diagnosticEnvelope = JSON.parse(viaV2WithoutTodo) as { data: Record<string, unknown> }
    expect(diagnosticEnvelope.data.todos_diagnostic).toBe(todosDiagnostic(TODO_TOOL_NAMES))
    delete diagnosticEnvelope.data.todos_diagnostic
    expect(diagnosticEnvelope.data).toStrictEqual(JSON.parse(viaV1).data)
  })

  it("fails open when tool.list rejects: no diagnostic and every tool stays registered", async () => {
    const root = makeRoot()
    installSubprocessRouter({
      git: {
        "git rev-parse --abbrev-ref HEAD": "opsx/roundtrip-resume",
        "git rev-parse HEAD": "5".repeat(40),
      },
    })
    // loadAdapters asserts the v2 registry equals the v1 tool set, so a
    // rejected list that dropped or failed registrations fails here.
    const adapters = await loadAdapters(root, { listThrows: true })
    const baseline = await loadAdapters(root)

    const viaThrowing = await callRaw(adapters, "v2", "uf_unleash_detect_resume", { workflow_tier: "quick" })
    const viaBaseline = await callRaw(baseline, "v2", "uf_unleash_detect_resume", { workflow_tier: "quick" })
    expect(viaThrowing).toBe(viaBaseline)
    expect(JSON.parse(viaThrowing).data).not.toHaveProperty("todos_diagnostic")
  })

  it("threads the diagnostic into uf_delegate_command's success envelope through the v2 session domain", async () => {
    const root = makeRoot()
    const fake = fakeSessionDomain({ childID: "v2-delegate-child" })
    const adapters = await loadAdapters(root, { hostTools: ["read", "bash"], session: fake.session })

    const raw = await callRaw(
      adapters,
      "v2",
      "uf_delegate_command",
      {
        prompt: "Implement the port seam tests exactly.",
        task_classification: "judgment",
        model: "provider/model",
      },
      { sessionID: "v2-delegate-parent" },
    )
    const envelope = expectOk<{
      agent: string
      status: string
      child_session_id: string | null
      task_classification: string | null
      selection_source: string
      selection_model: string | null
      text: string
      todos_diagnostic: string
    }>(raw)

    // The delegation succeeded through the v2 session domain with the
    // explicit selection recorded verbatim.
    expect(envelope.data?.status).toBe("success")
    expect(envelope.data?.agent).toBe("cobalt-crush-dev")
    expect(envelope.data?.child_session_id).toBe("v2-delegate-child")
    expect(envelope.data?.task_classification).toBe("judgment")
    expect(envelope.data?.selection_source).toBe("explicit-model")
    expect(envelope.data?.selection_model).toBe("provider/model")
    expect(envelope.data?.text).toBe("review output")

    // The diagnostic rides the success envelope's last data key.
    expect(envelope.data?.todos_diagnostic).toBe(todosDiagnostic(TODO_TOOL_NAMES))
    const keys = Object.keys(envelope.data ?? {})
    expect(keys[keys.length - 1]).toBe("todos_diagnostic")

    // The child ran through the v2 session domain: parented on the
    // call's session, spawned with the explicitly selected identity,
    // and delivered the exact prompt.
    expect(fake.calls.creates).toHaveLength(1)
    expect(fake.calls.creates[0].input.parentID).toBe("v2-delegate-parent")
    expect(fake.calls.creates[0].input.agent).toBe("cobalt-crush-dev")
    expect(fake.calls.creates[0].input.model).toEqual({ id: "model", providerID: "provider" })
    expect(fake.calls.prompts).toHaveLength(1)
    expect(fake.calls.prompts[0].input.text).toBe("Implement the port seam tests exactly.")
    expect(fake.calls.waits).toHaveLength(1)
    expect(fake.calls.contexts).toHaveLength(1)
  })

  it("keeps the delegate envelope byte-identical to the pre-diagnostic shape when the host registers the todo tool", async () => {
    const root = makeRoot()
    const drive = async (options: FakeV2HostOptions): Promise<string> => {
      const fake = fakeSessionDomain({ childID: "v2-delegate-child" })
      const adapters = await loadAdapters(root, { ...options, session: fake.session })
      return callRaw(
        adapters,
        "v2",
        "uf_delegate_command",
        {
          prompt: "Implement the port seam tests exactly.",
          task_classification: "judgment",
          model: "provider/model",
        },
        { sessionID: "v2-delegate-parent" },
      )
    }
    const withDiagnostic = await drive({ hostTools: ["read"] })
    const withTodo = await drive({ hostTools: ["read", "todowrite"] })
    const noList = await drive({})

    // A satisfied or unobserved dependency renders nothing, and the two
    // no-diagnostic envelopes agree byte for byte.
    expect(JSON.parse(noList).data).not.toHaveProperty("todos_diagnostic")
    expect(withTodo).toBe(noList)

    // The diagnostic envelope differs only by the appended key.
    const diagnosticEnvelope = JSON.parse(withDiagnostic) as { data: Record<string, unknown> }
    expect(diagnosticEnvelope.data.todos_diagnostic).toBe(todosDiagnostic(TODO_TOOL_NAMES))
    delete diagnosticEnvelope.data.todos_diagnostic
    expect(diagnosticEnvelope.data).toStrictEqual(JSON.parse(noList).data)
  })
})

describe("per-tool-group v2 adapter coverage (DE-007 / UF-FR-012)", () => {
  /** Deadline-registry ids the checkpoint seam test registers; cleared per test. */
  const trackedDeadlines: string[] = []

  afterEach(() => {
    for (const id of trackedDeadlines.splice(0)) unregisterDeadline(id)
  })

  it("git ops: fetch, merge (clean and conflicted), and conflict_files return byte-identical envelopes on both majors", async () => {
    const root = makeRoot()
    const adapters = await loadAdapters(root)
    installSubprocessRouter({
      git: {
        "git fetch origin": "",
        "git fetch origin feature/seam": "",
        "git merge feature/clean": "",
        "git merge feature/conflicted": {
          error: "Automatic merge failed; fix conflicts and then commit the result.",
        },
        "git diff --name-only --diff-filter=U": "conflicted-a.go\nconflicted-b.go\n",
      },
    })

    const scenarios = [
      ["git_fetch", { remote: "origin" }],
      ["git_fetch", { remote: "origin", branch: "feature/seam" }],
      ["git_merge", { ref: "feature/clean" }],
      ["git_merge", { ref: "feature/conflicted" }],
      ["git_conflict_files", {}],
    ] as const
    const envelopes: Record<Major, string[]> = { v1: [], v2: [] }
    for (const major of MAJORS) {
      for (const [name, args] of scenarios) {
        envelopes[major].push(await callRaw(adapters, major, name, { ...args }))
      }
    }
    expect(envelopes.v2).toEqual(envelopes.v1)

    // Documented shapes through the v2 adapter: fetch composes its argv
    // from the remote and branch args; merge reports the clean and the
    // conflict outcomes (the conflict path re-reading the working tree
    // through the diff key); conflict_files lists the same state.
    expect(JSON.parse(envelopes.v2[0]).data).toEqual({ success: true })
    expect(JSON.parse(envelopes.v2[1]).data).toEqual({ success: true })
    expect(JSON.parse(envelopes.v2[2]).data).toEqual({ success: true, conflicted: false })
    expect(JSON.parse(envelopes.v2[3]).data).toEqual({
      success: false,
      conflicted: true,
      conflictingFiles: ["conflicted-a.go", "conflicted-b.go"],
    })
    expect(JSON.parse(envelopes.v2[4]).data).toEqual({
      files: ["conflicted-a.go", "conflicted-b.go"],
    })
  })

  it("unleash gates: uf_unleash_branch_gate reports the documented tier payload byte-identically on both majors", async () => {
    const root = makeRoot()
    writeIn(root, join("openspec", "changes", "port-v2-seams", "tasks.md"), "## Phase 1\n\n- [ ] 1.1 Seam\n")
    installSubprocessRouter({
      git: { "git rev-parse --abbrev-ref HEAD": "opsx/port-v2-seams" },
    })
    const adapters = await loadAdapters(root)

    const envelopes: Record<Major, string> = { v1: "", v2: "" }
    for (const major of MAJORS) {
      envelopes[major] = await callRaw(adapters, major, "uf_unleash_branch_gate", {})
    }
    expect(envelopes.v2).toBe(envelopes.v1)

    const data = expectOk<{
      branch: string
      workflow_tier: string
      feature_dir: string
      change_name: string
    }>(envelopes.v2).data
    expect(data).toEqual({
      branch: "opsx/port-v2-seams",
      workflow_tier: "openspec",
      feature_dir: "openspec/changes/port-v2-seams/",
      change_name: "port-v2-seams",
    })
    expect(Object.keys(data ?? {}).sort()).toEqual(["branch", "change_name", "feature_dir", "workflow_tier"])
  })

  it("unleash gates: uf_unleash_branch_gate failure envelopes are byte-identical on both majors (ON_MAIN)", async () => {
    const root = makeRoot()
    installSubprocessRouter({
      git: { "git rev-parse --abbrev-ref HEAD": "main" },
    })
    const adapters = await loadAdapters(root)

    const envelopes: Record<Major, string> = { v1: "", v2: "" }
    for (const major of MAJORS) {
      envelopes[major] = await callRaw(adapters, major, "uf_unleash_branch_gate", {})
    }
    expect(envelopes.v2).toBe(envelopes.v1)

    const failureEnvelope = JSON.parse(envelopes.v2) as {
      status: string
      message: string
      retryable: boolean
      code?: string
    }
    expect(failureEnvelope.status).toBe("error")
    expect(failureEnvelope.retryable).toBe(false)
    expect(failureEnvelope.code).toBe("ON_MAIN")
    expect(failureEnvelope.message).toContain("On main.")
  })

  it("unleash gates: parse_tasks returns the documented phase tree byte-identically on both majors", async () => {
    const root = makeRoot()
    const tasksPath = join("openspec", "changes", "port-v2-seams", "tasks.md")
    writeIn(
      root,
      tasksPath,
      [
        "## Phase 1 - Setup",
        "",
        "- [ ] 1.1 Write the schema",
        "- [ ] 1.2 [P] Add migrations",
        "- [x] 1.3 Seed data",
        "",
        "## Phase 2 - Verify",
        "",
        "- [ ] 2.1 Run the suite",
      ].join("\n"),
    )
    const adapters = await loadAdapters(root)

    const envelopes: Record<Major, string> = { v1: "", v2: "" }
    for (const major of MAJORS) {
      envelopes[major] = await callRaw(adapters, major, "parse_tasks", { tasks_path: tasksPath })
    }
    expect(envelopes.v2).toBe(envelopes.v1)

    expect(expectOk<{
      phases: Array<{
        phase: string
        tasks: Array<{ id: string; description: string; parallel: boolean; done: boolean }>
      }>
      total_tasks: number
      done_count: number
      all_done: boolean
    }>(envelopes.v2).data).toEqual({
      phases: [
        {
          phase: "Phase 1 - Setup",
          tasks: [
            { id: "1.1", description: "Write the schema", parallel: false, done: false },
            { id: "1.2", description: "Add migrations", parallel: true, done: false },
            { id: "1.3", description: "Seed data", parallel: false, done: true },
          ],
        },
        {
          phase: "Phase 2 - Verify",
          tasks: [{ id: "2.1", description: "Run the suite", parallel: false, done: false }],
        },
      ],
      total_tasks: 4,
      done_count: 1,
      all_done: false,
    })
  })

  it("unleash gates: mark_task_complete flips the checkbox through v2 and matches the v1 envelope and file bytes", async () => {
    const roots: Record<Major, string> = { v1: makeRoot(), v2: makeRoot() }
    const tasksPath = join("openspec", "changes", "port-v2-seams", "tasks.md")
    const fixture = "## Phase 1\n\n- [ ] 1.1 Write the schema\n"
    const envelopes: Record<Major, string> = { v1: "", v2: "" }
    for (const major of MAJORS) {
      writeIn(roots[major], tasksPath, fixture)
      const adapters = await loadAdapters(roots[major])
      envelopes[major] = await callRaw(adapters, major, "mark_task_complete", {
        tasks_path: tasksPath,
        task_id: "1.1",
      })
    }

    // The mutating tool reports identically through both majors, and
    // the flipped files are byte-identical (single-byte slice surgery).
    expect(envelopes.v2).toBe(envelopes.v1)
    expect(expectOk<{ tasks_path: string; task_id: string; already_complete: boolean }>(envelopes.v2).data).toEqual({
      tasks_path: tasksPath,
      task_id: "1.1",
      already_complete: false,
    })
    const v1File = readFileSync(join(roots.v1, tasksPath), "utf8")
    expect(readFileSync(join(roots.v2, tasksPath), "utf8")).toBe(v1File)
    expect(v1File).toContain("- [x] 1.1 Write the schema")

    // The idempotent rerun through v2 reports already_complete.
    const adaptersV2 = await loadAdapters(roots.v2)
    const rerun = await callRaw(adaptersV2, "v2", "mark_task_complete", { tasks_path: tasksPath, task_id: "1.1" })
    expect(expectOk<{ already_complete: boolean }>(rerun).data?.already_complete).toBe(true)
  })

  it("review threads: resolve_review_thread drives the faked gh api byte-identically on both majors and treats 404 as a no-op", async () => {
    const root = makeRoot()
    installSubprocessRouter({
      gh: [
        [
          /threadId=PRRT_ok/,
          JSON.stringify({ data: { resolveReviewThread: { thread: { id: "PRRT_ok", isResolved: true } } } }),
        ],
        [/threadId=PRRT_gone/, { error: "HTTP 404: Not Found" }],
      ],
    })
    const adapters = await loadAdapters(root)

    const envelopes: Record<Major, string> = { v1: "", v2: "" }
    for (const major of MAJORS) {
      envelopes[major] = await callRaw(adapters, major, "resolve_review_thread", { thread_id: "PRRT_ok" })
    }
    expect(envelopes.v2).toBe(envelopes.v1)
    expect(expectOk<{ ok: boolean; noop: boolean; warning: string | null }>(envelopes.v2).data).toEqual({
      ok: true,
      noop: false,
      warning: null,
    })

    // A 404 is the documented no-op: ok without a gh-reported resolution.
    const gone = await callRaw(adapters, "v2", "resolve_review_thread", { thread_id: "PRRT_gone" })
    expect(expectOk<{ ok: boolean; noop: boolean; warning: string | null }>(gone).data).toEqual({
      ok: true,
      noop: true,
      warning: null,
    })

    // Schema-invalid input: the v2 wrapper's parse closure fails closed
    // with a rejection (v2SpecFor — the v2 host rejects invalid calls
    // before execute, and the re-parse mirrors that contract; the v1
    // tool body's graceful invalid_input envelope is the v1 direct-call
    // surface). Either way the tool body is never reached and gh is
    // never invoked — the router fail-closes on any unconfigured call.
    await expect(
      callRaw(adapters, "v2", "resolve_review_thread", { thread_id: "not-a-prrt-id" }),
    ).rejects.toThrow(/PRRT/)
  })

  it("host binding: checkpoint resolves the phase budget through the v2 probe client (createV2ProbeClient narrowing)", async () => {
    const root = makeRoot()
    const fake = fakeSessionDomain({
      parentOf: { "v2-budget-child": "v2-budget-ancestor" },
    })
    const adapters = await loadAdapters(root, { session: fake.session })
    trackedDeadlines.push("v2-budget-ancestor")
    registerDeadline("v2-budget-ancestor", FROZEN_NOW.getTime() + 600_000, undefined)

    const signal = new AbortController().signal
    const raw = await callRaw(
      adapters,
      "v2",
      "checkpoint",
      {
        command: "uf.unleash",
        step: "implement-phase-1",
        key: "v2-budget-key",
        phase: { number: 1, verdict: "green", inventory: [] },
      },
      { sessionID: "v2-budget-child", messageID: "v2-budget-message", signal },
    )
    const envelope = expectOk<ProgressState & { phase_checkpoint_line: string }>(raw)

    // The budget clause and remaining_ms are pure functions of the frozen
    // clock: the ancestor's deadline minus FROZEN_NOW is exactly 600_000.
    expect(envelope.data?.phase_checkpoint_line).toBe("Phase 1 checkpoint: green (remaining budget: ~600000ms)")
    expect(envelope.data?.phases).toEqual({
      "1": {
        verdict: "green",
        inventory: [],
        remaining_ms: 600_000,
        recorded_at: FROZEN_NOW.toISOString(),
      },
    })

    // The v2 probe client narrowed the ancestry walk onto the v2 session
    // domain: one get() with the v2-shaped {sessionID} input and the
    // per-call signal in the options — the v1 client shape ({path: {id}})
    // never appears.
    expect(fake.calls.gets).toEqual([{ input: { sessionID: "v2-budget-child" }, options: { signal } }])

    // An unbudgeted ancestry chain fails open: the same phase checkpoint
    // from a session with no registered ancestor records no budget field
    // and renders the clause-free line.
    const orphanSignal = new AbortController().signal
    const orphan = await callRaw(
      adapters,
      "v2",
      "checkpoint",
      {
        command: "uf.unleash",
        step: "implement-phase-1",
        key: "v2-budget-orphan-key",
        phase: { number: 1, verdict: "green", inventory: [] },
      },
      { sessionID: "v2-budget-orphan", messageID: "v2-budget-message", signal: orphanSignal },
    )
    const orphanEnvelope = expectOk<ProgressState & { phase_checkpoint_line: string }>(orphan)
    expect(orphanEnvelope.data?.phase_checkpoint_line).toBe("Phase 1 checkpoint: green")
    expect(orphanEnvelope.data?.phases).toEqual({
      "1": { verdict: "green", inventory: [], recorded_at: FROZEN_NOW.toISOString() },
    })
    expect(fake.calls.gets).toHaveLength(2)
    expect(fake.calls.gets[1].input).toEqual({ sessionID: "v2-budget-orphan" })
  })

  it("no-arg utilities: normalize_model_name and scan_conflict_markers are byte-identical on both majors", async () => {
    const root = makeRoot()
    writeIn(
      root,
      "merged.go",
      "const a = 1\n<<<<<<< HEAD\nconst b = 2\n=======\nconst b = 3\n>>>>>>> main\n",
    )
    writeIn(root, "clean.go", "const a = 1\n")
    const adapters = await loadAdapters(root)

    const scenarios = [
      ["normalize_model_name", { rawModelId: "google-vertex-anthropic/claude-sonnet-4-20250514@default" }],
      ["normalize_model_name", { rawModelId: "???" }],
      ["normalize_model_name", { rawModelId: "" }],
      ["scan_conflict_markers", { paths: ["merged.go"] }],
      ["scan_conflict_markers", { paths: ["clean.go"] }],
    ] as const
    const envelopes: Record<Major, string[]> = { v1: [], v2: [] }
    for (const major of MAJORS) {
      for (const [name, args] of scenarios) {
        envelopes[major].push(await callRaw(adapters, major, name, { ...args }))
      }
    }
    expect(envelopes.v2).toEqual(envelopes.v1)

    // Documented shapes through the v2 adapter (the golden pins): the
    // normalized short name, the unknown-model fallbacks, and the
    // conflict-marker report with its line/marker hits.
    expect(JSON.parse(envelopes.v2[0]).data).toEqual({ normalized: "claude-sonnet-4" })
    expect(JSON.parse(envelopes.v2[1]).data).toEqual({
      normalized: "unknown-model",
      warning: "Could not normalize model identifier: ???",
    })
    expect(JSON.parse(envelopes.v2[2]).data).toEqual({
      normalized: "unknown-model",
      warning: "Empty rawModelId provided",
    })
    expect(JSON.parse(envelopes.v2[3]).data).toEqual({
      conflicts: [
        {
          path: "merged.go",
          markers: [
            { line: 2, marker: "<<<<<<<" },
            { line: 4, marker: "=======" },
            { line: 6, marker: ">>>>>>>" },
          ],
        },
      ],
      clean: false,
      warnings: [],
    })
    expect(JSON.parse(envelopes.v2[4]).data).toEqual({ conflicts: [], clean: true, warnings: [] })
  })
})
