---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-08T13:35:31Z
identity: review-dispatch-20261208T133531-jay-flowers
tier: draft
as_of: "unbound-force@4cee9d770aac5ad1649c40416813f67f90380510"
---

In a dispatched PR review, the reviewer session's working directory can be the BASE checkout while the PR head lives in a temporary review worktree: `.uf/scripts/instruction-lint --json --base <sha> --changed` then returns delta.files: [] and silently misses the PR's instruction-file changes (observed on PR #1430 — AGENTS.md modified in the diff, base text on disk, empty delta). Recovery gets only halfway: `review_head_root` prepare yields a worktree at the frozen head SHA, but that worktree lacks the gitignored `.opencode/node_modules`, so the linter wrapper fails its dependency check there, while the dependency-free `node .opencode/lib/tool-inventory.ts --seams --base <sha> --json` runs fine. Before trusting an empty delta, read one file the caller's diff changes and check whether it carries the head or base text; head-tree instruction-lint evidence requires a dependencies-installed head checkout.
