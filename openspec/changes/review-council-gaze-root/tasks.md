<!-- P markers: valid only when all three hold:
     touches different files from other P tasks in the
     group, depends on no prior task in the group, and
     can execute without ordering constraints. -->

## 1. Command Phase 1b — worktree Gaze via analysis-root

- [x] 1.1 Update `.opencode/commands/`
  `uf.review-council.md` Phase 1b: replace the
  unconditional `gaze_skip_note` skip with the
  forward-or-fallback flow. On `method:
  worktree`, probe the installed
  `gaze-reporter.md` for `--analysis-root`
  support (presence of the string in its
  "Analysis Root" section); if supported, invoke
  gaze-reporter via Task with prompt
  `--analysis-root <root> full` where `<root>`
  is the prepare `root`; otherwise emit the
  `gaze_skip_note` verbatim (DE-003) and skip.
  Keep the checkout/local path as `full` with no
  root. Refs RCGR-FR-001, RCGR-FR-002, RCGR-
  FR-003; design D1, D2, D3.

- [x] 1.2 Sync the scaffold mirror
  `internal/scaffold/assets/opencode/commands/`
  `uf.review-council.md` to be byte-identical to
  the canonical command edited in 1.1. No other
  scaffold asset is touched. Refs RCGR-FR-004;
  design D5.

## 2. Verification — command and plugin tests

- [x] 2.1 Update command contract tests for the
  new Phase 1b branches: assert that the
  Task prompt on `method: worktree` with a
  supporting reporter includes
  `--analysis-root <root>` and that the fallback
  path emits `gaze_skip_note` verbatim; assert
  that `method: checkout` still uses `full` with
  no root. Keep `TestCommandContracts_*` and
  `TestEmbeddedAssets_MatchSource` passing. Refs
  RCGR-FR-001, RCGR-FR-002, RCGR-FR-004,
  RCGR-FR-005; covers `TestEmbeddedAssets` byte
  parity for the file pair in 1.1/1.2.

- [x] 2.2 Run `make plugin-test` and verify the
  94 percent statement coverage floor still
  passes; fix any coverage regression introduced
  by Phase 1b test additions. Refs RCGR-FR-005.

- [x] 2.3 Run `make check` (lint, test, build,
  coverage gate, plugin tests) locally and
  confirm no regressions. This is the CI parity
  gate before marking the change ready.

## 3. Documentation and change hygiene

- [x] 3.1 Verify `openspec/changes/`
  `review-pr-ci-gaze-report/` was not modified
  by this change (scope guardrail from
  proposal.md Impact). A stray edit fails the
  check.

- [x] 3.2 File the repo's mandatory
  documentation issue for the user-facing change
  (AGENTS.md Documentation gate) and assess
  `CHANGELOG.md` / `AGENTS.md` updates for the
  restored worktree Gaze coverage. Record the
  issue link or N/A justification in the PR
  description area (not as a file artifact).

- [x] 3.3 Verify constitution alignment for the
  four principles assessed PASS in proposal.md
  (Autonomous Collaboration, Composability
  First, Observable Quality, Testability plus
  Security by Default and Deterministic
  Execution) — confirm each has a testable
  acceptance path in the tasks above.
