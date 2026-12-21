import { readFileSync } from "node:fs"
import { fileURLToPath } from "node:url"
import { parse } from "yaml"
import { describe, expect, it } from "vitest"

import {
  planReviewDispatch,
  type DispatchPlan,
  type PlannerDependencies,
} from "../plugins/review-dispatch/index.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"
import matrixFixture from "./fixtures/review-dispatch/matrix.json"

// specs/038 Phase 4 planner tests (T024, T043, T021, plus the FR-020
// dispatch-neutrality pin): the `plan_review_dispatch` consumer in
// plugins/review-dispatch/index.ts MUST skip any (agent, mode) pair the
// review matrix suppresses under `disabled`, with reason code `disabled`,
// ahead of advisor membership, full-mode enumeration, and explicit `runs`
// overrides (FR-003, FR-004), keep every skip visible in the plan output
// with a summary count (FR-015), and treat the empty disabled shapes as
// no suppression. Disabled parsing/membership is delegated to the shared
// TS twin lib/review-matrix-disabled.ts (normalizeDisabledSpec); these
// tests never re-implement it — they drive the planner end to end through
// the same injected-dependencies seam the existing planner tests use
// (review-dispatch.test.ts, planning-boundaries.test.ts).

/** A documentation-category changed file: curator-relevant, guard scope-match. */
function docsFile(): { readonly path: string; readonly additions: number; readonly deletions: number } {
  return { path: "docs/guide.md", additions: 5, deletions: 0 }
}

/** A test-category changed file: matches the test-quality scope. */
function testFile(): { readonly path: string; readonly additions: number; readonly deletions: number } {
  return { path: "internal/golden/golden_test.go", additions: 30, deletions: 0 }
}

/** Issue content whose documentation keyword yields the documentation category. */
const DOCS_ISSUE = {
  title: "Documentation drift in the CLI reference",
  body: null,
  comments: [],
} as const

/** The four planner command modes the disabled matrix key addresses. */
const MODES = ["code", "specs", "triage", "feedback"] as const

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

function dependencies(
  matrix: unknown = matrixFixture,
  manifest: unknown = manifestFixture,
): PlannerDependencies {
  const documents: Record<string, string> = {
    ".uf/review-matrix.yaml": JSON.stringify(matrix),
    ".uf/reviewer-capabilities.yaml": JSON.stringify(manifest),
  }
  return {
    readText: async (relativePath: string): Promise<string> => {
      const document = documents[relativePath]
      if (document !== undefined) {
        return document
      }
      // Simulate ENOENT for the override file so loadPolicies takes the
      // "override does not exist" branch (review-dispatch.test.ts pattern).
      if (relativePath === ".uf/review-matrix.override.yaml") {
        const err = new Error(`ENOENT: no such file or directory, open '${relativePath}'`)
        ;(err as NodeJS.ErrnoException).code = "ENOENT"
        throw err
      }
      throw new Error(`unexpected policy read: ${relativePath}`)
    },
    parseYaml: jsonParser,
  }
}

/** Clone of the planner fixture matrix typed as a mutable JSON object. */
function cloneMatrix(): Record<string, unknown> {
  return structuredClone(matrixFixture as unknown as Record<string, unknown>)
}

/** Cloned matrix whose advisor lists include divisor-curator in every mode. */
function matrixWithCuratorAdvised(): Record<string, unknown> {
  const matrix = cloneMatrix()
  const advisor = matrix.advisor as Record<string, string[]>
  for (const mode of ["code", "spec", "triage", "feedback"]) {
    const list = advisor[mode]
    if (list === undefined) {
      throw new Error(`fixture matrix must carry advisor.${mode}`)
    }
    if (!list.includes("divisor-curator")) {
      list.push("divisor-curator")
    }
  }
  return matrix
}

/** The plan entry for one agent, or undefined when the plan omits it. */
function entryFor(
  plan: DispatchPlan,
  agent: string,
): DispatchPlan["entries"][number] | undefined {
  return plan.entries.find((entry) => entry.agent === agent)
}

/** Planner input for one mode: issue content for triage, docs diff otherwise. */
function modeInput(mode: (typeof MODES)[number], agents: readonly string[]) {
  return mode === "triage"
    ? { mode, discovered_agents: agents, issue: DOCS_ISSUE }
    : { mode, discovered_agents: agents, changed_files: [docsFile()] }
}

describe("T024 disabled suppression in the dispatch planner", () => {
  it("skips a flat-disabled reviewer in every mode even when advisor-listed", async () => {
    const matrix = matrixWithCuratorAdvised()
    matrix.disabled = ["divisor-curator"]

    for (const mode of MODES) {
      const plan = await planReviewDispatch(
        modeInput(mode, ["divisor-curator", "divisor-guard"]),
        dependencies(matrix),
      )

      expect(entryFor(plan, "divisor-curator"), `${mode}: divisor-curator entry`).toMatchObject({
        decision: "skip",
        reason_code: "disabled",
      })
      // The suppression is scoped to the disabled agent: a listed,
      // scope-matched reviewer keeps its normal include.
      expect(entryFor(plan, "divisor-guard")?.decision, `${mode}: divisor-guard decision`).toBe("include")
    }
  })

  it("scopes per-mode disabled to the listed mode only", async () => {
    const matrix = matrixWithCuratorAdvised()
    matrix.disabled = { code: ["divisor-curator"] }

    const codePlan = await planReviewDispatch(
      { mode: "code", discovered_agents: ["divisor-curator"], changed_files: [docsFile()] },
      dependencies(matrix),
    )
    expect(entryFor(codePlan, "divisor-curator")).toMatchObject({
      decision: "skip",
      reason_code: "disabled",
    })

    // Every other mode still runs the reviewer with the normal advisor reason.
    for (const mode of ["specs", "triage", "feedback"] as const) {
      const plan = await planReviewDispatch(
        modeInput(mode, ["divisor-curator"]),
        dependencies(matrix),
      )
      expect(entryFor(plan, "divisor-curator"), `${mode}: divisor-curator entry`).toMatchObject({
        decision: "include",
        reason_code: "advisor-run",
      })
    }
  })

  it("suppresses a disabled reviewer in full mode, where full would otherwise include every matrix-listed reviewer", async () => {
    const matrix = matrixWithCuratorAdvised()
    matrix.disabled = ["divisor-curator"]

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-curator", "divisor-guard"],
        full: true,
        changed_files: [docsFile()],
      },
      dependencies(matrix),
    )

    expect(entryFor(plan, "divisor-curator")).toMatchObject({
      decision: "skip",
      reason_code: "disabled",
    })
    expect(entryFor(plan, "divisor-guard")).toMatchObject({
      decision: "include",
      reason_code: "full-panel",
    })
  })

  it("gives disabled precedence over an explicit runs override (FR-004)", async () => {
    const matrix = matrixWithCuratorAdvised()
    matrix.disabled = ["divisor-curator"]
    const runs = matrix.runs as Record<string, Record<string, unknown>>
    runs.code = { ...runs.code, "divisor-curator": [{ profile: "standard" }] }

    const plan = await planReviewDispatch(
      { mode: "code", discovered_agents: ["divisor-curator"], changed_files: [docsFile()] },
      dependencies(matrix),
    )

    expect(entryFor(plan, "divisor-curator")).toMatchObject({
      decision: "skip",
      reason_code: "disabled",
    })
    // The explicit run is never scheduled: no include entry exists.
    expect(
      plan.entries.some((entry) => entry.agent === "divisor-curator" && entry.decision === "include"),
    ).toBe(false)
  })

  it("reports the disabled reason even when the reviewer is not matrix-listed for the mode", async () => {
    // Disabled is the sharper signal: the check runs ahead of the
    // not-in-matrix membership gate, so an explicitly disabled reviewer
    // is never reported as a mere matrix omission.
    const matrix = cloneMatrix()
    matrix.disabled = ["divisor-curator"]

    const plan = await planReviewDispatch(
      { mode: "code", discovered_agents: ["divisor-curator", "divisor-guard"], changed_files: [docsFile()] },
      dependencies(matrix),
    )

    expect(entryFor(plan, "divisor-curator")).toMatchObject({
      decision: "skip",
      reason_code: "disabled",
    })
  })
})

describe("T043 disabled-skip observability (FR-015)", () => {
  it("keeps disabled skip entries visible and counted in normal mode", async () => {
    const matrix = matrixWithCuratorAdvised()
    matrix.disabled = ["divisor-curator", "divisor-testing"]

    const plan = await planReviewDispatch(
      modeInput("triage", ["divisor-curator", "divisor-testing", "divisor-guard"]),
      dependencies(matrix),
    )

    const disabledSkips = plan.entries.filter((entry) => entry.reason_code === "disabled")
    expect(disabledSkips.map((entry) => entry.agent).sort()).toEqual(["divisor-curator", "divisor-testing"])
    expect(disabledSkips.every((entry) => entry.decision === "skip")).toBe(true)
    // The summary counts the disabled skips.
    expect(plan.skip_counts).toEqual({ disabled: 2 })
    expect(entryFor(plan, "divisor-guard")?.decision).toBe("include")
  })

  it("keeps disabled skip entries visible and counted in full mode", async () => {
    const matrix = matrixWithCuratorAdvised()
    const advisor = matrix.advisor as Record<string, string[]>
    advisor.code.push("divisor-testing")
    matrix.disabled = ["divisor-curator", "divisor-testing"]

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-curator", "divisor-testing", "divisor-guard"],
        full: true,
        changed_files: [docsFile()],
      },
      dependencies(matrix),
    )

    const disabledSkips = plan.entries.filter((entry) => entry.reason_code === "disabled")
    expect(disabledSkips.map((entry) => entry.agent).sort()).toEqual(["divisor-curator", "divisor-testing"])
    expect(disabledSkips.every((entry) => entry.decision === "skip")).toBe(true)
    expect(plan.skip_counts).toEqual({ disabled: 2 })
    expect(entryFor(plan, "divisor-guard")).toMatchObject({ decision: "include", reason_code: "full-panel" })
  })
})

describe("T021 empty disabled shapes suppress nothing", () => {
  it.each([
    ["an empty flat list", [] as unknown],
    ["an empty per-mode map", { code: [] } as unknown],
    ["an absent disabled key", undefined as unknown],
  ])("treats %s as no suppression", async (_name, disabled) => {
    const matrix = matrixWithCuratorAdvised()
    if (disabled !== undefined) {
      matrix.disabled = disabled
    }

    const plan = await planReviewDispatch(
      { mode: "code", discovered_agents: ["divisor-curator", "divisor-guard"], changed_files: [docsFile()] },
      dependencies(matrix),
    )

    expect(entryFor(plan, "divisor-curator")).toMatchObject({
      decision: "include",
      reason_code: "advisor-run",
    })
    expect(plan.entries.some((entry) => entry.reason_code === "disabled")).toBe(false)
    // No skip at all in this plan: the summary is empty.
    expect(plan.skip_counts).toEqual({})
  })
})

describe("FR-020 superseding pairs do not affect dispatch scheduling", () => {
  it("runs both members of a pair when the matrix lists both", async () => {
    // Dispatch stays membership-driven: the superseding pair suppresses
    // only the init merge and the doctor advisory, never scheduling.
    const manifest = structuredClone(manifestFixture as unknown as Record<string, unknown>)
    const reviewers = manifest.reviewers as unknown[]
    reviewers.push({ agent: "divisor-gaze-testing", capability: "review", scopes: ["test-quality"] })
    const matrix = cloneMatrix()
    const advisor = matrix.advisor as Record<string, string[]>
    advisor.code.push("divisor-testing", "divisor-gaze-testing")

    const plan = await planReviewDispatch(
      { mode: "code", discovered_agents: ["divisor-testing", "divisor-gaze-testing"], changed_files: [testFile()] },
      dependencies(matrix, manifest),
    )

    expect(entryFor(plan, "divisor-testing")).toMatchObject({
      decision: "include",
      reason_code: "advisor-run",
    })
    expect(entryFor(plan, "divisor-gaze-testing")).toMatchObject({
      decision: "include",
      reason_code: "advisor-run",
    })
  })
})

// T046 (specs/038 DE-007 write→read seam, TS leg): the YAML bytes uf
// init's merge writes — a stale matrix that gained divisor-testing in
// the modes its per-mode disabled entry does not cover — are the
// document dispatch itself parses. The fixture is raw YAML on purpose:
// the round-trip under test is "what init writes parses and honors at
// dispatch time", so the matrix reaches the planner as text through a
// real YAML parser (the YamlParser contract the production plugin
// injects), not as a pre-parsed JSON object like the JSON fixtures
// above. The Go legs of the seam (init's own write re-validating, and
// doctor clearing an init-merged matrix to Pass) live in
// internal/scaffold/scaffold_test.go and internal/doctor/doctor_test.go.
describe("T046 init-written matrix round-trip", () => {
  const initMergedMatrix = readFileSync(
    fileURLToPath(new URL("./fixtures/review-dispatch/init-merged-matrix.yaml", import.meta.url)),
    "utf8",
  )

  /** Issue content whose keywords classify as test-quality, matching divisor-testing's scopes. */
  const TEST_QUALITY_ISSUE = {
    title: "Flaky coverage assertion in golden_test fixture",
    body: null,
    comments: [],
  } as const

  /** Dependencies whose review-matrix document is the YAML text init wrote. */
  function initMergedDependencies(): PlannerDependencies {
    const documents: Record<string, string> = {
      ".uf/review-matrix.yaml": initMergedMatrix,
      ".uf/reviewer-capabilities.yaml": JSON.stringify(manifestFixture),
    }
    return {
      readText: async (relativePath: string): Promise<string> => {
        const document = documents[relativePath]
        if (document !== undefined) {
          return document
        }
        // Simulate ENOENT for the override file so loadPolicies takes the
        // "override does not exist" branch (review-dispatch.test.ts pattern).
        if (relativePath === ".uf/review-matrix.override.yaml") {
          const err = new Error(`ENOENT: no such file or directory, open '${relativePath}'`)
          ;(err as NodeJS.ErrnoException).code = "ENOENT"
          throw err
        }
        throw new Error(`unexpected policy read: ${relativePath}`)
      },
      parseYaml: (text: string): unknown => parse(text),
    }
  }

  it("honors the per-mode disabled block init preserved, in normal and full code mode", async () => {
    const codePlan = await planReviewDispatch(
      { mode: "code", discovered_agents: ["divisor-testing"], changed_files: [testFile()] },
      initMergedDependencies(),
    )

    // code is the one mode the user suppressed: init left it out of
    // advisor[code] and kept the per-mode disabled entry, so dispatch
    // reports the sharper disabled skip rather than a matrix omission.
    expect(entryFor(codePlan, "divisor-testing")).toMatchObject({
      decision: "skip",
      reason_code: "disabled",
    })
    expect(codePlan.skip_counts).toEqual({ disabled: 1 })

    // Full mode would otherwise include every matrix-listed reviewer;
    // the disabled entry suppresses testing there too.
    const fullPlan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-testing", "divisor-guard"],
        full: true,
        changed_files: [testFile()],
      },
      initMergedDependencies(),
    )

    expect(entryFor(fullPlan, "divisor-testing")).toMatchObject({
      decision: "skip",
      reason_code: "disabled",
    })
    expect(entryFor(fullPlan, "divisor-guard")).toMatchObject({
      decision: "include",
      reason_code: "full-panel",
    })
    expect(fullPlan.skip_counts).toEqual({ disabled: 1 })
  })

  it("schedules the reviewers init adopted into the modes their suppression does not cover", async () => {
    // spec, triage, and feedback gained divisor-testing through the
    // merge, so a matching change schedules it as a normal advisor run —
    // the round-trip proof that init's adoption is what makes dispatch
    // run the reviewer, exactly as the adoption report promised.
    const specPlan = await planReviewDispatch(
      { mode: "specs", discovered_agents: ["divisor-testing"], changed_files: [testFile()] },
      initMergedDependencies(),
    )
    expect(entryFor(specPlan, "divisor-testing")).toMatchObject({
      decision: "include",
      reason_code: "advisor-run",
    })

    const triagePlan = await planReviewDispatch(
      { mode: "triage", discovered_agents: ["divisor-testing"], issue: TEST_QUALITY_ISSUE },
      initMergedDependencies(),
    )
    expect(entryFor(triagePlan, "divisor-testing")).toMatchObject({
      decision: "include",
      reason_code: "advisor-run",
    })

    const feedbackPlan = await planReviewDispatch(
      { mode: "feedback", discovered_agents: ["divisor-testing"], changed_files: [testFile()] },
      initMergedDependencies(),
    )
    expect(entryFor(feedbackPlan, "divisor-testing")).toMatchObject({
      decision: "include",
      reason_code: "advisor-run",
    })
  })
})
