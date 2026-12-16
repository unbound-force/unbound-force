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

## 1. Command changes — uf.review-pr

- [x] 1.1 Add thread-resolution to the light-check
  path (Section 3.12): for each prior finding
  judged resolved or rebuttal accepted, resolve
  its thread via the thread-resolution path that
  `post_feedback_replies` already owns; human
  threads require the author's explicit opt-in and
  are not auto-resolved. Files:
  `.opencode/commands/uf.review-pr.md`.

- [x] 1.2 Add the same resolution to the full
  council re-review path: when the council judges
  a prior finding fixed or a rebuttal accepted,
  resolve that finding's thread; OPEN findings
  leave their threads open. File:
  `.opencode/commands/uf.review-pr.md`.

- [x] 1.3 Add handling for already-resolved or
  deleted threads (no-op on 404/422) and surface
  any other resolution failure as a warning that
  does not change the verdict. File:
  `.opencode/commands/uf.review-pr.md`.

- [x] 1.4 Extend the final summary to report the
  global unresolved-thread count (every unresolved
  thread on the PR, not just the current round's)
  sourced from the same thread-state the ingest
  already reads. File:
  `.opencode/commands/uf.review-pr.md`.

- [x] 1.5 Mirror 1.1-1.4 in the scaffold asset:
  `internal/scaffold/assets/opencode/commands/`
  `uf.review-pr.md` — byte-identical to the
  command file (scaffold drift sync rule).

## 2. Command changes — uf.address-feedback

- [x] 2.1 Add backstop presentation for Reject and
  Ask threads whose author reply is already posted
  and that have a later Approved review from the
  same reviewer: surface as "reviewer approved
  after the rebuttal" with login, timestamp, and
  link, and offer for resolution. Different-
  reviewer approvals are not surfaced. File:
  `.opencode/commands/uf.address-feedback.md`.

- [x] 2.2 Wire the offered resolution through the
  existing `post_feedback_replies` thread-
  resolution path (`resolve_threads` on the
  confirmed item), reusing the reply-posting
  confirmation gate; a new confirmation gate is
  needed for the backstop offer itself. File:
  `.opencode/commands/uf.address-feedback.md`.

- [x] 2.3 Extend the final summary to report the
  global unresolved-thread count, same source as
  1.4, so an orphaned thread is visible even when
  the current round handled no items. File:
  `.opencode/commands/uf.address-feedback.md`.

- [x] 2.4 Mirror 2.1-2.3 in the scaffold asset:
  `internal/scaffold/assets/opencode/commands/`
  `uf.address-feedback.md` — byte-identical.

## 3. Deterministic extraction and shared behavior

- [x] 3.1 Route deterministic fetches (thread-state
  read, thread count, resolve-thread-by-ID,
  404/422 no-op handling, same-reviewer approval
  filtering) to an executable tool with tests or
  reuse the existing `post_feedback_replies`
  resolver path, per constitution principle VI.
  Primary files:
  `.opencode/commands/uf.review-pr.md`,
  `.opencode/commands/uf.address-feedback.md`;
  the extracted helper lives at
  `.opencode/lib/review-threads.ts` (single
  TS runtime path) and is shared by both light-check and
  council paths (DRY).

- [x] 3.2 Add seam-verification for the prose-to-
  tool migration (DE-007): verify registration
  surface, documented output shape, and write→read
  round-trips for thread-resolution. Files:
  `.opencode/commands/uf.review-pr.md`,
  `.opencode/commands/uf.address-feedback.md`
  (or the new helper from 3.1) plus its tests.

## 4. Verification

- [x] 4.1 Replay the get-out#140 sequence as an
  end-to-end scenario: council raises finding,
  author triages Reject, re-review approves —
  assert no unresolved thread remains and merge-bot
  eligibility is unblocked (RTH-FR-001 happy
  path).

- [x] 4.2 Negative path: a rebuttal the re-review
  does not accept keeps its thread open and the
  review is not Approved (RTH-FR-001).

- [x] 4.3 Address-feedback backstop path: a Reject
  thread with author's reply, followed by same-
  reviewer approval, is surfaced and, on
  confirmation, resolved; different-reviewer
  approval is not surfaced (RTH-FR-002).

- [x] 4.4 Global count path: orphaned thread
  outside the current round is visible in both
  command summaries (RTH-FR-003).

- [x] 4.5 Human-thread guard: neither command
  auto-resolves a human-opened thread without the
  author's explicit consent (RTH-FR-004).

- [x] 4.6 Run scaffold drift contract tests to
  confirm the two command files and their scaffold
  mirrors remain byte-identical where required.

- [x] 4.7 Run `openspec validate`
  `resolve-rejected-review-threads --strict` and
  any existing review-loop contract tests; fix
  until green.

- [x] 4.8 Verify constitution alignment: confirm
  Autonomous Collaboration, Composability First,
  Observable Quality, Testability, Security by
  Default, and Deterministic Execution remain
  PASS per `proposal.md`.

- [x] 4.9 Update user-facing docs for the new
  thread-resolution and global count behavior:
  `AGENTS.md` PR Review Commands and
  `.opencode/commands/uf.review-pr.md` /
  `uf.address-feedback.md` help text. Files:
  `AGENTS.md`, `docs/` if applicable.

## 5. Test authoring

- [x] 5.1 Add `.opencode/test/review-threads.test.ts`
  vitest suite covering the lib's pure helpers, the gh
  orchestration with injected fake executors, and the
  tool handlers (`resolve_accepted_review_threads`,
  `find_backstop_candidates`).

- [x] 5.2 Add per-tool registration locks for the
  review-thread tools (`resolve_accepted_review_threads`,
  `fetch_unresolved_thread_count`, `resolve_review_thread`,
  `find_backstop_candidates`) in
  `.opencode/test/registration-surface.test.ts`.
