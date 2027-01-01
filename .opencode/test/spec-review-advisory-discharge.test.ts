// ---------------------------------------------------------------------------
// Discharged escalated advisories on resume — uf#1578.
//
// After a compaction storm, a resumed /uf.unleash found its latest spec
// review at APPROVE WITH ADVISORIES with the human's "Accept advisories &
// proceed" decision already recorded and cited by the implement
// checkpoint. uf_unleash_detect_resume still returned resume_from
// spec_review (the OpenSpec change files stay uncommitted until
// /uf.finale, so the dirty-spec guard re-failed the probe), and
// relay_spec_review_gate still paused and re-asked the human.
//
// The rule under test (escalatedAdvisoryDischarged): an AWA latest
// iteration counts as discharged when the state's data.human_decision_ref
// names a recorded human decision whose recorded_at is not earlier than
// the latest iteration's recorded_at, and whose question does not cite
// the correlation id of a different recorded iteration. Everything else —
// no decision, an earlier decision, an unreadable record, REQUEST CHANGES,
// plain APPROVE — behaves as before.
// ---------------------------------------------------------------------------

import { randomUUID } from "node:crypto"
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"

import { afterEach, describe, expect, it } from "vitest"

import {
  approvalFollowsApplyDecisions,
  type SpecReviewGateRecord,
  type ToolResult,
} from "../lib/uf-workflow-types.js"
import {
  createRelaySpecReviewGateTool,
  createUnleashDetectResumeTool,
  escalatedAdvisoryDischarged,
  type DetectResumeDependencies,
  type GitExec,
  type RelaySpecReviewGateData,
  type UnleashDetectResumeData,
} from "../plugins/uf-workflow/index.js"

// ---------------------------------------------------------------------------
// Fixtures — the dispatched-run incident shape (uf#1578)
// ---------------------------------------------------------------------------

const AWA = "APPROVE WITH ADVISORIES"
const BRANCH = "opsx/csv-export"
const KEY = "opsx-csv-export"
const FEATURE_DIR = "openspec/changes/csv-export/"
const HEAD_SHA = "c".repeat(40)

const ITER1_CORRELATION = "11111111-1111-4111-8111-111111111111"
const ITER2_CORRELATION = "22222222-2222-4222-8222-222222222222"
const CODE_CORRELATION = "33333333-3333-4333-8333-333333333333"

const ITER1_AT = "2026-12-01T10:00:00.000Z"
const ITER2_AT = "2026-12-01T10:30:00.000Z"
const DECIDED_AT = "2026-12-01T10:35:00.000Z"
const BEFORE_ITER2_AT = "2026-12-01T10:15:00.000Z"

const ROOTS: string[] = []

afterEach(async () => {
  await Promise.all(ROOTS.splice(0).map((root) => rm(root, { recursive: true, force: true })))
})

async function newRoot(): Promise<string> {
  const root = await mkdtemp(join(tmpdir(), "uf-advisory-discharge-"))
  ROOTS.push(root)
  return root
}

interface SeedOptions {
  /** Latest (iteration 2) verdict. */
  readonly latestVerdict: string
  /** Iteration-2 finding count (default 2). */
  readonly latestFindings?: number
  /** Whether iteration 1 (REQUEST CHANGES) exists with apply decisions. */
  readonly withIteration1?: boolean
  /**
   * The human decision to record and cite from data.human_decision_ref;
   * omit for none. `cite: false` records it without citing it.
   */
  readonly decision?: {
    readonly recordedAt: string
    readonly question?: string
    readonly cite?: boolean
  }
  /** Raw human-decisions.json contents, overriding `decision`. */
  readonly rawDecisions?: string
  /** A data.human_decision_ref value naming no recorded decision. */
  readonly danglingRef?: string
}

/**
 * Seed `.uf/progress/<key>/uf.unleash.json` (and, when asked,
 * human-decisions.json) directly, with explicit timestamps, in the shape
 * the eval-infra awa-resume fixtures write.
 */
async function seed(root: string, options: SeedOptions): Promise<{ decisionId: string | null }> {
  const withIteration1 = options.withIteration1 ?? true
  const latestFindings = options.latestFindings ?? 2
  const iterations: Record<string, unknown> = {}
  if (withIteration1) {
    iterations["1"] = {
      verdict: "REQUEST CHANGES",
      correlation_id: ITER1_CORRELATION,
      finding_count: 2,
      finding_ids: ["1", "2"],
      recorded_at: ITER1_AT,
    }
  }
  const latestKey = withIteration1 ? "2" : "1"
  iterations[latestKey] = {
    verdict: options.latestVerdict,
    correlation_id: ITER2_CORRELATION,
    finding_count: latestFindings,
    finding_ids: Array.from({ length: latestFindings }, (_, i) => String(i + 1)),
    recorded_at: ITER2_AT,
  }
  const specReview: Record<string, unknown> = { iterations, overrides: [] }
  if (withIteration1) {
    specReview.decisions = {
      iteration: "1",
      decisions: [
        { finding_id: "1", decision: "apply", fix_reference: `${FEATURE_DIR}specs/export/spec.md` },
        { finding_id: "2", decision: "apply", fix_reference: `${FEATURE_DIR}design.md` },
      ],
    }
  }
  const data: Record<string, unknown> = {
    tier: "openspec",
    workflow_tier: "openspec",
    feature_dir: FEATURE_DIR,
    "spec-review": specReview,
  }
  const progress = join(root, ".uf", "progress", KEY)
  await mkdir(progress, { recursive: true })
  let decisionId: string | null = null
  if (options.rawDecisions !== undefined) {
    await writeFile(join(progress, "human-decisions.json"), options.rawDecisions, "utf8")
  } else if (options.decision !== undefined) {
    decisionId = randomUUID()
    const entry = {
      decision_id: decisionId,
      source: "question-tool",
      question:
        options.decision.question ??
        `Spec review iteration 2 returned ${AWA} with 2 advisories. How do you want to proceed?`,
      answer: "Accept advisories & proceed",
      recorded_at: options.decision.recordedAt,
    }
    await writeFile(join(progress, "human-decisions.json"), JSON.stringify([entry]), "utf8")
    if (options.decision.cite !== false) data.human_decision_ref = decisionId
  }
  if (options.danglingRef !== undefined) data.human_decision_ref = options.danglingRef
  if (options.rawDecisions !== undefined && options.danglingRef === undefined) {
    data.human_decision_ref = randomUUID()
  }
  await writeFile(
    join(progress, "uf.unleash.json"),
    JSON.stringify({
      command: "uf.unleash",
      branch: KEY,
      key: KEY,
      current_step: "code-review",
      completed_steps: ["branch-safety-gate", "resumability-detection", "spec-review", "implement", "code-review"],
      data,
      created_at: "2026-12-01T09:00:00.000Z",
      updated_at: "2026-12-01T11:00:00.000Z",
    }),
    "utf8",
  )
  return { decisionId }
}

/** Git fake: branch, HEAD, ancestry (always ancestor), and porcelain. */
function fakeGit(porcelain: string): GitExec {
  return (args: string[]) => {
    const joined = args.join(" ")
    if (joined === "rev-parse --abbrev-ref HEAD") return BRANCH
    if (joined === "rev-parse HEAD") return HEAD_SHA
    if (args[0] === "merge-base" && args[1] === "--is-ancestor") return ""
    if (args[0] === "status" && args[1] === "--porcelain") return porcelain
    throw new Error(`unexpected git command: ${joined}`)
  }
}

/** The OpenSpec change files stay uncommitted until /uf.finale. */
const DIRTY_CHANGE_FILES = [
  `?? ${FEATURE_DIR}specs/export/spec.md`,
  ` M ${FEATURE_DIR}design.md`,
].join("\n")

function artifactJson(mode: "specs" | "code", verdict: string, timestamp: string): string {
  return JSON.stringify({
    artifact_type: "review-dispatch",
    timestamp,
    context: { branch: BRANCH },
    payload: { mode, verdict, input_context: { head_sha: HEAD_SHA } },
  })
}

/**
 * Detect-resume deps: tasks.md fully checked, a virtual dispatch store
 * holding the latest spec-review artifact and an approving code review.
 */
function resumeDeps(root: string, latestVerdict: string): DetectResumeDependencies {
  const store = resolve(root, ".uf/artifacts/dispatch")
  const tasks = resolve(root, FEATURE_DIR, "tasks.md")
  const artifacts: Record<string, string> = {
    [`${ITER2_CORRELATION}.json`]: artifactJson("specs", latestVerdict, ITER2_AT),
    [`${CODE_CORRELATION}.json`]: artifactJson("code", "APPROVE", "2026-12-01T11:00:00.000Z"),
  }
  return {
    readText: async (path: string) => {
      if (path === tasks) return "- [x] 1.1 Export rows\n- [x] 1.2 Tests\n"
      if (path.startsWith(store + "/")) {
        const raw = artifacts[path.slice(store.length + 1)]
        if (raw !== undefined) return raw
      }
      throw Object.assign(new Error(`ENOENT ${path}`), { code: "ENOENT" })
    },
    fileExists: (path: string) => path === tasks,
    readDir: async (path: string) => {
      if (path !== store) throw Object.assign(new Error(`ENOENT ${path}`), { code: "ENOENT" })
      return Object.keys(artifacts)
    },
  }
}

type Executable = {
  execute: (args: Record<string, unknown>, ctx: { sessionID: string }) => Promise<{ output: string }>
}

async function invokeRelay(root: string): Promise<RelaySpecReviewGateData> {
  const relay = createRelaySpecReviewGateTool(fakeGit(""), root, {
    readText: (path: string) => readFile(path, "utf8"),
  }) as Executable
  const result = JSON.parse(
    (await relay.execute({ command: "uf.unleash" }, { sessionID: "uf-1578" })).output,
  ) as ToolResult<RelaySpecReviewGateData>
  if (result.status !== "ok" || result.data === undefined) {
    throw new Error(`expected ok relay, received ${JSON.stringify(result)}`)
  }
  return result.data
}

async function invokeDetect(
  root: string,
  latestVerdict: string,
  porcelain: string = DIRTY_CHANGE_FILES,
): Promise<UnleashDetectResumeData> {
  const detect = createUnleashDetectResumeTool(
    fakeGit(porcelain),
    root,
    resumeDeps(root, latestVerdict),
  ) as Executable
  const result = JSON.parse(
    (
      await detect.execute(
        { feature_dir: FEATURE_DIR, workflow_tier: "openspec" },
        { sessionID: "uf-1578" },
      )
    ).output,
  ) as ToolResult<UnleashDetectResumeData>
  if (result.status !== "ok" || result.data === undefined) {
    throw new Error(`expected ok detect, received ${JSON.stringify(result)}`)
  }
  return result.data
}

// ---------------------------------------------------------------------------
// Relay
// ---------------------------------------------------------------------------

describe("relay_spec_review_gate on a discharged escalated advisory (uf#1578)", () => {
  it("does not pause when the cited human decision covers the AWA latest (regression)", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, decision: { recordedAt: DECIDED_AT } })

    const data = await invokeRelay(root)

    expect(data.gate_paused).toBe(false)
    expect(data.relay).toBeNull()
    expect(data.iteration).toBe(2)
    expect(data.verdict).toBe(AWA)
    expect(data.correlation_id).toBe(ITER2_CORRELATION)
  })

  it("still pauses on an AWA latest with no recorded decision", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA })

    const data = await invokeRelay(root)

    expect(data.gate_paused).toBe(true)
    expect(data.relay).toContain("escalated advisory (SYNTH-004)")
  })

  it("still pauses when a decision is recorded but no checkpoint cites it", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, decision: { recordedAt: DECIDED_AT, cite: false } })

    expect((await invokeRelay(root)).gate_paused).toBe(true)
  })

  it("still pauses when the cited decision was recorded before the latest iteration", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, decision: { recordedAt: BEFORE_ITER2_AT } })

    expect((await invokeRelay(root)).gate_paused).toBe(true)
  })

  it("still pauses when the cited decision names a different iteration's correlation", async () => {
    const root = await newRoot()
    await seed(root, {
      latestVerdict: AWA,
      decision: {
        recordedAt: DECIDED_AT,
        question: `Spec review (correlation ${ITER1_CORRELATION}) returned findings. Proceed?`,
      },
    })

    expect((await invokeRelay(root)).gate_paused).toBe(true)
  })

  it("still pauses when the cited ref names no recorded decision", async () => {
    const root = await newRoot()
    await seed(root, {
      latestVerdict: AWA,
      decision: { recordedAt: DECIDED_AT, cite: false },
      danglingRef: "ffffffff-ffff-4fff-8fff-ffffffffffff",
    })

    expect((await invokeRelay(root)).gate_paused).toBe(true)
  })

  it("fails closed (pauses) when the human-decision record is unreadable", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, rawDecisions: "{not json" })

    expect((await invokeRelay(root)).gate_paused).toBe(true)
  })

  it("leaves REQUEST CHANGES unchanged: undecided findings pause even with a cited decision", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: "REQUEST CHANGES", decision: { recordedAt: DECIDED_AT } })

    const data = await invokeRelay(root)

    expect(data.gate_paused).toBe(true)
    expect(data.undecided_finding_ids).toEqual(["1", "2"])
  })

  it("leaves plain APPROVE unchanged: no pause", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: "APPROVE", latestFindings: 0 })

    expect((await invokeRelay(root)).gate_paused).toBe(false)
  })
})

// ---------------------------------------------------------------------------
// Resume detector
// ---------------------------------------------------------------------------

describe("uf_unleash_detect_resume on a discharged escalated advisory (uf#1578)", () => {
  it("marks spec_review done over uncommitted change files when the cited decision covers the AWA latest (regression)", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, decision: { recordedAt: DECIDED_AT } })

    const data = await invokeDetect(root, AWA)

    expect(data.step_statuses.spec_review).toBe(true)
    expect(data.resume_from).toBeNull()
    expect(data.all_complete).toBe(true)
  })

  it("still resumes from spec_review on an AWA latest with no recorded decision", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA })

    const data = await invokeDetect(root, AWA)

    expect(data.step_statuses.spec_review).toBe(false)
    expect(data.resume_from).toBe("spec_review")
  })

  it("still resumes from spec_review when the cited decision predates the latest iteration", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, decision: { recordedAt: BEFORE_ITER2_AT } })

    expect((await invokeDetect(root, AWA)).resume_from).toBe("spec_review")
  })

  it("keeps the plain-APPROVE applied-fixes path: done over uncommitted change files", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: "APPROVE", latestFindings: 0 })

    const data = await invokeDetect(root, "APPROVE")

    expect(data.step_statuses.spec_review).toBe(true)
    expect(data.all_complete).toBe(true)
  })

  it("keeps REQUEST CHANGES unchanged: resumes from spec_review even with a cited decision", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: "REQUEST CHANGES", decision: { recordedAt: DECIDED_AT } })

    const data = await invokeDetect(root, "REQUEST CHANGES")

    expect(data.step_statuses.spec_review).toBe(false)
    expect(data.resume_from).toBe("spec_review")
  })

  it("a discharged AWA with no earlier apply decisions still honors the dirty-spec guard, like plain APPROVE", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, withIteration1: false, decision: { recordedAt: DECIDED_AT } })

    expect((await invokeDetect(root, AWA)).step_statuses.spec_review).toBe(false)
    expect((await invokeDetect(root, AWA, "")).step_statuses.spec_review).toBe(true)
  })
})

// ---------------------------------------------------------------------------
// Pure predicates
// ---------------------------------------------------------------------------

function record(latestVerdict: string): SpecReviewGateRecord {
  return {
    iterations: {
      "1": { verdict: "REQUEST CHANGES", correlation_id: ITER1_CORRELATION, finding_count: 1, finding_ids: ["1"], recorded_at: ITER1_AT },
      "2": { verdict: latestVerdict, correlation_id: ITER2_CORRELATION, finding_count: 2, finding_ids: ["1", "2"], recorded_at: ITER2_AT },
    },
    decisions: { iteration: "1", decisions: [{ finding_id: "1", decision: "apply", fix_reference: "spec.md" }] },
  }
}

describe("approvalFollowsApplyDecisions escalationDischarged option (uf#1578)", () => {
  it("counts an AWA latest as approving only when the caller says it is discharged", () => {
    expect(approvalFollowsApplyDecisions(record(AWA))).toBe(false)
    expect(approvalFollowsApplyDecisions(record(AWA), { escalationDischarged: false })).toBe(false)
    expect(approvalFollowsApplyDecisions(record(AWA), { escalationDischarged: true })).toBe(true)
  })

  it("never lets the option approve REQUEST CHANGES, and leaves plain APPROVE as before", () => {
    expect(approvalFollowsApplyDecisions(record("REQUEST CHANGES"), { escalationDischarged: true })).toBe(false)
    expect(approvalFollowsApplyDecisions(record("APPROVE"))).toBe(true)
  })
})

describe("escalatedAdvisoryDischarged (uf#1578)", () => {
  it("is false for a null record and for non-AWA latest verdicts", async () => {
    const root = await newRoot()
    expect(escalatedAdvisoryDischarged(root, KEY, null)).toBe(false)
    await seed(root, { latestVerdict: "APPROVE", latestFindings: 0, decision: { recordedAt: DECIDED_AT } })
    expect(escalatedAdvisoryDischarged(root, KEY, record("APPROVE"))).toBe(false)
  })

  it("is false when the latest iteration's timestamp is unparseable", async () => {
    const root = await newRoot()
    await seed(root, { latestVerdict: AWA, decision: { recordedAt: DECIDED_AT } })
    const bad = record(AWA)
    const broken: SpecReviewGateRecord = {
      ...bad,
      iterations: { ...bad.iterations, "2": { ...bad.iterations["2"]!, recorded_at: "not a date" } },
    }
    expect(escalatedAdvisoryDischarged(root, KEY, record(AWA))).toBe(true)
    expect(escalatedAdvisoryDischarged(root, KEY, broken)).toBe(false)
  })
})
