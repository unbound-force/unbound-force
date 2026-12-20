<!-- capability: doctor
     change: remove-website-rule-from-constitution
     originating_issue: 1618
     Flag constitutions that still contain the removed Cross-Repo
     Documentation rule so owners of already-scaffolded repos know
     to delete it. See proposal.md for isNeverOverwrite context
     and design.md D3-D4 for advisory semantics. -->

Requirement numbering: DR-FR-001 is allocated for this change.
DR-FR-002 through DR-FR-020 are reserved for future doctor
changes. No prior doctor delta allocates numbered ids. Sibling
capabilities' requirements live in their own deltas (for example,
scaffold-constitution's SC-FR ids in
specs/scaffold-constitution/spec.md of this change).
Requirement ids MUST stay inside the allocated range.

## ADDED Requirements

### Requirement: Doctor flags stale website rule

**ID: DR-FR-001** This requirement MUST be satisfied.

`uf doctor` MUST include an advisory check that flags a
constitution still containing the Cross-Repo Documentation
rule. The result MUST be `Severity: Warn` (never `Fail`),
MUST NOT auto-mutate the constitution, and MUST NOT block
CI.

#### Scenario: Constitution with stale rule is flagged

- **GIVEN** a repo whose `.specify/memory/constitution.md`
  still contains `unbound-force/website`
- **WHEN** `uf doctor` runs
- **THEN** the doctor output MUST contain a Warn result
  naming the constitution file and recommending removal of
  the Cross-Repo Documentation bullet

#### Scenario: Clean constitution is not flagged

- **GIVEN** a repo whose `.specify/memory/constitution.md`
  does not contain `unbound-force/website`
- **WHEN** `uf doctor` runs
- **THEN** the doctor output MUST NOT contain a Warn for
  that check — it MUST be reported as Pass or absent

#### Scenario: Match is case-insensitive

- **GIVEN** a constitution whose only reference to the
  removed rule is a case variant of the
  `unbound-force/website` anchor
- **WHEN** `uf doctor` runs
- **THEN** the check MUST flag it exactly as the
  lowercase anchor would be flagged

#### Scenario: Target directory copy is scanned

- **GIVEN** a `TargetDir` other than the repository root
  whose `.specify/memory/constitution.md` contains the
  anchor
- **WHEN** `uf doctor` runs against that target
- **THEN** the check MUST scan the target directory's copy
  and report the same result it would report for the
  repository root

#### Scenario: Advisory does not fail the run

- **GIVEN** any repo where the stale-rule check fires
- **WHEN** `uf doctor` completes
- **THEN** the check's severity MUST be Warn, never Fail
- **AND** the check MUST NOT cause a non-zero exit that
  would block CI pipelines treating doctor Fail as a gate

#### Scenario: Doctor handles missing constitution

- **GIVEN** a repo with no `.specify/memory/constitution.md`
- **WHEN** `uf doctor` runs
- **THEN** the stale-rule check MUST handle the absent file
  without error (Pass or skipped, not a panic or Fail)

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
