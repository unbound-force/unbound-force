import { mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"

import type { PluginInput } from "@opencode-ai/plugin"
import { afterEach, describe, expect, it, vi } from "vitest"

import ReviewDispatchPlugin, {
  DEFAULT_QUALITY_GATES,
  applyQualityGates,
  assessQualityGates,
  compareGazeThresholds,
  createGazeReportStore,
  latestGateRuns,
  loadQualityGates,
  notMeasuredReason,
  parseGazeThresholds,
  runnerWasShutDown,
  type QualityGateDependencies,
  type QualityGateResult,
} from "../plugins/review-dispatch/index.js"
import { mockProcess, patchBunSpawn, writeReviewPolicyFiles, type MockResponse } from "./helpers/gh-spawn-mock.js"

// Issue #1793: a failing quality gate on the PR head must stop an
// approval, whatever the council or a persona concluded, unless the
// tool's own output shows the PR made nothing worse.

const HEAD = "1".repeat(40)
const BASE = "2".repeat(40)
const REPO = "acme/widgets"
const GAZE_CHECK = "Gaze AI Report / Gaze AI Report"

/** One Actions log line with the runner's timestamp prefix. */
function logLine(content: string, index = 0): string {
  return `2026-12-27T10:00:0${index}.123456789Z ${content}`
}

/** A Gaze job log carrying the given threshold lines. */
function gazeLog(...thresholds: string[]): string {
  return [
    logLine("##[group]Run gaze report --ai=opencode"),
    logLine("# 🔍 Gaze Full Quality Report", 1),
    ...thresholds.map((line, index) => logLine(line, (index % 7) + 2)),
    logLine("##[error]Process completed with exit code 1.", 9),
  ].join("\n")
}

const SHUTDOWN =
  "##[error]The runner has received a shutdown signal. This can happen when the runner service is stopped, or a manually started runner is canceled."

/** The log of a job whose runner was shut down, after any lines it printed. */
function shutdownLog(...lines: string[]): string {
  return [...lines, SHUTDOWN, "##[error]Process completed with exit code 143.", "Cleaning up orphan processes"]
    .map((line, index) => logLine(line, index))
    .join("\n")
}

interface Run {
  id: number
  name: string
  head_sha: string
  status?: string | null
  conclusion: string | null
  started_at?: string | null
}

function run(fields: Run): Run {
  return { status: fields.conclusion === null ? "in_progress" : "completed", started_at: "2026-12-27T10:00:00Z", ...fields }
}

/** Dependencies backed by in-memory runs and logs. */
function fakeDeps(options: {
  head?: Run[]
  base?: Run[]
  logs?: Record<number, string>
  config?: string
  configError?: Error
  listError?: Error
}): QualityGateDependencies {
  return {
    planner: {
      readText: async () => {
        if (options.configError !== undefined) throw options.configError
        if (options.config === undefined) throw Object.assign(new Error("missing"), { code: "ENOENT" })
        return options.config
      },
      parseYaml: (text: string) => JSON.parse(text) as unknown,
    },
    gazeStore: createGazeReportStore(async () => ({ error: true, code: "api_error", message: "unused", retryable: false })),
    resolveRepository: async () => REPO,
    listCheckRuns: async (_repository, sha) => {
      if (options.listError !== undefined) throw options.listError
      const runs = sha === HEAD ? options.head ?? [] : options.base ?? []
      return runs.map((entry) => ({
        id: entry.id,
        name: entry.name,
        head_sha: entry.head_sha,
        status: entry.status ?? null,
        conclusion: entry.conclusion,
        started_at: entry.started_at ?? null,
      }))
    },
    readJobLog: async (_repository, jobId) => {
      const text = options.logs?.[jobId]
      if (text === undefined) throw new Error(`no log for ${jobId}`)
      return text
    },
  }
}

const input = (verdict = "APPROVE") => ({ pr_number: 7, head_sha: HEAD, base_sha: BASE, verdict })

function gate(result: { gates: readonly QualityGateResult[] }, check: string | null): QualityGateResult {
  const found = result.gates.find((entry) => entry.check === check)
  if (found === undefined) throw new Error(`no gate for ${check}`)
  return found
}

describe("parseGazeThresholds", () => {
  it("reads Gaze's threshold lines, the last line per metric winning", () => {
    const parsed = parseGazeThresholds(
      gazeLog("CRAPload: 240/250 (PASS)", "CRAPload: 253/250 (FAIL)", "AvgContractCoverage: 61/70 (FAIL)", "GazeCRAPload (unavailable): N/A/10 (FAIL)"),
    )
    expect(parsed.changeGateFailed).toBe(false)
    expect(parsed.results).toEqual([
      { metric: "CRAPload", actual: 253, limit: 250, passed: false },
      { metric: "AvgContractCoverage", actual: 61, limit: 70, passed: false },
      { metric: "GazeCRAPload (unavailable)", actual: null, limit: 10, passed: false },
    ])
  })

  it("flags a failed change gate", () => {
    expect(parseGazeThresholds(gazeLog("change gate: FAIL (2/9 changed functions exceed CRAP or GazeCRAP threshold)")).changeGateFailed).toBe(true)
  })
})

describe("runnerWasShutDown", () => {
  const log = (...lines: string[]) => lines.map((line, index) => logLine(line, index)).join("\n")

  it("reads both ends the runner writes after a shutdown", () => {
    expect(runnerWasShutDown(shutdownLog())).toBe(true)
    expect(runnerWasShutDown(log(SHUTDOWN, "##[error]The operation was canceled.", "##[warning]Node.js 20 is deprecated."))).toBe(true)
  })

  it("does not excuse a job that ended any other way", () => {
    expect(runnerWasShutDown("")).toBe(false)
    expect(runnerWasShutDown(log(SHUTDOWN))).toBe(false)
    expect(runnerWasShutDown(log("##[error]Process completed with exit code 143."))).toBe(false)
    expect(runnerWasShutDown(log(SHUTDOWN, "##[error]Process completed with exit code 1."))).toBe(false)
    expect(runnerWasShutDown(log(SHUTDOWN, "##[error]Process completed with exit code 143.", "##[error]Process completed with exit code 1."))).toBe(false)
    expect(runnerWasShutDown(log(`printed: ${SHUTDOWN}`, "##[error]Process completed with exit code 143."))).toBe(false)
  })
})

describe("compareGazeThresholds", () => {
  const fail = (metric: string, actual: number | null, limit: number) => ({ metric, actual, limit, passed: false })
  const pass = (metric: string, actual: number, limit: number) => ({ metric, actual, limit, passed: true })

  it("is no worse when every failing metric is at or better than the base", () => {
    const result = compareGazeThresholds(
      [fail("CRAPload", 253, 250), fail("AvgContractCoverage", 65, 70), pass("GazeCRAPload", 3, 10)],
      [fail("CRAPload", 253, 250), fail("AvgContractCoverage", 64, 70)],
      false,
    )
    expect(result).toEqual({
      noWorse: true,
      detail: "CRAPload 253/250 on head, 253 on base; AvgContractCoverage 65/70 on head, 64 on base",
    })
  })

  it("is worse when a lower-is-better metric grew", () => {
    const result = compareGazeThresholds([fail("CRAPload", 255, 250)], [fail("CRAPload", 253, 250)], false)
    expect(result.noWorse).toBe(false)
    expect(result.detail).toBe("CRAPload 255/250 on head, 253 on base (worse)")
  })

  it("is worse when contract coverage dropped", () => {
    expect(compareGazeThresholds([fail("AvgContractCoverage", 60, 70)], [fail("AvgContractCoverage", 64, 70)], false).noWorse).toBe(false)
  })

  it("cannot excuse a failure without base numbers, an unavailable metric, an unknown metric, or a failed change gate", () => {
    expect(compareGazeThresholds([fail("CRAPload", 253, 250)], null, false)).toEqual({
      noWorse: false,
      detail: "CRAPload 253/250 on head, base not measured",
    })
    expect(compareGazeThresholds([fail("CRAPload", 253, 250)], [fail("CRAPload", null, 250)], false).noWorse).toBe(false)
    expect(compareGazeThresholds([fail("GazeCRAPload (unavailable)", null, 10)], [], false).detail).toContain("(not measured)")
    expect(compareGazeThresholds([fail("Mystery", 1, 0)], [fail("Mystery", 1, 0)], false).detail).toContain("unknown metric")
    expect(compareGazeThresholds([fail("CRAPload", 253, 250)], [fail("CRAPload", 253, 250)], true).noWorse).toBe(false)
    expect(compareGazeThresholds([], [], false).detail).toContain("no failing Gaze threshold line")
  })
})

describe("latestGateRuns and notMeasuredReason", () => {
  it("keeps the latest head run per matching check name", () => {
    const runs = latestGateRuns(
      [
        { id: 1, name: GAZE_CHECK, head_sha: HEAD, status: "completed", conclusion: "failure", started_at: "2026-12-27T10:00:00Z" },
        { id: 2, name: GAZE_CHECK, head_sha: HEAD, status: "in_progress", conclusion: null, started_at: "2026-12-27T11:00:00Z" },
        { id: 3, name: GAZE_CHECK, head_sha: BASE, status: "completed", conclusion: "success", started_at: "2026-12-27T12:00:00Z" },
        { id: 4, name: "CI OK", head_sha: HEAD, status: "completed", conclusion: "success", started_at: null },
        { id: 5, name: "gaze-extra", head_sha: HEAD.toUpperCase(), status: "completed", conclusion: "success", started_at: "bad" },
        { id: 6, name: "gaze-extra", head_sha: HEAD, status: "completed", conclusion: "success", started_at: "bad" },
      ],
      HEAD,
      ["GAZE"],
    )
    expect(runs.map((entry) => entry.id)).toEqual([2, 6])
  })

  it("names why a run measured nothing", () => {
    const base = { id: 1, name: "x", head_sha: HEAD, started_at: null }
    expect(notMeasuredReason({ ...base, status: "in_progress", conclusion: null })).toBe("still running")
    expect(notMeasuredReason({ ...base, status: "queued", conclusion: null })).toBe("queued, not started")
    expect(notMeasuredReason({ ...base, status: "completed", conclusion: "cancelled" })).toBe("cancelled")
    expect(notMeasuredReason({ ...base, status: "completed", conclusion: "skipped" })).toBe("skipped")
    expect(notMeasuredReason({ ...base, status: "completed", conclusion: "timed_out" })).toBe("timed out before it finished")
    expect(notMeasuredReason({ ...base, status: "completed", conclusion: "stale" })).toBe("ended stale without a result")
    expect(notMeasuredReason({ ...base, status: "completed", conclusion: "success" })).toBeNull()
    expect(notMeasuredReason({ ...base, status: "completed", conclusion: "neutral" })).toBeNull()
    expect(notMeasuredReason({ ...base, status: "completed", conclusion: "failure" })).toBeNull()
  })
})

describe("applyQualityGates", () => {
  const blocking = { blocking: true } as QualityGateResult
  const clear = { blocking: false } as QualityGateResult
  it("only ever tightens an approving verdict", () => {
    expect(applyQualityGates("APPROVE", [clear, blocking])).toBe("REQUEST CHANGES")
    expect(applyQualityGates("APPROVE WITH ADVISORIES", [blocking])).toBe("REQUEST CHANGES")
    expect(applyQualityGates("APPROVE", [clear])).toBe("APPROVE")
    expect(applyQualityGates("INCONCLUSIVE", [blocking])).toBe("INCONCLUSIVE")
    expect(applyQualityGates("UNAVAILABLE", [blocking])).toBe("UNAVAILABLE")
    expect(applyQualityGates("REQUEST CHANGES", [clear])).toBe("REQUEST CHANGES")
  })
})

describe("loadQualityGates", () => {
  const deps = (readText: () => Promise<string>) => ({ readText, parseYaml: (text: string) => JSON.parse(text) as unknown })

  it("falls back to the Gaze and vibe-check defaults without a config file", async () => {
    const loaded = await loadQualityGates(deps(async () => {
      throw Object.assign(new Error("missing"), { code: "ENOENT" })
    }))
    expect(loaded).toEqual({ gates: DEFAULT_QUALITY_GATES, source: "defaults" })
  })

  it("reads configured gates and rejects a bad file", async () => {
    const gates = [{ name: "Lint debt", kind: "generic", checks: ["debt"] }]
    expect(await loadQualityGates(deps(async () => JSON.stringify({ gates })))).toEqual({ gates, source: ".uf/quality-gates.yaml" })
    expect(await loadQualityGates(deps(async () => JSON.stringify({ gates: [{ name: "x", kind: "magic", checks: ["x"] }] })))).toHaveProperty("error")
    expect(await loadQualityGates(deps(async () => "{not json"))).toHaveProperty("error")
    expect(await loadQualityGates(deps(async () => {
      throw new Error("EACCES")
    }))).toEqual({ error: ".uf/quality-gates.yaml could not be read: EACCES" })
  })
})

describe("assessQualityGates", () => {
  it("turns a unanimous approval into REQUEST CHANGES when a structural gate fails on the head", async () => {
    const result = await assessQualityGates(
      input("APPROVE"),
      fakeDeps({
        head: [run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" })],
        base: [run({ id: 20, name: GAZE_CHECK, head_sha: BASE, conclusion: "success" })],
        logs: { 10: gazeLog("CRAPload: 255/250 (FAIL)"), 20: gazeLog("CRAPload: 249/250 (PASS)") },
      }),
    )
    expect(result.status).toBe("ok")
    expect(result.verdict).toBe("REQUEST CHANGES")
    expect(result.input_verdict).toBe("APPROVE")
    expect(result.blocking).toEqual([GAZE_CHECK])
    expect(gate(result, GAZE_CHECK)).toMatchObject({ state: "failed", blocking: true, detail: "CRAPload 255/250 on head, 249 on base (worse)" })
    expect(result.review_section).toContain(`**failed on head 1111111, blocks approval**: CRAPload 255/250 on head, 249 on base (worse).`)
    expect(result.review_section).toContain("so the verdict is REQUEST CHANGES whatever the council or a persona concluded (it was APPROVE).")
  })

  it("does not let a base that also fails excuse a gate whose head numbers are worse", async () => {
    const result = await assessQualityGates(
      input("APPROVE WITH ADVISORIES"),
      fakeDeps({
        head: [run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" })],
        base: [run({ id: 20, name: GAZE_CHECK, head_sha: BASE, conclusion: "failure" })],
        logs: { 10: gazeLog("CRAPload: 260/250 (FAIL)"), 20: gazeLog("CRAPload: 253/250 (FAIL)") },
      }),
    )
    expect(result.verdict).toBe("REQUEST CHANGES")
  })

  it("does not block a whole-repo Gaze limit already broken on the base when the head is no worse, and says so", async () => {
    const result = await assessQualityGates(
      input("APPROVE"),
      fakeDeps({
        head: [run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" })],
        base: [run({ id: 20, name: GAZE_CHECK, head_sha: BASE, conclusion: "failure" })],
        logs: { 10: gazeLog("CRAPload: 253/250 (FAIL)"), 20: gazeLog("CRAPload: 253/250 (FAIL)") },
      }),
    )
    expect(result.verdict).toBe("APPROVE")
    expect(result.blocking).toEqual([])
    expect(gate(result, GAZE_CHECK)).toMatchObject({ state: "failed_not_worse", blocking: false })
    expect(result.review_section).toContain(
      "failed on head 1111111, but the limit was already broken on the base and this PR is no worse, so it does not block: CRAPload 253/250 on head, 253 on base.",
    )
  })

  it("blocks a failing Gaze gate when the base was not measured or its log cannot be read", async () => {
    const head = [run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" })]
    const logs = { 10: gazeLog("CRAPload: 253/250 (FAIL)") }
    const noBase = await assessQualityGates(input(), fakeDeps({ head, logs }))
    expect(gate(noBase, GAZE_CHECK).detail).toBe("CRAPload 253/250 on head, base not measured")
    expect(noBase.verdict).toBe("REQUEST CHANGES")
    const unreadableBase = await assessQualityGates(
      input(),
      fakeDeps({ head, logs, base: [run({ id: 20, name: GAZE_CHECK, head_sha: BASE, conclusion: "failure" })] }),
    )
    expect(unreadableBase.verdict).toBe("REQUEST CHANGES")
    const unreadableHead = await assessQualityGates(input(), fakeDeps({ head }))
    expect(gate(unreadableHead, GAZE_CHECK).detail).toBe("the check failed and its log could not be read")
  })

  it("blocks a failing gate with no per-PR comparison, such as vibe-check", async () => {
    const result = await assessQualityGates(
      input(),
      fakeDeps({ head: [run({ id: 30, name: "vibe-check / entropy", head_sha: HEAD, conclusion: "failure" })] }),
    )
    expect(result.verdict).toBe("REQUEST CHANGES")
    expect(gate(result, "vibe-check / entropy")).toMatchObject({ gate: "vibe-check", kind: "generic", blocking: true })
  })

  it("reports missing, running and cancelled gates as not measured, never as a pass", async () => {
    const running = await assessQualityGates(
      input(),
      fakeDeps({
        head: [
          run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: null }),
          run({ id: 30, name: "vibe-check", head_sha: HEAD, conclusion: "cancelled" }),
        ],
      }),
    )
    expect(running.verdict).toBe("APPROVE")
    expect(running.not_measured).toEqual([GAZE_CHECK, "vibe-check"])
    expect(running.review_section).toContain(`- Gaze (${GAZE_CHECK}): not measured on head 1111111 (still running); this is not a pass.`)
    expect(running.review_section).toContain("- vibe-check (vibe-check): not measured on head 1111111 (cancelled); this is not a pass.")
    expect(running.review_section).not.toContain("passed")

    const missing = await assessQualityGates(input(), fakeDeps({ head: [run({ id: 4, name: "CI OK", head_sha: HEAD, conclusion: "success" })] }))
    expect(missing.not_measured).toEqual(["Gaze", "vibe-check"])
    expect(missing.review_section).toContain("- Gaze: not measured on head 1111111 (no check run on the head); this is not a pass.")
  })

  it("reports a gate whose runner was shut down as not measured, whatever its kind", async () => {
    const result = await assessQualityGates(
      input(),
      fakeDeps({
        head: [
          run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" }),
          run({ id: 30, name: "vibe-check", head_sha: HEAD, conclusion: "failure" }),
        ],
        logs: { 10: shutdownLog(), 30: shutdownLog() },
      }),
    )
    expect(result.verdict).toBe("APPROVE")
    expect(result.blocking).toEqual([])
    expect(result.not_measured).toEqual([GAZE_CHECK, "vibe-check"])
    expect(result.review_section).toContain(
      `- Gaze (${GAZE_CHECK}): not measured on head 1111111 (its runner was shut down before it finished); this is not a pass.`,
    )
  })

  it("still blocks a shut-down run that had already reported a failure", async () => {
    for (const line of ["CRAPload: 255/250 (FAIL)", "change gate: FAIL (2/9 changed functions exceed CRAP or GazeCRAP threshold)"]) {
      const result = await assessQualityGates(
        input(),
        fakeDeps({ head: [run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" })], logs: { 10: shutdownLog(line) } }),
      )
      expect(gate(result, GAZE_CHECK)).toMatchObject({ state: "failed", blocking: true })
      expect(result.verdict).toBe("REQUEST CHANGES")
    }
  })

  it("still blocks a failure whose numbers it cannot read, such as gaze crap's one-line summary", async () => {
    const result = await assessQualityGates(
      input(),
      fakeDeps({
        head: [run({ id: 10, name: "Gaze Gate", head_sha: HEAD, conclusion: "failure" })],
        logs: { 10: gazeLog("CRAPload: 236/235 (FAIL) | GazeCRAPload: 71/71 (PASS)") },
      }),
    )
    expect(gate(result, "Gaze Gate")).toMatchObject({ state: "failed", blocking: true })
    expect(result.verdict).toBe("REQUEST CHANGES")
  })

  it("reports passing gates and the Gaze report the plugin kept", async () => {
    const deps = fakeDeps({ head: [run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "success" })] })
    deps.gazeStore.remember(7, HEAD, {
      available: true,
      report: "# 🔍 Gaze Full Quality Report",
      provenance: { head_sha: HEAD, run_id: 10, conclusion: "success" },
      log_path: "/tmp/x",
      log_bytes: 1,
      truncated: false,
      warnings: [],
    })
    const result = await assessQualityGates(input(), deps)
    expect(result.review_section).toContain(`- Gaze (${GAZE_CHECK}): passed on head 1111111.`)
    expect(result.review_section).toContain("- Gaze report: read from check run 10 (conclusion success).")

    deps.gazeStore.remember(7, HEAD, {
      available: false,
      reason: "no_report_in_log",
      retryable: false,
      provenance: { head_sha: HEAD, run_id: 10, conclusion: "success" },
      gaze_unavailable_note: "Gaze data is unavailable: no_report_in_log (head SHA x)",
    })
    expect((await assessQualityGates(input(), deps)).review_section).toContain(
      "- Gaze report: Gaze data is unavailable: no_report_in_log (head SHA x)",
    )
  })

  it("fails closed: an approval becomes INCONCLUSIVE when the gates cannot be read", async () => {
    const listFailure = await assessQualityGates(input(), fakeDeps({ listError: new Error("rate limited") }))
    expect(listFailure).toMatchObject({ status: "error", verdict: "INCONCLUSIVE", input_verdict: "APPROVE" })
    expect(listFailure.review_section).toContain("Quality gates were not measured")
    const configFailure = await assessQualityGates(input("APPROVE WITH ADVISORIES"), fakeDeps({ config: "{}" }))
    expect(configFailure.verdict).toBe("INCONCLUSIVE")
    const keepsRequestChanges = await assessQualityGates(input("REQUEST CHANGES"), fakeDeps({ listError: new Error("x") }))
    expect(keepsRequestChanges.verdict).toBe("REQUEST CHANGES")
    const badInput = await assessQualityGates({ ...input(), head_sha: "nope" }, fakeDeps({}))
    expect(badInput).toMatchObject({ status: "error", verdict: "INCONCLUSIVE" })
    expect(badInput.message).toContain("head_sha")
  })

  it("uses configured gates and check names", async () => {
    const result = await assessQualityGates(
      input(),
      fakeDeps({
        config: JSON.stringify({ gates: [{ name: "Debt", kind: "generic", checks: ["Debt Ratchet"] }] }),
        head: [
          run({ id: 40, name: "debt ratchet", head_sha: HEAD, conclusion: "failure" }),
          run({ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" }),
        ],
      }),
    )
    expect(result.config_source).toBe(".uf/quality-gates.yaml")
    expect(result.gates.map((entry) => entry.check)).toEqual(["debt ratchet"])
    expect(result.verdict).toBe("REQUEST CHANGES")
  })
})

// ── The registered tool, gh mocked ───────────────────────────

const scratchDirectories: string[] = []

afterEach(async () => {
  await Promise.all(scratchDirectories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
})

const ok = (value: unknown): MockResponse => ({
  stdout: typeof value === "string" ? value : JSON.stringify(value),
  stderr: "",
  exitCode: 0,
})

/** Routes gh calls by commit SHA and job id, so head and base answer differently. */
function routedSpawn(routes: { checkRuns: Record<string, MockResponse>; logs: Record<string, MockResponse> }) {
  return vi.fn((args: string[]) => {
    if (args[0] === "which") return mockProcess(ok("/usr/bin/gh\n"))
    if (args[1] === "auth") return mockProcess(ok("Logged in\n"))
    if (args[1] === "pr" && args[2] === "view") return mockProcess(ok({ url: `https://github.com/${REPO}/pull/7` }))
    const endpoint = args[1] === "api" ? args[2] ?? "" : ""
    const commit = /\/commits\/([0-9a-f]{40})\/check-runs$/.exec(endpoint)
    if (commit !== null) return mockProcess(routes.checkRuns[commit[1]] ?? { stdout: "", stderr: "not found", exitCode: 1 })
    const job = /\/actions\/jobs\/(\d+)\/logs$/.exec(endpoint)
    if (job !== null) return mockProcess(routes.logs[job[1]] ?? { stdout: "", stderr: "not found", exitCode: 1 })
    return mockProcess({ stdout: "", stderr: "unknown command", exitCode: 1 })
  })
}

async function runTool(
  spawn: ReturnType<typeof routedSpawn>,
  args: Record<string, unknown>,
  config?: string,
): Promise<Record<string, unknown>> {
  const directory = await mkdtemp(join(tmpdir(), "uf-quality-gates-"))
  scratchDirectories.push(directory)
  await writeReviewPolicyFiles(directory)
  if (config !== undefined) await writeFile(join(directory, ".uf", "quality-gates.yaml"), config)
  const restore = patchBunSpawn(spawn)
  try {
    const hooks = await ReviewDispatchPlugin.server({
      client: { session: {} },
      directory,
      worktree: directory,
    } as unknown as PluginInput)
    const result = await hooks.tool.assess_quality_gates.execute(args, {} as never)
    return JSON.parse(result.output) as Record<string, unknown>
  } finally {
    restore()
  }
}

const page = (runs: Run[]) => ok([{ total_count: runs.length, check_runs: runs.map(run) }])

describe("assess_quality_gates tool", () => {
  it("reads head and base check runs and logs through gh and blocks a worse head", async () => {
    const spawn = routedSpawn({
      checkRuns: {
        [HEAD]: page([{ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" }]),
        [BASE]: page([{ id: 20, name: GAZE_CHECK, head_sha: BASE, conclusion: "failure" }]),
      },
      logs: { "10": ok(gazeLog("CRAPload: 254/250 (FAIL)")), "20": ok(gazeLog("CRAPload: 253/250 (FAIL)")) },
    })
    const result = await runTool(spawn, input("APPROVE"))
    expect(result.verdict).toBe("REQUEST CHANGES")
    expect(result.config_source).toBe("defaults")
    const calls = spawn.mock.calls.map((call) => (call[0] as string[]).join(" "))
    expect(calls).toContain(`gh api repos/${REPO}/commits/${HEAD}/check-runs --paginate --slurp -X GET -f filter=all -f per_page=100`)
    expect(calls).toContain(`gh api repos/${REPO}/actions/jobs/20/logs --allow-escape-sequences`)
  })

  it("passes a no-worse head and reads the config file", async () => {
    const spawn = routedSpawn({
      checkRuns: {
        [HEAD]: page([{ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" }]),
        [BASE]: page([{ id: 20, name: GAZE_CHECK, head_sha: BASE, conclusion: "failure" }]),
      },
      logs: { "10": ok(gazeLog("CRAPload: 252/250 (FAIL)")), "20": ok(gazeLog("CRAPload: 253/250 (FAIL)")) },
    })
    const result = await runTool(spawn, input("APPROVE"), JSON.stringify({ gates: [{ name: "Gaze", kind: "gaze", checks: ["gaze"] }] }))
    expect(result.verdict).toBe("APPROVE")
    expect(result.config_source).toBe(".uf/quality-gates.yaml")
  })

  it("fails closed when gh cannot list the head's check runs", async () => {
    const badShape = await runTool(routedSpawn({ checkRuns: { [HEAD]: ok({ nope: true }) }, logs: {} }), input())
    expect(badShape).toMatchObject({ status: "error", verdict: "INCONCLUSIVE" })
    const noArray = await runTool(routedSpawn({ checkRuns: { [HEAD]: ok([{ total_count: 0 }]) }, logs: {} }), input())
    expect(noArray.message).toContain("no check_runs array")
    const listFails = await runTool(routedSpawn({ checkRuns: {}, logs: {} }), input())
    expect(listFails.status).toBe("error")
  })

  it("treats a base whose listing fails as not measured", async () => {
    const spawn = routedSpawn({
      checkRuns: { [HEAD]: page([{ id: 10, name: GAZE_CHECK, head_sha: HEAD, conclusion: "failure" }]) },
      logs: { "10": ok(gazeLog("CRAPload: 253/250 (FAIL)")) },
    })
    const result = await runTool(spawn, input())
    expect(result.verdict).toBe("REQUEST CHANGES")
  })

  it("reports a missing gh as a gate read failure", async () => {
    const spawn = vi.fn((args: string[]) =>
      mockProcess(args[0] === "which" ? { stdout: "", stderr: "", exitCode: 1 } : { stdout: "", stderr: "", exitCode: 1 }),
    )
    const result = await runTool(spawn, input())
    expect(result).toMatchObject({ status: "error", verdict: "INCONCLUSIVE" })
    expect(result.message).toContain("gh_not_found")
  })

  it("reports a PR with no repository url as a gate read failure", async () => {
    const spawn = vi.fn((args: string[]) => {
      if (args[0] === "which") return mockProcess(ok("/usr/bin/gh\n"))
      if (args[1] === "auth") return mockProcess(ok("Logged in\n"))
      return mockProcess(ok({}))
    })
    const result = await runTool(spawn, input())
    expect(result.message).toContain("returned no repository")
  })
})

describe("assess_quality_gates verdict names", () => {
  it("accepts consolidate_dispatch's review_verdict names and rejects others", async () => {
    const deps = fakeDeps({ head: [run({ id: 30, name: "vibe-check", head_sha: HEAD, conclusion: "failure" })] })
    expect((await assessQualityGates(input("APPROVED"), deps)).verdict).toBe("REQUEST CHANGES")
    expect((await assessQualityGates(input("ESCALATED"), deps)).input_verdict).toBe("APPROVE WITH ADVISORIES")
    expect((await assessQualityGates(input("CHANGES_REQUESTED"), deps)).verdict).toBe("REQUEST CHANGES")
    expect((await assessQualityGates(input("INCONCLUSIVE"), deps)).verdict).toBe("INCONCLUSIVE")
    const bad = await assessQualityGates(input("LGTM"), deps)
    expect(bad).toMatchObject({ status: "error", verdict: "INCONCLUSIVE" })
    expect(bad.message).toContain("verdict")
  })
})
