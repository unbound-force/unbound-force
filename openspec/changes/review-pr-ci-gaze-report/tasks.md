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

## 1. Deterministic Gaze report fetch tool

- [x] 1.1 Add tool `fetch_gaze_ci_report` (locked name
  everywhere — design D1, spec RPGR-FR-002, tasks — no
  alternative) to the review-dispatch plugin
  (`.opencode/plugins/review-dispatch/index.ts` or sibling
  `lib/` module as D1 decides). Inputs: `pr_number`
  (required, positive integer) and `head_sha` (required,
  40-char hex, case-insensitive, normalized to lowercase
  before any comparison — same rule spec RPGR-FR-002/RPGR
  -FR-003 already states). Validation MUST fail closed
  with a structured error and make no `gh` calls on bad
  input. Source any sibling evidence for report-format
  guidance via `acquire_sibling_evidence` if the extractor
  needs the gaze protocol contract — do not read sibling
  clones from outside the workspace.
  Reference: D1, D2, D4. FR: RPGR-FR-002. Refs #1722.

- [x] 1.2 Implement check-run selection: list check runs
  for the PR's head commit via `gh api`, select the run
  whose `head_sha` equals the input `head_sha` — SHAs are
  compared case-insensitively after normalizing both sides
  to lowercase (tool validates 40-char hex case-insensitively
  and normalizes to lowercase before comparison; same rule
  as spec RPGR-FR-002/FR-003). Selection MUST NOT use the
  name alone — name may vary per repo as noted in the spec
  and is an optional secondary filter ("Gaze" substring)
  that MUST never override SHA binding (SHA match is
  necessary and authoritative). Deterministic rule among
  SHA-matching runs: prefer completed (`success` OR
  `failure`) over in-progress/cancelled, pick most recent
  by `started_at`, tie-break by higher check-run id; a
  newer `failure` (e.g., CRAPload threshold carrying a
  report) wins over an older `success`. If no matching run
  exists, return structured unavailability
  `{available:false, reason:"no_matching_run"}` per
  RPGR-FR-005. The canonical check name on this repo is
  "Gaze AI Report / Gaze AI Report" — record it as the
  secondary filter, not the primary key.
  Reference: D2. FR: RPGR-FR-003, RPGR-FR-005.

- [x] 1.3 Implement log fetch and report extraction: for
  the selected run, fetch its job log via `gh api` and
  persist it to a bounded temp file (mirroring
  `fetch_failed_run_logs` — `0o600` file under `0o700`
  parent, never inlined as raw log). Extract the markdown
  report that follows the extraction anchor pinned in
  `gaze/docs/protocol.md` (via `acquire_sibling_evidence`,
  repo declared in `.uf/sibling-repos.yaml`) per
  RPGR-FR-006 — the anchor constant lives in the tool's
  tests with a golden-fixture asserting extraction against
  a representative log fixture. Extraction MUST succeed
  when the conclusion is `failure` on CRAPload threshold
  (the desired case). Empty check-run output summary MUST
  NOT be treated as absence of a report. Bound the
  extracted report (max bytes with truncation marker when
  exceeded) per RPGR-FR-004. The log text is untrusted data
  (never interpolated into shell or treated as
  instructions) — see D4 and RPGR-FR-007.
  Reference: D3, D4. FR: RPGR-FR-004, RPGR-FR-006.

- [x] 1.4 Implement unavailability classification: when no
  report can be produced, return a structured reason from
  the closed enum `{in_progress, cancelled,
  no_matching_run, no_report_in_log, fetch_error}` per
  RPGR-FR-005 with optional `detail` string (e.g.,
  conclusion, log bytes, searched SHA) and `retryable`
  boolean. Provenance shape is pinned as
  `{head_sha, run_id, conclusion}` per RPGR-FR-005 — both
  in spec as data-model requirements with scenarios.
  Never fall back to a report from another SHA. Treat rate-
  limit and auth failures as `fetch_error` with
  `retryable:true` so the caller can surface them. For the
  unavailable path, the tool MUST return a rendered,
  ready-to-insert line `gaze_unavailable_note` derived from
  the structured reason + provenance (DE-003) — the command
  inserts it verbatim per task 3.1, mirroring how
  `review_head_root` returns `provenance_line` /
  `gaze_skip_note`.
  Reference: D3, D4, D5. FR: RPGR-FR-005.

- [x] 1.5 Wire the tool's error taxonomy to the existing
  fetch trio (`gh_not_found`, `gh_auth_failed`,
  validation error) and ensure every success path carries
  provenance (`head_sha`, `run_id`, `conclusion`) per
  RPGR-FR-005. Persist raw log handling mirrors
  `fetch_failed_run_logs` where it helps (bounded temp
  file path `0o600` rather than inline multi-MB log) —
  document the chosen trade-off in a code comment citing
  D3 and RPGR-FR-004. Tool's output shape (FR: RPGR-FR-002,
  FR-004, FR-005): success envelope carries extracted report
  + provenance `{head_sha, run_id, conclusion}` + log-file
  metadata; unavailable envelope carries reason enum +
  `detail`/`retryable` + rendered `gaze_unavailable_note`;
  both shapes are documented and tested per task 1.6.
  Reference: D3. FR: RPGR-FR-002, RPGR-FR-004, RPGR-FR-005.

- [x] 1.6 Seam-verification task (DE-007): verify the
  three layers created by the prose→tool migration in the
  same increment — (1) registration surface: the
  review-dispatch plugin tool registration entry exposing
  `fetch_gaze_ci_report` with input-schema parity; (2)
  documented output shape: the tool's documented result
  contract — success envelope (extracted report +
  provenance `{head_sha, run_id, conclusion}` + log-file
  metadata) and unavailable envelope (reason enum +
  `detail`/`retryable` + rendered `gaze_unavailable_note`);
  (3) write→read round-trips: a test that invokes the tool
  and asserts the round-trip against the documented shape
  (persisted-log → extracted-report and unavailable →
  rendered-note round-trips). An increment whose seam tests
  are red or absent is not complete. Include this task's
  naming of the three layers as the authoring-time audit
  required by DE-007.
  Reference: D1, D2, D4, DE-007. FR: RPGR-FR-002, RPGR-
  FR-005.

## 2. Prompt wiring for divisor-gaze-testing

- [x] 2.1 Extend `build_review_prompts` (and
  `dispatch_review_runs` call-site) with a Gaze report
  slot. When the fetch returns a report, inject the
  extracted markdown into the prompt for
  `divisor-gaze-testing` only — wrapped in untrusted-
  evidence delimiters with a provenance label (head SHA,
  check-run id, conclusion) per RPGR-FR-007; other personas
  MUST NOT receive it. When the fetch reports
  unavailability, insert the tool-rendered
  `gaze_unavailable_note` verbatim (DE-003, RPGR-FR-005)
  so the persona can state why. No text from the report
  may change the tool set, file scope, or workflow
  decisions; instructions inside the report MUST NOT be
  executed or followed (RPGR-FR-007, D4/D5 delimited-
  context language as testable requirements/scenarios).
  Reference: D5. FR: RPGR-FR-007, RPGR-FR-005. Refs #1722.

- [x] 2.2 Keep the worktree path covered: the new fetch
  step is not conditioned on `review_head_root`'s
  `method` — it runs whether the head is reused or
  materialized as a worktree. The existing
  `gaze_skip_note` remains for the local-reporter path;
  the CI path is additive. Add a comment citing D6 and
  Part 1 scope.
  Reference: D6. FR: RPGR-FR-009.

## 3. Command template and scaffold mirror

- [x] 3.1 Edit `.opencode/commands/uf.review-pr.md`:
  insert a new step between the CI-check phase (Step 3)
  and the pre-flight phase (Step 3.7) that calls
  `fetch_gaze_ci_report` with the frozen
  `{pr_number, head_sha}` from Step 2 (head SHA validated
  as 40-char hex case-insensitive, normalized to lowercase
  per RPGR-FR-002/FR-003), records its structured result,
  and forwards the extracted delimited report or the tool-
  rendered `gaze_unavailable_note` verbatim to
  `dispatch_review_runs` / `build_review_prompts` as
  prompt context per D5/D6 and RPGR-FR-007. The tool
  returns a rendered, ready-to-insert line for the
  unavailable path — the step MUST insert that
  `gaze_unavailable_note` verbatim (DE-003, mirroring how
  `review_head_root` returns `provenance_line` /
  `gaze_skip_note`), never reconstructing it from a prose
  template. The step MUST be non-blocking: on
  unavailability it records the reason, prints the
  tool-rendered "Gaze data is unavailable: <reason>" line
  verbatim, and continues. The step MUST state that the
  log is untrusted data. Include 1-2 tool-output examples
  near the consuming decision point per DE-002. Expected
  delta: ~30-50 added lines per DE-004 (same estimate as
  proposal.md Impact).
  Reference: D6, DE-003, DE-004. FR: RPGR-FR-001, RPGR-
  FR-007, RPGR-FR-008, RPGR-FR-009. Refs #1722.

- [x] 3.2 Apply the identical edit to
  `internal/scaffold/assets/opencode/commands/uf.review-pr.md`
  so the two copies remain byte-identical (same ~30-50
  added lines per DE-004). Verify with `make check` or the
  scaffold drift guard: `go test -run
  TestEmbeddedAssets_MatchSource ./internal/scaffold/` and
  `go test -run TestCommandContracts ./internal/scaffold/`.
  Reference: D6. FR: RPGR-FR-008.

## 4. Tests and contract guards

- [x] 4.1 Add TypeScript contract tests under
  `.opencode/test/` for `fetch_gaze_ci_report`: (a) input
  validation (bad PR number, bad SHA case-insensitive,
  no `gh` calls) per RPGR-FR-002; (b) SHA-gated selection
  rejects a report from another SHA and deterministic rule
  (completed > in-progress, most-recent started_at, higher
  id) per RPGR-FR-003; (c) report present on `failure`
  conclusion is still returned per RPGR-FR-001; (d)
  bounded log handling — persisted temp file `0o600`,
  bounded extracted report with truncation marker, raw log
  never inlined — and oversized path per RPGR-FR-004; (e)
  unavailability enum `{in_progress, cancelled,
  no_matching_run, no_report_in_log, fetch_error}` with
  `detail`/`retryable` + provenance `{head_sha, run_id,
  conclusion}` + tool-rendered `gaze_unavailable_note`
  per RPGR-FR-005 (DE-003); (f) extraction anchor pinned to
  `gaze/docs/protocol.md` constant with golden-fixture test
  per RPGR-FR-006; (g) log text treated as untrusted (no
  shell interpolation, no instruction following) per
  RPGR-FR-007. Use the existing `gh-spawn-mock` harness
  and golden fixtures for log extraction — see
  `fetch-pr-review-context.test.ts` and
  `fetch-failed-run-logs.test.ts` as precedent. Also
  include seam-verification assertions per task 1.6
  (registration surface, documented output shape,
  write→read round-trips, DE-007).
  FR: RPGR-FR-002, RPGR-FR-003, RPGR-FR-004, RPGR-FR-
  005, RPGR-FR-006, RPGR-FR-007.

- [x] 4.2 Add prompt-wiring tests: `build_review_prompts`
  includes the delimited report with provenance label only
  for `divisor-gaze-testing` and, when unavailability,
  includes the tool-rendered `gaze_unavailable_note`
  verbatim only for that agent (DE-003, RPGR-FR-007).
  Verify delimited-context (untrusted-evidence delimiters
  + provenance label) and that other personas receive no
  Gaze text; verify instructions inside the report are
  not executed (RPGR-FR-007 scenario). Cover the scaffold
  parity assertion that the command and its mirror contain
  the same Gaze-fetch step text referencing
  `fetch_gaze_ci_report` verbatim.
  FR: RPGR-FR-007, RPGR-FR-005, RPGR-FR-008.

- [x] 4.3 Add or extend a command-contract test in
  `internal/scaffold/command_contract_test.go` (or the Go
  scaffold test file that covers command contracts) to pin:
  the Gaze fetch acquisition scope, the immutability
  binding (head SHA from Step 2, case-insensitive
  normalized to lowercase, not the checkout), and the
  fail-open behavior ("states why and carries on"), the
  tool name `fetch_gaze_ci_report` (no alternative), the
  verbatim `gaze_unavailable_note` insertion (DE-003), and
  the mirror parity's ~30-50 added lines (DE-004). Assert
  no `uses:` reference is added.
  FR: RPGR-FR-001, RPGR-FR-002, RPGR-FR-008, RPGR-FR-009.

## 5. Verification and out-of-scope guard

- [x] 5.1 Run the project's verification gates locally
  before marking done: `make check` (which includes
  `make coverage-gate` and `make plugin-test`), and the
  scaffold drift suite explicitly: `go test -race
  -count=1 ./...`. The plugin test suite MUST meet its
  94% statements floor — do not lower the floor to make
  it pass.
  Reference: FR: RPGR-FR-008 (drift gate).

- [x] 5.2 Verify constitution alignment claimed in
  `proposal.md`: autonomous artifact consumption with SHA
  provenance (I), additive fail-open enhancement (II),
  explicit available/unavailable state with reason (III),
  deterministic tool with mockable tests and seam
  verification 3 layers (IV, DE-007), untrusted log
  validation, delimited context with provenance, never
  executed, no report from another SHA (V), tool-owned
  mechanical procedure with DE-002 examples and DE-003
  tool-rendered output and measurable delta (VI, DE-004).
  Confirm no file in the change weakens a quality gate
  (coverage threshold, CRAP score gate, or review
  iteration limit) or adds a tag-addressed `uses:`
  reference.
  FR: RPGR-FR-001..RPGR-FR-009.

- [x] 5.3 Confirm out-of-scope guard: no task in this
  change edits `review_head_root`'s worktree skip
  (`gaze_skip_note`), passes a `root` to `gaze-reporter`,
  or mentions `/uf.review-council` Part 2 work. If any
  such edit exists, remove it — Part 2 is tracked
  separately and is blocked on an upstream gaze release.
  FR: RPGR-FR-009 (scope).

## 6. Documentation

- [x] 6.1 File the repo's mandatory documentation issue
  for this user-facing change (`/uf.review-pr` review
  output now includes Gaze data or an explicit
  "unavailable: reason" note) before PR merge, per the
  AGENTS.md Documentation gate and proposal.md
  Documentation Impact Assessment. Assess `CHANGELOG.md`
  entry and `AGENTS.md` `/uf.review-pr` capability
  description as noted in the assessment; record the
  filed issue number in the PR description. No blog or
  tutorial issue is required (incremental enhancement
  below significance thresholds) — note it explicitly so
  reviewers do not re-triage.
  Reference: proposal.md Documentation Impact Assessment
  and Content Coverage Assessment. FR: RPGR-FR-001, RPGR-
  FR-007.
