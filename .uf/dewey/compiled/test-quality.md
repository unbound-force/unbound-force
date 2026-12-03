---
topic: test-quality
tier: draft
compiled_at: 2026-12-02T20:16:47Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-quality-20261028T231800-jay-flowers
  - test-quality-20261029T155633-jay-flowers
  - test-quality-20261104T144146-jay-flowers
---

# test-quality

## Distinguish rounding modes at boundaries

When a test claims to cover truncation or rounding, use inputs where candidate implementations produce different results, such as `free_bytes + 1023` and `free_bytes + 1024` for whole-KiB flooring [test-quality-20261028T231800-jay-flowers]. Monotonicity checks cannot distinguish `Math.floor`, `Math.round`, and `Math.ceil`, because all three are monotone [test-quality-20261028T231800-jay-flowers].

In `run-timeout.test.ts`, the “whole KiB above the free window” example used 179_200 bytes, leaving 113_664 bytes after subtracting the 65_536-byte free window—exactly 111 KiB [test-quality-20261028T231800-jay-flowers]. All three rounding modes produced 166_500 ms for that input, so a regression to `Math.ceil` passed the entire suite despite the documented flooring contract [test-quality-20261028T231800-jay-flowers].

## Assert fallback values, not just warnings

A degradation warning shows that a fallback path was taken, but it does not establish that the helper returned the correct fallback value [test-quality-20261029T155633-jay-flowers]. In review-dispatch, corrupting the review matrix makes `loadPolicies` throw during both limits resolution and per-run loading, so the run exits before persisting the derived window and the 600s fallback `base_ms` is never observable end to end [test-quality-20261029T155633-jay-flowers].

Assert the fallback value directly by exporting the helper for a unit test, or inject a stateful `loadPolicies` double that throws only on the first call so the downstream consumer can still succeed [test-quality-20261029T155633-jay-flowers].

## Check which entries survive truncation

When a cap keeps the first N entries of an ordered collection, asserting `toHaveLength(N)` and counting overflow warnings does not catch `slice(-N)` or other regressions that drop the earliest entries [test-quality-20261104T144146-jay-flowers]. Check the expected order-specific values at `[0]` and `[N-1]` in both the returned payload and the persisted artifact so the test also covers the write path [test-quality-20261104T144146-jay-flowers].

For the 512-proposal payload cap in `consolidate_dispatch` (RD-FR-054), PR 949 verified that 515 distinct 7-token proposals with pairwise Jaccard similarity of about 0.08 produced no deduplication merges, making the checks at `[0]` and `[511]` unambiguous [test-quality-20261104T144146-jay-flowers].
