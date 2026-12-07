---
tag: testing
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:29:00Z
identity: testing-20261207T012900-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Deterministic security-resilience helpers that enforce privilege boundaries (allowlist validation, human/ownership guards, fail-closed pagination, 404/422 no-op) must have matching vitest suites with injected fake gh executors in both runtimes — Go tests alone do not cover TypeScript gh integration, pagination bounds, or text-fallback branches, and a 94% statements floor does not fail on never-imported modules. Header claims of 'tested in both' should be verified by direct import existence.
