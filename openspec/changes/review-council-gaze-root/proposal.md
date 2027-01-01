## Why

`/uf.review-council` Phase 1b currently skips the
local Gaze report whenever `review_head_root`
prepares the PR head in a temporary worktree
(method `worktree`). That was unavoidable: the
old `gaze-reporter` had no way to analyze a tree
other than its own checkout, so scoring the
agent's checkout would have blamed the wrong
code.

The blocker is now resolved:

- Gaze issue #378 ("gaze-reporter: accept an
  analysis-root argument") closed COMPLETED
  2026-12-24.
- Gaze v2.10.0 (released 2026-12-26) added
  `--analysis-root` to the report/crap/quality
  subcommands, with config and baseline resolved
  from the invocation directory.
- PR #1760 (merged) re-scaffolded this repo's
  `.opencode/agents/gaze-reporter.md` (it now
  parses `--analysis-root <path>` from its prompt
  and forwards it to the gaze binary) and
  `.opencode/commands/gaze.md`
  (`/gaze [--analysis-root <path>]`).

Without this follow-up, every dispatched council
review — the normal PR path — still loses the
quality signal that Gaze exists to provide (CRAP,
contract coverage, fix strategies, effect tiers),
even though the analysis is now possible. Part 1
of issue #1722 (`/uf.review-pr` CI report via
`fetch_gaze_ci_report`) is already merged as
PR #1728 (f914739a, branch
`opsx/review-pr-ci-gaze-report`) and is not in
scope here. Refs #1722 Part 2.

## What Changes

- In `/uf.review-council` Phase 1b, when
  `review_head_root` returns `method: worktree`,
  invoke the installed `gaze-reporter` agent with
  the prepared root (`--analysis-root <root>`) so
  the report covers the PR head in the worktree,
  not the agent's checkout.
- Keep a fallback: when the installed
  `gaze-reporter` does not advertise support for
  the root argument (older scaffolded installs),
  keep the existing skip note so older scaffolds
  do not score the wrong code.
- Update the Phase 1b prose that currently says
  "skip whenever `gaze_skip_note` is present" to
  the new conditional (attempt with root, fall
  back to the skip note on unsupported reporter).
- Sync scaffold mirrors for any changed
  `.opencode/commands/` files and keep the
  existing drift and contract tests passing.

This change does not modify the `review_head_root`
tool's worktree path or its
`REVIEW_HEAD_GAZE_SKIP_NOTE` constant — it changes
how the command *consumes* the prepare result.

## Capabilities

### New Capabilities

- None. This is a behavioral fix within an
  existing capability.

### Modified Capabilities

- `review-council-gaze-root`: Phase 1b of
  `/uf.review-council` now produces a Gaze report
  for PR heads that live in a worktree by passing
  the prepared root to `gaze-reporter`. The
  previous unconditional skip on
  `gaze_skip_note` becomes a fallback for
  reporters that do not support `--analysis-root`.

### Removed Capabilities

- None.

## Impact

- **Files modified**:
  - `.opencode/commands/uf.review-council.md` —
    Phase 1b prose (~lines 724-758): replace the
    unconditional worktree skip with the
    forward-with-root-or-fallback flow; update
    the Task-tool prompt from `"full"` to
    `"--analysis-root <root> full"` on the
    worktree path. Expected delta is small
    (roughly 15-25 added lines and a few reworded
    lines).
  - `internal/scaffold/assets/opencode/commands/`
    `uf.review-council.md` — byte-identical mirror
    of the above (DE-004; same delta as the
    canonical copy).
  - `.opencode/plugins/uf-workflow/index.ts` —
    no change to `review_head_root` output shape
    is required; the `gaze_skip_note` field stays
    and is consumed differently. If the command
    needs a capability probe for the reporter,
    that probe lives in command prose or a small
    helper, not as a shape change.
  - `.opencode/test/` — contract tests updated
    for the new Phase 1b prompt shape and the
    fallback branch.
- **No breaking changes**: worktree reviews gain
  Gaze data they previously skipped; checkout and
  local reviews are unchanged; older reporters
  keep the current safe skip.
- **No new dependencies**: uses the already
  installed `gaze-reporter` and the installed
  `gaze` binary resolved by that agent.
- **Scope guardrail**: Part 1 lives in
  `openspec/changes/review-pr-ci-gaze-report/`
  and MUST NOT be modified by this change.
  Do not redo CI Gaze report fetching.

## Content Coverage Assessment

No blog or tutorial issue is required. This is an
incremental fix to an existing review command that
restores Gaze data already available through the
new `--analysis-root` path. It does not introduce
a new user-facing feature that warrants a blog
post or tutorial. Reviewers do not need to
re-triage this.

## Documentation Impact Assessment

This is a user-facing change to `/uf.review-council`
review output: worktree PR reviews now include a
Gaze report where they previously noted a skip.
Before PR merge the author MUST:

- Assess whether `CHANGELOG.md` needs an entry
  for the restored Gaze coverage on worktree
  heads.
- Assess whether `AGENTS.md` or
  `docs/` review documentation needs updating to
  reflect that worktree heads are no longer a
  Gaze exclusion.
- File the repo's mandatory documentation issue
  for user-facing changes (per AGENTS.md
  Documentation gate) — tracked as a tasks.md
  item.

## Constitution Alignment

Assessed against the Unbound Force org
constitution v1.4.0.

### I. Autonomous Collaboration

**Assessment**: PASS

The change keeps heroes loosely coupled through
artifacts: `review_head_root` produces the root
and method; Phase 1b consumes them to decide how
to invoke `gaze-reporter`. No synchronous coupling
between heroes is added. `gaze-reporter` remains
consumable independently via `/gaze
--analysis-root <path>`.

### II. Composability First

**Assessment**: PASS

Gaze stays an enhancement, not a prerequisite.
A council review still runs when `gaze` is absent,
the reporter is absent, or the reporter is too old
to support `--analysis-root` — it falls back to the
skip note and continues. Standalone operation of
each hero is preserved.

### III. Observable Quality

**Assessment**: PASS

Reviews become more observable: worktree heads now
produce the same machine-parseable Gaze report as
checkout heads, with the same provenance (head SHA,
method). The fallback path keeps the report honest
— it states the skip and why, rather than scoring
the wrong tree.

### IV. Testability

**Assessment**: PASS

The new Phase 1b branch (worktree with root
forwarded vs. fallback) is deterministic and MUST
ship with tests. The prompt shape passed to the
Task tool is the observable contract: tests assert
that the worktree path includes
`--analysis-root <root>` and that the fallback
keeps the skip note. No external services are
required in tests (mocked `which gaze` and agent
prompt).

### V. Security by Default

**Assessment**: PASS

The forwarded root is a path produced by the
trusted `review_head_root` tool (the worktree
directory), not user input. No shell
interpolation is added — the Task tool prompt is
an argument array entry. The log/report path is
unchanged from today's `gaze-reporter` handling;
no new supply-chain surface is added.

### VI. Deterministic Execution

**Assessment**: PASS

Phase 1b's procedure (check method, probe reporter
capability, forward root or emit skip note) is
mechanical and belongs in the command's structured
steps that map to a deterministic tool path. Any
new extraction follows DE-001 (tool with tests) and
DE-003 (tool-rendered prescribed output) where a
prescribed line is needed. The command prose
invokes the mechanism; it does not re-derive it.
