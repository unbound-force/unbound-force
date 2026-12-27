## Context

See `proposal.md`. The inputs:

1. **Dispatch log.** Each line starts `YYYY/MM/DD HH:MM:SS` in
   the dispatcher's local time and holds one or more events
   joined by ` · `. A dispatch event is `auto <task>
   <owner/repo#N> → <target>`. A target with a `machine:` prefix
   ran on a worker; a bare workspace name ran on the dispatcher.
2. **Run records.** A JSON array of objects. Records from
   workers carry a `machine` field; the dispatcher's own have
   none. Fields used: `Workspace`, `Repo`, `Num`, `Task`, `Dir`,
   `StartedAt`, `finished_at`, `Auto`. Values may be strings,
   numbers or booleans. Records cover only recent runs, and a
   backup file may repeat them.
3. **Checkouts** under a root, found as `FindCheckouts` finds
   them (`<root>/<owner@ws>/<repo>/.uf/artifacts/`).

## Goals / Non-Goals

### Goals
- Keep an artifact only when a listed dispatched run explains it.
- Report every artifact left out, by reason, so the cut can be
  checked.
- Staged output that the store's ingest and `collect` read like a
  worker's push.

### Non-Goals
- Copying to the store. The operator copies the staged tree.
- Telling a dispatched run's artifact from interactive work in
  the same checkout, on the same PR, during the run. Nothing
  records that difference.

## Decisions

### D1: Runs from both sources, merged

The log reaches back further; the records add the checkout and
the finish time. A log event and a record with the same
workspace, repo, number and task, where the record starts between
1 minute before and 10 minutes after the event (it starts when the
agent launched), are one run, kept with the record's times and
checkout. Repeated records (state file and its backup) are
dropped first. Records not started by auto dispatch (`Auto` not
true) are left out unless `-include-manual` is given.

### D2: Checkout of a log-only run

`<workspace folder>/<repo name>`, where the workspace folder is,
in order: a `-workspace NAME=DIR` alias, the folder a run record
of that workspace used, or `<root>/<workspace>`. A run whose
checkout does not exist is listed in the summary.

### D3: Matching an artifact to a run

An artifact's key is its checkout, its number and its time:

- number: `input_context.pr_number` of a `review-dispatch`
  (`issue_number` when `kind` is `issue`), `pr_number` of a
  `feedback-triage`;
- time: the envelope `timestamp`, else the file's modification
  time.

It matches a run in the same checkout with the same number when
the time is within the run, widened by `-slack` (default 2m) on
both sides. A run with no finish time is taken to last `-max-run`
(default 3h). If several runs match, the latest-starting one is
credited. Window: runs that started in `[-from, -to)`; artifacts
come in only through runs, so the window applies to them too.

### D4: Staging

Files keep their path relative to the root and their
modification time, and are written 0644 in 0755 folders, so the
copy needs no `--chmod`. A provenance file is written per
checkout that has a kept artifact, with sorted keys like the
workers' push; `owner_repo` comes from the upstream remote, else
origin. Staging refuses to replace a file, matching the store's
append-only rule.

## Risks / Trade-offs

- Interactive work on the same PR in the same checkout during a
  dispatched run would be kept. Dispatched runs use dedicated
  workspace checkouts, so this should be rare.
- A run longer than `-max-run` with no record loses its late
  artifacts; the summary counts them as outside every run.
