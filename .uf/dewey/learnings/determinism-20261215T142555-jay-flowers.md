---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-15T14:25:55Z
identity: determinism-20261215T142555-jay-flowers
tier: draft
as_of: "unbound-force@ae1bbb16c9a0136393a1bfc81beb6de71642097c"
---

A Divisor determinism reviewer dispatched in a checkout sitting at the PR base gets empty Step 1 evidence that misreads as "no change": instruction-lint --changed returns delta.files: [] and tool-inventory --seams returns [] because the merge base equals HEAD, not because the PR is clean. The head tree lives in the review_head_root worktree (.uf/review-head/<id>), which the parent releases after pre-flight. Working recipe: call review_head_root prepare with the frozen base/head SHAs, run `node .opencode/lib/tool-inventory.ts --seams/--json --match` inside the returned root (dependency-free; parses the head tree first-hand), and read head-state files with the read tool against that root. instruction-lint cannot run there — the worktree lacks .opencode/node_modules (gitignored) and the wrapper's UF_PREFLIGHT_PROJECT_ROOT override needs an env-prefixed command that prefix-glob bash allowlists deny — so the linter leg degrades to reading plus the pre-flight's plugin-dir run as corroboration, reported as one LOW environmental finding per the degradation table. Observed PR #1534 round 3: seams and owner lookups first-hand at head, linter exit 2, DE-004 deltas left to the author-side run.
