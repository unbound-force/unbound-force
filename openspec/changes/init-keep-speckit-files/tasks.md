## 1. Production Changes

All in `internal/scaffold/`. None of these tasks are
parallel-eligible: 1.1 and 1.3 touch the same table's behavior,
and the tests in phase 2 depend on both.

- [ ] 1.1 `scaffold.go` — the `specify` entry in `simpleTools`
  gains `installed: []string{filepath.Join(".opencode",
  "commands", "speckit.*.md")}` and `keepArgs: []string{"--here",
  "--integration", "none", "--offline", "--force"}`. Do not
  touch the other entries.

- [ ] 1.2 `customization.go` — `compareLock` classifies a locked
  Speckit script whose content hashes away from the lock but
  whose `fixScriptLint` output hashes to the lock value as
  `ScriptFixes` (guarded by `!f.Accepted`), leaving accepted
  files, non-script paths, and non-matching content as `Edited`.

- [ ] 1.3 `scaffold.go` — `initSimpleTool`'s GoDoc gains the
  keep-mode sentence: when the sentinel is missing but installed
  files exist, the tool runs with `keepArgs`, which must leave
  those files alone.

## 2. Test Updates

- [ ] 2.1 `customization_test.go` — the fake stand-ins become
  argument-aware: keep-mode invocations (arg `none`) write no
  agent files, and `specify init` creates
  `.specify/memory/constitution.md` only when absent (merge
  semantics verified against specify 1.5.1). Add
  `execInTarget`/`initSubToolsIn` adapters and the
  `customShippedSet` builder (supported versions, rule-complete
  commands via `goodText`, `lintedScript` at the script path).

- [ ] 2.2 `scaffold_test.go` — add
  `TestInitSubTools_SpecifyKeepsInstalledFiles` mirroring its
  openspec twin: speckit command present → keep-mode invocation;
  other command present → first-time invocation; action
  `initialized`.

- [ ] 2.3 `script_lint_test.go` — add
  `TestInspectCustomizations_StockScriptIsAFixNotAnEdit`: lock
  holds `lintedScript`'s hash, disk holds `unlintedScript` →
  `ScriptFixes` contains the path, `Edited` is empty, and
  `refreshReasons` carries the shellcheck-fix reason.

## 3. New End-to-End Coverage

Stand-ins overwrite files; each test runs the sub-tool phase and
the refresh back to back (issue #1783, criterion 5).

- [ ] 3.1 Keeper repo (real embedded shipped set): build with a
  first refresh, run init + refresh → keep-mode openspec
  invocation only, no stock on commands or skills, refresh up
  to date; second run → no sub-tool calls, tree unchanged.
- [ ] 3.2 User edit still blocks: one edited command plus a
  changed instructions hash → the refresh stops naming only the
  edited file; the edit survives; the keep-mode init still ran.
- [ ] 3.3 Fresh repo: first-time invocations for both tools,
  refresh installs customized shipped content over the
  stand-ins' stock, lock and `openspec/config.yaml` created.
- [ ] 3.4 Speckit analog (custom shipped set): remove
  `.specify/scripts`, run init + refresh → keep-mode specify
  invocation, stock script classified as a fix and restored,
  commands kept, whole run tree-neutral; second run changes
  nothing.

## 4. Verification

- [ ] 4.1 `go vet ./internal/scaffold/...` and
  `golangci-lint run ./internal/scaffold/...` — no new
  warnings.
- [ ] 4.2 `go test -race -count=1 ./internal/scaffold/...` —
  all tests pass.
- [ ] 4.3 `make check` — full CI parity per AGENTS.md.
- [ ] 4.4 Constitution alignment: Observable Quality — the
  misleading block is gone and the restore surfaces its reason;
  Testability — every acceptance criterion is asserted on
  disk content, not just recorded commands.
- [ ] 4.5 Documentation gate: CHANGELOG.md entry under
  `### Fixed` and the `docs/architecture.md` sub-tool
  delegation paragraph extended to the speckit keep mode; file
  the documentation tracker issue before PR merge.
