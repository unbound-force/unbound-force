## Context

`main` is dual-compatible per spec 039 D1: committed config
stays v1-shaped and ports land incrementally. PR #1702
(still open; #1850 re-lands it) proved the dual-entry
plugin pattern `{ ...Plugin.define({ id, setup }),
server() }` on invoke-agent, but no port has landed:
all four registered plugins are v1-only on `main`, and
the suite covers the `server()` paths via fakes under
`make plugin-test` — v2-path tests arrive with each
port (FR-007, FR-010). `ci_local.yml` today gates only
the v1 suite (`plugin-tests` job) and a set of Go and
council pipeline checks. Per spec 039 FR-016 every
port PR must show both-majors status, but no v2 binary
is exercised in CI, so a regression in a ported plugin
on v2 is invisible until #1858 (full council on v2,
needs all four ports, makes model calls) lands later.
Issue #800 is the Phase 1 lightweight leg that closes
that gap: it runs the suite and a load check on v2
with no model calls, names unported plugins, and lands
before #1851 so every remaining port PR is gated.

## Goals / Non-Goals

### Goals
- Run `make plugin-test` on both v1 and v2 in Local CI
  so a regression on either major fails the PR.
- Load each ported plugin in the v2 binary and verify
  its full tool list is present, with no model calls.
- Name unported plugins explicitly in CI output rather
  than failing the leg or silently skipping them.
- Keep the v1 leg unchanged; wire new jobs into `CI OK`
  `needs:` and gate with job-level `if:`, never
  `paths-ignore`, per AGENTS.md CI workflow structure.
- Pin the v2 binary exactly (`@opencode/cli@x.y.z`),
  name the version in the workflow (FR-012), and
  isolate it per FR-015 (own install prefix, own XDG
  dirs, never on PATH as `opencode`).

### Non-Goals
- Full council run on v2 (#1858) — separate piece,
  needs all four ports and model calls; this design
  leaves room for it (distinct job group or workflow)
  but does not build it.
- Porting uf-finale, uf-workflow, or review-dispatch
  themselves; only their CI signal.
- Including `council-review-action` in the v2 leg
  (blocked until #1707 per FR-022).
- Changing coverage floors (94% statements, 85%
  branches) or the 55 contract-coverage gate; those
  are governance-controlled (#780).
- Editing epic #1854 body or posting issue comments.

## Decisions

### D1 — Two plugin-test jobs, not one parameterized matrix

**Decision**: Add `plugin-tests-v2` (or equivalent)
alongside the existing `plugin-tests` (now explicitly
the v1 leg) rather than a matrix over v1/v2.

**Rationale**: The v1 leg must stay runnable during the
dual period without coupling to v2 install failures;
separate jobs give distinct required-check names that
`CI OK` can gate individually and that PR authors can
read at a glance. FR-016 requires both legs visible.

**Alternatives**: A matrix would share setup steps and
save YAML, but failure attribution is weaker and the
matrix axis would leak v2 pin details into the v1 leg.

**Constitution link**: III. Observable Quality — two
named jobs produce two parsable results; IV.
Testability — each leg fails independently.

### D2 — Isolated v2 install (FR-015)

**Decision**: Install v2 under an isolated prefix
(for example `~/.local/share/opencode-v2` via
`npm prefix`) and export dedicated XDG dirs per job
(`XDG_CONFIG_HOME`, `XDG_DATA_HOME`,
`XDG_CACHE_HOME`, `XDG_STATE_HOME`) that never
overlap the v1 user's defaults. Never place v2 on
PATH as `opencode`. Invoke via the isolated binary
path (e.g. shim or `npx --prefix`).

**Rationale**: Spike R4/R5 showed XDG overrides
isolate v2 and that Homebrew v2 on PATH is the
accident Phase 0 prevents. CI must not model the
accident. The pattern matches the spike's
`opencode-v2` wrapper and containerfile v2 image.

**Alternatives**: Installing v2 globally on PATH would
be simpler but violates FR-015 and would mask the
isolation bug this migration must not reintroduce.

**Constitution link**: V. Security by Default — exact
pin and isolation prevent supply-chain/PATH attacks.

### D3 — Run `make plugin-test` on v2, not a new harness

**Decision**: The v2 leg runs the same
`make plugin-test` target that the v1 leg runs. The
target exercises the v1 `server()` paths today; each
port adds its v2 `setup()` tests to the same target
per FR-010, so no new v2-specific suite is added and
the v2 leg picks the v2-path tests up as ports land.

**Rationale**: FR-010 requires the suite to run with
no real runtime; port PRs add v2-path tests to the
same suite. Reusing the target keeps local/CI parity
and leaves the coverage floors intact. A separate v2
harness would duplicate assertions and drift.

**Constitution link**: IV. Testability — one suite,
two runners, same observable failures.

### D4 — Load check is tool-reachability without model calls

**Decision**: After dependency install (R2 parity),
load each plugin in the v2 binary (e.g. `opencode
--print-plugin-tools` or `debug plugins` equivalent)
and assert the exported tool count/names match the
v1-registered list. No `session.prompt` / `wait`.

**Rationale**: FR-016 requires "full tool list is
there" checked in the v2 binary; FR-011 records that
reachability must be asserted, not just registration.
A model call would make the leg flaky/costly and
belongs in #1858.

**Alternatives**: Model-calling smoke was considered
but rejected for this leg; #1858 will cover it.

**Constitution link**: III. Observable Quality —
tool list is machine-parsable; VI. Deterministic
Execution — no model, no flake.

### D5 — Explicit unported-plugin reporting, not silent skip

**Decision**: The load check enumerates the four
registered plugins from `opencode.json` (and its
scaffold mirror inventory) and, for each still on
v1-only, prints a summary line such as
`unported: uf-finale, uf-workflow, review-dispatch`
(or a per-plugin `PORTED`/`UNPORTED` table) and
exits 0. A missing tool in a ported plugin fails the
job; a v1-only plugin never fails it.

**Rationale**: Issue #800 requires naming unported
plugins rather than failing or silently skipping;
explicit status turns partial progress into reviewable
signal and prevents silent regressions when a port
lands.

**Constitution link**: III. Observable Quality —
unported names are provenance; I. Autonomous
Collaboration — artifact states which plugins were
checked.

### D6 — `CI OK` wiring and scope gating

**Decision**: New jobs declare `needs: [changes]` and
`if: needs.changes.outputs.code == 'true'`, and are
added to `CI OK`'s `needs:` list. `CI OK` verifies
them with the same `true`/`skipped` logic it uses for
`plugin-tests`, `council-review-action-tests`, etc.,
respecting PR vs push `want_pr` branching. Gate with
job-level `if:`, never `paths-ignore`.

**Rationale**: AGENTS.md CI Workflow Structure
requires scope gating via `pr-scope.yml` and `CI OK`
as the sole required check. Adding to `needs:`
preserves that contract; per-job `if:` keeps fork
and learnings-only PRs coherent.

### D7 — One exact v2 pin, named, everywhere-check (FR-012/013)

**Decision**: Pin `@opencode/cli` at exact version
(e.g. `2.6.6` at spec time, re-resolved at work start
per Assumed v2 version note) in the workflow; put the
version in a workflow-level `env:` or job name and a
comment referencing spec 039 FR-012 so every PR names
what it pins. Record rollback as "revert the pin
commit; v1 leg keeps main green." Re-check FR-013
surface list (plugin API, Bun, CLI shapes
`session export`/`--server`, permission delivery,
serve ports, directory-form paths,
`experimental.todo`) on any bump before landing.

**Rationale**: FR-012 requires one version everywhere
and that every migration PR names it; FR-013 defines
the bump checklist. Gatekeeping (#780) requires
documented rationale, verified SHA, preserved gates,
and CI review.

**Constitution link**: V. Security by Default — exact
pin, rollback path, preserved gates.

### D8 — Room for #1858, out of `council-review-action`

**Decision**: Keep `council-review-action` out of the
v2 leg (FR-022) and do not add the weekly/model-call
council job here. Leave job-name and artifact space
for #1858 to add its own workflow or job group
(`council-v2-weekly`) without renaming this change's
jobs.

**Rationale**: #1858 needs all four ports; coupling it
here would block #800 behind the largest port
(review-dispatch). Separation respects Phase 1 ordering
(#800 before #1851) and D5's partial-progress signal.

## Risks / Trade-offs

- **V2 install time** adds ~1-2 min to CI. Accepted:
  it is parallel to the v1 leg and Go jobs; cache on
  `~/.npm` or `node_modules` under the isolated prefix
  can offset. Rejected: running v2 leg only on `main`
  pushes — that would hide PR regressions.

- **Binary shape drift** (FR-013 CLI surface) could
  break the load-check probe. Mitigation: probe uses
  only documented v2 CLI (`opencode --help` / `debug`
  subcommand) and fails with the tool's stderr on
  unknown shape; the FR-013 checklist catches drift
  before the pin lands.

- **Duplicated install across jobs** (suite + load
  check). Mitigation: share the isolated install via
  job outputs or a composite action if setup repeats;
  alternatively run load check as a step of the v2
  plugin-tests job to reuse the install. Either keeps
  one `CI OK` entry or two — implementation chooses,
  but artifact isolation must hold.

- **Spec 039 v2 version aging**: `2.6.6` may be stale
  when implementation starts. Mitigation: re-resolve
  the latest verified v2 version at work start per
  FR-012 and name it; record provenance (`dist
  integrity` / pinned SHA) and re-run FR-013 checks.

- **Gatekeeping scrutiny**: CI flag changes are
  governance-controlled. This only adds checks, but
  reviewer must still verify no threshold is lowered
  and the docs gate is assessed. The Behavioral Rules
  note ("It only adds checks") is satisfied by
  keeping all existing jobs and thresholds intact.

## Constitution Alignment Reference

This design implements the alignment assessed in
`proposal.md`: I. Autonomous Collaboration (independent
leg artifacts joined by `CI OK`), II. Composability
First (v2 not required for v1 value), III. Observable
Quality (two parsable leg results + named unported
table), IV. Testability (one suite, two runners, no
model), V. Security by Default (exact pin + isolation,
#1707 exclusion), VI. Deterministic Execution
(pinned deterministic steps, no prose re-reasoning).

