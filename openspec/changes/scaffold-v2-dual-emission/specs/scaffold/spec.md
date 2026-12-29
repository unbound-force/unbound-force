<!-- capability: scaffold
     change: scaffold-v2-dual-emission
     originating_issue: 801
     Phase 2 scaffold dual-emission: version-gated output,
     embedded mirror, drift tests, devcontainer, probe,
     upgrade path. Design rationale and rejected
     alternatives: design.md (D1-D9). Strategic spec:
     specs/039-opencode-v2-migration (FR-018, FR-020). -->

Requirement numbering: SC-FR-025 through SC-FR-031 are
allocated for this change. SC-FR-021 through SC-FR-024
are allocated to the unarchived sibling delta
`init-retry-model-run` (model-run retry, timeout and
attempt budget); SC-FR-020 to
`uf-init-update-divisor-personas` (tool-owned Divisor
personas); SC-FR-032 and above remain reserved for future
scaffold changes. SC-FR-001 through SC-FR-019 are
allocated across prior scaffold deltas
(review-council-multi-model-fanout and successors
SC-FR-001..006; model-matrix-delegation SC-FR-007;
model-matrix-scaffold-deployment SC-FR-008..010;
init-override-stubs-gitignore-sync SC-FR-011..015;
heredoc-ban-escaped-and-ansic SC-FR-016; reserved
SC-FR-017..018; warn-stale-agent-model-pins; and
fix-init-gitignore-gaps SC-FR-019). The setup capability
carries SETUP-FR-001..002 in the sibling delta
`specs/setup/spec.md` under this same change.

## ADDED Requirements

### Requirement: Version-Gated Dual Emission

**ID: SC-FR-025** This requirement MUST be satisfied.

`uf init` MUST emit version-gated output. The sole
version decision point MUST be the shared version-sniff
helper in the new `internal/runtimeversion` leaf package
(strategic spec task T012), created by this change: the
existing runtime probe (`runtimeVersion`, today at
`internal/scaffold/plugin_activation.go:19`) moves into
the leaf package, which imports neither scaffold nor
setup, so no scaffold ↔ setup import cycle exists;
scaffold, doctor, and installer MUST delegate to the
helper and MUST NOT introduce a second version detector. When the helper
reports v1, the scaffold MUST produce the current v1-shaped
`opencode.json`, `package.json`, and plugin assets. When it
reports v2, it MUST produce v2-native shapes: `plugins`
object form, `mcp.servers` nesting, `permissions` array,
`agents` and `system` entries, `experimental.todo: true`,
and the `external_directory` ask rule that preserves v1's
deny-by-default security posture under v2's
allow-by-default. The ask rule MUST travel in the emitted
`opencode.json` itself, as a `permissions` array entry of
type `ask` covering paths outside the project directory
(`OPENCODE_PERMISSION` is inert on v2, so the rule cannot
travel through the environment). The emitted entry MUST
byte-match a golden excerpt captured from the verified
`@opencode/cli@2.6.6` permissions surface and stored under
`internal/scaffold/testdata/` (the `ask_rule_excerpt`
entity defined in `data.md`); the drift tests (SC-FR-027)
MUST assert its presence in every v2 emission, MUST fail
any v2 emission that omits it, and MUST leave v1 emission
unchanged. The version probe MUST be bounded:
`opencode --version` MUST complete within a default of 5
seconds, configurable for slow environments within a valid
positive range of 1 second to 60 seconds inclusive; a
configured value that is non-numeric, non-positive, or
outside that range MUST fail fast with an error naming the
accepted bounds rather than hang or silently clamp, and
expiry counts as a probe failure. When the version cannot
be determined definitively (probe exec error, malformed
version output, timeout, or a well-formed version whose
major is neither 1 nor 2 — for example `3.0.0`), `uf init`
MUST fail closed: it
MUST NOT silently
emit either shape, it MUST surface a prominent error
naming the probe failure and requiring operator action,
and it MUST NOT leave partial configuration behind. All
emitted files MUST be written only within the target
directory through the existing scaffold write path (safe
path joins, existing `isToolOwned`/`isNeverOverwrite`
conventions); a symlinked path whose resolution escapes
the target directory MUST be refused, and a path whose
resolution revisits a directory already traversed on the
same resolution — a symlink loop (`ELOOP`, including
loops through intermediate directories) — MUST be refused
exactly like a symlink escape, with an error naming the
offending path.

#### Scenario: v1 runtime produces v1-shaped project

- **GIVEN** a v1 binary on PATH (probe reports major 1)
- **WHEN** `uf init` runs in an empty target directory
- **THEN** the scaffolded `opencode.json` MUST be v1-
  shaped, `package.json` MUST carry
  `@opencode-ai/plugin@1.19.0`, and the project MUST start
  on the v1 binary

#### Scenario: v2 runtime produces v2-native project

- **GIVEN** a v2 binary on PATH (probe reports major 2)
- **WHEN** `uf init` runs in an empty target directory
- **THEN** the scaffolded `opencode.json` MUST contain the
  `plugins` object form, `mcp.servers` nesting, a
  `permissions` array, `experimental.todo: true`, and the
  `external_directory` ask rule, and the project MUST
  start on the v2 binary

#### Scenario: Ask rule byte-matches the golden excerpt

- **GIVEN** the golden ask-rule excerpt captured from the
  verified `@opencode/cli@2.6.6` permissions surface,
  stored under `internal/scaffold/testdata/`
- **WHEN** `uf init` emits a v2-shaped `opencode.json`
- **THEN** its `permissions` array MUST contain an entry
  that byte-matches the golden excerpt, and a v2 emission
  omitting the entry MUST fail the drift test

#### Scenario: v2 project not produced on v1

- **GIVEN** a v1 binary on PATH
- **WHEN** `uf init` runs
- **THEN** the output MUST NOT contain v2-only shapes
  (`permissions` array, `mcp.servers` nesting)

#### Scenario: Probe failure fails closed

- **GIVEN** a runtime whose `opencode --version` output
  cannot be parsed, or a probe that errors or exceeds its
  5-second default bound
- **WHEN** `uf init` runs
- **THEN** it MUST NOT silently emit either shape, MUST
  surface a prominent error naming the probe failure and
  requiring operator action, and MUST leave no partial
  configuration behind

#### Scenario: Unknown major fails closed

- **GIVEN** a runtime whose `opencode --version` reports a
  well-formed semver whose major is neither 1 nor 2 (e.g.
  `3.0.0`)
- **WHEN** `uf init` runs
- **THEN** it MUST treat the result as a probe failure —
  no silent emission of either shape, a prominent error
  naming the unsupported version and requiring operator
  action, and no partial configuration left behind

#### Scenario: Invalid configured timeout fails fast

- **GIVEN** an operator-configured probe timeout that is
  non-numeric, non-positive, or outside the 1–60 second
  valid range
- **WHEN** `uf init` starts the version probe
- **THEN** it MUST fail fast with an error naming the
  accepted bounds, before any probe execution or emission

#### Scenario: Symlink loop refused

- **GIVEN** a target directory containing a symlink chain
  that loops — resolution revisits an already-traversed
  path or raises `ELOOP`
- **WHEN** `uf init` would write an emitted asset through
  that path
- **THEN** the write MUST be refused exactly like a
  symlink escape, with an error naming the offending path

#### Scenario: Symlink escape refused

- **GIVEN** a target directory containing a symlink whose
  resolution escapes the target directory
- **WHEN** `uf init` would write an emitted asset through
  that path
- **THEN** the write MUST be refused with an error naming
  the offending path

### Requirement: Embedded Mirror Pinned at 2.6.6

**ID: SC-FR-026** This requirement MUST be satisfied.

The embedded mirror at
`internal/scaffold/assets/opencode/package.json` MUST carry
the pinned `@opencode/plugin` dependency at `2.6.6`
alongside `@opencode-ai/plugin@1.19.0` and `zod@4.6.6`,
with exact pins per the Gatekeeping rule in `AGENTS.md`.
The change MUST name `2.6.6` in the PR description. The
file `internal/scaffold/testdata/
plugin-package-provenance.json` MUST list the new pin in its
pin set and MUST update `VerifiedAt` to the merge date.
The mirror deliberately diverges from the canonical
`.opencode/package.json` by its `devDependencies` block
(D2a precedent), and `uf init` MUST preserve a target's
existing `devDependencies` while adding or bumping shipped
runtime pins.

#### Scenario: Embedded manifest carries both plugin pins

- **GIVEN** the embedded package manifest after this change
- **WHEN** its `dependencies` are inspected
- **THEN** it MUST contain `@opencode-ai/plugin` at
  `1.19.0` and `@opencode/plugin` at `2.6.6`

#### Scenario: Provenance records the new pin

- **GIVEN** the provenance file after this change
- **WHEN** its `packages` are inspected
- **THEN** it MUST list `@opencode/plugin@2.6.6` with
  `VerifiedAt` on or after the merge date

#### Scenario: Target devDependencies preserved

- **GIVEN** a target `.opencode/package.json` with
  existing `devDependencies` (e.g., `vitest`)
- **WHEN** `uf init` merges the shipped manifest
- **THEN** the target's `devDependencies` MUST be preserved
  and shipped runtime pins MUST be added or bumped

### Requirement: Drift Tests Enforce Both Emission Shapes

**ID: SC-FR-027** This requirement MUST be satisfied.

Scaffold drift tests MUST assert both emission shapes. The
test matrix MUST run the emitter with a mocked
`runtimeVersion` returning v1 and v2 and MUST compare the
output against golden files for each. Custom packs
`*-custom.md` MUST remain exempt as user-owned templates,
per the existing `isToolOwned` convention. The tests MUST
fail when either shape drifts from its golden file.

#### Scenario: v1 shape drift fails

- **GIVEN** a golden file for the v1 emission shape
- **WHEN** the emitter runs with a mocked v1 version and
  the output differs from the v1 golden
- **THEN** the drift test MUST fail naming the drifted
  file

#### Scenario: v2 shape drift fails

- **GIVEN** a golden file for the v2 emission shape
- **WHEN** the emitter runs with a mocked v2 version and
  the output differs from the v2 golden
- **THEN** the drift test MUST fail naming the drifted
  file

#### Scenario: Custom packs remain exempt

- **GIVEN** a custom pack `*-custom.md` present in the
  target
- **WHEN** the drift test runs
- **THEN** the file MUST be ignored and MUST NOT cause a
  failure

### Requirement: Devcontainer Serve Flags Verified on v2

**ID: SC-FR-028** This requirement MUST be satisfied.

The devcontainer definition at
`internal/scaffold/assets/devcontainer/devcontainer.json`
with `postStartCommand`
`opencode serve --port 4096` MUST be verified to remain
valid on the v2 CLI. The check MUST assert the flag set
against both majors (v1 and v2 help output) and MUST fail
when a flag is removed or renamed on v2.

#### Scenario: Serve flags valid on v2

- **GIVEN** a v2 binary
- **WHEN** `opencode serve --help` output is inspected
- **THEN** it MUST include `--port` and the devcontainer's
  `postStartCommand` flags MUST be present

#### Scenario: Flag removal fails verification

- **GIVEN** a v2 binary whose `serve` no longer supports
  `--port`
- **WHEN** the devcontainer verification runs
- **THEN** it MUST fail naming the missing flag

### Requirement: Provenance Probe Resolves Under v2

**ID: SC-FR-029** This requirement MUST be satisfied.

The probe in `internal/scaffold/plugin_activation.go`
(METHOD `runReviewPluginProbe`) MUST resolve tool
definitions under v2. Both phases (provider-free
`opencode debug config` and tool-definition check) MUST
succeed when the binary is v2 and plugin paths are in
directory form. The probe MUST keep its existing isolation
via `pluginProbeDirectoryName`.

#### Scenario: Probe resolves tool definitions on v2

- **GIVEN** a v2 binary on PATH
- **WHEN** `runReviewPluginProbe` runs with
  `toolDefinitions` true and directory-form plugin paths
- **THEN** it MUST not return an error

#### Scenario: Probe fails when tool missing on v2

- **GIVEN** a v2 binary whose plugin fails to define
  `invoke_agent`
- **WHEN** `runReviewPluginProbe` runs
- **THEN** it MUST return an error naming the missing tool

### Requirement: Doctor Reports New Pin and Major

**ID: SC-FR-030** This requirement MUST be satisfied.

The doctor check `reviewPluginPackages` in
`internal/doctor/checks.go` MUST include `@opencode/plugin`
in its declared runtime pin set. Doctor output MUST report
which major is installed (v1 vs v2) alongside the package
check, through a defined output contract: the doctor JSON
payload MUST carry the installed major and exact version
as named fields on the opencode check
(`installed_major`, `installed_version`), and the
human-readable text output MUST state the installed major
and version. This requirement is the single owner of
that doctor output contract: no other capability or
requirement may re-declare its fields; sibling
requirements reference SC-FR-030 instead. Fixtures in
`internal/doctor/review_plugins_test.go`
MUST cover the new pin, including the `9.9.9` broken-lock
case.

#### Scenario: Doctor includes new pin

- **GIVEN** `reviewPluginPackages` after this change
- **WHEN** its declared set is inspected
- **THEN** it MUST contain `@opencode-ai/plugin` and
  `@opencode/plugin`

#### Scenario: Doctor reports installed major

- **GIVEN** a system with opencode `2.6.6`
  (`@opencode/plugin@2.6.6`) installed
- **WHEN** `uf doctor` runs
- **THEN** its text output MUST state that v2 (`2.6.6`) is
  installed and its JSON payload MUST carry
  `installed_major` "2" and `installed_version` "2.6.6" on
  the opencode check

#### Scenario: Broken lock fixture still covered

- **GIVEN** a `.opencode/package.json` declaring
  `@opencode-ai/plugin@9.9.9` (broken lock)
- **WHEN** `uf doctor` runs the review-plugin check
- **THEN** it MUST report the mismatch

### Requirement: Upgrade Migrates Plugin Paths

**ID: SC-FR-031** This requirement MUST be satisfied.

When `uf init` runs on a target whose existing
`opencode.json` carries v1 individual-file plugin entries
and the shared version helper reports v2, the scaffold
MUST migrate those entries to v2 directory-form entries
and MUST NOT leave duplicate registrations: after
migration, each plugin MUST appear exactly once, in
directory form. Re-running `uf init` on an
already-migrated target MUST be idempotent — each plugin
still appears exactly once.

#### Scenario: File entries migrate to directory form

- **GIVEN** a target whose `opencode.json` registers a
  plugin as an individual file (v1 form)
- **WHEN** `uf init` runs with v2 detected
- **THEN** the entry MUST be replaced by a directory-form
  entry and the plugin MUST be registered exactly once

#### Scenario: Re-run is idempotent

- **GIVEN** a target already migrated to directory-form
  entries
- **WHEN** `uf init` runs again with v2 detected
- **THEN** each plugin MUST still appear exactly once,
  with no duplicate registration

## MODIFIED Requirements

None.

## REMOVED Requirements

None — no capability is removed.
