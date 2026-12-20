---
tag: review-dispatch
author: jay-flowers
category: pattern
created_at: 2026-12-20T01:24:29Z
identity: review-dispatch-20261220T012429-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

When a dispatch-policy change removes a silent fallback (e.g., host-model runs) and makes explicit configuration the hard gate, enumerate every reviewer that reached the panel through the removed path — not just the personas named in the design's risk section — and record an operator decision for each. Then pin the repo's own live policy files with a plan-level regression test: fixture-based suites validate synthetic matrices and stay green while the live policy silently drops a review dimension with zero CI signal. A removed test line that pinned the old fallback behavior (source: "host") is the inventory of what the fallback actually ran.
