import { readFileSync } from "node:fs"
import { fileURLToPath } from "node:url"

import { describe, expect, it } from "vitest"
import { parse } from "yaml"

import { KNOWN_REVIEWERS, parseReviewerManifest } from "../lib/reviewer-manifest.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

function yamlParser(text: string): unknown {
  return parse(text) as unknown
}

// The canonical reviewer-capabilities manifest: the same asset bytes
// the Go merge enrolls against through schemas.ShippedReviewers
// (internal/scaffold/assets/uf/reviewer-capabilities.yaml,
// specs/038 FR-010). The parity tests below pin the TS registry to
// these bytes so the Go and TS shipped sets cannot drift apart.
const CANONICAL_MANIFEST_PATH = fileURLToPath(
  new URL("../../internal/scaffold/assets/uf/reviewer-capabilities.yaml", import.meta.url),
)

describe("reviewer manifest registry integrity (RD-FR-069)", () => {
  // Design D5 (RD-FR-069): the manifest is the registry of shipped
  // reviewers and the matrix is the scheduling policy. The parser below
  // guards manifest-file integrity only; the planner-side twins of these
  // cases live in review-dispatch.test.ts under
  // "review matrix is source of truth (RD-FR-067/068/069)".

  it("parses a standard manifest with every KNOWN_REVIEWERS entry, regardless of the matrix (RD-FR-069)", () => {
    // parseReviewerManifest has no matrix parameter — (text, parser) is its
    // entire input surface — so no matrix state (a reviewer disabled in
    // every mode) can influence manifest-file integrity. Pin the arity so
    // adding a matrix channel to the parser re-opens this contract.
    expect(parseReviewerManifest).toHaveLength(2)

    const manifest = parseReviewerManifest(JSON.stringify(manifestFixture), jsonParser)

    expect(manifest.version).toBe(1)
    // Positive control: the standard fixture carries every shipped reviewer,
    // so the parse succeeds and returns the full registry.
    expect(manifest.reviewers.map((reviewer) => reviewer.agent).sort()).toEqual([
      "divisor-adversary",
      "divisor-architect",
      "divisor-curator",
      "divisor-envoy",
      "divisor-guard",
      "divisor-herald",
      "divisor-scribe",
      "divisor-sre",
      "divisor-testing",
    ])
  })

  it("throws missing known reviewer entry when the manifest file drops a known reviewer (RD-FR-069)", () => {
    // Matrix disablement never reaches this guard: divisor-testing removed
    // from the matrix keeps its manifest entry and parses cleanly. But the
    // manifest file itself edited to drop the entry must keep failing, so
    // the integrity guard is not weakened by the matrix-as-source-of-truth
    // change.
    const manifest = {
      ...manifestFixture,
      reviewers: manifestFixture.reviewers.filter((reviewer) => reviewer.agent !== "divisor-testing"),
    }

    expect(() => parseReviewerManifest(JSON.stringify(manifest), jsonParser)).toThrow(
      "missing known reviewer entry for divisor-testing",
    )
  })
})

describe("TS shipped set matches the canonical reviewer-capabilities manifest (specs/038 FR-010, T014)", () => {
  // The Go merge derives its candidate set from the canonical asset via
  // schemas.ShippedReviewers (internal/schemas) and pins it against the
  // embedded bytes (internal/scaffold/review_matrix_candidates_test.go);
  // the TS registry hardcodes the same personas in KNOWN_REVIEWERS.
  // These tests parse the canonical YAML with the dev-only `yaml`
  // package — the value class the production YamlParser seam produces —
  // and assert the two definitions are equal in both directions, so a
  // manifest edit that changes the merge surface fails on the Go side
  // and a table edit that diverges from the manifest fails here.

  it("pins KNOWN_REVIEWERS to the canonical manifest's entries", () => {
    const canonicalText = readFileSync(CANONICAL_MANIFEST_PATH, "utf8")
    const canonical = parse(canonicalText) as {
      version: number
      reviewers: Array<{ agent: string; capability: string; scopes: string[] }>
    }

    expect(canonical.version).toBe(1)

    const manifestAgents = canonical.reviewers.map((entry) => entry.agent).sort()
    expect(Object.keys(KNOWN_REVIEWERS).sort()).toEqual(manifestAgents)

    for (const entry of canonical.reviewers) {
      const known = KNOWN_REVIEWERS[entry.agent]
      expect(known, `KNOWN_REVIEWERS entry for ${entry.agent}`).toBeDefined()
      expect(known?.capability, `capability for ${entry.agent}`).toBe(entry.capability)
      expect(known?.scopes, `scopes for ${entry.agent}`).toEqual(entry.scopes)
    }
  })

  it("pins the review-capable subsets equal — the merge-candidate surface", () => {
    const canonicalText = readFileSync(CANONICAL_MANIFEST_PATH, "utf8")
    const canonical = parse(canonicalText) as {
      reviewers: Array<{ agent: string; capability: string; scopes: string[] }>
    }

    const manifestReviewCapable = canonical.reviewers
      .filter((entry) => entry.capability === "review")
      .map((entry) => entry.agent)
      .sort()
    const tableReviewCapable = Object.entries(KNOWN_REVIEWERS)
      .filter(([, reviewer]) => reviewer.capability === "review")
      .map(([agent]) => agent)
      .sort()

    expect(tableReviewCapable).toEqual(manifestReviewCapable)
  })

  it("parses the canonical manifest YAML through the production parser", () => {
    const canonicalText = readFileSync(CANONICAL_MANIFEST_PATH, "utf8")
    const manifest = parseReviewerManifest(canonicalText, yamlParser)

    expect(manifest.version).toBe(1)
    expect(manifest.reviewers.map((reviewer) => reviewer.agent).sort()).toEqual(
      Object.keys(KNOWN_REVIEWERS).sort(),
    )
  })
})
