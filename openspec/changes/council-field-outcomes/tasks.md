## 1. Core

- [x] 1.1 Add `internal/fieldoutcomes`: read dispatch and
  feedback-triage artifacts, validate them with
  `internal/schemas`, apply the owner filter, resolve the repo
  (design D6), attribute findings to runs (agent, model), and join
  findings to triage items (design D2, D6)
- [x] 1.1a Keep dispatch artifacts whose only schema errors are in
  run or plan model fields, and count them (design D7)
- [x] 1.2 Add outcome labelling with the precedence in design D3,
  recording each label's sources
- [x] 1.3 Add row keys and merge (design D4)
- [x] 1.4 Add the Markdown report: counts and rates by reviewer,
  severity and model, with the agent-decision note

## 2. Collection

- [x] 2.1 Add `cmd/field-outcomes`: an issue-lookup interface whose
  implementation calls `gh` for each filed issue's state, state
  reason and closer
- [x] 2.2 Add `make eval-field` (collect into `.uf/field/`) and
  add `.uf/field/` to `.gitignore`

## 3. Test

- [ ] 3.1 Record fixtures from real artifacts (unbound-force PRs
  only): one finding per outcome label, plus an other-owner
  artifact, a schema-invalid one and a model-field drift one
- [x] 3.2 Add the offline tests and `make eval-field-test`
- [x] 3.3 Add `internal/fieldoutcomes` (90 percent scope) and
  `cmd/field-outcomes` (helper scope) to `coverage-gate.json`

## 4. Lookup failures (design D8)

- [x] 4.1 Keep gh's stderr and GraphQL `errors[].message` in
  lookup errors and mark rate limits with `ErrRateLimited`
- [x] 4.2 Add the `lookup-failed` outcome and `lookup_error`;
  label failed lookups instead of stopping, stop lookups after a
  rate limit, and return `LookupStats`
- [x] 4.3 `collect` prints the failure count and exits 1 only
  when every lookup failed; the report adds "Issue lookups" and
  keeps `lookup-failed` out of rates; merge prefers looked-up rows
- [x] 4.4 Tests with fake lookups (rate limit part way, other
  error, all failed) and recorded gh error bodies

## 4a. Triage with no council dispatch (design D9)

- [x] 4a.1 `Join` adds a `source: "triage"` row per item of a
  triage with no earlier dispatch, keyed by repo, PR and thread,
  the later round winning, and labels it with D3 and D8
- [x] 4a.2 The report counts triage-only rows apart, lists their
  reviewers marked `(triage only)` and keeps them out of the
  severity and model tables
- [x] 4a.3 Tests: triage-only rows (rounds, machine copies, filed
  issue), the report split, and `Collect` end to end
- [x] 4a.4 Run on the telemetry store's views: 315 triage-only
  comments on 29 PRs reported under their reviewers
- [x] 4a.5 A reviewer named with and without `[bot]` is reported
  under the `[bot]` name

## 5. Verify

- [x] 5.1 Run `make check` (tests, lint, coverage gate)
- [ ] 5.2 Run `make eval-field` on this Mac's unbound-force fleet
  checkouts and confirm the counts match the test of 2026-12-23
  in direction (most MEDIUM and LOW findings filed; HIGH
  findings fixed in the PR)
- [x] 5.3 Confirm no file under any checkout's `.uf/artifacts/`
  changed
- [x] 5.4 Update `.eval/council/README.md`, `AGENTS.md` (project
  structure, build commands) and `CHANGELOG.md`
- [x] 5.5 Confirm constitution alignment: I, III and IV PASS, II
  N/A, as stated in `proposal.md`
