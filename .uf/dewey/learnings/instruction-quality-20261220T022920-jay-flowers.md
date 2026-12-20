---
tag: instruction-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-20T02:29:20Z
identity: instruction-quality-20261220T022920-jay-flowers
tier: draft
as_of: "unbound-force@9ce229d33dd023875b9987d36a1d9c444ea8f2a6"
---

Planner-contract prose that keys behavior to \"the dispatched mode\" resolves through the command-mode→matrix-mode normalization map, and the map must be documented for every renaming command mode, not just the obvious one. In unbound-force the review matrix is schema-closed to code/spec/triage/feedback while dispatch command modes include `specs` and `test`; the planner normalizes specs→spec and test→code before the membership gate. The dispatch-advisor skill documented only specs→spec in its Inputs section, so a test-mode reader of \"not listed for the dispatched mode in the review matrix\" consults a nonexistent `test` matrix key and mispredicts divisor-testing as skipped when it is scheduled via advisor.code. Precedent: PR #1634 (review-matrix-source-of-truth), where the golden-test fixture needed a code comment to explain the mapping the skill omits.
