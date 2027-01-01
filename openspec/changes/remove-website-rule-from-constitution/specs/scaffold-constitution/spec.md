<!-- capability: scaffold-constitution
     change: remove-website-rule-from-constitution
     originating_issue: 1618
     Remove the Cross-Repo Documentation rule from the scaffolded
     constitution template so fresh scaffolds do not inherit an
     org-specific website routing requirement. See proposal.md for
     the hard-coded target and isNeverOverwrite context, and
     design.md D1-D2 for the two-file edit. -->

Requirement numbering: SC-FR-001 through SC-FR-002 are allocated
for this change. SC-FR-003 through SC-FR-020 are reserved for
future scaffold-constitution changes. No prior
scaffold-constitution delta allocates numbered ids. Sibling
capabilities' requirements live in their own deltas (for
example, doctor's DR-FR ids in
specs/doctor/spec.md of this change). Requirement ids MUST stay
inside the allocated range.

## ADDED Requirements

### Requirement: Constitution template without website rule

**ID: SC-FR-001** This requirement MUST be satisfied.

The scaffolded constitution template MUST NOT contain a
Cross-Repo Documentation bullet that directs repos to
create GitHub issues in `unbound-force/website`. Both
template copies MUST omit the bullet in its entirety, and
every other Development Workflow bullet MUST remain
verbatim.

#### Scenario: Fresh scaffold has no website reference

- **GIVEN** a fresh `uf init` deployment from this change
- **WHEN** the deployed `.specify/memory/constitution.md`
  is read
- **THEN** the file MUST NOT contain the substring
  `unbound-force/website`
- **AND** the file MUST still contain the Development
  Workflow section's remaining bullets — Branching, Code
  Review, Continuous Integration, Releases, Commit
  Messages, Spec-Driven Development, Gatekeeping
  Integrity, Phase Discipline — with their existing
  wording and blank-line spacing

#### Scenario: Both template copies omit the bullet

- **GIVEN** the runtime source
  (`.specify/memory/constitution.md`) and the embedded
  mirror
  (`internal/scaffold/assets/specify/memory/constitution.md`)
  after this change
- **WHEN** each file is scanned for `unbound-force/website`
- **THEN** both files MUST NOT contain that anchor
- **AND** no fragment of the removed bullet — bold lead,
  destination repository reference, or exemption
  sentence — MUST remain in either file

#### Scenario: Non-UF repo no longer inherits website MUST

- **GIVEN** a repository outside the unbound-force
  organization
- **WHEN** it is scaffolded with `uf init`
- **THEN** its deployed constitution MUST NOT require filing
  issues on `unbound-force/website`

### Requirement: Constitution still protects user ownership

**ID: SC-FR-002** This requirement MUST be satisfied.

The scaffold MUST preserve the `isNeverOverwrite` guard for
`specify/memory/constitution.md` (the user-owned constitution)
so existing constitutions are not overwritten by template
updates, even with `--force`. The migration of already-
scaffolded repos to the new template content MUST occur
through the doctor advisory (DR-FR-001), not through
automatic file mutation.

#### Scenario: Existing constitution is not overwritten

- **GIVEN** a repo already scaffolded before this change
- **WHEN** `uf init --force` runs after this change
- **THEN** the repo's `.specify/memory/constitution.md`
  MUST NOT be overwritten with the new template content

#### Scenario: Advisory guides migration instead

- **GIVEN** a repo whose constitution still contains the
  Cross-Repo Documentation bullet
- **WHEN** `uf doctor` runs
- **THEN** the output MUST include a Warn advisory
  identifying the file and recommending deletion of the
  bullet (per DR-FR-001)

## MODIFIED Requirements

None.

## REMOVED Requirements

### Requirement: Cross-Repo Documentation bullet

The constitution template previously contained a Development
Workflow bullet requiring a GitHub issue in
`unbound-force/website` for user-facing changes. This
requirement is removed: no repository scaffolded after
this change inherits an `unbound-force/website` routing
rule from the template.

Previously: the Development Workflow section contained
`- **Cross-Repo Documentation**: When a change affects
user-facing behavior, hero capabilities, CLI commands, or
workflows, a GitHub issue MUST be created in the
unbound-force/website repository to track any required
documentation or website updates. The issue MUST be created
before the implementing PR is merged. Changes that are
purely internal (refactoring, test-only, CI-only) are
exempt.`
