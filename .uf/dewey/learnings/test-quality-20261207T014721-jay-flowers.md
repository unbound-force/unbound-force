---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:47:21Z
identity: test-quality-20261207T014721-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

When deterministic logic is duplicated as Go + TypeScript twins, only add the package to coverage-gate.json after a real Go consumer imports it; otherwise the gate reports green on dead code while the shipped TS plugin path ships untested — false assurance. Enforce single DRY path per tasks.md 3.1: either delete the unconsumed Go mirror and test the TS twin that the uf.review-pr/uf.address-feedback runtime actually executes, or wire the Go package into a real Go consumer and remove the TS duplication.
