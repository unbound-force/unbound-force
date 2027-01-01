## Context

`uf init` refreshes Speckit and OpenSpec files by generating
stock files in a temp staging directory, running `/uf.init`
headless via `opencode run` there, checking the result with
`checkStaged` (stock-line preservation + `checkRules`), and
installing the files only when all checks pass. The work lives
in `internal/scaffold/customization_refresh.go:stage` with a
single attempt bounded by `customizationTimeout` (30 min). A
single run is 7-10 min.

The 0.29.0 rollout showed two failure modes that a single
attempt cannot survive: (a) the model inserts customizations
but retypes stock passages and slips (hook line in
`speckit.*.md`, `speckit.implement.md` wording), failing
`checkStockKept` or `checkRules`; (b) the model burns its
reasoning budget and stops with `length` before editing
anything, so `opencode run` succeeds but `checkStaged`
reports a long list of missing rules that hides the cause.
Issue 1741's version-skip fallback and the current `stage`
both lack a second attempt. See proposal.md for the rollout
numbers.

## Goals / Non-Goals

### Goals

- Retry the model run when `checkStaged` fails, dispatching
  on whether edits were made.
- Keep the checks as strict as they are; never weaken a gate
  to make a run pass.
- Preserve the atomic install (repo unchanged on exhaustion)
  and add a clear early-stop diagnostic.
- Answer the design question: is deterministic stock-line
  restoration (without the model) practical? (D2).
- Keep the implementation testable with the existing fake
  OpenCode runner.

### Non-Goals

- Changing the customization rules or the stock-generation
  steps.
- Pinning a model/provider or adding a new config key for
  model choice (the repo's `opencode.json` model copy stays).
- Retrying `opencode run` transport failures (credentials,
  missing binary) — those are fail-fast.
- Porting the retry to non-`stage` call sites (there are none).

## Decisions

### D1: Retry dispatch — edited vs no-edits

**Decision**: After `opencode run` returns success, snapshot
`after` and run `checkStaged(stock, before, after)`. On
failure, classify by whether the model made edits:

- `hasEdits`: any file in `after` differs from `before`
  (ignoring OpenCode's own files filtered by
  `snapshotStaging`). Repair in place: keep the same staging
  directory, surface the `problems` list to the model, run
  `opencode` again there, re-check.
- `noEdits`: `before` equals `after` (no file changed).
  Discard the staging directory and restart from fresh stock
  generation. A problems list cannot help when nothing was
  written.

Rationale: the issue names exactly these two modes and asks
for this split. Reusing the directory for `hasEdits` lets the
model see its own insertions and fix them; restarting for
`noEdits` avoids feeding a misleading checklist to a run that
never started.

Alternatives: always restart or always repair. Always-restart
wastes the model's partial work and reintroduces the same
stock-retyping slip; always-repair is useless when no edits
exist.

Constitution: D1 preserves Autonomous Collaboration (the
dispatch consumes the existing `checkStaged` artifact) and
Testability (classification is a pure comparison of snapshots,
injectable via the fake runner).

### D2: Deterministic stock restoration without the model

**Question** (from issue 1750): "Consider whether restoring
changed stock lines in code, without the model, is practical
for the first case."

**Analysis**: `checkStockKept` reports the first missing stock
line (`stock line is missing or moved: "..."`), and we have
the stock snapshots, so detection is trivial. Restoration is
not.

Stock and customization overlap in the file's body: stock is
ordered non-blank lines (frontmatter exact), customizations
are inserted blocks whose points differ by upstream version
and are chosen by the model via reasoning — there is no fixed
injection manifest. A deterministic restore would need to
re-weave stock lines around model-inserted blocks. Diffing
`stock` vs `got` line-by-line can re-insert a missing line,
but risks:

- re-inserting into the wrong paragraph (the check ignores
  indentation, so position is ambiguous);
- duplicating a line the model already inserted correctly
  elsewhere;
- breaking the model's valid insertions (e.g., a guardrail
  block that happens to contain a stock phrase).

A safe restore would need a structural parse of the file,
which we do not have and which would be a new gate to test.
The rollout failures were not just single-line drops: one run
also omitted a whole guardrail (`opsx-propose.md` proposal
guardrail missing) that no line restore would fix.

**Decision**: Do not add deterministic stock restoration in
this change. Address the first failure mode with model repair
(D1 repair-in-place). Record this analysis in the proposal and
leave deterministic repair as a future option if repair-in-
place proves insufficient. If added later, it would be a
separate change with its own tests for insertion-point
ambiguity.

Trade-off: we forgo a faster path for pure typos, but avoid
introducing a new correctness risk and keep the change
small. Model repair already covers both stock slips and missing
rules in one mechanism.

### D3: Repair mechanism — same staging, problems list

**Decision**: For `hasEdits`, the retry reuses the same
staging directory and passes the failing `problems` strings as
an explicit repair prompt to a second `opencode run`.

Implementation sketch (chosen at task time): append a repair
context file in staging (e.g., `.uf/repair.md` listing the
`problems`) and invoke `opencode run --command uf.init` again
with an added instruction to fix those problems without
rewording stock text. The instruction prefix is:
"The previous run failed these checks: <problems>. Fix only
those, copying blocks word for word, and do not change stock
lines."

The problems payload is bounded so a long failure list cannot
itself induce an early stop: each problem string is truncated
to a per-entry cap and the sidecar lists at most a fixed
number of entries (both named constants), ending with a "+N
more failed checks" marker when the list is cut. The full
list still reaches the operator through the error path, which
keeps the existing `textutil.TruncateOutput` tail. The
sidecar path is built with `filepath.Join` inside the staging
directory — never string concatenation — so the repair
payload cannot escape staging. The sidecar is also excluded
from the staging ignore contract: its path joins the ignore
set `snapshotStaging` consults (alongside `.git` and
`openCodeOwnFiles`), so it never reaches `hasEdits`
classification, `checkStaged`, or `selectFiles` — otherwise
every repair attempt would report the sidecar itself as
"changed, but is not a customized file" and defeat itself.

The retry loop owns the staging directory lifecycle. A Go
`defer` fires at function return, not at loop-iteration end,
so the loop never defers per-attempt removal: each attempt's
directory is cleaned explicitly at iteration end (or the
per-attempt work runs in a helper whose own `defer` scopes
cleanup to that attempt), and the successful attempt's
`after` snapshot is the one installed.

Alternatives: a dedicated `uf.init-repair` command or a CLI
flag for the extra prompt. Those would duplicate the embedded
asset and complicate `assetContent` handling; a sidecar repair
file is lower-churn and testable (fake runner reads it).

### D4: Attempt budget and timeout

**Decision**: Cap total attempts at 3 (initial + up to 2
retries). The existing `customizationTimeout` (30 min) is
raised to 40 min on purpose so that two 10-min runs plus
overhead fit comfortably; three 10-min runs fit at the edge.
Each `opencode run` inherits the parent `ctx` (already
bounded by the timeout), so the loop naturally respects the
budget. If `ctx.Done()` fires, the function returns
`context.DeadlineExceeded` with no repo changes.

Rationale: proposal says "limit the attempts, and keep the
total inside the existing timeout or raise it on purpose. A
run takes 7 to 10 minutes." With 30 min, two retries barely
fit; 40 min gives headroom for model variance and the second
run's lighter "fix only" work (usually faster). Three
attempts mirror the rollout's need: one repair often suffices;
a second fresh generation handles the `noEdits` path that may
need its own repair.

The attempt count and timeout are named package-level
configuration points (`maxAttempts`, `customizationTimeout`),
declared `var` rather than `const` — Go consts cannot be
lowered in tests, and `RefreshCustomizations` builds its own
`context.WithTimeout` — so tests substitute lower values and
restore them via `t.Cleanup`; production code treats them as
fixed.

### D5: Early-stop diagnostic

**Decision**: When `noEdits` is detected, the error after
exhaustion (and each intermediate log line) names that cause
first: "model made no edits (likely stopped early)" — the
same primary string the spec names — then the `problems`
list. When a `length` finish reason is detected in the
combined output (token set below), the reason is appended to
that note as a suffix. When `hasEdits`, the error lists the
`problems` as today.

For retries, `o.logf` emits per-attempt progress:
"attempt 1/3 failed: <first problem>", "no edits — restarting
with fresh staging", "repairing in place with N problems".
This keeps Observable Quality (proposal § III) — the operator
sees which path fired.

We do not parse `opencode run` JSON logs for a structured
`finish_reason`; the combined output is not guaranteed to
carry one. The diagnostic is the stable signal: no edits
after a successful run. The optional reason suffix is
detected by a case-sensitive scan for two exact phrases —
"reason" followed by a backticked `length` (the sequence
"reason `length`") and "finish_reason: length" — implemented
as one named helper so the fake-runner tests drive the exact
strings. A bare occurrence of the word "length" (a path,
prose) MUST NOT trigger the suffix, and absence of both
phrases never suppresses the diagnostic.

### D6: Staging lifecycle and atomicity

**Decision**: Retries never touch the repo. The loop creates
one temp dir per attempt (fresh path for `noEdits`, reused
for `hasEdits`), runs generation + model + checks there, and
only on success calls `selectFiles` + `installFiles` (which
already roll back on failure). On exhaustion, `stage` returns
a combined error (last `problems` + early-stop note) and the
repo is as it was — the same guarantee as today, tested by
the "leaves repo alone" case. The deadline path cleans up the
current attempt's staging directory too, so a timed-out run
leaves no temp directory behind.

### D7: What is not retried

`opencode run` returning a non-zero error (credentials,
missing model, context deadline) fails fast with no retry.
Those are deterministic configuration errors; retrying would
hide them and waste the timeout. Staging-lifecycle failures
also fail fast with no retry: `generateStock` errors,
staging-directory removal errors (`os.RemoveAll`),
repair-sidecar write errors, and snapshot errors
(`snapshotStaging`, including its symlink /
not-a-regular-file rejection). These are environmental —
disk full, permissions, an unexpected tree shape — not check
failures; retrying them would loop on a broken environment
and misreport the cause. Either way the repo is unchanged.

## Risks / Trade-offs

- **Longer `uf init`**: a retrying run can be 14-30 min vs
  7-10. Mitigation: attempt cap of 3 and the 40-min timeout
  keep it bounded; the log lines make the cost visible; repos
  that pass on the first attempt (steady state) pay no cost.

- **Second run re-breaks a fixed line**: the model could fix
  one `checkStockKept` failure and introduce another.
  Mitigation: `checkStaged` re-validates everything after each
  attempt; the attempt cap stops oscillation; task tests cover
  "repair introduces new failure → exhausted".

- **Repair prompt brittleness**: the model could ignore the
  appended `problems` list. Mitigation: the problems are
  literal `checkStaged` messages ("stock line is missing or
  moved: ..." / "lacks the X"), which the fake-runner tests
  drive; if this proves insufficient, a follow-up can add a
  deterministic pre-fix for pure stock slips (D2 revisited).

## Coverage Strategy

The retry loop is pure Go with injected `ExecInDir` and no
network/model. Extend `internal/scaffold/customization_test.go`
with faked runner cases that control per-attempt behavior via
a call counter (see Tasks). The existing 80% gate for
`internal/scaffold` stays; `make check` and the CI Gaze
thresholds still gate.

<!-- scaffolded by uf vdev -->
