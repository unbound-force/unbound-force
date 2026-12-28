## Why

The field-outcomes tool labels each council finding's real outcome
by joining review-dispatch artifacts to feedback-triage artifacts.
A dispatch artifact names itself (`correlation_id`) and the head
it reviewed (`input_context.head_sha`), but a feedback-triage
artifact (schema 1.1.0) names only the PR. So the join guesses:
it takes the newest council dispatch for the same repo and PR
written no later than the triage.

The guess is wrong whenever the dispatch and the triage were not
written in that order on one clock: a council re-run after the
review was posted, a triage written on another machine than the
dispatch, or triage written by a feedback run that answers a
review it did not dispatch. The fleet is adding feedback runs of
exactly that last kind, and they need a field they can fill
instead of a rule they must satisfy.

## What Changes

- New minor schema `schemas/feedback-triage/v1.2.0.schema.json`
  with two optional payload fields: `dispatch_correlation_id`
  (uuid, the council dispatch the round answers) and `head_sha`
  (the PR head the round triaged). 1.1.0 and 1.0.0 stay for
  historical reads; every 1.1.0 artifact validates under 1.2.0.
- `write_feedback_triage_artifact` emits 1.2.0. It takes the
  frozen head as an optional `head_sha` input and an optional
  explicit `dispatch_correlation_id`. Without the explicit id it
  picks the dispatch itself from `.uf/artifacts/dispatch/`: the
  newest review-council PR dispatch for the same PR whose
  reviewed head equals `head_sha`. With no match it leaves the
  field out.
- `/uf.address-feedback` passes the frozen Section 1.2
  `head_sha`; the prose gains no selection logic.
- field-outcomes reads 1.2.0 and, when `dispatch_correlation_id`
  names a dispatch it collected for the same repo and PR, joins
  to that dispatch. Otherwise it keeps the time rule.

## Capabilities

### Modified Capabilities

- `feedback-triage-artifact`: the artifact records the dispatch
  it answers (FTA-FR-008, FTA-FR-009).
- `council-field-outcomes`: the join prefers the recorded
  dispatch (CFO-FR-003, CFO-FR-004).

## Impact

- `schemas/feedback-triage/` (new schema, samples, README),
  `internal/schemas/ci_test.go`
- `.opencode/lib/feedback-replies.ts`,
  `.opencode/lib/review-dispatch-artifact.ts`,
  `.opencode/plugins/uf-workflow/index.ts` (tool description),
  `.opencode/commands/uf.address-feedback.md`, their scaffold
  mirrors, and plugin tests
- `internal/fieldoutcomes/` and its tests
- CHANGELOG.md, AGENTS.md (field-outcomes bullet)
- No change to the review-dispatch schema; it already carries
  both values.
