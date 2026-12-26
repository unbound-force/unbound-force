## ADDED Requirements

### Requirement: Lookup-failed outcome

The outcome labels of `council-field-outcomes` MUST include
`lookup-failed`, after `open` in precedence. A finding whose
filed issue could not be looked up MUST be `lookup-failed`, its
row MUST record the lookup error, and the other findings MUST be
labelled as usual.

#### Scenario: Filed issue lookup fails

- **GIVEN** a finding whose triage item filed an issue, and the
  lookup of that issue fails
- **WHEN** the tool labels it
- **THEN** its outcome is `lookup-failed`, its row holds the
  lookup error, and the other findings are labelled as usual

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

### Requirement: Merge prefers looked-up rows

When merging, a row with any other outcome MUST replace a
`lookup-failed` row with the same key.

#### Scenario: Merge keeps the later answer

- **GIVEN** two datasets with the same row, `lookup-failed` in
  the first and `open` in the second
- **WHEN** the tool merges them
- **THEN** the merged row is `open`
