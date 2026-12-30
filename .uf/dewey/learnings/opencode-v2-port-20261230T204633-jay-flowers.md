---
tag: opencode-v2-port
author: jay-flowers
category: pattern
created_at: 2026-12-30T20:46:33Z
identity: opencode-v2-port-20261230T204633-jay-flowers
tier: draft
as_of: "unbound-force@08ef85d69433bbe90c2fa32f68fe937451ab3405"
evidence:
  - ".opencode/plugins/review-dispatch/index.ts"
  - ".opencode/lib/gh-spawn.ts"
  - ".opencode/lib/model-matrix.ts"
  - "schemas/review-dispatch/v1.2.0.schema.json"
  - "openspec/changes/port-review-dispatch-v1-v2/specs/review-dispatch/spec.md"
  - "unbound-force#1853"
  - "unbound-force#1854"
---

OpenCode v1+v2 plugin port pattern, proven on review-dispatch (issue #1853, epic #1854 Phase 1, commit 08ef85d6, spec 039 FR-009): one package keeps a shared zod-validated tool registry as the single behavioral truth (buildReviewDispatchRegistry, 26 tools, content envelopes identical on both majors); per-major entries stay thin — default export `{ ...Plugin.define({ id, setup }), server() }` where v1 server() comes from @opencode-ai/plugin 1.19.0 and v2 define+setup from @opencode/plugin 2.6.6 routes ctx.tool.transform to the same handlers via data-driven registration (z.toJSONSchema inputs). Runtime-coupled surface (Bun.spawn, gh CLI) moves into a runtime-agnostic lib seam (gh-spawn.ts: argument-array spawns only, log-drain helper, zero shell text) so both majors and all tests share one core. Existing v1 test suites run unchanged; v2 seam tests run with no real runtime. Dispatch artifacts record opencode_version via an additive schema bump (review-dispatch v1.1.0 → v1.2.0) so field-outcomes can attribute runs per major. Scaffold mirrors under internal/scaffold/assets/opencode/ must land byte-identical in the same PR, registered in expectedAssetPaths plus the drift test table and count comment. Port order per spec 039 FR-008; temperature on v2 travels through a context session hook (SessionDomain.hook('context') writing SessionRequestOptions.temperature, scoped to primary requests) — review-dispatch established that pattern for the fleet.
