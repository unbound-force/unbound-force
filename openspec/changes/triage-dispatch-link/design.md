## Context

- Dispatch artifacts live in `.uf/artifacts/dispatch/` and carry
  `payload.command`, `payload.correlation_id` (uuid) and
  `payload.input_context` (`kind`, `pr_number`, `head_sha`).
  field-outcomes reads only `command: review-council` with
  `kind: pr`.
- Feedback-triage artifacts are written by one tool,
  `write_feedback_triage_artifact`
  (`.opencode/lib/feedback-replies.ts`), which validates the
  payload against a zod mirror of the schema before writing.
- `/uf.address-feedback` freezes the PR's `head_sha` in Section
  1.2 and checks out that head before triage.
- field-outcomes joins in `Join` (`internal/fieldoutcomes/
  outcome.go`) through `latestDispatch`, the time rule.

## Goals

- A triage artifact can name the dispatch it answers.
- The name is chosen by code, not by the command's prose.
- Old artifacts and artifacts without the name join as before.

## Non-Goals

- Changing the review-dispatch schema.
- Guessing a dispatch in the tool when the reviewed head does not
  match: that is the time rule, which field-outcomes already
  applies.

## Decisions

### D1: A minor schema version with two optional fields

`v1.2.0.schema.json` copies 1.1.0 and adds top-level optional
`dispatch_correlation_id` (`format: uuid`, the same pattern the
review-dispatch schema uses) and `head_sha` (40 lowercase hex).
Both are optional so 1.1.0 artifacts validate under 1.2.0, and
the payload stays `additionalProperties: false` so 1.1.0 rejects
them. A compatibility test pins both directions, as it does for
1.0.0 and 1.1.0. Absent means unknown; the writer omits a field
rather than writing null.

### D2: The tool picks the dispatch by reviewed head

`head_sha` is the head the round triaged: the frozen Section 1.2
value, not the post-fix `commit`. The council review the round
answers reviewed that head, so the tool scans the dispatch store
for review-council PR dispatches with the same `pr_number` and
`input_context.head_sha` and takes the newest by envelope
timestamp (file name breaks ties). It records that dispatch's
`correlation_id` when it is a uuid. With no match, an unreadable
store or no `head_sha` input, the field is omitted.

An explicit `dispatch_correlation_id` input wins over the scan:
a caller that ran the dispatch (or received it from the one that
did) knows it exactly.

The parsing lives in `review-dispatch-artifact.ts` next to the
other dispatch envelope parsers, as a pure function; the file
scan lives in `feedback-replies.ts` beside the round scan.

### D3: field-outcomes prefers the recorded dispatch

`ReadTriage` keeps `dispatch_correlation_id` on the record. In
`Join`, when it is set and some collected row of the same repo
and PR has that correlation id, the triage joins to that
dispatch, whatever the timestamps. When it is set but names no
collected dispatch (the dispatch artifact was not gathered), the
join falls back to the time rule rather than dropping the triage.

## Risks

- A council re-run on the same head after the review was posted
  makes the tool pick the re-run. That is the same choice the
  time rule makes, and the explicit input covers callers that
  know better.
