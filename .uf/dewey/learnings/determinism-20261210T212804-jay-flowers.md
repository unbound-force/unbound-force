---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-10T21:28:04Z
identity: determinism-20261210T212804-jay-flowers
tier: draft
as_of: "unbound-force@9a196997fcbf2dd9cda8718e25167a9f82781e30"
---

tool-inventory --seams classifies test layers by file convention (registration-surface / golden-output-shape / round-trip vehicles), so an increment that pins the same substance in a differently-named suite — e.g. review-pr-headless.test.ts's registered-surface executions, deep-equal documented-field pins, and render→parse plus file write→read round trips for render_review_findings/write_review_result/resolve_review_mode/assess_prior_review_staleness (PR #1442) — still reports those layers in `missing` for every changed tool. The `missing` list is evidence, not a verdict: before reporting DE-007 as absent seams (CRITICAL), read the referencing `layer: "other"` tests for substance; when the pins exist, report the unregistered placement as seam-evidence-layer debt (MEDIUM: extend the golden site registry or the inventory's layer mapping so --seams reports honestly) instead of blocking the change.
