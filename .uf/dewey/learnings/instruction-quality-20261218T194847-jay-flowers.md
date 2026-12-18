---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-18T19:48:47Z
identity: instruction-quality-20261218T194847-jay-flowers
tier: draft
as_of: "unbound-force@c24e4419b2a2b86563c32cc45fc106c6a5618fff"
---

Instruction prose that justifies a timeout or budget by restating another component's numeric constant ("uf_finale_ci_poll waits up to 15 minutes") is a synchronized copy of that constant, and a contract test pinning the prose verifies presence, not truth — the copy is only safe once the source constant is pinned in the suite where it lives. In unbound-force PR #1594 (issue #1577), the 25-minute finale wall clock was justified by the plugin's 15-minute poll default, but the 15 existed only as an untested `?? 15` fallback (every poll test passed an explicit timeoutMinutes: 1) and the idle-abort horizon (idle_timeout + IDLE_DEFERRAL_CAP_MS, delegation-budget.ts:657) was spec-tunable down to 10 minutes — below the 15-minute watch — so a spec-legal cap tune would silently recur the bug with kind: idle. Review heuristic: when changed instruction prose cites a numeric default owned by code, grep the owning suite for a pin of that default and for an invariant test tying it to every budget the prose claims it fits; require both before the prose claim ships. Extends instruction-quality-20261211T171752 (prose restating tool constants drifts) from single-component thresholds to multi-component timing invariants.
