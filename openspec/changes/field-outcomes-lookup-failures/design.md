## Context

See `proposal.md` and the `council-field-outcomes` design. The
join (`Join` in `internal/fieldoutcomes/outcome.go`) looks up each
filed issue once through an `IssueLookup` and labels rows by
design D3 of `council-field-outcomes`. Until now any lookup error
ended `Join`, `Collect` and the command, before anything was
written.

## Goals / Non-Goals

### Goals

- A nightly collect writes its dataset and report when some
  lookups fail, and says which and why.
- The reason gh gives reaches the log and the dataset.
- A rate limit costs one call, not one call per remaining issue.

### Non-Goals

- Retrying or waiting out a rate limit. The next nightly run
  looks again, and `merge` keeps its answer (D5).
- Changing the GraphQL query or moving lookups to REST.

## Decisions

### D1: gh errors carry their reason

`ghLookup` runs gh with separate stdout and stderr buffers. On a
non-zero exit, or a zero exit whose body has `errors[]`, the error
names the GraphQL `errors[].message` values and gh's trimmed
stderr. An error whose type is `RATE_LIMITED` or whose text says
"rate limit" (primary or secondary) wraps
`fieldoutcomes.ErrRateLimited`, so the join tests with
`errors.Is` and does not parse text itself.

### D2: `lookup-failed` outcome

A row whose filed issue could not be looked up gets outcome
`lookup-failed`, placed after `open` in the precedence list, and
`lookup_error` holds the error text. It is not `acknowledged`:
that would claim a fate the tool never saw. The report counts
`lookup-failed` like `untriaged` and `unmatched`: shown, but out
of the rate denominators, since its real outcome could be any of
four.

### D3: Stop looking up after a rate limit

The first `ErrRateLimited` ends lookups for the run: every issue
not yet in the cache is marked failed with "not looked up: an
earlier lookup was rate limited" and no call is made. Other
errors (an issue not found, a bad repo) fail only that issue, and
lookups go on. Failures are cached per issue like answers.

### D4: Lookup counts and exit rule

`Join` returns `LookupStats`: distinct issues needed, issues
failed, and calls made. `Collect` carries them in `Result`.
`collect` writes the dataset and report first, prints "N of M
issue lookups failed" when any did, and exits 1 only when M > 0
and every lookup failed (the first error is printed). That keeps
the existing rule that reading and writing problems fail the run,
and treats a run that learned nothing from GitHub as failed, so a
dead token is still noticed; a partial run exits 0 with its gaps
in the report.

The report adds an "Issue lookups" section when any row is
`lookup-failed`: the count of distinct issues and each distinct
reason with its count, derived from the rows, so `report` on a
merged dataset shows it too.

### D5: Merge prefers looked-up rows

`Merge` still keeps one row per key in first-seen order, but a
`lookup-failed` row is replaced by a later row of the same key
with any other outcome. Merging tonight's dataset with last
night's keeps whichever run reached GitHub.

## Risks / Trade-offs

- **Rate-limit text matching.** gh reports secondary limits only
  in prose. Matching "rate limit" case-insensitively may catch a
  message that merely mentions it; the cost is stopping lookups
  early for one run, which the next run repairs.
- **New outcome value.** Consumers of the dataset that list every
  outcome see one more. The only consumer is this tool's report.

## Constitution Alignment

See `proposal.md`: I, III, IV and VI PASS, II and V N/A.
