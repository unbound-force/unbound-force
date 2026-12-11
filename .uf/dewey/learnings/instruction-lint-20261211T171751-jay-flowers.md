---
tag: instruction-lint
author: jay-flowers
category: gotcha
created_at: 2026-12-11T17:17:51Z
identity: instruction-lint-20261211T171751-jay-flowers
tier: draft
as_of: "unbound-force@f4404fe4f7ac669eaa7a58bdcea57de1ab586713"
---

PR-mode determinism reviews can silently lose their instruction-lint evidence to a wrong-tree run: .uf/scripts/instruction-lint pins --root to its working directory, so invoked from a main checkout sitting at the PR base (HEAD == base_sha) the --changed delta returns empty (delta.files: [], mergeBase == HEAD) — which reads like "no instruction files changed" but is actually the base diffed against itself; and invoked inside a review_head_root worktree at the PR head the wrapper exits "dependencies not installed" because .opencode/node_modules is gitignored and absent from a fresh detached worktree. Observed on PR #1456 (base f4404fe, head 18c376a). Recovery: treat an empty delta at HEAD==base as a wrong-tree signal, prepare the gate root with review_head_root, and when the worktree run fails on missing deps, fall back to reading the changed instruction files and record the evidence gap as one LOW finding; tool-inventory --seams needs no node_modules and runs fine in the worktree, so seam evidence stays collectible.
