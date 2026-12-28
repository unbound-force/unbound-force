<!-- capability: council-field-outcomes
     change: triage-dispatch-link
     requirement ids: CFO-FR-003 to CFO-FR-004 allocated here
       (CFO-FR-001 and CFO-FR-002 belong to
       finding-action-verdict); CFO-FR-005 onward reserved for
       future council-field-outcomes changes -->

## ADDED Requirements

### Requirement: Read feedback-triage 1.2.0

**ID: CFO-FR-003** This requirement MUST be satisfied.

The field-outcomes tool MUST read feedback-triage 1.0.0, 1.1.0
and 1.2.0 artifacts.

#### Scenario: A 1.2.0 artifact

- **GIVEN** a 1.2.0 triage artifact
- **WHEN** the tool collects it
- **THEN** it is read, not skipped for its version

### Requirement: Join by the recorded dispatch

**ID: CFO-FR-004** This requirement MUST be satisfied.

When a triage artifact carries `dispatch_correlation_id` and a
collected council dispatch for the same repo and PR has that
correlation id, the tool MUST join the triage to that dispatch.
Otherwise it MUST use the newest dispatch written no later than
the triage.

#### Scenario: Recorded dispatch is not the newest

- **GIVEN** dispatches D1 and a newer D2 for PR 42, both before
  the triage, and a triage naming D1
- **WHEN** the tool joins
- **THEN** the triage's items match D1's findings

#### Scenario: Recorded dispatch was not collected

- **GIVEN** a triage naming a dispatch the tool did not collect
- **WHEN** the tool joins
- **THEN** it uses the time rule
