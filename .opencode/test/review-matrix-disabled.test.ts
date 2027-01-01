import { describe, expect, it } from "vitest"
import { parse } from "yaml"

import { normalizeDisabledSpec, REVIEW_MODES, type DisabledSet } from "../lib/review-matrix-disabled.js"

// This file mirrors the Go disabled-helper test matrix
// (internal/scaffold/review_matrix_disabled_test.go, specs/038 T005):
// how normalizeDisabledSpec turns the two disabled shapes into
// (agent, mode) pairs and how isDisabledForMode answers membership.
// Rejection of malformed disabled values is the schema's and the
// validator's job (FR-002), covered by their own tests; the
// garbage-input cases here assert only the helper's documented
// tolerance — garbage never suppresses.

/** One isDisabledForMode expectation in the table tests. */
interface DisabledQuery {
  readonly agent: string
  readonly mode: string
  readonly want: boolean
}

/** Asserts every query against the set, naming the pair in each assertion. */
function expectDisabledSet(set: DisabledSet, queries: readonly DisabledQuery[]): void {
  for (const query of queries) {
    expect(
      set.isDisabledForMode(query.agent, query.mode),
      `isDisabledForMode(${JSON.stringify(query.agent)}, ${JSON.stringify(query.mode)})`,
    ).toBe(query.want)
  }
}

describe("REVIEW_MODES", () => {
  it("pins the four dispatch modes in schema order", () => {
    expect([...REVIEW_MODES]).toStrictEqual(["code", "spec", "triage", "feedback"])
  })

  it("freezes the mode list so no consumer can corrupt the shared constant", () => {
    expect(Object.isFrozen(REVIEW_MODES)).toBe(true)
  })
})

describe("normalizeDisabledSpec() flat form applies to all modes", () => {
  const cases: readonly {
    readonly name: string
    readonly spec: unknown
    readonly agents: readonly string[]
  }[] = [
    {
      name: "multi-entry list",
      spec: ["divisor-curator", "divisor-adversary"],
      agents: ["divisor-curator", "divisor-adversary"],
    },
    {
      name: "single-entry list",
      spec: ["divisor-testing"],
      agents: ["divisor-testing"],
    },
  ]

  for (const testCase of cases) {
    it(`suppresses every listed agent in each dispatch mode (${testCase.name})`, () => {
      const set = normalizeDisabledSpec(testCase.spec)

      for (const agent of testCase.agents) {
        for (const mode of REVIEW_MODES) {
          expect(set.isDisabledForMode(agent, mode), `${agent} in ${mode}`).toBe(true)
        }
      }

      expect(set.isDisabledForMode("divisor-guard", "code")).toBe(false)
    })
  }
})

describe("normalizeDisabledSpec() per-mode form scopes suppression", () => {
  const cases: readonly {
    readonly name: string
    readonly spec: unknown
    readonly queries: readonly DisabledQuery[]
  }[] = [
    {
      name: "two modes listed",
      spec: { code: ["divisor-curator"], triage: ["divisor-scribe"] },
      queries: [
        { agent: "divisor-curator", mode: "code", want: true },
        { agent: "divisor-scribe", mode: "triage", want: true },
        { agent: "divisor-curator", mode: "spec", want: false },
        { agent: "divisor-curator", mode: "triage", want: false },
        { agent: "divisor-curator", mode: "feedback", want: false },
        { agent: "divisor-scribe", mode: "code", want: false },
      ],
    },
    {
      name: "one mode listed",
      spec: { feedback: ["divisor-herald"] },
      queries: [
        { agent: "divisor-herald", mode: "feedback", want: true },
        { agent: "divisor-herald", mode: "code", want: false },
        { agent: "divisor-herald", mode: "spec", want: false },
        { agent: "divisor-herald", mode: "triage", want: false },
      ],
    },
  ]

  for (const testCase of cases) {
    it(`scopes suppression to the modes that list the agent (${testCase.name})`, () => {
      expectDisabledSet(normalizeDisabledSpec(testCase.spec), testCase.queries)
    })
  }
})

describe("normalizeDisabledSpec() empty forms suppress nothing", () => {
  const cases: readonly { readonly name: string; readonly spec: unknown }[] = [
    { name: "empty flat list", spec: [] },
    { name: "empty per-mode map", spec: {} },
    { name: "one mode with an empty list", spec: { code: [] } },
    {
      name: "every mode with an empty list",
      spec: { code: [], spec: [], triage: [], feedback: [] },
    },
    { name: "absent key", spec: undefined },
    { name: "explicit null", spec: null },
  ]

  for (const testCase of cases) {
    it(`suppresses nothing (${testCase.name})`, () => {
      const set = normalizeDisabledSpec(testCase.spec)

      for (const agent of ["divisor-curator", "divisor-testing"]) {
        for (const mode of REVIEW_MODES) {
          expect(set.isDisabledForMode(agent, mode), `${agent} in ${mode}`).toBe(false)
        }
      }
    })
  }
})

describe("normalizeDisabledSpec() disabled in one mode not another", () => {
  it("suppresses the agent in code only when only code lists it", () => {
    // US2 acceptance-scenario-2 core: an agent disabled for one
    // mode still runs in every other mode.
    expectDisabledSet(normalizeDisabledSpec({ code: ["divisor-curator"] }), [
      { agent: "divisor-curator", mode: "code", want: true },
      { agent: "divisor-curator", mode: "spec", want: false },
      { agent: "divisor-curator", mode: "triage", want: false },
      { agent: "divisor-curator", mode: "feedback", want: false },
    ])
  })
})

describe("normalizeDisabledSpec() case-sensitive matching", () => {
  it("matches both arguments exactly, never case-insensitively", () => {
    // Case enforcement belongs to the schema and the validator
    // (FR-002), not the helper: wrong-case agents and modes simply
    // never match.
    expectDisabledSet(normalizeDisabledSpec(["divisor-curator"]), [
      { agent: "divisor-curator", mode: "code", want: true },
      { agent: "Divisor-Curator", mode: "code", want: false },
      { agent: "DIVISOR-CURATOR", mode: "triage", want: false },
      { agent: "divisor-curator", mode: "CODE", want: false },
      { agent: "divisor-curator", mode: "Code", want: false },
      { agent: "", mode: "code", want: false },
    ])
  })
})

describe("normalizeDisabledSpec() garbage input never suppresses", () => {
  const cases: readonly { readonly name: string; readonly spec: unknown }[] = [
    { name: "wrong top-level type: string", spec: "divisor-curator" },
    { name: "wrong top-level type: number", spec: 3 },
    { name: "wrong top-level type: boolean", spec: true },
    { name: "non-string flat entries", spec: [42, true] },
    { name: "null flat entry", spec: [null] },
    { name: "flat list of nulls", spec: [null, null] },
    { name: "mixed shape: map nested in flat list", spec: [{ code: ["divisor-curator"] }] },
    { name: "unknown mode key", spec: { codez: ["divisor-curator"] } },
    { name: "per-mode value not a list", spec: { code: "divisor-curator" } },
    { name: "per-mode value null", spec: { code: null } },
    { name: "non-string per-mode entries", spec: { code: [null, 42, true] } },
  ]

  for (const testCase of cases) {
    it(`suppresses nothing (${testCase.name})`, () => {
      const set = normalizeDisabledSpec(testCase.spec)

      for (const mode of REVIEW_MODES) {
        expect(set.isDisabledForMode("divisor-curator", mode), `mode ${mode}`).toBe(false)
      }
    })
  }

  it("never suppresses unknown modes, even for a flat-disabled agent", () => {
    const set = normalizeDisabledSpec(["divisor-curator"])

    for (const mode of ["", "CODE", "codez", "review", "full"]) {
      expect(set.isDisabledForMode("divisor-curator", mode), `mode ${JSON.stringify(mode)}`).toBe(false)
    }
  })
})

describe("normalizeDisabledSpec() YAML-decoded shapes", () => {
  // Production parsing goes through the injectable YamlParser seam
  // (Bun.YAML under the plugin runtime), which the Node-side vitest
  // run cannot load; this table pins the decoded-value contract with
  // the dev-only `yaml` package — the same value class (arrays,
  // plain objects, strings, null) the production parser produces. A
  // mismatch would silently no-op (garbage never suppresses), so the
  // contract is pinned by a real decode rather than hand-built
  // shapes alone.
  const cases: readonly {
    readonly name: string
    readonly document: string
    readonly queries: readonly DisabledQuery[]
  }[] = [
    {
      name: "flat list",
      document: "disabled:\n  - divisor-curator\n  - divisor-adversary\n",
      queries: [
        { agent: "divisor-curator", mode: "code", want: true },
        { agent: "divisor-adversary", mode: "feedback", want: true },
        { agent: "divisor-scribe", mode: "code", want: false },
      ],
    },
    {
      name: "per-mode map",
      document: "disabled:\n  code:\n    - divisor-curator\n  triage:\n    - divisor-scribe\n",
      queries: [
        { agent: "divisor-curator", mode: "code", want: true },
        { agent: "divisor-scribe", mode: "triage", want: true },
        { agent: "divisor-curator", mode: "spec", want: false },
        { agent: "divisor-scribe", mode: "code", want: false },
      ],
    },
    {
      name: "empty flat list",
      document: "disabled: []\n",
      queries: [
        { agent: "divisor-curator", mode: "code", want: false },
        { agent: "divisor-curator", mode: "feedback", want: false },
      ],
    },
  ]

  for (const testCase of cases) {
    it(`normalizes the decoded disabled value (${testCase.name})`, () => {
      const document = parse(testCase.document) as Record<string, unknown>

      expectDisabledSet(normalizeDisabledSpec(document.disabled), testCase.queries)
    })
  }
})
