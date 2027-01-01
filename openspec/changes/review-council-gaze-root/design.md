## Context

`/uf.review-council` Phase 1b gates on
`review_head_root` and on Gaze availability.
For PR input, `review_head_root` returns a
prepare result with `method: checkout` (reused
checkout) or `method: worktree` (fresh detached
worktree under `.uf/review-head/`). On the
worktree path it sets
`gaze_skip_note: REVIEW_HEAD_GAZE_SKIP_NOTE`
("Gaze skipped: the PR head is in a temporary
worktree and gaze-reporter has no root
argument"); on the checkout path it is null.

Phase 1b currently respects that note
unconditionally: whenever it is present the
phase is skipped verbatim, because
gaze-reporter had no `--analysis-root` to point
at the worktree. That was correct at the time —
running Gaze from the agent's checkout would
score the wrong tree.

The blocker is gone:

- Gaze issue #378 closed 2026-12-24.
- Gaze v2.10.0 (2026-12-26) added
  `--analysis-root` to report/crap/quality,
  with config/baseline from the invocation dir
  (design doc in gaze-reporter.md "Analysis
  Root" rule 3).
- PR #1760 scaffolded this repo's
  `.opencode/agents/gaze-reporter.md` to parse
  `--analysis-root <path>` and forward it to
  the binary, and `.opencode/commands/gaze.md`
  to `[/--analysis-root <path>]`.

Part 1 of #1722 (`/uf.review-pr` CI fetch) is
already merged as PR #1728 (f914739a) and is
explicitly out of scope — do not redo it. Its
change dir `openspec/changes/`
`review-pr-ci-gaze-report/` still exists and
MUST NOT be touched.

Constitution alignment is as assessed in
`proposal.md`: Autonomous Collaboration PASS,
Composability First PASS, Observable Quality
PASS, Testability PASS, Security by Default
PASS, Deterministic Execution PASS.

## Goals / Non-Goals

### Goals

- Give every PR council review a Gaze report for
  the prepared head, including the normal
  worktree path, by forwarding the prepared root
  to gaze-reporter.
- Preserve safety for older scaffolded installs:
  when the installed reporter does not support
  `--analysis-root`, keep the skip note so the
  wrong tree is never scored.
- Keep the change small and reversible: no new
  tool, no shape change to `ReviewHeadRootData`,
  byte-identical scaffold mirrors.

### Non-Goals

- Re-implementing Part 1 (CI Gaze fetch for
  `/uf.review-pr`) or touching
  `internal/scaffold/assets/` outside the
  review-council mirror.
- Changing `review_head_root` to produce a new
  field or to change its worktree logic.
- Running Gaze locally in a new way beyond the
  existing reporter Task call.

## Decisions

### D1: Forward the prepared root to gaze-reporter on the worktree path

**Decision**: In Phase 1b, when the prepare
result has `method: worktree`, invoke
gaze-reporter with prompt
`--analysis-root <root> full` where `<root>` is
the `root` field from the prepare result. On the
checkout path (or local input) invoke with
`full` as today — no argument.

**Rationale**: The reporter already parses and
forwards `--analysis-root` (PR #1760); the Gaze
binary it drives already honors it (v2.10.0). No
extra plumbing is needed. The prepared `root` is
a trusted path from `review_head_root`, not user
input, so forwarding it does not expand trust
boundary.

**Alternatives considered**: (a) Change
`review_head_root` to clear `gaze_skip_note`
and have Phase 1b always run Gaze — rejected:
the note is still needed for old reporters.
(b) Add a new `gaze_report_with_root` tool —
rejected: the reporter Task is already the Gaze
mechanism; a tool would duplicate it and add
maintenance for no extra safety.

### D2: Probe reporter capability; fall back to the skip note verbatim

**Decision**: Before forwarding, probe whether
the installed `gaze-reporter.md` supports
`--analysis-root`. The probe is a read of
`.opencode/agents/gaze-reporter.md` checking for
the literal `--analysis-root` in the "Analysis
Root" section (the string PR #1760 added). If it
is absent, skip Gaze and emit the
`gaze_skip_note` from the prepare result verbatim
(DE-003: prescribed line rendered by the tool,
consumed verbatim).

The probe is deliberately file-content based,
not version based: versions are not reliably
available in scaffolded installs, but the
scaffolded file content is. The command does not
reconstruct the skip note from prose — it uses
the tool-rendered value.

**Rationale**: Older checkouts scaffolded before
PR #1760 still carry a reporter without the root
argument. Forwarding `--analysis-root` to it
would either be ignored or error; worse, a naive
"always run Gaze on the checkout" fallback would
score the wrong tree. Requirement RCGR-FR-002's
fallback keeps the current safe behavior for
those installs while new installs get coverage.

**Alternatives considered**: (a) Always forward
and rely on Gaze CLI to error — rejected: adds a
failure mode for old reporters that today's skip
avoids. (b) Check `gaze --help` for the flag —
rejected: requires the binary to test a prompt
feature owned by the reporter, not the binary.

### D3: No change to `review_head_root` output shape

**Decision**: Keep `ReviewHeadRootData` as-is:
`gaze_skip_note` stays present on worktree
(null on checkout), `REVIEW_HEAD_GAZE_SKIP_NOTE`
is not removed. Phase 1b changes how it
*consumes* the note — as a fallback, not as an
unconditional skip. The canonical source of the
note string stays in `uf-workflow/index.ts`.

**Rationale**: The field is part of the
contract that tests and the command's contract
tests already assert. Changing it would widen
the change and risk drift between canonical and
mirror files. Keeping it preserves the design's
provenance line (the method is still visible in
the final report) and makes the fallback
explicit.

### D4: Keep the command's existing binary-resolution path

**Decision**: Phase 1b still checks `which gaze`
first; availability of `gaze` gates both the
worktree and checkout paths. The reporter still
owns binary resolution (build from
`<root>/cmd/gaze/main.go` on worktree, then
PATH, then install). The command does not add a
new binary-resolution step.

### D5: Scaffold mirror discipline

**Decision**: Every edit to
`.opencode/commands/uf.review-council.md` is
mirrored byte-identically to
`internal/scaffold/assets/opencode/commands/`
`uf.review-council.md` in the same commit.
`TestEmbeddedAssets_MatchSource` is the guard;
no functional change ships without its mirror.

## Risks / Trade-offs

- **Stale worktree root**: `review_head_root`
  already prunes stale heads and validates the
  head SHA; this change does not add a new
  freshness check. If the worktree were stale,
  both pre-flight gates and Gaze would analyze
  the stale tree — the provenance line makes it
  observable.

- **Untrusted worktree config**: Gaze's design
  intentionally reads `.gaze.yaml` from the
  invocation directory, not the analysis root, so
  a poison config in the head tree cannot steer
  analysis or hide findings. The command does not
  reintroduce config-from-root.

- **Probe fragility**: A future reporter that
  renames the flag string would break the
  content probe. The risk is mitigated because
  the probe is a SHOULD — a missed probe falls
  back to skip (safe) rather than scoring the
  wrong tree; the gap is observable as a missing
  Gaze report rather than silent wrong coverage.

- **Token cost**: One extra file read
  (`gaze-reporter.md`) on the worktree path.
  Negligible compared to the review's agent
  dispatches.
