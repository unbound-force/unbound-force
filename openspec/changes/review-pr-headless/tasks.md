## 1. Plugin tools

- [x] 1.1 Widen `PriorFinding` (id, source, nullable comment id and
  path, every severity, title) and parse `uf-finding` markers from
  review bodies and inline comments (`extractBodyFindings`).
- [x] 1.2 Return prior findings in full mode and `finding_id_floor`
  from `resolve_review_mode`; read body findings in
  `assess_prior_review_staleness`.
- [x] 1.3 Add `render_review_findings` (id assignment, ordering,
  body entries, markers, resolved ids).
- [x] 1.4 Add `write_review_result` (validation, atomic write).
- [x] 1.5 Checkpoint: `review-pr-headless.test.ts`, the updated
  re-review and staleness tests, and the tool inventories pass.

## 2. Command

- [x] 2.1 Add `--body-only` and `--result <path>` to the arguments.
- [x] 2.2 Step 3.11 keeps the prior findings and the id floor;
  Step 3.12 checks body findings by id and leaves them out of thread
  resolution.
- [x] 2.3 Step 8b: finding ids and the body-only layout; Step 8c
  advisories note; Step 8d empty comments and the response ids;
  Step 8e writes the result on every exit.
- [x] 2.4 Sync the scaffold mirrors of the command and the plugin.

## 3. Verification

- [x] 3.1 `make plugin-test`, `go test -race -count=1 ./...`,
  `make lint-instructions`.
- [x] 3.2 CHANGELOG and AGENTS.md entries.
