---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-16T18:54:32Z
identity: review-dispatch-20261216T185432-jay-flowers
tier: draft
as_of: "unbound-force@0d3eeda9e3c57dfc6f9bcd0b3a1d02fc7e12c84e"
---

plan_review_dispatch's `augment` argument is suppress-only, not a bidirectional override: addAugmentation independently gates on `matrix.risk_augmentation?.enabled !== true` regardless of the requested flag, so an explicit `augment: true` is equivalent to omission and cannot force augmentation when the matrix disables it (pinned by the test "does not augment on augment: true when the matrix disables it"); explicit `augment: false` suppresses a matrix-enabled policy; `--full` panels never augment. The PlanInputSchema comment "An explicit boolean overrides the matrix for this plan" and the dispatch-advisor table row "pass a boolean only to override it for one plan" overstate the true direction; the SKILL.md paragraph ("unless the caller passes `augment: false`") is the accurate wording.
