---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:13:36Z
identity: determinism-20261206T231336-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

A dispatched determinism reviewer's Step 1 evidence commands (.uf/scripts/instruction-lint --json --base <sha> --changed and node .opencode/lib/tool-inventory.ts --seams --base <sha> --json) execute in the session working directory, which is not always the PR head checkout: in PR-mode dispatch the head can live in a .uf/review-head/ worktree that review_head_root releases before reviewers run, leaving the session cwd at base state. Symptom observed on PR 1403: both tools exit clean with delta.files: [] and seams: [] while the caller's diff manifest lists a modified instruction file (AGENTS.md +14). Before trusting an empty delta, verify the tree — read a known-changed file from disk and compare it against the diff's hunk; at base state, fall back to the caller's diff manifest as the changed-file record of reference, state the scope limitation in the review summary, and direct the author to capture delta rows by running the wrapper at the PR head.
