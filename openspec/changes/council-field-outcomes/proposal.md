## Why

The council evals (spec 037) score the review council against
planted defects in a mini repo. They cannot say how the council
does on real pull requests: which of its findings lead to a
change, which are dismissed, and which reviewers or models
produce the noise. The weekly eval's false blocks on
`recall-clean` raise exactly that question, and the eval alone
cannot answer it.

The dispatcher's fleet already holds the data. A read-only test on
2026-12-23 found:

- 1,002 council dispatch artifacts
  (`.uf/artifacts/dispatch/*.json`) in this Mac's fleet
  checkouts, dated 2026-10-01 to 2026-12-23, 643 of them from
  unbound-force checkouts. They hold 6,577 findings with
  severity, category, file, line and root cause, and each
  finding's `run_ids` name the reviewer agent and model that
  raised it.
- Feedback-triage artifacts
  (`.uf/artifacts/feedback-triage/*.json`) that give each
  finding's decision (accept, modify, reject, ask, file, reply),
  fixing commit and filed issue.
- On GitHub, the fate of every filed issue. Of 80 issues filed
  from findings on 49 unbound-force PRs between 16 and 23 Dec,
  56 were closed by a merged PR or commit, 24 are open and none
  was closed as not planned.

The test also showed that the triage decision alone is not a
validity label. It follows severity: HIGH findings are fixed in
the PR and MEDIUM or LOW ones are filed or answered, as
`/uf.address-feedback` requires. A finding's outcome has to be
read across the triage decision and what happened to the filed
issue afterwards.

The dispatcher keeps only about a week of runs, so the artifacts in the
fleet checkouts are the durable source.

## What Changes

- Add a field-outcomes tool (`cmd/field-outcomes`, logic in
  `internal/fieldoutcomes`) that reads
  dispatch and feedback-triage artifacts from checkout
  directories given as arguments, joins each council finding to
  its triage item, and looks up filed issues on GitHub.
- It labels each finding with one outcome (fixed in PR, fixed
  later, open, declined, acknowledged, untriaged, unmatched) and
  attributes it to the reviewer agent and model.
- It writes a JSONL dataset and a Markdown report of outcome
  rates by reviewer, severity and model, with counts beside
  every rate.
- A failed issue lookup labels that issue's findings
  `lookup-failed` instead of failing the run, and a rate limit
  ends lookups for the run (design D8; amended 2026-12-26 after
  a rate limit left the telemetry store's nightly collect with
  no report, jflowers/get-out#53).
- An offline test runs the join and labelling against recorded
  fixtures, with no GitHub or model calls.

The tool reads artifacts and GitHub only. It changes no
artifact, posts nothing and makes no model calls.

## Capabilities

### New Capabilities
- `council-field-outcomes`: extract council findings from fleet
  artifacts, label their real-world outcomes, and report outcome
  rates.

### Modified Capabilities
- None

### Removed Capabilities
- None

## Impact

### Files Affected

| Area | Changes |
|------|---------|
| `cmd/field-outcomes/` | New CLI |
| `internal/fieldoutcomes/` | Parse, join, label, merge and report, with fixtures and tests |
| `Makefile` | `eval-field` (collect, needs `gh`) and `eval-field-test` (offline) |
| `coverage-gate.json` | Add both new packages to existing scopes |
| `.gitignore` | `.uf/field/` (datasets stay local) |
| `.eval/council/README.md`, `AGENTS.md`, `CHANGELOG.md` | Usage and structure notes |

### Gate

The offline test runs in CI through the existing
`go test -race ./...`, so no workflow changes. The two new
packages join existing `coverage-gate.json` scopes
(`internal/fieldoutcomes` at 90 percent, `cmd/field-outcomes` in
the 80 percent helper scope), which Jay approved on 2026-12-23.
No threshold, pin or agent setting changes.

### Data scope

The tool takes an owner filter (default `unbound-force`) and
skips artifacts from other owners. Datasets hold finding text
from those repos and go to the gitignored `.uf/field/`; they are
not committed. The tool reads no session transcripts and no
tokens beyond `gh`'s own auth.

### External Dependencies
- `gh` (already required) for issue lookups in `eval-field`
- None new: Go and `internal/schemas` (already in the module)

## Constitution Alignment

### I. Autonomous Collaboration

**Assessment**: PASS — the tool consumes the dispatch and
feedback-triage artifacts through their published schemas
(`schemas/review-dispatch`, `schemas/feedback-triage`), with no
runtime coupling to the commands that wrote them.

### II. Composability First

**Assessment**: N/A — no hero install or usage changes; the tool
is repo-local eval tooling.

### III. Observable Quality

**Assessment**: PASS — the dataset is machine-parseable, and
every row records the artifact files and GitHub objects its label
came from.

### IV. Testability

**Assessment**: PASS — the join and labelling run offline
against recorded fixtures; only collection needs GitHub.
