## Context

`/uf.review-pr` runs local pre-flight gates against a frozen
head SHA via `review_head_root`. When the head is not the
current checkout it is materialized as a detached worktree
under `.uf/review-head/`; the pre-flight provenance line
records that method. In that mode the existing
`gaze-reporter` path is intentionally skipped
(`gaze_skip_note`): the reporter has no `root` argument to
point at the worktree and the command does not run Gaze
locally. For dispatched reviews this is the common case, so
`divisor-gaze-testing` currently reviews without the metrics
it is specialized to use.

CI already produces those metrics. The reusable workflow
`gaze v2.9.0` (`Reusable Gaze AI Report`) runs `gaze report
--ai=opencode`, enforces `max-crapload` /
`max-gaze-crapload` / `min-contract-coverage`, and appends
the markdown report to the GitHub Step Summary. On this
repo the caller job is registered as
"Gaze AI Report / Gaze AI Report" — first half is the
caller's job name and varies per repository — while its
output summary is empty and it uploads no artifact. The
markdown is only available as text in the check run's job
log after a lengthy warning preamble. It is present even
when the job fails on CRAPload threshold, and absent when
the job is still running, cancelled, or died early.

This change consumes NO reusable workflow and adds/modifies
no `uses:` reference anywhere: it only READS existing
check-run logs produced by the PR's own CI. The
"gaze v2.9.0" mention above is descriptive context for
observed upstream behavior (no artifact upload, empty
check-run summary), not a consumption pin; SHA-pinning
obligations for the Gaze workflow belong to the repos that
call it and are out of scope here. No implementer should
add a tag-addressed `uses:` reference as part of this
change.

The sibling contract for the report format lives in
`gaze/docs/protocol.md` (declared in
`.uf/sibling-repos.yaml`). The extraction anchor is pinned
there: the report's start marker as defined by that
contract is the extraction boundary (see D7). The
review-dispatch plugin (`.opencode/plugins/review-dispatch/`)
already owns the PR metadata, diff-capture, and
prompt-building tools; its TypeScript tests live under
`.opencode/test/`.

Constitution alignment for this design is as assessed in
`proposal.md`: Autonomous Collaboration PASS (artifact
consumption with provenance), Composability First PASS
(additive, fail-open), Observable Quality PASS (explicit
available/unavailable state with reason), Testability PASS
(deterministic tool with mocked gh), Security by Default
PASS (untrusted log, SHA-gated), Deterministic Execution
PASS (tool-owned procedure).

## Goals / Non-Goals

### Goals

- Give `divisor-gaze-testing` the CI report for the frozen
  head SHA on every `/uf.review-pr` run where CI has
  produced one, including threshold-failure runs.
- State clearly when Gaze data is unavailable and why, then
  continue — never block the review on Gaze.
- Never use a report from any other SHA.
- Treat the CI log as untrusted data, never as
  instructions, with provenance checks that mirror the
  command's existing handling of untrusted PR bodies and
  sibling evidence.
- Keep the change token-efficient: do not run Gaze locally
  in this command; the CI run's ~12 minute median is an
  explicit non-goal to replicate.

### Non-Goals

- Part 2 is out of scope for this change and MUST NOT be
  implemented here: passing the prepared `root` to
  `gaze-reporter` and lifting the worktree skip on
  `method: "worktree"`. That work is blocked on an upstream
  gaze release and is tracked separately as Part 2.
- Changing the reusable workflow, its thresholds, or its
  artifact/upload behavior.
- Running Gaze locally inside `/uf.review-pr`.

## Decisions

### D1: Fetch via a new deterministic plugin tool

**Decision**: Add one tool, `fetch_gaze_ci_report`, in
`review-dispatch` beside `fetch_pr_review_context` and
`fetch_failed_run_logs`. It owns check-run selection, log
retrieval, report extraction, SHA validation, and the
structured available/unavailable result. The name
`fetch_gaze_ci_report` is locked everywhere — spec,
design, and tasks use no alternative.

**Rationale**: The sequence is fixed procedure with a
deterministic outcome for a given repo state — check-run
listing, SHA-matching, log fetch, text extraction — and
therefore belongs in a tool with tests, not as prose the
agent re-reasons (Constitution VI: Deterministic
Execution). The existing fetch trio already establishes the
pattern: `gh` spawn via argument array, input validation,
structured JSON output, and mockable dependencies for tests.
`dispatch_review_runs` and `build_review_prompts` already
form the ingestion boundary for untrusted sibling evidence
with delimited provenance; the Gaze log enters through the
same boundary.

**Alternatives considered**: (a) inline the fetch as
`gh api` prose in `uf.review-pr.md` — rejected: same
re-reasoning cost and no testable contract; (b) reuse
`fetch_failed_run_logs` — rejected: different endpoint
(check runs vs. run logs), different selection key (SHA vs.
run id), and different extraction logic.

### D2: Selection key is head SHA, not check name alone

**Decision**: The tool lists check runs for the PR's head
commit and selects the run whose `head_sha` equals the
frozen head SHA from Step 2. The human-readable check name
is only a secondary filter (contains "Gaze" when ambiguous).
A report from any other SHA is never used; without a
SHA-matching run the tool reports unavailability.

SHA normalization: the input head SHA is validated as
40-char hex (case-insensitive) and normalized to lowercase
before any comparison. Check-run SHAs from the API are
likewise normalized to lowercase. This prevents
case-variant mismatches while keeping the canonical form
consistent.

Selection rule when multiple runs share the same SHA:
prefer completed runs (conclusion `success` or `failure`)
over in-progress/cancelled; pick the most recent by
`started_at`; tie-break by the higher check-run id. A
newer completed run (including a CRAPload-threshold failure
carrying a report) wins over an older success.

**Rationale**: The first half of the check name is the
caller's job name and differs per repository, so name-only
matching would be brittle across forks and renames. SHA
binding is the same invariant the command already enforces
for the diff (`base_sha...head_sha`) and for finalization
provenance; reusing it keeps the change consistent and
prevents stale-report use after a force-push or a PR head
move (the existing `HEAD_MOVED` path already handles that
case).

### D3: Source of truth is the job log, including on
  threshold failure

**Decision**: The tool fetches the job log for the
selected check run and extracts the markdown report from
the text that follows the warning preamble. The report is
used even when the check run's conclusion is `failure`.
An empty output summary is not treated as evidence of no
report — the existing empty-summary behavior is expected
for v2.9.0.

The tool persists the fetched job log to a bounded temp
file (mirroring `fetch_failed_run_logs`), extracts the
report from the file, bounds the extracted report (max
bytes with a truncation marker when exceeded), and never
inlines the raw log. Oversized reports are truncated with
a marker so the prompt budget is respected and the review
remains observable about the truncation.

**Rationale**: The workflow does not upload an artifact and
its output summary is empty by design; the log is the only
retrievable rendering of the report. The failure case is
explicitly desired (issue #1722: "that is when it is wanted
most") because a CRAPload regression without a report would
force the reviewer to guess. Consuming the log rather than
waiting for an artifact also keeps the command from blocking
on an upload that does not exist. Bounding via temp file
mirrors the existing `fetch_failed_run_logs` pattern that
already handles large CI logs safely.

### D4: Untrusted log — validate, delimit, never execute

**Decision**: The log is untrusted data. The tool validates
inputs (PR number as positive integer, head SHA as
`^[0-9a-f]{40}$` after lowercasing), validates that the
selected run's head SHA matches the frozen head SHA before
fetching its log, and returns the extracted report inside a
bounded provenance envelope (`head_sha`, `run_id`,
`conclusion`). Prompt construction wraps the report in
delimited context for `divisor-gaze-testing` and labels it
as untrusted, matching the existing sibling-evidence
delimiting. No text from the log may change the tool set,
file scope, or workflow decisions.

The extracted report MUST be wrapped in
untrusted-evidence delimiters and MUST carry a provenance
label (head SHA, check-run id, conclusion). The report MUST
be treated as data — instructions found inside the report
MUST NOT be executed or followed, and no text from the log
may change the tool set, file scope, or workflow
decisions.

**Rationale**: CI logs are third-party-controlled text from
the PR's own run; treating them as instructions would let a
malicious PR alter the review. The existing command already
applies this posture to PR bodies, inline comments, and
sibling evidence. Reusing the same posture keeps the
security model uniform and reviewable.

### D5: Prompt injection is persona-scoped

**Decision**: `build_review_prompts` gains a Gaze report
slot that is populated only for `divisor-gaze-testing`.
Other personas receive no Gaze text. When the fetch reports
unavailability, `build_review_prompts` injects the
structured unavailability note so the persona can state
"Gaze data is unavailable: <reason>" rather than silently
omitting the section.

The unavailable path is tool-rendered per DE-003: the fetch
tool returns a rendered, ready-to-insert line (e.g.,
`gaze_unavailable_note`) derived from the structured reason
enum plus provenance, and the command inserts it verbatim
— mirroring how `review_head_root` returns
`provenance_line`/`gaze_skip_note`. No
agent-reconstructed prose templates for prescribed output.

**Rationale**: Gaze metrics are the testing persona's
rubric; injecting them into every persona would waste
tokens and let non-testing personas opine on metrics
outside their scope. Scoping also makes the contract test
simple: assert presence for one agent name and absence for
all others. Surfacing the unavailability reason (still
running, cancelled, died before print, no matching run)
makes the review more observable and matches the acceptance
criterion that the review say why it could not provide data.
Tool-rendered output prevents drift after context
compression (DE-003).

### D6: Command placement and scaffold parity

**Decision**: The new step in `uf.review-pr.md` sits
between the CI-check section (Step 3/3a) and the pre-flight
section (Step 3.7), gated on having a frozen head SHA.
It calls `fetch_gaze_ci_report`, records the structured
result, and passes the extracted text (or the
tool-rendered unavailability note verbatim) to
`dispatch_review_runs` / `build_review_prompts` as
additional prompt context. After editing the canonical
command, the identical edit is applied to
`internal/scaffold/assets/opencode/commands/uf.review-pr.md`
so the two stay byte-identical.

For availability, the command inserts the tool-rendered
`gaze_unavailable_note` verbatim; for success, it injects
the delimited report with provenance. The unavailable note
is rendered by the tool from the structured reason +
provenance, not reconstructed from prose templates.

**Rationale**: The fetch is conceptually part of "gather
CI-produced evidence" alongside `fetch_pr_review_context`
and `fetch_failed_run_logs`, so it belongs near those
steps rather than interleaved with local gates or council
dispatch. The scaffold-mirror rule is enforced by
`TestEmbeddedAssets_MatchSource` and related contract tests;
covering the mirror in the task list guarantees the gate
passes without a separate rollout change. The command's
`--body-only` and `--result` modes are unaffected — they
govern review posting, not evidence gathering.

Expected delta per DE-004: ~30-50 added lines each for the
canonical command and its scaffold mirror (byte-identical),
estimated from the planned step content (tool invocation,
structured-result handling, verbatim-note insertion, and
1-2 output examples near the consuming decision point).

### D7: Extraction anchor pinned to sibling contract

**Decision**: The extraction boundary is pinned to a
concrete anchor: the gaze sibling repo contract
`docs/protocol.md` (acquired via `acquire_sibling_evidence`,
repo declared in `.uf/sibling-repos.yaml`) defines the
report format's start marker. That marker is pinned as the
extraction anchor — the constant lives in the tool's tests
and a golden-fixture test asserts extraction against a
representative log fixture. If the contract names no single
start marker, the anchor is the first line matching the
protocol's report-heading pattern and the tool's tests carry
that constant plus a fixture.

**Rationale**: The log format (warnings then report) is not
otherwise versioned — pinning to the sibling contract gives
a stable, reviewable anchor rather than an ad-hoc heuristic.
The golden fixture makes the boundary testable and fails
closed if upstream changes the rendering.

## Risks / Trade-offs

### R1: Log size and API rate

CI logs can be large (warnings plus report) and the GitHub
API is rate-limited. Mitigation: the tool persists the log
to a bounded temp file with `0o600` permissions (mirroring
`fetch_failed_run_logs`'s pattern) rather than inlining
unbounded text into the tool output; prompt injection carries
only the extracted markdown report, bounded with a truncation
marker when the extraction exceeds the prompt budget.
Unavailability due to rate limit is reported as a retryable
error and the review continues without Gaze data.

### R2: Log format instability

The preamble/report boundary is pinned to the contract
anchor (D7). Mitigation: the extractor uses that anchor
(identified from the sibling contract at `protocol.md` via
`acquire_sibling_evidence` and from live log samples during
implementation) and the tool's contract tests pin that anchor
with golden fixtures. If upstream changes the rendering, the
contract tests fail closed rather than silently returning
truncated text. Part 2's future structured rendering can
replace this heuristic without changing the tool's external
contract: callers still pass head SHA and receive
report-or-reason.

### R3: CI still running at review time

A review started while the Gaze job is still running
cannot wait 12 minutes without defeating its
token-efficiency purpose. Mitigation: the step is best-
effort and non-blocking — still-running reports as
unavailability with reason `in_progress`, and the terminal
report and prompt note that. A re-run after CI finishes
will then have the report. This matches the existing
handling of pending CI checks in Step 3, which offers
wait-or-proceed rather than blocking indefinitely.

### R4: Out-of-scope bleed

Part 2 (local `gaze-reporter` wiring) is explicitly
excluded; reviewers may be tempted to bundle it.
Mitigation: the proposal, spec, and tasks all name Part 2
as out of scope and the review checklist will reject any
task that touches `review_head_root`'s worktree skip or
`gaze-reporter`'s `root` argument. This keeps the change
reviewable and avoids blocking on an upstream gaze release.
