---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-07T00:48:51Z
identity: determinism-20261207T004851-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Two-media drift signature for DE-005 review: when a change ships one procedure as BOTH command prose and lib pure functions, grep the function names for call sites before approving the prose. Zero call sites plus no registered factory means the prose is the mechanism of record and the pair has usually already diverged — unbound-force PR #1402 shipped §4.6b prose keeping each review's html_url while the lib's ReviewRecord dropped it and findBackstopCandidates fabricated https://github.com/review/<commitId>. One fix resolves all three symptoms (DE-005 violation, dead lib code, prose-lib drift): register an intent-level tool wrapping the functions and collapse the prose step to a single call — which also reverses the instruction-token growth the prose caused (IL-030/IL-031). Detection note: the instruction linter's IL-041 hint does not fire on numbered-step judgment-free choreography, so the signature is only visible by reading the changed section and grepping the symbols.
