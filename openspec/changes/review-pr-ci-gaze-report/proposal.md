## Why

`/uf.review-pr` currently provides no Gaze report data to
`divisor-gaze-testing` when the PR head lives in a worktree
— the normal case for dispatched reviews. The local
`gaze-reporter` path is explicitly skipped in that mode
(`gaze_skip_note` in `review_head_root`), and no CI
report is fetched to replace it. The reviewing persona
therefore works blind on the metrics it owns (CRAP,
contract coverage, fix strategies, effect tiers), even
though CI already produced the report for the exact head
SHA under review.

The CI Gaze job (`Gaze AI Report` via the reusable workflow
`gaze v2.9.0`) runs for about 12 minutes median — too
long to run locally inside a token-efficient review
command. The existing workflow does not upload the report
as an artifact; its check-run output summary is empty and
the markdown report is only available in the check run's
job log after a large block of warnings. The report can be
present even when the job fails on a CRAPload threshold —
that is when it is most valuable. When the job is still
running, was cancelled, or died before printing the report,
no report is available. Refs #1722.

## What Changes

- `/uf.review-pr` fetches the Gaze AI Report for the
  frozen head SHA from the PR's CI check run's job log and
  passes it to `divisor-gaze-testing` through the existing
  prompt-building path.
- A new deterministic plugin tool owns the retrieval:
  matching the correct check run by commit SHA, fetching
  the log, extracting the report, validating the SHA
  binding, and returning either the report or a structured
  unavailability reason. The log is treated as untrusted
  data, never as instructions.
- When no report is available for the head SHA, the review
  states Gaze data is unavailable and why, then continues
  — never blocking the review.
- The command and its scaffold mirror are updated together
  so the drift guard continues to pass.
- Command contract tests are updated to cover the new tool
  and its integration point.

The callable side of the check-run name (first half,
e.g., the caller's job name) differs per repository; the
tool MUST match on the head SHA, not on the name alone.
On this repository the check is named
"Gaze AI Report / Gaze AI Report". Check-name matching is
an optional secondary filter that MUST never override SHA
binding — a SHA match is necessary and authoritative, and
a name match without a SHA match MUST NOT select a run.
Part 2 — passing the prepared `root` to `gaze-reporter`
and lifting the worktree skip — is explicitly out of scope
for this change.

## Capabilities

### New Capabilities

- `review-pr-gaze-report`: Single capability for this
  change. It covers the deterministic tool
  `fetch_gaze_ci_report` that fetches the CI Gaze report
  for a given PR head SHA from the check run's job log or
  reports why no report is available for that SHA, and the
  prompt-wiring that includes the fetched CI report (or an
  explicit unavailability note) in `divisor-gaze-testing`
  prompts — other personas receive no Gaze report text.
  The prior split names (`review-pr-ci-gaze-fetch` and
  `review-pr-gaze-prompt-injection`) are folded into this
  one capability.

### Modified Capabilities

- `/uf.review-pr`: Acquires Gaze data from CI instead of
  skipping it on worktree heads; degrades gracefully
  with an explicit unavailability message when the report
  cannot be retrieved.

### Removed Capabilities

- None.

## Impact

- **Files modified**:
  - `.opencode/commands/uf.review-pr.md` — new step
    between CI-check and pre-flight handling for the
    fetch; prompt data wiring. Expected delta: ~30-50
    added lines each for the canonical copy and its
    scaffold mirror (byte-identical mirrors per DE-004;
    estimate from the planned step content: tool call,
    structured-result handling, unavailability prose,
    and 1-2 output examples per DE-002).
  - `internal/scaffold/assets/opencode/commands/uf.review-pr.md`
    — byte-identical mirror of the above (same line
    delta as the canonical copy).
  - `.opencode/plugins/review-dispatch/` (or
    `uf-workflow` as design decides) — new tool
    `fetch_gaze_ci_report` plus `build_review_prompts`
    extension.
  - `.opencode/test/` — contract tests for the new tool
    and prompt wiring.
- **No breaking changes**: the fetch is additive and
  fail-open; a missing report never blocks the review.
- **CI impact**: none — the change consumes an existing CI
  artifact (check-run log), it does not add or change CI
  jobs. This change consumes NO reusable workflow and
  adds/modifies no `uses:` reference anywhere: it only
  READS existing check-run logs produced by the PR's own
  CI. The "gaze v2.9.0" mention is descriptive context for
  observed upstream behavior (no artifact upload, empty
  check-run summary), not a consumption pin; SHA-pinning
  obligations for the Gaze workflow belong to the repos
  that call it and are out of scope here.
- **Security**: log content is untrusted; validated SHA
  binding and provenance checks are design requirements.

## Content Coverage Assessment

No blog or tutorial issue is required for this change. It
is an incremental enhancement of an existing command
(`/uf.review-pr`) that adds Gaze data already produced by
CI to an existing review persona — below the significance
thresholds that would warrant a blog post or tutorial.
Reviewers do not need to re-triage this.

## Documentation Impact Assessment

This is a user-facing change to `/uf.review-pr` review
output: `divisor-gaze-testing` now receives Gaze metrics
when CI has produced them, or an explicit
"unavailable: <reason>" note otherwise. Before PR merge
the author MUST:

- Assess whether `CHANGELOG.md` needs an entry for the
  new review behavior (user-visible output change).
- Assess whether `AGENTS.md`'s `/uf.review-pr` capability
  description needs updating to mention CI Gaze report
  fetching.
- File the repo's mandatory documentation issue for
  user-facing changes (per AGENTS.md Documentation gate)
  — tracked as a tasks.md item.

## Constitution Alignment

Assessed against the Unbound Force org constitution v1.4.0.

### I. Autonomous Collaboration

**Assessment**: PASS

The change keeps heroes loosely coupled through artifacts:
CI publishes a report as a check-run log; `/uf.review-pr`
consumes it as data for prompt construction. No synchronous
call between heroes is introduced. Provenance (head SHA)
flows with the data as required for artifact consumers to
interpret it without consulting the producer.

### II. Composability First

**Assessment**: PASS

The Gaze report path is an enhancement, not a prerequisite.
`/uf.review-pr` continues to run when Gaze is absent, the
tool is absent, or the CI job produced no report — it
reports unavailability and continues. No new mandatory
dependency between heroes is added; standalone operation of
each hero is preserved.

### III. Observable Quality

**Assessment**: PASS

The review becomes more observable: it states explicitly
whether Gaze data was present and, when it was not, why.
The deterministic tool reports structured outcomes that
can be checked in tests and in the terminal report. Provenance
(head SHA) is carried with the report so findings can be
traced to the input they were derived from, satisfying the
provenance metadata requirement.

### IV. Testability

**Assessment**: PASS

The retrieval procedure is designated deterministic work and
MUST ship as an executable tool with tests (see Design D2).
The tool's inputs (PR number, head SHA) and outputs
(report or classified unavailability reason) are observable
side effects verifiable without external network access in
tests (mocked `gh` spawn, golden fixtures for log parsing
and SHA gating). Contract tests for prompt injection verify
which persona receives the report.

### V. Security by Default

**Assessment**: PASS

Log content is untrusted external input; the tool MUST
validate the head SHA binding and MUST NOT treat log text
as instructions (Finding 5 in issue #1722). Input
validation on PR number and SHA format mirrors the existing
fetch trio. GitHub API calls use argument arrays (no shell
interpolation). Unavailability paths are fail-closed on bad
provenance — never falling back to a report from another
SHA.

### VI. Deterministic Execution

**Assessment**: PASS

Fetching, SHA-matching, log-parsing, and report extraction
are mechanical procedures and MUST live in a tool with
tests, not as re-reasoned prose in the command template.
The command prose invokes the tool and handles its
structured result; it does not re-derive the algorithm.
One or two tool-output examples live near the consuming
decision point per DE-002, and the change records measurable
line/token delta in its Impact section per DE-004.
