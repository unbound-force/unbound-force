<!-- originating_issue: 1399 -->

## Why

A review thread whose finding the author rebutted
(triaged Reject by `uf.address-feedback`) stays
unresolved forever, even after the reviewer
re-reviews, accepts the rebuttal, and approves.
No step in the review/feedback loop ever resolves
it.

That single open thread stalls downstream
automation: an external merge bot merges an approved CLEAN PR
directly only when it has no unresolved threads,
and GitHub refuses to arm auto-merge on a PR
with nothing pending. The PR sits approved and
green but never merges.

The gap was observed on jflowers/get-out#140
(issue #1399):

- Council raised a documentation-gate finding and
  requested changes.
- The author triaged Reject with evidence (the
  website issue already existed) and left the
  thread open — the correct handoff to the
  reviewer.
- The reviewer re-reviewed, accepted the rebuttal,
  and approved. The thread was not touched.
- A later address-feedback round saw the thread's
  reject reply, skipped it as settled, and
  reported no unresolved threads from the current
  round.

The handoff has a missing step: address-feedback
leaves the thread for the reviewer, and the
reviewer never closes it.

## What Changes

1. **`uf.review-pr` resolves its own prior threads
   it now judges resolved.** When a re-review
   (light check or full council) determines that a
   prior finding is fixed or that the author's
   rebuttal is accepted, it resolves that finding's
   thread. The thread belongs to the reviewing
   account, so the reviewer closing it is the
   natural owner. Findings still judged OPEN stay
   open.

2. **Backstop in `uf.address-feedback`.** A Reject
   or Ask thread that already has the author's
   reply, followed by a later Approved review from
   the same reviewer, is surfaced as "reviewer
   approved after the rebuttal" and offered for
   resolution, instead of being skipped silently.

3. **Global unresolved-thread count in the final
   summary of both commands.** The summary counts
   every unresolved thread on the PR, not just the
   current round's, so an orphaned thread is
   visible.

## Capabilities

### New Capabilities

- `review-thread-handoff` — handoff gap closure
  between review and feedback triage (RTH-FR-001
  to RTH-FR-004; this change's delta).

### Modified Capabilities

- None — `review-council` execution now respects
  the `review-thread-handoff` contract for
  thread-resolution and global count, but its
  versioned spec is not modified by this change.

### Removed Capabilities

- None.

## Impact

### Affected systems

- `uf.review-pr` re-review path (light check and
  full council).
- `uf.address-feedback` thread triage and summary.
- Merge-bot / auto-merge eligibility (unblocked when
  no orphaned threads remain).

### Affected files

- `.opencode/commands/uf.review-pr.md`
- `.opencode/commands/uf.address-feedback.md`
- `internal/scaffold/assets/opencode/commands/`
  `uf.review-pr.md` (byte-identical mirror)
- `internal/scaffold/assets/opencode/commands/`
  `uf.address-feedback.md` (byte-identical mirror)
- Capability spec delta under
  `openspec/specs/review-thread-handoff/` (new
  capability; promoted from
  `openspec/changes/resolve-rejected-review-threads/specs/review-thread-handoff/`).

### User impact

- PRs no longer stall approved-and-green with an
  orphaned thread.
- Summary output surfaces the true thread state.

### Documentation impact

- Command help for `uf.review-pr` and
  `uf.address-feedback` (and `AGENTS.md` PR Review
  Commands entry) will note thread-resolution and
  global count behavior. No new docs pages are
  added; existing behavior descriptions are
  updated if they mention summary output.

### Instruction file delta

- Expected change: ~60-90 net new lines across the
  two command files (re-review resolution, backstop
  offer, global count). Scaffold mirrors receive
  the same delta (byte-identical; verified by drift
  contract tests).

### Risk

- Low — thread resolution is scoped to threads
  opened by the reviewing account; human-authored
  threads are not auto-resolved unless the author
  explicitly approves.

## Constitution Alignment

Assessed against the Unbound Force org
constitution v1.4.0.

### I. Autonomous Collaboration

**Assessment**: PASS

This change improves artifact-based handoff
between two heroes (reviewer and feedback triage).
It does not introduce synchronous coupling; each
command still completes its primary function
independently, and the thread state on GitHub
remains the shared artifact.

### II. Composability First

**Assessment**: PASS

No mandatory cross-hero dependency is added.
Each command remains usable alone; the new
resolution is additive — a reviewer closing its
own thread is natural ownership, and the
address-feedback backstop is an offer, not a
requirement for the reviewer to be present.

### III. Observable Quality

**Assessment**: PASS

Thread resolution is observable on GitHub and in
command summaries. The global unresolved-thread
count makes the PR state machine-parseable for
downstream automation (merge bots, auto-merge).

### IV. Testability

**Assessment**: PASS

Thread-resolution decisions are testable through
GitHub API mocks and artifact assertions. The
tasks include a plan for verifying the
get-out#140 replay and the negative case where a
rebuttal is not accepted.

### V. Security by Default

**Assessment**: PASS

The change handles a new external input — thread
identifiers (GraphQL node IDs, REST IDs) from PR
data — that reaches a privilege-sensitive `gh`
call. The spec requires allowlist validation
(`^PRRT_[A-Za-z0-9_-]+$` / `^[0-9]+$`) before any
shell or `gh` interpolation, reusing the
`--body-file` pattern; no new dependencies,
secrets, or privilege expansion are added beyond
that validated path.

### VI. Deterministic Execution

**Assessment**: PASS

Any new deterministic procedures (fetching thread
state, counting unresolved threads, resolving a
thread by ID) will be routed to executable tools
where feasible, preserving the constitution's
preference for tool-rendered output over prose
reconstruction.
