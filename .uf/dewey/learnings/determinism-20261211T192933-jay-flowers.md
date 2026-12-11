---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-11T19:29:33Z
identity: determinism-20261211T192933-jay-flowers
tier: draft
as_of: "unbound-force@79f76f7023714a8578a36d1c760358e8d884fa62"
---

Extends the base-pinned-empty-delta learning (instruction-lint-20261210T200246-jay-flowers): when the review-council child tree is pinned at the PR base commit, DE-004 cannot cite a Step 1 delta entry, but the rule need not be dropped. Adjudicate from tree-independent evidence: (a) the changed instruction files are enumerable from the caller's diff, and file membership in the linter's delta scope is checkable from the tool source (instruction-lint.ts enumerates `.opencode` AND `AGENTS.md` at the merge base — AGENTS.md-only PRs are in scope); (b) the change-record check (CHANGELOG, tasks.md, plan.md, PR body) is readable in any tree. Quote the diff hunks as evidence, keep the finding file-level, and defer the numbers: direct the author to run the linter from the head tree (`--base origin/main --changed`) and paste the per-file delta rows into the change record — never hand-count tokens. Verified on PR #1459: AGENTS.md gained two documentation lines with no delta in any change record; base-tree whole-repo lint counts (0 errors/17 warnings/23 info) matched the head-worktree pre-flight row exactly, and merge-base(base, HEAD) == HEAD confirmed the degraded delta.
