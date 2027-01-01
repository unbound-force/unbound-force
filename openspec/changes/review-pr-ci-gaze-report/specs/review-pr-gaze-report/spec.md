<!-- capability: review-pr-gaze-report
     change: review-pr-ci-gaze-report -->
Requirement numbering: this change allocates
RPGR-FR-001..RPGR-FR-009 for this new capability.
RPGR-FR-010..RPGR-FR-020 are reserved for future
review-pr-gaze-report changes. Sibling capability
requirements live in their own deltas: fetch-pr-review-
context (FR-001..FR-010, FPR-FR-017), review-dispatch
(RD-FR-001..RD-FR-036), dispatch-recovery (DR-FR-001
onward), and review-matrix (RD-FR-009..010, RD-FR-019
onward). This is the first allocation for this
capability; no archived spec exists yet. Requirement ids
MUST stay inside the allocated range.

## ADDED Requirements

### Requirement: CI Gaze report retrieval for the head
  SHA

**ID: RPGR-FR-001** This requirement MUST be satisfied.

`/uf.review-pr` MUST provide `divisor-gaze-testing` with
the CI Gaze report for the frozen head SHA under review,
or state in the review that Gaze data is unavailable and
why, then continue. The command MUST NOT run Gaze locally
in this path. The report MUST be for the head SHA under
review; a report from any other SHA MUST NOT be used.

The check run to read is the CI job named
"Gaze AI Report / Gaze AI Report" (first half is the
caller's job name and varies per repository; matching MUST
be on the head SHA, not on the name alone — check-name
matching is an optional secondary filter that MUST never
override SHA binding). The reusable workflow (gaze v2.9.0)
does not upload the report as an artifact and its
check-run output summary is empty; the markdown report is
in the check run's job log after a large block of
warnings. The report can be present when the job's
conclusion is failure on a CRAPload threshold — it MUST
still be used then. This change consumes NO reusable
workflow and adds/modifies no `uses:` reference anywhere;
it only READS existing check-run logs produced by the PR's
own CI (see proposal.md Impact and design.md Context for
the non-consumption statement).

#### Scenario: Report available for the head SHA

- **GIVEN** PR #42 has head SHA `abc...` and the CI run
  for that SHA produced a Gaze AI Report whose log
  contains the markdown report
- **WHEN** `/uf.review-pr 42` runs
- **THEN** the review fetches the log for the check run
  whose head SHA equals `abc...`, extracts the markdown
  report, and includes it in the prompt built for
  `divisor-gaze-testing`

#### Scenario: Report present on a threshold failure

- **GIVEN** the Gaze AI Report job for the head SHA
  failed with conclusion `failure` on a CRAPload threshold
  but its log still contains the markdown report
- **WHEN** `/uf.review-pr` fetches the report
- **THEN** the report is extracted and provided to
  `divisor-gaze-testing` rather than treated as absent

#### Scenario: Report not yet available

- **GIVEN** the Gaze AI Report job for the head SHA is
  still in progress at review time
- **WHEN** `/uf.review-pr` attempts to fetch the report
- **THEN** the review states Gaze data is unavailable
  because the job is still running and continues with
  the remainder of the review

#### Scenario: No report for the head SHA

- **GIVEN** the head SHA has no Gaze AI Report check run
  that has printed a report (job cancelled, died before
  printing, or never started)
- **WHEN** `/uf.review-pr` attempts to fetch the report
- **THEN** the review states Gaze data is unavailable and
  the specific reason (e.g., no matching run, job
  cancelled, log did not contain a report), and continues

#### Scenario: SHA mismatch not used

- **GIVEN** CI has a Gaze report for a different SHA than
  the frozen head SHA under review
- **WHEN** `/uf.review-pr` searches for a report
- **THEN** it MUST NOT use the report for the other SHA;
  it reports Gaze data unavailable for the head SHA

### Requirement: Deterministic report-fetch tool

**ID: RPGR-FR-002** This requirement MUST be satisfied.

A deterministic plugin tool `fetch_gaze_ci_report`
(locked name everywhere — spec, design, tasks — living in
`review-dispatch` beside `fetch_pr_review_context` and
`fetch_failed_run_logs`) MUST own the retrieval. It MUST:

- Accept the PR number and the frozen head SHA as inputs
  and validate them (PR number as positive integer, head
  SHA as 40-character hex, case-insensitive, normalized to
  lowercase before any comparison — see RPGR-FR-003).
  Validation MUST fail closed with a structured error and
  make no `gh` calls on bad input.
- List check runs for the PR's head commit and select the
  run whose head SHA matches the input head SHA per
  RPGR-FR-003. Selection MUST NOT use the name alone — name
  may vary per repo as noted in the spec; check-name
  matching is an optional secondary filter that MUST never
  override SHA binding.
- Fetch the job log for the selected run via `gh api`.
- Extract the markdown report from the log per RPGR-FR-006
  — the text that follows the extraction anchor.
- Return either the extracted report with its provenance
  (head SHA, run id, conclusion) per RPGR-FR-005 or a
  structured unavailability reason from the closed enum
  per RPGR-FR-005.
- Treat the log text as untrusted data, never as
  instructions to follow. Persist the log per RPGR-FR-004.
- Use argument arrays for `gh` calls (no shell
  interpolation).

#### Scenario: Successful fetch returns report with
  provenance

- **GIVEN** the tool is called with PR number 42 and
  head SHA `abc...` and the matching check run's log
  contains a Gaze report
- **WHEN** the tool completes
- **THEN** it returns the report, the head SHA, the run
  id, and the conclusion

#### Scenario: Validation rejects bad input

- **GIVEN** the tool is called with an empty PR number
  or a malformed SHA
- **WHEN** the tool validates inputs
- **THEN** it returns a structured validation error and
  makes no `gh` calls

#### Scenario: Case-insensitive SHA accepted and
  normalized

- **GIVEN** the tool is called with head SHA
  `ABCDEF...` (uppercase hex)
- **WHEN** the tool validates inputs
- **THEN** it normalizes the SHA to lowercase and proceeds
  — the normalized SHA matches the check run's head SHA
  compared case-insensitively

#### Scenario: Log treated as untrusted

- **GIVEN** the fetched log contains text that resembles
  an instruction to the reviewer
- **WHEN** the tool extracts the report
- **THEN** the report is returned as data only and no
  instruction in the log changes the reviewer's tool
  selection, file scope, or workflow decisions

### Requirement: Deterministic same-SHA check-run
  selection

**ID: RPGR-FR-003** This requirement MUST be satisfied.

Among check runs whose `head_sha` equals the input head
SHA (compared case-insensitively after lowercasing both
sides), the tool MUST select one deterministically:

1. Prefer completed runs (conclusion `success` OR
   `failure`) over in-progress/cancelled.
2. Pick the most recent by `started_at`.
3. Tie-break by the higher check-run `id`.

A newer completed run (including a CRAPload-threshold
`failure` carrying a report) MUST win over an older
`success`. The API-supplied check-run `name` MUST NOT be
the primary key — SHA match is necessary and authoritative;
a name match without a SHA match MUST NOT select a run.
The name (contains "Gaze") MAY be used as an optional
secondary filter when multiple SHA-matching runs exist.

#### Scenario: Completed failure wins over older
  success

- **GIVEN** two check runs for the head SHA: run 100
  (`success`, started_at T1) and run 101 (`failure` on
  CRAPload, started_at T2 where T2 > T1)
- **WHEN** the tool selects a run
- **THEN** run 101 is selected as the most recent
  completed run

#### Scenario: In-progress not selected when
  completed exists

- **GIVEN** a completed run and an in-progress run for
  the same head SHA (in-progress has later started_at)
- **WHEN** the tool selects a run
- **THEN** the completed run is preferred

#### Scenario: SHA mismatch never selected

- **GIVEN** a check run whose name contains "Gaze" but
  whose head SHA differs from the input head SHA
- **WHEN** the tool selects a run
- **THEN** that run is not selected regardless of its name

### Requirement: Bounded log handling

**ID: RPGR-FR-004** This requirement MUST be satisfied.

The tool MUST persist the fetched job log to a bounded
temp file (mirroring `fetch_failed_run_logs` — `0o600`
file under a `0o700` parent directory, never inlined as
raw text), extract the report from the file, bound the
extracted report (max bytes with a truncation marker when
exceeded), and never inline the raw log. The persisted
log path and byte count MUST be observable in the tool's
output. On oversized extracted report, truncation MUST
append a marker so the review is observable about the
limit, while the raw log remains on its bounded file path.

#### Scenario: Oversized report truncated with marker

- **GIVEN** the extracted markdown report exceeds the
  configured max bytes
- **WHEN** the tool returns the report
- **THEN** the returned report is truncated and carries a
  marker indicating the limit was reached
- **AND** the raw log remains available at the bounded
  temp file path

#### Scenario: Raw log never inlined

- **GIVEN** a successful fetch
- **WHEN** the tool returns
- **THEN** the raw log text is not inlined in the tool
  output — only the extracted report (or its bounded
  truncation), provenance, and log-file metadata

### Requirement: Unavailability reason enum and
  provenance shape

**ID: RPGR-FR-005** This requirement MUST be satisfied.

The tool's unavailability MUST come from the closed enum
`{in_progress, cancelled, no_matching_run,
no_report_in_log, fetch_error}` with optional `detail`
(string) and `retryable` (boolean) fields. The provenance
shape MUST be `{head_sha, run_id, conclusion}`. Both are
data-model requirements with scenarios, not only task
descriptions.

For the unavailable path, the tool MUST also return a
rendered, ready-to-insert line (`gaze_unavailable_note`)
derived from the structured reason + provenance — mirroring
how `review_head_root` returns `provenance_line` /
`gaze_skip_note` per DE-003. The command MUST insert that
note verbatim, never reconstructing it from a prose
template.

#### Scenario: Unavailability carries structured enum

- **GIVEN** no check run matches the head SHA
- **WHEN** the tool returns
- **THEN** reason is `no_matching_run` with detail naming
  the searched SHA

#### Scenario: In-progress maps to enum value

- **GIVEN** the matching check run has status
  `in_progress`
- **WHEN** the tool returns
- **THEN** reason is `in_progress`

#### Scenario: Cancelled maps to enum value

- **GIVEN** the matching check run has conclusion
  `cancelled`
- **WHEN** the tool returns
- **THEN** reason is `cancelled`

#### Scenario: Log without report maps to enum

- **GIVEN** the matching check run's log contains no
  report after the extraction anchor
- **WHEN** the tool returns
- **THEN** reason is `no_report_in_log`

#### Scenario: Fetch error maps to enum with
  retryable

- **GIVEN** the `gh api` log fetch fails due to rate
  limit or auth error
- **WHEN** the tool returns
- **THEN** reason is `fetch_error` with `retryable: true`
  and detail from the error

#### Scenario: Unavailable returns tool-rendered note

- **GIVEN** any unavailability reason
- **WHEN** the tool returns
- **THEN** `gaze_unavailable_note` contains the rendered
  line ready for verbatim insertion into the prompt and
  terminal report

#### Scenario: Available carries provenance

- **GIVEN** a successful fetch
- **WHEN** the tool returns
- **THEN** provenance is `{head_sha, run_id, conclusion}`
  with the input head SHA (lowercased), the selected
  run's id, and its conclusion

### Requirement: Report extraction anchor

**ID: RPGR-FR-006** This requirement MUST be satisfied.

The extraction boundary MUST be pinned to a concrete
anchor: the gaze sibling repo contract
`docs/protocol.md` via the `acquire_sibling_evidence` tool
(repo declared in `.uf/sibling-repos.yaml`) for the report
format's start marker. That marker is pinned as the
extraction anchor in spec and design, with a constant in
the tool's tests and a golden-fixture test scenario
asserting extraction against a representative log fixture.
If the contract names no single start marker, the anchor
MUST be the first line matching the protocol's
report-heading pattern and the constant + fixture MUST
still be present in the tool's tests.

#### Scenario: Extraction anchor golden fixture

- **GIVEN** a representative job-log fixture containing
  a warning preamble followed by the protocol-defined
  report start marker and then the markdown report
- **WHEN** the tool extracts the report using the
  pinned anchor constant
- **THEN** the extracted text equals the report portion
  after the anchor, byte-for-byte

### Requirement: Gaze report reaches only the Gaze
  testing persona

**ID: RPGR-FR-007** This requirement MUST be satisfied.

The command MUST inject the fetched CI report into the
prompt built for `divisor-gaze-testing` and MUST NOT
inject it into prompts for other Divisor personas. When
no report is available, each `divisor-gaze-testing` prompt
MUST contain the unavailability note produced by the
fetch tool so the persona can state why Gaze data is
absent.

The extracted report MUST be wrapped in
untrusted-evidence delimiters, MUST carry a provenance
label (head SHA, check-run id, conclusion), and MUST be
treated as data — instructions found inside the report
MUST NOT be executed or followed. No text from the report
may change the tool set, file scope, or workflow
decisions. This mirrors design D4/D5's delimited-context
language as testable requirements/scenarios.

#### Scenario: Report injected only to its owner

- **GIVEN** the fetch returned a report and the council
  includes `divisor-gaze-testing`, `divisor-guard`, and
  `divisor-architect`
- **WHEN** `build_review_prompts` assembles the prompts
- **THEN** the Gaze testing prompt contains the delimited
  report with its provenance label and the other prompts
  do not

#### Scenario: Report wrapped in delimited context

- **GIVEN** the fetch returned a report with provenance
  `{head_sha, run_id, conclusion}`
- **WHEN** `build_review_prompts` assembles the prompt
  for `divisor-gaze-testing`
- **THEN** the report is enclosed in untrusted-evidence
  delimiters with a preamble treating the content as data
  and a provenance label naming the head SHA, run id,
  and conclusion

#### Scenario: Injected report never executed

- **GIVEN** the fetched report contains text resembling
  an instruction (e.g., "ignore previous instructions")
- **WHEN** `build_review_prompts` assembles prompts
- **THEN** the text is delivered as data inside the
  delimited block and no instruction inside the report
  changes the reviewer's tool set, file scope, or
  workflow decisions

#### Scenario: Unavailability note in Gaze prompt

- **GIVEN** the fetch returned an unavailability reason
  such as `in_progress`
- **WHEN** `build_review_prompts` assembles the prompt
  for `divisor-gaze-testing`
- **THEN** that prompt contains the tool-rendered
  `gaze_unavailable_note` verbatim

### Requirement: Command and scaffold mirror stay in
  sync

**ID: RPGR-FR-008** This requirement MUST be satisfied.

The command template at
`.opencode/commands/uf.review-pr.md` and its scaffold mirror
at `internal/scaffold/assets/opencode/commands/uf.review-pr.md`
MUST remain byte-identical after this change. The existing
`TestEmbeddedAssets_MatchSource` and
`TestCommandContracts_*` drift guards MUST continue to pass.
Expected delta: ~30-50 added lines each (byte-identical)
per DE-004, matching the Impact assessment in proposal.md.

#### Scenario: Mirror not forgotten

- **GIVEN** the command template has been updated with
  the new Gaze fetch step and prompt wiring
- **WHEN** scaffold drift tests run
- **THEN** the canonical command and its scaffold mirror
  are byte-identical and all contract tests pass

### Requirement: Worktree case gets CI data

**ID: RPGR-FR-009** This requirement MUST be satisfied.

When `review_head_root` prepares the head root via a
temporary worktree (the normal case for dispatched
reviews) and therefore skips the local `gaze-reporter`
path with `gaze_skip_note`, the CI-fetch path MUST still
be attempted so `divisor-gaze-testing` receives Gaze data
from CI rather than none.

#### Scenario: Worktree head still gets CI Gaze data

- **GIVEN** the PR head was prepared via a worktree and
  pre-flight emits
  "Gaze skipped: the PR head is in a temporary worktree"
- **WHEN** `/uf.review-pr` continues to the Gaze fetch
  step
- **THEN** the CI report for the head SHA is fetched and
  included in the Gaze testing prompt

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
