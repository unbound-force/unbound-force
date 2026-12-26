## Why

`field-outcomes collect` stops the whole run when one GitHub
issue lookup fails, and the error it prints has lost the reason.
On 2026-12-26 the fleet telemetry store's nightly collect on
mini1 wrote no dataset and no report because one lookup hit the
GitHub GraphQL rate limit (jflowers/get-out#53). The log only
said `gh api graphql: exit status 1`: the command reads gh with
`exec.Command(...).Output()`, which drops gh's stderr, and the
GraphQL `errors[]` in the body were never read.

The fleet's agents share one GitHub account's GraphQL quota, so
a rate limit on some lookups is a normal night, not an outage.
One unreachable issue should cost the rows that depend on it,
not the report.

## What Changes

- `ghLookup` keeps gh's stderr and the GraphQL `errors[].message`
  in its error, and marks rate-limit failures so the join can
  tell them apart (design D1).
- A failed lookup no longer fails the join. The rows behind it
  get the new outcome `lookup-failed` and the row keeps the
  error in `lookup_error` (design D2).
- After a rate-limit failure the join makes no further lookups
  in that run; the remaining issues are `lookup-failed` with a
  "not looked up" reason (design D3).
- The report counts `lookup-failed` apart from triaged rates and
  lists how many issues could not be looked up and why. `collect`
  prints the count, writes the dataset and report, and exits 1
  only when every lookup it needed failed (design D4).
- `merge` prefers a row with a looked-up outcome over a
  `lookup-failed` copy of the same key, so a later run's answer
  replaces an earlier failure (design D5).

## Capabilities

### New Capabilities
- `field-outcome-lookups`: how `council-field-outcomes` labels,
  reports and exits when issue lookups fail. Its requirements
  extend that change's, which is not archived yet.

### Modified Capabilities
- None.

### Removed Capabilities
- None.

## Impact

- `internal/fieldoutcomes` (types, join, merge, report) and its
  tests.
- `cmd/field-outcomes` (`ghLookup`, `collect` exit rule) and its
  tests.
- `CHANGELOG.md`, `AGENTS.md` (field outcomes convention).
- Datasets gain an outcome value and an optional `lookup_error`
  field; earlier datasets still read. A consumer that switches on
  every outcome sees one more value.
- The telemetry store's pinned `field-outcomes` build
  (jflowers/dotfiles `telemetry-ship-field-outcomes`) needs a pin
  bump to pick this up; that is a separate change there.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

The dataset and report stay the artifact contract; a partial
night still produces them, with the gaps named in the rows.

### II. Composability First

**Assessment**: N/A

No new dependency or interface.

### III. Observable Quality

**Assessment**: PASS

Every row that could not be labelled says so and why, and the
report counts them, instead of the run failing with no reason.

### IV. Testability

**Assessment**: PASS

The join is tested with fake lookups (rate limit, other error,
short-circuit); gh error parsing is tested on recorded bodies.

### V. Security by Default

**Assessment**: N/A

No change to what is read or written.

### VI. Deterministic Execution

**Assessment**: PASS

Go code and tests only; no procedural prose.
