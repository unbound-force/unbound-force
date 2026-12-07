---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:24:46Z
identity: determinism-20261207T002446-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

A DE-007 seam-verification task that names the three layers (registration surface, documented output shape, write→read round-trips) but names no test files, split, or targets can be checkbox-marked complete while the seams ship unverified — and when the registration-surface test enumerates the registry dynamically, never-registered plugin tool factories stay invisible to green CI (observed on PR 1402: three unregistered factories plus a 439-line untested TS lib, all tasks [x], CI green). Pair every seam-verification task with Principle IV's coverage-strategy requirements — named test files, unit/integration/e2e split, coverage floors such as the 94% plugin-suite statements floor — so "complete" is falsifiable at checkbox time. DE-007's completion rule (seam tests absent ⇒ increment not complete) and MP-019 (complete only when the task's own verification passes) are only enforceable when the plan states what verification consists of.
