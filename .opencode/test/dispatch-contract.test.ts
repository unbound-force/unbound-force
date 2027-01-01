import { readFileSync } from "node:fs"
import { fileURLToPath } from "node:url"
import { describe, expect, it } from "vitest"

import {
  planReviewDispatch,
  type PlannerDependencies,
} from "../plugins/review-dispatch/index.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"
import matrixFixture from "./fixtures/review-dispatch/matrix.json"

// specs/038 Phase 4 contract tests (T026): the dispatch contract
// specs/038-merge-shipped-reviewers-into-matrix/contracts/dispatch-disabled-precedence.json
// pairs a parsed review matrix carrying `disabled` with the plan entry the
// `plan_review_dispatch` consumer MUST produce. These tests drive the
// planner through the same injected-dependencies seam as
// review-dispatch.test.ts, wrapping each example's minimal matrix in the
// fixture's schema envelope (version/profiles/defaults) via shallow
// spread, and assert the expected entry for the example's agent.

/** The dispatch contract document, read once per run from the spec tree. */
const CONTRACT_PATH = fileURLToPath(
  new URL(
    "../../specs/038-merge-shipped-reviewers-into-matrix/contracts/dispatch-disabled-precedence.json",
    import.meta.url,
  ),
)

type ContractExample = {
  readonly note: string
  readonly mode: "code" | "spec" | "triage" | "feedback"
  readonly dispatch: {
    readonly matrix: Record<string, unknown>
    readonly full: boolean
  }
  readonly expected: {
    readonly agent: string
    readonly decision: string
    readonly reason: string
  }
}

const CONTRACT = JSON.parse(readFileSync(CONTRACT_PATH, "utf8")) as {
  readonly examples: readonly ContractExample[]
}

// The contract speaks the compact decision/reason vocabulary
// (decision ∈ {run, skip}; reason ∈ {disabled, advisor}) while the
// planner's wire schema names the same facts decision ∈ {include, skip}
// and reason_code strings. These maps are the vocabulary bridge; the
// assertions below stay contract-shaped.
const DECISION_BY_CONTRACT: Readonly<Record<string, string>> = {
  run: "include",
  skip: "skip",
}
const REASON_CODE_BY_CONTRACT: Readonly<Record<string, string>> = {
  disabled: "disabled",
  advisor: "advisor-run",
}

/** A documentation-category changed file: curator-relevant. */
function docsFile(): { readonly path: string; readonly additions: number; readonly deletions: number } {
  return { path: "docs/guide.md", additions: 5, deletions: 0 }
}

/** Issue content whose documentation keyword yields the documentation category. */
const DOCS_ISSUE = {
  title: "Documentation drift in the CLI reference",
  body: null,
  comments: [],
} as const

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

function dependencies(
  matrix: unknown,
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

describe("T026 dispatch disabled-precedence contract", () => {
  it.each([...CONTRACT.examples])(
    "honors contract example: $note",
    async (example) => {
      // Wrap the example's minimal matrix in the fixture's envelope so the
      // strict ReviewMatrixSchema still sees version/profiles/defaults.
      const matrix = {
        ...structuredClone(matrixFixture as unknown as Record<string, unknown>),
        ...structuredClone(example.dispatch.matrix),
      }
      const input =
        example.mode === "triage"
          ? { mode: example.mode, discovered_agents: [example.expected.agent], issue: DOCS_ISSUE }
          : { mode: example.mode, discovered_agents: [example.expected.agent], changed_files: [docsFile()] }

      const plan = await planReviewDispatch(
        { ...input, full: example.dispatch.full },
        dependencies(matrix),
      )

      const entry = plan.entries.find((candidate) => candidate.agent === example.expected.agent)
      expect(entry, `plan entry for ${example.expected.agent}`).toBeDefined()
      expect(entry?.decision).toBe(DECISION_BY_CONTRACT[example.expected.decision])
      expect(entry?.reason_code).toBe(REASON_CODE_BY_CONTRACT[example.expected.reason])
    },
  )
})
