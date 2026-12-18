---
tag: delegation-timeouts
author: jay-flowers
category: gotcha
created_at: 2026-12-18T19:17:56Z
identity: delegation-timeouts-20261218T191756-jay-flowers
tier: draft
as_of: "unbound-force@d787c61117757905d7d3943e377e7e48b8caf0e9"
---

A command-contract clause that pins prose describing another component's constant verifies presence, not truth. In the fix-finale-timeout change (unbound-force issue #1577), the 25-minute /uf.finale delegation wall clock is sized as the uf_finale_ci_poll default (15 min, `args.timeoutMinutes ?? 15` in the uf-finale plugin, no zod default) plus a 10-minute buffer, and the silent poll survives the 5-minute idle timeout only because IDLE_DEFERRAL_CAP_MS (900,000 ms, spec-tunable within 300,000-900,000) plus idle_timeout exceeds the poll window. The only CI_POLL_TIMEOUT tests pass an explicit `timeoutMinutes: 1`, so the default path is unpinned; all three constants can drift independently — two within spec-permitted ranges — and re-create the timeout-inside-the-CI-watch failure with every suite green, the same green-tests-broken-runtime pattern as the gh-schema incident (#895). When a fix's correctness is an arithmetic relationship across artifacts, pin each input where it lives (a default-path test in the owning suite, a bound test on spec-tunable constants) or make the relationship structural (clamp the poll to the remaining delegation budget) instead of pinning only the prose sentence that describes it.
