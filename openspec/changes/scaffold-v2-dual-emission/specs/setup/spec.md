<!-- capability: setup
     change: scaffold-v2-dual-emission
     originating_issue: 801
     Installer dual-runtime: pin-honoring and explicit v2
     install path. Design rationale: design.md (D6).
     Strategic spec: specs/039-opencode-v2-migration
     (FR-019, FR-020). -->

Requirement numbering: SETUP-FR-001 through
SETUP-FR-002 are allocated for this change. SETUP-FR-003
and above are reserved for future setup changes. The
scaffold capability carries SC-FR-025..031 in the sibling
delta `specs/scaffold/spec.md` under this same change.

## ADDED Requirements

### Requirement: Installer Honors Version-Manager Pins

**ID: SETUP-FR-001** This requirement MUST be satisfied.

`uf setup` MUST honor existing version-manager pins. When
opencode is already managed by a version manager or an
explicit version is configured, the installer MUST leave
it alone instead of installing a second unpinned copy
through brew or dnf. It MUST never install unpinned on
machines that pin. The pin detection MUST cover at least
these signals, all resolved through injected dependencies
(`LookPath`, `Getenv`, `ExecCmd`, `ReadFile`) so it is
testable without external services:

- `mise` on PATH together with a config declaring an
  opencode pin (`mise.toml` or `.mise.toml` in the target
  or home directory, `~/.config/mise/config.toml`, or a
  `.tool-versions` file listing opencode);
- `asdf` on PATH together with a `.tool-versions` file
  listing opencode;
- an explicit opencode version configured through a
  version-manager environment variable (e.g.
  `MISE_OPencode_VERSION` or the manager's equivalent).

When a positive pin signal is found, `uf setup` MUST skip
the brew/dnf install and MUST report the skip with the
detected manager name, both in the human-readable output
and as a named field in any machine-parseable summary.
When a detection step itself fails (unreadable or
malformed config, lookup error), the installer MUST treat
the machine as pinned and skip with a warning naming the
failed signal — it MUST NOT fall through to an unpinned
install on an uncertain host. Detection reads are
path-safe, the reciprocal of the scaffold write guard:
every candidate path MUST resolve within the scope it
names (the target directory, the home directory, or the
standard config location); a candidate whose resolution
escapes that scope — a symlink escape, a `..` traversal,
or a symlink chain that loops (resolution revisits an
already-traversed path or raises `ELOOP`) —
MUST be rejected as an unreadable signal and treated
exactly like a failed detection step (fail-safe: treated
as pinned, skipped with a warning naming the rejected
path).

#### Scenario: Mise-managed binary is left alone

- **GIVEN** a machine where `mise` manages opencode
  (e.g., `.tool-versions` or `mise.toml` declares a pin)
- **WHEN** `uf setup` runs without an explicit v2 flag
- **THEN** it MUST NOT invoke `brew` or `dnf` to install
  opencode and MUST report that the managed pin is
  honored, naming `mise`

#### Scenario: Unpinned install blocked on pinning host

- **GIVEN** a machine with a version-manager pin for
  opencode
- **WHEN** `uf setup` would otherwise install opencode
  unpinned via the default path
- **THEN** it MUST skip the unpinned install and MUST
  report the skip with the detected manager name

#### Scenario: Detection failure fails safe

- **GIVEN** a machine where a pin-detection read fails
  (unreadable or malformed config)
- **WHEN** `uf setup` runs
- **THEN** it MUST treat the machine as pinned, skip the
  install, and emit a warning naming the failed signal

#### Scenario: Symlink-escaped detection path rejected

- **GIVEN** a pin-detection candidate path that is a
  symlink resolving outside the scope it names
- **WHEN** `uf setup` runs pin detection
- **THEN** the signal MUST be rejected as unreadable, the
  machine MUST be treated as pinned with the install
  skipped, and a warning MUST name the rejected path

#### Scenario: Non-managed host still installs

- **GIVEN** a machine with no version-manager pin for
  opencode
- **WHEN** `uf setup` runs and opencode is missing
- **THEN** it MUST proceed with the normal install path

### Requirement: Explicit Opt-In v2 Install Path

**ID: SETUP-FR-002** This requirement MUST be satisfied.

The installer MUST provide an explicit v2 install path
that is opt-in via the `--opencode` value flag
(`uf setup --opencode v2`) until cutover (default flips
in Phase 5, per FR-019). The flag accepts exactly two
values, case-sensitive: `v1` and `v2`. Any other received
value — an empty string, a differently-cased spelling
(e.g. `V2`), an unknown token, an overlong value, or a
value carrying shell metacharacters or any other
injection payload — MUST fail closed: the installer MUST
abort before any install or detection step with an error
that names the received value and the accepted set, MUST
NOT fall back to a default major, MUST NOT pass the raw
value to any downstream command, config write, or
environment variable, and MUST leave no partial state.
When the flag is given as `v2`, the installer MUST
install v2 from `npm @opencode/cli` at an exact version
(`2.6.6`), not Homebrew. Every network step (npm fetch and
install) MUST be bounded at a default of 120 seconds,
configurable for slow environments within a valid
positive range of 1 second to 900 seconds inclusive; a
configured value that is non-numeric, non-positive, or
outside that range MUST fail fast with an error naming
the accepted bounds rather than hang or silently clamp.
The install MUST
verify integrity fail-closed: the fetched package MUST be
verified against the recorded sha512 `dist.integrity`
digest for `@opencode/cli@2.6.6` (the npm registry
integrity, recorded in this repository's pinned
provenance data), and on mismatch the installer MUST
abort with an error naming the expected and observed
digests, leaving no partial install state. Installation
failures (network error, step expiry, permission denied,
disk full) MUST abort with a contextual wrapped error and
MUST NOT
leave partial install state. Pin-honoring is absolute:
no flag overrides a detected pin (per SETUP-FR-001). An
operator who wants v2 through `uf setup` on a pinning
host must change the pin themselves — a visible,
auditable action in their own version-manager config.
Post-install output MUST report which major is installed:
the post-install summary MUST print a line naming the
installed major and exact version. `uf doctor` reporting
follows the doctor output contract owned by SC-FR-030
(installed major and version on the opencode check); this
requirement MUST NOT re-declare those fields.

#### Scenario: Opt-in flag installs pinned v2 from npm

- **GIVEN** a machine with no version-manager pin
- **WHEN** `uf setup --opencode v2` runs
- **THEN** it MUST install `@opencode/cli@2.6.6` via npm
  at an exact version, MUST NOT use Homebrew as the v2
  source, and MUST verify the package integrity before
  completing the install

#### Scenario: Integrity mismatch aborts install

- **GIVEN** a fetched `@opencode/cli` package whose
  integrity does not match the recorded sha512 digest
  for `2.6.6`
- **WHEN** the v2 install path verifies the package
- **THEN** it MUST abort the install with an error naming
  the expected and observed digests and MUST leave no
  partial install state

#### Scenario: Network step expiry aborts fail-closed

- **GIVEN** an npm fetch or install step that exceeds its
  120-second default bound
- **WHEN** the v2 install path runs
- **THEN** it MUST abort with a contextual wrapped error
  naming the expired step and MUST leave no partial
  install state

#### Scenario: Post-install reports installed major

- **GIVEN** a machine where the v2 path installed `2.6.6`
- **WHEN** `uf setup` completes
- **THEN** its output MUST state that v2 (`2.6.6`) is now
  installed

#### Scenario: Invalid flag value fails closed

- **GIVEN** `uf setup --opencode` invoked with a value
  other than exactly `v1` or `v2` (empty, differently
  cased, an unknown token, overlong, or an injection
  payload)
- **WHEN** the installer parses the flag
- **THEN** it MUST abort before any install or detection
  step with an error naming the received value and the
  accepted set, MUST NOT fall back to a default major,
  MUST NOT pass the raw value downstream, and MUST leave
  no partial state

#### Scenario: Invalid configured npm bound fails fast

- **GIVEN** an operator-configured npm step bound that is
  non-numeric, non-positive, or outside the 1–900 second
  valid range
- **WHEN** the v2 install path starts
- **THEN** it MUST fail fast with an error naming the
  accepted bounds, before any network step

#### Scenario: Doctor reports v2 after install

- **GIVEN** a machine where opencode `2.6.6` is installed
- **WHEN** `uf doctor` runs
- **THEN** its output MUST report v2 and the exact version

#### Scenario: Pin still honored on explicit v2 request

- **GIVEN** a machine where `mise` manages opencode
- **WHEN** `uf setup --opencode v2` runs
- **THEN** it MUST honor the existing pin and MUST NOT
  install a second copy, reporting the skip with the
  detected manager name

## MODIFIED Requirements

None.

## REMOVED Requirements

None — no capability is removed.
