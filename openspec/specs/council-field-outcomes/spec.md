# council-field-outcomes Specification

## Purpose
Measure what happens to council findings in the field: read the
review-dispatch and feedback-triage artifacts a fleet leaves behind,
label each finding's real-world outcome, and report outcomes so
reviewers and their verdicts can be calibrated against what people
actually fixed.

## Requirements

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
