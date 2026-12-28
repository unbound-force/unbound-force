## 1. Schema

- [x] 1.1 Add `schemas/feedback-triage/v1.2.0.schema.json` with
  optional `dispatch_correlation_id` and `head_sha` (design D1),
  samples under `samples/v1.2.0/` (valid and invalid), README
- [x] 1.2 Add 1.2.0 to the hand-authored schema tests and a
  1.1.0/1.2.0 compatibility test in `internal/schemas/ci_test.go`

## 2. Writer tool

- [x] 2.1 Parse council PR dispatches in
  `review-dispatch-artifact.ts` (design D2)
- [x] 2.2 `write_feedback_triage_artifact`: `head_sha` and
  `dispatch_correlation_id` inputs, dispatch scan, 1.2.0 render
  and zod mirror
- [x] 2.3 Pass the frozen `head_sha` in
  `/uf.address-feedback` Section 4.7
- [x] 2.4 Plugin tests; scaffold mirrors

## 3. field-outcomes

- [x] 3.1 Load 1.2.0 and keep `dispatch_correlation_id` on the
  triage record
- [x] 3.2 Prefer the recorded dispatch in `Join`, time rule as
  fallback (design D3); offline tests

## 4. Docs and checks

- [x] 4.1 CHANGELOG, AGENTS.md field-outcomes bullet
- [x] 4.2 `make check`, `make eval-field-test`
