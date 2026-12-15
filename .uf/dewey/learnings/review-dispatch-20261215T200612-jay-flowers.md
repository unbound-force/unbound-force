---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-15T20:06:12Z
identity: review-dispatch-20261215T200612-jay-flowers
tier: draft
as_of: "unbound-force@8d92688ba602fb7590c9c3e08c745b7993da39e5"
---

In review dispatch on unbound-force, the reviewer's working tree can sit at the PR base while pre-flight gates ran in a since-released .uf/review-head worktree. The instruction-lint wrapper pins --root to $PWD and requires .opencode/node_modules beneath it, so a scoped head-tree lint needs review_head_root prepare again and exits 2 ('dependencies not installed') unless the harness pre-installs; UF_PREFLIGHT_PROJECT_ROOT cannot be set because the bash permission patterns forbid env-var prefixes. Fall back to the pre-flight whole-repo run as the linter evidence of record, verify head-state files from a freshly prepared worktree, and state the scope limitation in the review.
