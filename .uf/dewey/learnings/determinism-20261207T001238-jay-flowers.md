---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-07T00:12:38Z
identity: determinism-20261207T001238-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Command prose that labels its own step "a deterministic chain — no judgment prose" or "collect candidates deterministically (no judgment prose)" is a self-admitted DE-005/DE-001 violation and a high-precision review signal: the author has already classified the work as deterministic, so by the twice-test it belongs in a tool — collapsed to intent level with tool-derived inputs, not sequenced by the agent through a preceding `gh api user` step whose only purpose is feeding the next call's authenticated_user argument. The fix shape is fully determined: one registered intent-level tool that takes judgment products only (accepted comment IDs, prior review author), derives the authenticated login via its own gh executor, owns the ordering, and renders the prescribed summary line. Precedent: PR 1402 review-thread handoff — uf.review-pr.md §3.12 items 4-5 and §5a prescribed exactly such a chain (CRITICAL DE-005, confirmed on feedback triage); post_feedback_replies is the shipped collapsed sibling-lane precedent.
