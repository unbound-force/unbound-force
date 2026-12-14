<!--
  [P] marks tasks eligible for parallel execution.
  Phases 1 and 2 share internal/scaffold files and MUST run
  sequentially (1 before 2; prose-declared ordering inside each
  phase). Phase 3 touches only internal/doctor and depends on
  nothing in phases 1-2, so an orchestrator that supports
  inter-phase parallelism MAY run phase 3 concurrently with
  phases 1-2 (disjoint file sets); the default executor runs
  phases in document order. Phase 4 tasks are independent of
  each other ([P]). Phase 5 runs last.
-->

## 1. Managed root block: three runtime paths (SC-FR-013, design D3-D4)

Tasks 1.1-1.2 are dependency-ordered -- run sequentially, no `[P]`.

- [x] 1.1 Extend `gitignoreBlock`
  (`internal/scaffold/scaffold.go:1500`) with `.uf/gateway.pid` and
  `.uf/replicator/replicator.log` in the
  runtime-data section (beside the `.uf/replicator/*.lock` and
  `.uf/dewey/dewey.log` precedents), then a new commented opencode
  section -- `# opencode run logs written under an unresolved path`
  and `.opencode/undefined/` -- after the per-developer section; the
  `.unbound-force/` terminator stays the block's final line. Mirror
  the managed-region change into the repo root `.gitignore` (marker
  line through terminator line), and drop the newly redundant
  unmanaged entries: the bare `gateway.pid` line and the
  `.opencode/undefined/` pair; keep the root `*.log` net (design
  D4). Verify the drift pin and block   behavior:

  ```bash
  go test -race -count=1 \
    -run 'TestGitignoreBlock_|TestEnsureGitignore' \
    ./internal/scaffold/
  ```

- [x] 1.2 Extend `TestEnsureGitignore_Dispositions`
  (`internal/scaffold/scaffold_test.go:10326`): a stale managed
  region from before this change (missing the three new lines)
  upgrades in place, the rewritten region contains
  `.uf/gateway.pid`, `.uf/replicator/replicator.log`, and
  `.opencode/undefined/`, trailing user content survives, and the
  disposition reports upgraded; the current-block fixture keeps
  reporting unchanged. Review managed-region assertions around
  `scaffold_test.go:3951` and `:4102` for the same coverage. Verify:
  `go test -race -count=1 ./internal/scaffold/`

## 2. Merge-path repair for `.opencode/.gitignore` (SC-FR-015)

Tasks 2.1-2.2 are dependency-ordered -- run sequentially, no `[P]`,
and after phase 1 (both touch `scaffold.go`/`scaffold_test.go`).

- [x] 2.1 Add the removal-set constant (`.gitignore`, `/.gitignore`,
  `package.json`, `/package.json`) beside `opencodeGitignore`
  (`scaffold.go:1630`) and the pure helper
  `subvertingOpencodeGitignoreLines(content string) []string`,
  parallel to `missingOpencodeGitignoreLines` (`scaffold.go:1975`):
  exact line equality under trailing-`\r` normalization, no
  substring or case-insensitive behavior. Wire the removal into the
  `ensureOpencodeGitignore` merge path (`scaffold.go:1938-1965`):
  surviving lines keep their order and `\r` endings, missing
  canonical lines append at end of file under the existing
  trailing-newline guard, `unchanged` requires both no subverting
  lines and no missing canonical lines, `upgraded` otherwise with a
  detail naming every removed line ("removed lines: ...") and every
  appended line -- the append-only detail string stays byte-identical
  to today's format. Creation path, canonical constant, skip
  surfaces, and failure dispositions unchanged. GoDoc comments per
  CS-004/DR-001; cite design D1/D2 and SC-FR-015 in the helper and
  merge-path comments.

- [x] 2.2 Tests in `internal/scaffold/scaffold_test.go`: extend
  `TestEnsureOpencodeGitignore_MergeSemantics` (`:10684`) with the
  opencode-written content case (`node_modules`, `package.json`,
  `package-lock.json`, `bun.lock`, `.gitignore` -- removals plus
  `.vitest/`/`coverage/` appends, exact wantContent and wantDetail),
  a removal-only case asserting `upgraded` and not `unchanged`, the
  `/.gitignore` anchor variant, and unknown user lines retained;
  extend `TestEnsureOpencodeGitignore_RerunIsIdempotent` (`:10753`)
  to pin the new boundary -- a clean canonical file still reports
  unchanged with no write, a self-ignore-only file reports upgraded;
  add a Run-level repair case to the `TestRun_OpencodeGitignore_*`
  family (`:4160`) asserting the full-mode run repairs an
  opencode-written file; add a CRLF-file case proving the surgery
  preserves other lines' carriage returns. Verify:
  `go test -race -count=1 ./internal/scaffold/ ./cmd/unbound-force/`

## 3. Doctor visibility check (SC-FR-019, design D5)

Tasks 3.1-3.2 are dependency-ordered -- run sequentially, no `[P]`.
They touch only `internal/doctor/` and are independent of phases 1-2.

- [x] 3.1 Add `checkOpencodeGitignoreVisibility` to
  `internal/doctor/checks.go`, modeled on `checkTrackedPluginLock`
  (`:2437`): nil `Options.ExecCmd` -- Pass, "not checked"; probe
  `env LC_ALL=C git -C <TargetDir> check-ignore -q --
  .opencode/.gitignore`; file absent -- Fail with the
  `Run: uf init` hint (the group's missing-artifact precedent);
  exit 1 -- Pass; exit 0 -- Warn naming git as the cause with
  remediation `uf init`; any error -- match `gitNotARepositoryRe`
  (`:2427`) for the Pass skip, else Warn with the underlying error
  and command output. Register the result in
  `checkScaffoldedFiles` (`:853`) after the `.specify/` check.
  GoDoc per CS-004/DR-001 citing SC-FR-019 and design D5.

- [x] 3.2 Tests in `internal/doctor/doctor_test.go` with a stubbed
  `ExecCmd` (the tracked-lock test pattern): ignored file -- Warn
  naming git and the `uf init` remediation; visible file -- Pass;
  absent file -- Fail with the init hint; not-a-repository output --
  Pass; other git failure -- Warn carrying the error and output; nil
  `ExecCmd` -- Pass "not checked"; and the registration itself --
  the check appears in the Scaffolded Files group results. Update
  any group-level result-count expectations. Verify:
  `go test -race -count=1 ./internal/doctor/`

## 4. Documentation and bookkeeping

- [x] 4.1 [P] Add the user-facing entry to `CHANGELOG.md`: the
  `.opencode/.gitignore` self-ignore/manifest repair on re-init,
  the three new managed-block patterns delivered through the
  in-place upgrade, and the new `uf doctor` advisory.

- [x] 4.2 [P] File the AGENTS.md documentation-gate issue against
  this repository for the user-facing change before PR merge, and
  record its number so it joins the `/uf.finale` PR body next to
  the `Closes #1465` line threaded from `.openspec.yaml`
  (`originating_issue: 1465`).

## 5. Verification (CI parity and constitution alignment)

- [x] 5.1 Run the Go suite the way CI enforces it:
  `go test -race -count=1 ./...` -- all green under the race
  detector (AGENTS.md testing conventions, TC-005).

- [x] 5.2 Run `make lint` (go vet + golangci-lint) -- clean.

- [x] 5.3 Run `make check` end to end (build, test, coverage-gate,
  plugin-test, lint-instructions) -- the CI-parity gate per the
  AGENTS.md CI parity rule. Confirm the issue #1465 reproductions
  are covered by the new tests in both directions: the SC-FR-015
  scenarios (opencode-written file repaired, `git status
  --porcelain --ignored` no longer lists the file, repair still
  runs with nothing missing) and the SC-FR-013 scenarios (fresh
  block carries all three paths; stale block upgrades in place).

- [x] 5.4 Re-verify the proposal's Constitution Alignment
  assessments against the implemented change: Observable Quality --
  the removal and repair are visible in the `.opencode/.gitignore`
  upgraded detail and the doctor CheckResult; Testability -- every
  new behavior runs through the injected ReadFile/WriteFile/ExecCmd
  seams with `t.TempDir()` targets and no external services;
  Composability First -- no new mandatory dependency, doctor
  degrades to Pass without git/ExecCmd; Autonomous Collaboration --
  dispositions and doctor output remain self-describing artifacts.
