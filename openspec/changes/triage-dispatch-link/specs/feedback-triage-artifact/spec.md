<!-- capability: feedback-triage-artifact
     change: triage-dispatch-link
     requirement ids: FTA-FR-008 to FTA-FR-009 allocated here;
       FTA-FR-010 onward reserved for future changes of this
       capability -->

## ADDED Requirements

### Requirement: The artifact names the dispatch it answers

**ID: FTA-FR-008** This requirement MUST be satisfied.

`write_feedback_triage_artifact` MUST write feedback-triage
schema 1.2.0. When given `head_sha`, the payload MUST carry it.
The payload MUST carry `dispatch_correlation_id` when the caller
passes one, and otherwise when the dispatch store holds a
review-council PR dispatch for the same PR whose reviewed head
equals `head_sha`, taking the newest such dispatch. With neither,
the payload MUST leave the field out.

#### Scenario: Dispatch found by reviewed head

- **GIVEN** two review-council dispatches for PR 42, one at head
  A and a newer one at head B, and a call with `head_sha` A
- **WHEN** the artifact is written
- **THEN** `dispatch_correlation_id` is the head-A dispatch's id
  and `head_sha` is A

#### Scenario: No matching dispatch

- **GIVEN** no dispatch for PR 42 at the given head
- **WHEN** the artifact is written
- **THEN** the payload has `head_sha` and no
  `dispatch_correlation_id`

#### Scenario: Explicit id

- **GIVEN** a call with `dispatch_correlation_id` X
- **WHEN** the artifact is written
- **THEN** the payload carries X, whatever the store holds

### Requirement: 1.2.0 is a strict superset of 1.1.0

**ID: FTA-FR-009** This requirement MUST be satisfied.

Every 1.1.0 artifact MUST validate under 1.2.0, the two new
fields MUST be optional, and 1.1.0 MUST reject an artifact that
carries them.

#### Scenario: Old artifacts stay readable

- **GIVEN** the 1.1.0 and 1.0.0 positive samples
- **WHEN** validated against 1.2.0
- **THEN** they pass
