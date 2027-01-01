---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-20T02:29:18Z
identity: determinism-20261220T022918-jay-flowers
tier: draft
as_of: "unbound-force@9ce229d33dd023875b9987d36a1d9c444ea8f2a6"
---

Determinism Step 1 evidence (instruction-lint --changed, tool-inventory --seams) returning empty during a PR-mode review repeats the stale-tree pattern (PRs #1604, #1607, #1621, #1634): the ambient checkout sits at or before the merge base and the review-head worktree is released, so delta.files and seams describe a tree without the change. Detect it cheaply: grep the canonical changed file for a diff-added symbol, read the changed instruction file and match it against the diff's minus side, and glob the review-head worktree. Then degrade per the pack: the retrieved diff chunks become the evidence of record, DE-007 is reviewed by reading whether the changed tests reference and exercise the changed tool code, and DE-004 is verified from the change records (the proposal's expected-delta statement plus the completed actual-delta-recording task). #1634 refinement: the pre-flight project-declared instruction-lint check ran at the PR head tree and attributed zero findings to the changed files, so it is admissible as head-tree IL-040/041/042 evidence when the reviewer's own linter run is vacuous — corroborating, never replacing, the reviewer's own reading of the diff.
