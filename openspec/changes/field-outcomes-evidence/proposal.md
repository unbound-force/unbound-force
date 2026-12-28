## Why

`field-outcomes collect` labels a finding's outcome only from a
feedback-triage artifact. A finding with no matching triage item
is `untriaged` or `unmatched`, and the report says nothing more
about it. In the fleet's first full store (2026-12-27) that is
4,610 of 5,733 findings, so the acted-on rate rests on the fifth
of findings that reached triage.

Two kinds of evidence about the other findings are already on
GitHub:

- **What was posted and answered.** The council posts only some
  findings as inline review comments, and the feedback agent
  answers each posted thread in a fixed form ("Addressed in
  `<sha>`: ...", "Filed as #N: ...", "Acknowledged — ...").
- **What changed.** Each finding names the head it reviewed, a
  file and a line; the PR's later commits either changed that
  line or did not.

A sample on 2026-12-27 (19 PRs, 317 untriaged or unmatched
findings) found that in the operator's own repos 89 of 134 were
never posted inline, so nobody could triage them, and that 38 of
the 58 posted findings in another org's repos had a reply, 9 of
them "Addressed" with a commit. Neither fact is in the report
today.

## What Changes

- `collect` gains an opt-in `-evidence` mode. For each finding it
  records, beside the outcome and without changing it:
  - **posted**: whether the finding reached its PR, as an inline
    review comment (`inline`) or only in the council's summary
    review of that head (`summary`), or not at all (`no`);
  - **reply**: the form of the first reply to that comment
    (`addressed` with a commit in the PR, `filed` with an issue,
    `acknowledged`, `declined`, `other`);
  - **diff**: whether the PR's commits after the reviewed head
    changed the finding's lines (`touched`, `file-touched`,
    `untouched`, or `unknown` with a reason).
- The evidence is computed for triaged findings too, and the
  report prints how well each signal agrees with recorded triage
  decisions, so a reader can judge it before trusting it.
- The report adds a section for untriaged and unmatched findings
  split by evidence, labelled as inferred. Acted-on and declined
  rates keep their current definitions.
- The accounts the council posts from are a repeatable
  `-council-login` flag, so other people's reviews of the same
  commit do not count as the council's. None are built in.
- GitHub calls are REST only and cached on disk, so a nightly run
  fetches only PRs and heads it has not seen.

## Capabilities

### New Capabilities
- `field-outcomes-evidence`: record posted, reply and diff
  evidence for council findings and report it apart from triage
  outcomes

### Modified Capabilities
- None. Outcome labels, their precedence and the existing report
  sections are unchanged; without `-evidence`, `collect` behaves
  as before.

## Impact

- `internal/fieldoutcomes/evidence.go` (new): matching findings
  to posted comments and summary reviews, classifying replies,
  reading compare hunks; pure, with injected lookups.
- `internal/fieldoutcomes/report.go`: the evidence sections.
- `cmd/field-outcomes/`: `-evidence`, `-evidence-cache` and
  `-council-login` flags and the REST lookups through `gh api`.
- Dataset rows gain an optional `evidence` object; datasets
  without it still merge and report.
- Read-only on GitHub. About 4 REST calls per PR and 1 per
  reviewed head on a cold cache (about 2,750 for the current
  store), none on the shared GraphQL quota.
- No schema, scaffold or CI change.
