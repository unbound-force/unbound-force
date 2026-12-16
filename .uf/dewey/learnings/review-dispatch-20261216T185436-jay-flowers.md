---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-16T18:54:36Z
identity: review-dispatch-20261216T185436-jay-flowers
tier: draft
as_of: "unbound-force@0d3eeda9e3c57dfc6f9bcd0b3a1d02fc7e12c84e"
---

When a planner default flips from caller-supplied to policy-supplied (review-dispatch's augment now following the matrix's risk_augmentation.enabled), every test that omits the input starts crossing the new path silently. The profileDiff heuristic flags .github/workflows/, cmd/, internal/, and secret|token|key paths as security-sensitive, so planner-calling integration fixtures using those paths (plugin-integration, golden PLAN_SITES) began planning risk-augmentation runs with no test change — they pass only because their assertions are count-agnostic. Tests that assert exact run inventories must pin the input explicitly (the scope-selection test's augment: false pin); absence assertions need a status==='ready' liveness check to avoid passing vacuously on failed plans; and the registered-tool args schema needs its own coverage, because direct calls to the exported planner bypass the tool schema where the old .default(false) lived — reintroducing that default there reverts the fix with the whole suite green.
