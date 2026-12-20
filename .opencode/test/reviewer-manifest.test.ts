import { describe, expect, it } from "vitest"

import { parseReviewerManifest } from "../lib/reviewer-manifest.js"
import manifestFixture from "./fixtures/review-dispatch/manifest.json"

function jsonParser(text: string): unknown {
  return JSON.parse(text) as unknown
}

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
