---
tag: ci-wiring
author: jay-flowers
category: gotcha
created_at: 2026-12-30T01:11:48Z
identity: ci-wiring-20261230T011148-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
evidence:
  - "dewey:.opencode/lib/plugin-load-check.ts"
  - "dewey:.opencode/lib/tool-inventory.ts"
  - "session:scratch-run 1 ported, 0 unported, 0 broken, 1 failure(s) EXIT=1"
---

plugin-load-check.ts parseRegistry anchors on the FIRST `tool: {` in comment-stripped plugin source. A v2 port (or scratch fixture) that writes a typed setup context like `context as { tool: { transform: ... } }` BEFORE the v1 registry line makes findRegistryStart anchor on the type annotation, the registry parse returns zero entries, and classify() fails the plugin as "no parseable v1 tool registry" (exit 1). The failure is fail-closed, never a silent pass, but a correctly ported plugin would be flagged broken. Port PRs (invoke-agent re-land, #1850) must either keep any `tool:` type-annotation text after the registry line or avoid the literal `tool: {` token in types (e.g. untyped setup params, as the unit-test fixtures do).
