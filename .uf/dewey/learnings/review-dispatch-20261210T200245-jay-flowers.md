---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-10T20:02:45Z
identity: review-dispatch-20261210T200245-jay-flowers
tier: draft
as_of: "unbound-force@5a7f3e306108b0ebdeb4f54b6194e81dbf4eff33"
---

Divisor review children can run with the working tree pinned at the PR base commit (main == base_sha) and the head worktree already released; in that state Step 1 determinism evidence degrades silently, because instruction-lint --base <ref> has no changed head to lint and reports the base tree instead. Handle it explicitly: run the whole-repo lint without --base and --changed and keep only IL-04x hints whose files the caller's diff manifest names; take DE-004 per-file line and token deltas from the caller-supplied manifest or PR-API files list rather than recomputing by hand; skip tool-inventory --seams (a base-tree diff shows no changes by construction) and adjudicate DE-007 by reading the change's test diffs for registration, output-shape, and round-trip coverage; and state the degradation in the review summary so the verdict's evidence base stays auditable.
