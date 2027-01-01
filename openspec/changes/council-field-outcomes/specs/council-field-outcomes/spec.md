## ADDED Requirements

### Requirement: Finding extraction from dispatch artifacts

The field-outcomes tool MUST read every council dispatch
artifact (`.uf/artifacts/dispatch/*.json`) under the checkout
directories it is given and emit one row per finding, carrying
the PR, head SHA, severity, category, file, line, description,
and the reviewer agent and model of each run in the finding's
`run_ids`. It MUST skip artifacts whose PR is not in the owner
filter (default `unbound-force`) and artifacts that fail their
schema, and MUST report how many it skipped and why. A dispatch
artifact whose only schema errors are in the model fields of its
runs or plan entries MUST be kept, and the report MUST count how
many were kept that way.

#### Scenario: Finding attributed to its reviewer

- **GIVEN** a dispatch artifact whose finding lists `run_ids`
  naming a run with agent `divisor-linguist` and a model id
- **WHEN** the tool reads the artifact
- **THEN** the finding's row names `divisor-linguist` and that
  model id

#### Scenario: Model-field drift is tolerated

- **GIVEN** a dispatch artifact whose only schema errors are a
  model name with `@` and an advisor run with a null `model_id`
- **WHEN** the tool reads the artifact
- **THEN** its findings appear in the dataset and the report
  counts one artifact kept despite model-field errors

#### Scenario: Other schema errors skip the artifact

- **GIVEN** a dispatch artifact with a schema error outside the
  model fields, such as a missing `findings`
- **WHEN** the tool reads the artifact
- **THEN** no rows come from it and the skip count names the
  schema as the reason

#### Scenario: Other owners are skipped

- **GIVEN** a checkout whose dispatch artifacts are for a PR in
  another owner
- **WHEN** the tool runs with the default owner filter
- **THEN** no rows come from those artifacts and the skip count
  names the owner filter as the reason

### Requirement: Outcome labelling

The tool MUST label each finding with exactly one outcome from
`fixed-in-pr`, `declined`, `fixed-later`, `closed-other`, `open`,
`lookup-failed`, `acknowledged`, `untriaged` and `unmatched`,
applying the first rule that holds in that order. It MUST record,
for each row, the triage artifact, triage item and GitHub issue
its label came from. It MUST NOT drop a finding it cannot label.

#### Scenario: Filed issue fixed later

- **GIVEN** a finding whose triage item has decision `file` and a
  filed issue closed as completed by a merged pull request
- **WHEN** the tool labels it
- **THEN** its outcome is `fixed-later` and its row names the
  issue and the closing pull request

#### Scenario: Finding with no triage

- **GIVEN** a finding on a PR that has no feedback-triage
  artifact
- **WHEN** the tool labels it
- **THEN** its outcome is `untriaged` and it appears in the
  dataset

#### Scenario: Filed issue lookup fails

- **GIVEN** a finding whose triage item filed an issue, and the
  lookup of that issue fails
- **WHEN** the tool labels it
- **THEN** its outcome is `lookup-failed`, its row holds the
  lookup error, and the other findings are labelled as usual

### Requirement: Mergeable dataset

The tool MUST write rows as JSONL keyed by the dispatch
correlation id and a hash of severity, file, line and
description. Given `--merge` and several datasets, it MUST write
one row per key, and a row with any other outcome MUST replace a
`lookup-failed` row with the same key.

#### Scenario: Same artifacts read twice

- **GIVEN** two datasets produced from the same artifacts
- **WHEN** the tool merges them
- **THEN** the result has as many rows as either input

#### Scenario: Merge keeps the later answer

- **GIVEN** two datasets with the same row, `lookup-failed` in
  the first and `open` in the second
- **WHEN** the tool merges them
- **THEN** the merged row is `open`

### Requirement: Outcome report

The tool MUST write a Markdown report of outcome counts and rates
by reviewer agent, by severity, and by model, showing the count
behind every rate. The report MUST state that triage decisions in
the data may have been made by an agent.

#### Scenario: Rates show their counts

- **GIVEN** a dataset with findings from several reviewers
- **WHEN** the tool writes the report
- **THEN** every rate in it is shown with its numerator and
  denominator

### Requirement: Triage with no council dispatch

When a feedback-triage artifact has no council dispatch at or
before it for its PR, the tool MUST add one row per triage item,
marked `source: "triage"` and attributed to the reviewer the item
names, and MUST label it from the item as for a council finding.
Its key MUST be its repo, PR and review thread, so a later round's
item of the same thread replaces an earlier one. The report MUST
count these rows apart from council findings and MUST list their
reviewers, marked as triage only.

#### Scenario: Review bot comment triaged

- **GIVEN** a PR with no council dispatch and a feedback-triage
  artifact whose item from `review[bot]` was accepted with a
  commit
- **WHEN** the tool labels it
- **THEN** the dataset has a `source: "triage"` row for that item,
  attributed to `review[bot]`, with outcome `fixed-in-pr`, and the
  report's reviewer table lists `review[bot] (triage only)`

#### Scenario: Two rounds of one thread

- **GIVEN** two triage rounds of one PR with no council dispatch,
  each with an item for the same review thread
- **WHEN** the tool labels them
- **THEN** the dataset has one row for that thread, labelled from
  the later round

#### Scenario: One bot, two spellings

- **GIVEN** triage-only rows whose reviewer is `review[bot]` on one
  PR and `review` on another
- **WHEN** the tool labels them
- **THEN** both rows name the reviewer `review[bot]`

### Requirement: Offline test

The join and labelling MUST run against recorded artifacts and
recorded issue lookups with no network access, and
`make eval-field-test` MUST run that test. CI MUST run the
offline test.

#### Scenario: Test runs without GitHub

- **GIVEN** no network access
- **WHEN** `make eval-field-test` runs
- **THEN** it checks every outcome label against the fixtures and
  passes or fails without contacting GitHub

### Requirement: Read-only collection

The tool MUST NOT modify artifacts, post to GitHub or call a
model. It MUST write only under its output directory, which
defaults to the gitignored `.uf/field/`.

#### Scenario: Artifacts unchanged

- **GIVEN** a checkout with dispatch and triage artifacts
- **WHEN** `make eval-field` runs on it
- **THEN** no file under that checkout's `.uf/artifacts/` changes

### Requirement: Collection survives failed lookups

A failed issue lookup MUST NOT stop collection: the tool MUST
write the dataset and report, and the report MUST count the
issues that could not be looked up with their reasons, outside
the rate denominators.

#### Scenario: Some lookups fail

- **GIVEN** three filed issues, one of whose lookups fails
- **WHEN** the tool collects
- **THEN** it writes the dataset and report, and the report
  says 1 of 3 issues could not be looked up and why

### Requirement: Lookup errors keep their reason

A lookup error MUST include the reason gh gave on stderr or the
GraphQL `errors[].message`, and MUST be recognisable as a rate
limit when GitHub reports one.

#### Scenario: gh reason kept

- **GIVEN** gh exits 1 and its body has a GraphQL error with
  type `RATE_LIMITED` and a message
- **WHEN** the lookup returns
- **THEN** the error includes the message and is a rate-limit
  error

### Requirement: Stop lookups after a rate limit

After a lookup fails on a rate limit, the tool MUST NOT make
further lookups in that run; the issues not yet looked up MUST be
`lookup-failed`.

#### Scenario: Rate limit part way through

- **GIVEN** three filed issues and a lookup that answers the first
  and is rate limited on the second
- **WHEN** the tool collects
- **THEN** it makes two lookups, labels the first issue's rows,
  and marks the other two issues' rows `lookup-failed`

### Requirement: Collect exit rule

`collect` MUST exit non-zero when every issue lookup it needed
failed, and MUST exit zero when at least one succeeded and
nothing else failed.

#### Scenario: Every lookup fails

- **GIVEN** filed issues and a lookup that always fails
- **WHEN** the tool collects
- **THEN** it writes the dataset and report and exits 1 with the
  first lookup error

#### Scenario: Partial failure

- **GIVEN** two filed issues, one of whose lookups fails
- **WHEN** the tool collects
- **THEN** it exits 0 and prints that 1 of 2 lookups failed
