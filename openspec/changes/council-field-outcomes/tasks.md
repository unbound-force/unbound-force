## 1. Core

- [ ] 1.1 Add `.eval/field/join.ts`: read dispatch and
  feedback-triage artifacts, apply the owner filter and schema
  check, attribute findings to runs (agent, model), and join
  findings to triage items by PR, file and line (design D2)
- [ ] 1.2 Add outcome labelling with the precedence in design D3,
  recording each label's sources
- [ ] 1.3 Add row keys and `--merge` (design D4)
- [ ] 1.4 Add the Markdown report: counts and rates by reviewer,
  severity and model, with the agent-decision note

## 2. Collection

- [ ] 2.1 Add `.eval/field/collect.ts`: look up each filed issue's
  state, state reason and closer with `gh`, then call the core
- [ ] 2.2 Add `make eval-field` (collect into `.uf/field/`) and
  add `.uf/field/` to `.gitignore`

## 3. Test

- [ ] 3.1 Record fixtures from real artifacts (unbound-force PRs
  only): one finding per outcome label, plus an other-owner
  artifact and a schema-invalid one
- [ ] 3.2 Add the offline test and `make eval-field-test`
- [ ] 3.3 Run `make eval-field-test` in `ci_local.yml` beside
  `make eval-scenarios`, and add any new job to `CI OK`'s `needs`

## 4. Verify

- [ ] 4.1 Run `make eval-field-test` and `make eval-scenarios`
- [ ] 4.2 Run `make eval-field` on this Mac's unbound-force fleet
  checkouts and confirm the counts match the test of 2026-12-23
  in direction (most MEDIUM and LOW findings filed; HIGH
  findings fixed in the PR)
- [ ] 4.3 Confirm no file under any checkout's `.uf/artifacts/`
  changed
- [ ] 4.4 Validate `ci_local.yml` (actionlint)
- [ ] 4.5 Update `.eval/council/README.md`, `AGENTS.md` (project
  structure, build commands) and `CHANGELOG.md`
- [ ] 4.6 Confirm constitution alignment: I, III and IV PASS, II
  N/A, as stated in `proposal.md`
