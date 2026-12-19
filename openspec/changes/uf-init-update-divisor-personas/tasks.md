<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file --
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Ownership reclassification (SC-FR-020)

- [ ] 1.1 Make shipped Divisor personas tool-owned in
      `internal/scaffold/scaffold.go`: in `isToolOwned`,
      return `true` for `opencode/agents/divisor-*`
      embedded asset paths; fix the function's comment
      that currently calls these files user-owned;
      extend `TestIsToolOwned` with a persona-true and
      a non-persona-agent-false case; keep `isDivisorAsset`
      unchanged (it governs `--divisor` filtering, not
      ownership).
- [ ] 1.2 Cover the scaffold walk contract for the three
      done-when cases in `internal/scaffold/scaffold_test.go`
      (extend `TestRun_OverwriteOnDiff_ToolOwned` or add
      a dedicated test): outdated shipped persona is
      overwritten and listed under "updated"; current
      shipped persona is listed under "skipped"; a
      non-shipped agent file is never touched.

## 2. Stale-model-pin advisory narrowing (SC-FR-017/018)

- [ ] 2.1 Narrow `internal/scaffold/agent_model_pins.go`
      (and the `uf doctor` check that reuses it) to
      exclude shipped Divisor personas
      (`opencode/agents/divisor-*.md`) from the
      stale-model-pin warning/scan, per SC-FR-017 and
      SC-FR-018 as modified; keep coverage for all
      other user-owned agents. Add or update
      `internal/scaffold/agent_model_pins_test.go` and
      `internal/doctor` tests for the narrowed scope.

## 3. Verification

- [ ] 3.1 Run `go vet ./...` and `go test -race -count=1
      ./internal/scaffold/...` and
      `go test -race -count=1 ./internal/doctor/...` and
      confirm pass (or `make check` local CI guard).
- [ ] 3.2 Spot-check: temp repo with a stale
      `divisor-curator.md` rewrites on `uf init` and
      reports "updated"; a current persona reports
      "skipped"; a custom agent file is untouched.
- [ ] 3.3 Verify constitution alignment: the change is a
      deterministic predicate in a tool with tests,
      adds no new dependency, network, or runtime
      coupling, and preserves the observable
      `Created`/`Skipped`/`Updated` contract.
<!-- scaffolded by uf vdev -->
