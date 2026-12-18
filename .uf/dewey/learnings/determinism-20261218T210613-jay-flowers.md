---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-18T21:06:13Z
identity: determinism-20261218T210613-jay-flowers
tier: draft
as_of: "unbound-force@32a639a3f7823cc543069de2c3d790c3f8a88d22"
---

Determinism Step 1 evidence (instruction-lint --changed, tool-inventory --seams) returning empty during a PR-mode review is trustworthy only after a tree-state check, and when the diff consists entirely of new files the decisive check is file existence: glob the diff's new-file paths in the working tree. Absent files prove the checkout predates the change (the parent released the temporary review-head worktree after pre-flight gates); present files prove the head tree. The glob/grep tools suffice where reviewer bash is restricted to the two allowlisted evidence commands. Precedent PR #1607 (storm-replay-test): the new test and fixtures were absent from the working tree, so the empty delta.files/seams were base-tree artifacts; the caller's changed_files manifest then became the evidence of record, and a manifest listing no instruction file (.opencode/agents, commands, skills, uf/packs, AGENTS.md) and no tool code (.opencode/lib, .opencode/plugins) resolves the determinism review surface from the diff alone: test-only and fixture changes trigger no DE rule, and DE-007 does not fire because adding tests over an unchanged tool's exports is not a prose→tool migration.
