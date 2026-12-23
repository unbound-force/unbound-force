## 1. Core

- [ ] 1.1 Add `internal/fieldoutcomes`: read dispatch and
  feedback-triage artifacts, validate them with
  `internal/schemas`, apply the owner filter, resolve the repo
  (design D6), attribute findings to runs (agent, model), and join
  findings to triage items (design D2, D6)
- [ ] 1.1a Keep dispatch artifacts whose only schema errors are in
  run or plan model fields, and count them (design D7)
- [ ] 1.2 Add outcome labelling with the precedence in design D3,
  recording each label's sources
- [ ] 1.3 Add row keys and merge (design D4)
- [ ] 1.4 Add the Markdown report: counts and rates by reviewer,
  severity and model, with the agent-decision note

## 2. Collection

- [ ] 2.1 Add `cmd/field-outcomes`: an issue-lookup interface whose
  implementation calls `gh` for each filed issue's state, state
  reason and closer
- [ ] 2.2 Add `make eval-field` (collect into `.uf/field/`) and
  add `.uf/field/` to `.gitignore`

## 3. Test

- [ ] 3.1 Record fixtures from real artifacts (unbound-force PRs
  only): one finding per outcome label, plus an other-owner
  artifact, a schema-invalid one and a model-field drift one
- [ ] 3.2 Add the offline tests and `make eval-field-test`
- [ ] 3.3 Add `internal/fieldoutcomes` (90 percent scope) and
  `cmd/field-outcomes` (helper scope) to `coverage-gate.json`

## 4. Verify

- [ ] 4.1 Run `make check` (tests, lint, coverage gate)
- [ ] 4.2 Run `make eval-field` on this Mac's unbound-force fleet
  checkouts and confirm the counts match the test of 2026-12-23
  in direction (most MEDIUM and LOW findings filed; HIGH
  findings fixed in the PR)
- [ ] 4.3 Confirm no file under any checkout's `.uf/artifacts/`
  changed
- [ ] 4.4 Update `.eval/council/README.md`, `AGENTS.md` (project
  structure, build commands) and `CHANGELOG.md`
- [ ] 4.5 Confirm constitution alignment: I, III and IV PASS, II
  N/A, as stated in `proposal.md`
