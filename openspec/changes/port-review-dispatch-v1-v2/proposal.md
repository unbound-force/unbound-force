## Why

This change ports `review-dispatch` to one package that
runs on OpenCode v1 and v2 (issue #1853). It is the
fourth and final plugin port of wave 1a's Phase 1
after invoke-agent's proof-of-pattern (PR #1702,
issue #1850), uf-finale (issue #1851), and
uf-workflow (issue #1852) — all tracked under epic
#1854 (spec `039-opencode-v2-migration`).

`main` keeps working on v1 today — committed config
stays v1-shaped per spec 039 D1 — but `uf setup`
installs the latest opencode unpinned and any
machine that runs it already receives v2. Without a
port, `review-dispatch`'s 20 tool registrations (and
its dispatch council that underpins every PR review)
are absent on v2: `/uf.review-council`,
`/uf.review-pr`, `/uf.triage-issue`, and
`/uf.address-feedback` cannot start there (the #962
failure class, now generalized to the council itself).

The current `review-dispatch` is 14,118 lines on
`main` (2026-12-29) — the largest plugin and the one
that carries the deepest runtime semantics:
`Bun.spawn` subprocess calls (13 sites plus the
shared `Bun.YAML` parser), the `agent-executor`
child-session lifecycle, model-matrix resolution with
`temperature`, the dispatch artifact envelope, the
feedback-triage join, and the field-outcomes
consumers. #714's line figure is stale. The prior
ports (PR #1702, uf-finale, uf-workflow) already
established the shared lib machinery — `agent-
executor-v2`, `executor-watchdog`, `run-timeout`,
delegation budget, review-diff manifest/probe — but
review-dispatch is the first consumer that exercises
all of them together plus its own gh-CLI surface.

This port follows the proved dual-entry pattern: tool
cores as shared functions, thin adapters (`tool()` +
zod on v1, `ctx.tool.transform` + JSON Schema via
`z.toJSONSchema()` on v2), result shape `output` vs
`content`, and `directory` captured at setup. The
dispatch artifact keeps its existing consumers
readable and gains one additive field (the OpenCode
major) so outcomes can be split by version. The Bun
surface stays per spike R7 / 039 FR-011: Bun remains
present in the v2 plugin runtime, so `Bun.spawn` and
`Bun.YAML` are verified rather than replaced. Where v2
does not yet send agent `temperature`, the port sets
it through the `context` session hook or a model
variant and tests that the request carries it. The
artifact mirror under
`internal/scaffold/assets/opencode/` is updated in the
same PR so `uf init` emission stays in sync.

Governance belongs to `specs/039-opencode-v2-migration`
— the merged strategic spec of record: Phase 0 is
complete per its FR-003 (the spec and the spike
findings are merged), decisions D1–D5 are locked per
its FR-002, and execution is tracked in epic #1854
per its FR-001, never by editing the spec's
requirements mid-flight. The spec's `Status: Draft`
header line is stale metadata shared with other
completed strategic specs (035–037); promoting it is
the strategic tier's own follow-up, out of this
tactical port's file scope. This change implements
the spec's FR-007..FR-015 and the FR-009 split — not
its own competing spec — exactly as the uf-workflow
port's proposal did. Epic rules from #1854 apply:
`main` stays v1-shaped until cutover, pins follow
AGENTS.md Gatekeeping, each PR names the v2 version,
and a PR touching the council's plugins or
`.opencode/lib` is reviewed from a stable checkout.

## What Changes

- Port `.opencode/plugins/review-dispatch/index.ts`
  to the dual entry
  `{ ...Plugin.define({ id, setup }), server() }`.
  v1 (>= 1.18.29, satisfied by pinned 1.19.0) reads
  `server()`; v2 reads `define` + `setup`. Tool
  cores become shared callables; only thin adapters
  differ. All 20 tool ids, descriptions, and envelope
  shapes are preserved on both majors.
- Satisfy spec 039 FR-009's PR split, each PR leaving
  v1 working: (a) runtime-agnostic `.opencode/lib`
  refactor (extract review-dispatch-specific cores
  into shared modules with runtime-agnostic contracts
  if not already covered by prior ports); (b) v2
  executor + shared watchdog + probe adapter for
  review-dispatch's `agent-executor` usage and model-
  matrix integration; (c) dual-entry and registration
  adapters with v2 result shape `content` for
  `output` and `ctx.location.directory` captured at
  setup; (d) per-tool-group migrations for
  review-dispatch's 20-tool surface and its gh-CLI
  (`Bun.spawn`) subprocess calls; (e) load and e2e
  verification (plugin loads in the pinned v2 binary
  with its full tool list, `/uf.review-council` runs
  on v2 with provenance/usage/model-mismatch intact).
- Keep dispatch and feedback-triage artifacts readable
  by existing consumers: `read_dispatch_artifact`,
  `consolidate_dispatch`, `cmd/field-outcomes`, the
  feedback-triage dispatch join, and the
  `schemas/review-dispatch/` JSON Schema registry.
  The schema version bumps additively (payload gains
  the OpenCode version field) so old readers keep
  working; the version lets outcomes split by major.
- Handle the Bun surface per spike R7 / 039 FR-011:
  Bun stays in the v2 plugin runtime — verify
  `Bun.spawn` and `Bun.YAML` are present on the
  pinned v2, do not assume replacement, and keep the
  shared `Bun.YAML` parser (reviewer-manifest)
  wired.
- When v2 does not send agent `temperature`, set it
  through the `context` session hook or a model
  variant and test that the dispatched request carries
  it.
- Mirror the ported plugin byte-identical under
  `internal/scaffold/assets/opencode/` in the same
  PR so `uf init` emission stays in sync (the CI v2
  leg already asserts it). The scaffold package
  mirror keeps the `@opencode/plugin` 2.6.6 pin
  alongside `@opencode-ai/plugin` 1.19.0.
- Cover the v2 path with tests matching the v1
  suite: existing v1 tests pass unchanged, v2-path
  tests exercise `setup()` with a fake `ctx` (fakes
  for gh/gh-spawn, filesystem, progress state,
  model-matrix), and the plugin loads in a pinned v2
  binary with its full 20-tool list present.
- Keep the 94% statements coverage floor
  (`.opencode/vitest.config.ts`) green — `make
  check` passes, and the v2 CI leg (#800,
  `plugin-tests-v2`) passes for this plugin, turning
  its pending entry to ported.

## Capabilities

### New Capabilities
- None. This is a port within existing capabilities.

### Modified Capabilities
- `review-dispatch`: 20 dispatch tools now expose
  both the v1 `server()` and v2 `define`+`setup`
  entries from one package, with shared cores and
  thin adapters; dispatch artifacts gain the OpenCode
  version field (additive schema bump) so outcomes
  can be split by major while remaining readable by
  every existing consumer; Bun/gh-CLI surface is
  verified for the v2 runtime; temperature is carried
  on v2 via the context hook or model variant.
- `scaffold`: Asset mirror of `review-dispatch`
  stays byte-aligned with the live plugin so re-
  scaffolded repos gain the port.
- `dispatch-artifact-schema`: Payload gains the
  OpenCode version (additive, minor bump);
  `schemas/review-dispatch/` and
  `internal/scaffold/assets/opencode/` ship the
  aligned schema/mirror alongside the plugin.
- `review-dispatch-model-matrix`: Temperature
  transport is verified on v2 (context hook or
  variant); the dispatched request is asserted to
  carry it.

### Removed Capabilities
- None.

## Impact

- **Files**: `.opencode/plugins/review-dispatch/
  index.ts` (14,118 lines) and its scaffold mirror
  `internal/scaffold/assets/opencode/plugins/
  review-dispatch/index.ts`; `.opencode/lib/` shared
  helpers only where review-dispatch needs more than
  the prior ports already landed (agent-executor v2
  path, shared watchdog, probe adapter for
  review-dispatch's dispatch/consolidation surface;
  dispatch-artifact schema bump shared with
  `schemas/review-dispatch/`); `.opencode/
  package.json` and
  `internal/scaffold/assets/opencode/package.json`
  (keep `@opencode/plugin` 2.6.6 alongside
  `@opencode-ai/plugin` 1.19.0, re-verified at work
  start per 039 FR-012 and named in the PR);
  `schemas/review-dispatch/` versioned schema and
  samples; `.opencode/test/` v2-path suite (seam
  tests for registration, output wrapper,
  cross-major dispatch artifact round-trip, Bun/gh
  surface, and temperature carriage).
- **Instruction files**: none touched — the expected
  instruction-prose delta is 0 lines (DE-004): the
  port moves no prose into commands, agents, skills,
  or packs, and every mechanism it needs already
  lives in tested libs.
- **Tests**: New `*-v2.test.ts` sibling drives a fake
  v2 Context through the v2 adapter; existing v1
  tests unchanged. Cross-major tests assert that a
  dispatch artifact written on one major reads
  equivalent on the other (old readers tolerate the
  new version field) and that Bun `gh` calls and
  temperature transport behave as on v1.
- **CI**: `plugin-tests-v2` leg turns
  `pending: review-dispatch` into a ported assertion;
  both legs stay green. Council review runs on v1
  per #1854 rules (stable checkout when
  `.opencode/lib` or council plugins change).
- **Risk**: 14k-line, 20-tool surface is the largest
  and most semantic port; it carries the council
  that gates every other change, so a regression
  here blocks the wave. Mitigated by the FR-009 PR
  split (each PR leaves v1 working), shared-core
  reuse (one schema, one core per tool), the
  already-landed lib machinery, additive schema
  discipline (old readers forward-compatible), and
  the pinned-v2 load probe that must pass before
  merge.

## Constitution Alignment

Assessed against the Unbound Force org constitution
v1.4.0.

### I. Autonomous Collaboration

**Assessment**: PASS

This port preserves the artifact contracts that let
heroes collaborate without runtime coupling:
dispatch artifacts under `.uf/artifacts/dispatch/`
stay file-based with stable envelope shapes and an
additive version field that old readers ignore;
feedback-triage's join via `dispatch_correlation_id`
and field-outcomes' `cmd/field-outcomes` consumption
keep working because the schema bump is
backward-compatible. No new inter-hero runtime
dependency is introduced — the dual entry is a
registration choice, not a coupling change.

### II. Composability First

**Assessment**: PASS

The plugin stays independently installable on either
major: a v1-only checkout keeps working per spec 039
US1, and a v2-only checkout gains the 20 dispatch
tools without pulling in extra services. No
mandatory dependency is added — v2 loads the same
committed config v1-shaped, normalizing in memory
per D1. The dispatch artifact's new version field
is additive observability, not a prerequisite for
installation or primary operation.

### III. Observable Quality

**Assessment**: PASS

Machine-parseable outputs are unchanged: tool
envelopes (`status`/`data` with `output` vs
`content`), progress state files, dispatch
artifacts, and the unleash summary keep their
schemas (the dispatch schema bumps additively: the
version field is machine-parseable provenance for
the same output). The v2 adapter wraps the same
envelopes as `content`, preserving downstream
parseability. Provenance (OpenCode version in the
artifact, tool names, model identities) is captured
on both majors so quality reporting can split by
version.

### IV. Testability

**Assessment**: PASS

Every tool core is a shared function exercised by
fakes (`Bun.spawn`/`Bun.YAML` spies, `gh` runners,
filesystem, progress state, injected `client`,
model-matrix fakes) on both paths — v1 via
`server()` with `input.client`, v2 via fake `ctx`
with `signal`/`sessionID`/`messageID`/
`location.directory`. No real OpenCode binary or
provider call is needed to run the suite; real-
binary smoke is a one-time manual check per FR-010
(full `/uf.review-council` on v2 with provenance/
usage/model-mismatch intact), while CI's
`plugin-tests-v2` load probe covers continuous
verification.

### V. Security by Default

**Assessment**: PASS

The port adds no dependency: `@opencode/plugin`
2.6.6 is the already-proven SDK pin, re-verified by
content hash at work start per AGENTS.md
Gatekeeping, exactly as the uf-workflow and
uf-finale ports recorded. All tool inputs stay
validated by the existing zod 4 schemas — v2
derives the same JSON Schema through
`z.toJSONSchema()`, so no unvalidated input path is
introduced. `Bun.spawn` sites keep the shell-free
argument-array form (no `BunShell`, no template
literals), and file writes keep the existing
restrictive permission defaults and path handling.
The dispatch artifact schema change is additive and
never disables a gate.

### VI. Deterministic Execution

**Assessment**: PASS

No mechanical procedure is re-reasoned from prose:
tool registration is code, dispatch consolidation
and envelope rendering already live in executable
tool cores shared by both adapters, Bun/gh
execution and artifact I/O are injected and tested
libs, and the v2 CI leg's load check derives its
expected tool list from source facts (the v1
registry parse) rather than a hand-maintained list.
The port adds no prescribed terminal output
templates and moves no prose into commands.

## Open Questions

None open. Potential ambiguities are closed by
design: (a) `.opencode/lib` already carries `agent-
executor-v2`, `executor-watchdog`, and `run-timeout`
from prior ports — this change scopes what remains
specifically for review-dispatch's 13 `Bun.spawn`
sites, shared Bun YAML parser, 20-tool surface, its
`agent-executor` call pattern, and model-matrix
temperature carriage; (b) the dispatch artifact's
version field is the only schema change in the
wave-1a ports and is additive (old readers
forward-compatible), so no PR leaves existing tools
unable to read it; (c) the Bun surface follows spike
R7 / 039 FR-011 — Bun stays, verification rather
than replacement, consistent with the uf-finale
decision (D3) that already proved the probe pattern
when `Bun.spawn` could not be assumed.
