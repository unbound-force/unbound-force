<!-- capability: speckit-testreview-docs
     change: audit-speckit-testreview-dispatch-docs
     originating_issue: 756 -->

## ADDED Requirements

### Requirement: Dispatch Prose Matches Output Contract

**ID: SRD-FR-001** This requirement MUST be satisfied.

Every reference to `dispatch_review_runs` or `consolidate_dispatch`
in `.opencode/commands/speckit.testreview.md` MUST describe the
tools' actual output contracts: `dispatch_review_runs` returns a
counts-only summary (no findings, no proposals, no advisories reach
the model from it); `consolidate_dispatch` is the sole retrieval path
for consolidated data, called once per dispatch with no provenance;
can be used without provenance for the summary preview; and lesson
proposals carry the `{agent, information, tag, category}` shape.
References that contradict these contracts MUST be corrected.

#### Scenario: Counts-only return

- **GIVEN** the command instructs the model to read
  `dispatch_review_runs`' result for findings or proposals
- **WHEN** the audit examines the reference
- **THEN** the prose is corrected to consume the no-provenance
  `consolidate_dispatch` summary call instead

#### Scenario: Provenance misuse

- **GIVEN** the command instructs a `consolidate_dispatch` call with
  provenance for retrieval purposes, or a repeated retrieval call
- **WHEN** the audit examines the reference
- **THEN** the prose is corrected to a single no-provenance
  retrieval call

#### Scenario: Proposals shape

- **GIVEN** the command describes storing lesson proposals
- **WHEN** the audit examines the reference
- **THEN** the described shape is exactly
  `{agent, information, tag, category}` (no `reference` field)

### Requirement: Mirror Consistency

**ID: SRD-FR-002** This requirement MUST be satisfied.

If the command is mirrored under
`internal/scaffold/assets/opencode/commands/`, the mirror MUST remain
byte-identical to the command after this change, and any pinning
test that validates the mirror MUST pass unmodified.

#### Scenario: Mirror drift

- **GIVEN** corrections applied to the command
- **WHEN** the scaffold drift test runs
- **THEN** it passes with identical content in both locations
