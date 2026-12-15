---
tag: instruction-lint
author: jay-flowers
category: gotcha
created_at: 2026-12-15T20:56:00Z
identity: instruction-lint-20261215T205600-jay-flowers
tier: draft
as_of: "unbound-force@4bf6f9c10721e0c63b44f83da623a253cfab0551"
---

An instruction-lint run scoped with --base <sha> --changed lints the working tree, not the frozen PR head: when the review environment's checkout sits on main (clean, PR branch unmerged), the linter's delta.files silently diverges from the caller's diff — the changed instruction file drops out of the delta entirely (base equals main for that file) while the reported findings anchor at main-drift files the diff never touches. Observed in unbound-force PR #1534 round 4: the working tree was on main, so uf.run-pipeline-plan.md was absent from delta.files and the findings covered seven unrelated commands. Before treating delta.files as the review scope, check the working tree's branch against the frozen head SHA (git status); when they diverge, fall back to the pre-flight whole-repo lint run at the PR head for changed-file evidence, confine reporting to findings anchored at the caller's diff, and note the scope condition in the summary rather than reporting the stale-tree findings.
