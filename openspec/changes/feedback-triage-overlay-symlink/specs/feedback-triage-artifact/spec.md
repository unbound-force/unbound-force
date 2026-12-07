<!-- capability: feedback-triage-artifact
     change: feedback-triage-overlay-symlink
     originating_issue: 1401
     requirement ids: FTA-FR-007 allocated here;
       FTA-FR-008 onward reserved for future
       changes of this capability; sibling
       capabilities (feedback replies,
       address-feedback command integration)
       live under
       openspec/changes/*/specs/<capability>/spec.md -->

## ADDED Requirements

### Requirement: Scaffold Mirror Sync

**ID: FTA-FR-007** This requirement MUST be satisfied.

The scaffold mirror
`internal/scaffold/assets/opencode/lib/feedback-replies.ts`
MUST be byte-identical to
`.opencode/lib/feedback-replies.ts` after the change.
The repository's scaffold-drift guard MUST continue to
pass.

#### Scenario: Drift guard after sync

- **GIVEN** the fixed `.opencode/lib/feedback-replies.ts`
- **WHEN** the scaffold mirror is synced and
  `make check` (including the drift guard) runs
- **THEN** the mirror MUST be byte-identical to the
  source file
- **AND** the drift guard MUST pass

## MODIFIED Requirements

### Requirement: Validation Before Atomic Write

**ID: FTA-FR-004** This requirement MUST be satisfied.

The rendered payload MUST pass a validation mirroring
`schemas/feedback-triage/v1.1.0.schema.json` before
anything is written; a validation failure MUST fail
closed with no file. The write MUST be atomic — a
temp file first, then a rename — creating files with
`0o600` under directories with `0o700`, and MUST
refuse symlinked artifact paths.

The artifact file itself (the leaf) MUST NOT be a
symlink; a symlinked leaf MUST be refused without
following it.

Every path component from the repository root
through the artifact root directory
(`.uf/artifacts/feedback-triage`, inclusive) MUST be
checked: a symlinked component MUST be refused
unless its fully resolved realpath is contained by
the repository root or by the checkout's own overlay
root. Symlink detection on these components MUST
NOT follow the link (lstat semantics, never stat):
the check MUST see the link itself, so dangling and
loop symlinks are caught by the unresolvable-realpath
rule rather than silently passing. Containment MUST
be boundary-aware: both
paths canonicalized (absolute, realpath-resolved),
and a path is contained by an allowed root only
when it equals that root or begins with that root
followed by a path separator. The checkout's
overlay root MUST be derived from the checkout
layout — the checkout's parent directory joined
with the checkout's own name under that parent's
`.uf` directory
(`<parent-of-checkout>/.uf/<checkout-name>`) — and
MUST NOT be derived from the symlink's own target
or from any caller input. A symlinked component
whose realpath cannot be resolved (dangling
symlink, permission failure, or overlay-root
derivation failure) MUST fail closed with
`artifact_error` and no file written. The existing
ENOENT handling for missing components MUST be
preserved.

Previously: The rendered payload MUST pass a
validation mirroring
`schemas/feedback-triage/v1.1.0.schema.json` before
anything is written; a validation failure MUST fail
closed with no file. The write MUST be atomic — a
temp file first, then a rename — creating files with
`0o600` under directories with `0o700`, and MUST
refuse symlinked artifact paths.

#### Scenario: Invalid payload writes nothing

- **GIVEN** a triage record whose `decision` is not
  one of the 1.1.0 enum values
- **WHEN** the tool is called
- **THEN** the tool MUST fail with a structured
  validation error
- **AND** no file MUST exist in the artifact
  directory

#### Scenario: Validation pinned to the samples

- **GIVEN** the checked-in feedback-triage samples
- **WHEN** they run through the tool's payload
  validation
- **THEN** the valid 1.1.0 and 1.0.0 samples MUST pass
  and the `invalid-*` samples MUST fail

#### Scenario: Symlink refusal

- **GIVEN** the target artifact path is a symlink
- **WHEN** the tool is called
- **THEN** the call MUST fail without following the
  symlink

#### Scenario: Overlay-style .uf symlink accepted

- **GIVEN** `.uf` is a symlink whose realpath is
  inside the repository root or inside the checkout's
  overlay root (`<ghws root>/.uf/<repo>`), where the
  overlay root is derived from the checkout layout
  (the checkout's parent directory plus the
  checkout's own name), never from the symlink's
  own target or caller input
- **WHEN** `write_feedback_triage_artifact` writes
  `.uf/artifacts/feedback-triage/pr-<N>-round-<M>.json`
- **THEN** the write MUST succeed
- **AND** the artifact MUST be at its resolved
  location under the allowed root

#### Scenario: Outside-roots symlink still refused

- **GIVEN** a path component between the repository
  root and the artifact root directory (inclusive) is
  a symlink whose realpath escapes both the
  repository root and the checkout's overlay root —
  including a symlinked `.uf/artifacts/feedback-triage`
  directory
- **WHEN** the tool is called
- **THEN** the call MUST fail with `artifact_error`
  carrying "refusing to write through the symlinked
  parent"
- **AND** no artifact MUST be written

#### Scenario: Unresolvable symlink fails closed

- **GIVEN** a symlinked path component whose realpath
  cannot be resolved (dangling link, permission
  failure, or overlay-root derivation failure)
- **WHEN** the tool is called
- **THEN** the call MUST fail with `artifact_error`
- **AND** no artifact MUST be written

## REMOVED Requirements

None.

<!-- scaffolded by uf vdev -->
