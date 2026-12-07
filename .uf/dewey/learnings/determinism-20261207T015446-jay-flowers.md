---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:54:46Z
identity: determinism-20261207T015446-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

A deterministic extraction can be deterministically wrong: DE-006 correctly puts classification routing inside tools as pure functions, and the twice-test passes — identical output on every run — while the truth table still violates the spec. PR 1402 precedent: both isHumanThread twins (.opencode/lib/review-threads.ts and internal/reviewthreads/resolve.go) are pure allowlist-first guards whose final expression `return authorType === "User"` routed the parser's own ambiguous output (authorType "" whenever GitHub omits __typename/type) into the automation branch, around the RTH-FR-004 consent gate — while the module header claimed fail-closed discipline for its neighboring fetch gates and the registered tool's description promised the human-thread skip. Determinism review of an extracted guard must diff its truth table against the spec's routing requirement row by row, treating every input class the producer can emit (including empty and unknown) as a row that needs a test; fail-closed posture asserted in comments, headers, or tool descriptions is not encoded in branches and proves nothing.
