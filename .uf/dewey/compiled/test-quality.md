---
topic: test-quality
tier: draft
compiled_at: 2026-12-01T21:41:35Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-quality-20261028T231800-jay-flowers
  - test-quality-20261029T155633-jay-flowers
  - test-quality-20261104T144146-jay-flowers
---

# test-quality

## Choose inputs that distinguish rounding modes

When a test claims to cover flooring or truncation, use inputs where `Math.floor`, `Math.round`, and `Math.ceil` disagree. For a whole-KiB threshold, test `free_bytes + 1023` (zero whole KiB above the free window) and `free_bytes + 1024` (one whole KiB). Monotonicity checks cannot distinguish the three rounding modes because all three are monotone. [test-quality-20261028T231800-jay-flowers]

In `run-timeout.test.ts`, the “whole KiB above the free window” example used `179_200` bytes. Subtracting the `65_536`-byte free window leaves `113_664` bytes, exactly 111 KiB. All three rounding modes therefore yielded `166_500` ms, and a regression from `Math.floor` to `Math.ceil` passed the entire suite. [test-quality-20261028T231800-jay-flowers]

## Assert fallback values, not just degradation warnings

A warning proves the degrade branch ran, not that it returned the right value. In `review-dispatch`, corrupting the review matrix makes `loadPolicies` throw both during limits resolution and during per-run loading. The run exits before persisting a derived window, so the test can observe the warning but not the fallback `base_ms` of 600 seconds. [test-quality-20261029T155633-jay-flowers]

To verify the fallback value, export the helper and unit-test its catch branch directly, or inject a stateful `loadPolicies` double that throws only on the first call. The latter triggers the fallback while allowing the downstream consumer to succeed. [test-quality-20261029T155633-jay-flowers]

## Assert which entries survive truncation

When a cap retains the first `N` entries of an ordered collection, asserting only the retained length and overflow-warning counts cannot catch `slice(-N)` or another regression that drops the earliest entries. Check the expected sentinel values at indices `0` and `N - 1` in both the returned payload and the persisted artifact so the test covers the write path as well. [test-quality-20261104T144146-jay-flowers]

For `consolidate_dispatch`’s 512-proposal payload cap (RD-FR-054), PR 949 verified that the overflow fixture’s 515 distinct seven-token proposals had pairwise Jaccard similarity of about 0.08 and did not merge during deduplication, making the checks at indices `0` and `511` unambiguous. [test-quality-20261104T144146-jay-flowers]
