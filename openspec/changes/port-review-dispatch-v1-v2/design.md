## Context

`main` is dual-compatible per spec 039 D1:
committed config stays v1-shaped, ports land
through short-lived branches rebased before each
start. PR #1702 proved the dual-entry form on
invoke-agent — `export default
{ ...Plugin.define({ id, setup }), server() }`
— where v1 (>= 1.18.29) reads `server()` and v2
reads `define` + `setup`. uf-finale (issue
#1851) extended the pattern to nine tools with
shared cores and `z.toJSONSchema()` mapping, and
added the first `Bun.spawn` probe pattern for its
two `Bun.spawn` sites. uf-workflow (issue #1852)
proved the same shape scales to 42 tools with 0
`Bun.spawn` sites and the todos-behind-
`experimental.todo` dependency.

`review-dispatch` is 14,118 lines on `main`
(2026-12-29) — 26 tool registrations, the largest
plugin and the one that carries the deepest runtime
semantics. It covers: dispatch planning,
agent/model resolution via `model-matrix.ts`,
`gh`-CLI fetching (`gh pr view`, `gh issue view`,
`gh run` log fetch), the `agent-executor`
child-session lifecycle with per-agent dispatch,
consolidation (`consolidate_dispatch`), the dispatch
and feedback-triage artifact envelope (`schemas/
review-dispatch/`, `.uf/artifacts/dispatch/`), the
field-outcomes backfill, and the council review
provenance/usage/model-mismatch reporting that every
PR depends on. Its subprocess surface is 13+
`Bun.spawn(["gh", ...args])` argument-array calls plus
the shared `Bun.YAML` parser (`createBunYamlParser`
in `.opencode/lib/reviewer-manifest.ts`).

Prior ports already landed the shared lib machinery
that this port builds on: `agent-executor-v2`,
`executor-watchdog.ts` (shared budget/wall-clock/
idle/compaction-storm), `run-timeout.ts`,
`delegation-budget.ts`, `review-diff-manifest.ts`,
`review-dispatch-artifact.ts`, and the review
plumbing. What remains specifically for
review-dispatch is: wiring its own 20-tool surface
and `agent-executor` call pattern through the
already-present v2 executor + watchdog; its 13
`Bun.spawn` gh-CLI calls and the `Bun.YAML` parser
per R7 / 039 FR-011 (Bun stays in the v2 plugin
runtime — verify, don't replace); model-matrix
temperature carriage on v2 (via the `context` session
hook or a model variant); and the additive dispatch-
artifact schema change that adds the OpenCode version
so outcomes can be split by major.

This design implements the strategic spec 039
FR-007..FR-015 for review-dispatch (the merged spec
of record: Phase 0 complete, D1–D5 locked; its
`Status: Draft` header is stale metadata whose
promotion belongs to the strategic tier), following
the proved shape in
`.opencode/plugins/invoke-agent/index.ts`,
`.opencode/plugins/uf-finale/index.ts`,
`.opencode/plugins/uf-workflow/index.ts`, and the
CI v2 leg change
`phase-1-ci-v2-leg-plugin-suite-and-load`.

This design implements the alignment assessed in
`proposal.md`: I. Autonomous Collaboration (artifact
contracts preserved, additive schema), II.
Composability First (standalone on either major),
III. Observable Quality (machine-parseable envelopes,
coverage floor, versioned artifact), IV.
Testability (isolated fakes on both paths), V.
Security by Default (exact pins, array args), VI.
Deterministic Execution (tested libs, not prose).

## Goals / Non-Goals

### Goals

- Port `review-dispatch` to dual entry from one
  package with shared cores and thin adapters,
  preserving all 26 tool contracts on v1 and
  exposing identical semantics on v2.
- Satisfy 039 FR-009's split: each PR leaves v1
  working — (a) lib refactor if needed for
  review-dispatch-specific surface, (b) v2 executor
  + watchdog wiring for its `agent-executor` usage,
  (c) dual entry + registration adapters with
  `ctx.location.directory` captured at setup and
  `content` for `output`, (d) per-tool-group
  migration for the 20-tool surface and gh-CLI
  calls, (e) load + e2e verification.
- Keep dispatch/feedback-triage artifacts readable
  on both majors; add the OpenCode version field
  additively (minor schema bump) so outcomes can be
  split by version and old readers keep working.
- Verify the Bun runtime surface on the pinned v2
  (R7 / FR-011): `Bun.spawn` and `Bun.YAML` present;
  no replacement assumed.
- Carry model-matrix temperature on v2 through the
  `context` session hook or a model variant, and
  assert that the dispatched request carries it.
- Mirror the ported file byte-for-byte under
  `internal/scaffold/assets/opencode/` in the same
  PR so `uf init` stays coherent.
- Make the v2 path testable without a real binary
  (fake `ctx` with `signal`, `sessionID`,
  `messageID`, `location.directory`) and provably
  loadable with the pinned v2 binary (full 20-tool
  list present).
- Keep `make check` and the 94% statements floor
  green and make the v2 CI leg pass for this
  plugin.

### Non-Goals

- Porting any other plugin (all ports before this
  are done per FR-008's order: invoke-agent,
  uf-finale, uf-workflow, review-dispatch).
- Changing committed config shapes, installer
  emission, or `council-review-action` v2 isolation
  (#1707) — those belong to Phase 2.
- Cutting `support/v1` or removing `server()` —
  those belong to cutover (Phase 5).
- Replacing `Bun.spawn`/`Bun.YAML` call sites — the
  v2 plugin runtime is Bun per R7, so call sites
  stay; verification is the deliverable (same
  decision uf-finale already made after proving the
  probe pattern).

## Decisions

### D1 -- Dual entry form proved by invoke-agent

**Decision**: Export
`{ ...V2Plugin.define({ id: "review-dispatch",
setup: setupV2 }), server() }` from the single
`index.ts`, mirroring `invoke-agent/index.ts:392-
403`, `uf-finale:1672`, and
`uf-workflow:setupV2`. The module-level `V2Plugin`
import from `@opencode/plugin` coexists with
`@opencode-ai/plugin`'s `tool()` and
`PluginModule`. Tool cores stay named
`createXxxTool(deps)` and are shared; v1's
`server(input)` builds deps with `cwd` from
`input.worktree || input.directory` and
`input.client`; v2's `setupV2(ctx)` captures
`directory` once at setup (and `signal`/
`sessionID`/`messageID` per tool call) because
`ToolContext` no longer carries `directory` on v2.

**Rationale**: PR #1702 already proved the import
pair, the re-export contract, and the directory-
capture pattern. uf-finale proved it scales to nine
tools with `Bun.spawn`; uf-workflow proved it
scales to 42 tools without `Bun.spawn`. This port
scales it to 26 tools with 13 `Bun.spawn` sites by
reusing the same registration idiom — no new
registration shape is invented.

**Alternatives considered**: (a) Conditional
`if (v2) else` inside one export — rejected: v2's
schema validator runs before plugin code can branch.
(b) Two separate packages per version — rejected:
D1 requires one committed `main` with no long-lived
branch.

### D2 -- Shared cores, thin adapters, zod as source

**Decision**: Each tool keeps exactly one zod 4
schema (with `describe()`) and one core function
producing the `ToolResult` envelope
(`{ status: "ok"|"error", data|error }`). The v1
adapter is `tool({ description, args: schema,
execute: (args) => ({ output: JSON.stringify(
envelope) }) })`. The v2 adapter is
`ctx.tool.transform` (or `ctx.tools` per pinned v2
types) with
`{ name, description, input: z.toJSONSchema(schema),
execute: (raw) => ({ content: JSON.stringify(
envelope) }) }`. Zod stays the single source;
`z.toJSONSchema()` derives the v2 input shape — no
hand-authored JSON Schema.

Per-tool extraction follows the invoke-agent pattern:
a private `runXxxCore(args, deps)` returns the
envelope; the v1 `createXxxTool` wrapper and the v2
`editor.add` closure both call it, differing only in
arg source (zod parse vs already-validated JSON Schema
input) and result wrapper key (`output` vs `content`).

**Rationale**: The existing 20 zod schemas in
review-dispatch already satisfy this shape; only the
registration wrapper is new. Shared cores ensure one
behavioral truth — v1 and v2 cannot drift — and
`z.toJSONSchema()` (zod 4.6.6) keeps the argument
contract single-sourced.

**Alternatives considered**: (a) Duplicate
implementations per major — rejected: 26 tools x 2
copies guarantees drift. (b) Hand-write JSON Schema
— rejected: duplicates the schema, loses the
existing `describe()` handling, and adds maintenance.

### D3 -- What's left of FR-009 step (b) for this plugin

**Decision**: The prior ports already established
the generic v2 executor machinery: `agent-
executor-v2`, shared `executor-watchdog.ts`,
`run-timeout.ts`, delegation budget, and the review-
diff manifest plumbing. For review-dispatch, step (b)
is therefore scoped to wiring — not re-building —
that machinery: review-dispatch's own `agent-
executor` call pattern (the dispatch/fan-out path
`dispatch_agent_run` -> `agent-executor` -> `wait`
-> `context` -> consolidate), its model-matrix
integration (tool-model delegation, provider/model
resolution, temperature/variant carriage), and its
probe surface (review-diff manifest vs inline diff,
`Bun.spawn` gh calls that the probe must still
assert for this plugin). No new generic
`agent-executor-v2` file is expected; the file
already exists — only review-dispatch's call site
is made v2-aware.

**Rationale**: The `proposal.md` fact — prior ports
already established the dual executor machinery — is
the premise for this scoping. Re-deriving the same
executor file would duplicate history; this port
consumes what the prior ports proved and only adds
what is needed for review-dispatch's own dispatch
semantics. The per-tool-group migrations (step
(d)) land separately from the shared wiring (step
(b)), matching FR-009's sequencing.

**Alternatives considered**: (a) Treat (b) as
already done and skip it — rejected: review-
dispatch's `agent-executor` usage differs from
invoke-agent and uf-workflow (multi-agent fan-out
with consolidate/lesson-proposal) and needs explicit
wiring + temperature work. (b) Re-extract a new
shared executor — rejected: existing file already
serves all three prior ports; a second file
fragments the pattern.

### D4 -- Dispatch artifact schema bump (additive)

**Decision**: The dispatch artifact (envelope
`schemas/review-dispatch/v*.schema.json` validates
the payload persisted under
`.uf/artifacts/dispatch/`, consumed by
`read_dispatch_artifact`, `consolidate_dispatch`,
`cmd/field-outcomes`, and the feedback-triage
`dispatch_correlation_id` join) gains one additive
payload field: `opencode_version`, a string carrying
the running OpenCode version that produced the run
(e.g. "1.19.0", "2.6.6"; the leading integer
identifies the major). The schema version bumps by
minor (1.1.0 -> 1.2.0) as a new
`v1.2.0.schema.json` beside the untouched
`v1.1.0.schema.json`: the new field is optional on
read and present on write; old readers ignore it;
old artifacts validate without it; the plugin writes
1.2.0 while every 1.1.0 artifact stays valid under
1.2.0. The change is shipped alongside the ported
plugin in the same PR so `schemas/`,
`samples/v1.2.0/`, the schema README's version
table, `internal/scaffold/assets/`, and the live
plugin ship one schema.

**Rationale**: Issue #1853's schema change exists
to split field outcomes by version; additive
minor-bump is the only shape that keeps the
artifact readable by the fleet's existing tools
while adding provenance. A major-bump/required
field would break every consumer that already reads
artifacts — contradicting the "keep readable" scope
item. The design reuses the envelope's existing
versioning discipline (samples under
`schemas/review-dispatch/samples/`).

**Alternatives considered**: (a) Write version only
in the envelope (not in payload schema) — rejected:
envelope already carries `artifact_type`/`context`,
but field-outcomes and schema-typed tooling read
the payload shape; payload is where version belongs
for query. (b) New parallel artifact field instead
of schema bump — rejected: needlessly duplicates
the payload's versioning; minor-bump sample is
proof it needn't be two artifacts.

### D5 -- Bun surface per R7 / FR-011 (verify, don't replace)

**Decision**: `Bun.spawn(["gh", ...args])`
argument-array calls (13 sites) and the shared
`Bun.YAML` parser (`createBunYamlParser` in
`.opencode/lib/reviewer-manifest.ts`) stay as-is on
the v2 path. Per spike R7 (verified on 2.7.0) and
039 FR-011, the v2 plugin runtime is Bun — so
`Bun.spawn` and `Bun.YAML` remain present there and
need no replacement. The port's deliverable for this
surface is verification: the same Bun probe logic
uf-finale already proved (a scratch temporary plugin
inside an isolated prefix with dedicated XDG dirs,
calling `typeof Bun` and
`Bun.spawn(["echo","ok"])` inside `setup()` against
the pinned v2 binary) is re-run for
review-dispatch's `gh` call sites and recorded in the
PR as the FR-013 re-check. If the probe ever fails,
the call sites route through a shared helper (e.g.
`.opencode/lib/gh-spawn.ts`) that tries `Bun.spawn`
then `node:child_process.spawn` — but the design's
baseline is no migration, matching uf-finale's D3
which already concluded the same for its two sites.

**Rationale**: R7 was verified on the actual v2
plugin runtime, not assumed. Replacing `Bun.spawn`
would add a second exec seam per call site and a new
failure surface for 13 sites; keeping the existing
shell-free argument-array seam (`Bun.spawn(["gh",
...args])`) preserves the security property already
present and the probe cost is the small isolated
check, not a rewrite.

**Alternatives considered**: (a) Replace all
`Bun.spawn` with `node:child_process.spawn` — rejected:
would add 13 parallel exec paths where one verified
Bun runtime already serves all ports. (b) Abstract
behind a lib helper unconditionally — rejected: D3
third-consumer rule would require it only when a
third consumer benefits; review-dispatch alone does
not justify a helper until the probe proves Bun is
absent.

### D6 -- Temperature on v2 via context hook or variant

**Decision**: v2 does not send agent `temperature`
from the model definition (spec 039 FR-012 status at
spec time: cutover gate 1 not yet holding). The port
sets it through the `context` session hook (threading
`temperature` via the per-session model options the
`context` handler surfaces) or a model variant (e.g.
`model: { id, providerID, variant: "temp-0.2" }`
where the host maps the variant to a temperature).
Exactly one mechanism is chosen for this plugin; the
dispatched request is asserted to carry the expected
temperature (by faking the context/session client and
inspecting what the next `prompt`/`session.create`
carries). The existing `temperature` frontmatter on
agent definitions keeps working unchanged on both
majors — only the transport differs.

**Rationale**: The issue scope names both options
(`context` hook or variant) and requires a test that
the request carries it. Picking one mechanism keeps
temperature sourcing single for the council reviews
that gate every migration PR — fixing temperature is
a prerequisite for stable verdicts across runs.
Recording which mechanism v2 actually uses (direct
vs Code-Mode mediation per FR-011) happens alongside
the per-tool reachability check already required for
every port.

**Alternatives considered**: (a) Ignore temperature
until cutover gate 1 holds — rejected: issue scope
explicitly requires handling it now; deferred fix
would leave council runs non-deterministic on v2. (b)
Implement both mechanisms — rejected: two temperature
paths doubles the surface for drift; the spec allows
either, not both.

### D7 -- FR-009 PR split for the 14,118-line file

**Decision**: FR-009's shape — each PR leaves v1
working — governs this port exactly as written in
spec 039:
(a) runtime-agnostic refactor of `.opencode/lib`
where review-dispatch's cores are extracted into
shared modules with runtime-agnostic contracts (only
what this plugin's 20-tool surface needs beyond what
prior ports already genericized);
(b) v2 executor + shared watchdog + probe adapter
for review-dispatch's `agent-executor` and gh-CLI
dispatch surface (scoped as in D3);
(c) dual entry + registration adapters with v2 result
shape `content` for `output` and
`ctx.location.directory` captured at setup;
(d) per-tool-group migrations for the 20-tool surface
and its `Bun.spawn` calls (grouped by data-flow — e.g.
plan/fetch/prompts vs dispatch/consolidate vs feedback-
triage/dispatch-link vs quality-gates/threads vs field-
outcomes helpers — rather than one tool per PR);
(e) load + e2e verification (plugin loads in pinned v2
with full tool list; full `/uf.review-council` on v2
with provenance/usage/model-mismatch intact — manual is
enough here per #1853, #1858 adds CI). Each PR in the
split adds v2-path tests alongside unchanged v1 tests.

**Rationale**: review-dispatch is both the largest
file and the one that carries the council that gates
all migration — so the split's invariant (v1 always
green) protects every subsequent merge in the repo.
Grouping by data-flow (rather than by tool) keeps the
number of PRs small (3-5) while respecting the
`[P]` disjoint-files rule in `tasks.md` for
parallelizable steps within one PR.

**Alternatives considered**: (a) One big PR — rejected:
FR-009 explicitly requires the split for this file and
one-PR risk is unacceptable for the council plugin.
(b) One PR per tool — rejected: 20 PRs is ceremony;
review-dispatch's tools share the same dispatch/consolidate
core and gh spawn seam, so per-group PRs move less
while meeting the invariant.

### D8 -- Scaffold mirror and CI assertion

**Decision**: In the same commit that touches
`.opencode/plugins/review-dispatch/index.ts`,
overwrite
`internal/scaffold/assets/opencode/plugins/
review-dispatch/index.ts` byte-identical and keep
`internal/scaffold/assets/opencode/package.json`
with the same `@opencode/plugin` 2.6.6 exact pin as
`.opencode/package.json`. Drift tests
(`internal/scaffold/*_test.go`) pin the pair and fail
on divergence.

The v2 CI leg (`plugin-tests-v2`) currently reports
this plugin as pending (print:
`pending: review-dispatch -- expected`). After this
port, the same leg's `plugin-load-check` classifies
it as PORTED and asserts every declared 20-tool name
appears in the v2 registration list; a missing tool
fails the job. The CI file itself is not edited in
this PR — the check derives its expected list from
the v1 tool registry comment-stripped parse, and the
v2 registration names from `editor.add({ name })`
literals (or the data-driven fallback when
registrations are not literal).

**Rationale**: One commit keeps the two copies in the
same history state so a rebase conflict cannot land
only one half. The CI assertion is data-driven (source
facts from the file, not a hard-coded plugin name
list), so turning `pending` to ported needs no CI
workflow edit — matching the epic's "one at a time"
rebase-and-start posture.

## Deterministic / Judgment Classification

Per DE-001/DE-005, every mechanical procedure in the
plan is classified and assigned to a named tool or
script; judgment work carries no owning tool because
it requires decisions among alternatives.

| Procedure | Task | Class | Owning tool / script |
|---|---|---|---|
| Rebase branch onto `main` at work start | 1.1 | deterministic | `git` (epic rebase rule) |
| v2 pin re-resolve + integrity capture | 1.2 | deterministic | `npm view @opencode/plugin@<ver> dist.integrity` / `dist.shasum`, recorded in the PR |
| Bun/gh/YAML probe on the pinned v2 | 1.3 | deterministic | `scripts/opencode-v2-bun-probe.sh` |
| Tool-core extraction, adapter wiring, tool-group migration | 2.1–2.4 | judgment | — |
| Temperature transport choice and carriage | 2.5 | judgment | — |
| Artifact schema bump (schema, samples, README row, writer) | 2.6 | judgment | schema tests via `make plugin-test` verify deterministically |
| Scaffold mirror copy | 2.7 | deterministic | byte-identical copy; no repo script exists (recorded absence reason per DE-008) |
| v2-path test authoring | 3.1 | judgment | runs via `make plugin-test` |
| Local gates on both majors | 3.2 | deterministic | `make plugin-test`, `make check`, `make crap-gate` |
| Manual council run on the pinned v2 | 3.3 | judgment | `/uf.review-council` under the isolated v2 environment |
| Documentation impact assessment | 4.1 | judgment | — |
| Constitution alignment verification | 4.2 | judgment | — |

## Risks / Trade-offs

- **14k-line, 20-tool surface** -- the largest port
  and the one whose regression blocks the council that
  gates every migration. Mitigated by the FR-009 PR
  split where each PR leaves v1 working, by shared-core
  reuse (one schema + one core per tool), and by the
  already-landed lib machinery proving the executor
  path.

- **Dispatch artifact schema change is global** -- an
  additive mistake can still confuse typed consumers.
  Mitigated by minor-bump + optional-field discipline
  (old samples stay valid, old readers ignore the new
  field), by adding `v1.2.0` samples alongside
  `v1.1.0`, and by the drift test that the payload
  produced on either major validates against both
  schemas.

- **Bun surface verification is now per-plugin** --
  each port with `Bun.spawn` must repeat the probe.
  Guarded by the review convention: any `Bun.` addition
  in a port PR MUST document the probe run captured in
  that PR's description (FR-013 re-check), and `make
  check`'s linter can surface unexpected globals.

- **Temperature mechanism can drift with v2** -- v2 may
  later send `temperature` natively (cutover gate 1),
  or Code-Mode mediation may change how tool inputs
  arrive. The port tests that the dispatched request
  carries temperature, not just that the plugin sets it,
  and the per-plugin reachability proof records which
  mechanism v2 actually uses for its tools.

- **Checkpoint/artifact compatibility is silent** -- a
  subtle serialization change could break resume across
  majors without a loud failure. Mitigated by the
  cross-major round-trip test (artifact written on one
  major reads equivalent on the other) and by the
  gate-override / human-decision shape tests that
  already assert JSON determinism.

- **No Bun probe replacement assumption** -- if the
  probe ever fails, 13 call sites need a helper seam.
  The design defers the abstraction until the failure,
  matching the third-consumer rule and avoiding 13-site
  ceremony on the verified path.
