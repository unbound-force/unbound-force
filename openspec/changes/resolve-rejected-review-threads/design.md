## Context

No step in the current review/feedback loop
resolves a thread that the author rebutted. The
handoff is split:

- `uf.address-feedback` intentionally leaves
  Reject/Ask threads open for the reviewer
  (Section 4.6: only Accept/Modify/File/Reply
  threads are offered for resolution).

- `uf.review-pr` has no step that resolves a
  thread. Its light check records prior findings
  as RESOLVED or OPEN and its council judges
  rebuttals, but both feed only the verdict.

- A later address-feedback round sees the
  Reject reply already posted, treats the item as
  settled, and skips it.

The result is one orphaned thread. It blocks
an external merge bot's direct-merge (which requires no unresolved
threads on a CLEAN Approved PR) and prevents
GitHub auto-merge from arming (nothing pending).

The constitution alignment for this change is
recorded in `proposal.md` (Autonomous
Collaboration, Composability First, Observable
Quality, Testability, Security by Default,
Deterministic Execution).

## Goals / Non-Goals

### Goals

- Close the handoff gap: a thread whose finding
  the reviewer now accepts is resolved by the
  reviewer.
- Give address-feedback a backstop for the same
  gap instead of silent skipping.
- Make the true thread state visible in both
  command summaries.

### Non-Goals

- Changing how findings are classified or how the
  council reaches its verdict.
- Auto-resolving threads opened by human
  reviewers without the author's explicit choice.
- Changing the merge bot or GitHub merge rules.

## Decisions

### D1: Reviewer owns closing its own thread

Only the reviewer that opened the thread resolves
it. The author closing the reviewer's thread
would be the wrong owner (GitHub permission model
treats the thread as the reviewer's). The
reviewer already has write access to its own
thread; no new permission is needed.

Alternatives considered:
- Author resolves after approval — rejected:
  wrong owner, already shown to be forgotten.
- External reconciler — rejected: adds a new
  component for what the reviewer can do inline.

### D2: Two re-review paths, same rule

Both the light check (Section 3.12) and the full
council dispatch resolve threads they now judge
resolved. The rule is identical: a prior finding
judged fixed or a rebuttal judged accepted
resolves its thread. Findings still judged OPEN
stay open. This avoids a mode-dependent gap.

### D3: Address-feedback backstop, not silent skip

A Reject or Ask thread that already has the
author's reply, followed by a later Approved
review from the same reviewer account, is
surfaced as "reviewer approved after the
rebuttal" with the reviewer login, approval
timestamp, and thread link, and offered for
resolution. It is not auto-resolved — the author
still decides, preserving the existing guard that
the reviewer owns the thread but the author owns
the rebuttal.

### D4: Global unresolved-thread count in summary

Both commands report the count of all unresolved
threads on the PR at summary time, not just the
current round's. The count is fetched via the
same thread-state the ingest already reads. An
orphaned thread therefore shows up even when the
current round handled no items.

### D5: Deterministic steps route to tools

Per constitution principle VI, fetching thread
state, resolving a thread by its GraphQL or REST
ID, counting unresolved threads, idempotent error
handling (404/422 no-op on already-resolved or
deleted threads), and same-reviewer approval
filtering (login/timestamp/link) are
deterministic procedures. Where a tool exists for
the operation (for example, the reply-posting
tool that already resolves threads via
`resolve_threads`), reuse it; otherwise extract a
small tool with tests rather than reconstructing
output from prose.

### D6: Non-operator threads require explicit author consent

Neither command auto-resolves a thread authored by
anyone other than the authenticated operator (the
ownership check bounds resolution to the operator's
own threads, and the operator's re-review
acceptance is the author's consent for those).
Reviewer-authored threads are offered for
resolution only when the author explicitly chooses
to resolve.

## Risks / Trade-offs

- **Resolving too eagerly** — Mitigated by scoping
  to threads the reviewing account owns and to
  findings the reviewer explicitly accepted.
  Reviewer-authored threads require the author's
  Offer/Accept gate.

- **API rate or permission failures** — Thread
  resolution of an already-resolved or deleted
  thread is a no-op. Failures are reported as
  warnings and do not change the verdict.

- **Backstop false positive** — A thread whose
  approval came from a different reviewer than the
  one whose finding was rebutted is not surfaced
  by D3 (same-reviewer condition).

- **Summary noise** — The global count may include
  threads outside the reviewer's findings. This is
  intentional: it makes the merge-bot blocker
  visible.

## Coverage Strategy

- Unit: the pure functions in
  `.opencode/lib/review-threads.ts` (ID validation,
  404/422 no-op error classification, ownership-bounded
  consent, approval-after-reply, unresolved counting)
  plus per-tool registration locks
  for the four review-thread tools in
  `.opencode/test/registration-surface.test.ts`.
- Integration: `resolveAcceptedThreads` and the tool
  handlers (`resolve_accepted_review_threads`,
  `find_backstop_candidates`) with injected fake gh
  executors in `.opencode/test/review-threads.test.ts`.
- End-to-end: the manual replays in tasks 4.1-4.9.
- Targets: the plugin suite's 94% statement coverage
  floor holds with the new suite; ownership-bounded
  consent and the parsing paths are branch-covered.
