## Why

This change ports `uf-finale` to one package that
runs on OpenCode v1 and v2 (issue #1851). It is the
first plugin port of wave 1a's Phase 1 after
invoke-agent's proof-of-pattern (PR #1702, issue
#1850 re-landing it) and the v2 CI leg (#800,
`plugin-tests-v2`).

`main` keeps working on v1 today — committed
config stays v1-shaped per spec 039 D1 — but
`uf setup` installs the latest opencode unpinned
and any machine that runs it already receives v2.
Without a port, `uf-finale`'s nine tools
(`uf_finale_*` plus the workflow helpers it shares)
are absent on v2: scaffolded workflows cannot start
there (the #962 failure class, now generalized).

The current `uf-finale` is 1,455 lines on `main`
(2026-12-29) and uses `Bun.spawn` in two places for
its `gh` subprocesses. #714's technical reference
and spike #798 record the v2 shape — `Bun.spawn`
still works inside v2 plugins (R7 on 2.7.0) — but
#798 left it unverified whether the plugin runtime
remains Bun, so the design must verify or abstract
it. This change mirrors the pattern proven with
invoke-agent (PR #1702): tool cores as shared
functions, thin adapters (`tool()` + zod on v1,
`ctx.tool.transform` + JSON Schema via
`z.toJSONSchema()` on v2), result shape `output` vs
`content`, and `abort` vs `signal` plus captured
`directory`.

Governance belongs to `specs/039-opencode-v2-
migration` (the strategic spec of record; its
tracking issue #799 is closed while the spec file
still carries Status: Draft). This change
implements its FR-007..FR-011, FR-012..FR-015,
and the v2 pin discipline, not its own competing
spec. Epic rules from #1854 apply:
`main` stays v1-shaped until cutover, pins follow
AGENTS.md Gatekeeping, each PR names the v2 version,
and a PR touching the council's plugins or
`.opencode/lib` is reviewed from a stable checkout.

## What Changes

- Port `.opencode/plugins/uf-finale/index.ts` to
  the dual entry
  `{ ...Plugin.define({ id, setup }), server() }`.
  v1 (>= 1.18.29, satisfied by pinned 1.19.0) reads
  `server()`; v2 reads `define` + `setup`. Tool
  cores become shared callables; only thin adapters
  differ.
- Introduce or extend the shared `v2` executor
  surface already landed with invoke-agent
  (`agent-executor-v2`, shared `executor-watchdog`)
  if needed for the two `Bun.spawn` sites, or verify
  that `Bun.spawn` and `Bun.YAML` remain present on
  the pinned v2. Replace or shim `Bun.spawn` when the
  runtime lacks it — the design records how it was
  verified.
- Add the v2 SDK pin `@opencode/plugin` 2.6.6
  alongside `@opencode-ai/plugin` 1.19.0 and zod
  4.6.6 in both `.opencode/package.json` and its
  scaffold mirror
  `internal/scaffold/assets/opencode/package.json`
  per spec 039 FR-014, with provenance recorded
  and rollback as revert.
- Mirror the ported plugin under the scaffold assets
  in the same PR so `uf init` emission stays in sync
  (the CI v2 leg already asserts it).
- Cover the v2 path with tests matching the v1
  suite: the existing v1 tests pass unchanged, v2-
  path tests exercise `setup()` with a fake `ctx`
  (fakes for `gh`, `git`, filesystem, and `Bun`
  subprocesses), and the plugin loads in a pinned
  v2 binary with its full tool list present.
- Keep the 94% statements coverage floor
  (`.opencode/vitest.config.ts`) green — `make
  check` passes, and the v2 CI leg (#800) passes
  for this plugin.

## Capabilities

### New Capabilities

- None. This is a port within existing
  capabilities.

### Modified Capabilities

- `uf-finale`: Nine finale tools now expose both
  the v1 `server()` and v2 `define`+`setup` entries
  from one package, with shared cores and thin
  adapters; `Bun.spawn` sites are verified or
  abstracted for v2.
- `scaffold`: Asset mirror of `uf-finale` stays
  byte-aligned with the live plugin so re-
  scaffolded repos gain the port.
- `opencode-plugins`: Dependency set gains the
  pinned v2 SDK `@opencode/plugin` 2.6.6 (exact)
  alongside 1.19.0 per D1/FR-014.

### Removed Capabilities

- None.

## Impact

- **Files modified**:
  - `.opencode/plugins/uf-finale/index.ts` — split
    into shared cores + v1 `tool()` + v2
    `transform` adapters; dual export; `Bun.spawn`
    verified or shimmed.
  - `.opencode/lib/*` — minimal helpers only if
    needed to share `Bun.spawn` abstraction or gh-
    execution plumbing; no behavioral change on v1.
  - `.opencode/package.json` and
    `internal/scaffold/assets/opencode/package.json`
    — keep `@opencode/plugin` 2.6.6 exact (already
    present from the invoke-agent port; adopt the
    1.2 re-resolution if it moves), keep effect
    4.1.0, document pin provenance.
  - `internal/scaffold/assets/opencode/plugins/uf-
    finale/index.ts` — mirrored port.
  - `.opencode/test/uf-finale*.test.ts` — new or
    extended v2-path tests; v1 tests untouched.
  - `scripts/opencode-v2-bun-probe.sh` — new probe
    script (task 1.3) that verifies the Bun
    runtime on the pinned v2 binary.
  - `CHANGELOG.md` if user-facing (port is
    infra-only, but assessed per docs gate).
- **Expected deltas (DE-004)**:
  - `.opencode/plugins/uf-finale/index.ts`:
    ~1,455 → ~1,650 lines (+~200 for the dual
    export, v2 adapters, and single-source zod
    schemas; cores unchanged); the scaffold
    mirror carries the identical delta.
  - `scripts/opencode-v2-bun-probe.sh`: new,
    ~60 lines.
  - `.opencode/test/uf-finale-v2.test.ts` (or
    sibling): new, ~350-450 lines of v2-path
    seam tests.
  - Both `package.json` files: 0 lines unless
    task 1.2 re-resolves the pin.
- **Behavioral**: v1 `server()` path unchanged;
  v2 `setup()` path registers identical tool names
  with JSON Schema input and `content` output.
  Council and finale workflows work on either major.
- **Risk**: Low. Dual entry is proven
  (invoke-agent). Isolation per FR-015 and council
  review from a stable checkout (FR-004/#1854)
  gate it. Council approval does not skip v2 checks.

## Constitution Alignment

Assessed against the Unbound Force org constitution
v1.4.0.

### I. Autonomous Collaboration

**Assessment**: PASS

The ported plugin publishes the same artifact
contract on both majors — tool envelopes with
`status`/`data` and provenance. No new runtime
coupling is introduced; consumers read files and
envelopes, not live plugin state. The v2 leg
publishes its own CI artifact, joined only at
`CI OK`.

### II. Composability First

**Assessment**: PASS

The plugin remains independently installable on
either major. No mandatory dependency on other
plugins is added; shared lib helpers are optional
reuse, not a hard prerequisite for standalone use.
The suite runs with no real runtime via fakes on
both paths.

### III. Observable Quality

**Assessment**: PASS

Machine-parseable output is preserved (JSON
envelopes, vitest text-summary, coverage report).
The coverage floor stays governance-controlled
(#780). Provenance (v1 vs v2 pin, tool names) is
named in every PR. The v2 load check asserts tool
reachability rather than just registration.

### IV. Testability

**Assessment**: PASS

Both paths are testable in isolation without
external services: v1 via `server()` with fake
clients, v2 via `setup()` with a fake `ctx`
carrying `location.directory` and a domain-shaped
`session` (`prompt`/`wait`/`context` not needed
here — `gh` subprocesses are faked). Contract
coverage keeps the 94% floor.

### V. Security by Default

**Assessment**: PASS

Exact pins are enforced (Gatekeeping); no mutable
tags. `Bun.spawn` sites keep the shell-free
argument-array form. Originating-issue handling
keeps the branch-scoped state already present. No
privilege escalation or secret disclosure is added;
file permissions follow existing fixtures (0o600
temp files).

### VI. Deterministic Execution

**Assessment**: PASS

Any new mechanics (Bun abstraction, `originating_
issue` threading) live in executable libs with
tests; command prose is not the mechanism of
record. Output is tool-rendered (JSON envelopes,
CI logs). Decision-point examples are preserved
where workflows consume them.

## Open Questions

None open. The two questions raised at drafting
time are closed by design: (a) which v2 binary
proves the Bun runtime fact — task 1.3's
`scripts/opencode-v2-bun-probe.sh` runs on the
1.2 re-resolved pin and its captured output is the
039 FR-013 re-check; (b) whether the two
`Bun.spawn` sites need a shared `gh`-tolerant
extraction now or only after a third consumer —
D3's third-consumer rule (R4) decides it either
way.
