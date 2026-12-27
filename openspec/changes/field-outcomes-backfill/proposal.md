## Why

A fleet telemetry store gathers council artifacts from the agent
workers' checkouts, and `field-outcomes collect` reads them. The
dispatcher machine leaves its checkouts out: until it stopped
taking dispatched runs itself, those checkouts collected
artifacts from both dispatched runs and its operator's
interactive work, and the operator decided to keep the
interactive work out of the store. A dispatch or feedback-triage
artifact does not say which kind of run wrote it.

The dispatcher's own records can tell them apart. Its log has a
line for every dispatch (`auto <task> <owner/repo#N> →
<workspace>`), and its run records (the dispatch tool's
`state.json`) give each recent run's checkout, start and finish.
An artifact whose checkout, PR number and time fall inside a
listed run came from that run. The log is rotated and its central
copy expires after 30 days, so this has to be done while the
records still exist.

## What Changes

- New `field-outcomes backfill` subcommand. It lists the runs the
  dispatcher dispatched to itself in a time window, from the
  dispatch log and from run records, and keeps a dispatch or
  feedback-triage artifact from its checkouts only when the
  artifact's checkout, PR (or issue) number and time match a
  listed run.
- With `-out`, it stages the kept artifacts at their paths
  relative to the checkout root, with a `.uf/provenance.json` per
  checkout in the shape the workers' push writes (`host`,
  `checkout`, `owner_repo`, `remote_url`, `ws`, `collected_at`).
  Without `-out` it is a dry run. Either way it prints how many
  runs it listed, how many artifacts matched, and how many it
  skipped and why.
- Every path, the host name, the window and the log's time zone
  are flags; nothing about a particular fleet is built in.

## Capabilities

### New Capabilities
- `field-outcomes-backfill`: select a dispatcher's
  dispatched-run artifacts by its run records and stage them for
  a telemetry store

### Modified Capabilities
- None. `collect`, `merge` and `report` are unchanged.

## Impact

- `internal/fieldoutcomes/backfill.go` (new), with tests and
  fixture log and run records under `testdata/backfill/`.
- `cmd/field-outcomes/backfill.go` (new) and the subcommand
  wiring in `main.go`.
- Read-only on the checkouts and records; writes only under
  `-out`, and never replaces a file there.
- No schema, scaffold or CI change.
