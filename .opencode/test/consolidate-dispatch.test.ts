import type { PluginInput, ToolContext } from "@opencode-ai/plugin"
import { randomUUID } from "node:crypto"
import { mkdir, readFile, readdir, writeFile, rm } from "node:fs/promises"
import { join } from "node:path"
import { tmpdir } from "node:os"
import { describe, expect, it, afterEach } from "vitest"

import { ReviewDispatchPlugin, createConsolidateDispatchTool, createFinalizationDependencies, _getSessionCorrelationMap, finalizeReviewDispatch, deduplicateProposals, readDispatchArtifact } from "../plugins/review-dispatch/index.js"
import { withBun } from "./helpers/bun-runtime.js"
import {
  dispatchDir,
  dispatchParentContext,
  fakeClient,
  makeAggregateDispatchRunner,
  makeBaseInput,
  makePlanEntry,
  makeScratchProjectFactory,
} from "./helpers/aggregate-dispatch-fixtures.js"

/** Build a valid PersistedRunData fixture for writing to disk. */
function runFixture(overrides: {
  agent: string
  run_id?: string
  status?: string
  error?: { code: string; message: string; retryable: boolean }
  findings?: Array<{
    severity: string
    category: string
    description: string
    root_cause: string
    file: string | null
    line: number | null
  }>
  proposals?: Array<{ information: string; tag: string; category?: string }>
  manifestMode?: boolean
  text?: string
  /** Structured finish-reason provenance (RD-FR-060); omitted unless set — older run files carry no key. */
  finishReason?: string | null
  /**
   * Post-submission abort audit record (RD-FR-026); omitted unless set —
   * only runs executeDispatchRun reclassified to success carry the field.
   */
  postSubmissionAbort?: {
    original_status: string
    error_code: string
    error_message: string
    note: string
  }
  /** Usage override; pass null to exercise the absent-usage warning shape. */
  usage?: { cost_usd: number | null; tokens: { input: number; output: number } } | null
}) {
  return {
    correlation_id: randomUUID(),
    run_id: overrides.run_id ?? randomUUID(),
    agent: overrides.agent,
    source: "explicit",
    sequence: 1,
    status: overrides.status ?? "success",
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
    // Explicit undefined check (not ??) so a null usage override stays null —
    // the absent-usage shape child_empty_response warnings must read as
    // unavailable token counts.
    usage:
      overrides.usage !== undefined
        ? overrides.usage
        : { cost_usd: 0.5, tokens: { input: 1000, output: 500 } },
    // Failed/cancelled fixtures need a non-null error for the finalizer's
    // validateRunState; success fixtures keep null.
    error: overrides.error ?? null,
    workflow_verdict: null,
    findings: overrides.findings ?? [],
    proposals: overrides.proposals ?? [],
    text: overrides.text ?? "review output",
    // Structured finish-reason provenance (RD-FR-060): omitted unless
    // explicitly requested — run files that predate the field carry no
    // finish_reason key, which is the pre-change fixture shape.
    ...(overrides.finishReason === undefined ? {} : { finish_reason: overrides.finishReason }),
    ...(overrides.postSubmissionAbort === undefined ? {} : { post_submission_abort: overrides.postSubmissionAbort }),
    read_only: true,
    // Delivery-mode work signal (RD-FR-036): omitted unless explicitly
    // requested — run files that predate the field carry no manifest_mode
    // key, which is the inline fixture shape.
    ...(overrides.manifestMode === undefined ? {} : { manifest_mode: overrides.manifestMode }),
  }
}

/**
 * Generate `count` unique, schema-valid LOW findings (unique file and
 * root_cause per finding). `offset` shifts the generated identifiers so
 * multiple runs produce globally-unique findings for deduplication.
 */
function validFindings(count: number, offset = 0) {
  return Array.from({ length: count }, (_, i) => ({
    severity: "LOW" as const,
    category: "style",
    description: `Finding ${offset + i}`,
    root_cause: `Cause ${offset + i}`,
    file: `file-${offset + i}.ts`,
    line: offset + i + 1,
  }))
}

function noopContext(): ToolContext {
  return {
    sessionID: "consolidate-session",
    messageID: "msg-consolidate",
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

function validInputContext() {
  return {
    kind: "pr" as const,
    pr_number: 686,
    base_ref: "main",
    base_sha: "a".repeat(40),
    head_ref: "feature",
    head_sha: "b".repeat(40),
  }
}

function validChangeProfile() {
  return {
    kind: "diff" as const,
    lines: 100,
    files: 5,
    components: 2,
    security_sensitive: false,
    user_facing: true,
    categories: ["standard" as const],
    tier: "standard" as const,
  }
}

function validPlan() {
  return [
    {
      agent: "divisor-guard",
      decision: "include",
      reason_code: "advisor",
      reason: "Advisor selected",
      source: "advisor",
      sequence: 1,
      read_only: true,
      tier: "standard",
      model: "provider/standard",
      variant: null,
      validation_errors: [],
    },
  ]
}

function validCoverage() {
  return { preflight_verdict: "PASS" as const, checks_total: 5, checks_passed: 5 }
}

/** Default session metadata written to session-metadata.json for consolidation. */
function defaultSessionMetadata(overrides?: Record<string, unknown>) {
  return {
    command: "review-council" as const,
    mode: "code" as const,
    full: false,
    input_context: validInputContext(),
    change_profile: validChangeProfile(),
    plan: validPlan(),
    coverage: validCoverage(),
    ...overrides,
  }
}

/**
 * Plan entries matching runFixture runs (identity = agent + source +
 * sequence; every fixture run uses source "explicit" and sequence 1) so
 * the finalizer's plan-identity and model checks pass. Accepts multiple
 * agents for mixed success/failed sessions.
 */
function explicitRunPlan(...agents: string[]) {
  return agents.map((agent) => ({
    agent,
    decision: "include" as const,
    reason_code: "explicit",
    reason: "Explicitly included",
    source: "explicit" as const,
    sequence: 1,
    read_only: true,
    tier: "standard",
    model: "provider/standard",
    variant: null,
    validation_errors: [],
  }))
}

/** Issue-shaped session metadata overrides for triage-issue dispatch sessions. */
function triageIssueMetadata() {
  return {
    command: "triage-issue" as const,
    mode: "triage" as const,
    input_context: {
      kind: "issue" as const,
      issue_number: 42,
      issue_url: "https://github.com/unbound-force/unbound-force/issues/42",
      content_sha256: "a".repeat(64),
    },
    change_profile: {
      kind: "issue" as const,
      text_bytes: 500,
      comment_count: 3,
      content_sha256: "a".repeat(64),
      matched_rules: [] as string[],
      security_sensitive: false,
      user_facing: true,
      categories: ["standard" as const],
      tier: "standard" as const,
    },
  }
}

// Track temp directories for cleanup.
const cleanupDirs: string[] = []

afterEach(async () => {
  _getSessionCorrelationMap().clear()
  for (const dir of cleanupDirs) {
    try {
      await rm(dir, { recursive: true, force: true })
    } catch {
      // best-effort
    }
  }
  cleanupDirs.length = 0
})

/** Write run fixture files + session metadata and return the correlation_id. */
async function setupDispatchSession(
  runs: ReturnType<typeof runFixture>[],
  metadata?: Record<string, unknown>,
): Promise<string> {
  const correlationId = randomUUID()
  const dir = join(tmpdir(), "opencode", `dispatch-${correlationId}`)
  await mkdir(dir, { recursive: true })
  cleanupDirs.push(dir)
  _getSessionCorrelationMap().set("consolidate-session", correlationId)

  await writeFile(join(dir, "session-metadata.json"), JSON.stringify(defaultSessionMetadata(metadata), null, 2), "utf8")

  for (const run of runs) {
    await writeFile(join(dir, `run-${run.agent}.json`), JSON.stringify(run, null, 2), "utf8")
  }

  return correlationId
}

/**
 * Finalization provenance shared by the detail-mode and proposals describes.
 * The default branch matches the RD-FR-049 suite; the proposals suite passes
 * its own branch explicitly.
 */
function provenance(branch = "opsx/bound-consolidate-dispatch-output") {
  return { branch, commit: "b".repeat(40), workflow_id: "uf.review-council" }
}

/** Scratch project root for finalization runs; the label names the fixture family. */
async function scratchRoot(label = "detail"): Promise<string> {
  const projectRoot = join(tmpdir(), `consolidate-${label}-${randomUUID()}`)
  await mkdir(projectRoot, { recursive: true })
  cleanupDirs.push(projectRoot)
  return projectRoot
}

/**
 * Aggregate-dispatch fixtures shared with the sibling review-dispatch suites
 * (helpers/aggregate-dispatch-fixtures.ts, extracted per default.md CS-004):
 * the scratch project and dispatch runner bind this suite's cleanup
 * registry, and the parent context keeps this suite's session-map key.
 */
const dispatchScratchProject = makeScratchProjectFactory("uf-consolidate-dispatch-", cleanupDirs)

/** Tool context for the shared parent session driving the aggregate dispatches. */
function aggregateParentContext(): ToolContext {
  return dispatchParentContext("aggregate-parent-session")
}

/** Run one aggregate dispatch from the shared parent session; returns its minted correlation. */
const aggregateDispatch = makeAggregateDispatchRunner(aggregateParentContext, cleanupDirs)

async function readPersistedArtifact(result: {
  artifact_path: string | null
}): Promise<any> {
  if (!result.artifact_path) throw new Error("expected artifact_path")
  return JSON.parse(await readFile(result.artifact_path, "utf8"))
}

describe("consolidate_dispatch", () => {
  it("consolidates successful runs with no findings into APPROVE", async () => {
    const correlationId = await setupDispatchSession([
      runFixture({ agent: "divisor-guard" }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.verdict).toBe("APPROVE")
    expect(payload.verdict_reason).toBe("No findings requiring changes")
    expect(payload.findings).toHaveLength(0)
    expect(payload.advisories).toHaveLength(0)
    expect(payload.run_counts.total).toBe(2)
    expect(payload.run_counts.success).toBe(2)
    expect(payload.workflow_result).toEqual({ kind: "council", value: "APPROVE" })
    expect(payload.correlation_id).toBe(correlationId)
    expect(payload.proposals).toBeUndefined()
  })

  it("includes lesson proposals from child runs in output", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-architect",
        proposals: [
          { information: "When extracting a shared lib, keep re-exports for backward compat.", tag: "shared-lib", category: "pattern" },
        ],
      }),
      runFixture({ agent: "divisor-guard" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.proposals).toHaveLength(1)
    expect(payload.proposals[0]).toEqual({
      agent: "divisor-architect",
      information: "When extracting a shared lib, keep re-exports for backward compat.",
      tag: "shared-lib",
      category: "pattern",
    })
  })

  it("escalates to REQUEST CHANGES when HIGH findings exist", async () => {
    const runId1 = randomUUID()
    const correlationId = await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        run_id: runId1,
        findings: [
          { severity: "HIGH", category: "security", description: "Missing auth", root_cause: "No middleware", file: "api.ts", line: 10 },
        ],
      }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.verdict).toBe("REQUEST CHANGES")
    expect(payload.verdict_reason).toContain("HIGH")
    expect(payload.findings).toHaveLength(1)
    expect(payload.findings[0].run_ids).toContain(runId1)
    expect(payload.advisories).toHaveLength(0)
  })

  it("maps MEDIUM findings to APPROVE WITH ADVISORIES", async () => {
    const correlationId = await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: [
          { severity: "MEDIUM", category: "style", description: "Missing docs", root_cause: "No jsdoc", file: "lib.ts", line: 5 },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.verdict).toBe("APPROVE WITH ADVISORIES")
    expect(payload.advisories).toHaveLength(1)
    expect(payload.advisories[0].severity).toBe("MEDIUM")
  })

  it("maps LOW findings to APPROVE WITH ADVISORIES", async () => {
    const correlationId = await setupDispatchSession([
      runFixture({
        agent: "divisor-testing",
        findings: [
          { severity: "LOW", category: "style", description: "Naming convention", root_cause: "camelCase", file: "util.ts", line: 1 },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.verdict).toBe("APPROVE WITH ADVISORIES")
    expect(payload.advisories).toHaveLength(1)
    expect(payload.advisories[0].severity).toBe("LOW")
  })

  it("deduplicates findings by normalized file + root_cause and keeps highest severity", async () => {
    const runId1 = randomUUID()
    const runId2 = randomUUID()
    const correlationId = await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        run_id: runId1,
        findings: [
          { severity: "MEDIUM", category: "security", description: "Possible issue", root_cause: "Missing validation", file: "src/handler.ts", line: 10 },
        ],
      }),
      runFixture({
        agent: "divisor-adversary",
        run_id: runId2,
        findings: [
          // Same file (normalized) + same root_cause but higher severity.
          { severity: "HIGH", category: "security", description: "Definite issue", root_cause: "Missing validation", file: "SRC/HANDLER.TS", line: 10 },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // Deduplicated to one finding with highest severity.
    expect(payload.findings).toHaveLength(1)
    expect(payload.findings[0].severity).toBe("HIGH")
    expect(payload.findings[0].run_ids).toContain(runId1)
    expect(payload.findings[0].run_ids).toContain(runId2)
    expect(payload.verdict).toBe("REQUEST CHANGES")
  })

  // finding-action-verdict D5 (FAV-FR-005): merged duplicates keep the
  // most urgent action with its reason, and the largest effort.
  it("merges duplicate verdicts to the most urgent action and largest effort", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: [
          {
            severity: "MEDIUM", category: "security", description: "Deferred", root_cause: "Missing validation",
            file: "src/handler.ts", line: 10, action: "defer", value_reason: "Guard reason", effort: "S",
          },
        ],
      }),
      runFixture({
        agent: "divisor-adversary",
        findings: [
          {
            severity: "MEDIUM", category: "security", description: "Urgent", root_cause: "Missing validation",
            file: "src/handler.ts", line: 10, action: "act-now", value_reason: "Adversary reason", effort: "M",
          },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const payload = JSON.parse((await tool.execute({}, noopContext())).output)

    expect(payload.findings).toHaveLength(1)
    expect(payload.findings[0]).toMatchObject({ action: "act-now", value_reason: "Adversary reason", effort: "M" })
  })

  it("keeps the largest effort when the more severe duplicate's action wins", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: [
          {
            severity: "LOW", category: "style", description: "Low", root_cause: "Same cause",
            file: "a.ts", line: 1, action: "dont-act", value_reason: "Low reason", effort: "L",
          },
        ],
      }),
      runFixture({
        agent: "divisor-adversary",
        findings: [
          {
            severity: "HIGH", category: "style", description: "High", root_cause: "Same cause",
            file: "a.ts", line: 1, action: "defer", value_reason: "High reason", effort: "S",
          },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const payload = JSON.parse((await tool.execute({}, noopContext())).output)

    expect(payload.findings[0]).toMatchObject({ severity: "HIGH", action: "defer", value_reason: "High reason", effort: "L" })
  })

  it("drops a borrowed verdict that would break the kept severity's floor", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: [
          {
            severity: "LOW", category: "style", description: "Low", root_cause: "Mixed versions",
            file: "a.ts", line: 1, action: "dont-act", value_reason: "Low reason", effort: "S",
          },
        ],
      }),
      runFixture({
        agent: "divisor-adversary",
        findings: [
          // A verdict-less (pre-1.1.0 shape) finding of higher severity.
          { severity: "HIGH", category: "style", description: "High", root_cause: "Mixed versions", file: "a.ts", line: 1 },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const payload = JSON.parse((await tool.execute({}, noopContext())).output)

    expect(payload.findings[0].severity).toBe("HIGH")
    expect(payload.findings[0].action).toBeUndefined()
    expect(payload.findings[0].value_reason).toBeUndefined()
    expect(payload.findings[0].effort).toBe("S")
  })

  // finding-action-verdict FAV-FR-006: the merge verdict is severity-only.
  it("gives a dont-act LOW finding the same verdict as any LOW finding", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: [
          {
            severity: "LOW", category: "style", description: "Nit", root_cause: "Naming",
            file: "a.ts", line: 1, action: "dont-act", value_reason: "Test-only helper", effort: "S",
          },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const payload = JSON.parse((await tool.execute({}, noopContext())).output)

    expect(payload.verdict).toBe("APPROVE WITH ADVISORIES")
  })

  it("counts run statuses correctly", async () => {
    const correlationId = await setupDispatchSession([
      runFixture({ agent: "divisor-guard", status: "success" }),
      runFixture({ agent: "divisor-adversary", status: "failed" }),
      runFixture({ agent: "divisor-testing", status: "cancelled" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.run_counts.total).toBe(3)
    expect(payload.run_counts.success).toBe(1)
    expect(payload.run_counts.failed).toBe(1)
    expect(payload.run_counts.cancelled).toBe(1)
    expect(payload.run_counts.skipped).toBe(0)
  })

  it("excludes failed-run findings and proposals from the payload while still counting the run", async () => {
    const guardRunId = randomUUID()
    const failedRunId = randomUUID()
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        findings: [
          { severity: "MEDIUM", category: "security", description: "Kept finding", root_cause: "Missing check", file: "kept.ts", line: 3 },
        ],
        proposals: [{ information: "Kept lesson", tag: "kept" }],
      }),
      runFixture({
        agent: "divisor-adversary",
        run_id: failedRunId,
        status: "failed",
        error: { code: "child_message_error", message: "session aborted during final response generation", retryable: false },
        findings: [
          { severity: "HIGH", category: "security", description: "Orphaned finding 1", root_cause: "Orphan cause 1", file: "orphan1.ts", line: 7 },
          { severity: "LOW", category: "style", description: "Orphaned finding 2", root_cause: "Orphan cause 2", file: "orphan2.ts", line: 9 },
        ],
        proposals: [{ information: "Orphaned lesson", tag: "orphaned" }],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // RD-FR-025: only the successful run's submissions reach the payload.
    expect(payload.findings).toHaveLength(1)
    expect(payload.findings[0].description).toBe("Kept finding")
    expect(payload.findings[0].run_ids).toEqual([guardRunId])
    expect(payload.proposals).toHaveLength(1)
    expect(payload.proposals[0].agent).toBe("divisor-guard")
    expect(payload.proposals[0].information).toBe("Kept lesson")
    // Every plan run keeps its payload slot; the failed run's entry
    // carries an empty findings array rather than disappearing.
    const failedEntry = payload.runs.find((run) => run.run_id === failedRunId)
    expect(failedEntry.status).toBe("failed")
    expect(failedEntry.findings).toEqual([])
    // run_counts still derive from the full run list.
    expect(payload.run_counts.total).toBe(2)
    expect(payload.run_counts.success).toBe(1)
    expect(payload.run_counts.failed).toBe(1)
  })

  it("emits one orphaned_submissions_excluded warning per failed run with submissions", async () => {
    const guardRunId = randomUUID()
    await setupDispatchSession([
      runFixture({ agent: "divisor-architect" }),
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        status: "failed",
        error: { code: "child_message_error", message: "session aborted during final response generation", retryable: false },
        findings: [
          { severity: "HIGH", category: "security", description: "Orphaned finding 1", root_cause: "Orphan cause 1", file: "orphan1.ts", line: 7 },
          { severity: "MEDIUM", category: "style", description: "Orphaned finding 2", root_cause: "Orphan cause 2", file: "orphan2.ts", line: 9 },
        ],
        proposals: [{ information: "Orphaned lesson", tag: "orphaned" }],
      }),
      // A failed run with no submissions emits no warning entry.
      runFixture({
        agent: "divisor-adversary",
        status: "failed",
        error: { code: "run_failed", message: "reviewer failed before submitting", retryable: true },
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // Exactly one entry: the guard (2 findings + 1 proposal discarded);
    // the empty-submission adversary is absent from warnings.
    expect(payload.warnings).toHaveLength(1)
    expect(payload.warnings[0]).toEqual({
      type: "orphaned_submissions_excluded",
      agent: "divisor-guard",
      run_id: guardRunId,
      discarded_findings: 2,
      discarded_proposals: 1,
    })
    // The empty-submission failed run still occupies its payload slot.
    expect(payload.runs).toHaveLength(3)
  })

  it("excludes schema-invalid harvested submissions from the payload and warns (invalid_submissions_excluded)", async () => {
    const guardRunId = randomUUID()
    const adversaryRunId = randomUUID()
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        findings: [
          { severity: "HIGH", category: "security", description: "Valid finding", root_cause: "Valid cause", file: "ok.ts", line: 1 },
          { category: "security", description: "Missing severity", root_cause: "No severity key", file: "bad.ts", line: 2 } as never,
          "not an object" as never,
        ],
      }),
      runFixture({
        agent: "divisor-adversary",
        run_id: adversaryRunId,
        proposals: [{ information: "Missing tag" } as never, { information: "Valid lesson", tag: "valid" }],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // Only the valid finding reaches the top-level payload.
    expect(payload.findings).toHaveLength(1)
    expect(payload.findings[0].description).toBe("Valid finding")
    expect(payload.findings[0].severity).toBe("HIGH")
    // Per-run findings exclude the invalid entries too, so the payload
    // carries no invalid severity fields anywhere (finalize-shaped).
    const guardEntry = payload.runs.find((run) => run.run_id === guardRunId)
    expect(guardEntry.findings).toHaveLength(1)
    expect(guardEntry.findings[0].description).toBe("Valid finding")
    // Only the valid proposal is collected.
    expect(payload.proposals).toHaveLength(1)
    expect(payload.proposals[0].information).toBe("Valid lesson")
    // One warning per affected run (run files sort alphabetically:
    // adversary before guard), naming what was dropped and why.
    expect(payload.warnings).toEqual([
      {
        type: "invalid_submissions_excluded",
        agent: "divisor-adversary",
        run_id: adversaryRunId,
        invalid_findings: 0,
        invalid_proposals: 1,
        errors: ["proposals[0].tag: Invalid input: expected string, received undefined"],
      },
      {
        type: "invalid_submissions_excluded",
        agent: "divisor-guard",
        run_id: guardRunId,
        invalid_findings: 2,
        invalid_proposals: 0,
        errors: [
          'findings[1].severity: Invalid option: expected one of "CRITICAL"|"HIGH"|"MEDIUM"|"LOW"',
          "findings[2]: Invalid input: expected object, received string",
        ],
      },
    ])
  })

  it("finalizes cleanly when a run file carries invalid submissions instead of rejecting the payload", async () => {
    const projectRoot = join(tmpdir(), `consolidate-invalid-submissions-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const guardRunId = randomUUID()
    await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          run_id: guardRunId,
          findings: [
            { severity: "HIGH", category: "security", description: "Valid finding", root_cause: "Valid cause", file: "ok.ts", line: 1 },
            { severity: "medium", category: "security", description: "Invalid finding", root_cause: "Invalid cause", file: "bad.ts", line: 2 },
          ],
        }),
      ],
      { plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/fix-review-submission-validation",
          commit: "b".repeat(40), // Must match input_context.head_sha
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // Pre-fix, finalize_review_dispatch rejected this payload with
    // "invalid severity fields" (per-run findings plus top-level findings)
    // and stranded the dispatch at code-review-no-success; the exclusion
    // keeps the payload finalize-shaped, so finalization succeeds.
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.errors).toEqual([])
    expect(finalizationResult.operation_verdict).toBe("REQUEST CHANGES")
    // The dropped entry rides along as a warning instead of silently
    // disappearing.
    expect(finalizationResult.warnings).toEqual([
      {
        kind: "invalid_submissions_excluded",
        detail: `agent=divisor-guard run=${guardRunId} invalid=1`,
      },
    ])
  })

  it("caps a run's valid findings at the per-run cardinality bound and warns (run_findings_overflow)", async () => {
    const projectRoot = join(tmpdir(), `consolidate-run-overflow-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const guardRunId = randomUUID()
    // 513 individually-valid findings — one beyond the DispatchRunSchema
    // findings max (512) — as an additive submit sequence (each call caps
    // at 512, accumulation does not) or a foreign-written run file would
    // carry.
    await setupDispatchSession(
      [runFixture({ agent: "divisor-guard", run_id: guardRunId, findings: validFindings(513) })],
      { plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const payloadResult = await tool.execute({}, noopContext())

    const payload = JSON.parse(payloadResult.output)
    // Pre-fix, the 513-entry run flowed into the payload untouched and
    // stranded finalize_review_dispatch on the per-run findings array max;
    // the cap keeps the payload finalize-shaped by count as well as entry.
    const guardEntry = payload.runs.find((run) => run.run_id === guardRunId)
    expect(guardEntry.findings).toHaveLength(512)
    // Keep-first: the first 512 findings survive, the 513th is the overflow.
    expect(guardEntry.findings[511].description).toBe("Finding 511")
    expect(guardEntry.findings.some((finding) => finding.description === "Finding 512")).toBe(false)
    // The consolidated set mirrors the capped per-run set (512 unique).
    expect(payload.findings).toHaveLength(512)
    expect(payload.warnings).toEqual([
      {
        type: "run_findings_overflow",
        agent: "divisor-guard",
        run_id: guardRunId,
        kept_findings: 512,
        overflow_findings: 1,
      },
    ])

    // The capped payload passes the finalize provenance path — the exact
    // array-max rejection this cap exists to eliminate.
    const finalizeResult = await tool.execute(
      {
        provenance: {
          branch: "quick/fix-review-submission-validation",
          commit: "b".repeat(40), // Must match input_context.head_sha
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )
    const finalizationResult = JSON.parse(finalizeResult.output)
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.errors).toEqual([])
    expect(finalizationResult.operation_verdict).toBe("APPROVE WITH ADVISORIES")
    expect(finalizationResult.warnings).toEqual([
      {
        kind: "run_findings_overflow",
        detail: "agent=divisor-guard kept=512 dropped=1",
      },
    ])
  })

  it("emits no overflow warning when a run carries exactly the per-run bound of valid findings", async () => {
    await setupDispatchSession([runFixture({ agent: "divisor-guard", findings: validFindings(512) })])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // The bound is inclusive: exactly 512 valid findings fit the payload
    // with no overflow warning (off-by-one guard for the cap arithmetic).
    expect(payload.runs[0].findings).toHaveLength(512)
    expect(payload.findings).toHaveLength(512)
    expect(payload.warnings).toBeUndefined()
  })

  it("caps consolidated findings at the top-level cardinality bound and warns (consolidated_findings_overflow)", async () => {
    // 600 unique valid findings across two runs (300 each) — over the
    // ReviewDispatchPayloadSchema findings max (512) after deduplication.
    await setupDispatchSession([
      runFixture({ agent: "divisor-adversary", findings: validFindings(300) }),
      runFixture({ agent: "divisor-guard", findings: validFindings(300, 300) }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // Pre-fix, deduplicateFindings returned uncapped output and the payload
    // stranded finalize_review_dispatch on the top-level findings max.
    expect(payload.findings).toHaveLength(512)
    // Keep-first in dedup insertion order: run files sort alphabetically
    // (adversary before guard), so the first 512 unique findings survive.
    expect(payload.findings.some((finding) => finding.description === "Finding 511")).toBe(true)
    expect(payload.findings.some((finding) => finding.description === "Finding 512")).toBe(false)
    // Verdict and advisories derive from the kept set, so the payload stays
    // internally consistent (all LOW findings → APPROVE WITH ADVISORIES).
    expect(payload.verdict).toBe("APPROVE WITH ADVISORIES")
    expect(payload.advisories).toHaveLength(512)
    expect(payload.warnings).toEqual([
      {
        type: "consolidated_findings_overflow",
        kept_findings: 512,
        dropped_findings: 88,
      },
    ])
  })

  it("truncates invalid_submissions_excluded error lines beyond the bound while keeping counts exact", async () => {
    const guardRunId = randomUUID()
    // 25 invalid findings, each failing with exactly one issue (missing
    // severity) — 25 diagnostic lines, five beyond the 20-line bound.
    const invalidFindings = Array.from({ length: 25 }, (_, i) => ({
      category: "security",
      description: `Invalid finding ${i}`,
      root_cause: `Invalid cause ${i}`,
      file: `bad-${i}.ts`,
      line: i + 1,
    }))
    await setupDispatchSession([
      runFixture({ agent: "divisor-guard", run_id: guardRunId, findings: invalidFindings as never }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.findings).toHaveLength(0)
    expect(payload.warnings).toHaveLength(1)
    const warning = payload.warnings[0]
    // The counts stay exact — truncation applies to diagnostics only.
    expect(warning.type).toBe("invalid_submissions_excluded")
    expect(warning.agent).toBe("divisor-guard")
    expect(warning.run_id).toBe(guardRunId)
    expect(warning.invalid_findings).toBe(25)
    expect(warning.invalid_proposals).toBe(0)
    // 20 diagnostic lines plus the truncation note naming the total.
    expect(warning.errors).toHaveLength(21)
    expect(warning.errors.slice(0, 20).every((line) => /^findings\[\d+\]\.severity: /.test(line))).toBe(true)
    expect(warning.errors[20]).toBe("... 5 more validation error line(s) truncated (25 total)")
  })

  it("does not truncate invalid_submissions_excluded error lines at exactly the bound", async () => {
    const invalidFindings = Array.from({ length: 20 }, (_, i) => ({
      category: "security",
      description: `Invalid finding ${i}`,
      root_cause: `Invalid cause ${i}`,
      file: `bad-${i}.ts`,
      line: i + 1,
    }))
    await setupDispatchSession([runFixture({ agent: "divisor-guard", findings: invalidFindings as never })])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    const warning = payload.warnings[0]
    // Exactly at the bound: every line is carried, no truncation note.
    expect(warning.invalid_findings).toBe(20)
    expect(warning.errors).toHaveLength(20)
    expect(warning.errors.some((line) => line.includes("truncated"))).toBe(false)
  })

  it("fails closed as INCONCLUSIVE when every run failed", async () => {
    const projectRoot = join(tmpdir(), `consolidate-zero-success-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const guardRunId = randomUUID()
    await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          run_id: guardRunId,
          status: "failed",
          error: { code: "child_message_error", message: "session aborted during final response generation", retryable: false },
          findings: [
            { severity: "HIGH", category: "security", description: "Orphaned finding", root_cause: "Orphan cause", file: "orphan.ts", line: 7 },
          ],
          proposals: [{ information: "Orphaned lesson", tag: "orphaned" }],
        }),
        runFixture({
          agent: "divisor-adversary",
          status: "failed",
          error: { code: "run_failed", message: "reviewer failed before submitting", retryable: true },
        }),
      ],
      { plan: explicitRunPlan("divisor-guard", "divisor-adversary") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/fix-review-dispatch-recovery",
          commit: "b".repeat(40), // Must match input_context.head_sha
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // RD-FR-007: zero successful runs fail closed. Success scoping must
    // not manufacture an approving result from excluded submissions.
    // fix-dispatch-verdict-derivation (issue #764): emission and
    // validation now share calculatedWorkflowValue, so the zero-success
    // panel finalizes as INCONCLUSIVE instead of being rejected by a
    // value mismatch — the fail-closed verdict is the persisted result.
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.operation_verdict).toBe("INCONCLUSIVE")
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    // The orphaned submissions were excluded from the payload, so no
    // run-state rejections (the pre-fix brick) ride along, and the
    // derived value matches the calculated zero-vote outcome.
    expect(finalizationResult.errors).toEqual([])
    // Warnings ride alongside the fail-closed result: every orphaned
    // submission stays visible (RD-FR-025 zero-success scenario).
    expect(finalizationResult.warnings).toEqual([
      {
        kind: "orphaned_submissions_excluded",
        detail: `agent=divisor-guard run=${guardRunId} findings=1 proposals=1`,
      },
    ])
    // No successful runs means no collected proposals at all.
    expect(finalizationResult.proposals).toBeUndefined()
  })

  it("omits the warnings key when every run succeeds", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: [
          { severity: "MEDIUM", category: "style", description: "Docs gap", root_cause: "No jsdoc", file: "lib.ts", line: 5 },
        ],
      }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // RD-FR-025 all-success scenario: no exclusion warning for successful
    // runs, so the warnings key is omitted entirely — mirroring proposals
    // (PR #776).
    expect(payload.verdict).toBe("APPROVE WITH ADVISORIES")
    expect(payload.findings).toHaveLength(1)
    expect(payload.warnings).toBeUndefined()
  })

  // RD-FR-035 advisory tests. tasks.md names review-dispatch-consolidation.test.ts,
  // but that suite drives finalizeReviewDispatch with payload fixtures only (no run
  // files, no consolidate_dispatch invocation) and the advisory is consolidate-result
  // observability that never reaches the finalizer — so the tool-level tests live
  // here, beside the orphaned_submissions_excluded precedent they extend, and the
  // parser unit tests live in review-dispatch-read-assessment-fields.test.ts beside
  // the parseAssessmentFields precedent the parser reuses.
  it("emits an empty_coverage_attestation advisory for manifest-mode runs with missing or empty attestations (RD-FR-035)", async () => {
    const guardRunId = randomUUID()
    const architectRunId = randomUUID()
    await setupDispatchSession([
      // Missing attestation: the default fixture text carries no marker.
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        manifestMode: true,
        findings: [
          { severity: "MEDIUM", category: "style", description: "Docs gap", root_cause: "No jsdoc", file: "lib.ts", line: 5 },
        ],
      }),
      // Empty attestation: the marker is present but lists no files.
      runFixture({ agent: "divisor-architect", run_id: architectRunId, manifestMode: true, text: "**Files Reviewed**:" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // One advisory per affected run, naming each — readRunFiles sorts by
    // filename, so the architect entry precedes the guard entry.
    expect(payload.warnings).toEqual([
      { type: "empty_coverage_attestation", agent: "divisor-architect", run_id: architectRunId },
      { type: "empty_coverage_attestation", agent: "divisor-guard", run_id: guardRunId },
    ])
    // The advisory is a quality signal only: the verdict derivation and
    // finding set are unchanged — the APPROVE WITH ADVISORIES verdict comes
    // from the MEDIUM finding, exactly as it would without the advisory,
    // and no finding was added for the missing attestation.
    expect(payload.verdict).toBe("APPROVE WITH ADVISORIES")
    expect(payload.findings).toHaveLength(1)
  })

  it("emits no attestation advisory when the manifest-mode run's attestation is populated (RD-FR-035)", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        manifestMode: true,
        text: "Review complete.\n\n**Files Reviewed**:\nsrc/foo.ts\nlib/bar.ts",
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // Populated attestation: no advisory, and with no other warnings the
    // key is omitted entirely — mirroring proposals (PR #776).
    expect(payload.warnings).toBeUndefined()
    expect(payload.verdict).toBe("APPROVE")
  })

  it("never checks inline-mode runs for a coverage attestation (RD-FR-035)", async () => {
    await setupDispatchSession([
      // Inline run (no manifest_mode signal) with no attestation in its
      // text: the prompt carried the full diff inline, so no attestation
      // contract applies.
      runFixture({ agent: "divisor-guard" }),
      // An explicit inline signal (manifest_mode false) is equally unchecked.
      runFixture({ agent: "divisor-architect", manifestMode: false }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.warnings).toBeUndefined()
    expect(payload.verdict).toBe("APPROVE")
  })

  // RD-FR-061 warning tests (task 1.3): like the RD-FR-035 advisory tests
  // above, the warning is consolidate-result observability that never reaches
  // the finalizer, so the tool-level tests live here beside the precedent
  // they extend; the {kind, detail} projection tests live in
  // summary-retrieval.test.ts.
  it("emits a child_empty_response warning for an executor-failed empty reviewer (RD-FR-061, issue #1052 shape)", async () => {
    const guardRunId = randomUUID()
    await setupDispatchSession([
      // Issue #1052 shape after the task 1.1 executor guard: the child
      // exhausted its output budget reasoning, returned no final text, and
      // failed at the executor boundary. Failure results carry no
      // structured finish_reason (RD-FR-060 scopes that to success), so the
      // reason survives only in the fixed error-message format.
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        status: "failed",
        error: {
          code: "child_empty_response",
          message: "child returned no final text (finish reason: length); model=provider/standard",
          retryable: true,
        },
        text: "",
        usage: { cost_usd: 0, tokens: { input: 4096, output: 0 } },
      }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // Exactly one warning with the exact kind string, naming the reviewer
    // and run id; the finish reason is recovered from the executor's error
    // message and the token counts come from the preserved usage — zero
    // output tokens is a meaningful count, not an absent one.
    expect(payload.warnings).toEqual([
      {
        type: "child_empty_response",
        agent: "divisor-guard",
        run_id: guardRunId,
        finish_reason: "length",
        tokens_input: 4096,
        tokens_output: 0,
      },
    ])
    expect(payload.run_counts.failed).toBe(1)
  })

  it("warns for a success run reclassified at dispatch, with unreported provenance reading as null (RD-FR-059/061)", async () => {
    const guardRunId = randomUUID()
    await setupDispatchSession([
      // Executor-bypassing caller shape: recorded success with
      // whitespace-only final text, no structured finish_reason, no usage,
      // and no submissions — dispatch reclassification applies.
      runFixture({ agent: "divisor-guard", run_id: guardRunId, text: "   ", usage: null }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.warnings).toEqual([
      {
        type: "child_empty_response",
        agent: "divisor-guard",
        run_id: guardRunId,
        finish_reason: null,
        tokens_input: null,
        tokens_output: null,
      },
    ])
    expect(payload.run_counts.failed).toBe(1)
  })

  it("carries the structured finish reason for a length-terminated run whose truncated text kept the attestation advisory (RD-FR-061)", async () => {
    const guardRunId = randomUUID()
    await setupDispatchSession([
      // Length-terminated with truncated non-empty text and accepted
      // submissions: verdict-forced success (RD-FR-059), warned with the
      // structured finish reason; the manifest-mode attestation advisory
      // still fires independently because the text is non-empty.
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        manifestMode: true,
        finishReason: "length",
        text: "Truncated review text",
        findings: [
          { severity: "MEDIUM", category: "style", description: "Docs gap", root_cause: "No jsdoc", file: "lib.ts", line: 5 },
        ],
      }),
      runFixture({ agent: "divisor-architect" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.warnings).toEqual([
      {
        type: "child_empty_response",
        agent: "divisor-guard",
        run_id: guardRunId,
        finish_reason: "length",
        tokens_input: 1000,
        tokens_output: 500,
      },
      { type: "empty_coverage_attestation", agent: "divisor-guard", run_id: guardRunId },
    ])
  })

  it("suppresses empty_coverage_attestation for an empty-final-text run regardless of delivery mode (RD-FR-061)", async () => {
    const guardRunId = randomUUID()
    const architectRunId = randomUUID()
    await setupDispatchSession([
      // Executor-failed empty reviewer whose submissions were accepted:
      // restored to success with a forced non-approving verdict (RD-FR-059
      // restore branch), so it sits inside the success-scoped attestation
      // check — the more specific child_empty_response warning replaces
      // the advisory its empty text would otherwise trigger in manifest
      // mode.
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        manifestMode: true,
        status: "failed",
        error: {
          code: "child_empty_response",
          message: "child returned no final text; model=provider/standard",
          retryable: true,
        },
        text: "",
        findings: [
          { severity: "MEDIUM", category: "style", description: "Docs gap", root_cause: "No jsdoc", file: "lib.ts", line: 5 },
        ],
      }),
      // Sibling manifest-mode run with non-empty text and a missing
      // attestation: the advisory still fires for it.
      runFixture({ agent: "divisor-architect", run_id: architectRunId, manifestMode: true }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.warnings).toEqual([
      {
        type: "child_empty_response",
        agent: "divisor-guard",
        run_id: guardRunId,
        finish_reason: null,
        tokens_input: 1000,
        tokens_output: 500,
      },
      { type: "empty_coverage_attestation", agent: "divisor-architect", run_id: architectRunId },
    ])
    // The suppressed advisory's premise: the restored run IS success-scoped
    // (RD-FR-026 precedence), so without the suppression its empty text
    // would have produced an attestation advisory.
    const guardRun = payload.runs.find((run: { run_id: string }) => run.run_id === guardRunId)
    expect(guardRun.status).toBe("success")
    expect(guardRun.workflow_verdict).toBe("REQUEST CHANGES")
  })

  it("emits exactly one child_empty_response warning for a run id repeated across run files (RD-FR-061)", async () => {
    const sharedRunId = randomUUID()
    await setupDispatchSession([
      // Foreign-written duplicate: two run files repeating one run id, both
      // executor-failed empty reviewers.
      runFixture({
        agent: "divisor-adversary",
        run_id: sharedRunId,
        status: "failed",
        error: {
          code: "child_empty_response",
          message: "child returned no final text; model=provider/standard",
          retryable: true,
        },
        text: "",
      }),
      runFixture({
        agent: "divisor-guard",
        run_id: sharedRunId,
        status: "failed",
        error: {
          code: "child_empty_response",
          message: "child returned no final text; model=provider/standard",
          retryable: true,
        },
        text: "",
      }),
      runFixture({ agent: "divisor-architect" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // One warning for the shared run id, naming the first file's agent
    // (readRunFiles sorts by filename: adversary before guard).
    const emptyWarnings = payload.warnings.filter(
      (warning: { type: string }) => warning.type === "child_empty_response",
    )
    expect(emptyWarnings).toHaveLength(1)
    expect(emptyWarnings[0].run_id).toBe(sharedRunId)
    expect(emptyWarnings[0].agent).toBe("divisor-adversary")
    expect(payload.run_counts.failed).toBe(2)
  })

  it("reclassifies a length-terminated run with truncated text and zero submissions to a retryable failure with no vote (RD-FR-059)", async () => {
    const guardRunId = randomUUID()
    await setupDispatchSession([
      // Executor-bypassing caller shape the executor guard cannot catch:
      // recorded success, non-empty truncated text, finish reason length,
      // and zero accepted submissions — dispatch reclassification applies.
      runFixture({ agent: "divisor-guard", run_id: guardRunId, finishReason: "length", text: "Truncated review text" }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // The classification contract (task 2.2): failed, retryable
    // child_empty_response, workflow_verdict null, excluded from
    // successfulPersonaVotes, counted in run_counts.failed.
    const guardRun = payload.runs.find((run: { run_id: string }) => run.run_id === guardRunId)
    expect(guardRun.status).toBe("failed")
    expect(guardRun.error).toEqual({
      code: "child_empty_response",
      message: expect.stringContaining("finish reason length"),
      retryable: true,
    })
    expect(guardRun.workflow_verdict).toBeNull()
    expect(guardRun.findings).toEqual([])
    expect(payload.run_counts).toMatchObject({ total: 2, success: 1, failed: 1 })
    // The incomplete reviewer contributes no vote: the council value is
    // the real reviewer's genuine approval alone.
    expect(payload.workflow_result).toEqual({ kind: "council", value: "APPROVE" })
    expect(payload.warnings).toEqual([
      {
        type: "child_empty_response",
        agent: "divisor-guard",
        run_id: guardRunId,
        finish_reason: "length",
        tokens_input: 1000,
        tokens_output: 500,
      },
    ])
  })

  it("fails closed as INCONCLUSIVE when every reviewer is incomplete with zero submissions (RD-FR-059/RD-FR-007)", async () => {
    await setupDispatchSession([
      // Issue #1052 shape: one reviewer the executor failed as empty, one
      // length-terminated run with truncated text recorded as success —
      // both land failed after reclassification, so no vote exists.
      runFixture({
        agent: "divisor-guard",
        status: "failed",
        error: {
          code: "child_empty_response",
          message: "child returned no final text (finish reason: length); model=provider/standard",
          retryable: true,
        },
        text: "",
      }),
      runFixture({ agent: "divisor-adversary", finishReason: "length", text: "Truncated review text" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // All-failed exhaustion lands on the RD-FR-007 zero-success path:
    // child_empty_response is not an availability error, so the verdict
    // is INCONCLUSIVE — never the pre-fix zero-findings APPROVE.
    expect(payload.verdict).toBe("INCONCLUSIVE")
    expect(payload.workflow_result).toEqual({ kind: "council", value: "INCONCLUSIVE" })
    expect(payload.run_counts).toMatchObject({ total: 2, success: 0, failed: 2 })
    for (const run of payload.runs) {
      expect(run.status).toBe("failed")
      expect(run.workflow_verdict).toBeNull()
    }
    expect(payload.findings).toHaveLength(0)
    expect(payload.proposals).toBeUndefined()
    expect(payload.warnings).toHaveLength(2)
    expect(payload.warnings.every((warning: { type: string }) => warning.type === "child_empty_response")).toBe(true)
  })

  it("forces an incomplete council reviewer with accepted submissions to REQUEST CHANGES across both entry shapes (RD-FR-059)", async () => {
    const projectRoot = join(tmpdir(), `consolidate-forced-council-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const guardRunId = randomUUID()
    const adversaryRunId = randomUUID()
    await setupDispatchSession(
      [
        // Entry shape 1: executor-failed child_empty_response whose
        // submissions were accepted — restored to success (RD-FR-026
        // precedence for the incomplete rule).
        runFixture({
          agent: "divisor-guard",
          run_id: guardRunId,
          status: "failed",
          error: {
            code: "child_empty_response",
            message: "child returned no final text; model=provider/standard",
            retryable: true,
          },
          text: "",
          findings: [
            { severity: "MEDIUM", category: "style", description: "Guard docs gap", root_cause: "No jsdoc", file: "guard.ts", line: 5 },
          ],
        }),
        // Entry shape 2: length-terminated success run with truncated
        // text and accepted submissions — kept success, verdict forced.
        runFixture({
          agent: "divisor-adversary",
          run_id: adversaryRunId,
          finishReason: "length",
          text: "Truncated review text",
          findings: [
            { severity: "MEDIUM", category: "style", description: "Adversary docs gap", root_cause: "No jsdoc", file: "adversary.ts", line: 9 },
          ],
        }),
      ],
      { plan: explicitRunPlan("divisor-guard", "divisor-adversary") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/review-dispatch-a-reviewer-with-empty-ou",
          commit: "b".repeat(40), // Must match input_context.head_sha
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    expect(finalizationResult.status).toBe("success")
    // The forced kind-native verdict passes the finalizer's semantic
    // validation by construction (design D2): a successful run keeps a
    // non-null workflow_verdict inside allowedRunVerdicts(council).
    expect(finalizationResult.errors).toHaveLength(0)
    expect(finalizationResult.operation_verdict).toBe("REQUEST CHANGES")

    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.run_counts).toMatchObject({ total: 2, success: 2, failed: 0 })
    const guardRun = persistedPayload.runs.find((run: { run_id: string }) => run.run_id === guardRunId)
    const adversaryRun = persistedPayload.runs.find((run: { run_id: string }) => run.run_id === adversaryRunId)
    // Both incomplete runs stay successful with the forced non-approving
    // verdict — the restored executor failure included.
    expect(guardRun.status).toBe("success")
    expect(guardRun.workflow_verdict).toBe("REQUEST CHANGES")
    expect(adversaryRun.status).toBe("success")
    expect(adversaryRun.workflow_verdict).toBe("REQUEST CHANGES")
    // Submissions contribute: both runs' findings reach the payload.
    expect(persistedPayload.findings).toHaveLength(2)
    expect(persistedPayload.findings.map((finding: { run_ids: string[] }) => finding.run_ids[0]).sort()).toEqual(
      [guardRunId, adversaryRunId].sort(),
    )
    expect(persistedPayload.workflow_result).toEqual({ kind: "council", value: "REQUEST CHANGES" })
    expect(finalizationResult.warnings).toHaveLength(2)
    expect(
      finalizationResult.warnings.every((warning: { kind: string }) => warning.kind === "child_empty_response"),
    ).toBe(true)
  })

  it("forces an incomplete triage reviewer with accepted submissions to NEEDS-CLARIFICATION across both entry shapes (RD-FR-059)", async () => {
    const projectRoot = join(tmpdir(), `consolidate-forced-triage-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const guardRunId = randomUUID()
    const scribeRunId = randomUUID()
    await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          run_id: guardRunId,
          status: "failed",
          error: {
            code: "child_empty_response",
            message: "child returned no final text; model=provider/standard",
            retryable: true,
          },
          text: "",
          findings: [
            { severity: "MEDIUM", category: "clarity", description: "Guard summary ambiguous", root_cause: "No repro", file: "guard.ts", line: 5 },
          ],
        }),
        runFixture({
          agent: "divisor-scribe",
          run_id: scribeRunId,
          finishReason: "length",
          text: "Truncated review text",
          findings: [
            { severity: "MEDIUM", category: "clarity", description: "Scribe summary ambiguous", root_cause: "No repro", file: "scribe.ts", line: 9 },
          ],
        }),
      ],
      { ...triageIssueMetadata(), plan: explicitRunPlan("divisor-guard", "divisor-scribe") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/review-dispatch-a-reviewer-with-empty-ou",
          commit: "c".repeat(40), // Issue kinds carry no head sha to match
          workflow_id: "uf.triage-issue",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.errors).toHaveLength(0)

    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.run_counts).toMatchObject({ total: 2, success: 2, failed: 0 })
    const guardRun = persistedPayload.runs.find((run: { run_id: string }) => run.run_id === guardRunId)
    const scribeRun = persistedPayload.runs.find((run: { run_id: string }) => run.run_id === scribeRunId)
    // The forced kind-native value for triage is NEEDS-CLARIFICATION —
    // never VALID — for both the restored and the kept entry shape.
    expect(guardRun.status).toBe("success")
    expect(guardRun.workflow_verdict).toBe("NEEDS-CLARIFICATION")
    expect(scribeRun.status).toBe("success")
    expect(scribeRun.workflow_verdict).toBe("NEEDS-CLARIFICATION")
    expect(persistedPayload.findings).toHaveLength(2)
    expect(persistedPayload.workflow_result).toEqual({ kind: "triage", value: "NEEDS-CLARIFICATION" })
    expect(finalizationResult.warnings).toHaveLength(2)
    expect(
      finalizationResult.warnings.every((warning: { kind: string }) => warning.kind === "child_empty_response"),
    ).toBe(true)
  })

  it("forces an incomplete feedback reviewer with accepted submissions to AUTHOR-DECIDES across both entry shapes (RD-FR-059)", async () => {
    const projectRoot = join(tmpdir(), `consolidate-forced-feedback-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const guardRunId = randomUUID()
    const scribeRunId = randomUUID()
    await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          run_id: guardRunId,
          status: "failed",
          error: {
            code: "child_empty_response",
            message: "child returned no final text; model=provider/standard",
            retryable: true,
          },
          text: "",
          findings: [
            { severity: "MEDIUM", category: "style", description: "Guard suggestion", root_cause: "Reviewer preference", file: "guard.ts", line: 5 },
          ],
        }),
        runFixture({
          agent: "divisor-scribe",
          run_id: scribeRunId,
          finishReason: "length",
          text: "Truncated review text",
          findings: [
            { severity: "MEDIUM", category: "style", description: "Scribe suggestion", root_cause: "Reviewer preference", file: "scribe.ts", line: 9 },
          ],
        }),
      ],
      { command: "address-feedback" as const, mode: "feedback" as const, plan: explicitRunPlan("divisor-guard", "divisor-scribe") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/review-dispatch-a-reviewer-with-empty-ou",
          commit: "b".repeat(40), // Must match input_context.head_sha
          workflow_id: "uf.address-feedback",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.errors).toHaveLength(0)

    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.run_counts).toMatchObject({ total: 2, success: 2, failed: 0 })
    const guardRun = persistedPayload.runs.find((run: { run_id: string }) => run.run_id === guardRunId)
    const scribeRun = persistedPayload.runs.find((run: { run_id: string }) => run.run_id === scribeRunId)
    // The forced kind-native value for feedback is AUTHOR-DECIDES —
    // never ACCEPT — for both the restored and the kept entry shape.
    expect(guardRun.status).toBe("success")
    expect(guardRun.workflow_verdict).toBe("AUTHOR-DECIDES")
    expect(scribeRun.status).toBe("success")
    expect(scribeRun.workflow_verdict).toBe("AUTHOR-DECIDES")
    expect(persistedPayload.findings).toHaveLength(2)
    expect(persistedPayload.workflow_result).toEqual({ kind: "feedback", value: "AUTHOR-DECIDES" })
    expect(finalizationResult.warnings).toHaveLength(2)
    expect(
      finalizationResult.warnings.every((warning: { kind: string }) => warning.kind === "child_empty_response"),
    ).toBe(true)
  })

  it("keeps a post-submission-abort run's findings-derived verdict untouched by the incomplete-response rule (RD-FR-026)", async () => {
    await setupDispatchSession([
      // RD-FR-026 shape: the child's lesson proposal was accepted, then
      // its session aborted mid-final-message. executeDispatchRun already
      // reclassified it to success with non-empty partial text and no
      // finish reason — the incomplete-response rule MUST leave it alone.
      runFixture({
        agent: "divisor-guard",
        text: "Partial final response before the abort",
        proposals: [{ information: "Aborted reviewer lesson", tag: "aborted" }],
        postSubmissionAbort: {
          original_status: "failed",
          error_code: "child_message_error",
          error_message: "session aborted during final response generation",
          note: "Run reclassified from failed to success per RD-FR-026 (fix-review-dispatch-recovery design D2, issue #751).",
        },
      }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // The abort run is not incomplete: it keeps success and derives its
    // verdict from its (zero) findings — APPROVE, not the forced
    // REQUEST CHANGES an incomplete run with submissions would carry.
    const guardRun = payload.runs.find((run: { agent: string }) => run.agent === "divisor-guard")
    expect(guardRun.status).toBe("success")
    expect(guardRun.workflow_verdict).toBe("APPROVE")
    expect(payload.workflow_result).toEqual({ kind: "council", value: "APPROVE" })
    expect(payload.verdict).toBe("APPROVE")
    expect(payload.run_counts).toMatchObject({ total: 2, success: 2, failed: 0 })
    // Its accepted proposal still contributes.
    expect(payload.proposals).toHaveLength(1)
    expect(payload.proposals[0].information).toBe("Aborted reviewer lesson")
    // No incomplete signal fires for the abort run.
    expect(payload.warnings).toBeUndefined()
  })

  it("yields a non-approving council when an incomplete reviewer's forced vote meets a clean approval (RD-FR-059)", async () => {
    const guardRunId = randomUUID()
    await setupDispatchSession([
      // Issue #1052 outcome shape: one incomplete reviewer whose
      // submissions were accepted (restored, forced non-approving vote)
      // plus one real reviewer whose clean review approves.
      runFixture({
        agent: "divisor-guard",
        run_id: guardRunId,
        status: "failed",
        error: {
          code: "child_empty_response",
          message: "child returned no final text; model=provider/standard",
          retryable: true,
        },
        text: "",
        findings: [
          { severity: "MEDIUM", category: "style", description: "Docs gap", root_cause: "No jsdoc", file: "lib.ts", line: 5 },
        ],
      }),
      runFixture({ agent: "divisor-adversary" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // The council is non-approving: the incomplete reviewer's forced
    // REQUEST CHANGES vote drags the outcome away from the real
    // reviewer's approval — pre-fix this panel returned APPROVE.
    expect(payload.verdict).toBe("REQUEST CHANGES")
    expect(payload.workflow_result).toEqual({ kind: "council", value: "REQUEST CHANGES" })
    const guardRun = payload.runs.find((run: { run_id: string }) => run.run_id === guardRunId)
    const adversaryRun = payload.runs.find((run: { agent: string }) => run.agent === "divisor-adversary")
    // The incomplete reviewer's vote did not approve...
    expect(guardRun.status).toBe("success")
    expect(guardRun.workflow_verdict).toBe("REQUEST CHANGES")
    // ...while the real reviewer's own findings-derived vote stands.
    expect(adversaryRun.workflow_verdict).toBe("APPROVE")
    // The incomplete reviewer's submissions still contribute.
    expect(payload.findings).toHaveLength(1)
    expect(payload.findings[0].run_ids).toEqual([guardRunId])
    expect(payload.run_counts).toMatchObject({ total: 2, success: 2, failed: 0 })
    expect(payload.warnings).toEqual([
      {
        type: "child_empty_response",
        agent: "divisor-guard",
        run_id: guardRunId,
        finish_reason: null,
        tokens_input: 1000,
        tokens_output: 500,
      },
    ])
  })

  it("finalizes a mixed session whose failed run carried accepted submissions (issue #751)", async () => {
    const projectRoot = join(tmpdir(), `consolidate-751-repro-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // Issue #751 shape: the guard child's findings and lesson proposal
    // were accepted, then its session aborted at the model context
    // ceiling during final-response generation. The run is recorded
    // failed while its harvested submissions persist; one other reviewer
    // succeeded.
    const guardRunId = randomUUID()
    const adversaryRunId = randomUUID()
    await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          run_id: guardRunId,
          status: "failed",
          error: { code: "child_message_error", message: "session aborted during final response generation", retryable: false },
          findings: [
            { severity: "HIGH", category: "security", description: "Orphaned finding 1", root_cause: "Orphan cause 1", file: "orphan1.ts", line: 7 },
            { severity: "MEDIUM", category: "security", description: "Orphaned finding 2", root_cause: "Orphan cause 2", file: "orphan2.ts", line: 9 },
          ],
          proposals: [{ information: "Orphaned lesson", tag: "orphaned" }],
        }),
        runFixture({
          agent: "divisor-adversary",
          run_id: adversaryRunId,
          findings: [
            { severity: "MEDIUM", category: "style", description: "Kept finding", root_cause: "Missing docs", file: "lib.ts", line: 5 },
          ],
          proposals: [{ information: "Kept lesson", tag: "kept" }],
        }),
      ],
      { plan: explicitRunPlan("divisor-guard", "divisor-adversary") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/fix-review-dispatch-recovery",
          commit: "b".repeat(40), // Must match input_context.head_sha
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // The regression: before RD-FR-025 the guard's harvested findings
    // flowed into the payload and the finalizer rejected it ("non-success
    // run must not vote or emit findings") with no recovery path — a
    // permanently unfinalizable dispatch. Success-scoped consolidation
    // keeps the dispatch finalizable.
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.errors).toHaveLength(0)
    expect(finalizationResult.operation_verdict).toBe("APPROVE WITH ADVISORIES")
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")

    // The persisted payload validates with the orphaned submissions
    // excluded: only the successful adversary contributes.
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.findings).toHaveLength(1)
    expect(persistedPayload.findings[0].run_ids).toEqual([adversaryRunId])
    const persistedGuard = persistedPayload.runs.find((run) => run.run_id === guardRunId)
    expect(persistedGuard.status).toBe("failed")
    expect(persistedGuard.findings).toEqual([])
    expect(persistedPayload.run_counts.total).toBe(2)
    expect(persistedPayload.run_counts.success).toBe(1)
    expect(persistedPayload.run_counts.failed).toBe(1)

    // The warning names the failed run with its discarded counts.
    expect(finalizationResult.warnings).toEqual([
      {
        kind: "orphaned_submissions_excluded",
        detail: `agent=divisor-guard run=${guardRunId} findings=2 proposals=1`,
      },
    ])

    // Returned proposals come from the successful run only.
    expect(finalizationResult.proposals).toHaveLength(1)
    expect(finalizationResult.proposals[0].agent).toBe("divisor-adversary")
    expect(finalizationResult.proposals[0].information).toBe("Kept lesson")
  })

  it("maps triage-issue command to triage workflow result", async () => {
    const correlationId = await setupDispatchSession(
      [runFixture({ agent: "divisor-guard" })],
      {
        command: "triage-issue",
        mode: "triage",
        input_context: {
          kind: "issue" as const,
          issue_number: 42,
          issue_url: "https://github.com/unbound-force/unbound-force/issues/42",
          content_sha256: "a".repeat(64),
        },
        change_profile: {
          kind: "issue" as const,
          text_bytes: 500,
          comment_count: 3,
          content_sha256: "a".repeat(64),
          matched_rules: [],
          security_sensitive: false,
          user_facing: true,
          categories: ["standard" as const],
          tier: "standard" as const,
        },
      },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.workflow_result.kind).toBe("triage")
    expect(payload.workflow_result.value).toBe("VALID")
  })

  it("maps address-feedback APPROVE WITH ADVISORIES to AUTHOR-DECIDES", async () => {
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          findings: [
            { severity: "MEDIUM", category: "style", description: "Needs improvement", root_cause: "Convention gap", file: "a.ts", line: 1 },
          ],
        }),
      ],
      { command: "address-feedback", mode: "feedback" },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.workflow_result.kind).toBe("feedback")
    expect(payload.workflow_result.value).toBe("AUTHOR-DECIDES")
  })

  it("maps address-feedback APPROVE (no findings) to ACCEPT", async () => {
    const correlationId = await setupDispatchSession(
      [runFixture({ agent: "divisor-guard" })],
      { command: "address-feedback", mode: "feedback" },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.workflow_result.kind).toBe("feedback")
    expect(payload.workflow_result.value).toBe("ACCEPT")
  })

  it("maps address-feedback REQUEST CHANGES to AUTHOR-DECIDES", async () => {
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          findings: [
            { severity: "HIGH", category: "security", description: "Blocker", root_cause: "Missing auth", file: "a.ts", line: 1 },
          ],
        }),
      ],
      { command: "address-feedback", mode: "feedback" },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.workflow_result.kind).toBe("feedback")
    // REQUEST CHANGES escalates to the author under the feedback
    // projection: allowed feedback run verdicts are only
    // ACCEPT/AUTHOR-DECIDES (FR-001 totality).
    expect(payload.workflow_result.value).toBe("AUTHOR-DECIDES")
    expect(payload.runs[0].workflow_verdict).toBe("AUTHOR-DECIDES")
    // The top-level verdict is the lossless back-projection of the
    // native value (RD-FR-008), not the raw severity-derived verdict.
    expect(payload.verdict).toBe("APPROVE WITH ADVISORIES")
  })

  it("fails closed as not_found when no dispatch session exists for the session", async () => {
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    // RD-FR-027: an unresolvable id fails closed with the same
    // not_found envelope dispatch_status emits for the condition
    // (PR #776), not a generic error string.
    const payload = JSON.parse(result.output)
    expect(payload.status).toBe("not_found")
    expect(payload.message).toBe("no dispatch session for this session")
    expect(payload.runs).toEqual([])
  })

  it("fails closed as not_found for a supplied correlation_id with no dispatch session directory", async () => {
    const correlationId = randomUUID()
    _getSessionCorrelationMap().set("consolidate-session", correlationId)

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    // Resolved-id shape mirrors dispatch_status: correlation_id echoed,
    // no message key (PR #776).
    const payload = JSON.parse(result.output)
    expect(payload.status).toBe("not_found")
    expect(payload.correlation_id).toBe(correlationId)
    expect(payload.runs).toEqual([])
  })

  it("returns error when dispatch directory exists but has no run files", async () => {
    const correlationId = randomUUID()
    const dir = join(tmpdir(), "opencode", `dispatch-${correlationId}`)
    await mkdir(dir, { recursive: true })
    cleanupDirs.push(dir)
    _getSessionCorrelationMap().set("consolidate-session", correlationId)
    await writeFile(join(dir, "session-metadata.json"), JSON.stringify(defaultSessionMetadata()), "utf8")

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    expect(result.output).toContain("no run files found")
  })

  it("returns error when a run file contains invalid JSON", async () => {
    const correlationId = randomUUID()
    const dir = join(tmpdir(), "opencode", `dispatch-${correlationId}`)
    await mkdir(dir, { recursive: true })
    cleanupDirs.push(dir)
    _getSessionCorrelationMap().set("consolidate-session", correlationId)
    await writeFile(join(dir, "session-metadata.json"), JSON.stringify(defaultSessionMetadata()), "utf8")
    await writeFile(join(dir, "run-divisor-guard.json"), "not valid json", "utf8")

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    expect(result.output).toContain("failed to read run-divisor-guard.json")
  })

  it("preserves plan_version: 1 in the output payload", async () => {
    const correlationId = await setupDispatchSession([
      runFixture({ agent: "divisor-guard" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    expect(payload.plan_version).toBe(1)
    expect(payload.plan).toEqual(validPlan())
  })

  it("finalizes internally when provenance is provided", async () => {
    const projectRoot = join(tmpdir(), `consolidate-provenance-test-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // The run's run_id is auto-generated by runFixture; capture it
    // so we can verify it appears in the finalization result.
    const guardRun = runFixture({
      agent: "divisor-guard",
      proposals: [{ information: "Test lesson from provenance path", tag: "test-tag" }],
    })
    // Provenance commit MUST match input_context.head_sha for semantic validation.
    const headSha = "b".repeat(40)
    const correlationId = await setupDispatchSession([guardRun], {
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
    })

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/test-branch",
          commit: headSha, // Must match input_context.head_sha
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // When provenance is provided, the result is a finalization result, not a raw payload.
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.operation_verdict).toBe("APPROVE")
    expect(finalizationResult.correlation_id).toBe(correlationId)
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    expect(finalizationResult.errors).toHaveLength(0)
    expect(finalizationResult.proposals).toHaveLength(1)
    expect(finalizationResult.proposals[0].agent).toBe("divisor-guard")
    expect(finalizationResult.proposals[0].information).toBe("Test lesson from provenance path")
  })

  describe("host-fallback panel finalization (RD-FR-037)", () => {
    /** Build a host-source run with the dispatcher-recorded host provenance shape. */
    function hostRunFixture(agent: string, resolvedParentVariant: string | null) {
      return {
        ...runFixture({ agent }),
        source: "host" as const,
        requested_model: null,
        provider: null,
        model_id: null,
        variant: null,
        resolved_parent_model: "p/m",
        resolved_parent_variant: resolvedParentVariant,
        reported_model: "p/m",
      }
    }

    /** Host-fallback plan entry matching the run's identity (agent + source + sequence). */
    function hostFallbackPlan(agent: string) {
      return {
        agent,
        decision: "include" as const,
        reason_code: "host-fallback",
        reason: "no explicit or advisor run; use the active host model",
        source: "host" as const,
        sequence: 1,
        read_only: true,
        tier: null,
        model: null,
        variant: null,
        validation_errors: [],
      }
    }

    it("finalizes a provenance-carrying panel that includes a host-fallback run", async () => {
      // RD-FR-037 "Host-fallback panel finalizes cleanly" — the #901
      // reproduction at the unit seam: a panel whose plan includes a
      // host-fallback entry alongside a regular explicit run. Before the
      // dispatch-core host branch, the host run carried advisor-shaped
      // provenance and validateRunModel rejected it with four defects,
      // bricking finalization despite the native verdict; the
      // dispatcher-recorded host shape finalizes with zero errors.
      const projectRoot = join(tmpdir(), `consolidate-host-finalize-${randomUUID()}`)
      await mkdir(projectRoot, { recursive: true })
      cleanupDirs.push(projectRoot)

      const headSha = "b".repeat(40)
      const correlationId = await setupDispatchSession(
        [
          hostRunFixture("divisor-guard", "active"),
          runFixture({ agent: "divisor-adversary" }),
        ],
        {
          plan: [
            hostFallbackPlan("divisor-guard"),
            ...explicitRunPlan("divisor-adversary"),
          ],
        },
      )

      const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
      const result = await tool.execute(
        {
          provenance: {
            branch: "opsx/host-fallback-provenance",
            commit: headSha, // Must match input_context.head_sha
            workflow_id: "uf.review-council",
          },
        },
        noopContext(),
      )

      const finalizationResult = JSON.parse(result.output)
      expect(finalizationResult.status).toBe("success")
      expect(finalizationResult.operation_verdict).toBe("APPROVE")
      expect(finalizationResult.correlation_id).toBe(correlationId)
      expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
      expect(finalizationResult.errors).toHaveLength(0)
      const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
      expect(persistedPayload.runs).toHaveLength(2)
      const hostRun = persistedPayload.runs.find((run: { source: string }) => run.source === "host")
      expect(hostRun).toBeDefined()
      expect(hostRun.requested_model).toBeNull()
      expect(hostRun.resolved_parent_model).toBe("p/m")
    })

    it("finalizes a variant-less host run (resolved_parent_variant null) cleanly", async () => {
      // RD-FR-037 "Host run without an active variant": the writer contract
      // of resolveHostModel permits a null variant, and the finalizer raises
      // no defect for it.
      const projectRoot = join(tmpdir(), `consolidate-host-variantless-${randomUUID()}`)
      await mkdir(projectRoot, { recursive: true })
      cleanupDirs.push(projectRoot)

      const headSha = "b".repeat(40)
      const correlationId = await setupDispatchSession(
        [hostRunFixture("divisor-guard", null)],
        { plan: [hostFallbackPlan("divisor-guard")] },
      )

      const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
      const result = await tool.execute(
        {
          provenance: {
            branch: "opsx/host-fallback-provenance",
            commit: headSha, // Must match input_context.head_sha
            workflow_id: "uf.review-council",
          },
        },
        noopContext(),
      )

      const finalizationResult = JSON.parse(result.output)
      expect(finalizationResult.status).toBe("success")
      expect(finalizationResult.operation_verdict).toBe("APPROVE")
      expect(finalizationResult.correlation_id).toBe(correlationId)
      expect(finalizationResult.errors).toHaveLength(0)
      const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
      expect(persistedPayload.runs).toHaveLength(1)
      expect(persistedPayload.runs[0].resolved_parent_variant).toBeNull()
    })
  })

  describe("host-resolution early-exit consolidation (RD-FR-038)", () => {
    it("fails closed as INCONCLUSIVE when an included plan entry early-exited without a run file", async () => {
      // RD-FR-038 "Early exit is not a redispatch target": the
      // host-fallback entry early-exited during host resolution (a
      // structural cause), so no run file exists for it — the explicit
      // panel member did run. Consolidation MUST fail closed: the
      // finalizer finds no run for the included entry and the verdict is
      // INCONCLUSIVE, never silently dropping the missing reviewer from
      // the panel.
      const projectRoot = join(tmpdir(), `consolidate-early-exit-${randomUUID()}`)
      await mkdir(projectRoot, { recursive: true })
      cleanupDirs.push(projectRoot)

      const headSha = "b".repeat(40)
      const correlationId = await setupDispatchSession(
        [runFixture({ agent: "divisor-adversary" })],
        {
          plan: [
            {
              agent: "divisor-guard",
              decision: "include",
              reason_code: "host-fallback",
              reason: "no explicit or advisor run; use the active host model",
              source: "host",
              sequence: 1,
              read_only: true,
              tier: null,
              model: null,
              variant: null,
              validation_errors: [],
            },
            ...explicitRunPlan("divisor-adversary"),
          ],
        },
      )

      const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
      const result = await tool.execute(
        {
          provenance: {
            branch: "opsx/split-host-resolution-failure-classes",
            commit: headSha, // Must match input_context.head_sha
            workflow_id: "uf.review-council",
          },
        },
        noopContext(),
      )

      const finalizationResult = JSON.parse(result.output)
      expect(finalizationResult.status).toBe("failed")
      expect(finalizationResult.operation_verdict).toBe("INCONCLUSIVE")
      expect(finalizationResult.correlation_id).toBe(correlationId)
      expect(finalizationResult.artifact_path).toBeNull()
      expect(finalizationResult.errors).toContain("included plan entry divisor-guard/1 has no run")
    })
  })

  it("internally finalizes a triage-issue dispatch with native NEEDS-CLARIFICATION run verdicts", async () => {
    const projectRoot = join(tmpdir(), `consolidate-triage-finalize-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // One successful run with LOW findings: runVerdict is APPROVE WITH
    // ADVISORIES, which the triage projection maps to NEEDS-CLARIFICATION.
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          findings: [
            { severity: "LOW", category: "clarity", description: "Summary is ambiguous", root_cause: "No reproduction steps", file: null, line: null },
          ],
        }),
      ],
      { ...triageIssueMetadata(), plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/dispatch-finalize-determinism",
          commit: "c".repeat(40),
          workflow_id: "uf.triage-issue",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(correlationId)
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    // FR-001: native run verdicts satisfy allowedRunVerdicts(), so the
    // finalizer no longer rejects the payload with "verdict outside triage".
    // The rejection text itself is pinned on the failure path by
    // finalize-error-boundaries.test.ts.
    expect(finalizationResult.errors).toHaveLength(0)
    // Top-level verdict stays generic; runs and workflow_result are triage-native.
    expect(finalizationResult.operation_verdict).toBe("APPROVE WITH ADVISORIES")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.runs).toHaveLength(1)
    expect(persistedPayload.runs[0].workflow_verdict).toBe("NEEDS-CLARIFICATION")
    expect(persistedPayload.workflow_result).toEqual({ kind: "triage", value: "NEEDS-CLARIFICATION" })
    // The native verdict flows through the persona projection unchanged.
    expect(`Native verdict: ${persistedPayload.runs[0].workflow_verdict}`).toBe("Native verdict: NEEDS-CLARIFICATION")
  })

  it("internally finalizes a triage-issue dispatch with HIGH findings as INVALID", async () => {
    const projectRoot = join(tmpdir(), `consolidate-triage-blocking-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // HIGH findings make runVerdict REQUEST CHANGES; the triage projection
    // maps it to INVALID, whose back-projection is the generic REQUEST
    // CHANGES verdict. This is the load-bearing branch of FR-001 totality
    // for triage: without the mapping, run verdicts are rejected with
    // "verdict outside triage" (the production incident class).
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          findings: [
            { severity: "HIGH", category: "security", description: "Blocker", root_cause: "Missing auth", file: null, line: null },
          ],
        }),
      ],
      { ...triageIssueMetadata(), plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/dispatch-finalize-determinism",
          commit: "c".repeat(40),
          workflow_id: "uf.triage-issue",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(correlationId)
    expect(finalizationResult.errors).toHaveLength(0)
    // INVALID back-projects to the generic REQUEST CHANGES verdict.
    expect(finalizationResult.operation_verdict).toBe("REQUEST CHANGES")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.runs).toHaveLength(1)
    expect(persistedPayload.runs[0].workflow_verdict).toBe("INVALID")
    expect(persistedPayload.workflow_result).toEqual({ kind: "triage", value: "INVALID" })
    expect(persistedPayload.verdict).toBe("REQUEST CHANGES")
    expect(persistedPayload.findings).toHaveLength(1)
    expect(persistedPayload.findings[0].severity).toBe("HIGH")
  })

  it("internally finalizes an address-feedback dispatch with native AUTHOR-DECIDES run verdicts", async () => {
    const projectRoot = join(tmpdir(), `consolidate-feedback-finalize-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // Same LOW-findings shape: APPROVE WITH ADVISORIES maps to
    // AUTHOR-DECIDES under the feedback projection.
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          findings: [
            { severity: "LOW", category: "style", description: "Suggestion only", root_cause: "Reviewer preference", file: "a.ts", line: 1 },
          ],
        }),
      ],
      { command: "address-feedback" as const, mode: "feedback" as const, plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/dispatch-finalize-determinism",
          // Provenance commit MUST match input_context.head_sha for non-issue kinds.
          commit: "b".repeat(40),
          workflow_id: "uf.address-feedback",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(correlationId)
    expect(finalizationResult.errors).toHaveLength(0)
    expect(finalizationResult.operation_verdict).toBe("APPROVE WITH ADVISORIES")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.runs).toHaveLength(1)
    expect(persistedPayload.runs[0].workflow_verdict).toBe("AUTHOR-DECIDES")
    expect(persistedPayload.workflow_result).toEqual({ kind: "feedback", value: "AUTHOR-DECIDES" })
  })

  it("internally finalizes an address-feedback dispatch with HIGH findings as AUTHOR-DECIDES", async () => {
    const projectRoot = join(tmpdir(), `consolidate-feedback-blocking-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // HIGH findings make runVerdict REQUEST CHANGES; the feedback
    // projection must escalate to AUTHOR-DECIDES so run verdicts,
    // workflow_result, and allowedRunVerdicts() agree and internal
    // finalization succeeds for the blocking class (FR-001 totality).
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          findings: [
            { severity: "HIGH", category: "security", description: "Blocker", root_cause: "Missing auth", file: "a.ts", line: 1 },
          ],
        }),
      ],
      { command: "address-feedback" as const, mode: "feedback" as const, plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/dispatch-finalize-determinism",
          // Provenance commit MUST match input_context.head_sha for non-issue kinds.
          commit: "b".repeat(40),
          workflow_id: "uf.address-feedback",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(correlationId)
    expect(finalizationResult.errors).toHaveLength(0)
    // The top-level generic verdict is the lossless back-projection of the
    // native AUTHOR-DECIDES value (RD-FR-008); the HIGH finding remains
    // recorded in the payload findings for the human gate.
    expect(finalizationResult.operation_verdict).toBe("APPROVE WITH ADVISORIES")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.runs).toHaveLength(1)
    expect(persistedPayload.runs[0].workflow_verdict).toBe("AUTHOR-DECIDES")
    expect(persistedPayload.workflow_result).toEqual({ kind: "feedback", value: "AUTHOR-DECIDES" })
    expect(persistedPayload.verdict).toBe("APPROVE WITH ADVISORIES")
    expect(persistedPayload.findings).toHaveLength(1)
    expect(persistedPayload.findings[0].severity).toBe("HIGH")
  })

  it("finalizes a split address-feedback panel via internal finalization and an unmodified payload", async () => {
    // Issue #764 regression shape (observed on PR #761): one reviewer
    // fully accepts (zero findings → run verdict ACCEPT) while another
    // documents a MEDIUM finding (run verdict AUTHOR-DECIDES). Before
    // fix-dispatch-verdict-derivation the emitter derived the top-level
    // value from the consolidated severity ladder (AUTHOR-DECIDES
    // whenever any finding exists) while the finalizer recomputed the
    // persona-vote value (ACCEPT whenever any successful run voted
    // ACCEPT) — a deterministic, retry-proof rejection. Emission and
    // validation now share calculatedWorkflowValue, so the panel
    // finalizes. Distinct personas keep the plan identities unique and
    // the two votes separate in successfulPersonaVotes.
    const splitPanelRuns = () => [
      runFixture({ agent: "divisor-guard" }),
      runFixture({
        agent: "divisor-adversary",
        findings: [
          {
            severity: "MEDIUM",
            category: "style",
            description: "Inconsistent error wrapping across finalization paths",
            root_cause: "Missing operation context in wrapped error",
            file: "lib/review-dispatch.ts",
            line: 42,
          },
        ],
      }),
    ]
    const splitPanelPlan = [...explicitRunPlan("divisor-guard"), ...explicitRunPlan("divisor-adversary")]

    // Phase 1: internal finalization with provenance.
    const projectRoot = join(tmpdir(), `consolidate-feedback-split-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const finalizeCorrelationId = await setupDispatchSession(splitPanelRuns(), {
      command: "address-feedback" as const,
      mode: "feedback" as const,
      plan: splitPanelPlan,
    })

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/fix-dispatch-verdict-derivation",
          // Provenance commit MUST match input_context.head_sha for non-issue kinds.
          commit: "b".repeat(40),
          workflow_id: "uf.address-feedback",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // Errors asserted first so a regression fails with the finalizer's
    // rejection text (value mismatch), not just a status mismatch.
    expect(finalizationResult.errors).toEqual([])
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(finalizeCorrelationId)
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    // Any successful ACCEPT vote decides a feedback panel; the value is
    // ACCEPT and its lossless back-projection is APPROVE (RD-FR-008).
    expect(finalizationResult.operation_verdict).toBe("APPROVE")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.workflow_result).toEqual({ kind: "feedback", value: "ACCEPT" })
    expect(persistedPayload.verdict).toBe("APPROVE")
    // The MEDIUM finding is retained as the author's decision input and
    // in the severity-derived verdict_reason, while advisories stay
    // empty because the projected verdict is APPROVE, not ADVISORIES
    // (design D3 fixed-point ordering).
    expect(persistedPayload.findings).toHaveLength(1)
    expect(persistedPayload.findings[0].severity).toBe("MEDIUM")
    expect(persistedPayload.advisories).toHaveLength(0)
    expect(persistedPayload.verdict_reason).toContain("MEDIUM")
    // The split survives in the kind-native run verdicts.
    expect(persistedPayload.runs).toHaveLength(2)
    const runVerdicts = new Map<string, string>()
    for (const run of persistedPayload.runs) {
      runVerdicts.set(run.agent, run.workflow_verdict)
    }
    expect(runVerdicts.get("divisor-guard")).toBe("ACCEPT")
    expect(runVerdicts.get("divisor-adversary")).toBe("AUTHOR-DECIDES")
    // The canonical decision records APPROVED with both native votes.
    expect(finalizationResult.review_verdict).toBe("APPROVED")
    const personaSummaries = persistedPayload.runs.filter((run: { workflow_verdict: string | null }) => run.workflow_verdict != null).map((run: { workflow_verdict: string | null }) => `Native verdict: ${run.workflow_verdict}`)
    expect(personaSummaries).toContain("Native verdict: ACCEPT")
    expect(personaSummaries).toContain("Native verdict: AUTHOR-DECIDES")

    // Phase 2: without provenance the same session shape returns a raw
    // payload that finalizes unmodified (Composability First: no caller
    // transformation between consolidate and finalize).
    const payloadRoot = join(tmpdir(), `consolidate-feedback-split-payload-${randomUUID()}`)
    await mkdir(payloadRoot, { recursive: true })
    cleanupDirs.push(payloadRoot)

    const payloadCorrelationId = await setupDispatchSession(splitPanelRuns(), {
      command: "address-feedback" as const,
      mode: "feedback" as const,
      plan: splitPanelPlan,
    })

    const payloadTool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const payloadResult = await payloadTool.execute({}, noopContext())

    const returnedPayload = JSON.parse(payloadResult.output)
    expect(returnedPayload.correlation_id).toBe(payloadCorrelationId)
    expect(returnedPayload).not.toHaveProperty("status")
    expect(returnedPayload).not.toHaveProperty("artifact_path")
    expect(returnedPayload.workflow_result).toEqual({ kind: "feedback", value: "ACCEPT" })
    expect(returnedPayload.verdict).toBe("APPROVE")
    expect(returnedPayload.findings).toHaveLength(1)
    expect(returnedPayload.advisories).toHaveLength(0)

    // Submit the returned payload unmodified: structural (strict schema)
    // and semantic validation must both pass.
    const externalFinalization = await finalizeReviewDispatch(
      {
        payload: returnedPayload,
        provenance: {
          branch: "opsx/fix-dispatch-verdict-derivation",
          commit: "b".repeat(40),
          workflow_id: "uf.address-feedback",
        },
      },
      createFinalizationDependencies(payloadRoot),
    )

    expect(externalFinalization.errors).toEqual([])
    expect(externalFinalization.status).toBe("success")
    expect(externalFinalization.operation_verdict).toBe("APPROVE")
    expect(externalFinalization.artifact_path).toContain(".uf/artifacts/dispatch/")
    // The persisted runs are exactly the returned runs — no transformation.
    expect(externalFinalization.review_dispatch?.payload.runs).toEqual(returnedPayload.runs)
  })

  it("finalizes a split-majority triage panel via internal finalization and an unmodified payload", async () => {
    // Issue #764 triage shape: a split-majority panel where two
    // reviewers vote VALID (zero findings) while one documents a HIGH
    // finding (run verdict INVALID). Before fix-dispatch-verdict-
    // derivation the emitter derived the top-level value from the
    // consolidated severity ladder (INVALID whenever any HIGH finding
    // exists) while the finalizer recomputed the persona majority
    // (triageMajority: two VALID votes beat one INVALID) — a
    // deterministic, retry-proof rejection. Emission and validation
    // now share calculatedWorkflowValue, so the majority decides and
    // the panel finalizes. Distinct personas keep the plan identities
    // unique and the three votes separate in successfulPersonaVotes.
    const splitPanelRuns = () => [
      runFixture({ agent: "divisor-guard" }),
      runFixture({
        agent: "divisor-adversary",
        findings: [
          {
            severity: "HIGH",
            category: "clarity",
            description: "Issue lacks acceptance criteria for the reported regression",
            root_cause: "No reproduction steps or expected-behavior section",
            file: null,
            line: null,
          },
        ],
      }),
      runFixture({ agent: "divisor-architect" }),
    ]
    const splitPanelPlan = [
      ...explicitRunPlan("divisor-guard"),
      ...explicitRunPlan("divisor-adversary"),
      ...explicitRunPlan("divisor-architect"),
    ]

    // Phase 1: internal finalization with provenance.
    const projectRoot = join(tmpdir(), `consolidate-triage-split-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    const finalizeCorrelationId = await setupDispatchSession(splitPanelRuns(), {
      ...triageIssueMetadata(),
      plan: splitPanelPlan,
    })

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/fix-dispatch-verdict-derivation",
          // Issue-kind contexts carry no head_sha, so the commit
          // equality rule does not apply; keep the pattern anyway.
          commit: "b".repeat(40),
          workflow_id: "uf.triage-issue",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // Errors asserted first so a regression fails with the finalizer's
    // rejection text (value mismatch), not just a status mismatch.
    expect(finalizationResult.errors).toEqual([])
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(finalizeCorrelationId)
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    // The persona majority decides a triage panel: two VALID votes
    // beat one INVALID, so the value is VALID and its lossless
    // back-projection is APPROVE (RD-FR-008).
    expect(finalizationResult.operation_verdict).toBe("APPROVE")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.workflow_result).toEqual({ kind: "triage", value: "VALID" })
    expect(persistedPayload.verdict).toBe("APPROVE")
    // The HIGH finding is retained as the triage decision input and in
    // the severity-derived verdict_reason, while advisories stay empty
    // because the projected verdict is APPROVE, not ADVISORIES (design
    // D3 fixed-point ordering).
    expect(persistedPayload.findings).toHaveLength(1)
    expect(persistedPayload.findings[0].severity).toBe("HIGH")
    expect(persistedPayload.advisories).toHaveLength(0)
    expect(persistedPayload.verdict_reason).toContain("HIGH")
    // The split survives in the kind-native run verdicts.
    expect(persistedPayload.runs).toHaveLength(3)
    const runVerdicts = new Map<string, string>()
    for (const run of persistedPayload.runs) {
      runVerdicts.set(run.agent, run.workflow_verdict)
    }
    expect(runVerdicts.get("divisor-guard")).toBe("VALID")
    expect(runVerdicts.get("divisor-adversary")).toBe("INVALID")
    expect(runVerdicts.get("divisor-architect")).toBe("VALID")
    // The canonical decision records the triage majority.
    expect(finalizationResult.review_verdict).toBe("APPROVED")
    const personaSummaries = persistedPayload.runs.filter((run: { workflow_verdict: string | null }) => run.workflow_verdict != null).map((run: { workflow_verdict: string | null }) => `Native verdict: ${run.workflow_verdict}`)
    expect(personaSummaries).toContain("Native verdict: VALID")
    expect(personaSummaries).toContain("Native verdict: INVALID")

    // Phase 2: without provenance the same session shape returns a raw
    // payload that finalizes unmodified (Composability First: no caller
    // transformation between consolidate and finalize).
    const payloadRoot = join(tmpdir(), `consolidate-triage-split-payload-${randomUUID()}`)
    await mkdir(payloadRoot, { recursive: true })
    cleanupDirs.push(payloadRoot)

    const payloadCorrelationId = await setupDispatchSession(splitPanelRuns(), {
      ...triageIssueMetadata(),
      plan: splitPanelPlan,
    })

    const payloadTool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const payloadResult = await payloadTool.execute({}, noopContext())

    const returnedPayload = JSON.parse(payloadResult.output)
    expect(returnedPayload.correlation_id).toBe(payloadCorrelationId)
    expect(returnedPayload).not.toHaveProperty("status")
    expect(returnedPayload).not.toHaveProperty("artifact_path")
    expect(returnedPayload.workflow_result).toEqual({ kind: "triage", value: "VALID" })
    expect(returnedPayload.verdict).toBe("APPROVE")
    expect(returnedPayload.findings).toHaveLength(1)
    expect(returnedPayload.advisories).toHaveLength(0)

    // Submit the returned payload unmodified: structural (strict schema)
    // and semantic validation must both pass.
    const externalFinalization = await finalizeReviewDispatch(
      {
        payload: returnedPayload,
        provenance: {
          branch: "opsx/fix-dispatch-verdict-derivation",
          commit: "b".repeat(40),
          workflow_id: "uf.triage-issue",
        },
      },
      createFinalizationDependencies(payloadRoot),
    )

    expect(externalFinalization.errors).toEqual([])
    expect(externalFinalization.status).toBe("success")
    expect(externalFinalization.operation_verdict).toBe("APPROVE")
    expect(externalFinalization.artifact_path).toContain(".uf/artifacts/dispatch/")
    // The persisted runs are exactly the returned runs — no transformation.
    expect(externalFinalization.review_dispatch?.payload.runs).toEqual(returnedPayload.runs)
  })

  it("keeps council mixed-severity panel output identical to the severity-derived behavior", async () => {
    // FR-011 non-regression guard (fix-dispatch-verdict-derivation): a
    // council panel where one reviewer documents a HIGH finding (run
    // verdict REQUEST CHANGES) while another submits none (run verdict
    // APPROVE). Council kind is immune to the split-panel defect: the
    // strictest persona vote equals the severity ladder over the union
    // of successful runs' findings, because per-run votes are
    // themselves severity-derived and the ladder is monotone under
    // union. The derivation fix therefore MUST NOT alter this output —
    // the panel keeps the severity-derived REQUEST CHANGES verdict,
    // findings, advisories, and verdict_reason; the TC-001 dual-run
    // against the pre-fix plugin proves the output byte-identical.
    // Distinct personas keep the plan identities unique and the two
    // votes separate in successfulPersonaVotes.
    const projectRoot = join(tmpdir(), `consolidate-council-mixed-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // Default session metadata is the council shape (review-council/code);
    // only the two-entry explicit plan overrides it.
    const guardRunId = randomUUID()
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          run_id: guardRunId,
          findings: [
            {
              severity: "HIGH",
              category: "security",
              description: "Artifact persisted without provenance validation",
              root_cause: "Missing commit equality check before persistence",
              file: "lib/review-dispatch.ts",
              line: 42,
            },
          ],
        }),
        runFixture({ agent: "divisor-adversary" }),
      ],
      { plan: [...explicitRunPlan("divisor-guard"), ...explicitRunPlan("divisor-adversary")] },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/fix-dispatch-verdict-derivation",
          // Provenance commit MUST match input_context.head_sha for non-issue kinds.
          commit: "b".repeat(40),
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // Errors asserted first so a regression surfaces the finalizer's
    // rejection text rather than a bare status mismatch.
    expect(finalizationResult.errors).toEqual([])
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(correlationId)
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    // The severity-derived verdict is REQUEST CHANGES, unchanged by the
    // vote-based derivation: the strictest persona vote (the
    // HIGH-findings run) equals the severity ladder over the union.
    expect(finalizationResult.operation_verdict).toBe("REQUEST CHANGES")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.workflow_result).toEqual({ kind: "council", value: "REQUEST CHANGES" })
    expect(persistedPayload.verdict).toBe("REQUEST CHANGES")
    // The HIGH finding is consolidated with its contributing run, the
    // verdict_reason stays severity-derived (FR-012), and advisories
    // stay empty because the verdict is REQUEST CHANGES, not
    // APPROVE WITH ADVISORIES.
    expect(persistedPayload.findings).toHaveLength(1)
    expect(persistedPayload.findings[0].severity).toBe("HIGH")
    expect(persistedPayload.findings[0].run_ids).toContain(guardRunId)
    expect(persistedPayload.verdict_reason).toContain("HIGH")
    expect(persistedPayload.advisories).toHaveLength(0)
    // The split survives in the kind-native run verdicts.
    expect(persistedPayload.runs).toHaveLength(2)
    const runVerdicts = new Map<string, string>()
    for (const run of persistedPayload.runs) {
      runVerdicts.set(run.agent, run.workflow_verdict)
    }
    expect(runVerdicts.get("divisor-guard")).toBe("REQUEST CHANGES")
    expect(runVerdicts.get("divisor-adversary")).toBe("APPROVE")
    // The canonical decision records the blocking outcome with both votes.
    expect(finalizationResult.review_verdict).toBe("CHANGES_REQUESTED")
    const personaSummaries = persistedPayload.runs.filter((run: { workflow_verdict: string | null }) => run.workflow_verdict != null).map((run: { workflow_verdict: string | null }) => `Native verdict: ${run.workflow_verdict}`)
    expect(personaSummaries).toContain("Native verdict: REQUEST CHANGES")
    expect(personaSummaries).toContain("Native verdict: APPROVE")
  })

  it("finalizes a zero-successful-runs panel as INCONCLUSIVE instead of a value-mismatch rejection", async () => {
    // Task 3.4 regression shape (fix-dispatch-verdict-derivation):
    // every panel run failed before voting — no findings, null run
    // verdicts, plain non-availability error codes. Before the fix the
    // emitter derived the top-level value from the consolidated
    // severity ladder (APPROVE over empty findings) while the finalizer
    // recomputed the zero-success outcome via noSuccessResult
    // (INCONCLUSIVE) — a deterministic, retry-proof value-mismatch
    // rejection. Emission and validation now share
    // calculatedWorkflowValue, so the panel finalizes: with zero
    // successful votes the value is INCONCLUSIVE — the plain error
    // codes are not availability-classified, so noSuccessResult cannot
    // yield UNAVAILABLE — and the verdict is the pass-through
    // back-projection. Both runs carry errors and empty findings so
    // validateRunState's non-success rules hold (failed runs must not
    // vote or emit findings), and distinct personas keep the plan
    // identities unique.
    const projectRoot = join(tmpdir(), `consolidate-council-zero-success-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // Default session metadata is the council shape (review-council/code);
    // only the two-entry explicit plan overrides it.
    const childSessionFailed = {
      code: "child_session_failed",
      message: "Child session exited before producing an assessment.",
      retryable: true,
    }
    const correlationId = await setupDispatchSession(
      [
        runFixture({ agent: "divisor-guard", status: "failed", error: childSessionFailed }),
        runFixture({ agent: "divisor-adversary", status: "failed", error: childSessionFailed }),
      ],
      { plan: [...explicitRunPlan("divisor-guard"), ...explicitRunPlan("divisor-adversary")] },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute(
      {
        provenance: {
          branch: "opsx/fix-dispatch-verdict-derivation",
          // Provenance commit MUST match input_context.head_sha for non-issue kinds.
          commit: "b".repeat(40),
          workflow_id: "uf.review-council",
        },
      },
      noopContext(),
    )

    const finalizationResult = JSON.parse(result.output)
    // Errors asserted first so a regression surfaces the finalizer's
    // rejection text (value mismatch), not just a status mismatch.
    expect(finalizationResult.errors).toEqual([])
    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.correlation_id).toBe(correlationId)
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    // Zero successful votes: noSuccessResult decides INCONCLUSIVE and
    // the pass-through back-projection keeps the verdict INCONCLUSIVE.
    expect(finalizationResult.operation_verdict).toBe("INCONCLUSIVE")
    const persistedPayload = (await readPersistedArtifact(finalizationResult)).payload
    expect(persistedPayload.workflow_result).toEqual({ kind: "council", value: "INCONCLUSIVE" })
    expect(persistedPayload.verdict).toBe("INCONCLUSIVE")
    // No findings, no advisories, and the failed runs never voted.
    expect(persistedPayload.findings).toHaveLength(0)
    expect(persistedPayload.advisories).toHaveLength(0)
    expect(persistedPayload.run_counts.total).toBe(2)
    expect(persistedPayload.run_counts.success).toBe(0)
    expect(persistedPayload.run_counts.failed).toBe(2)
    // Design D4 cosmetic quirk: verdict_reason stays severity-derived
    // beside the availability outcome — documented, not a mismatch.
    expect(persistedPayload.verdict_reason).toBe("No findings requiring changes")
    // The failed runs carry null verdicts (they contribute no votes).
    expect(persistedPayload.runs).toHaveLength(2)
    const runVerdicts = new Map<string, string>()
    for (const run of persistedPayload.runs) {
      runVerdicts.set(run.agent, run.workflow_verdict)
    }
    expect(runVerdicts.get("divisor-guard")).toBe(null)
    expect(runVerdicts.get("divisor-adversary")).toBe(null)
    // The canonical decision records the INCONCLUSIVE outcome (the
    // canonical-decision mapping passes availability outcomes through),
    // and no persona verdicts exist because no run succeeded.
    expect(finalizationResult.review_verdict).toBe("INCONCLUSIVE")
    expect(persistedPayload.runs.filter((run: { workflow_verdict: string | null }) => run.workflow_verdict != null)).toHaveLength(0)
  })

  it("returns finalization payload JSON when provenance is omitted", async () => {
    const correlationId = await setupDispatchSession([
      runFixture({ agent: "divisor-guard" }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    // No provenance — should return raw payload.
    const result = await tool.execute({}, noopContext())

    const payload = JSON.parse(result.output)
    // When provenance is omitted, we get the raw payload (not a finalization result).
    expect(payload.verdict).toBe("APPROVE")
    expect(payload.correlation_id).toBe(correlationId)
    // Raw payload has no "status" or "artifact_path" fields.
    expect(payload).not.toHaveProperty("status")
    expect(payload).not.toHaveProperty("artifact_path")
  })

  it("returns a triage payload without provenance that finalizes after stripping observability fields", async () => {
    const projectRoot = join(tmpdir(), `consolidate-triage-payload-${randomUUID()}`)
    await mkdir(projectRoot, { recursive: true })
    cleanupDirs.push(projectRoot)

    // No proposals and no failed runs: the returned payload carries no
    // observability data — the warnings key is omitted when empty (PR #776).
    const correlationId = await setupDispatchSession(
      [
        runFixture({
          agent: "divisor-guard",
          findings: [
            { severity: "LOW", category: "clarity", description: "Summary is ambiguous", root_cause: "No reproduction steps", file: null, line: null },
          ],
        }),
      ],
      { ...triageIssueMetadata(), plan: explicitRunPlan("divisor-guard") },
    )

    // No provenance: the tool returns the raw finalization payload.
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({}, noopContext())

    const returnedPayload = JSON.parse(result.output)
    // Raw payload shape: no finalization-result fields, native run verdicts.
    expect(returnedPayload.correlation_id).toBe(correlationId)
    expect(returnedPayload).not.toHaveProperty("status")
    expect(returnedPayload).not.toHaveProperty("artifact_path")
    expect(returnedPayload.runs).toHaveLength(1)
    expect(returnedPayload.runs[0].workflow_verdict).toBe("NEEDS-CLARIFICATION")
    expect(returnedPayload.workflow_result).toEqual({ kind: "triage", value: "NEEDS-CLARIFICATION" })

    // The result carries the top-level warnings observability field when
    // anything was excluded (RD-FR-025) and may carry proposals; both keys
    // are omitted when empty (PR #776). The finalizer payload schema is
    // strict, so the
    // caller strips those non-payload fields before external finalization
    // (the split the tool description documents); payload content itself is
    // submitted unmodified.
    const payloadForFinalization = { ...returnedPayload }
    delete payloadForFinalization.proposals
    delete payloadForFinalization.warnings

    // Submit the returned payload: structural (strict schema) and semantic
    // validation must both pass with native run verdicts.
    const finalizationResult = await finalizeReviewDispatch(
      {
        payload: payloadForFinalization,
        provenance: {
          branch: "opsx/dispatch-finalize-determinism",
          commit: "c".repeat(40),
          workflow_id: "uf.triage-issue",
        },
      },
      createFinalizationDependencies(projectRoot),
    )

    expect(finalizationResult.status).toBe("success")
    expect(finalizationResult.errors).toHaveLength(0)
    expect(finalizationResult.artifact_path).toContain(".uf/artifacts/dispatch/")
    // The persisted runs are exactly the returned runs — no transformation.
    expect(finalizationResult.review_dispatch?.payload.runs).toEqual(returnedPayload.runs)
  })
})

describe("consolidate_dispatch latest-dispatch resolution (RD-CR-001, issue #794)", () => {
  it("resolves the latest aggregate dispatch when no correlation_id is supplied", async () => {
    await withBun(async () => {
      const { directory, diffPath } = await dispatchScratchProject()
      const hooks = await ReviewDispatchPlugin.server({
        client: fakeClient(),
        directory,
        worktree: directory,
      } as unknown as PluginInput)

      // Workflow A dispatches two reviewers under its minted correlation...
      const firstCorrelation = await aggregateDispatch(
        hooks,
        makeBaseInput(diffPath, [makePlanEntry({ agent: "divisor-guard", sequence: 1 }), makePlanEntry({ agent: "divisor-adversary", sequence: 2 })], "opsx/workflow-a"),
      )
      // ...then workflow B dispatches a different panel from the SAME parent
      // session, minting a second, distinct dispatch session (issue #794).
      const secondCorrelation = await aggregateDispatch(
        hooks,
        makeBaseInput(diffPath, [makePlanEntry({ agent: "divisor-architect", sequence: 1 }), makePlanEntry({ agent: "divisor-testing", sequence: 2 })], "opsx/workflow-b"),
      )
      expect(secondCorrelation).not.toBe(firstCorrelation)

      // No-provenance consolidation resolves the LATEST dispatch session: the
      // session map was re-pointed by workflow B's invocation.
      const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
      const result = await tool.execute({}, aggregateParentContext())

      const payload = JSON.parse(result.output)
      expect(payload.correlation_id).toBe(secondCorrelation)
      expect(payload.run_counts.total).toBe(2)
      const agents = payload.runs.map((run: { agent: string }) => run.agent).sort()
      expect(agents).toEqual(["divisor-architect", "divisor-testing"])
      // The resolved payload carries workflow B's persisted session metadata.
      expect(payload.input_context.head_ref).toBe("opsx/workflow-b")
    })
  })

  it("retrieves the earlier dispatch's payload via explicit correlation_id", async () => {
    await withBun(async () => {
      const { directory, diffPath } = await dispatchScratchProject()
      const hooks = await ReviewDispatchPlugin.server({
        client: fakeClient(),
        directory,
        worktree: directory,
      } as unknown as PluginInput)

      const firstCorrelation = await aggregateDispatch(
        hooks,
        makeBaseInput(diffPath, [makePlanEntry({ agent: "divisor-guard", sequence: 1 }), makePlanEntry({ agent: "divisor-adversary", sequence: 2 })], "opsx/workflow-a"),
      )
      const secondCorrelation = await aggregateDispatch(
        hooks,
        makeBaseInput(diffPath, [makePlanEntry({ agent: "divisor-architect", sequence: 1 }), makePlanEntry({ agent: "divisor-testing", sequence: 2 })], "opsx/workflow-b"),
      )
      expect(secondCorrelation).not.toBe(firstCorrelation)

      // Explicit C1 retrieves workflow A's payload: its run files and session
      // metadata survived workflow B's invocation untouched.
      const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
      const result = await tool.execute({ correlation_id: firstCorrelation }, aggregateParentContext())

      const payload = JSON.parse(result.output)
      expect(payload.correlation_id).toBe(firstCorrelation)
      expect(payload.run_counts.total).toBe(2)
      const agents = payload.runs.map((run: { agent: string }) => run.agent).sort()
      expect(agents).toEqual(["divisor-adversary", "divisor-guard"])
      // Workflow A's own session metadata — not workflow B's — fed the payload.
      expect(payload.input_context.head_ref).toBe("opsx/workflow-a")
    })
  })

  it("fails closed as not_found after a session-less all-skip invocation re-points the map", async () => {
    await withBun(async () => {
      const { directory, diffPath } = await dispatchScratchProject()
      const hooks = await ReviewDispatchPlugin.server({
        client: fakeClient(),
        directory,
        worktree: directory,
      } as unknown as PluginInput)

      // A completed dispatch under C1...
      const firstCorrelation = await aggregateDispatch(
        hooks,
        makeBaseInput(diffPath, [makePlanEntry({ agent: "divisor-guard", sequence: 1 })], "opsx/workflow-a"),
      )
      // ...then an all-skip invocation: it mints a fresh correlation and
      // re-points the map but returns before creating any dispatch session.
      const skipped = await hooks.tool.dispatch_review_runs.execute(
        makeBaseInput(diffPath, [makePlanEntry({ agent: "divisor-adversary", decision: "skip", sequence: 1 })], "opsx/workflow-b"),
        aggregateParentContext(),
      )
      const skippedMeta = skipped.metadata as Record<string, unknown>
      expect(skippedMeta.status).toBe("ok")
      expect(skippedMeta.runs_skipped).toBe(1)
      const skippedCorrelation = skippedMeta.correlation_id as string
      expect(skippedCorrelation).not.toBe(firstCorrelation)

      // No-provenance consolidation fails closed as not_found under the
      // session-less correlation — it must NOT return workflow A's payload.
      const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
      const notFound = JSON.parse((await tool.execute({}, aggregateParentContext())).output)
      expect(notFound.status).toBe("not_found")
      expect(notFound.correlation_id).toBe(skippedCorrelation)
      expect(notFound.runs).toEqual([])
      expect(notFound.message).toBeUndefined()

      // The explicit correlation_id still retrieves the earlier dispatch.
      const recovered = JSON.parse((await tool.execute({ correlation_id: firstCorrelation }, aggregateParentContext())).output)
      expect(recovered.correlation_id).toBe(firstCorrelation)
      expect(recovered.runs.map((run: { agent: string }) => run.agent)).toEqual(["divisor-guard"])
    })
  })
})

describe("consolidate_dispatch detail modes and compact finalization (RD-FR-049, RD-FR-051)", () => {
  const SUMMARY_KEY_ORDER = [
    "correlation_id",
    "proposals",
    "warnings",
    "verdict",
    "verdict_reason",
    "run_counts",
    "coverage",
    "findings",
    "advisories",
    "findings_truncated",
    "advisories_truncated",
    "proposals_truncated",
    "warnings_truncated",
  ]
  // RD-FR-066 amends RD-FR-051's compact order: failure_record (when a
  // record was persisted) follows artifact_path, errors_truncated rides
  // with the other observability flags, and errors stays the final key.
  const COMPACT_KEY_ORDER = [
    "status",
    "operation_verdict",
    "correlation_id",
    "artifact_path",
    "failure_record",
    "review_verdict",
    "run_counts",
    "proposals",
    "warnings",
    "proposals_truncated",
    "warnings_truncated",
    "errors_truncated",
    "calculated_assessment",
    "errors",
  ]
  const BODY_KEYS = ["plan", "runs", "input_context", "change_profile", "plan_version", "workflow_result", "command", "mode", "full"]

  /** Keys of `actual` must appear in the same relative order as in `order`. */
  function expectKeyOrder(actual: Record<string, unknown>, order: readonly string[]) {
    const keys = Object.keys(actual)
    expect(keys.every((key) => order.includes(key))).toBe(true)
    expect(keys).toEqual(order.filter((key) => keys.includes(key)))
  }

  async function artifactFiles(projectRoot: string): Promise<string[]> {
    const { readdir } = await import("node:fs/promises")
    try {
      return await readdir(join(projectRoot, ".uf", "artifacts", "dispatch"))
    } catch {
      return []
    }
  }

  it("registers detail, provenance, and correlation_id on the tool surface", () => {
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    expect(Object.keys(tool.args).sort()).toEqual(["correlation_id", "detail", "provenance"])
    expect(tool.description).toContain("detail")
    expect(tool.description).toContain("artifact_path")
    expect(tool.description).not.toContain("When omitted, returns the payload JSON")
  })

  it("documents the whole-or-absent errors preview and failure_record (RD-FR-066 D7)", () => {
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    // The errors-cap sentence now describes complete-or-dropped entries and
    // the failure_record locator, not per-string truncation: a regression to
    // the stale "capped at 5 strings of 256 characters" claim must fail.
    expect(tool.description).not.toContain("capped at 5 strings of 256 characters")
    expect(tool.description).toContain("failure_record")
    expect(tool.description).toContain("immediately after artifact_path")
    expect(tool.description).toContain("complete or dropped whole")
    expect(tool.description).toContain("errors_truncated")
    expect(tool.description).toContain("read_dispatch_artifact section errors")
  })

  it("returns only the summary field set, omitting empty optional keys", async () => {
    const correlationId = await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: [
          { severity: "HIGH", category: "security", description: "Missing auth", root_cause: "No middleware", file: "api.ts", line: 10 },
        ],
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute({ detail: "summary" }, noopContext())
    const summary = JSON.parse(result.output)

    expect(Object.keys(summary)).toEqual([
      "correlation_id",
      "verdict",
      "verdict_reason",
      "run_counts",
      "coverage",
      "findings",
      "advisories",
    ])
    expect(summary.correlation_id).toBe(correlationId)
    expect(summary.verdict).toBe("REQUEST CHANGES")
    expect(summary.findings).toEqual([
      { severity: "HIGH", category: "security", description: "Missing auth", file: "api.ts", line: 10 },
    ])
    for (const key of [...BODY_KEYS, "artifact_path"]) {
      expect(summary).not.toHaveProperty(key)
    }
    // Retrieval-only output is compact JSON, not pretty-printed.
    expect(result.output).not.toContain("\n")
  })

  it("places proposals and warnings ahead of findings in a summary", async () => {
    await setupDispatchSession([
      runFixture({
        agent: "divisor-guard",
        findings: validFindings(2),
        proposals: [{ information: "Keep summaries bounded.", tag: "review-dispatch", category: "pattern" }],
      }),
      runFixture({
        agent: "divisor-adversary",
        status: "failed",
        error: { code: "provider_error", message: "upstream failed", retryable: false },
        findings: validFindings(1, 10),
      }),
    ])

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const summary = JSON.parse((await tool.execute({ detail: "summary" }, noopContext())).output)

    expectKeyOrder(summary, SUMMARY_KEY_ORDER)
    expect(summary.proposals).toEqual([
      { agent: "divisor-guard", information: "Keep summaries bounded.", tag: "review-dispatch", category: "pattern" },
    ])
    expect(summary.warnings).toHaveLength(1)
    expect(summary.warnings[0].kind).toBe("orphaned_submissions_excluded")
    expect(summary.warnings[0].detail).toMatch(/^agent=divisor-adversary run=[0-9a-f-]+ findings=1 proposals=0$/)
  })

  it("keeps the full shape when detail is omitted or explicitly full", async () => {
    await setupDispatchSession([runFixture({ agent: "divisor-guard" })])
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))

    const omitted = JSON.parse((await tool.execute({}, noopContext())).output)
    const explicit = JSON.parse((await tool.execute({ detail: "full" }, noopContext())).output)

    for (const key of BODY_KEYS) {
      expect(omitted).toHaveProperty(key)
    }
    expect(explicit).toEqual(omitted)
    // Full mode omits both observability keys when empty.
    expect(omitted).not.toHaveProperty("proposals")
    expect(omitted).not.toHaveProperty("warnings")
  })

  it("rejects detail summary combined with provenance and persists nothing", async () => {
    const projectRoot = await scratchRoot()
    await setupDispatchSession([runFixture({ agent: "divisor-guard" })], { plan: explicitRunPlan("divisor-guard") })

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const result = await tool.execute({ detail: "summary", provenance: provenance() }, noopContext())

    expect(result.output).toContain("consolidate_dispatch validation failed")
    expect(result.output).toContain("detail: summary is only valid without provenance")
    expect(await artifactFiles(projectRoot)).toEqual([])
  })

  it("rejects an unknown detail value before reading any session", async () => {
    // The correlation has no dispatch directory: a schema-first rejection
    // reports a validation failure rather than not_found.
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(tmpdir()))
    const result = await tool.execute(
      { detail: "everything", correlation_id: randomUUID() } as unknown as Record<string, never>,
      noopContext(),
    )

    expect(result.output).toContain("consolidate_dispatch validation failed")
    expect(result.output).not.toContain("not_found")
  })

  it("returns the compact result on successful finalization", async () => {
    const projectRoot = await scratchRoot()
    const correlationId = await setupDispatchSession(
      [runFixture({ agent: "divisor-guard", proposals: [{ information: "Lesson", tag: "tag" }] })],
      { plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const compact = JSON.parse((await tool.execute({ provenance: provenance() }, noopContext())).output)

    expectKeyOrder(compact, COMPACT_KEY_ORDER)
    expect(compact.status).toBe("success")
    expect(compact.correlation_id).toBe(correlationId)
    expect(compact.review_verdict).toBe("APPROVED")
    expect(compact.calculated_assessment).toEqual({ authoritative: true })
    expect(compact).not.toHaveProperty("review_dispatch")

    const artifact = await readPersistedArtifact(compact)
    expect(compact.run_counts).toEqual(artifact.payload.run_counts)
    // Findings and advisories are persisted ahead of plan and runs so a
    // head-only read of the artifact still reaches them.
    const payloadKeys = Object.keys(artifact.payload)
    expect(payloadKeys.indexOf("advisories")).toBeLessThan(payloadKeys.indexOf("plan"))
    expect(payloadKeys.indexOf("findings")).toBeLessThan(payloadKeys.indexOf("runs"))
  })

  it("returns a null calculated_assessment on validation rejection", async () => {
    const projectRoot = await scratchRoot()
    const correlationId = await setupDispatchSession(
      [runFixture({ agent: "divisor-guard" })],
      { plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    // The commit does not match input_context.head_sha: semantic rejection.
    const compact = JSON.parse(
      (await tool.execute({ provenance: { ...provenance(), commit: "c".repeat(40) } }, noopContext())).output,
    )

    expect(compact.status).toBe("failed")
    expect(compact.artifact_path).toBeNull()
    expect(compact.calculated_assessment).toBeNull()
    expect(compact.review_verdict).toBeNull()
    expect(compact.errors.length).toBeGreaterThan(0)
    // RD-FR-066: the semantic failure persists a failure record keyed by
    // the dispatch's correlation id (design D3) instead of an artifact.
    expect(compact.failure_record).toEqual({
      correlation_id: correlationId,
      path: join(projectRoot, ".uf", "artifacts", "dispatch", `${correlationId}.failure.json`),
    })
    expect(await artifactFiles(projectRoot)).toEqual([`${correlationId}.failure.json`])
  })

  it("round-trips a failed finalization's record through read_dispatch_artifact section errors (RD-FR-066)", async () => {
    const projectRoot = await scratchRoot("failure-record")
    // Seven included plan entries but one run file: the finalizer's
    // plan/runs cross-check rejects the payload with six distinct "has
    // no run" errors — one past the preview's five-entry cap — so the
    // sixth is recoverable only from the persisted failure record. (A
    // duplicate-key payload would deduplicate to a single error under
    // uniqueSorted; distinct missing agents keep six distinct strings.)
    const missingAgents = [
      "divisor-adversary",
      "divisor-architect",
      "divisor-curator",
      "divisor-linguist",
      "divisor-sre",
      "divisor-testing",
    ]
    const correlationId = await setupDispatchSession(
      [runFixture({ agent: "divisor-guard" })],
      { plan: explicitRunPlan("divisor-guard", ...missingAgents) },
    )
    const expectedErrors = missingAgents
      .map((agent) => `included plan entry ${agent}/1 has no run`)
      .sort()

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const compact = JSON.parse((await tool.execute({ provenance: provenance() }, noopContext())).output)

    // The compact result surfaces the whole-or-absent preview — five
    // complete entries, errors_truncated flagging the dropped sixth —
    // and the failure_record locator keyed by the dispatch's correlation.
    expectKeyOrder(compact, COMPACT_KEY_ORDER)
    expect(compact.status).toBe("failed")
    expect(compact.artifact_path).toBeNull()
    expect(compact.errors).toEqual(expectedErrors.slice(0, 5))
    expect(compact.errors_truncated).toBe(true)
    expect(compact.failure_record).toEqual({
      correlation_id: correlationId,
      path: join(projectRoot, ".uf", "artifacts", "dispatch", `${correlationId}.failure.json`),
    })

    // The end-to-end recovery chain (design D5): the locator's
    // correlation id reads the record back through the reader's errors
    // section — complete and untruncated, including the entry the
    // preview's count cap dropped. The hand-built records of
    // read-dispatch-artifact.test.ts cannot catch a drift between the
    // writer and the reader (DE-007 writer/reader seam).
    const record = await readDispatchArtifact(
      { correlation_id: compact.failure_record.correlation_id, section: "errors" },
      projectRoot,
    )
    expect(record).toMatchObject({
      status: "ok",
      correlation_id: correlationId,
      section: "errors",
      total: expectedErrors.length,
    })
    const recovered = record.errors as string[]
    expect(recovered).toEqual(expectedErrors)
    // The preview's five entries are the record's first five, verbatim.
    expect(recovered.slice(0, 5)).toEqual(compact.errors)
  })

  it("keeps the calculated decision on persistence failure without a payload body", async () => {
    const projectRoot = await scratchRoot()
    await setupDispatchSession([runFixture({ agent: "divisor-guard" })], { plan: explicitRunPlan("divisor-guard") })

    const failingLink = {
      ...createFinalizationDependencies(projectRoot),
      link: async (): Promise<void> => {
        throw Object.assign(new Error("EIO: injected link failure"), { code: "EIO" })
      },
    }
    const tool = createConsolidateDispatchTool(failingLink)
    const compact = JSON.parse((await tool.execute({ provenance: provenance() }, noopContext())).output)

    expectKeyOrder(compact, COMPACT_KEY_ORDER)
    expect(compact.status).toBe("failed")
    expect(compact.artifact_path).toBeNull()
    expect(compact.calculated_assessment).toEqual({ authoritative: false })
    // RD-FR-051: a projected verdict exists, so the scalar is present.
    expect(compact.review_verdict).toBe("APPROVED")
    expect(compact.errors.join(" ")).toContain("injected link failure")
    expect(compact).not.toHaveProperty("review_dispatch")
  })
})

describe("consolidate_dispatch durable and deduplicated proposals (RD-FR-054, RD-FR-055)", () => {
  // The duplicate pair stored twice in issue #941's session
  // (ses_e5dc3b9ccffevg6G3PMguRoAe3), worded and tagged differently.
  const HOST_ARGS_LESSON_A =
    "OpenCode plugin hosts do not enforce a tool's declared Zod arg shape before execute runs: structurally invalid " +
    "arguments (e.g., checkpoint `phase: 5` where an object {number, verdict, inventory} is declared) reach execute " +
    "and surface as misleading derived values. Fix pattern: extract the arg schema as one shared constant, " +
    "re-validate inside execute through the plugin's parseToolInput helper, and return INVALID_INPUT."
  const HOST_ARGS_LESSON_B =
    "The OpenCode plugin host does not enforce a tool's declared zod `args` shape before `execute()` runs — the " +
    "declaration is documentation-grade for object-valued args. An arg that execute() destructures must be " +
    "re-validated inside execute through the plugin's shared `parseToolInput` seam; otherwise malformed input such " +
    "as a bare `phase: 5` surfaces as downstream type garbage instead of a shape-naming INVALID_INPUT error."
  const PATH_LESSON =
    "When improving error taxonomy in a fail-closed path validator, preserve the read invariant rather than just " +
    "the error codes: content is read only when realpath fully resolves the entire path inside the allowed roots."

  it("persists full-length proposals after advisories and previews them unshortened", async () => {
    const projectRoot = await scratchRoot("proposals")
    const information = "Persist the whole lesson. ".repeat(120)
    await setupDispatchSession(
      [runFixture({ agent: "divisor-guard", proposals: [{ information, tag: "review-dispatch", category: "gotcha" }] })],
      { plan: explicitRunPlan("divisor-guard") },
    )

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const compact = JSON.parse((await tool.execute({ provenance: provenance("opsx/review-dispatch-consumer-bounds") }, noopContext())).output)

    expect(compact.status).toBe("success")
    // RD-FR-058 (issue #969): the preview never shortens a proposal.
    expect(compact.proposals[0].information).toBe(information)
    expect(compact.proposals[0]).not.toHaveProperty("truncated")
    const artifact = await readPersistedArtifact(compact)
    expect(artifact.payload.proposals).toEqual([
      { agent: "divisor-guard", information, tag: "review-dispatch", category: "gotcha" },
    ])
    const keys = Object.keys(artifact.payload)
    expect(keys.indexOf("proposals")).toBe(keys.indexOf("advisories") + 1)
    expect(keys.indexOf("proposals")).toBeLessThan(keys.indexOf("plan"))
    expect(keys.indexOf("proposals")).toBeLessThan(keys.indexOf("runs"))
  })

  it("omits payload.proposals from the artifact when no lesson was submitted", async () => {
    const projectRoot = await scratchRoot("proposals")
    await setupDispatchSession([runFixture({ agent: "divisor-guard" })], { plan: explicitRunPlan("divisor-guard") })

    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const compact = JSON.parse((await tool.execute({ provenance: provenance("opsx/review-dispatch-consumer-bounds") }, noopContext())).output)

    const artifact = await readPersistedArtifact(compact)
    expect(artifact.payload).not.toHaveProperty("proposals")
  })

  it("merges the #941 duplicate pair across personas and reports the merge", async () => {
    const projectRoot = await scratchRoot("proposals")
    await setupDispatchSession(
      [
        runFixture({ agent: "divisor-adversary", proposals: [{ information: HOST_ARGS_LESSON_A, tag: "tool-input-validation" }] }),
        runFixture({
          agent: "divisor-architect",
          proposals: [
            { information: HOST_ARGS_LESSON_B, tag: "opencode-plugins", category: "gotcha" },
            { information: PATH_LESSON, tag: "path-validation" },
          ],
        }),
      ],
      { plan: explicitRunPlan("divisor-adversary", "divisor-architect") },
    )
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))

    const summary = JSON.parse((await tool.execute({ detail: "summary" }, noopContext())).output)
    const full = JSON.parse((await tool.execute({}, noopContext())).output)
    const compact = JSON.parse((await tool.execute({ provenance: provenance("opsx/review-dispatch-consumer-bounds") }, noopContext())).output)
    const artifact = await readPersistedArtifact(compact)

    const longer = HOST_ARGS_LESSON_A.length >= HOST_ARGS_LESSON_B.length ? "divisor-adversary" : "divisor-architect"
    const shorter = longer === "divisor-adversary" ? "divisor-architect" : "divisor-adversary"
    const persisted = artifact.payload.proposals as Array<{ agent: string; information: string }>
    expect(persisted.map((proposal) => proposal.agent)).toEqual([longer, "divisor-architect"])
    expect(persisted[1].information).toBe(PATH_LESSON)
    expect(full.proposals).toEqual(persisted)
    expect(summary.proposals.map((proposal: { agent: string }) => proposal.agent)).toEqual([longer, "divisor-architect"])
    expect(full.warnings).toEqual([{ type: "duplicate_proposal_merged", agent: shorter, kept_agent: longer }])
    expect(summary.warnings).toEqual([{ kind: "duplicate_proposal_merged", detail: `agent=${shorter} kept=${longer}` }])
    expect(compact.warnings).toEqual(summary.warnings)
  })

  it("keeps distinct lessons in collection order without a merge warning", () => {
    const proposals = [
      { agent: "divisor-guard", information: HOST_ARGS_LESSON_A, tag: "a" },
      { agent: "divisor-sre", information: PATH_LESSON, tag: "b" },
    ]
    const result = deduplicateProposals(proposals)
    expect(result.proposals).toEqual(proposals)
    expect(result.warnings).toEqual([])
  })

  it("matches proposals with fewer than six tokens only on an equal token sequence", () => {
    const result = deduplicateProposals([
      { agent: "divisor-guard", information: "Prefer tabs", tag: "a" },
      { agent: "divisor-sre", information: "Prefer spaces", tag: "b" },
      { agent: "divisor-adversary", information: "prefer TABS", tag: "c" },
    ])
    expect(result.proposals.map((proposal) => proposal.agent)).toEqual(["divisor-guard", "divisor-sre"])
    expect(result.warnings).toEqual([{ type: "duplicate_proposal_merged", agent: "divisor-adversary", kept_agent: "divisor-guard" }])
  })

  it("merges two 13-token lessons whose Jaccard similarity is exactly 0.3", () => {
    // 6 shared tokens and 7 unique tokens per lesson: |A∩B| = 6 and
    // |A∪B| = 20, so the similarity is 6/20 = 0.3 exactly (IEEE-754
    // 6/20 equals the literal 0.3). The >= boundary must merge.
    const shared = "alpha beta gamma delta epsilon zeta"
    const result = deduplicateProposals([
      { agent: "divisor-guard", information: `${shared} kappa lambda mu nu xi omicron pi`, tag: "a" },
      { agent: "divisor-sre", information: `${shared} sigma tau upsilon phi chi psi omega`, tag: "b" },
    ])
    expect(result.proposals).toHaveLength(1)
    expect(result.proposals[0].agent).toBe("divisor-sre")
    expect(result.warnings).toEqual([{ type: "duplicate_proposal_merged", agent: "divisor-guard", kept_agent: "divisor-sre" }])
  })

  it("keeps two five-token lessons with a high Jaccard similarity but different sequences", () => {
    // Both lessons sit below the six-token floor, where only an equal
    // token sequence may merge; a high Jaccard similarity must not.
    const result = deduplicateProposals([
      { agent: "divisor-guard", information: "alpha beta gamma delta epsilon", tag: "a" },
      { agent: "divisor-sre", information: "alpha beta gamma delta zeta", tag: "b" },
    ])
    expect(result.proposals.map((proposal) => proposal.agent)).toEqual(["divisor-guard", "divisor-sre"])
    expect(result.warnings).toEqual([])
  })

  it("keeps the earlier entry on a length tie and the longer entry otherwise", () => {
    const tie = deduplicateProposals([
      { agent: "divisor-guard", information: "alpha beta gamma delta epsilon zeta", tag: "a" },
      { agent: "divisor-sre", information: "zeta epsilon delta gamma beta alpha", tag: "b" },
    ])
    expect(tie.proposals.map((proposal) => proposal.agent)).toEqual(["divisor-guard"])
    const longer = deduplicateProposals([
      { agent: "divisor-guard", information: "alpha beta gamma delta epsilon zeta", tag: "a" },
      { agent: "divisor-sre", information: "alpha beta gamma delta epsilon zeta eta", tag: "b" },
    ])
    expect(longer.proposals.map((proposal) => proposal.agent)).toEqual(["divisor-sre"])
    expect(longer.warnings).toEqual([{ type: "duplicate_proposal_merged", agent: "divisor-guard", kept_agent: "divisor-sre" }])
  })

  it("never merges a lesson with its negation", () => {
    const result = deduplicateProposals([
      { agent: "divisor-guard", information: "Retry is not safe: finalization is not idempotent across correlation attempts.", tag: "a" },
      { agent: "divisor-sre", information: "Retry is safe: finalization is idempotent across correlation attempts.", tag: "b" },
      { agent: "divisor-adversary", information: "Retries aren't safe because finalization isn't idempotent across correlation attempts.", tag: "c" },
      { agent: "divisor-testing", information: "Retries are safe because finalization is idempotent across correlation attempts.", tag: "d" },
    ])
    // Same-polarity rewordings merge (longer kept); opposite polarities never do.
    expect(result.proposals.map((proposal) => proposal.agent)).toEqual(["divisor-adversary", "divisor-testing"])
    expect(result.warnings).toEqual([
      { type: "duplicate_proposal_merged", agent: "divisor-guard", kept_agent: "divisor-adversary" },
      { type: "duplicate_proposal_merged", agent: "divisor-sre", kept_agent: "divisor-testing" },
    ])
    const pair = deduplicateProposals([result.proposals[0], result.proposals[1]])
    expect(pair.proposals).toHaveLength(2)
  })

  it("keeps a short lesson whose words recur inside a longer one", () => {
    const short = "Bound every tool output before the host truncates it."
    const long =
      "Bound every tool output before the host truncates it, and persist the complete record in the artifact so " +
      "consumers page through it with a dedicated reader instead of the file tool, whose line limit cuts long " +
      "JSON strings, and report each cut field explicitly rather than silently storing the shortened text."
    const result = deduplicateProposals([
      { agent: "divisor-guard", information: short, tag: "a" },
      { agent: "divisor-sre", information: long, tag: "b" },
    ])
    expect(result.proposals.map((proposal) => proposal.agent)).toEqual(["divisor-guard", "divisor-sre"])
    expect(result.warnings).toEqual([])
  })

  it("keeps the first 512 deduplicated proposals and reports the overflow", async () => {
    const projectRoot = await scratchRoot("proposals")
    const proposals = Array.from({ length: 515 }, (_, index) => ({
      information: `lesson ${index} token${index} alpha${index} beta${index} gamma${index} delta${index}`,
      tag: "overflow",
    }))
    await setupDispatchSession([runFixture({ agent: "divisor-guard", proposals })], { plan: explicitRunPlan("divisor-guard") })
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))

    const full = JSON.parse((await tool.execute({}, noopContext())).output)
    expect(full.proposals).toHaveLength(512)
    // RD-FR-054 keeps the FIRST 512 in collection order; pin the
    // retention policy, not only the cardinality, so a slice(-512)
    // or slice(3) regression fails (RD-FR-054 overflow scenario).
    expect(full.proposals[0].information).toContain("lesson 0")
    expect(full.proposals[511].information).toContain("lesson 511")
    expect(full.warnings).toEqual([{ type: "proposals_overflow", kept_proposals: 512, dropped_proposals: 3 }])
    const summary = JSON.parse((await tool.execute({ detail: "summary" }, noopContext())).output)
    expect(summary.warnings).toEqual([{ kind: "proposals_overflow", detail: "kept=512 dropped=3" }])

    const compact = JSON.parse((await tool.execute({ provenance: provenance("opsx/review-dispatch-consumer-bounds") }, noopContext())).output)
    expect(compact.status).toBe("success")
    const persisted = (await readPersistedArtifact(compact)).payload.proposals as Array<{ information: string }>
    expect(persisted).toHaveLength(512)
    expect(persisted[0].information).toContain("lesson 0")
    expect(persisted[511].information).toContain("lesson 511")
  })

  it("round-trips consolidate_dispatch's finalized artifact through read_dispatch_artifact (RD-FR-056/057)", async () => {
    const projectRoot = await scratchRoot("proposals")
    const information = "Round-trip the writer's envelope through the bounded reader. ".repeat(80)
    await setupDispatchSession(
      [runFixture({ agent: "divisor-guard", proposals: [{ information, tag: "review-dispatch", category: "pattern" }] })],
      { plan: explicitRunPlan("divisor-guard") },
    )
    const tool = createConsolidateDispatchTool(createFinalizationDependencies(projectRoot))
    const compact = JSON.parse((await tool.execute({ provenance: provenance("opsx/review-dispatch-consumer-bounds") }, noopContext())).output)
    expect(compact.status).toBe("success")

    // The writer's own output must satisfy the production reader. The
    // hand-built envelopes of read-dispatch-artifact.test.ts cannot
    // catch a drift between the two (DE-007 writer/reader seam).
    const summary = await readDispatchArtifact({ correlation_id: compact.correlation_id, section: "summary" }, projectRoot)
    expect(summary).toMatchObject({ status: "ok", counts: { findings: 0, advisories: 0, proposals: 1, runs: 1 } })
    const page = await readDispatchArtifact({ correlation_id: compact.correlation_id, section: "proposals" }, projectRoot)
    expect(page).toMatchObject({ status: "ok", total: 1, offset: 0, next_offset: null })
    expect((page.entries as Array<{ information: string }>)[0].information).toBe(information)
  })

})

describe("lesson harvest path keeps the full proposal text (RD-FR-058, issue #969)", () => {
  // Shaped like the PR #955 council lessons: the conclusion sits past the
  // old 512-character summary cap, so a cut body ends mid-word.
  const LONG_LESSON =
    (
      "A force-with-lease push after a rebase must name the exact expected remote SHA; a bare lease reads the " +
      "local tracking ref, which a background fetch can advance, so the push silently overwrites a concurrent " +
      "commit. "
    ).repeat(4) +
    "Conclusion: capture the remote SHA before rebasing and pass it as --force-with-lease=<ref>:<sha>, then " +
    "verify the pushed head equals the local head."

  it("submits a long proposal, consolidates in summary mode, and harvests it intact", async () => {
    expect(LONG_LESSON.length).toBeGreaterThan(512)
    await withBun(async () => {
      const { directory, diffPath } = await dispatchScratchProject()
      let hooks: Awaited<ReturnType<typeof ReviewDispatchPlugin.server>> | undefined
      // The fake child reviewer submits its lesson through the real
      // submit_lesson_proposal tool before returning its final text.
      const client = fakeClient({
        promptHandler: async (request, index) => {
          const childSession = `child-session-${index}`
          const submitted = await hooks!.tool.submit_lesson_proposal.execute(
            { information: LONG_LESSON, tag: "git-push", category: "gotcha" },
            { ...dispatchParentContext(childSession), agent: "divisor-guard" },
          )
          expect(submitted.output).toContain("lesson proposal submitted")
          const req = request as { body?: { model?: { providerID: string; modelID: string } } }
          return {
            data: {
              info: {
                role: "assistant",
                providerID: req.body?.model?.providerID ?? "provider",
                modelID: req.body?.model?.modelID ?? "standard",
              },
              parts: [{ id: "t", sessionID: childSession, messageID: "m", type: "text", text: "review output", ignored: false }],
            },
            error: undefined,
          }
        },
      })
      hooks = await ReviewDispatchPlugin.server({ client, directory, worktree: directory } as unknown as PluginInput)

      const planEntry = makePlanEntry({ agent: "divisor-guard", sequence: 1, model: "provider/standard", variant: "high" })
      const input = makeBaseInput(diffPath, [planEntry], "opsx/full-lesson-proposals")
      // Persist the dispatched plan so finalization can match the run to it.
      ;(input.session_metadata as Record<string, unknown>).plan = [planEntry]
      const correlationId = await aggregateDispatch(hooks, input)

      // The parent's summary retrieval (uf.review-council Section 4) is the
      // payload PR #955 stored from: it must carry the complete text.
      const tool = createConsolidateDispatchTool(createFinalizationDependencies(directory))
      const summary = JSON.parse(
        (await tool.execute({ detail: "summary", correlation_id: correlationId }, aggregateParentContext())).output,
      )
      expect(summary.correlation_id).toBe(correlationId)
      expect(summary.proposals).toEqual([
        { agent: "divisor-guard", information: LONG_LESSON, tag: "git-push", category: "gotcha" },
      ])
      expect(summary).not.toHaveProperty("proposals_truncated")

      // Every retrieval mode agrees on the harvested text.
      const full = JSON.parse((await tool.execute({ correlation_id: correlationId }, aggregateParentContext())).output)
      expect(full.proposals).toEqual(summary.proposals)

      // Finalization: the compact preview and the persisted artifact page
      // the parent stores from both carry the same complete text.
      const compact = JSON.parse(
        (
          await tool.execute(
            { correlation_id: correlationId, provenance: provenance("opsx/full-lesson-proposals") },
            aggregateParentContext(),
          )
        ).output,
      )
      expect(compact.errors).toEqual([])
      expect(compact.status).toBe("success")
      expect(compact.proposals).toEqual(summary.proposals)
      const page = await readDispatchArtifact({ correlation_id: correlationId, section: "proposals" }, directory)
      expect(page).toMatchObject({ status: "ok", total: 1, next_offset: null })
      expect(page.entries).toEqual(summary.proposals)
    })
  })
})

describe("same-agent plan entries keep separate run files", () => {
  it("dispatches two plan entries for one agent concurrently and finalizes both runs", async () => {
    // Risk augmentation can add a second run of an agent already in the
    // plan (divisor-architect at sequence 2 beside its sequence-1 advisor
    // run). Run files keyed by agent alone made the two concurrent runs
    // write one run-divisor-architect.json, the second overwrote the
    // first, and finalization failed closed with "included plan entry
    // divisor-architect/1 has no run". Both entries here resolve the same
    // model, as two model-less profiles do when they fall back to the host
    // model, so nothing but the plan entry tells the runs apart.
    await withBun(async () => {
      const { directory, diffPath } = await dispatchScratchProject()
      const hooks = await ReviewDispatchPlugin.server({
        client: fakeClient(),
        directory,
        worktree: directory,
      } as unknown as PluginInput)

      const first = makePlanEntry({ agent: "divisor-architect", sequence: 1, model: "provider/standard" })
      const second = makePlanEntry({
        agent: "divisor-architect",
        sequence: 2,
        reason_code: "risk-augmentation",
        model: "provider/standard",
      })
      const input = makeBaseInput(diffPath, [first, second], "opsx/same-agent-plan-entries")
      ;(input.session_metadata as Record<string, unknown>).plan = [first, second]
      const correlationId = await aggregateDispatch(hooks, input)

      const dir = dispatchDir(correlationId)
      const runFiles = (await readdir(dir)).filter((name) => name.startsWith("run-") && name.endsWith(".json")).sort()
      expect(runFiles).toEqual(["run-divisor-architect.2.json", "run-divisor-architect.json"])
      const sequenceOne = JSON.parse(await readFile(join(dir, "run-divisor-architect.json"), "utf8"))
      const sequenceTwo = JSON.parse(await readFile(join(dir, "run-divisor-architect.2.json"), "utf8"))
      expect(sequenceOne.sequence).toBe(1)
      expect(sequenceTwo.sequence).toBe(2)
      expect(sequenceOne.run_id).not.toBe(sequenceTwo.run_id)

      const tool = createConsolidateDispatchTool(createFinalizationDependencies(directory))
      const compact = JSON.parse(
        (
          await tool.execute(
            { correlation_id: correlationId, provenance: provenance("opsx/same-agent-plan-entries") },
            aggregateParentContext(),
          )
        ).output,
      )
      expect(compact.errors).toEqual([])
      expect(compact.status).toBe("success")
      const persistedPayload = (await readPersistedArtifact(compact)).payload
      const runs = persistedPayload.runs as Array<{ agent: string; sequence: number }>
      expect(runs.map((run) => `${run.agent}/${run.sequence}`).sort()).toEqual([
        "divisor-architect/1",
        "divisor-architect/2",
      ])
    })
  })
})
