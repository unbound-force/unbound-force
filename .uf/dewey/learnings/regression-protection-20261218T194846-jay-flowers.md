---
tag: regression-protection
author: jay-flowers
category: pattern
created_at: 2026-12-18T19:48:46Z
identity: regression-protection-20261218T194846-jay-flowers
tier: draft
as_of: "unbound-force@c24e4419b2a2b86563c32cc45fc106c6a5618fff"
---

A cross-component timing invariant is only as protected as its least-pinned constant, and a generous fake-timer advance pins nothing. Precedent: the fix for issue #1577 sized the /uf.finale delegation wall clock (1,500,000 ms) in command prose and pinned it with a Go contract test that greps that same prose, while the two constants the sizing depends on were unpinned in the breaking direction — uf_finale_ci_poll's default watch (`args.timeoutMinutes ?? 15`, no zod default; the only tests passing timeoutMinutes passed an explicit 1, so the default path every real run takes was untested despite the spec MUSTing "default 15") and IDLE_DEFERRAL_CAP_MS (900_000, spec-tunable 5-15 minutes; its suite referenced the symbol and advanced fake timers by 900_000, which bounds the cap only from above). Bumping the watch default or tuning the cap toward its 300_000 spec floor keeps every suite green while the unattended finale again dies inside the CI watch, now with kind: idle. This is the timing cousin of the constant-relative parity blind spot (learnings test-quality-20261214T000520 and test-quality-20261214T003153): a prose pin of another component's constant verifies presence, not truth. Fix shape: value-pin each constant in its owning suite with a comment stating the invariant (idle_timeout + cap > default watch; wall clock > watch + step margin), or move the invariant into tool code by clamping the tool's wait to the remaining delegation budget and returning a resumable failure envelope — the DE-005/DE-006 idiom.
