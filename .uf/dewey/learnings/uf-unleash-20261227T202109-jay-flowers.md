---
tag: uf-unleash
author: jay-flowers
category: gotcha
created_at: 2026-12-27T20:21:09Z
identity: uf-unleash-20261227T202109-jay-flowers
tier: draft
as_of: "unbound-force@e2d69cf22c7ec730f8e56d3a8effeaf0992b0ea1"
evidence:
  - ".opencode/commands/uf.review-council.md"
  - "internal/scaffold/"
---

In a /uf.unleash session that is itself a delegated child (spawned via uf_delegate_command from an orchestrator), the gaze-reporter agent cannot be invoked through the Task tool — the spawn fails with "Subagent depth limit reached (1)". Pre-flight Phase 1b Gaze quality analysis is conditional and informational, so the correct fallback is to run the deterministic analyzer directly (gaze report ./... --format=markdown --sections=crap,quality --coverprofile=coverage.out) and use its output as the Gaze Report; never block the review dispatch on the unavailable subagent, and record the fallback in the pre-flight results.
