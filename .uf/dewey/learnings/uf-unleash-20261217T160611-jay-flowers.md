---
tag: uf-unleash
author: jay-flowers
category: pattern
created_at: 2026-12-17T16:06:11Z
identity: uf-unleash-20261217T160611-jay-flowers
tier: draft
as_of: "unbound-force@2f57348e539c11d20dc0e35757f5fcb131659fa3"
---

When a quick-tier /uf.unleash run resumes after the prior run exited before checkpoint persistence (get_progress returns null), the verified working tree is the ground truth: re-verify the changed files against the work-item description, then restore the lost tier-routing and implement checkpoints directly with data documenting the prior run's completion and verification evidence instead of re-delegating the implementation — the session-resume guard's never-redo rule outranks the missing checkpoint claim, and re-delegating risks a child modifying verified work. In this fork layout (origin jflowers/unbound-force stale behind upstream unbound-force/unbound-force), resolve_base_ref correctly picks upstream/main; when the feature branch has zero commits ahead of upstream/main, capture_review_diff yields HEAD == base with the change uncommitted, and the code-review dispatch must use the uncommitted-local input context (uncommitted: true, pr_number: null) — the pre-flight hard gate and soft gate can legitimately share one execution when nothing changes between them. (Branch quick/fix-review-threads-author-query, 2026-12-17.)
