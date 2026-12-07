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

## 1. Narrow the symlink refusal check

- [x] 1.1 Update `refuseSymlinkedArtifactParents` in
  `.opencode/lib/feedback-replies.ts` to accept a
  symlinked component when its boundary-aware
  canonicalized realpath is inside the repo root or
  the checkout's overlay root (derived from the
  checkout layout, never from the symlink's own
  target), refusing links that escape both roots
  and unresolvable symlinks, using lstat semantics
  (never stat) for component detection, with the
  walk extended through the artifact root directory
  (FTA-FR-004; D1/D2).
- [x] 1.2 Add vitest cases in
  `.opencode/test/feedback-replies.test.ts`: one
  overlay-style `.uf` symlink success case,
  retained outside-roots refusal cases (including a
  symlinked artifact-root directory), and a
  dangling/unresolvable-symlink fail-closed case
  for `write_feedback_triage_artifact` (FTA-FR-004).
- [x] 1.3 Run `make plugin-test` and `make check`
  locally; verify overlay success and refusal tests
  pass and no existing tests regress.

## 2. Scaffold mirror and verification

- [x] 2.1 Sync
  `internal/scaffold/assets/opencode/lib/feedback-replies.ts`
  byte-identical with
  `.opencode/lib/feedback-replies.ts` (FTA-FR-007;
  D3).
- [x] 2.2 Verify `make check` scaffold drift guard
  passes and both copies remain byte-identical.

<!-- scaffolded by uf vdev -->
