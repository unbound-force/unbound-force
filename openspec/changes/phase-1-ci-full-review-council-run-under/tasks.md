<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Foundations and Pin Verification

- [x] 1.1 Re-resolve the pinned v2 version at work
  start and record verification evidence: confirm
  `2.6.6` (or its verified successor) via
  `npm view @opencode/cli@<ver> dist.integrity` /
  `dist.shasum` and the upstream release commit (e.g.
  `bd15a6c20e7fc1af357e209f5627f184e644c40c`,
  "release: v2.6.6"), name the version in
  `.github/workflows/ci_eval_council.yml` (workflow
  `env:` `OPENCODE_V2_VERSION` + job name + comment)
  and note rollback as reverting the pin commit in the
  PR description. File:
  `.github/workflows/ci_eval_council.yml`. Ref: 039
  FR-012/FR-014, T044 prerequisite.

- [x] 1.2 Complete the FR-013 11-item bump re-check
  checklist before the pin lands (plugin API
  stability, Bun in plugin runtime, CLI surface
  `session export` / `--server` / missing `attach`,
  message shapes for provenance/usage, `OPENCODE_`
  `CONFIG_CONTENT` vs inert `OPENCODE_PERMISSION`,
  fixed serve ports `4096`, directory-form plugin
  paths, `experimental.todo`, tool surface for the
  review-action allow list). Record results in the PR
  body. No file change, but blocks 2.x. Ref: 039
  FR-013, D2.

- [x] 1.3 Verify isolation, scope and non-required
  contracts: confirm `ci_eval_council.yml` has no
  `paths-ignore`, confirm the new job gates with
  `if:` (schedule/dispatch only, not `pull_request`),
  document that the v2 binary is never on PATH as
  `opencode` nor in default XDG dirs, and confirm
  `council-review-action` is absent from the v2 path
  until #1707. File:
  `.github/workflows/ci_eval_council.yml`. Ref: 039
  FR-015/FR-022, spec CI-FR-008, D6/D7.

## 2. Implement the Weekly Full Council on v2

- [x] 2.1 Add the isolated v2 install to
  `.github/workflows/ci_eval_council.yml`: install
  `@opencode/cli` at the exact pinned version under
  an isolated prefix (`npm --prefix` into
  `$RUNNER_TEMP/opencode-v2`) and export dedicated XDG
  dirs (`XDG_CONFIG_HOME`, `XDG_DATA_HOME`,
  `XDG_CACHE_HOME`, `XDG_STATE_HOME` scoped to the
  job's temp dir), verify the `dist.integrity` witness
  (`OPENCODE_V2_DIST_INTEGRITY` env, same
  `npm view … dist.integrity` check as the
  `plugin-tests-v2` job in `ci_local.yml`), guard with
  `$bin --version`, and kill any `serve --service`
  with `if: always()`. Pin `actions/setup-node` at
  its existing SHA; do not downgrade. File:
  `.github/workflows/ci_eval_council.yml`. Depends on
  1.1. Ref: 039 FR-012/FR-015, D2, `ci_local.yml`
  `plugin-tests-v2` pattern.

- [x] 2.2 Add the v2 council job to
  `.github/workflows/ci_eval_council.yml` that runs a
  full `uf.review-council` under the pinned v2 against
  a small canned `.eval/council` scenario with a
  deterministic answer key (e.g. `recall-seeded` /
  `defective-seeded`, one rep, `--profile baseline`,
  `timeout_seconds: 9000` / `timeout-minutes: 180`),
  calling providers via the same dispatch matrix
  (model-matrix + review-dispatch), not a mock. Wire
  triggers `on: schedule: cron '0 6 * * 6'` plus
  `workflow_dispatch` (with `ref`/`reps` parity where
  useful), guard with
  `if: github.event_name != 'pull_request'` or
  schedule/dispatch-only condition, scope to
  `github.repository == 'unbound-force/unbound-force'`,
  and set concurrency mirroring `plan`/`score`
  (real runs by `run_id`, PR dry runs exclusive). Do
  not mark as required / do not add to `CI OK`; leave
  `council-review-action` out of the job (blocked by
  #1707). File:
  `.github/workflows/ci_eval_council.yml` (new job,
  e.g. `council-v2` / `council-full-v2`). Depends on
  2.1. Ref: 039 FR-017, contract `ci-duall-legs` §
  #1858, D1/D4/D6, research.md RQ-07.

- [x] 2.3 Add key extraction and env scoping to the v2
  council job: `OPENCODE_CONFIG_CONTENT:
  ${{ secrets.OPENCODE_CONFIG_CONTENT }}` at workflow
  scope, then in the job
  `ENMAAS_KEY="$(.eval/lib/key-from-opencode-config
  .sh)"`, `echo "::add-mask::$ENMAAS_KEY"`, `export
  ENMAAS_KEY`, `unset OPENCODE_CONFIG_CONTENT` before
  `make eval-deps` / `.eval/run.sh`
  (`--fixtures .eval/council --only "^<scenario>$"
  --profile baseline --reps 1 --rep-index 1 --output
  "$EVAL_OUT"`). File:
  `.github/workflows/ci_eval_council.yml`. Depends on
  2.1. Ref: spec CI-FR-008, D3,
  `ci_eval_council.yml` `run` job pattern,
  `.eval/lib/key-from-opencode-config.sh`.

- [x] 2.4 Add finalized-verdict + provenance/usage/
  model-mismatch assertions to the v2 council job:
  after `.eval/run.sh` / `.eval/score.sh`, assert a
  finalized `verdict`, intact `head_sha` +
  `correlation_id` + `run_id`, intact `cost` +
  `tokens` + `model: { id, providerID, variant? }`
  from the assistant message per R7, and
  `expected_model` vs `actual_model` mismatch
  reporting (`model.{id,providerID}`); any failure
  MUST `exit 1` failing the job. Upload `run-*` and
  `scores` artifacts (30/90-day retention per
  existing jobs) and handle partial runs via
  `if: always()` scoring/upload. File:
  `.github/workflows/ci_eval_council.yml`. Depends on
  2.2. Ref: spec CI-FR-009, 039 FR-017/FR-011,
  T045, research.md RQ-05/RQ-07.

- [ ] 2.5 Add synthetic-parent-message and
  `finish:"error"` coverage to the v2 scenario/job:
  ensure the canned scenario drives a child interrupt
  (verifying `finish:"error"` with absent
  `cost`/`tokens` and `wait` not throwing), assert the
  synthetic parent-message guard (one answer per
  child, not two) and that absent `cost`/`tokens` on
  `finish:"error"` is accepted (CI-FR-010 caveat).
  File: `.github/workflows/ci_eval_council.yml` and
  optionally the chosen `.eval/council/<scenario>/`
  fixture if it needs a v2-path tweak (keep minimal
  — one scenario, one key). Depends on 2.2. Ref: spec
  CI-FR-010, 039 FR-011/R7, T046.

- [ ] 2.6 Confirm `council-review-action` exclusion and
  gatekeeping-only delta: inspect
  `.github/workflows/ci_eval_council.yml` diff to
  verify no job feeds the v2 binary into
  `council-review-action/`, no threshold is lowered,
  no SHA pin is moved to a mutable tag, no existing
  job is removed, and `paths-ignore` is absent; the
  diff only adds checks. File:
  `.github/workflows/ci_eval_council.yml`. Depends on
  2.2–2.5. Ref: spec CI-FR-008, 039 FR-022, D7.

## 3. Verification and Documentation

- [ ] 3.1 Run local verification replicating CI:
  `make check` + `make plugin-test` + `make
  eval-scenarios`, run the isolated v2 install
  (`npm --prefix` + XDG + `npm view … dist.integrity`
  + `$bin --version`), exercise the key-extraction
  script against a fixture config, and exercise the
  verdict/provenance/usage/mismatch assertions against
  a stored run fixture (all four `run-*` states:
  pass w/ finalized verdict + intact fields,
  pass w/ `finish:"error"` no cost/tokens,
  fail w/ missing `correlation_id`,
  fail w/ missing `cost`/`tokens` on non-error — and
  confirm breaking the executor makes the job fail).
  No file change. Depends on 2.x. Ref: 039 FR-017
  "job passes on main, breaking makes it fail",
  T044–T046.

- [ ] 3.2 Assess documentation impact per AGENTS.md
  Behavioral Rules: update `CHANGELOG.md` if
  user-facing (likely `ci:` entry noting the v2
  weekly council), assess whether `AGENTS.md` CI
  workflow structure table and `docs/` need updating,
  and record that CI-only is exempt from filing a
  docs issue but the assessment is still recorded in
  the PR. Files (if needed): `CHANGELOG.md`,
  `AGENTS.md`. Depends on 2.x. Ref: 039 FR-028.

- [ ] 3.3 Verify constitution alignment (proposal
  section) still holds after implementation: I.
  Autonomous Collaboration (independent v2-council
  artifact), II. Composability First (v2 additive, v1
  value intact), III. Observable Quality (finalized
  verdict + `head_sha`/`correlation_id`/`cost`/`tokens
  `/`model.{id,providerID,variant?}` + mismatch, v2
  pin named per FR-012, SC-004 green on `main`), IV.
  Testability (canned scenario + deterministic key +
  `score.sh`; pass proves council on v2, breakage
  fails job), V. Security by Default (exact pin +
  `dist.integrity` + isolated XDG + key-only extraction
  + action exclusion until #1707), VI. Deterministic
  Execution (pinned deterministic steps, outputs
  rendered by tools). Record PASS/N/A justifications
  in the PR and ensure no gate is weakened. No file
  change. Depends on 3.1. Ref: proposal VI.
