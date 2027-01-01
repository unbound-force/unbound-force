# Proposal: Scaffold v2 Dual-Emission

## Why

OpenCode v2 ships a new plugin API, server API, and
consolidated TUI config. Only the plugin API affects this
org: the four registered plugins in `.opencode/plugins/`
(`invoke-agent`, `review-dispatch`, `uf-workflow`,
`uf-finale`), the shared `.opencode/lib/` they are built
on, and the Go-side mirrors of both (scaffold assets,
doctor, setup). Agent definitions, command files, skills,
and convention packs keep working under v2, normalized in
memory without rewriting source files.

The installer is the forcing function. `uf setup` today
installs the latest opencode unpinned, so any machine
running it receives the v2 binary immediately while v1
plugin implementations do not run there. A downstream
repository already hit this in the wild (#962): a
scaffolded workflow could not start on OpenCode 2.2.5
because its plugin tools were absent. Dual-runtime
scaffolding is therefore a prerequisite for any v2
promotion, not a follow-up.

This change is Phase 2 of epic #1854 (wave 1a, "uf runs on
v1 and v2") and directly implements issue #801. It
realizes the strategic spec at
`specs/039-opencode-v2-migration/spec.md` (locked
decisions D1-D5, Phase 1 ports, FR-018 through FR-020) for
the scaffold and installer surfaces. Without it,
downstream org-internal projects cannot be scaffolded to
work on both majors, and the unpinned installer continues
to break fleet and contributor machines via Homebrew
upgrades or PATH-order accidents (R5).

Governing context for this change:

- Epic #1854 "Rules for every piece": `main` keeps working
  on v1; committed config stays in v1 form until cutover;
  dependency pins follow the Gatekeeping rule in
  `AGENTS.md`; pin v2 exactly and name the version in the
  PR; a council review approves every PR before it merges
  (run on v1).
- Strategic spec `specs/039-opencode-v2-migration/spec.md`
  is the artifact of record for the migration (umbrella D5
  from #797, supersedes #714 decision 4). Every
  requirement below aligns with its FR-018 (version-gated
  dual emission), FR-019 (installer honors pins, explicit
  v2 path), and FR-020 (unpinned-install risk containment).
- Pinned v2 version for this change is `2.6.6` (per spec
  verified facts 2026-12-29; spike R1-R6). The last v1 is
  `1.19.6`. `@opencode-ai/plugin` remains pinned at
  `1.19.0` with `zod` `4.6.6`. The new pin adds
  `@opencode/plugin` at `2.6.6` alongside it.

Fixes #801.

## What Changes

- **Version-gated emission**: Gate scaffold output on a
  shared version-sniff helper in the new
  `internal/runtimeversion` leaf package (strategic task
  T012): the existing runtime-version probe
  (`runtimeVersion`, today at
  `internal/scaffold/plugin_activation.go:19`) moves into
  the leaf package, which imports neither scaffold nor
  setup, so no import cycle exists; scaffold, doctor, and
  installer all delegate to it. When the
  helper reports v1, `uf init` emits the current v1-shaped
  `opencode.json` and package assets. When it reports v2,
  it emits v2-native shapes: `plugins` object form,
  `mcp.servers` nesting, `permissions` array, `agents` and
  `system` entries, `experimental.todo: true`, and the
  `external_directory` ask rule that preserves v1's
  deny-by-default posture under v2's allow-by-default.
  When the version cannot be determined, `uf init` fails
  closed (no silent shape fallback, no partial config).
  Existing v1 individual-file plugin entries are migrated
  to v2 directory form without duplicate registration.

- **Scaffold drift tests**: Extend the existing drift gate
  (`TestEmbeddedAssets_MatchSource` and related
  scaffold tests) to assert both emission shapes. Custom
  packs `*-custom.md` remain exempt as user-owned
  deployment templates, per existing convention.

- **Embedded mirror**: Update
  `internal/scaffold/assets/opencode/package.json` (and its
  lockfile mirror handling) to carry the pinned
  `@opencode/plugin` dependency at `2.6.6` alongside
  `@opencode-ai/plugin` `1.19.0`. Update
  `internal/scaffold/testdata/plugin-package-provenance.json`
  pin set and `VerifiedAt` timestamp.

- **Doctor**: The `reviewPluginPackages` check in
  `internal/doctor/checks.go` learns the new pin and
  reports which major is installed. Update
  `review_plugins_test.go` fixtures, including the `9.9.9`
  broken-lock case, to cover the new pin.

- **Installer**: Add an explicit v2 install path to
  `internal/setup/setup.go`, opt-in via the `--opencode`
  value flag (`uf setup --opencode v2`) until cutover
  (default flips in Phase 5). Honor existing version-manager
  pins: if opencode is already managed by `mise` (or
  another version manager) or an explicit version is
  configured, leave it alone instead of installing a second
  unpinned copy through brew or dnf. Never install unpinned
  on machines that pin, and treat detection failures as
  pinned. Pin-honoring is absolute — no flag overrides a
  detected pin. Add post-install and doctor guidance
  reporting which major is installed; v2 installs come
  from `npm @opencode/cli` at an exact version (`2.6.6`)
  with fail-closed sha512 integrity verification, not
  Homebrew.

- **Devcontainer**: Verify `opencode serve --port 4096`
  flags remain valid on the v2 CLI in
  `internal/scaffold/assets/devcontainer/devcontainer.json`.

- **Provenance probe**: Verify the
  `plugin_activation.go` probe resolves tool definitions
  under v2 (directory-form plugin paths, probe stage).

All emission keeps `main` in v1 form. Committed config is
not flipped until cutover (D1, FR-006); dual support is
short-lived feature-branch work, rebased onto `main`.

## Capabilities

### New Capabilities

- None. This change extends existing surfaces to be
  dual-runtime, per the migration's incremental-port model.

### Modified Capabilities

- `scaffold`: Version-gated dual emission for `uf init`,
  embedded mirror gaining the pinned `@opencode/plugin`
  dependency, drift tests asserting both shapes, devcontainer
  serve-flag verification, and provenance-probe resolution
  under v2.
- `setup`: Explicit opt-in v2 install path, pin-honoring
  logic for version-manager-managed opencode, and
  post-install guidance reporting the installed major
  (doctor reporting follows the contract owned by
  SC-FR-030).
- `doctor`: `reviewPluginPackages` awareness of the new
  `@opencode/plugin` pin and richer installed-major
  reporting.

### Removed Capabilities

- None.

## Impact

- **Go code**:
  `internal/runtimeversion/` (new leaf package: the shared
  version-sniff helper and the relocated runtime probe,
  strategic T012),
  `internal/scaffold/plugin_activation.go` (runtime-gated
  emission, probe re-export),
  `internal/scaffold/scaffold.go` and
  `internal/scaffold/assets/` (v2 asset shapes,
  `opencode.json`, package manifests), `internal/doctor/
  checks.go` and `internal/doctor/review_plugins_test.go`
  (new pin), `internal/setup/setup.go` (v2 install path,
  pin-honoring), `internal/scaffold/assets/devcontainer/
  devcontainer.json` (serve flags).

- **Embedded mirror**:
  `internal/scaffold/assets/opencode/package.json` gains
  `@opencode/plugin@2.6.6` alongside
  `@opencode-ai/plugin@1.19.0`; `opencode.json` and plugin
  assets gain v2-native shapes behind the gate.

- **Tests**: Scaffold drift tests assert both v1 and v2
  shapes (custom packs `*-custom.md` exempt);
  `plugin-package-provenance.json` updated; doctor and
  setup contract tests updated; `go test -race -count=1
  ./...` and `make plugin-test` (94% statements floor)
  remain green on both majors.

- **Behavior**: On v1, no observable change. On v2, `uf
  init` produces a working v2-native project; installer
  opt-in flag installs v2 without overwriting pins.
  Post-install and doctor output now names the major.

- **Out of scope**: Fleet plugins (#1177), sandbox image
  matching (#1180), review-action isolation (#1707), per-
  repo cutover — tracked separately in epic #1854.

- **CI / release**: No new required checks; the existing v1
  suite and plugin coverage floor must stay green. Pin v2
  exactly and name `2.6.6` in the PR, per Gatekeeping.
  Council review on v1 approves before merge.

- **Documentation**: User-facing change for downstream
  projects and the fleet, so the Documentation gate applies
  and the in-repo and `unbound-force/website` documentation
  issues are filed before PR merge.

## Constitution Alignment

Assessed against the Unbound Force org constitution (six
active principles, v1.4.0).

### I. Autonomous Collaboration

**Assessment**: PASS

This change preserves artifact-based collaboration. Dual
emission is selected at `uf init` time from the
`runtimeVersion` probe; no hero requires synchronous
interaction with another to produce its output. Scaffolded
projects remain self-describing, and the provenance probe
still produces its envelope regardless of major.

### II. Composability First

**Assessment**: PASS

Every hero remains independently installable. `uf init`
with a v1 runtime produces exactly today's v1 output; with
v2 it produces the equivalent v2-native output. No new
mandatory dependency is added — `@opencode/plugin` is a
pinned runtime dependency only when the scaffold is on v2
paths, and the installer opt-in flag is additive.

### III. Observable Quality

**Assessment**: PASS

Scaffold output and installer actions carry provenance
(post-install and doctor guidance name the installed major;
drift tests and `plugin-package-provenance.json` record the
exact pins and verification times). Machine-parseable
quality is maintained via the existing drift gate and
doctor JSON.

### IV. Testability

**Assessment**: PASS

All new behavior is exercised through injected
dependencies (`ExecCmd`, `LookPath`, `ReadFile`,
`WriteFile`, `Getenv`, version-manager detection) and the
existing table-driven drift and doctor contract suites.
Both emission shapes are asserted; the `9.9.9` broken-lock
case continues to be covered.

### V. Security by Default

**Assessment**: PASS

v2 changes `external_directory` from deny-by-default to
allow-by-default. This change preserves the v1 security
posture by emitting the explicit ask rule when v2 is
detected, closing the failure class already observed in
#962. Installer pin-honoring prevents an unpinned brew/dnf
install from shadowing a managed, audited binary.

### VI. Deterministic Execution

**Assessment**: PASS

Version-gated emission is a deterministic branch on
`runtimeVersion`, not prose-mediated judgment. The existing
runtime-version probe remains the sole version decision;
scaffold and installer steps reuse it rather than adding a
second detection path. Drift tests and the
`plugin-package-provenance.json` record keep the
deterministic path auditable.

