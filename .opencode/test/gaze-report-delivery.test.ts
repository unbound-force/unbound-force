import { readFile, rm } from "node:fs/promises"
import { join } from "node:path"

import type { PluginInput, ToolContext } from "@opencode-ai/plugin"
import { afterEach, describe, expect, it, vi } from "vitest"

import ReviewDispatchPlugin, {
  _getSessionCorrelationMap,
  _getSubmissionStore,
  createGazeReportStore,
  gazeSlotFromResult,
  resolveGazeSlot,
  type GazeReportFetcher,
} from "../plugins/review-dispatch/index.js"
import {
  dispatchDir,
  dispatchParentContext,
  fakeClient,
  makeBaseInput,
  makeDispatchDirTracker,
  makePlanEntry,
  makeScratchProjectFactory,
  makeSessionMetadata,
} from "./helpers/aggregate-dispatch-fixtures.js"
import { mockProcess, patchBunSpawn, type MockResponse } from "./helpers/gh-spawn-mock.js"

// Issue #1793: a PR review with an available Gaze report always delivers
// it to divisor-gaze-testing, without the model copying it into
// dispatch_review_runs' gaze_ci_report slot.

const HEAD = "c".repeat(40)
const BASE = "a".repeat(40)
const OTHER = "d".repeat(40)
const PR = 42
const REPORT = ["# 🔍 Gaze Full Quality Report", "", "| CRAPload | 253 (functions ≥ threshold 15) |"].join("\n")

const prContext = {
  kind: "pr" as const,
  pr_number: PR,
  base_ref: "main",
  base_sha: BASE,
  head_ref: "feature",
  head_sha: HEAD,
}

const available = {
  available: true as const,
  report: REPORT,
  provenance: { head_sha: HEAD, run_id: 9001, conclusion: "failure" },
  log_path: "/tmp/gaze.log",
  log_bytes: 10,
  truncated: false,
  warnings: [],
}

const inProgress = {
  available: false as const,
  reason: "in_progress" as const,
  retryable: true,
  provenance: { head_sha: HEAD, run_id: null, conclusion: null },
  gaze_unavailable_note: "Gaze data is unavailable: in_progress (head SHA c...)",
}

function fetcher(result: Awaited<ReturnType<GazeReportFetcher>>): ReturnType<typeof vi.fn<GazeReportFetcher>> {
  return vi.fn<GazeReportFetcher>(async () => result)
}

describe("resolveGazeSlot", () => {
  const agents = ["divisor-guard", "divisor-gaze-testing"]

  it("delivers the report the plugin kept, with no slot from the caller", async () => {
    const fetch = fetcher(available)
    const store = createGazeReportStore(fetch)
    store.remember(PR, HEAD.toUpperCase(), available)
    const resolved = await resolveGazeSlot(prContext, agents, undefined, store)
    expect(resolved).toEqual({ ok: true, slot: { report: REPORT, provenance: available.provenance }, source: "plugin" })
    expect(fetch).not.toHaveBeenCalled()
  })

  it("prefers the kept report over a caller's copy", async () => {
    const store = createGazeReportStore(fetcher(available))
    store.remember(PR, HEAD, available)
    const resolved = await resolveGazeSlot(prContext, agents, { report: "truncated copy", provenance: available.provenance }, store)
    expect(resolved).toMatchObject({ ok: true, slot: { report: REPORT }, source: "plugin" })
  })

  it("fetches the report itself when nothing was kept and the caller passed nothing", async () => {
    const fetch = fetcher(available)
    const store = createGazeReportStore(fetch)
    const resolved = await resolveGazeSlot(prContext, agents, undefined, store)
    expect(resolved).toMatchObject({ ok: true, slot: { report: REPORT }, source: "fetched" })
    expect(fetch).toHaveBeenCalledWith(PR, HEAD)
    expect(store.lookup(PR, HEAD)).toEqual(available)
  })

  it("fetches again when the kept outcome was a run still going", async () => {
    const fetch = fetcher(available)
    const store = createGazeReportStore(fetch)
    store.remember(PR, HEAD, inProgress)
    const resolved = await resolveGazeSlot(prContext, agents, { gaze_unavailable_note: inProgress.gaze_unavailable_note }, store)
    expect(resolved).toMatchObject({ ok: true, slot: { report: REPORT }, source: "fetched" })
  })

  it("delivers a note when the fetch errors", async () => {
    const store = createGazeReportStore(fetcher({ error: true, code: "gh_auth_failed", message: "no auth", retryable: false }))
    const resolved = await resolveGazeSlot(prContext, agents, undefined, store)
    expect(resolved).toEqual({
      ok: true,
      slot: {
        gaze_unavailable_note: `Gaze data is unavailable: fetch_error (head SHA ${HEAD}; the report fetch failed: gh_auth_failed)`,
      },
      source: "fetched",
    })
    expect(store.lookup(PR, HEAD)).toBeUndefined()
  })

  it("uses the caller's slot when the plugin kept nothing for the SHA", async () => {
    const store = createGazeReportStore(fetcher(available))
    const slot = { report: REPORT, provenance: available.provenance }
    expect(await resolveGazeSlot(prContext, agents, slot, store)).toEqual({ ok: true, slot, source: "caller" })
  })

  it("refuses a caller report for another head SHA", async () => {
    const store = createGazeReportStore(fetcher(available))
    const resolved = await resolveGazeSlot(
      prContext,
      agents,
      { report: REPORT, provenance: { head_sha: OTHER, run_id: 1, conclusion: "success" } },
      store,
    )
    expect(resolved).toEqual({
      ok: false,
      message: `gaze_ci_report is for head SHA ${OTHER}, not the PR head SHA ${HEAD}; a report from another SHA is never delivered`,
    })
  })

  it("refuses when the fetch throws", async () => {
    const store = createGazeReportStore(async () => {
      throw new Error("boom")
    })
    expect(await resolveGazeSlot(prContext, agents, undefined, store)).toEqual({
      ok: false,
      message: `the Gaze report for PR #${PR} could not be fetched: boom`,
    })
  })

  it("passes the caller's slot through outside a PR review or without divisor-gaze-testing", async () => {
    const fetch = fetcher(available)
    const store = createGazeReportStore(fetch)
    const local = { ...prContext, kind: "local" as const, pr_number: null }
    expect(await resolveGazeSlot(local, agents, undefined, store)).toEqual({ ok: true, slot: undefined, source: null })
    const slot = { gaze_unavailable_note: "note" }
    expect(await resolveGazeSlot(prContext, ["divisor-guard"], slot, store)).toEqual({ ok: true, slot, source: "caller" })
    expect(fetch).not.toHaveBeenCalled()
  })

  it("bounds the store, dropping the oldest outcome", () => {
    const store = createGazeReportStore(fetcher(available))
    for (let pr = 1; pr <= 33; pr++) store.remember(pr, HEAD, available)
    expect(store.lookup(1, HEAD)).toBeUndefined()
    expect(store.lookup(33, HEAD)).toEqual(available)
  })

  it("renders an unavailable outcome as its own note", () => {
    expect(gazeSlotFromResult(inProgress, HEAD)).toEqual({ gaze_unavailable_note: inProgress.gaze_unavailable_note })
  })
})

// ── End to end through the registered tools ──────────────────

const scratchDirectories: string[] = []
const dispatchSessionDirs: string[] = []
const scratchProject = makeScratchProjectFactory("uf-gaze-delivery-", scratchDirectories)
const trackDispatchDir = makeDispatchDirTracker(dispatchSessionDirs)

afterEach(async () => {
  _getSessionCorrelationMap().clear()
  _getSubmissionStore().clear()
  await Promise.all(scratchDirectories.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
  await Promise.all(dispatchSessionDirs.splice(0).map((directory) => rm(directory, { recursive: true, force: true })))
})

const ok = (value: unknown): MockResponse => ({
  stdout: typeof value === "string" ? value : JSON.stringify(value),
  stderr: "",
  exitCode: 0,
})

const GAZE_LOG = ["##[group]Run gaze report", ...REPORT.split("\n"), "##[error]Process completed with exit code 1."]
  .map((line) => `2026-12-27T10:00:00.000000001Z ${line}`)
  .join("\n")

/** gh answering for one failed Gaze run on HEAD. */
function gazeSpawn() {
  return vi.fn((args: string[]) => {
    if (args[0] === "which") return mockProcess(ok("/usr/bin/gh\n"))
    if (args[1] === "auth") return mockProcess(ok("Logged in\n"))
    if (args[1] === "pr" && args[2] === "view") return mockProcess(ok({ url: `https://github.com/acme/widgets/pull/${PR}` }))
    const endpoint = args[1] === "api" ? args[2] ?? "" : ""
    if (endpoint.endsWith("/check-runs")) {
      return mockProcess(
        ok([
          {
            total_count: 1,
            check_runs: [
              { id: 9001, name: "Gaze AI Report / Gaze AI Report", head_sha: HEAD, conclusion: "failure", started_at: "2026-12-27T10:00:00Z" },
            ],
          },
        ]),
      )
    }
    if (endpoint.endsWith("/logs")) return mockProcess(ok(GAZE_LOG))
    return mockProcess({ stdout: "", stderr: "unknown command", exitCode: 1 })
  })
}

/** A PR-review dispatch input with no gaze_ci_report slot. */
function prDispatchInput(diffPath: string): Record<string, unknown> {
  const base = makeBaseInput(diffPath, [
    makePlanEntry({ agent: "divisor-guard", sequence: 1 }),
    makePlanEntry({ agent: "divisor-gaze-testing", sequence: 2 }),
  ])
  return { ...base, session_metadata: { ...makeSessionMetadata(), input_context: prContext } }
}

async function readPrompt(correlationId: string, agent: string): Promise<string> {
  return readFile(join(dispatchDir(correlationId), "prompts", `${agent}.md`), "utf8")
}

async function withPlugin<T>(
  spawn: ReturnType<typeof gazeSpawn>,
  run: (tools: Record<string, { execute: (args: unknown, context: ToolContext) => Promise<{ output: string; metadata?: unknown }> }>, diffPath: string) => Promise<T>,
): Promise<T> {
  const { directory, diffPath } = await scratchProject()
  const restore = patchBunSpawn(spawn)
  try {
    const hooks = await ReviewDispatchPlugin.server({
      client: fakeClient(),
      directory,
      worktree: directory,
    } as unknown as PluginInput)
    return await run(hooks.tool as never, diffPath)
  } finally {
    restore()
  }
}

describe("dispatch_review_runs delivers the Gaze report itself (issue #1793)", () => {
  it("puts the report fetch_gaze_ci_report saw into divisor-gaze-testing's prompt, with no slot from the model", async () => {
    const spawn = gazeSpawn()
    await withPlugin(spawn, async (tools, diffPath) => {
      const fetched = JSON.parse((await tools.fetch_gaze_ci_report.execute({ pr_number: PR, head_sha: HEAD }, {} as ToolContext)).output)
      expect(fetched.available).toBe(true)
      const callsAfterFetch = spawn.mock.calls.length

      const response = await tools.dispatch_review_runs.execute(prDispatchInput(diffPath), dispatchParentContext("parent"))
      const metadata = response.metadata as Record<string, unknown>
      const correlationId = metadata.correlation_id as string
      trackDispatchDir(correlationId)

      const gazePrompt = await readPrompt(correlationId, "divisor-gaze-testing")
      expect(gazePrompt).toContain("## CI Gaze Report")
      expect(gazePrompt).toContain(`Provenance: head SHA ${HEAD}, check-run id 9001, conclusion failure.`)
      expect(gazePrompt).toContain("| CRAPload | 253 (functions ≥ threshold 15) |")
      expect(await readPrompt(correlationId, "divisor-guard")).not.toContain("CI Gaze Report")
      // The kept report was used: the dispatch made no gh call of its own.
      expect(spawn.mock.calls.length).toBe(callsAfterFetch)
      expect(metadata.warnings).toContain("gaze report for divisor-gaze-testing supplied by the plugin (plugin)")
    })
  })

  it("fetches the report when the model never called the fetch tool", async () => {
    const spawn = gazeSpawn()
    await withPlugin(spawn, async (tools, diffPath) => {
      const response = await tools.dispatch_review_runs.execute(prDispatchInput(diffPath), dispatchParentContext("parent"))
      const correlationId = (response.metadata as Record<string, unknown>).correlation_id as string
      trackDispatchDir(correlationId)
      expect(await readPrompt(correlationId, "divisor-gaze-testing")).toContain("| CRAPload | 253 (functions ≥ threshold 15) |")
      expect(spawn.mock.calls.some((call) => ((call[0] as string[])[2] ?? "").endsWith("/logs"))).toBe(true)
    })
  })

  it("refuses a model-supplied report for another head SHA and starts no run", async () => {
    await withPlugin(gazeSpawn(), async (tools, diffPath) => {
      const response = await tools.dispatch_review_runs.execute(
        { ...prDispatchInput(diffPath), gaze_ci_report: { report: REPORT, provenance: { head_sha: OTHER, run_id: 1, conclusion: "success" } } },
        dispatchParentContext("parent"),
      )
      const metadata = response.metadata as Record<string, unknown>
      expect(metadata.status).toBe("error")
      expect(metadata.runs_completed).toBe(0)
      expect(String(metadata.message)).toContain("a report from another SHA is never delivered")
    })
  })

  it("leaves feedback-mode dispatches alone", async () => {
    const spawn = gazeSpawn()
    await withPlugin(spawn, async (tools, diffPath) => {
      const input = prDispatchInput(diffPath)
      const response = await tools.dispatch_review_runs.execute(
        { ...input, mode: "feedback", command: "address-feedback", session_metadata: { ...(input.session_metadata as object), mode: "feedback", command: "address-feedback" } },
        dispatchParentContext("parent"),
      )
      const correlationId = (response.metadata as Record<string, unknown>).correlation_id as string | undefined
      if (correlationId !== undefined) trackDispatchDir(correlationId)
      expect(spawn.mock.calls.some((call) => ((call[0] as string[])[2] ?? "").endsWith("/logs"))).toBe(false)
    })
  })
})
