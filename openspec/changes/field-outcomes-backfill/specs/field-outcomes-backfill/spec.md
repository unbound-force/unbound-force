## ADDED Requirements

### Requirement: Dispatched runs from the dispatcher's records

The backfill MUST list the runs a dispatcher dispatched to itself
in a window, from its dispatch log and its run records. It MUST
leave out dispatches and records of runs on other machines, and
records of runs not started by auto dispatch unless asked to keep
them. A run named by both sources MUST be listed once.

#### Scenario: Worker dispatch left out

- **GIVEN** a log line `auto review acme/widget#12 →
  worker1:acme@two`
- **WHEN** the backfill reads the log
- **THEN** it lists no run for `acme/widget#12` and counts the
  event as on another machine

#### Scenario: Log event and record are one run

- **GIVEN** a log event `auto feedback acme/widget#11 →
  acme@one` at 09:05 local time and a run record for the same
  workspace, repo, number and task starting 30 seconds later
- **WHEN** the backfill merges them
- **THEN** it lists one run, with the record's checkout and
  finish time

### Requirement: Artifacts kept only for a matching run

The backfill MUST keep a dispatch or feedback-triage artifact
only when a listed run has the artifact's checkout and number and
its time holds the artifact's time. It MUST count every other
artifact by reason.

#### Scenario: Artifact after the run is left out

- **GIVEN** a run of PR 11 that finished at 14:20Z and a triage
  artifact for PR 11 written at 14:30Z in the same checkout
- **WHEN** the backfill selects artifacts with 2 minutes of slack
- **THEN** the artifact is skipped as outside every run for its
  number

#### Scenario: Interactive work in another checkout is left out

- **GIVEN** a dispatch artifact for PR 10 in a checkout with no
  listed run
- **WHEN** the backfill selects artifacts
- **THEN** the artifact is skipped as having no dispatched run in
  its checkout

### Requirement: Staging for a telemetry store

With an output folder, the backfill MUST write each kept
artifact at its path relative to the checkout root, keeping its
modification time, and one `.uf/provenance.json` per checkout
with `host`, `checkout`, `owner_repo`, `remote_url`, `ws` and
`collected_at`. It MUST NOT replace an existing file. Without an
output folder it MUST write nothing.

#### Scenario: Staged checkout reads as a store view

- **GIVEN** a staged checkout whose provenance names
  `acme/widget`
- **WHEN** `field-outcomes collect` resolves its repo
- **THEN** the repo is `acme/widget`
