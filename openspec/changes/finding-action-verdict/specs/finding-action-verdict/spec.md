<!-- capability: finding-action-verdict
     change: finding-action-verdict
     requirement ids: FAV-FR-001 to FAV-FR-009 allocated here -->

Requirement numbering: this change allocates FAV-FR-001
through FAV-FR-009, the first numbered ids in the
`finding-action-verdict` capability (no live requirements
exist at `openspec/specs/finding-action-verdict/spec.md`
yet). FAV-FR-010..FAV-FR-020 remain reserved for future
finding-action-verdict changes. No other active
finding-action-verdict delta allocates numbered ids.
Sibling capabilities' numbered requirements live in their
own deltas (for example this change's companion
council-field-outcomes delta's CFO-FR ids, and
review-dispatch's RD-FR ids). Requirement ids MUST stay
inside the allocated range.

## ADDED Requirements

### Requirement: Every submitted finding carries a verdict

**ID: FAV-FR-001** This requirement MUST be satisfied.

`submit_review_findings` MUST require each finding to carry
`action` (`act-now`, `defer` or `dont-act`), `value_reason` (a
non-empty line of at most 200 characters) and `effort` (`S`, `M`
or `L`), and MUST reject a submission missing any of them through
the existing invalid-submission path.

#### Scenario: Missing effort

- **GIVEN** a reviewer submits a MEDIUM finding with `action` and
  `value_reason` but no `effort`
- **WHEN** the plugin validates the submission
- **THEN** the submission is rejected and the reviewer is told
  which field is missing

### Requirement: Severity floors on the verdict

**ID: FAV-FR-002** This requirement MUST be satisfied.

A CRITICAL finding MUST have `action` `act-now`, and a HIGH
finding MUST NOT have `action` `dont-act`. Severity definitions
MUST NOT change.

#### Scenario: A HIGH finding marked dont-act

- **GIVEN** a HIGH finding with `action: dont-act`
- **WHEN** the plugin validates the submission
- **THEN** the submission is rejected naming the severity floor

#### Scenario: A LOW finding marked dont-act

- **GIVEN** a LOW finding with `action: dont-act`, a reason and
  effort `S`
- **WHEN** the plugin validates the submission
- **THEN** the finding is accepted

### Requirement: The rubric is its own pack

**ID: FAV-FR-003** This requirement MUST be satisfied.

The meaning of each action and effort value MUST be defined in
`.opencode/uf/packs/action.md`, with at least one example of
each action, and the review response contract MUST point
reviewers to it. `.opencode/uf/packs/severity.md` MUST NOT be
modified by this change.

#### Scenario: The pack is shipped

- **GIVEN** a scaffolded repo
- **WHEN** `uf init` runs
- **THEN** `.opencode/uf/packs/action.md` matches the canonical
  pack byte for byte

### Requirement: Dispatch artifacts record the verdict

**ID: FAV-FR-004** This requirement MUST be satisfied.

Dispatch artifacts MUST be written as review-dispatch 1.1.0,
whose run and consolidated findings accept optional `action`,
`value_reason` and `effort`. Artifacts valid under 1.0.0 MUST
stay valid readings for every consumer in this repo.

#### Scenario: An old artifact

- **GIVEN** a 1.0.0 dispatch artifact with no verdict fields
- **WHEN** field-outcomes reads it
- **THEN** its findings appear with no action or effort

### Requirement: Merged duplicates keep the most urgent verdict

**ID: FAV-FR-005** This requirement MUST be satisfied.

When findings are merged as duplicates, the kept finding MUST
take the most urgent action (`act-now`, then `defer`, then
`dont-act`), the largest effort, and the `value_reason` of the
finding whose action was kept.

#### Scenario: Two reviewers disagree

- **GIVEN** two findings on the same file and root cause, one
  `defer` with effort `S` and one `act-now` with effort `M`
- **WHEN** the findings are consolidated
- **THEN** the kept finding is `act-now`, effort `M`, with the
  `act-now` finding's reason

### Requirement: The merge verdict ignores the action

**ID: FAV-FR-006** This requirement MUST be satisfied.

The council's merge verdict MUST be derived from severity alone,
as before; the action MUST NOT change whether a review approves
or requests changes.

#### Scenario: A dont-act LOW finding

- **GIVEN** a review whose only finding is LOW and `dont-act`
- **WHEN** the verdict is computed
- **THEN** it is the same verdict a LOW finding gets today

### Requirement: PR reviews show the verdict

**ID: FAV-FR-007** This requirement MUST be satisfied.

`/uf.review-pr` MUST render each finding's verdict as an
`Action` bullet after its Change and Check bullets, and its
result JSON MUST carry the three fields, without changing the
finding's marker line.

#### Scenario: Prior findings still parse

- **GIVEN** a posted review whose findings carry Action bullets
- **WHEN** a later `/uf.review-pr` run reads prior findings
- **THEN** every prior finding is found with its severity, path
  and line

### Requirement: Triage routes MEDIUM and LOW by the verdict

**ID: FAV-FR-008** This requirement MUST be satisfied.

For a MEDIUM or LOW finding with a verdict, `/uf.address-feedback`
MUST decide `file` for `act-now` and `defer`, and `reply` for
`dont-act` with a reply that gives the finding's reason. Findings
without a verdict, and CRITICAL and HIGH findings, MUST be routed
as today.

#### Scenario: A dont-act finding

- **GIVEN** a LOW review comment whose Action bullet says
  `dont-act` with a reason
- **WHEN** feedback triage runs
- **THEN** the item's decision is `reply`, the reply includes the
  reason, and no issue is filed

#### Scenario: A finding from an older review

- **GIVEN** a MEDIUM review comment with no Action bullet
- **WHEN** feedback triage runs
- **THEN** the item is routed by the current "worth tracking" rule

### Requirement: Filed issues carry a finding marker

**ID: FAV-FR-009** This requirement MUST be satisfied.

`file_feedback_issue` MUST append a hidden `uf-finding` JSON
marker with the PR, severity, reviewer, file, action and effort it
is given, built by the tool, and MUST add the label named by
`feedback.issue_label` in `.uf/config.yaml` when that is set and
no label when it is not.

#### Scenario: Label unset

- **GIVEN** no `feedback.issue_label` in `.uf/config.yaml`
- **WHEN** an issue is filed for a `defer` MEDIUM finding
- **THEN** the issue body ends with the marker naming `defer` and
  MEDIUM, and the issue has no label
