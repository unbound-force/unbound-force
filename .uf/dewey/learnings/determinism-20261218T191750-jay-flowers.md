---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-18T19:17:50Z
identity: determinism-20261218T191750-jay-flowers
tier: draft
as_of: "unbound-force@d787c61117757905d7d3943e377e7e48b8caf0e9"
---

A PR-mode determinism review can run in a workspace checked out at the PR base commit (HEAD == base SHA, .git/HEAD on main), so `.uf/scripts/instruction-lint --json --base main --changed` returns delta.files: [] with zero findings — it measured base-vs-base, not the PR. Detect this before trusting the delta: resolve_base_ref's head_sha equal to the frozen base SHA, or .git/HEAD naming main. The released .uf/review-head/ worktree (a lone .gitignore left behind) is not a fallback: worktrees lack the gitignored .opencode/node_modules the wrapper's dependency check requires. Degrade instead to the caller's diff as the changed-file list, full base-file reads plus the diff hunks, the pre-flight's head-tree lint run for hint evidence, and reading the linter's rule matchers to rule hints out (IL-041 needs a fenced block with three or more shell commands; IL-042 needs a delegation call block missing task_classification; IL-040 needs prescribed-output phrasing). An empty delta from a base-tree run is an environment artifact, never evidence that no instruction file changed.
