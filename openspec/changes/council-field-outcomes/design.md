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
  runs the tool on its own checkouts; gh-hud integration is a
  follow-up in that repo.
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

### D5: Bun script with a pure core

The tool is a Bun script (as `.eval/lib/catalog.ts`) split into a
pure join-and-label module and a thin collector. The collector
alone calls `gh`. The offline test feeds the pure module recorded
artifacts and recorded issue lookups.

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

See `proposal.md`: I, III and IV PASS, II N/A.
