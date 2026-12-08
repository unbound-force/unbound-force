---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-08T14:14:04Z
identity: determinism-20261208T141404-jay-flowers
tier: draft
as_of: "unbound-force@c1f8768753a30b66b8588be4874ed4f02447837b"
---

tool-inventory --seams classifies test files by name: registration-surface.test.ts reads as the registration layer, golden output-shape files as output-shape, and everything else as 'other'. A stateful integration suite (observed: .opencode/test/review-threads.test.ts in unbound-force PR #1402) therefore reports its tools as missing output-shape and round-trip layers even when it asserts tool output envelopes field-by-field and mutates shared state that later queries read back. DE-007 Step 2 must read the changed test file before reporting: the MUST is that the three seam layers (registration surface, documented output shape, write→read round-trips) are verified in the increment, not that the verification lives in the canonically-named Layer 2/3 files. Corollary for feedback triage: a reviewer's 'no regression test' claim against a prose→tool migration should be checked against the three layers first — the conceded residue is usually branch depth through a composition path (MEDIUM follow-up), not an absent seam (CRITICAL).
