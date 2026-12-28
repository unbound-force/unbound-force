<!-- capability: council-field-outcomes
     change: finding-action-verdict
     requirement ids: CFO-FR-001 to CFO-FR-002 allocated here -->

Requirement numbering: this change allocates CFO-FR-001
through CFO-FR-002, the first numbered ids in the
`council-field-outcomes` capability (no live requirements
exist at `openspec/specs/council-field-outcomes/spec.md`
yet; the open `council-field-outcomes` change's ten
requirements are unnumbered predecessors, per the
unnumbered-predecessor exception recorded by
`fix-pinact-gaze-pin`). CFO-FR-003..CFO-FR-020 remain
reserved for future council-field-outcomes changes. No
other active council-field-outcomes delta allocates
numbered ids. Sibling capabilities' numbered requirements
live in their own deltas (for example this change's
finding-action-verdict delta's FAV-FR ids). Requirement
ids MUST stay inside the allocated range.

## ADDED Requirements

### Requirement: Rows carry the finding's verdict

**ID: CFO-FR-001** This requirement MUST be satisfied.

The field-outcomes tool MUST read review-dispatch 1.0.0 and 1.1.0
artifacts, and each row MUST carry the finding's `action` and
`effort` when the finding has them and leave them empty when it
does not. Row keys MUST NOT change.

#### Scenario: A 1.1.0 artifact

- **GIVEN** a 1.1.0 dispatch artifact whose finding is `defer`,
  effort `S`
- **WHEN** the tool collects it
- **THEN** the finding's row has action `defer` and effort `S`,
  and the same key it would have without them

### Requirement: The report calibrates verdicts

**ID: CFO-FR-002** This requirement MUST be satisfied.

The report MUST add a "By action" group, with findings that have
no verdict shown as their own line, and a per-reviewer table of
acted-on rates for `act-now`, `defer` and `dont-act` over triaged
findings, and MUST count `dont-act` findings whose outcome is
`fixed-in-pr` or `fixed-later`.

#### Scenario: A reviewer's verdicts

- **GIVEN** triaged findings from one reviewer: four `act-now`,
  three acted on, and four `dont-act`, one fixed later
- **WHEN** the report is written
- **THEN** the reviewer's row shows `act-now` 3/4 and `dont-act`
  1/4, and the dont-act-later-fixed count includes that one
