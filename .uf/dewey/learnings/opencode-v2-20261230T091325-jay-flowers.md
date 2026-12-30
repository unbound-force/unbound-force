---
tag: opencode-v2
author: jay-flowers
category: pattern
created_at: 2026-12-30T09:13:25Z
identity: opencode-v2-20261230T091325-jay-flowers
tier: draft
as_of: "unbound-force@5b5389216dd8f1d513b0e436b9d6d92ea7b97104"
evidence:
  - "openspec/changes/phase-1-port-uf-finale-to-run-on-opencod/design.md"
  - "scripts/opencode-v2-bun-probe.sh"
  - ".opencode/plugins/uf-finale/index.ts"
  - ".uf/artifacts/bun-probe/fr-013-recheck.txt"
---

OpenCode v1+v2 dual-entry plugin port pattern (proven on uf-finale, 2026-12-30): default export `{ ...Plugin.define({ id, setup }), server() }` with the tool logic in shared core functions; v1 adapter registers via `tool()` with zod args, v2 adapter via `ctx.tool.transform` with JSON Schema built per-tool through zod 4 `z.toJSONSchema()`; result envelopes wrap as `content` on v2 vs `output` on v1, and `directory` must be captured at setup time once per context shape. `Bun.spawn` works inside the v2 plugin runtime (Bun 1.4.4 under @opencode/cli@2.6.6), so direct gh subprocess spawns can be kept when a pinned probe (scripts/opencode-v2-bun-probe.sh) verifies it. The v1 suite runs unchanged; a sibling *-v2.test.ts drives a fake V2 Context (location.directory, signal, sessionID, messageID) through the v2 adapter with a gh-spawn mock and vi.mock("node:fs"). The scaffold mirror under internal/scaffold/assets/opencode/ must be overwritten byte-identical in the same change.
