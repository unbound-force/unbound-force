<!--
  [P] marks tasks eligible for parallel execution.
  Group 1 tasks all edit the same file and MUST run
  sequentially.
-->

## 1. Command rewrite (canonical file)

- [x] 1.1 In `.opencode/commands/uf.run-pipeline-plan.md`,
  replace the delegation 2 prompt's fixed PR target with the
  PR targeting guardrail (fork parent when `origin` is a fork,
  else `origin`)
- [x] 1.2 Replace the PR targeting guardrail with `/uf.finale`
  fork detection (`uf_finale_pr_context` → `isFork`,
  `forkParent`)
- [x] 1.3 Move scaffold drift sync and stray file removal under
  a **uf repository only** condition keyed on
  `internal/scaffold/assets/`
- [x] 1.4 Make the "Before `/uf.finale`" disk-handoff row check
  the stray file only in the uf repository

## 2. Scaffold sync

- [x] 2.1 Copy the canonical file byte-identically to
  `internal/scaffold/assets/opencode/commands/uf.run-pipeline-plan.md`

## 3. Verification

- [x] 3.1 Verify no `jflowers` or fixed PR-target repository
  remains in the command
- [x] 3.2 Run `go test ./internal/scaffold/...` (drift and
  command-contract tests)
- [x] 3.3 Run `make check`

## 4. DE-001 applicability extraction (review round 2)

- [x] 4.1 Extract the uf-repository-only applicability check to the
  `uf_workflow_project_context` tool (`{scaffoldAssets,
  applyUFOnlyRules}`); defer to it in the guardrail block and the
  "Before `/uf.finale`" disk-handoff row; sync both command and
  plugin mirrors byte-identically
- [x] 4.2 DE-007 seam verification for `uf_workflow_project_context`:
  registration surface (plugin tool map), documented output shape
  (golden `{scaffoldAssets, applyUFOnlyRules}` envelope),
  write→read round-trips, and the negative test proving the value
  is tool-derived (a root without `internal/scaffold/assets/`
  returns `applyUFOnlyRules: false`)
