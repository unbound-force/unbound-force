---
tag: deterministic-execution
author: jay-flowers
category: pattern
created_at: 2026-12-07T03:47:05Z
identity: deterministic-execution-20261207T034705-jay-flowers
tier: draft
as_of: "unbound-force@bf1b77c27694f3800da0435618dfc9c1b1628339"
---

Deterministic review-thread handoff extracted to single TS lib (.opencode/lib/review-threads.ts) behind intent-level plugin tools that derive authenticated user themselves (gh api user) and return global unresolved count in one call. Collapsing the prose chain into one tool (DE-005) and registering per-tool locks (registration-surface.test.ts) prevents the prior CRITICAL where factories existed but were never wired to server() tool map.
