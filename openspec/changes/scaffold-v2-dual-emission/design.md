# Design: Scaffold v2 Dual-Emission

## Context

The OpenCode v2 migration is governed by the strategic spec
at `specs/039-opencode-v2-migration/spec.md` (locked
decisions D1-D5, supersedes #714 decision 4). Epic #1854
("Rules for every piece") requires `main` to keep working
on v1, committed config to stay in v1 form until cutover,
dependency pins to follow the Gatekeeping rule, v2 to be
pinned exactly and named in the PR, and every PR to be
approved by a council review that runs on v1.

At present `uf init` emits a single shape: the v1
`opencode.json`, `package.json`, and plugin assets in
`internal/scaffold/assets/opencode/`. The installer in
`internal/setup/setup.go` installs the latest opencode
unpinned, so any machine that runs it after the v2 release
receives v2 immediately — the failure class observed in
#962 (workflow cannot start on 2.2.5 because plugin tools
are absent). The probe that knows which major is running
already exists (`runtimeVersion` at
`internal/scaffold/plugin_activation.go:19`), but
scaffolding does not yet branch on it. D1 relocates the
probe into the new `internal/runtimeversion` leaf package
so scaffold, doctor, and installer can share it without a
scaffold ↔ setup import cycle.

The embedded mirror
`internal/scaffold/assets/opencode/package.json` pins
`@opencode-ai/plugin@1.19.0` and `zod@4.6.6`; the doctor
check `reviewPluginPackages` in `internal/doctor/checks.go`
asserts that pin set. The devcontainer at
`internal/scaffold/assets/devcontainer/devcontainer.json`
starts the server with `opencode serve --port 4096`. The
provenance probe stages the four plugins and verifies
their tool definitions resolve.

This change is Phase 2 of the migration (scaffold and
installer), tracked as issues #801 under umbrella #797.

## Goals / Non-Goals

### Goals

- `uf init` produces a working project on both majors: v1-
  shaped output for v1 runtimes, v2-native output when v2
  is detected, via the existing `runtimeVersion` probe.
- Scaffold drift tests enforce both shapes; custom packs
  `*-custom.md` stay exempt as user-owned templates.
- The embedded mirror gains the pinned `@opencode/plugin`
  dependency (`2.6.6`) alongside
  `@opencode-ai/plugin@1.19.0`; provenance and doctor are
  updated to cover it.
- The installer gains an explicit opt-in v2 path that
  honors existing version-manager pins and reports the
  installed major.
- `opencode serve --port 4096` flags are verified on the
  v2 CLI.
- The provenance probe resolves tool definitions under v2.
- Existing v1 individual-file plugin entries migrate to v2
  directory form without duplicate registration, and
  re-runs stay idempotent (FR-018 upgrade clause).

### Non-Goals

- Fleet plugin ports (#1177), sandbox image matching
  (#1180), and review-action isolation (#1707) — separate
  Phase 2 pieces tracked in epic #1854.
- Per-repository cutover (`support/v1`, config flip) — wave
  2 (#1855) and cutover (#807).
- A long-lived migration branch or early flip of `main` to
  v2 — forbidden by D1 and FR-006.

## Decisions

Constitution alignment is carried from the proposal:
I Autonomous Collaboration PASS, II Composability PASS,
III Observable Quality PASS, IV Testability PASS,
V Security PASS, VI Deterministic Execution PASS.

### D1 — Gate on a shared version helper in a leaf package

**Decision**: Create the shared version-sniff helper in a
new leaf package, `internal/runtimeversion`, and branch
scaffold output on it. The helper owns the version probe
itself: the existing `runtimeVersion` probe moves from
`internal/scaffold/plugin_activation.go` into the leaf
package (same parsing, same table-driven tests), and the
scaffold package re-exports it for existing callers. The
leaf package imports neither scaffold nor setup, so no
import cycle is possible: a helper at
`internal/setup/pins.go` wrapping the scaffold-resident
probe would force setup → scaffold (the wrap) and
scaffold → setup (the delegation), a cycle that violates
the AGENTS.md internal package boundaries. Scaffold,
doctor, and installer all delegate to the leaf helper. No
second version-detection mechanism is added — the helper
is the single decision point.

**Rationale**: A single source of truth avoids drift
between scaffold, doctor, and installer, and satisfies the
strategic plan's mandated shared helper (T012) without a
second detector. T012 names `internal/setup/pins.go` for
the helper; the strategic plan's own wording — "a
`internal/setup/pins.go`-style helper with unit test" —
fixes the helper's shape (one shared version-sniff helper
with a unit test), not its literal address. Honoring the
literal address would create the import cycle above, so
the leaf package fulfills T012's mandate cycle-free. The
probe already parses the binary's version output with
strict semver and is covered by table-driven tests, so
relocating it is lower risk than a new path.

**Alternatives**: Helper at `internal/setup/pins.go`
wrapping the scaffold-resident probe — rejected, creates
the setup → scaffold → setup import cycle (spec-review
finding 4). Reuse the probe in place without a shared
helper — rejected, diverges from strategic T012 and lets
per-package detectors drift. New probe in `scaffold.go` —
rejected, duplicates logic and creates a second failure
mode.

### D2 — V1-shaped committed config, v2-native emitted config

**Decision**: Committed `opencode.json` in this repo stays
v1-shaped (D1, FR-006). At `uf init` time, when v2 is
detected the emitter produces v2-native shapes: `plugins`
object form, `mcp.servers` nesting, `permissions` array,
`agents`/`system` entries, `experimental.todo: true`, and
the `external_directory` ask rule. v1 runtimes receive the
current v1 shape unchanged.

**Rationale**: Keeps `main` safe for v1 contributors while
downstream v2 projects get correct config (R7, FR-018).
`experimental.todo: true` restores the todo tool on v2 and
is silently dropped by v1 (R6). The `external_directory`
ask rule preserves v1's deny-by-default posture under v2's
allow-by-default (R7, security).

**Alternatives**: Flip committed config to v2 early —
rejected, breaks v1 contributors per D1.

### D3 — Drift tests assert both shapes, custom packs exempt

**Decision**: Extend the drift gate to check both emission
shapes: v1 and v2. The test matrix runs the emitter with a
mocked `runtimeVersion` returning v1 and v2 and compares
against golden files for each. Custom packs
`*-custom.md` remain exempt, matching the existing
`isToolOwned` convention.

**Rationale**: Parity with how the spike verified loads
(R2, post-dependency-install) and ensures neither shape
regresses silently. Exemption preserves user-owned data.

### D4 — Embedded mirror gains pinned `@opencode/plugin`

**Decision**: Add `@opencode/plugin@2.6.6` to
`internal/scaffold/assets/opencode/package.json` alongside
`@opencode-ai/plugin@1.19.0` and `zod@4.6.6`. Pin v2
exactly per Gatekeeping; name `2.6.6` in the PR body and
commit message. Update
`internal/scaffold/testdata/plugin-package-provenance.json`
pin set and `VerifiedAt` to the merge date.

**Rationale**: `2.6.6` is the pin proven by PR #1702, the
container image pin (unbound-force/containerfile PR 37),
and spike R1-R6. `2.7.0` is the latest but carries the
spike's open caveats (temperature, todo). Exact pin
follows AGENTS.md and FR-005.

**Alternatives**: Pin to `2.7.0` — rejected, gate criteria
1 and 2 do not hold (spec verified facts 2026-12-29).

### D5 — Doctor learns the new pin, reports the major

**Decision**: `reviewPluginPackages` in
`internal/doctor/checks.go` includes `@opencode/plugin` in
its declared set. Doctor output reports which major is
installed (v1 vs v2) alongside the package check. D5 and
SC-FR-030 are the single owner of the doctor output
contract — the JSON fields and text form live only there;
other decisions and requirements reference SC-FR-030
instead of restating the fields. Update
`review_plugins_test.go` fixtures, including the `9.9.9`
broken-lock case, to cover the new pin.

**Rationale**: Doctor is the operator-visible surface for
the pin set; surfacing the major makes v1-vs-v2 diagnosis
immediate (FR-019, FR-020).

### D6 — Installer: explicit opt-in v2 path, honor pins

**Decision**: Add a `v2` install path to
`internal/setup/setup.go` behind the `--opencode <major>`
value flag (`uf setup --opencode v2`, accepting `v1` or
`v2`) that
remains opt-in until cutover, when the default flips per
FR-019. Before installing, check whether opencode is
already managed by `mise` (or another version manager) or
an explicit version is configured; if so, skip brew/dnf
and leave the managed binary alone. Never install unpinned
on machines that pin. Post-install guidance reports the
installed major; `uf doctor` reporting follows the output
contract owned by D5 (SC-FR-030), not a second contract.
v2 installs come from
`npm @opencode/cli@2.6.6` at an exact version with
fail-closed integrity verification against the recorded
sha512 `dist.integrity` (abort on mismatch, no partial
state), not Homebrew (R5 hazard). Pin-honoring is
absolute: no flag overrides a detected pin — an operator
who wants v2 on a pinning host changes their own
version-manager config, a visible, auditable action.

**Rationale**: Honors the fleet pin (jflowers/dotfiles#37)
and prevents the unpinned-install accident that forced the
dual period. Flag-gated default preserves v1 until Phase 5.

**Alternatives**: Auto-upgrade to v2 — rejected, breaks
fleet and downstream v1 consumers during the dual period.

### D7 — Devcontainer serve-flag verification

**Decision**: Verify
`internal/scaffold/assets/devcontainer/devcontainer.json`
`postStartCommand` flags (`opencode serve --port 4096`)
remain valid on the v2 CLI. The test asserts the flag set
against both majors (v1 and v2 help output).

**Rationale**: Both majors currently default to
`127.0.0.1:4096`; flag drift would break sandboxes (R3).

### D8 — Provenance probe resolves under v2

**Decision**: Verify the
`internal/scaffold/plugin_activation.go` probe's two-phase
run (`opencode debug config` plus tool-definition check)
succeeds when the binary is v2 and the plugin paths are in
directory form. Keep the existing
`pluginProbeDirectoryName` isolation.

**Rationale**: R2 showed v2 prefers directory-form plugin
paths (warning only) and both majors fail identically
without dependencies. The probe is the only place that
confirms tool definitions resolve, so its v2 path is
explicitly covered.

### D9 — No long-lived branch, rebase before start

**Decision**: Implement as a short-lived
`opsx/scaffold-v2-dual-emission` branch rebased onto `main`
before it starts, per "Rules for every piece". No early
flip of committed config.

## Risks / Trade-offs

- **Two-shape drift**: Two golden sets double the drift
  surface. Accepted because the alternative (one shape
  silently breaking the other major) is a downstream outage.
  Mitigated by the shared `runtimeVersion` gate and a
  single emitter with a branch, not duplicated emitters.

- **Pin bump cadence**: `2.6.6` will age. Per FR-013 and
  Gatekeeping, every bump re-runs the re-check list
  (dependency-install parity, plugin loads, serve flags,
  probe) before it lands, with rollback documented.

- **Version-manager detection completeness**: `mise`,
  `nvm`, `fnm`, `homebrew` each have different signals.
  Mitigated by reading the existing `DetectedEnvironment`
  from doctor and testing the pin-honoring logic with
  injected `LookPath`/`Getenv` and a mise-config fixture.

- **Homebrew hazard**: Homebrew's v2 is the observed
  accident (R5). Mitigated by pin-honoring and by doctor
  surfacing an accidental v2 binary even when the installer
  is not re-run.

- **v2 still missing `temperature` and todo gate**: Until
  FR-027's cutover gate holds, committed `agents` cannot
  rely on `temperature`. The emitter does not add it, and
  `experimental.todo: true` is the only todo accommodation.

