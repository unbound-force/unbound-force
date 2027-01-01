## Why

Every port PR must show whether it works on OpenCode v2.
A council that runs on v1 can review code but cannot
prove v2 compatibility. Issue #800 closes that gap
for Phase 1 of the v2 migration (strategic spec
039, FR-016, umbrella #797, wave 1a epic #1854).

Today `ci_local.yml` runs the plugin suite only on
v1 (`make plugin-test`). No plugin is ported yet: PR
#1702 proved the dual-entry pattern on invoke-agent but
remains open — #1850 re-lands it — so all four
registered plugins (invoke-agent, uf-finale #1851,
uf-workflow #1852, review-dispatch #1853) are v1-only
on `main`. This change lands before any port, so at
landing time the v2 leg names all four as unported and
asserts nothing yet; each port that lands afterwards
starts asserting its plugin. Without a v2 leg,
regressions in ported plugins on v2 are invisible until
a later integration surface (#1858) lands, and
developers get no fast feedback during the dual period.

The full council run on v2 (#1858) is intentionally
separate: it needs all four plugins ported and makes
model calls. This change is the lightweight, no-model
v2 leg that every remaining port PR can rely on.

## What Changes

- Extend `.github/workflows/ci_local.yml` with a v2
  leg that:
  - Installs OpenCode v2 (`@opencode/cli`, exact
    version pinned in the workflow) in isolation
    per FR-015 (never on PATH as `opencode` in
    the v1 user's default XDG dirs; own install
    prefix, own XDG directories).
  - Runs the plugin suite (`make plugin-test`) in the
    v2 leg's isolated environment — the `server()`
    paths today, the `setup()` paths as each port
    adds them to the same target (FR-010).
  - Loads each ported plugin in the v2 binary and
    checks its full tool list is present. No model
    calls. A regression in a ported plugin on either
    major fails CI.
  - Names plugins not yet ported rather than failing
    on them or skipping them silently, so PRs show
    partial progress explicitly.
- Keep the v1 leg running the same suite so both legs
  stay green throughout the dual period. New
  `needs` entries are added to `CI OK` `needs:` per
  AGENTS.md CI workflow structure; gating uses
  job-level `if:`, never `paths-ignore`.
- Only adds checks (FR-005 gatekeeping). No thresholds
  lowered, no existing jobs removed, no pin weakened.
  The v2 pin is the single exact version from spec
  039 FR-012 (2.6.6 at spec time, re-resolved at
  work start; every PR names the version it pins).
  `council-review-action` stays out of the v2 leg
  until #1707 (FR-022).
- Land before the uf-finale port (#1851) so every
  remaining port PR shows its v2 status. #1858 is
  out of scope but left room for (separate job
  group, distinct workflow file if needed).

## Capabilities

### New Capabilities
- None. This is an extension within an existing
  capability.

### Modified Capabilities
- `ci`: Local CI now runs a parallel v2 leg for the
  plugin suite and plugin load check alongside the
  existing v1 leg, with isolated v2 install and
  explicit unported-plugin reporting.

### Removed Capabilities
- None.

## Impact

- **Files modified**:
  - `.github/workflows/ci_local.yml` — add `plugin-tests-v2`
    and `plugin-load-v2` jobs (or equivalent), wire into
    `CI OK` `needs:`, add v2 install step, pin
    `@opencode/cli` at the exact version and name it in
    the workflow (comment + job name).
  - `.opencode/package.json` / `internal/scaffold/assets/`
    `opencode/package.json` — no change in this piece
    (the `@opencode/plugin` pin lives with the per-plugin
    ports); if a shared v2 install adds dev deps, pin them
    exactly per Gatekeeping.
  - `Makefile` / `.opencode/vitest.config.ts` — no change
    expected; `make plugin-test` already covers both paths.
  - `CHANGELOG.md`, `AGENTS.md` — documentation per
    Behavioral Rules (docs issue for CI-only change
    exempt? CI-only is exempt from the docs-issue gate
    but still assessed; see Design).
  - No `council-review-action/` change.

- **Behavioral**: On `main` both legs green; a
  regression in a ported plugin on either major fails
  its leg and thus `CI OK`. Unported plugins appear
  as a named, non-failing summary, not a silent skip.

- **Risk**: Low. Adds checks only. V2 install is
  isolated; no PATH pollution. Job-level `if:` keeps
  `pr-scope.yml` gating. `CI OK` remains the single
  required check.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

The v2 leg is an independent CI job producing its own
artifact (plugin suite results, load-check summary)
consumed only through the `CI OK` gate. No hero blocks
waiting for another; the v1 leg and v2 leg publish
separately and `CI OK` joins them via job needs.

### II. Composability First

**Assessment**: PASS

The change adds a parallel check without making v2 a
hard prerequisite for v1 operation. A contributor on v1
still gets full value from the v1 leg alone; a v2
user gains the extra signal. Plugins remain
independently installable; the suite runs with no real
runtime via fakes per spec 039 FR-010.

### III. Observable Quality

**Assessment**: PASS

Both legs produce machine-parseable output: the plugin
suite's vitest coverage/text summary and a
deterministic load-check listing (ported tools present,
unported names). CI surfaces pass/fail per leg and
`CI OK` aggregates. The v2 pin version is named in
the workflow, providing provenance.

### IV. Testability

**Assessment**: PASS

`make plugin-test` is testable in isolation with no
external services (no model calls in the load check).
Both majors are exercised by the same suite; the
load check is a hermetic invocation of the v2 binary
against the checkout (dependency-install parity per
spike R2). Failures are observable as test/load-check
failures.

### V. Security by Default

**Assessment**: PASS

The v2 install is pinned by exact version (immutable
`@opencode/cli@<x.y.z>`); no unpinned or mutable-tag
install. Isolation (own install prefix, own XDG dirs,
never on PATH as `opencode`) matches spec 039 FR-015
and prevents PATH-order or Homebrew-v2 accidents.
No privilege escalation; no secrets added.

### VI. Deterministic Execution

**Assessment**: PASS

CI steps are deterministic shell invocations (pinned
install, `make plugin-test`, load-check script) rather
than prose-reasoned flows. Any new verification is via
executable checks with predictable output, not agent
re-reasoning. Future v2 pin bumps re-check per
FR-013, keeping determinism across versions.

