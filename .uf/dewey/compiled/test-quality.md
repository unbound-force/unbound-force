---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - test-quality-20261028T231800-jay-flowers
  - test-quality-20261029T155633-jay-flowers
  - test-quality-20261104T144146-jay-flowers
topic: test-quality
---

## test-quality-20261028T231800-jay-flowers

Calibration examples with exactly-integral arithmetic do not pin flooring semantics. In run-timeout.test.ts, the 'whole KiB above the free window' example used 179_200 bytes: 179_200 - 65_536 = 113_664 = exactly 111 KiB, so Math.floor, Math.round, and Math.ceil all produce the same 166_500 ms — the documented whole-KiB flooring contract was unpinned, and a regression to Math.ceil passed the whole suite. When a test name claims to cover truncation/rounding behavior, include boundary inputs where the candidate implementations disagree (e.g., free_bytes + 1023 vs free_bytes + 1024); monotonicity loops cannot discriminate rounding modes either, since floor/round/ceil are all monotone.

## test-quality-20261029T155633-jay-flowers

A load-or-degrade helper's fallback VALUE cannot be pinned end-to-end when the same corruption that triggers the degrade also kills the downstream consumer. In review-dispatch, corrupting the review matrix makes loadPolicies throw for both limits resolution and per-run loads, so degraded runs exit before persisting a derived window — tests can assert the degradation warning but never observe the 600s fallback base_ms. Signal-only degradation tests leave catch-branch regressions (wrong limits returned) invisible. Pin the catch branch directly: export the helper for unit testing, or inject a stateful loadPolicies double that throws only on the first call so the degraded path is exercised while the consumer still succeeds.

## test-quality-20261104T144146-jay-flowers

Cardinality-only assertions do not pin a truncation's retention policy. When a bound keeps "the first N" of an ordered collection (e.g. consolidate_dispatch's 512-proposal payload cap, RD-FR-054), a test asserting only toHaveLength(N) plus overflow-warning counts passes against slice(-N) or front-dropping regressions that silently discard the earliest entries. Pin the policy with first/last spot checks — element [0] and [N-1] carry the collection-order sentinel values — on both the returned payload and the persisted artifact, so the write path is pinned too. Verified on PR 949: the overflow test's 515 distinct 7-token proposals (pairwise Jaccard ~0.08, no dedup merges) make [0]/[511] checks unambiguous.

