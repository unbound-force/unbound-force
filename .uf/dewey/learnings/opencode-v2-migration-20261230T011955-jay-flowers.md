---
tag: opencode-v2-migration
author: jay-flowers
category: gotcha
created_at: 2026-12-30T01:19:55Z
identity: opencode-v2-migration-20261230T011955-jay-flowers
tier: draft
as_of: "council-main@c8c3d2a575f84d31a377ec2188e5da42e4532530"
---

Adapting the v1 probe machinery to OpenCode v2 through a structural envelope adapter changes the cost model silently: delegation-budget.ts widens message windows through PROBE_MESSAGE_WINDOWS [1,4,16,64] per counted session per 30s poll, and v2's session.context() has no server-side window, so every windowed call becomes a full-transcript fetch — up to four full fetches per session per poll. When porting the remaining plugins (uf-finale, uf-workflow, review-dispatch), slice before mapping so the mapping tracks the requested window, and audit any v1 call-site ladder the adapter feeds before reusing the pattern.
