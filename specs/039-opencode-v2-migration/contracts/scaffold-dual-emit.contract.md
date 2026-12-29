# Contract: Scaffold Dual-Emission (FR-018, #801)

**Status**: Phase 2 contract — enforced by scaffold drift tests asserting both shapes.
**Version**: 1

## Producer

`internal/scaffold/{scaffold.go,plugin_manifest_merge_test.go,...}` + `internal/scaffold/assets/opencode/package.json` (+ `plugin-package-provenance.json` with `dist.integrity` + git head).

## Trigger

`uf init` (or `replicator init` / `gaze init` / `vibe-check init` per FR-026) sniffs the local `opencode --version` at runtime. No flag — flag is opt-in only for the installer (FR-019); scaffold must work without one.

## Emission

| Host major | `opencode.json` shape | Package assets | Other emits |
|------------|-----------------------|----------------|-------------|
| v1 | v1-shaped (`plugin` entries as file paths, legacy `mcp` nesting) | `@opencode-ai/plugin@1.19.0` + zod `4.6.6` | As today |
| v2 | v2-native (`plugin` as directory entries, `mcp.servers` nesting, `permissions` array, `experimental.todo: true`, `external_directory` ask rule compensating for default-allow) | `+ @opencode/plugin@2.6.6` (+ `effect@4.1.0`) | Probe resolves v2-native tool definitions |

Downstream: individual-file plugin paths upgraded to directory entries idempotently (no duplicate registration).

## Consumers

Downstream org-internal repos in FR-026 inventory (14), plus any checkout where `opencode --version` resolves v2 (the #962 class — "scaffolded workflow cannot start on v2 because its plugin tools were absent").

## Acceptance

- Drift tests assert both emission shapes (v1-shape vs v2-native) per invocation path; provenance probe resolves tool definitions under v2.
- Neither emission path disturbs a pinned binary (FR-019): scaffold is write-only to the target repo.
- Re-scaffold on both majors: agents/commands/skills/plugins/MCP load + one real command works; Go tests run on the re-scaffold PR (Gaze skips them, gaze#596).

