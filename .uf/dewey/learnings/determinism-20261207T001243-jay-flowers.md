---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-07T00:12:43Z
identity: determinism-20261207T001243-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Fixing a DE-005 chain-collapse finding in command prose touches three synchronized surfaces: the canonical command file, its byte-identical scaffold mirror under internal/scaffold/assets/ (drift tests pin parity — a canonical-only edit fails CI), and every call site prescribing the chain. In PR 1402, uf.review-pr.md prescribed the same resolve-threads chain in both the light check (§3.12 items 4-5) and the council path (§5a), so fixing one site would leave the violation and a cross-path inconsistency live. In the collapsed tool, judgment products (accepted comment IDs) stay agent-supplied parameters, while tool-derivable values — the authenticated login (already fetched earlier in the flow by Step 3.10-iii) and the automation allowlist (derivable from prior_review_author) — move inside the tool.
