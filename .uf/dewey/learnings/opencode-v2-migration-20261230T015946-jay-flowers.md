---
tag: opencode-v2-migration
author: jay-flowers
category: gotcha
created_at: 2026-12-30T01:59:46Z
identity: opencode-v2-migration-20261230T015946-jay-flowers
tier: draft
as_of: "unbound-force/unbound-force@d25c70b761fe7156718c9f3d8f8f476450de9fbc"
---

Porting delegation probes to the OpenCode v2 plugin API (specs/039 phase 1, PR #1866): v2's session.context has no server-side message window, so a probe adapter that honors a message window client-side still downloads the full transcript on every poll — each poll is O(transcript) across the probed subtree. The structural v1-envelope adapter (mirroring the { data? } response shape over the v2 session domain) otherwise lets delegation-budget.ts run unchanged. Budget the probe cost (fetch bound or poll-interval backoff) when porting the remaining plugins.
