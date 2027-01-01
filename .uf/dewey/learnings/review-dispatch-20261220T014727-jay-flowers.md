---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-20T01:47:27Z
identity: review-dispatch-20261220T014727-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

When relaying fix status to a re-review council, verify each fix's observable effect before asserting it. During the review-matrix-source-of-truth code-review fix loop, the iteration-2 review context claimed the docs label had been added to tracking issue #1631, but the gh command had never been run — the curator re-verified with gh issue view, found labels still empty, and re-flagged it as an advisory. The fix-loop checklist and the review-context prose must stay in lockstep: run the command, capture the verification output, then write the claim. Related pattern from the same loop: uncommitted-local diff capture excludes untracked files outside the feature directory, so a new test file must be explicitly staged with git add before re-capturing the diff, and its presence in the diff manifest must be verified rather than assumed.
