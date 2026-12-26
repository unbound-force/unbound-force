<!-- capability: review-council
     change: review-council-gaze-root -->
Requirement numbering: this change allocates
RCGR-FR-001..RCGR-FR-005 for the review-council
capability. RCGR-FR-006..RCGR-FR-020 are reserved
for future review-council-gaze-root changes. Sibling
capability requirements live in their own deltas:
review-pr-gaze-report (RPGR-FR-001..009), review-
dispatch (RD-FR-001..036), dispatch-recovery
(DR-FR-001 onward), and fetch-pr-review-context
(FPR-FR-001..017). No archived spec exists for this
FR range; requirement ids MUST stay inside the
allocated range.

## ADDED Requirements

### Requirement: Gaze report for worktree PR heads via analysis-root

**ID: RCGR-FR-001** This requirement MUST be
satisfied.

When `review_head_root` prepares the PR head in a
temporary worktree (method `worktree`), Phase 1b
of `/uf.review-council` MUST invoke the installed
`gaze-reporter` agent with the prepared root so
the report covers the PR head tree, not the
agent's own checkout. The command MUST pass the
root as `--analysis-root <root>` (either
`--analysis-root <path>` or
`--analysis-root=<path>` form as
`gaze-reporter.md` documents) in the prompt sent
to the gaze-reporter Task tool. The Gaze report
MUST reflect the head SHA that `review_head_root`
prepared.

#### Scenario: Worktree head produces a Gaze report for the head

- **GIVEN** `review_head_root` returned
  `method: worktree` with `root:
  .uf/review-head/<id>` and `head_sha: abc...`
- **AND** `gaze` is available and the installed
  `gaze-reporter` supports `--analysis-root`
- **WHEN** Phase 1b runs
- **THEN** the command invokes `gaze-reporter`
  with prompt containing
  `--analysis-root <root> full`
- **AND** the resulting Gaze report covers the
  tree at `<root>` (the PR head), not the
  agent checkout

#### Scenario: Checkout head unchanged

- **GIVEN** `review_head_root` returned
  `method: checkout` (or local input with no
  worktree) and `gaze_skip_note` is null
- **WHEN** Phase 1b runs
- **THEN** the command invokes `gaze-reporter`
  with prompt `full` and no `--analysis-root`
  argument

#### Scenario: Worktree head without gaze installed

- **GIVEN** `review_head_root` returned
  `method: worktree`
- **AND** `which gaze` finds no binary
- **WHEN** Phase 1b runs
- **THEN** the command skips Gaze with the
  informational "Gaze not installed" note and
  proceeds without Gaze data

### Requirement: Fallback for reporters without analysis-root support

**ID: RCGR-FR-002** This requirement MUST be
satisfied.

When the installed `gaze-reporter` does not
support the `--analysis-root` argument (older
scaffolded installs), Phase 1b MUST NOT invoke
it with the root. It MUST instead emit the skip
note so older scaffolds do not score the wrong
code. The skip note MUST be the tool-rendered
`gaze_skip_note` from the `review_head_root`
prepare result:

> Gaze skipped: the PR head is in a temporary
> worktree and gaze-reporter has no root
> argument

The command MUST insert that note verbatim per
DE-003, never reconstructing it from a prose
template.

#### Scenario: Worktree head with old reporter

- **GIVEN** `review_head_root` returned
  `method: worktree` with a `gaze_skip_note`
- **AND** the installed `gaze-reporter` does not
  advertise `--analysis-root` support
- **WHEN** Phase 1b runs
- **THEN** the command skips Gaze and emits the
  `gaze_skip_note` verbatim
- **AND** no Gaze analysis runs on either the
  worktree or the agent checkout

#### Scenario: New reporter with worktree head runs Gaze

- **GIVEN** the same worktree prepare result
- **AND** the installed `gaze-reporter` does
  support `--analysis-root`
- **WHEN** Phase 1b runs
- **THEN** the command does not emit the skip
  note; it runs Gaze with the root argument

### Requirement: Analysis-root forwarding preserves config and baseline

**ID: RCGR-FR-003** This requirement MUST be
satisfied.

When `gaze-reporter` is invoked with
`--analysis-root <root>`, the Gaze binary
invocations it drives MUST use `<root>` as the
analysis root while reading config and baseline
from the invocation directory, as specified by
gaze v2.10.0 `--analysis-root` and documented in
`gaze-reporter.md` section "Analysis Root"
(rule 3: Detect reads `.gaze.yaml` from the
working directory, never from the root). The
command itself MUST NOT reinterpret Gaze config
from the worktree.

#### Scenario: Config isolation with analysis-root

- **GIVEN** a worktree head at `<root>`
  containing an untrusted `.gaze.yaml`
- **WHEN** `gaze-reporter` runs with
  `--analysis-root <root>`
- **THEN** analyzer and language detection use
  `.gaze.yaml` and language markers from the
  invocation directory, not from `<root>`
- **AND** the Gaze binary receives
  `--analysis-root <root>` on every invocation
  it drives

### Requirement: Scaffold mirror stays byte-identical

**ID: RCGR-FR-004** This requirement MUST be
satisfied.

The command template at
`.opencode/commands/uf.review-council.md` and its
scaffold mirror at
`internal/scaffold/assets/opencode/commands/`
`uf.review-council.md` MUST remain byte-identical
after this change. The existing
`TestEmbeddedAssets_MatchSource` and
`TestCommandContracts_*` drift guards MUST
continue to pass. Expected delta is small
(roughly 15-25 added lines plus a few reworded
lines) per the proposal Impact assessment.

#### Scenario: Mirror not forgotten

- **GIVEN** the command template has been
  updated with the worktree Gaze path and the
  fallback branch
- **WHEN** scaffold drift tests run
- **THEN** the canonical command and its
  scaffold mirror are byte-identical and all
  contract tests pass

### Requirement: Command and plugin tests cover the new branches

**ID: RCGR-FR-005** This requirement MUST be
satisfied.

Contract tests and plugin tests MUST cover both
Phase 1b branches introduced by this change:
worktree with `--analysis-root` forwarded, and
worktree with fallback skip. The plugin test
suite MUST maintain its 94 percent statement
coverage floor (`make plugin-test`).

#### Scenario: Worktree Gaze path tested

- **GIVEN** a `review_head_root` result with
  `method: worktree`
- **WHEN** Phase 1b contract tests run
- **THEN** they assert the Task prompt includes
  `--analysis-root <root>` when the reporter
  supports it, and asserts the skip note is
  emitted verbatim when it does not

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
