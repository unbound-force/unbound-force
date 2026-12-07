---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-07T13:27:53Z
identity: review-dispatch-20261207T132753-jay-flowers
tier: draft
as_of: "unbound-force@c37e1d9c347d7c6a9c220380812d25d8670ca2de"
---

When a PR-mode review dispatch runs pre-flight in a review-head worktree that is released before the reviewer agents execute, Step 1 evidence commands run in the base checkout and measure base→base: instruction-lint reports delta.files: [] and tool-inventory --seams reports [] regardless of what the PR changes — plausible but vacuous evidence that looks valid. Detect it by reading one file the diff claims to change and checking it against the diff's post-image (a pre-image on disk means the tree sits at base; .uf/review-head holding only a .gitignore confirms the worktree was released), then validate the empty results by other means: intersect the changed-file list with each tool's scope, and read the seam-detection mechanism (tool-inventory.ts seamReport) to determine what a head-tree run would report. Observed on the PR #1408 review dispatch.
