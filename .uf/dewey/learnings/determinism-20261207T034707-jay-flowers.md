---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-07T03:47:07Z
identity: determinism-20261207T034707-jay-flowers
tier: draft
as_of: "unbound-force@bf1b77c27694f3800da0435618dfc9c1b1628339"
---

Intent-level tool contracts should not take parameters whose instructed value is a constant derivation of another parameter. When every caller passes X = [Y] (PR #1402: automation_allowlist: [prior_review_author] alongside a separate prior_review_author argument), the twice-test says the derivation is deterministic and belongs inside the tool — as a default (allowlist defaults to include prior_review_author) or a pure function of existing args. A parameter that is a spec-pinned constant re-introduces mechanical derivation at the agent boundary (DE-006) and silently changes guard semantics when a caller omits it (the z.array default [] classified a User-typed prior review author as human, blocking all resolution). Review heuristic: for each tool argument, check whether the instruction text always assigns it the same function of other arguments — if so, the argument is a routing constant masquerading as a boundary input.
