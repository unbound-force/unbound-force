## 1. Rubric and schema

- [ ] 1.1 Add `.opencode/uf/packs/action.md` (verdicts, effort
  sizes, severity floors, examples of each action) and its
  scaffold mirror; list it in AGENTS.md's Convention Packs
  (design D1)
- [ ] 1.2 Add `schemas/review-dispatch/v1.1.0.schema.json` with
  optional `action`, `value_reason`, `effort` on run and
  consolidated findings; samples (valid and invalid), README
  version row, uf-schemas mirror, and the hand-authored schema
  tests (design D4)

## 2. Review dispatch plugin

- [ ] 2.1 Require the three fields in the submit tool and
  `RESPONSE_CONTRACT`, point reviewers to the pack, and enforce
  the severity floors as a refinement (design D2, D3)
- [ ] 2.2 Emit review-dispatch 1.1.0 and carry the fields through
  `RunFindingSchema` and `ConsolidatedFindingSchema`
- [ ] 2.3 Merge verdicts in `deduplicateFindings` (design D5)
- [ ] 2.4 Leave `computeVerdict` and `runVerdict` severity-only,
  pinned by a test with a `dont-act` LOW finding
- [ ] 2.5 Render the Action bullet and add the fields to the
  review result JSON; test that prior-finding parsing still finds
  every finding (design D6)
- [ ] 2.6 Update the Divisor agents' Output Format blocks to name
  the three fields, and their scaffold mirrors

## 3. Triage and filed issues

- [ ] 3.1 Route MEDIUM and LOW by the verdict in
  `uf.address-feedback.md` §2.5, falling back when there is none
  (design D7), and its scaffold mirror
- [ ] 3.2 Add the optional marker inputs and
  `feedback.issue_label` to `file_feedback_issue`; build the
  marker in the tool (design D8)

## 4. field-outcomes

- [ ] 4.1 Read 1.0.0 and 1.1.0 artifacts; add `Action` and
  `Effort` to rows without changing keys
- [ ] 4.2 Add the "By action" group, the per-reviewer calibration
  table and the dont-act-later-fixed count (design D9)
- [ ] 4.3 Offline tests from the 1.1.0 samples

## 5. Docs and checks

- [ ] 5.1 CHANGELOG entry; AGENTS.md field-outcomes bullet
- [ ] 5.2 `make check` and `make eval-scenarios` pass;
  `severity.md`, coverage thresholds and CI flags unchanged
- [ ] 5.3 File the documentation issue for the user-facing change
