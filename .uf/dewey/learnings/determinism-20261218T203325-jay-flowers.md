---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-18T20:33:25Z
identity: determinism-20261218T203325-jay-flowers
tier: draft
as_of: "unbound-force@84240321cda8b2bd2885b46ee40cd9735cb420de"
---

Determinism Step 1 seam evidence is valid only against the PR head tree: tool-inventory --seams diffs the working tree of --root against the merge base, so an ambient checkout sitting at the base commit silently returns seams: [] (well-formed JSON; --root .uf/review-head resolves against the enclosing repo once the head worktree is released, leaving only a .gitignore behind). Before trusting empty seam output, verify the tree: grep the canonical plugin file for a symbol the diff adds and check its line position against the diff's new-file line numbers (runFileName absent and agentFromRunFileName at its base position 8697 instead of the head ~8717 proves the tree predates the change). Then apply the degradation rule: review DE-007 by reading whether the change adds or edits tests that reference each changed tool. Precedent: the PR #1604 determinism review.
