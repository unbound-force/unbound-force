# Contract: Plugin Dual-Entry (FR-007, FR-009)

**Status**: Phase 1 contract — enforced by `make plugin-test` drift + per-PR CI both-leg gate.
**Version**: 1 (tied to pin `2.6.6`; revisit on each FR-013 bump for plugin API stability).

## Producer

`.opencode/plugins/{invoke-agent,uf-finale,uf-workflow,review-dispatch}/index.ts` + `internal/scaffold/assets/opencode/package.json`.

## Shape

Every plugin MUST export exactly:

```ts
export default {
  ...Plugin.define({ id: "<plugin-id>", setup }),
  server() { /* v1 path — unchanged, >=1.18.29 reads this */ },
}
```

- `Plugin` from `@opencode/plugin` v2 SDK (also keep `@opencode-ai/plugin` v1 SDK in `package.json` until `support/v1` archived).
- `tool()` (v1) wraps zod schemas; `ctx.tool.transform` (v2) wraps `z.toJSONSchema()` output — JSON Schema is derived from the same zod object, never hand-written.
- Shared cores under `.opencode/lib/` — runtime-agnostic (no `opencode` import), injected domain client `{ prompt, wait, context, ... }` for v2-path tests.
- v2 registers `ctx.location.directory` at `setup` start for relative-path tools; result surface is `content` (v2) vs `output` (v1) with a thin adapter.

## Consumers

- v1 binary `>=1.18.29` — reads `server()`, ignores `define/setup`.
- v2 binary — validates `define({ id, setup })`, ignores `server()`.
- `.opencode/lib` refactor consumers (each port phase PR) + CI load probe (#800).

## Acceptance

- `make plugin-test` passes on checkout: both v1-path (`server()` with fake client) and v2-path (`ctx` with `prompt/wait/context` fake) green.
- CI #800 load probe: after `npm install --no-package-lock`, `node --check` against v2 loads each plugin and its declared tool list (named not-passing: `pending: <plugin> — expected` for not-yet-ported). No model calls.
- `make plugin-test` coverage stays `>=94%` statements on every port PR (FR-005 governance; #780 to move).
- Scope: `Bun.spawn`, `Bun.YAML`, `createBunYamlParser` stay (R7); v2 executor handles `session.prompt` non-block + `finish:"error"` + synthetic parent guard (FR-011).

