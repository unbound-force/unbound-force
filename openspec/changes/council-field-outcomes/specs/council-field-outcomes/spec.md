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
`acknowledged`, `untriaged` and `unmatched`, applying the first
rule that holds in that order. It MUST record, for each row, the
triage artifact, triage item and GitHub issue its label came
from. It MUST NOT drop a finding it cannot label.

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

### Requirement: Mergeable dataset

The tool MUST write rows as JSONL keyed by the dispatch
correlation id and a hash of severity, file, line and
description. Given `--merge` and several datasets, it MUST write
one row per key.

#### Scenario: Same artifacts read twice

- **GIVEN** two datasets produced from the same artifacts
- **WHEN** the tool merges them
- **THEN** the result has as many rows as either input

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
