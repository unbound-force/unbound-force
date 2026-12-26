<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the same group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Retry scaffolding and attempt budget

- [x] 1.1 Raise `customizationTimeout` from 30 min to 40 min
  in `internal/scaffold/customization_refresh.go`,
  converting the `const` to a package-level `var`, and add
  `maxAttempts = 3` (initial + 2 retries) as a package-level
  `var` — named configuration points so tests substitute
  lower values and restore them via `t.Cleanup`. Keep the
  existing `ctx` propagation so each `opencode run` inherits
  the deadline (design D4, spec SC-FR-024).
- [x] 1.2 Extract the per-attempt work in `stage` into a
  helper `runModelAttempt(ctx, dir, stock, before) -> (after,
  problems, out, runErr)` that runs `opencode run`,
  snapshots `after`, and calls `checkStaged(stock, before,
  after)`. No behavior change yet — just structure for the
  loop (design D3).

## 2. Edit-vs-no-edits dispatch

- [x] 2.1 Add `hasEdits(before, after map[string]stagedFile)
  bool` that returns true when any non-ignored file differs
  between snapshots (reuse `snapshotStaging`'s ignore list for
  `openCodeOwnFiles`). Document that it is the retry
  dispatch (design D1, spec SC-FR-021).
- [x] 2.2 Add per-attempt logging: `o.logf` lines for
  "attempt N/M failed: <first problem>", "no edits —
  restarting with fresh staging", and "repairing in place
  with N problems". These are the Observable Quality lines for
  `uf init` output (design D5, spec SC-FR-022).
- [x] 2.3 Restructure `stage` into a retry loop over at most
  `maxAttempts`: on success (`len(problems)==0`) select and
  return files; on `runErr != nil` fail fast (spec
  SC-FR-023 transport scenario); on `len(problems)>0` dispatch
  via `hasEdits` — keep dir for repair, or discard and loop
  with fresh stock generation. On exhaustion return the
  enhanced error (design D1, D6, spec SC-FR-021/SC-FR-023).

## 3. Repair in place and fresh-restart

- [x] 3.1 For `hasEdits`, write a sidecar file in the reused
  staging directory (e.g., `.uf/repair.md`) containing the
  `problems` list and a repair instruction ("fix only these,
  copy blocks word for word, do not change stock lines"), then
  run `opencode run` again in that same directory (design D3).
  Add the sidecar path to the ignore set `snapshotStaging`
  consults (alongside `.git` and `openCodeOwnFiles`) so it
  never reaches edit detection, checks, or install (design
  D3). Verify the fake runner can read the sidecar to drive
  the second-attempt behavior.
- [x] 3.2 For `noEdits`, discard the staging directory
  (`os.RemoveAll(dir)`) and loop to recreate it via fresh
  `generateStock` + `prepareHeadless` (design D1). The new dir
  gets a new temp path so leftover files cannot leak.
- [x] 3.3 Add `earlyStopDetail(out []byte, problems []string,
  before, after) string` that, when `!hasEdits(before,after)`,
  returns the primary cause "model made no edits (likely
  stopped early)" plus an optional reason suffix when the
  combined output contains one of the two exact finish-reason
  phrases (backticked "reason `length`" or
  "finish_reason: length"; design D5, spec SC-FR-022). Use it
  to build the final error: primary cause first, then the
  problems list. Keep the existing `textutil.TruncateOutput(out,
  20)` tail.

## 4. Tests with the fake OpenCode runner

- [x] 4.1 Extend `internal/scaffold/customization_test.go` with
  a faked runner that counts calls and returns different
  behavior per attempt, using the existing `fakeTools` +
  `model` closure pattern; lower `maxAttempts` /
  `customizationTimeout` by substituting the package-level
  configuration points, restoring them via `t.Cleanup`
  (shared harness for 4.2-4.7).
- [x] 4.2 Case: first attempt fails one check, second repairs
  and passes — files install (spec SC-FR-021 repaired
  scenario).
- [x] 4.3 Case: first attempt makes no edits, second is fresh
  and passes — files install (spec SC-FR-021 no-edits
  scenario).
- [x] 4.4 Case: all attempts fail — repo unchanged, error
  names exhaustion (spec SC-FR-023).
- [x] 4.5 Case: early-stop message is present when no edits
  (spec SC-FR-022).
- [x] 4.6 Case: `opencode run` returning error does not retry
  (spec SC-FR-023 transport scenario).
- [x] 4.7 Case: repaired run that re-breaks a different check
  still exhausts.
- [x] 4.8 Add a timeout-exhaustion unit test that lowers the
  `customizationTimeout` configuration point (restored via
  `t.Cleanup`) and asserts `context.DeadlineExceeded` with no
  repo changes and no leaked staging temp directory (spec
  SC-FR-024).
- [x] 4.9 Run `make check` (`go test -race -count=1 ./...`,
  `go vet`, `golangci-lint`) and verify `internal/scaffold`
  stays above its coverage gate; run the scaffold drift test
  `TestEmbeddedAssets_MatchSource ./internal/scaffold/` to
  confirm no asset drift.

## 5. Docs and verification

- [x] 5.1 Update `CHANGELOG.md` (Unreleased) noting the retry
  on check failure, early-stop diagnostic, and timeout change.
- [x] 5.2 Verify constitution alignment as stated in
  proposal.md: Autonomous Collaboration / Composability First /
  Observable Quality / Testability / Security / Deterministic
  Execution all PASS — note that retry orchestration is
  deterministic Go code and the checks stay strict.
- [x] 5.3 Run an informational smoke check (not a gate — the
  fake-runner tests in group 4 are the binding verification
  per Constitution IV): use a slow fake runner to confirm the
  log lines ("attempt 1/3", "repairing in place", "no edits")
  and that a single-attempt success path is unchanged. A
  real-model run on a repo copy is optional extra signal and
  never required for completion.
- [x] 5.4 Verify the D2 design record — deterministic stock
  restoration is out of scope for this change; model repair
  covers both failure modes; a deterministic pre-fix remains
  a future option if repair-in-place proves insufficient —
  is stated in proposal.md and design.md (Risks) so the
  decision survives archiving.

<!-- scaffolded by uf vdev -->
