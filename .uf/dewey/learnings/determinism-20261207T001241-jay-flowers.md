---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-07T00:12:41Z
identity: determinism-20261207T001241-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

DE-005 intent-level collapse: a judgment-free sequence `gh api user → resolve_accepted_review_threads → fetch_unresolved_thread_count` with AUTH_USER derived from prior call must be one registered tool that derives the login via its injected gh executor (tool-derived-field), not an agent-supplied param. Collapse removes extra gh call, enforces ordering/validation in code, and lets light-check and council reuse the same intent instead of duplicated prose (§3.12 item 4 / §5a).
