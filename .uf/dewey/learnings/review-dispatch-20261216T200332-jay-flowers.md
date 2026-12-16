---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-16T20:03:32Z
identity: review-dispatch-20261216T200332-jay-flowers
tier: draft
as_of: "unbound-force@48ba726c4779f65b9d283fad40b6645e3b0cebd1"
---

When a planner input's default moves from a hardcoded caller constant to a policy-file setting, re-derive every prose copy of that input's contract from the code's pinned truth table, not from the design intent. review-dispatch's `augment` (PR #1562, issue #1561) is suppress-only: omitted input follows the review matrix's `risk_augmentation.enabled`; explicit `false` suppresses matrix-enabled augmentation for one plan; explicit `true` is a silent no-op against a disabled matrix — `addAugmentation` hard-gates on the matrix flag independently of the resolved request, while the plan still reports `augmentation_requested: true` with zero augmented runs. Symmetric phrasing ("an explicit boolean overrides the matrix", "pass a boolean only to override it for one plan") in the dispatch-advisor SKILL.md Inputs table and the PlanInputSchema comment promised a force-enable that the PR's own pinned test ("does not augment on augment: true when the matrix disables it") disproves. Policy-owned enablement with caller-owned suppression is asymmetric by design; every prose copy must state the asymmetry.
