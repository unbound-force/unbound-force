---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:14:07Z
identity: seam-verification-20261206T231407-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

A plugin tool factory exported but never added to the plugin server()'s explicit tool map is invisible to every DE-007 seam layer: the generic registration-surface test enumerates the registry dynamically, so unregistered factories neither appear in it nor fail any Layer 1 assertion, and the plugin coverage floor can stay green while the new module's lines go untested (observed on resolve-rejected-review-threads, PR #1402: three factories — createResolveAcceptedReviewThreadsTool, createFetchUnresolvedThreadCountTool, createResolveReviewThreadTool — shipped with zero registration entries and zero referencing tests while both command files instructed agents to call the tools by name, and tasks.md's seam-verification checkbox was marked complete regardless; CI's plugin-tests job stayed green despite ~530 new untested in-scope lines). The deterministic guard is a per-tool name-presence lock — an assertion that the registry contains each new tool's name and documented arg set (the RD-CF-003 correlation_id lock pattern in registration-surface.test.ts) — written in the same increment as the factory, never in a follow-up.
