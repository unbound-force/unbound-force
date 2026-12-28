## Context

See `proposal.md`. Three sources describe a council finding's
life:

1. The dispatch artifact (`schemas/review-dispatch`) from
   `/uf.review-pr` or `/uf.review-council`: `input_context`
   (PR number, head SHA), `findings[]` (severity, category,
   file, line, description, root cause, `run_ids`) and `runs[]`
   (`run_id`, `agent`, `model_id`, `provider`, `usage`).
2. The feedback-triage artifact (`schemas/feedback-triage`) from
   `/uf.address-feedback`: per round, `items[]` with file, line,
   thread id, decision, commit SHA and filed issue number.
3. GitHub: the state, state reason and closer of each filed
   issue.

Artifacts live in each fleet checkout, on whichever machine ran
the command (hub, mini2, lap1, lap2).

## Goals / Non-Goals

### Goals
- One labelled row per council finding, attributed to reviewer
  agent and model.
- Outcome rates per reviewer, severity and model, with the
  counts behind them.
- Datasets from several machines merge without duplicates.

### Non-Goals
- Measuring misses (recall). Linking later bug fixes back to
  reviews that approved them is a separate change.
- Collecting from other machines automatically. Each machine
  runs the tool on its own checkouts; integration with the
  dispatcher is a follow-up in that repo.
- Feeding results into council scoring or gates.
- Reading opencode session databases or transcripts.

## Decisions

### D1: Artifacts first, GitHub only for issue fate

The test on 2026-12-23 parsed transcripts and GitHub comments
first. Comment formats vary between runs and name the persona in
only 9 of 168 comments, and transcripts carry tool names without
arguments. The artifacts are schema-validated and already carry
the needed fields, so the tool reads them and calls GitHub only
for filed issues.

### D2: Join finding to triage item by PR, file and line

A triage item matches a finding when both name the same PR, the
same file, and lines within 3 of each other; ties go to the
nearest line, then the same category. Triage of a later review
round matches the dispatch of that round's head SHA when the
triage artifact records it, else the latest dispatch before the
triage timestamp. Findings without a match are labelled
`untriaged` (no triage artifact for that PR) or `unmatched`
(artifact exists, no item fits), never dropped.

### D3: Outcome labels and precedence

Each finding gets the first label that applies:

| Label | Rule |
|-------|------|
| `fixed-in-pr` | Decision accept or modify with a commit SHA |
| `declined` | Decision reject, or filed issue closed as not planned |
| `fixed-later` | Filed issue closed as completed by a merged PR or a commit |
| `closed-other` | Filed issue closed as completed with no PR or commit closer |
| `open` | Filed issue still open |
| `lookup-failed` | Filed issue could not be looked up (D8) |
| `acknowledged` | Decision reply or ask with no change and no issue |
| `untriaged` / `unmatched` | See D2 |

The report treats `fixed-in-pr` and `fixed-later` as acted on,
`declined` as rejected, and keeps the rest apart. It never folds
them into one precision number.

### D4: Dataset identity and merge

A row's key is the dispatch `correlation_id` plus a hash of
severity, file, line and description. Running the tool twice, or
on two machines that hold copies of one checkout's artifacts,
yields the same keys, and `--merge` keeps one row per key.

### D5: Go, with a pure core

The tool is a Go command (`cmd/field-outcomes`, as
`cmd/coverage-gate`) over a package `internal/fieldoutcomes`.
The package validates artifacts with `internal/schemas`
(santhosh-tekuri/jsonschema) against the published schemas in
`schemas/`; the review-dispatch schema uses `$ref`, `oneOf` and
`if`/`then`, which only a full validator checks faithfully. Issue
lookups go through an interface: the command's implementation
calls `gh`, and the tests pass recorded lookups. The tests run in
CI through the existing `go test -race ./...`.

Amended 2026-12-23 from a Bun script: Bun has no JSON Schema
validator offline, and Go reuses the repo's own.

### D6: Repo and scope of a dispatch artifact

A dispatch artifact records its PR number but not its repo, so
the tool reads the repo from the checkout's `upstream` remote,
falling back to `origin`. Only `review-council` dispatches with
`input_context.kind: pr` yield findings; local, issue and
address-feedback dispatches are skipped and counted. A triage
item that carries the dispatch `correlation_id` joins on it
directly, before the PR, file and line rule of D2.

### D7: Tolerate model-field schema drift

The published review-dispatch schema rejects two shapes the
dispatcher writes and its own validation accepts (#1713): model
names with `@` (such as `claude-opus-4-6@default`), and advisor
runs on the host model, which record null `requested_model`,
`provider` and `model_id` with the model in
`resolved_parent_model`. On this Mac that rejects about 40
percent of PR council dispatches, and it drops exactly the
host-model and Vertex runs, skewing the per-model table.

The tool keeps a dispatch artifact when every leaf schema error
sits on a model field (`model_id`, `requested_model`, `provider`,
`resolved_parent_model`, `resolved_parent_variant`,
`reported_model`, `variant`, `model`) of a run or plan entry, and
counts it. Any other error still skips the artifact. A run's model
is `model_id`, else `resolved_parent_model` or `requested_model`
with the provider segment removed. Jay approved this on
2026-12-23. Once #1713 is fixed, the tolerance stays for older
artifacts.

### D8: Failed issue lookups

Amended 2026-12-26: the telemetry store's nightly collect on
mini1 wrote no report because one lookup hit the GitHub GraphQL
rate limit, which the whole agent fleet shares, and the log
said only
`gh api graphql: exit status 1`.

- **Reason kept.** `ghLookup` reads gh's stdout and stderr
  separately. Its error names the GraphQL `errors[].message`
  values and gh's trimmed stderr. An error of type `RATE_LIMITED`
  or whose text says "rate limit" (primary or secondary) wraps
  `fieldoutcomes.ErrRateLimited`, so the join tests it with
  `errors.Is`.
- **`lookup-failed`.** A finding whose filed issue could not be
  looked up is `lookup-failed`, after `open` in D3, with the
  error in `lookup_error`. It is not `acknowledged`, which would
  claim a fate the tool never saw. Like `untriaged` and
  `unmatched` it is shown but kept out of rate denominators, and
  the report's "Issue lookups" section counts distinct failed
  issues by reason, derived from the rows so `report` on a merged
  dataset shows it too.
- **Stop after a rate limit.** The first `ErrRateLimited` ends
  lookups for the run: issues not yet in the cache are marked
  "not looked up: an earlier lookup was rate limited" with no
  call. Other errors (not found, bad repo) fail only that issue.
  Failures are cached per issue like answers.
- **Exit rule.** `Join` returns `LookupStats` (issues needed,
  failed, calls made), carried in `Collect`'s `Result`. `collect`
  writes the dataset and report first, prints "N of M issue
  lookups failed", and exits 1 only when every needed lookup
  failed, so a dead token is still noticed; a partial run exits
  0 with its gaps in the report.
- **Merge.** `Merge` still keeps the first row per key, but a
  later row with any other outcome replaces a `lookup-failed`
  one, so a run that reached GitHub wins.

The tool does not retry or wait out a rate limit: the next
nightly run looks again, and merge keeps its answer. Matching
"rate limit" in prose may stop lookups early on a message that
merely mentions it; the next run repairs that.

### D9: Triage with no council dispatch

Amended 2026-12-28: on the telemetry store, 124 feedback-triage
artifacts had no council dispatch at or before them for their PR
and were only counted as skipped. Most are from fullsend-ai, the
repos with the most rounds of addressed feedback (41 rounds on 16
PRs), where review comments come from `fullsend-ai-review[bot]`,
`qodo-code-review[bot]` and people rather than a local council
run; the rest are council comments (`uf-divisor`) from a run whose
dispatch is on no machine collected.

- **Triage-only rows.** Each item of such a triage becomes a row
  with `source: "triage"`, attributed to the reviewer the item
  names (`reviewers[0].agent`, with `role` from `reviewer_role`),
  its file and line, its classification as category, and the
  triage time in `dispatched`. It has no correlation id, head SHA,
  severity or description.
- **Bot spellings.** Triage records name one GitHub App both with
  and without its `[bot]` suffix (`fullsend-ai-review` and
  `fullsend-ai-review[bot]`). A bare reviewer name is given the
  suffix when another triage-only row spells it so; a bare name
  never seen with the suffix stays as written. `triage.reviewer`
  keeps the record's own spelling.
- **Labels.** The row is labelled from its item with the D3 rules,
  including the filed-issue lookup and D8; it is never `untriaged`
  or `unmatched`.
- **Identity.** Its key is `triage:<repo>#<pr>:` plus a hash of
  the item's `thread_id`, so copies of one artifact on two machines
  give one row, and a later round's item of the same thread
  replaces an earlier one. Merge (D4) keeps one row per key as
  before.
- **Report.** Council findings and triage-only rows are counted
  apart: the summary and the outcomes table show each, the
  reviewer table lists triage-only reviewers marked
  `(triage only)`, and the severity and model tables hold council
  findings only. The title becomes "Review finding outcomes".
  "triage with no earlier dispatch" is no longer a skip reason.

Only triages with no dispatch add rows. An item of a triage that
does match a dispatch, but fits no finding, is still not a row:
it may be a council comment the join missed (D2), and a row of its
own would count that finding twice.

## Risks / Trade-offs

- **Agent-made decisions.** The fleet's triage questions are
  answered by an agent, and the triage schema has no field saying
  who decided. Labels describe what the pipeline did, not a
  person's judgement. The report states this.
- **Agent-made fixes.** A `fixed-later` issue may have been fixed
  by an agent working down the queue, so it shows a finding was
  actionable, not that it mattered.
- **Artifact retention.** If checkouts prune old artifacts, the
  history shrinks. The test found artifacts back to 2026-10-01.

## Open Questions

- Should the triage schema record whether a person or an agent
  answered each decision? That would be a separate change to
  `schemas/feedback-triage`.
- Do fleet checkouts ever prune `.uf/artifacts/`?

## Constitution Alignment

See `proposal.md`: I, III and IV PASS, II N/A. D8 and D9 add
no dependency and keep collection read-only.
