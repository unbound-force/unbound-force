import { describe, expect, it } from "vitest"

import {
  createBunYamlParser,
  isListedInMatrix,
  parseReviewMatrix,
  parseReviewerManifest,
  planReviewDispatch,
  serializeDispatchPlan,
  type DispatchPlan,
  type PlannerDependencies,
} from "../plugins/review-dispatch/index.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"
import matrixFixture from "./fixtures/review-dispatch/matrix.json"
import { derivePerRunTimeoutMs, resolveBaseWindowMs } from "../lib/run-timeout.js"

type JsonObject = Record<string, unknown>
type RunFixture = { profile?: string; model?: string; variant?: string }
type MutableMatrixFixture = Omit<typeof matrixFixture, "runs"> & {
  runs: { code: Record<string, RunFixture[]> }
}

function cloneFixture<T>(fixture: T): T {
  return structuredClone(fixture)
}

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

function dependencies(
  matrix: unknown = matrixFixture,
  manifest: unknown = manifestFixture,
  override?: unknown,
): PlannerDependencies {
  const documents: Record<string, string> = {
    ".uf/review-matrix.yaml": JSON.stringify(matrix),
    ".uf/reviewer-capabilities.yaml": JSON.stringify(manifest),
  }
  if (override !== undefined) {
    documents[".uf/review-matrix.override.yaml"] = JSON.stringify(override)
  }
  return {
    readText: async (relativePath: string): Promise<string> => {
      const document = documents[relativePath]
      if (document === undefined) {
        // Simulate ENOENT for the override file so loadPolicies can distinguish
        // "file not found" from other read errors.
        if (relativePath === ".uf/review-matrix.override.yaml") {
          const err = new Error(`ENOENT: no such file or directory, open '${relativePath}'`)
          ;(err as NodeJS.ErrnoException).code = "ENOENT"
          throw err
        }
        throw new Error(`unexpected policy read: ${relativePath}`)
      }
      return document
    },
    parseYaml: jsonParser,
  }
}

function changedFile(path: string, lines = 1): {
  readonly path: string
  readonly additions: number
  readonly deletions: number
} {
  return { path, additions: lines, deletions: 0 }
}

function included(plan: DispatchPlan, agent: string): DispatchPlan["entries"] {
  return plan.entries.filter((entry) => entry.agent === agent && entry.decision === "include")
}

describe("review dispatch policy schemas", () => {
  it("closed-validates matrix and canonical manifest fixtures", () => {
    const matrix = parseReviewMatrix(JSON.stringify(matrixFixture), jsonParser)
    const manifest = parseReviewerManifest(JSON.stringify(manifestFixture), jsonParser)

    expect(matrix.version).toBe(3)
    expect(matrix.profiles.standard).toEqual({ model: "provider/standard", variant: "high" })
    expect(manifest.reviewers).toHaveLength(9)
    expect(manifest.reviewers[0]?.scopes).toEqual(["security", "dependencies", "standard"])
  })

  it("rejects unknown fields, malformed input, aliases, and canonical scope drift", () => {
    const unknownMatrix = { ...cloneFixture(matrixFixture), unexpected: true }
    expect(() => parseReviewMatrix(JSON.stringify(unknownMatrix), jsonParser)).toThrow(
      "Unrecognized key",
    )
    expect(() => parseReviewMatrix("not-json", jsonParser)).toThrow("parse review matrix")
    expect(() => parseReviewMatrix("version: 2\nprofiles: &profiles {}\n", () => ({}))).toThrow(
      "forbidden YAML",
    )

    const invalidLimits = cloneFixture(matrixFixture)
    invalidLimits.limits.max_total_runs = 65
    expect(() => parseReviewMatrix(JSON.stringify(invalidLimits), jsonParser)).toThrow(
      "Too big",
    )

    const manifest = cloneFixture(manifestFixture)
    manifest.reviewers[0]!.scopes = ["dependencies", "security", "standard"]
    expect(() => parseReviewerManifest(JSON.stringify(manifest), jsonParser)).toThrow(
      "conflicts with canonical policy",
    )
  })

  it("fails clearly when Bun YAML support is unavailable", () => {
    const runtime = globalThis as typeof globalThis & { Bun?: unknown }
    const original = runtime.Bun
    Reflect.deleteProperty(runtime, "Bun")
    try {
      expect(() => createBunYamlParser()).toThrow("Bun.YAML.parse is unavailable")
    } finally {
      if (original !== undefined) {
        Object.defineProperty(runtime, "Bun", { configurable: true, value: original })
      }
    }
  })
})

describe("diff profiling and reviewer selection", () => {
  it("normalizes specs to spec while retaining command mode", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "specs",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("specs/042-feature/spec.md", 20)],
      },
      dependencies(),
    )

    expect(plan.mode).toBe("specs")
    expect(plan.matrix_mode).toBe("spec")
    expect(included(plan, "divisor-guard")[0]?.source).toBe("advisor")
  })

  it.each([
    [50, 1, "lightweight"],
    [51, 1, "standard"],
    [300, 1, "standard"],
    [301, 1, "heavy"],
  ] as const)("classifies %i changed lines as %s", async (lines, _files, tier) => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", lines)],
      },
      dependencies(),
    )
    expect(plan.change_profile.tier).toBe(tier)
  })

  it("uses component span and security precedence for total tiering", async () => {
    const componentPlan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("a/file.ts", 20), changedFile("b/file.ts", 20)],
      },
      dependencies(),
    )
    const securityPlan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        changed_files: [changedFile("api/auth.ts", 1)],
      },
      dependencies(),
    )

    expect(componentPlan.change_profile.tier).toBe("standard")
    expect(securityPlan.change_profile.tier).toBe("heavy")
    expect(securityPlan.change_profile.security_sensitive).toBe(true)
  })

  it.each([
    [3, "lightweight"],
    [4, "standard"],
    [10, "standard"],
    [11, "heavy"],
  ] as const)("classifies %i changed files as %s", async (count, tier) => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: Array.from({ length: count }, (_value, index) =>
          changedFile(`component/file-${index}.ts`),
        ),
      },
      dependencies(),
    )
    expect(plan.change_profile.tier).toBe(tier)
  })

  it("selects by exact scopes while excluding content and pruning Curator", async () => {
    // RD-FR-067: the membership gate runs before relevance(), so this local
    // matrix keeps divisor-curator and divisor-scribe listed for code — the
    // relevance-stage exclusions (curator-pruned, content-capability) stay
    // exercised behind the gate — while divisor-sre stays unlisted and pins
    // the gate's clean not-in-matrix skip that replaces its old host-model
    // fallback include.
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.code = [...matrix.advisor.code, "divisor-curator", "divisor-scribe"]
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-sre",
          "divisor-scribe",
          "divisor-guard",
          "divisor-curator",
          "divisor-architect",
          "divisor-adversary",
        ],
        // Scope selection only: keep matrix risk augmentation out of the run counts.
        augment: false,
        changed_files: [changedFile(".github/workflows/ci.yml", 4)],
      },
      dependencies(matrix),
    )

    // Only architect's canonical scopes intersect the ci-cd category; the
    // matrix-listed baselines honestly scope-miss with no always-required
    // exemption (RD-FR-067).
    expect(included(plan, "divisor-architect")).toHaveLength(1)
    expect(included(plan, "divisor-adversary")).toHaveLength(0)
    expect(included(plan, "divisor-guard")).toHaveLength(0)
    expect(plan.entries.find((entry) => entry.agent === "divisor-adversary")?.reason_code).toBe("scope-miss")
    expect(plan.entries.find((entry) => entry.agent === "divisor-guard")?.reason_code).toBe("scope-miss")
    expect(plan.entries.find((entry) => entry.agent === "divisor-sre")?.reason_code).toBe("not-in-matrix")
    expect(plan.entries.find((entry) => entry.agent === "divisor-curator")?.reason_code).toBe(
      "curator-pruned",
    )
    expect(plan.entries.find((entry) => entry.agent === "divisor-scribe")?.reason_code).toBe(
      "content-capability",
    )
  })
})

describe("issue-content profiling", () => {
  it("matches the fixed framing hash and test-quality reviewer selection", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-testing", "divisor-guard", "divisor-adversary"],
        issue: { title: "Coverage regression", body: null, comments: [] },
      },
      dependencies(),
    )

    expect(plan.change_profile).toMatchObject({
      kind: "issue",
      text_bytes: 19,
      content_sha256: "60a7be4394be0186439a588e93c57dc9095c1b96f42f27464dbfeb2ce5cfdbf5",
      categories: ["test-quality"],
      matched_rules: ["test-quality:coverage", "test-quality:regression"],
      tier: "lightweight",
    })
    expect(included(plan, "divisor-testing")).toHaveLength(1)
  })

  describe("tier-gated agent caps", () => {
  it("lightweight change caps included agents at default tier cap of 2", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
        ],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(),
    )
    expect(plan.status).toBe("ready")

    // adversary and guard are baselines — kept under cap of 2 by the
    // baseline priority bucket and the baseline_scheduled_count floor
    // (adversary has 2 explicit runs in code mode, so count unique agents)
    const uniqueIncluded = [...new Set(
      plan.entries
        .filter((e) => e.decision === "include")
        .map((e) => e.agent),
    )]
    expect(uniqueIncluded).toHaveLength(2)
    expect(uniqueIncluded).toContain("divisor-adversary")
    expect(uniqueIncluded).toContain("divisor-guard")

    // architect (scope-match) exceeds the cap — tier-capped
    const tierCapSkips = plan.entries.filter((e) => e.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(1)
    expect(tierCapSkips[0]!.agent).toBe("divisor-architect")
    expect(tierCapSkips[0]!.decision).toBe("skip")
    expect(tierCapSkips[0]!.reason).toContain("tier cap")
    expect(tierCapSkips[0]!.reason).toContain("lightweight")
  })

  it("standard change does not apply tier cap", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
        ],
        changed_files: [changedFile("src/feature.ts", 60)], // >50 lines → standard
      },
      dependencies(),
    )
    expect(plan.status).toBe("ready")

    // All three relevant agents included — standard tier has null cap
    const includedAgents = plan.entries
      .filter((e) => e.decision === "include")
      .map((e) => e.agent)
    expect(includedAgents).toContain("divisor-adversary")
    expect(includedAgents).toContain("divisor-architect")
    expect(includedAgents).toContain("divisor-guard")

    const tierCapSkips = plan.entries.filter((e) => e.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(0)
  })

  it("full flag bypasses tier caps for lightweight changes", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        full: true,
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
        ],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(),
    )
    expect(plan.status).toBe("ready")

    // All agents included — full bypasses tier cap
    const includedAgents = plan.entries
      .filter((e) => e.decision === "include")
      .map((e) => e.agent)
    expect(includedAgents).toContain("divisor-adversary")
    expect(includedAgents).toContain("divisor-architect")
    expect(includedAgents).toContain("divisor-guard")

    const tierCapSkips = plan.entries.filter((e) => e.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(0)
  })

  it("triage mode does not apply tier caps", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
        ],
        issue: { title: "bug: login fails", body: "Login page error", comments: [] },
      },
      dependencies(),
    )

    // No tier-cap skip entries in triage mode
    const tierCapSkips = plan.entries.filter((e) => e.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(0)
  })

  it("feedback mode does not apply tier caps", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "feedback",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
        ],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(),
    )

    // No tier-cap skip entries in feedback mode
    const tierCapSkips = plan.entries.filter((e) => e.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(0)
  })

  it("custom tier_caps override via matrix limits", async () => {
    const customMatrix = cloneFixture(matrixFixture) as Record<string, unknown>
    ;(customMatrix as Record<string, unknown>).limits = {
      tier_caps: { lightweight: 3 },
    }

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
        ],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(customMatrix),
    )
    expect(plan.status).toBe("ready")

    // All 3 agents fit within custom cap of 3
    const includedAgents = plan.entries
      .filter((e) => e.decision === "include")
      .map((e) => e.agent)
    expect(includedAgents).toContain("divisor-adversary")
    expect(includedAgents).toContain("divisor-architect")
    expect(includedAgents).toContain("divisor-guard")

    const tierCapSkips = plan.entries.filter((e) => e.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(0)
  })

  it("floor enforcement clamps cap below baseline_scheduled_count", async () => {
    const customMatrix = cloneFixture(matrixFixture) as Record<string, unknown>
    ;(customMatrix as Record<string, unknown>).limits = {
      tier_caps: { lightweight: 1 },
    }

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
        ],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(customMatrix),
    )
    expect(plan.status).toBe("ready")

    // cap=1 but 2 matrix-scheduled baselines → effectiveCap = max(1, 2) = 2
    // Both baselines kept, scope-match agent skipped
    const uniqueIncluded = [...new Set(
      plan.entries
        .filter((e) => e.decision === "include")
        .map((e) => e.agent),
    )]
    expect(uniqueIncluded).toHaveLength(2)
    expect(uniqueIncluded).toContain("divisor-adversary")
    expect(uniqueIncluded).toContain("divisor-guard")

    // architect (scope-match) exceeds the effective cap — tier-capped
    const tierCapSkips = plan.entries.filter((e) => e.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(1)
    expect(tierCapSkips[0]!.agent).toBe("divisor-architect")
    // reason should mention the effective cap (2), not the configured cap (1)
    expect(tierCapSkips[0]!.reason).toContain("tier cap of 2")
  })

  it("emits advisory when heavy tier cap is configured for security-sensitive change", async () => {
    const customMatrix = cloneFixture(matrixFixture) as Record<string, unknown>
    ;(customMatrix as Record<string, unknown>).limits = {
      tier_caps: { heavy: 3 },
    }

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        // .github/workflows/ path makes it security-sensitive, >300 lines → heavy
        changed_files: [changedFile(".github/workflows/ci.yml", 310)],
      },
      dependencies(customMatrix),
    )

    const tierCapAdvisories = plan.advisories.filter((a) => a.severity === "HIGH")
    expect(tierCapAdvisories).toHaveLength(1)
    expect(tierCapAdvisories[0]!.description).toContain("tier_caps.heavy")
    expect(tierCapAdvisories[0]!.description).toContain("security-sensitive")
  })

  it("does not emit advisory when heavy tier cap is null (default)", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        changed_files: [changedFile(".github/workflows/ci.yml", 310)],
      },
      dependencies(),
    )

    // Default config has tier_caps.heavy = null — no tier-cap advisory
    expect(plan.advisories.filter((a) => a.description.includes("tier_caps.heavy"))).toHaveLength(0)
  })
})


  it.each([
    [4_096, "4f30e0423cec84abfc13ae44c9fe73dde044a0852c5492884e52ba020f7b8275", "lightweight"],
    [4_097, "19c10c78070cae1fb718628a7e276ed1b9d05d7d3f017bfb32d09bc309aa7207", "standard"],
    [32_768, "5e06dbe70b16a7d00fb864d511e8542bfdbc1473275d33076f33d5a917be0168", "standard"],
    [32_769, "15b20fab5e843a6526a81d7809f0c847f1aa237408cd6351b8c2c997d71ae3fe", "heavy"],
  ] as const)("uses exact %i-byte hash and tier boundary", async (length, hash, tier) => {
    const plan = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: { title: "x".repeat(length), body: null, comments: [] },
      },
      dependencies(),
    )
    expect(plan.change_profile).toMatchObject({ text_bytes: length, content_sha256: hash, tier })
  })

  it("normalizes line endings and orders comments by time then numeric id", async () => {
    const first = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: {
          title: "Docs\r\nupdate",
          body: "guide\rtext",
          comments: [
            { id: 10, created_at: "2026-01-01T00:00:00Z", body: "second" },
            { id: 2, created_at: "2026-01-01T00:00:00.000Z", body: "first" },
          ],
        },
      },
      dependencies(),
    )
    const second = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: {
          title: "Docs\nupdate",
          body: "guide\ntext",
          comments: [
            { id: 2, created_at: "2026-01-01T00:00:00Z", body: "first" },
            { id: 10, created_at: "2025-12-31T19:00:00-05:00", body: "second" },
          ],
        },
      },
      dependencies(),
    )
    expect(first.change_profile).toEqual(second.change_profile)
  })

  it("distinguishes null from empty bodies and applies comment-count boundaries", async () => {
    const issue = (body: string | null, count: number) => ({
      title: "question",
      body,
      comments: Array.from({ length: count }, (_value, index) => ({
        id: index + 1,
        created_at: `2026-01-01T00:00:${String(index).padStart(2, "0")}Z`,
        body: "note",
      })),
    })
    const nullBody = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: issue(null, 0),
      },
      dependencies(),
    )
    const emptyBody = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: issue("", 0),
      },
      dependencies(),
    )
    const fiveComments = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: issue(null, 5),
      },
      dependencies(),
    )
    const sixComments = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: issue(null, 6),
      },
      dependencies(),
    )
    const twentyOneComments = await planReviewDispatch(
      {
        mode: "triage",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        issue: issue(null, 21),
      },
      dependencies(),
    )

    expect(nullBody.change_profile).not.toMatchObject(emptyBody.change_profile)
    expect(fiveComments.change_profile.tier).toBe("lightweight")
    expect(sixComments.change_profile.tier).toBe("standard")
    expect(twentyOneComments.change_profile.tier).toBe("heavy")
  })
})

describe("run resolution and fail-closed limits", () => {
  it("emits explicit, advisor, and host sources with variant precedence", async () => {
    // Standard-category diff so the matrix-listed baselines scope-match.
    // divisor-testing is not listed for code, so under RD-FR-067 its entry is
    // the membership gate's not-in-matrix skip — the one plan entry that
    // still carries the host source idiom.
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard", "divisor-testing"],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(),
    )

    expect(included(plan, "divisor-adversary").map((entry) => entry.source)).toEqual([
      "explicit",
      "explicit",
    ])
    expect(included(plan, "divisor-adversary")[0]).toMatchObject({
      model: "provider/standard",
      variant: "low",
    })
    expect(included(plan, "divisor-guard")[0]?.source).toBe("advisor")
    expect(plan.entries.find((entry) => entry.agent === "divisor-testing")).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
    })
  })

  it("applies opt-in augmentation and records first-occurrence dedupe", async () => {
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.runs.code["divisor-adversary"] = [{ profile: "standard" }]
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        augment: true,
        changed_files: [changedFile("api/auth.ts", 10)],
      },
      dependencies(matrix),
    )

    expect(included(plan, "divisor-adversary")).toHaveLength(1)
    expect(plan.omissions).toEqual([
      {
        agent: "divisor-adversary",
        reason_code: "duplicate-model-variant",
        model: "provider/standard",
        variant: "high",
      },
    ])
  })

  describe("risk augmentation follows the matrix by default (#1561)", () => {
    function adversaryOnlyMatrix(enabled: boolean): MutableMatrixFixture {
      const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
      delete matrix.runs.code["divisor-adversary"]
      matrix.risk_augmentation.enabled = enabled
      return matrix
    }

    async function plan(matrix: MutableMatrixFixture, augment?: boolean): Promise<DispatchPlan> {
      return planReviewDispatch(
        {
          mode: "code",
          discovered_agents: ["divisor-adversary"],
          ...(augment === undefined ? {} : { augment }),
          changed_files: [changedFile("api/auth.ts", 10)],
        },
        dependencies(matrix),
      )
    }

    const augmentationRuns = (result: DispatchPlan) =>
      included(result, "divisor-adversary").filter((entry) => entry.reason_code === "risk-augmentation")

    it("augments when augment is omitted and the matrix enables it", async () => {
      const result = await plan(adversaryOnlyMatrix(true))
      expect(result.status).toBe("ready")
      expect(result.augmentation_requested).toBe(true)
      expect(augmentationRuns(result)).toHaveLength(1)
      expect(augmentationRuns(result)[0]).toMatchObject({ tier: "standard" })
    })

    it("does not augment when augment is omitted and the matrix disables it", async () => {
      const result = await plan(adversaryOnlyMatrix(false))
      expect(result.augmentation_requested).toBe(false)
      expect(augmentationRuns(result)).toHaveLength(0)
    })

    it("lets an explicit augment: false suppress matrix-enabled augmentation", async () => {
      const result = await plan(adversaryOnlyMatrix(true), false)
      expect(result.augmentation_requested).toBe(false)
      expect(augmentationRuns(result)).toHaveLength(0)
    })

    it("does not augment on augment: true when the matrix disables it", async () => {
      const result = await plan(adversaryOnlyMatrix(false), true)
      expect(augmentationRuns(result)).toHaveLength(0)
    })
  })

  it("fails when Curator has more than one assessment run", async () => {
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.runs.code["divisor-curator"] = [
      { profile: "lightweight" },
      { profile: "standard" },
    ]
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-curator"],
        changed_files: [changedFile("docs/guide.md", 10)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("inconclusive")
    expect(plan.errors).toContain("divisor-curator may have at most one assessment run")
  })

  it("fails malformed policy before producing runnable entries", async () => {
    const malformed = { ...cloneFixture(matrixFixture), forbidden: true }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts")],
      },
      dependencies(malformed),
    )

    expect(plan.status).toBe("inconclusive")
    expect(plan.entries).toEqual([])
    expect(plan.errors[0]).toContain("validate review matrix")
  })

  it("fails a full panel without truncation when configured limits are too small", async () => {
    const matrix = cloneFixture(matrixFixture)
    matrix.limits.max_personas = 1
    matrix.limits.max_total_runs = 1
    const discovered = manifestFixture.reviewers.map((reviewer) => reviewer.agent)
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: discovered,
        full: true,
        augment: true,
        changed_files: [changedFile("feature.ts")],
      },
      dependencies(matrix),
    )

    // RD-FR-067: the membership gate prunes the full panel to the three
    // advisors listed for code before relevance runs, so the limits check
    // counts — and fails loudly against — exactly that scheduled floor.
    expect(plan.status).toBe("inconclusive")
    expect(plan.limit_state).toEqual({
      required_personas: 3,
      configured_personas: 1,
      required_runs: 3,
      configured_runs: 1,
    })
    expect(plan.entries.filter((entry) => entry.decision === "include")).toHaveLength(3)
    expect(
      plan.entries
        .filter((entry) => entry.reason_code === "not-in-matrix")
        .map((entry) => entry.agent),
    ).toEqual([
      "divisor-curator",
      "divisor-envoy",
      "divisor-herald",
      "divisor-scribe",
      "divisor-sre",
      "divisor-testing",
    ])
    expect(
      plan.entries
        .filter((entry) => entry.decision === "include")
        .every((entry) => entry.tier === "standard"),
    ).toBe(true)
  })

  it("emits byte-stable plan serialization", async () => {
    const input = {
      mode: "code" as const,
      discovered_agents: ["divisor-testing", "divisor-guard", "divisor-adversary"],
      changed_files: [changedFile("feature_test.go", 10)],
    }
    const first = serializeDispatchPlan(await planReviewDispatch(input, dependencies()))
    const second = serializeDispatchPlan(await planReviewDispatch(input, dependencies()))

    expect(first).toBe(second)
    expect(first.endsWith("\n")).toBe(true)
    expect(JSON.parse(first) as JsonObject).toHaveProperty("plan_version", 1)
  })
})

describe("optional profile models", () => {
  it("parses version-3 matrix with omitted model field", () => {
    const v3 = cloneFixture(matrixFixture)
    delete (v3.profiles as Record<string, unknown>).lightweight.model
    const matrix = parseReviewMatrix(JSON.stringify(v3), jsonParser)
    expect(matrix.version).toBe(3)
    expect(matrix.profiles.lightweight.model).toBeUndefined()
    expect(matrix.profiles.standard.model).toBe("provider/standard")
  })

  it("parses version-3 matrix with explicit model field", () => {
    const matrix = parseReviewMatrix(JSON.stringify(matrixFixture), jsonParser)
    expect(matrix.version).toBe(3)
    expect(matrix.profiles.standard.model).toBe("provider/standard")
  })

  it("accepts version-2 matrix with all models present", () => {
    // RD-FR-023: "Version 2 matrix loads under v2 schema"
    const v2 = { ...cloneFixture(matrixFixture), version: 2 }
    const matrix = parseReviewMatrix(JSON.stringify(v2), jsonParser)
    expect(matrix.version).toBe(2)
    expect(matrix.profiles.standard.model).toBe("provider/standard")
  })

  it("rejects version-2 matrix with missing model", () => {
    // RD-FR-023: "Version 2 matrix missing model field fails"
    const v2 = { ...cloneFixture(matrixFixture), version: 2 }
    delete (v2.profiles as Record<string, unknown>).heavy.model
    expect(() => parseReviewMatrix(JSON.stringify(v2), jsonParser)).toThrow(
      /version 2 requires model/,
    )
  })

  it("rejects version beyond 3", () => {
    const v4 = { ...cloneFixture(matrixFixture), version: 4 }
    expect(() => parseReviewMatrix(JSON.stringify(v4), jsonParser)).toThrow()
  })

  it("rejects profile with invalid model", () => {
    const bad = cloneFixture(matrixFixture)
    ;(bad.profiles as Record<string, unknown>).standard = { model: "not-a-valid-model!!!" }
    expect(() => parseReviewMatrix(JSON.stringify(bad), jsonParser)).toThrow()
  })

  it("returns model: null from profilePair when profile has no model", async () => {
    const v3 = cloneFixture(matrixFixture) as MutableMatrixFixture
    delete (v3.profiles as Record<string, unknown>).lightweight.model
    // RD-FR-067: sre must be listed for code to reach the advisor branch;
    // its always: lightweight assignment then resolves through the
    // model-less profile, so profilePair surfaces model: null.
    v3.advisor.code = [...v3.advisor.code, "divisor-sre"]
    // Use a CI file to match divisor-sre's ci-cd scope
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-sre"],
        changed_files: [changedFile(".github/workflows/ci.yml", 5)],
      },
      dependencies(v3),
    )
    const sreEntry = plan.entries.find((e) => e.agent === "divisor-sre" && e.decision === "include")
    expect(sreEntry).toBeDefined()
    expect(sreEntry!.model).toBeNull()
  })

  it("returns explicit model from profilePair when profile has model", async () => {
    // Use a matrix without explicit runs so the advisor path is taken
    const noRunsMatrix = cloneFixture(matrixFixture)
    delete (noRunsMatrix as Record<string, unknown>).runs
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(noRunsMatrix),
    )
    const advEntry = plan.entries.find((e) => e.agent === "divisor-adversary" && e.decision === "include")
    expect(advEntry).toBeDefined()
    // adversary is in always→heavy, so model should be provider/heavy
    expect(advEntry!.model).toBe("provider/heavy")
  })
})

describe("planner tier resolvability (RD-FR-063/064)", () => {
  // D1 (RD-FR-063) advisories carry a signature phrase no other advisory
  // shares; stale-manifest and tier-cap advisories share the array.
  const inheritanceAdvisories = (plan: DispatchPlan): DispatchPlan["advisories"] =>
    plan.advisories.filter((advisory) => advisory.description.includes("has no model configured"))

  // Matrix version 3 allows profiles with no model; the planner treats
  // them as host-model inheritance destinations for advisor runs.
  const matrixWithoutModel = (...profiles: string[]): MutableMatrixFixture => {
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    const profileRecords = matrix.profiles as Record<string, { model?: string }>
    for (const profile of profiles) {
      delete profileRecords[profile]!.model
    }
    return matrix
  }

  it("signals host-model inheritance for an advisor run on a model-less profile", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(matrixWithoutModel("standard")),
    )

    expect(plan.status).toBe("ready")
    const entry = included(plan, "divisor-guard")[0]
    expect(entry).toBeDefined()
    expect(entry).toMatchObject({ source: "advisor", model: null })

    const advisories = inheritanceAdvisories(plan)
    expect(advisories).toHaveLength(1)
    expect(advisories[0]!.severity).toBe("LOW")
    expect(advisories[0]!.description).toContain('profile "standard"')
    expect(advisories[0]!.description).toContain("divisor-guard")
    expect(advisories[0]!.description).toContain("advisor host-model fallback")
    expect(advisories[0]!.description).toContain("configure profiles.standard.model")
  })

  it("emits one advisory for a full panel on a model-less standard profile", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        full: true,
        discovered_agents: manifestFixture.reviewers.map((reviewer) => reviewer.agent),
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(matrixWithoutModel("standard")),
    )

    expect(plan.status).toBe("ready")
    const includedEntries = plan.entries.filter((entry) => entry.decision === "include")
    // RD-FR-067: the gate prunes the full panel to the code-listed advisors.
    expect(includedEntries).toHaveLength(3)
    expect(
      includedEntries.every((entry) => entry.source === "advisor" && entry.model === null),
    ).toBe(true)

    // One advisory for the profile names the review-capable agents in plan
    // order — not one advisory per entry.
    const advisories = inheritanceAdvisories(plan)
    expect(advisories).toHaveLength(1)
    expect(advisories[0]!.description).toContain('profile "standard"')
    expect(advisories[0]!.description).toContain(
      "advisor-destination runs (divisor-adversary, divisor-architect, divisor-guard)",
    )
  })

  it("emits an advisory when opt-in augmentation selects a model-less adjacent profile", async () => {
    const matrix = matrixWithoutModel("standard")
    // Drop adversary's explicit runs so its base run resolves through the
    // advisor branch (always-pinned heavy) and only the augmentation run
    // lands on the model-less adjacent profile.
    delete matrix.runs.code["divisor-adversary"]
    const plan = await planReviewDispatch(
      {
        mode: "code",
        augment: true,
        discovered_agents: ["divisor-adversary"],
        changed_files: [changedFile("api/auth.ts", 10)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    const entries = included(plan, "divisor-adversary")
    expect(entries).toHaveLength(2)
    expect(entries[0]).toMatchObject({ source: "advisor", model: "provider/heavy" })
    expect(entries[1]).toMatchObject({
      source: "advisor",
      model: null,
      tier: "standard",
      reason_code: "risk-augmentation",
    })

    const advisories = inheritanceAdvisories(plan)
    expect(advisories).toHaveLength(1)
    expect(advisories[0]!.description).toContain('profile "standard"')
    expect(advisories[0]!.description).toContain("advisor host-model fallback")
  })

  it("emits no advisory when every profile referenced by the plan has a model", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-architect", "divisor-guard"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(),
    )

    expect(plan.status).toBe("ready")
    const architectEntry = included(plan, "divisor-architect")[0]
    const guardEntry = included(plan, "divisor-guard")[0]
    expect(architectEntry).toBeDefined()
    expect(guardEntry).toBeDefined()
    expect(architectEntry!.model).toBe("provider/standard")
    expect(guardEntry!.model).toBe("provider/standard")
    expect(inheritanceAdvisories(plan)).toHaveLength(0)
  })

  it("emits no advisory for not-in-matrix skip entries on a model-less matrix", async () => {
    // Standard-category diff so the listed divisor-guard scope-matches and
    // draws the model-less inheritance advisory; divisor-sre is absent from
    // advisor.code, so under RD-FR-067 its entry is the membership gate's
    // not-in-matrix skip — host-sourced, model null, and no advisory of
    // its own.
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard", "divisor-sre"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(matrixWithoutModel("standard")),
    )

    expect(plan.status).toBe("ready")
    const sreEntry = plan.entries.find((entry) => entry.agent === "divisor-sre")
    expect(sreEntry).toBeDefined()
    expect(sreEntry).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
      model: null,
    })
    expect(sreEntry!.reason).toContain("is not listed for code in the review matrix")

    const advisories = inheritanceAdvisories(plan)
    expect(advisories).toHaveLength(1)
    expect(advisories[0]!.description).toContain("divisor-guard")
    expect(advisories[0]!.description).not.toContain("divisor-sre")
  })

  it("produces identical advisory arrays across identical plans, sorted by profile name", async () => {
    const matrix = matrixWithoutModel("standard", "heavy")
    delete matrix.runs.code["divisor-adversary"]
    const input = {
      mode: "code" as const,
      discovered_agents: ["divisor-adversary", "divisor-guard"],
      changed_files: [changedFile("src/feature.ts", 5)],
    }
    const first = await planReviewDispatch(input, dependencies(matrix))
    const second = await planReviewDispatch(input, dependencies(matrix))

    expect(first.status).toBe("ready")
    expect(first.advisories).toEqual(second.advisories)

    const advisories = inheritanceAdvisories(first)
    expect(advisories).toHaveLength(2)
    // one advisory per distinct model-less profile, sorted by profile name
    expect(advisories[0]!.description).toContain('profile "heavy"')
    expect(advisories[0]!.description).toContain("divisor-adversary")
    expect(advisories[1]!.description).toContain('profile "standard"')
    expect(advisories[1]!.description).toContain("divisor-guard")
  })

  it("fails closed on an explicit profile run against a model-less profile", async () => {
    const matrix = matrixWithoutModel("heavy")
    matrix.runs.code["divisor-architect"] = [{ profile: "heavy" }]
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-architect"],
        changed_files: [changedFile("src/feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")

    const entry = plan.entries.find((e) => e.agent === "divisor-architect")
    expect(entry).toBeDefined()
    expect(entry!.decision).toBe("skip")
    expect(entry!.reason_code).toBe("invalid-explicit-run")
    expect(entry!.validation_errors).toHaveLength(1)
    expect(entry!.validation_errors[0]).toContain('profile "heavy" has no model configured')
    expect(entry!.validation_errors[0]).toContain(
      "explicit-source runs cannot inherit the host model",
    )
    expect(entry!.validation_errors[0]).toContain("configure profiles.heavy.model")

    const error = plan.errors.find((e) => e.includes("divisor-architect"))
    expect(error).toBeDefined()
    expect(error).toContain("divisor-architect run 1")
    expect(error).toContain('profile "heavy"')
    expect(error).toContain("configure profiles.heavy.model")

    // The fail-closed rejection rides the error channel, not an advisory.
    expect(inheritanceAdvisories(plan)).toHaveLength(0)
  })

  it("keeps direct-model explicit runs unaffected", async () => {
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.runs.code["divisor-architect"] = [{ model: "provider/direct-model" }]
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-architect"],
        changed_files: [changedFile("src/feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    const entry = included(plan, "divisor-architect")[0]
    expect(entry).toBeDefined()
    expect(entry).toMatchObject({
      source: "explicit",
      model: "provider/direct-model",
      reason_code: "explicit-run",
    })
    expect(entry!.validation_errors).toHaveLength(0)
    expect(inheritanceAdvisories(plan)).toHaveLength(0)
  })

  it("keeps advisor runs on the same model-less profile includable per RD-FR-063", async () => {
    const matrix = matrixWithoutModel("heavy")
    delete matrix.runs.code["divisor-adversary"]
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    expect(plan.workflow_result).toBeNull()
    const entry = included(plan, "divisor-adversary")[0]
    expect(entry).toBeDefined()
    expect(entry).toMatchObject({
      source: "advisor",
      model: null,
      reason_code: "advisor-run",
    })

    const advisories = inheritanceAdvisories(plan)
    expect(advisories).toHaveLength(1)
    expect(advisories[0]!.severity).toBe("LOW")
    expect(advisories[0]!.description).toContain('profile "heavy"')
    expect(advisories[0]!.description).toContain("divisor-adversary")
    expect(advisories[0]!.description).toContain("advisor host-model fallback")
  })

  describe("deduplicates runs that inherit the parent model", () => {
    // A scaffolded matrix: every profile empty, no explicit runs. A
    // security-sensitive diff over 500 lines is heavy-tier, so augmentation
    // adds an adjacent standard run for adversary (heavy base) and architect
    // (standard base). Every run inherits the parent session's model.
    const scaffoldedMatrix = (): MutableMatrixFixture => {
      const matrix = matrixWithoutModel("lightweight", "standard", "heavy")
      for (const profile of Object.values(matrix.profiles as Record<string, { variant?: string }>)) {
        delete profile.variant
      }
      delete matrix.runs.code["divisor-adversary"]
      return matrix
    }

    const heavyDiff = async (matrix: MutableMatrixFixture): Promise<DispatchPlan> =>
      planReviewDispatch(
        {
          mode: "code",
          discovered_agents: ["divisor-adversary", "divisor-architect"],
          // auth.ts makes it security-sensitive; feature.ts puts architect in scope.
          changed_files: [changedFile("api/auth.ts", 300), changedFile("src/feature.ts", 300)],
        },
        dependencies(matrix),
      )

    it("keeps one run per agent when augmentation repeats an inherited model", async () => {
      const plan = await heavyDiff(scaffoldedMatrix())

      expect(plan.status).toBe("ready")
      expect(plan.change_profile.tier).toBe("heavy")
      expect(included(plan, "divisor-adversary")).toEqual([
        expect.objectContaining({ tier: "heavy", model: null, variant: null, reason_code: "advisor-run" }),
      ])
      expect(included(plan, "divisor-architect")).toEqual([
        expect.objectContaining({ tier: "standard", model: null, variant: null, reason_code: "advisor-run" }),
      ])
      expect(plan.omissions).toEqual([
        { agent: "divisor-adversary", reason_code: "duplicate-model-variant", model: null, variant: null },
        { agent: "divisor-architect", reason_code: "duplicate-model-variant", model: null, variant: null },
      ])
    })

    it("keeps inherited runs whose variants differ", async () => {
      const matrix = scaffoldedMatrix()
      ;(matrix.profiles as Record<string, { variant?: string }>).standard!.variant = "high"
      const plan = await heavyDiff(matrix)

      expect(plan.status).toBe("ready")
      expect(included(plan, "divisor-adversary").map((entry) => [entry.tier, entry.variant])).toEqual([
        ["heavy", null],
        ["standard", "high"],
      ])
      expect(included(plan, "divisor-architect").map((entry) => [entry.tier, entry.variant])).toEqual([
        ["standard", "high"],
      ])
      expect(plan.omissions).toEqual([
        { agent: "divisor-architect", reason_code: "duplicate-model-variant", model: null, variant: "high" },
      ])
    })

    it("never matches an inherited run against a configured model", async () => {
      // Heavy keeps provider/heavy; the standard augmentation inherits. The
      // parent's model is unknown at plan time, so both runs stay.
      const matrix = scaffoldedMatrix()
      ;(matrix.profiles as Record<string, { model?: string }>).heavy!.model = "provider/heavy"
      const plan = await heavyDiff(matrix)

      expect(included(plan, "divisor-adversary").map((entry) => entry.model)).toEqual(["provider/heavy", null])
      expect(plan.omissions).toEqual([
        { agent: "divisor-architect", reason_code: "duplicate-model-variant", model: null, variant: null },
      ])
    })

    it("leaves repeated model-less explicit runs to fail closed one by one", async () => {
      const matrix = scaffoldedMatrix()
      matrix.runs.code["divisor-architect"] = [{ profile: "heavy" }, { profile: "heavy" }]
      const plan = await planReviewDispatch(
        {
          mode: "code",
          discovered_agents: ["divisor-architect"],
          changed_files: [changedFile("src/feature.ts", 60)],
        },
        dependencies(matrix),
      )

      expect(plan.status).toBe("inconclusive")
      expect(plan.omissions).toEqual([])
      expect(plan.errors.filter((error) => error.startsWith("divisor-architect run "))).toEqual([
        expect.stringMatching(/^divisor-architect run 1: profile "heavy" has no model configured/),
        expect.stringMatching(/^divisor-architect run 2: profile "heavy" has no model configured/),
      ])
    })
  })
})

describe("override file loading and merging", () => {
  it("uses base matrix when no override file exists", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(),
    )
    expect(plan.status).toBe("ready")
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.model).toBe("provider/standard")
  })

  it("merges override model into base matrix", async () => {
    const override = {
      profiles: {
        standard: { model: "provider/override-model" },
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    expect(plan.status).toBe("ready")
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.model).toBe("provider/override-model")
  })

  it("merges override variant into base matrix", async () => {
    const override = {
      profiles: {
        standard: { variant: "override-variant" },
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.variant).toBe("override-variant")
  })

  it("absent override keys fall through to base", async () => {
    const override = {
      profiles: {
        heavy: { model: "provider/override-heavy" },
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    // divisor-guard uses standard profile, not heavy — should be unchanged
    expect(guardEntry!.model).toBe("provider/standard")
  })

  it("empty override returns base unchanged", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, {}),
    )
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.model).toBe("provider/standard")
  })

  it("override with model: null explicitly sets null", async () => {
    const override = {
      profiles: {
        standard: { model: null },
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.model).toBeNull()
  })

  it("override with variant only (no model) works", async () => {
    const override = {
      profiles: {
        standard: { variant: "variant-only" },
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.variant).toBe("variant-only")
    expect(guardEntry!.model).toBe("provider/standard") // model unchanged
  })

  it("override value replaces base value (last wins semantics)", async () => {
    const override = {
      profiles: {
        standard: { model: "provider/last" },
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.model).toBe("provider/last")
  })
})

describe("override validation", () => {
  it("rejects non-whitelisted top-level key", async () => {
    const override = { defaults: { code: "lightweight" } }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")
    expect(plan.errors.some((e) => e.includes("defaults"))).toBe(true)
  })

  it("rejects non-whitelisted nested key in profile", async () => {
    const override = {
      profiles: {
        standard: { unexpected_key: "value" },
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")
    expect(plan.errors.some((e) => e.includes("unexpected_key"))).toBe(true)
  })

  it("rejects non-whitelisted key like 'always'", async () => {
    const override = { always: { "divisor-guard": "lightweight" } }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrixFixture, manifestFixture, override),
    )
    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")
    expect(plan.errors.some((e) => e.includes("always"))).toBe(true)
  })

  it("override with no model in any profile loads successfully (soft gate only)", async () => {
    const noModelMatrix = cloneFixture(matrixFixture)
    delete (noModelMatrix.profiles as Record<string, unknown>).lightweight.model
    delete (noModelMatrix.profiles as Record<string, unknown>).standard.model
    delete (noModelMatrix.profiles as Record<string, unknown>).heavy.model
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(noModelMatrix),
    )
    // Should load successfully — soft gate only warns, doesn't fail
    expect(plan.status).toBe("ready")
    const guardEntry = plan.entries.find((e) => e.agent === "divisor-guard" && e.decision === "include")
    expect(guardEntry!.model).toBeNull()
  })
})

describe("override file read failure", () => {
  it("produces INCONCLUSIVE when override file is unparseable", async () => {
    let parseCallCount = 0
    const deps: PlannerDependencies = {
      readText: async (path: string) => {
        if (path === ".uf/review-matrix.yaml") return JSON.stringify(matrixFixture)
        if (path === ".uf/reviewer-capabilities.yaml") return JSON.stringify(manifestFixture)
        if (path === ".uf/review-matrix.override.yaml") return "not valid yaml {{{"
        throw new Error(`unexpected read: ${path}`)
      },
      parseYaml: (text: string) => {
        parseCallCount++
        // First two calls are for base matrix and manifest — parse normally.
        // Third call is for the override — simulate parse failure.
        if (parseCallCount <= 2) return JSON.parse(text) as unknown
        throw new Error("YAML parse failure")
      },
    }
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      deps,
    )
    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")
    expect(plan.errors.some((e) => e.includes("INCONCLUSIVE") || e.includes("override"))).toBe(true)
  })
})

describe("planner error remediation (unleash-pipeline-hardening)", () => {
  it("enriches the unregistered discovered-agent error with remediation and both lists", async () => {
    // RD-FR-068: a discovered agent the matrix lists for the mode but the
    // manifest does not carry still fails the plan through the enriched
    // remediation error — the membership gate admits it, then the manifest
    // lookup rejects it.
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.spec = [...matrix.advisor.spec, "divisor-ghost"]
    const plan = await planReviewDispatch(
      {
        mode: "specs",
        discovered_agents: ["divisor-guard", "divisor-ghost"],
        changed_files: [changedFile("specs/042-feature/spec.md", 20)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")
    const ghostError = plan.errors.find((e) => e.includes("divisor-ghost"))
    expect(ghostError).toBeDefined()
    expect(ghostError).toContain("discovered agent divisor-ghost has no reviewer-manifest entry")
    expect(ghostError).toContain("Remediation: add an entry for divisor-ghost to .uf/reviewer-capabilities.yaml")
    expect(ghostError).toContain("Discovered agents: divisor-ghost, divisor-guard")
    expect(ghostError).toContain(
      "Manifest-eligible agents: divisor-adversary, divisor-architect, divisor-curator, " +
        "divisor-envoy, divisor-guard, divisor-herald, divisor-scribe, divisor-sre, divisor-testing",
    )
  })

  it("skips a matrix-unlisted discovered agent without failing the plan (RD-FR-068)", async () => {
    // The pre-gate planner failed the whole plan on this input; RD-FR-067/068
    // turn an unlisted extra agent into a clean skip so the listed reviewers
    // still dispatch.
    const plan = await planReviewDispatch(
      {
        mode: "specs",
        discovered_agents: ["divisor-guard", "divisor-ghost"],
        changed_files: [changedFile("specs/042-feature/spec.md", 20)],
      },
      dependencies(),
    )

    expect(plan.status).toBe("ready")
    expect(plan.errors).toEqual([])
    const ghostEntry = plan.entries.find((entry) => entry.agent === "divisor-ghost")
    expect(ghostEntry).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
    })
    // The reason names the matrix mode (spec), not the command mode (specs).
    expect(ghostEntry!.reason).toBe("divisor-ghost is not listed for spec in the review matrix")
    // RD-FR-069: ghost is not a manifest reviewer, so no drift advisory
    // fires for it — and guard was discovered, so none names guard either.
    // The matrix-listed manifest reviewers absent from discovery (adversary,
    // architect, testing) each draw their own LOW drift advisory, pinned by
    // the planner drift check suite below.
    expect(
      plan.advisories.filter(
        (a) => a.description.includes("divisor-ghost") || a.description.includes("divisor-guard"),
      ),
    ).toHaveLength(0)
    expect(included(plan, "divisor-guard")).toHaveLength(1)
  })
})

describe("planner drift check (unleash-pipeline-hardening)", () => {
  it("warns as a LOW advisory when a manifest reviewer was not discovered", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(),
    )

    expect(plan.status).toBe("ready")
    // Design D4 (RD-FR-069): the reworded drift advisory carries no "stale"
    // token anymore — match the new wording and pin it verbatim.
    const driftAdvisories = plan.advisories.filter((a) =>
      a.description.includes("was not among the discovered agents"),
    )
    expect(driftAdvisories.length).toBeGreaterThan(0)
    const adversaryAdvisory = driftAdvisories.find((a) => a.description.includes("divisor-adversary"))
    expect(adversaryAdvisory).toBeDefined()
    expect(adversaryAdvisory!.severity).toBe("LOW")
    expect(adversaryAdvisory!.description).toBe(
      "manifest reviewer divisor-adversary was not among the discovered agents " +
        "and is listed in the review matrix for at least one mode; it will not be scheduled. " +
        "Restore its agent file or remove its matrix entries.",
    )
  })

  it("emits no stale advisory when every manifest reviewer was discovered", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-curator",
          "divisor-envoy",
          "divisor-guard",
          "divisor-herald",
          "divisor-scribe",
          "divisor-sre",
          "divisor-testing",
        ],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(),
    )

    expect(plan.status).toBe("ready")
    expect(
      plan.advisories.filter((a) => a.description.includes("was not among the discovered agents")),
    ).toHaveLength(0)
  })
})

describe("review matrix is source of truth (RD-FR-067/068/069)", () => {
  // The review matrix decides which reviewers run per mode (RD-FR-067):
  // advisor lists and explicit runs are the only scheduling channels, and
  // the planner gates discovered agents against them before relevance.
  // Each test clones the fixture matrix and changes exactly one listing so
  // the pinned behavior is isolated from unrelated policy.

  function matrixWithoutCodeAdvisor(agent: string): MutableMatrixFixture {
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.code = matrix.advisor.code.filter((name) => name !== agent)
    return matrix
  }

  function uniqueIncludedAgents(plan: DispatchPlan): string[] {
    return [
      ...new Set(
        plan.entries
          .filter((entry) => entry.decision === "include")
          .map((entry) => entry.agent),
      ),
    ]
  }

  // ReviewMatrix and MatrixMode are not exported; the predicate's own
  // parameter types carry the validation-bypassed shapes the (m) cases need.
  type BypassedMatrix = Parameters<typeof isListedInMatrix>[0]
  type MatrixModeParam = Parameters<typeof isListedInMatrix>[1]

  function bypassedMatrix(shape: unknown): BypassedMatrix {
    return shape as BypassedMatrix
  }

  it("skips a code-unlisted advisor as not-in-matrix (RD-FR-067)", async () => {
    const matrix = matrixWithoutCodeAdvisor("divisor-architect")

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-architect", "divisor-guard"],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    expect(plan.errors).toEqual([])
    const architectEntry = plan.entries.find((entry) => entry.agent === "divisor-architect")
    expect(architectEntry).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
    })
    // The reason names the matrix mode (code), not the command mode.
    expect(architectEntry!.reason).toBe(
      "divisor-architect is not listed for code in the review matrix",
    )
    expect(included(plan, "divisor-architect")).toHaveLength(0)
    expect(included(plan, "divisor-guard")).toHaveLength(1)
    expect(included(plan, "divisor-adversary").length).toBeGreaterThan(0)
  })

  it("gates full-panel enumeration to the matrix-defined set per mode (RD-FR-067)", async () => {
    const matrix = matrixWithoutCodeAdvisor("divisor-architect")

    const codePlan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-architect", "divisor-guard"],
        full: true,
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(matrix),
    )

    // full mode enumerates within the matrix-defined set: the unlisted
    // advisor still skips instead of joining the panel.
    const architectSkip = codePlan.entries.find((entry) => entry.agent === "divisor-architect")
    expect(architectSkip).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
    })
    expect(uniqueIncludedAgents(codePlan)).toEqual(["divisor-adversary", "divisor-guard"])

    const specPlan = await planReviewDispatch(
      {
        mode: "specs",
        discovered_agents: ["divisor-adversary", "divisor-architect", "divisor-guard"],
        full: true,
        changed_files: [changedFile("specs/042-feature/spec.md", 20)],
      },
      dependencies(matrix),
    )

    // Other modes include the agent when listed: advisor.spec still carries
    // divisor-architect, so the full panel runs it there.
    expect(specPlan.matrix_mode).toBe("spec")
    expect(included(specPlan, "divisor-architect")).toHaveLength(1)
    expect(included(specPlan, "divisor-architect")[0]!).toMatchObject({
      source: "advisor",
      reason_code: "full-panel",
    })
    expect(uniqueIncludedAgents(specPlan)).toEqual([
      "divisor-adversary",
      "divisor-architect",
      "divisor-guard",
    ])
  })

  it("gates baseline reviewers with no always-required exemption (RD-FR-067)", async () => {
    const matrix = matrixWithoutCodeAdvisor("divisor-guard")

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-architect", "divisor-guard"],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    expect(plan.errors).toEqual([])
    const guardEntry = plan.entries.find((entry) => entry.agent === "divisor-guard")
    expect(guardEntry).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
    })
    expect(guardEntry!.reason).toBe(
      "divisor-guard is not listed for code in the review matrix",
    )
    expect(included(plan, "divisor-guard")).toHaveLength(0)
    expect(included(plan, "divisor-architect")).toHaveLength(1)
    expect(included(plan, "divisor-adversary").length).toBeGreaterThan(0)
  })

  it("admits an agent with no advisor entry through explicit runs (RD-FR-067)", async () => {
    // runs.code[agent] is the second membership channel: removing the advisor
    // listing still leaves the agent schedulable through its explicit runs.
    const matrix = matrixWithoutCodeAdvisor("divisor-adversary")

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    expect(plan.errors).toEqual([])
    const adversaryRuns = included(plan, "divisor-adversary")
    expect(adversaryRuns).toHaveLength(2)
    for (const entry of adversaryRuns) {
      expect(entry).toMatchObject({
        decision: "include",
        source: "explicit",
        reason_code: "explicit-run",
      })
    }
    // The advisor-listed agent keeps its advisor-source run.
    expect(included(plan, "divisor-guard")[0]!).toMatchObject({
      source: "advisor",
      reason_code: "advisor-run",
    })
  })

  it("skips an extra agent in neither matrix nor manifest (RD-FR-068)", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-ghost", "divisor-guard"],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(),
    )

    expect(plan.status).toBe("ready")
    expect(plan.errors).toEqual([])
    const ghostEntry = plan.entries.find((entry) => entry.agent === "divisor-ghost")
    expect(ghostEntry).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
    })
    expect(ghostEntry!.reason).toBe("divisor-ghost is not listed for code in the review matrix")
    // ghost is no manifest reviewer, so no drift advisory names it.
    expect(
      plan.advisories.filter((a) => a.description.includes("divisor-ghost")),
    ).toHaveLength(0)
    expect(included(plan, "divisor-guard")).toHaveLength(1)
  })

  it("skips a manifest-listed agent the matrix does not list (RD-FR-068)", async () => {
    // divisor-testing carries a manifest entry but no advisor.code listing;
    // the gate skips it before relevance could scope-match test-quality, so
    // the manifest registry alone cannot schedule a reviewer.
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard", "divisor-testing"],
        changed_files: [changedFile("feature.ts", 30), changedFile("feature_test.go", 30)],
      },
      dependencies(),
    )

    expect(plan.status).toBe("ready")
    expect(plan.errors).toEqual([])
    const testingEntry = plan.entries.find((entry) => entry.agent === "divisor-testing")
    expect(testingEntry).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
    })
    expect(testingEntry!.reason).toBe(
      "divisor-testing is not listed for code in the review matrix",
    )
    expect(included(plan, "divisor-testing")).toHaveLength(0)
    expect(included(plan, "divisor-guard")).toHaveLength(1)
    expect(included(plan, "divisor-adversary").length).toBeGreaterThan(0)
  })

  it("still fails a matrix-listed agent missing from the manifest (RD-FR-068)", async () => {
    // The gate's negative: matrix membership is necessary, not sufficient —
    // a listed agent without a manifest entry still fails the plan closed.
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.code = [...matrix.advisor.code, "divisor-ghost"]

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-ghost", "divisor-guard"],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")
    const ghostError = plan.errors.find((e) => e.includes("divisor-ghost"))
    expect(ghostError).toBeDefined()
    expect(ghostError).toContain("discovered agent divisor-ghost has no reviewer-manifest entry")
    // The manifest-carrying reviewer still plans.
    expect(included(plan, "divisor-guard")).toHaveLength(1)
  })

  it("warns for a matrix-listed missing reviewer, not a disabled one (RD-FR-069)", async () => {
    const listedPlan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(),
    )

    // A manifest reviewer listed in the matrix but missing from discovery
    // warns with the reworded LOW advisory, pinned verbatim.
    expect(listedPlan.status).toBe("ready")
    const driftAdvisories = listedPlan.advisories.filter((a) =>
      a.description.includes("was not among the discovered agents"),
    )
    const testingAdvisory = driftAdvisories.find((a) => a.description.includes("divisor-testing"))
    expect(testingAdvisory).toBeDefined()
    expect(testingAdvisory!.severity).toBe("LOW")
    expect(testingAdvisory!.description).toBe(
      "manifest reviewer divisor-testing was not among the discovered agents " +
        "and is listed in the review matrix for at least one mode; it will not be scheduled. " +
        "Restore its agent file or remove its matrix entries.",
    )
    // The reworded advisory never suggests removing the manifest entry.
    expect(
      listedPlan.advisories.some((a) => a.description.includes("Remove the entry")),
    ).toBe(false)

    // A reviewer the matrix lists nowhere is intentionally disabled, not
    // stale: removing divisor-testing's only listing draws no advisory.
    const disabledMatrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    disabledMatrix.advisor.triage = disabledMatrix.advisor.triage.filter(
      (name) => name !== "divisor-testing",
    )
    const disabledPlan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
      },
      dependencies(disabledMatrix),
    )

    expect(disabledPlan.status).toBe("ready")
    expect(
      disabledPlan.advisories.filter((a) => a.description.includes("divisor-testing")),
    ).toHaveLength(0)
    // Liveness: still-listed missing reviewers keep their advisories.
    expect(
      disabledPlan.advisories.some((a) => a.description.includes("divisor-adversary")),
    ).toBe(true)
  })

  it("keeps the manifest registry independent of matrix disablement (RD-FR-069)", async () => {
    // The manifest is the registry, the matrix is the scheduling policy: a
    // manifest entry for a matrix-disabled reviewer parses cleanly (the
    // KNOWN_REVIEWERS integrity guard keys off the manifest file) and the
    // reviewer plans as not-in-matrix instead of erroring.
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.triage = matrix.advisor.triage.filter((name) => name !== "divisor-testing")

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-guard", "divisor-testing"],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    expect(plan.errors).toEqual([])
    const testingEntry = plan.entries.find((entry) => entry.agent === "divisor-testing")
    expect(testingEntry).toMatchObject({
      decision: "skip",
      reason_code: "not-in-matrix",
      source: "host",
    })
    expect(included(plan, "divisor-guard")).toHaveLength(1)
  })

  it("produces identical entry and advisory arrays across identical plans", async () => {
    const matrix = matrixWithoutCodeAdvisor("divisor-architect")
    const input = {
      mode: "code" as const,
      discovered_agents: [
        "divisor-adversary",
        "divisor-architect",
        "divisor-ghost",
        "divisor-guard",
      ],
      changed_files: [changedFile("feature.ts", 60)],
    }

    const first = await planReviewDispatch(input, dependencies(matrix))
    const second = await planReviewDispatch(input, dependencies(matrix))

    expect(second.entries).toEqual(first.entries)
    expect(second.advisories).toEqual(first.advisories)
    expect(second.errors).toEqual(first.errors)
    // Liveness: the plan mixes gate skips with includes and emits advisories.
    expect(first.entries.some((entry) => entry.decision === "include")).toBe(true)
    expect(
      first.entries
        .filter((entry) => entry.reason_code === "not-in-matrix")
        .map((entry) => entry.agent),
    ).toEqual(["divisor-architect", "divisor-ghost"])
    expect(first.advisories.length).toBeGreaterThan(0)
  })

  it("tier-cap floor retains matrix-listed baselines over earlier scope-matches", async () => {
    // Floor path 1 (modified tier-agent-cap FR-001): cap=1 but both baseline
    // reviewers are matrix-listed and scope-matched, so the floor clamps the
    // effective cap to 2 and the alphabetically earlier scope-match is
    // tier-capped instead.
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    Object.assign(matrix.limits, { tier_caps: { lightweight: 1 } })
    // Precondition: the dropped scope-match sorts before the kept baseline.
    expect("divisor-architect" < "divisor-guard").toBe(true)

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-architect", "divisor-guard"],
        changed_files: [changedFile("feature.ts", 5)],
        augment: false,
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("ready")
    expect(uniqueIncludedAgents(plan)).toEqual(["divisor-adversary", "divisor-guard"])
    const tierCapSkips = plan.entries.filter((entry) => entry.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(1)
    expect(tierCapSkips[0]!.agent).toBe("divisor-architect")
    // The reason reports the floored effective cap (2), not the configured 1.
    expect(tierCapSkips[0]!.reason).toContain("tier cap of 2")
  })

  it("tier-cap floor drops to zero when baselines are unlisted for the mode", async () => {
    // Floor path 2 (modified tier-agent-cap FR-001): with both baselines
    // absent from advisor.code and no explicit runs, baseline_scheduled_count
    // is 0, so the configured cap of 1 stands and the baselines themselves
    // plan as not-in-matrix skips.
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.code = ["divisor-architect", "divisor-sre"]
    delete matrix.runs.code["divisor-adversary"]
    Object.assign(matrix.limits, { tier_caps: { heavy: 1 } })

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
          "divisor-sre",
        ],
        // A workflows-only diff: categories ["ci-cd"], security-sensitive,
        // heavy tier.
        changed_files: [changedFile(".github/workflows/ci.yml", 5)],
        augment: false,
      },
      dependencies(matrix),
    )

    expect(plan.change_profile.tier).toBe("heavy")
    expect(plan.change_profile.categories).toEqual(["ci-cd"])
    expect(plan.change_profile.security_sensitive).toBe(true)
    for (const agent of ["divisor-adversary", "divisor-guard"]) {
      const entry = plan.entries.find((e) => e.agent === agent)
      expect(entry).toMatchObject({ decision: "skip", reason_code: "not-in-matrix" })
    }
    expect(uniqueIncludedAgents(plan)).toEqual(["divisor-architect"])
    const tierCapSkips = plan.entries.filter((entry) => entry.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(1)
    expect(tierCapSkips[0]!.agent).toBe("divisor-sre")
    expect(tierCapSkips[0]!.reason).toContain("tier cap of 1")
  })

  it("tier-cap floor drops to zero when baselines scope-miss the change categories", async () => {
    // Floor path 3 (modified tier-agent-cap FR-001): the baselines stay
    // matrix-listed (adversary via runs.code, guard via advisor.code) but
    // their canonical scopes do not intersect a workflows-only change, so
    // they plan as scope-miss skips and baseline_scheduled_count is again 0.
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.code = [...matrix.advisor.code, "divisor-sre"]
    Object.assign(matrix.limits, { tier_caps: { heavy: 1 } })

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
          "divisor-sre",
        ],
        changed_files: [changedFile(".github/workflows/ci.yml", 5)],
        augment: false,
      },
      dependencies(matrix),
    )

    expect(plan.change_profile.tier).toBe("heavy")
    expect(plan.change_profile.categories).toEqual(["ci-cd"])
    for (const agent of ["divisor-adversary", "divisor-guard"]) {
      const entry = plan.entries.find((e) => e.agent === agent)
      expect(entry).toMatchObject({ decision: "skip", reason_code: "scope-miss" })
    }
    expect(uniqueIncludedAgents(plan)).toEqual(["divisor-architect"])
    const tierCapSkips = plan.entries.filter((entry) => entry.reason_code === "tier-cap")
    expect(tierCapSkips).toHaveLength(1)
    expect(tierCapSkips[0]!.agent).toBe("divisor-sre")
    expect(tierCapSkips[0]!.reason).toContain("tier cap of 1")
  })

  it("fails closed when the matrix lists no agent for the mode (RD-FR-067)", async () => {
    const matrix = cloneFixture(matrixFixture) as MutableMatrixFixture
    matrix.advisor.code = []
    delete matrix.runs.code["divisor-adversary"]

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: [
          "divisor-adversary",
          "divisor-architect",
          "divisor-guard",
          "divisor-scribe",
        ],
        changed_files: [changedFile("feature.ts", 60)],
      },
      dependencies(matrix),
    )

    expect(plan.status).toBe("inconclusive")
    expect(plan.workflow_result).toBe("INCONCLUSIVE")
    expect(plan.entries).toHaveLength(4)
    for (const entry of plan.entries) {
      expect(entry).toMatchObject({
        decision: "skip",
        reason_code: "not-in-matrix",
        source: "host",
      })
    }
    expect(plan.errors).toContain("dispatch plan contains no runnable review assessment")
  })

  it("treats malformed matrix shapes as not listed without throwing (RD-FR-067)", () => {
    // Schema validation rejects these shapes before planning on the normal
    // path; the predicate's defensive widening serves the validation-bypassed
    // fail-closed clause, so it is exercised directly.
    const shapes: unknown[] = [
      { advisor: { code: "divisor-guard" } },
      { advisor: { code: { "divisor-guard": true } } },
      { advisor: { code: 7 } },
      { advisor: { code: null } },
      { runs: { code: ["divisor-adversary"] } },
      { runs: { code: "divisor-adversary" } },
      { runs: { code: 7 } },
      { runs: { code: null } },
      { advisor: null, runs: null },
      { advisor: "divisor-guard", runs: "code" },
      { advisor: 7, runs: 7 },
      { advisor: ["divisor-guard"], runs: [] },
      {},
    ]
    const modes: MatrixModeParam[] = ["code", "spec", "triage", "feedback"]
    const agents = ["divisor-adversary", "divisor-guard", "divisor-ghost"]

    for (const shape of shapes) {
      const matrix = bypassedMatrix(shape)
      for (const mode of modes) {
        for (const agent of agents) {
          expect(() => isListedInMatrix(matrix, mode, agent)).not.toThrow()
          expect(isListedInMatrix(matrix, mode, agent)).toBe(false)
        }
      }
    }
  })

  it("resolves membership from advisor lists and explicit runs per mode", () => {
    // Positive controls for the malformed-shape case: the predicate admits
    // advisor-listed and explicit-run agents per mode and stays mode-specific,
    // so the false results above come from the guards, not a blanket false.
    const matrix = parseReviewMatrix(JSON.stringify(matrixFixture), jsonParser)

    expect(isListedInMatrix(matrix, "code", "divisor-architect")).toBe(true)
    expect(isListedInMatrix(matrix, "code", "divisor-sre")).toBe(false)
    expect(isListedInMatrix(matrix, "spec", "divisor-guard")).toBe(true)
    expect(isListedInMatrix(matrix, "triage", "divisor-testing")).toBe(true)

    const runsOnly = bypassedMatrix({
      runs: { code: { "divisor-adversary": [{ profile: "standard" }] } },
    })
    expect(isListedInMatrix(runsOnly, "code", "divisor-adversary")).toBe(true)
    expect(isListedInMatrix(runsOnly, "code", "divisor-guard")).toBe(false)
    expect(isListedInMatrix(runsOnly, "spec", "divisor-adversary")).toBe(false)

    const advisorOnly = bypassedMatrix({ advisor: { code: ["divisor-guard"] } })
    expect(isListedInMatrix(advisorOnly, "code", "divisor-guard")).toBe(true)
    expect(isListedInMatrix(advisorOnly, "spec", "divisor-guard")).toBe(false)
  })
})

describe("per-run timeout derivation matrix fields (RD-FR-009)", () => {
  it("parses optional ceiling and per-tier override fields", () => {
    const matrix = cloneFixture(matrixFixture) as Record<string, unknown>
    matrix.limits = {
      per_run_timeout_seconds: 1200,
      per_run_timeout_ceiling_seconds: 1500,
      per_run_timeout_tiers: { lightweight: 900, heavy: 1500 },
    }

    const parsed = parseReviewMatrix(JSON.stringify(matrix), jsonParser)

    expect(parsed.limits?.per_run_timeout_seconds).toBe(1200)
    expect(parsed.limits?.per_run_timeout_ceiling_seconds).toBe(1500)
    expect(parsed.limits?.per_run_timeout_tiers?.lightweight).toBe(900)
    expect(parsed.limits?.per_run_timeout_tiers?.heavy).toBe(1500)
    expect(parsed.limits?.per_run_timeout_tiers?.standard).toBeUndefined()
  })

  it("keeps matrix-defaults fallback when derivation fields are absent", async () => {
    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(),
    )
    expect(plan.status).toBe("ready")

    // Fixture limits carry no derivation fields: the base stays 600 s,
    // the ceiling defaults to the 1800 s schema bound, and every
    // per-tier override stays unset (design D6 / RD-FR-009).
    expect(plan.limits.per_run_timeout_seconds).toBe(600)
    expect(plan.limits.per_run_timeout_ceiling_seconds).toBe(1800)
    expect(plan.limits.per_run_timeout_tiers).toEqual({
      lightweight: undefined,
      standard: undefined,
      heavy: undefined,
    })
  })

  it("falls back when the matrix carries no limits block at all", async () => {
    const noLimits = cloneFixture(matrixFixture) as Record<string, unknown>
    delete noLimits.limits

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(noLimits),
    )
    expect(plan.status).toBe("ready")
    expect(plan.limits.per_run_timeout_seconds).toBe(600)
    expect(plan.limits.per_run_timeout_ceiling_seconds).toBe(1800)
  })

  it("rejects out-of-range ceiling and tier override values", () => {
    const tooSmall = cloneFixture(matrixFixture) as Record<string, unknown>
    tooSmall.limits = { per_run_timeout_ceiling_seconds: 29 }
    expect(() => parseReviewMatrix(JSON.stringify(tooSmall), jsonParser)).toThrow("Too small")

    const tooBig = cloneFixture(matrixFixture) as Record<string, unknown>
    tooBig.limits = { per_run_timeout_ceiling_seconds: 1801 }
    expect(() => parseReviewMatrix(JSON.stringify(tooBig), jsonParser)).toThrow("Too big")

    const tierTooSmall = cloneFixture(matrixFixture) as Record<string, unknown>
    tierTooSmall.limits = { per_run_timeout_tiers: { heavy: 29 } }
    expect(() => parseReviewMatrix(JSON.stringify(tierTooSmall), jsonParser)).toThrow("Too small")

    const unknownTier = cloneFixture(matrixFixture) as Record<string, unknown>
    unknownTier.limits = { per_run_timeout_tiers: { medium: 1200 } }
    expect(() => parseReviewMatrix(JSON.stringify(unknownTier), jsonParser)).toThrow(
      "Unrecognized key",
    )
  })

  it("resolves per-tier overrides alongside the scalar base window (RD-FR-029)", async () => {
    const customMatrix = cloneFixture(matrixFixture) as Record<string, unknown>
    customMatrix.limits = {
      per_run_timeout_seconds: 1200,
      per_run_timeout_tiers: { heavy: 1500 },
    }

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(customMatrix),
    )
    expect(plan.status).toBe("ready")
    expect(plan.limits.per_run_timeout_seconds).toBe(1200)
    expect(plan.limits.per_run_timeout_tiers.heavy).toBe(1500)

    const config = {
      per_run_timeout_seconds: plan.limits.per_run_timeout_seconds,
      per_run_timeout_tiers: plan.limits.per_run_timeout_tiers,
    }
    // The heavy override wins for heavy; standard and tier-less runs
    // fall back to the scalar limit.
    expect(resolveBaseWindowMs("heavy", config)).toBe(1_500_000)
    expect(resolveBaseWindowMs("standard", config)).toBe(1_200_000)
    expect(resolveBaseWindowMs(null, config)).toBe(1_200_000)
  })

  it("resolves a ceiling below the base window to the base window (floor precedence)", async () => {
    const customMatrix = cloneFixture(matrixFixture) as Record<string, unknown>
    customMatrix.limits = {
      per_run_timeout_seconds: 1200,
      per_run_timeout_ceiling_seconds: 600,
    }

    const plan = await planReviewDispatch(
      {
        mode: "code",
        discovered_agents: ["divisor-adversary", "divisor-guard"],
        changed_files: [changedFile("src/feature.ts", 5)],
      },
      dependencies(customMatrix),
    )
    expect(plan.status).toBe("ready")
    expect(plan.limits.per_run_timeout_seconds).toBe(1200)
    expect(plan.limits.per_run_timeout_ceiling_seconds).toBe(600)

    // The derivation raises a configured ceiling below the resolved
    // base window back to the base (RD-FR-028 floor precedence).
    const baseMs = resolveBaseWindowMs("standard", {
      per_run_timeout_seconds: plan.limits.per_run_timeout_seconds,
    })
    const result = derivePerRunTimeoutMs({
      baseMs,
      promptBytes: 65_536,
      resolvedTier: "standard",
      sessionProfileTier: "standard",
      maxParallelRuns: 1,
      configuredCeilingMs: plan.limits.per_run_timeout_ceiling_seconds * 1000,
    })
    expect(result.effectiveMs).toBe(baseMs)
    expect(result.provenance.ceiling_ms).toBe(baseMs)
  })
})
