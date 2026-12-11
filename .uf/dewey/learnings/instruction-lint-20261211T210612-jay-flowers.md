---
tag: instruction-lint
author: jay-flowers
category: gotcha
created_at: 2026-12-11T21:06:12Z
identity: instruction-lint-20261211T210612-jay-flowers
tier: draft
as_of: "unbound-force@6dc88bba3b8754ed3f2d2bb1cb8d41e37bbebc1f"
---

Council-review child sessions can receive the PR base as their working tree while pre-flight gates ran in a temporary head worktree released before reviewer dispatch (.uf/review-head/ then holds only a .gitignore). There, `instruction-lint --json --base <base_sha> --changed` diffs base against the base tree: `delta.files: []` is an empty delta, NOT evidence that the PR's added lines are clean (and note the caller-supplied Project Context AGENTS.md copy is the base version, while the session's always-on AGENTS.md copy was the head version). Evidence-first fallback: run the wrapper whole-repo without --base/--changed and report only findings anchored at files the diff names, cross-checking the pre-flight instruction-lint row linted at head — when base and head whole-repo finding counts match, the added lines introduced no lint findings. Every non-PR file in the base tree equals head, so verification of AGENTS.md claims against referenced scripts and workflows (file existence, workflow triggers) still runs correctly against the working tree, and the head content of changed files reconstructs as base plus the caller's diff.
