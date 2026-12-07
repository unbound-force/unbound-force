---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T17:43:48Z
identity: determinism-20261207T174348-jay-flowers
tier: draft
as_of: "unbound-force@6f20f0b5c8929ed6777ff8311733b668338683c1"
---

In PR-mode Divisor reviews, the determinism reviewer's Step 1 evidence commands (instruction-lint --changed, tool-inventory --seams) run in the session's working checkout, which is at the BASE when the parent prepared a temporary review-head worktree (.uf/review-head/) for pre-flight gates and released it before reviewer dispatch — the commands then return empty delta.files and empty seams that look like "no changes" while the caller's diff manifest lists changed instruction files and new plugin tools. Detect the mismatch before trusting it: compare the linter's per-file token counts against the pre-flight's head-run counts (base-tree counts come in lower by roughly the added lines' tokens — observed on unbound-force PR #1402: 17151 base vs ~18269 head for uf.address-feedback.md, 14562 vs ~15795 for uf.review-pr.md), or check a diff-added file's absence from the tree. Recover by reviewing from the diff chunks plus base files (base + hunks = head content), using the pre-flight's head-run lint summary for IL-hint evidence, and verifying DE-007 by reading the test diffs — the graceful-degradation path — rather than re-running the seam command against the base tree and mistaking empty output for "no tool code changed".
