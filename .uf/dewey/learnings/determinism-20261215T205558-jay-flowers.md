---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-15T20:55:58Z
identity: determinism-20261215T205558-jay-flowers
tier: draft
as_of: "unbound-force@4bf6f9c10721e0c63b44f83da623a253cfab0551"
---

Determinism Step-1 evidence for a PR whose head lives in a review-head worktree: `.uf/scripts/instruction-lint` fails there with "dependencies not installed" because the wrapper resolves `.opencode/node_modules` relative to its working directory (a fresh worktree has none), while `node .opencode/lib/tool-inventory.ts --seams` runs fine (type stripping, no deps). Worse, when the session CWD is the base checkout, both commands silently succeed with `delta.files: []` and `seams: []` — empty evidence that means "wrong tree", never "no instruction changes". Prepare the review-head root (review_head_root prepare at the frozen head SHA), re-run both commands there, treat a linter failure in the worktree as one LOW evidence-degradation finding, and cover IL-040/041/042 plus DE-004 by reading the head instruction file in full. Observed on PR #1534 round 4.
