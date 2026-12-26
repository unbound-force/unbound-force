## Why

When the model run in `uf init` fails its checks, `uf` gives up
after a single attempt. The checks are doing their job — the
single attempt is what hurts.

In the 0.29.0 rollout (GLM 5.3, 18 finished runs) at least 6
failed their checks in two distinct modes:

1. The model finished but silently reworded or dropped stock
   text. Retyping a long passage to insert text after it, it
   slipped — the hook line in `speckit.checklist.md` and
   `speckit.constitution.md` broke (e.g., "run the command
   yourself" became "run this command yourself"; one run
   dropped the whole line and never added the proposal
   guardrail to `opsx-propose.md`). Each summary still claimed
   nothing was removed.

2. The model stopped before editing anything. The last step
   burned 32,000 reasoning tokens with almost no output and
   finished with reason `length`. `opencode run` returned
   success, so `uf` reported a long list of missing
   customizations, hiding the real cause.

Issue 1741 fixes the supported Speckit/OpenSpec versions by
skipping the model run, but its fallback for other versions
keeps the single attempt. Without a retry, rollout failures of
this shape will keep recurring and the operator gets a
misleading error.

## What Changes

Extend `stage` in `internal/scaffold/customization_refresh.go`
to retry the model run when checks fail, with distinct paths
for the two failure modes, a bounded attempt budget inside an
intentional timeout, and a more honest error when the model
never edited.

- If checks fail after the model made edits, repair in place:
  give the model the list of failed checks and let it fix the
  files in the same staging directory, then check again.
- If the model made no edits, discard that staging directory
  and start over with fresh stock generation. A repair prompt
  cannot help when nothing was written.
- Bound the attempts and keep the total inside a single
  `uf init` invocation's timeout, or raise the timeout on
  purpose with rationale. One run is 7-10 minutes.
- When the model stopped early, name that in the error
  instead of only listing missing customizations.
- Deterministic stock restoration of corrupted stock lines
  (without the model) is out of scope for this change. The
  model repair path covers both failure modes (repair-in-place
  for failed checks, fresh-staging restart for early stops).
  A deterministic pre-fix remains a future option if
  repair-in-place proves insufficient (see Design D2 and
  Risks).
- When attempts are exhausted, the repo's files are unchanged,
  same as today. The checks stay as strict as they are.

Out of scope: deterministic stock restoration of corrupted
stock lines, changing check strictness, changing the
customization rules themselves, or pinning a model provider.

## Capabilities

### New Capabilities
- `init-retry-on-check-failure`: retry the model run when
  `checkStaged` fails, dispatching by whether edits were made.
- `init-early-stop-diagnostic`: when the model made no edits,
  surface "no edits / stopped early" as primary cause in the
  error, not just the missing-customization list.

### Modified Capabilities
- `stage-customization-refresh`: the existing `stage` flow
  gains the retry loop, the per-attempt timeout accounting,
  and the attempt limit. No other trigger (`skipReason`,
  `checkRefreshAllowed`, `inspectCustomizations`) changes.
- `init-timeout`: `customizationTimeout` is re-evaluated
  (kept or raised on purpose) so the retry budget fits.

### Removed Capabilities
- None.

## Impact

| Area | Effect |
|------|--------|
| `internal/scaffold/customization_refresh.go` | Retry loop around `opencode run` + `checkStaged`; split `no-edits` vs `has-edits`; enhanced error; timeout re-evaluation |
| `internal/scaffold/customization.go` | No rule changes; helpers `checkStockKept`/`checkRules` reused unchanged |
| `internal/scaffold/customization_test.go` | New faked-runner cases: one failing check repaired on retry, no-edits retry, exhaustion, early-stop message, repo-unchanged on exhaustion |
| `internal/scaffold/customization_refresh_test.go` | If present, same cases |
| `cmd/unbound-force` / `internal/doctor` | None: refresh outcome still "up to date" vs "pending" |
| `.opencode/commands/uf.init.md` | None |
| `CHANGELOG.md` | Unreleased entry (task 5.1): retry on check failure, early-stop diagnostic, timeout raised 30→40 min |
| CI / perf | A retrying `uf init` can take up to 2-3x a single run (14-30 min) inside the raised timeout; the no-retry path is unchanged |

Risk is low: retries happen only in the staging directory;
install is still atomic and rolls back on failure. The worst
case is a longer `uf init` that still reports failure clearly.

## Constitution Alignment

Assessed against the Unbound Force org constitution v1.4.0.

### I. Autonomous Collaboration

**Assessment**: PASS

The retry loop is artifact-based: it consumes `checkStaged`
problems (files + messages) and the before/after snapshots,
already self-describing outputs of the staging phase. No
synchronous hero call is added and no new artifact envelope is
needed.

### II. Composability First

**Assessment**: PASS

The feature is opt-in by presence of the existing flow. Repos
that set `method: skip` for `opencode`, or lack `specify` /
`openspec`, skip the refresh entirely today and will continue
to skip — no new mandatory dependency is introduced.

### III. Observable Quality

**Assessment**: PASS

Failure output gains provenance: it names the attempt count,
distinguishes "no edits (stopped early, reason length)" from
"edited but failed checks", and still lists the failing
`RuleProblem` / `checkStockKept` messages. Success output
reports that a retry was needed (attempt N of M). Both are
machine-parseable via the existing `CombinedOutput` truncation
and the per-attempt log lines.

### IV. Testability

**Assessment**: PASS

All external commands are already injected (`ExecInDir`,
`LookPath`). Tests use a fake OpenCode runner that drives
`stage` deterministically (see task 4.1). No network or model
is needed for the test suite.

### V. Security by Default

**Assessment**: PASS

The model still runs only in the staging directory with
`headlessPermissions` (file tools only) and the result is still
installed through `os.Root` after checks pass. Retrying does
not widen the permission set or add a new external input.

### VI. Deterministic Execution

**Assessment**: PASS

The retry orchestration (attempt counting, no-edits detection,
timeout accounting, staging lifecycle) is deterministic Go
code with tests. The model is still the only judgment step —
retry dispatch does not re-reason prose into a new procedure.

<!-- scaffolded by uf vdev -->
