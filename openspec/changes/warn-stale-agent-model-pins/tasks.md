<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Scaffold warning path (SC-FR-017)

- [x] 1.1 Extract the stale-pin detection core as one shared,
      exported helper in `internal/scaffold` (e.g.
      `FindStaleAgentModelPins(targetDir)`): glob
      `.opencode/agents/*.md` in `TargetDir` via
      `filepath.Join` (direct children only), parse each
      deployed file's YAML frontmatter for a top-level,
      non-empty scalar string `model:`, read the matching
      embedded template asset for that basename, parse its
      frontmatter, and when the deployed file has `model:`
      and the template does not, collect the basename and
      pinned value. Skip files with no matching template.
      Skip glob, read, and parse failures silently.
- [x] 1.2 Wire the warning into `Run()` after
      `warnStaleCommandRefs`: when the collection is
      non-empty, print one block listing each file and
      pinned model (each value a single line, control
      characters collapsed, truncated at 200 runes) and
      stating the file is user-owned so the pin must be
      removed by hand or kept on purpose. Print nothing
      when the collection is empty. The path must be
      read-only and must not affect `Run()`'s error return
      or `Result`.
- [x] 1.3 Add `internal/scaffold` tests covering both
      required cases: (a) a repo whose agent file pins
      `model:` while its template does not — warning
      prints naming file and model; (b) a repo with no
      pins, or where the template still sets `model:` —
      no warning. Cover the no-agents-dir case, the
      no-matching-template skip, body-prose `model:`
      mentions, and fail-open behavior on unreadable or
      malformed files.

## 2. Doctor advisory (SC-FR-018)

- [x] 2.1 Add an advisory check in `internal/doctor/` that
      calls the shared detection helper from task 1.1 — no
      reimplemented glob+parse+compare logic. Report as a
      Warn-severity CheckResult in the existing "Scaffolded
      Files" check group (never Fail) listing affected
      files and pinned models. Report Pass when no stale
      pins exist; skip check-internal failures silently.
- [x] 2.2 Add `internal/doctor` tests for the advisory:
      stale pin present surfaces a Warn; no stale pins
      surfaces Pass.

## 3. Verification

- [x] 3.1 Run `go vet ./...` and
      `go test -race -count=1 ./internal/scaffold/`
      and `go test -race -count=1 ./internal/doctor/`
      and confirm pass.
- [x] 3.2 Manual spot-check: create a temp repo,
      scaffold agents with a `model:` pin, run
      `uf init` and verify the warning names file and
      model; remove the pin and verify no warning;
      verify the agent file is unchanged after each run.
- [x] 3.3 Verify constitution alignment: the new code
      is read-only, introduces no new dependency or
      network access, preserves `isToolOwned` and
      agent-file user ownership, and tests verify
      observable output.
