## 1. Schema

- [ ] 1.1 Allow `@` in `$defs/model` (segments after the
  provider) and `runs[].model_id` in
  `schemas/review-dispatch/v1.0.0.schema.json`, matching the
  plugin regexes exactly.
- [ ] 1.2 Add the host-resolved advisor branch to the run
  provenance `allOf` (design D3).
- [ ] 1.3 Copy the schema byte-identically to
  `.uf/schemas/review-dispatch/v1.0.0.schema.json` and
  `internal/scaffold/assets/uf/schemas/review-dispatch/v1.0.0.schema.json`.

## 2. Samples

- [ ] 2.1 [P] Add `schemas/review-dispatch/samples/valid-at-model-review-dispatch.json`.
- [ ] 2.2 [P] Add `schemas/review-dispatch/samples/valid-advisor-host-model-review-dispatch.json`.
- [ ] 2.3 [P] Add `schemas/review-dispatch/samples/invalid-advisor-host-provider.json`.

## 3. Drift test

- [ ] 3.1 Add a test in `internal/schemas/review_dispatch_test.go`
  that compares the schema's model and `model_id` patterns with
  the plugin's `ModelSchema` and `DispatchRunSchema` regexes.
- [ ] 3.2 Add table cases validating each `validateRunModel`
  branch (host, host-resolved advisor, explicit, advisor with a
  model) and the provider-segment `@` rejection.

## 4. Docs and verification

- [ ] 4.1 Record the 1.0.0 correction in
  `schemas/review-dispatch/README.md` and `CHANGELOG.md`.
- [ ] 4.2 Run `openspec validate review-dispatch-schema-parity`; under
  `--strict` the only finding is the warning on the repo's
  `originating_issue` key (AGENTS.md convention).
- [ ] 4.3 Run `make check`.
