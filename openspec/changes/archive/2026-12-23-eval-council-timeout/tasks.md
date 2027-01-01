## 1. Raise the limits

- [x] 1.1 Set `timeout_seconds: 9000` in the six
  `.eval/council/*/task.yaml` files
- [x] 1.2 Set the `run` job's `timeout-minutes: 180` in
  `.github/workflows/ci_eval_council.yml` and update its comment
- [x] 1.3 Update `specs/037-review-council-evals/contracts/ci-workflow.md`
  to `timeout-minutes: 180`

## 2. Verify

- [x] 2.1 Run `make eval-scenarios` (offline)
- [x] 2.2 Validate the workflow YAML (actionlint if installed)
- [x] 2.3 Add a `CHANGELOG.md` entry
- [x] 2.4 Confirm constitution alignment: III and IV PASS, I and
  II N/A, as stated in `proposal.md`
