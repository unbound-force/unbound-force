<!-- capability: review-thread-handoff
     change: resolve-rejected-review-threads
     requirement ids: RTH-FR-001 to RTH-FR-004 allocated here
     reserved: RTH-FR-005 to RTH-FR-099 for future changes
     promoted: openspec/specs/review-thread-handoff/spec.md
     sibling capabilities: review-council, pre-flight,
       feedback-triage-artifact, dispatch-review-runs -->

## ADDED Requirements

### Requirement: Re-review resolves its own accepted threads

**ID: RTH-FR-001**

When `uf.review-pr` runs a re-review — a light
check (Section 3.12) or a full council dispatch
— it MUST resolve each prior thread that it now
judges resolved. A prior finding is treated as
resolved when the re-review determines the
finding is fixed or accepts the author's
rebuttal.

The command MUST NOT resolve a prior thread it
still judges OPEN. Consent is ownership-bounded:
the command MUST verify the authenticated `gh`
user equals both `thread.author.login` and the
prior review author before resolving, and every
thread it resolves is therefore the operator's
own — the operator's re-review acceptance is the
author's explicit consent. A thread authored by
anyone other than the authenticated operator
(including every human reviewer's) MUST NOT be
resolved by the re-review; it stays open and MAY
be offered only through the `uf.address-feedback`
backstop's interactive confirmation gate. Thread identifiers from external
PR data MUST be allowlist-validated before any
shell or `gh` call: GraphQL node IDs MUST match
`^PRRT_[A-Za-z0-9_-]+$` and REST numeric IDs MUST
match `^[0-9]+$` (the pattern `feedback-reply-tools`
already uses); other values are rejected.
Already-resolved or deleted threads are a no-op
(HTTP 404/422); other resolve failures are
warnings that MUST NOT change the verdict. If the
initial thread-state fetch fails, no thread is
resolved silently and a warning is emitted.

#### Scenario: Rebuttal accepted, thread resolved

- **GIVEN** a prior council finding whose thread
  the author triaged Reject with evidence
- **WHEN** a later re-review by the same
  reviewing account accepts the rebuttal and
  verdicts Approved
- **THEN** the re-review MUST resolve the prior
  thread
- **AND** the resulting PR MUST have no
  unresolved thread from that finding

#### Scenario: Finding still open, thread stays open

- **GIVEN** a prior finding the re-review still
  judges OPEN
- **WHEN** the re-review posts
- **THEN** the prior thread MUST remain unresolved
- **AND** the re-review MUST NOT be Approved

#### Scenario: Get-out replay

- **GIVEN** the jflowers/get-out#140 sequence —
  council raises a finding, the author triages
  Reject, the reviewer re-reviews and accepts the
  rebuttal
- **WHEN** the re-review completes
- **THEN** the PR MUST carry no unresolved
  threads from that finding after the approving
  re-review

### Requirement: Address-feedback backstop for approved rebuttals

**ID: RTH-FR-002**

When `uf.address-feedback` encounters a Reject
or Ask thread with the author's reply posted, and
a later approval from the same reviewer exists
(approval `state == APPROVED`, not `DISMISSED`,
review not dismissed after new commits per
`resolve_review_mode` — PR head is descendant of
review commit OID and
`dismiss_stale_reviews` has not invalidated it —
and `submitted_at` is after the author's reply
`created_at`), the command MUST surface it as
"reviewer approved after the rebuttal" with
reviewer login, timestamp, and link, and offer it
for resolution. It MUST NOT skip the thread
silently and MUST NOT auto-resolve it; resolution
requires the author's explicit confirmation
through the confirmation gate. An approval from a
different reviewer than the thread's author MUST
NOT trigger the backstop. If no later approval
from the same reviewer exists, the settled-skip
behavior remains unchanged.

#### Scenario: Same reviewer approved after rebuttal

- **GIVEN** a Reject thread with the author's
  reply, and a later Approved review from the same
  reviewer that opened the thread
- **WHEN** `uf.address-feedback` ingests feedback
- **THEN** the thread MUST be presented with its
  approval evidence and an offer to resolve
- **AND** it MUST NOT be skipped as settled

#### Scenario: Different reviewer approved

- **GIVEN** the later approval came from a
  different reviewer than the one whose finding
  was rebutted
- **WHEN** ingesting
- **THEN** the command MUST NOT surface the thread
  as approved-after-rebuttal

#### Scenario: No later approval

- **GIVEN** no later Approved review from the
  same reviewer exists
- **WHEN** ingesting
- **THEN** the skip-as-settled behavior MUST
  remain unchanged for that thread

### Requirement: Global unresolved-thread count

**ID: RTH-FR-003**

Both `uf.review-pr` and `uf.address-feedback` MUST
report in their final summary the count of every
unresolved review thread on the PR, not only the
threads of the current round. The count MUST be
fetched from the same thread-state the command's
ingest already reads.

If the thread-state fetch fails (network, 403,
429, pagination truncation), the count MUST be
reported as `unknown` with a warning and MUST NOT
be reported as zero (fail-closed). The verdict
remains unchanged; the warning makes the gap
visible instead of silently unblocking a merge bot.
The count is rendered as a single summary line
`**Unresolved threads (all): N**` (or `unknown`
on fetch failure) in the command's markdown
summary, sourced from the same GraphQL
`reviewThreads` pagination the ingest reads; the
count includes all pages, not just the first.

#### Scenario: Orphaned thread is visible

- **GIVEN** a PR with one orphaned unresolved
  thread outside the current round's items
- **WHEN** either command posts its summary
- **THEN** the summary MUST include the global
  unresolved-thread count and the orphaned thread
  MUST be visible as non-zero

#### Scenario: No unresolved threads

- **GIVEN** a PR whose every review thread is
  resolved
- **WHEN** either command posts its summary
- **THEN** the summary MUST report zero
  unresolved threads

### Requirement: Non-operator threads require explicit author consent

**ID: RTH-FR-004**

Neither `uf.review-pr` nor `uf.address-feedback`
MUST auto-resolve a review thread authored by
anyone other than the authenticated operator.
`uf.review-pr` resolves only threads the operator
authored (the ownership check bounds resolution),
and the operator's re-review acceptance is the
author's explicit consent for them.
`uf.address-feedback` MAY offer a reviewer-authored
thread for resolution only when the author
explicitly chooses to resolve it through the
interactive confirmation gate (the same
`post_feedback_replies` confirmation that gates the
backstop offer). The offer itself does not imply
consent.

#### Scenario: Human thread not auto-resolved

- **GIVEN** a thread opened by a reviewer other
  than the authenticated operator
- **WHEN** a re-review approves or a backstop
  condition is met
- **THEN** the thread MUST stay unresolved until
  the author explicitly chooses to resolve it

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
