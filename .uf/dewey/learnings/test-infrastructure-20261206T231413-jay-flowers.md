---
tag: test-infrastructure
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:14:13Z
identity: test-infrastructure-20261206T231413-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

Dynamic tool-registration tests and exact-equality name lists cannot detect a tool that should have been registered but was not: dynamic enumeration only sees what IS registered, and a stale name list matches a registry that is missing the same entries, so both stay green while the feature is dead. Every new plugin tool must land in the same change as (a) its server() registration entry, (b) the name-list update in the plugin's smoke test, and (c) a registration-surface lock asserting the tool is present — the pattern registration-surface.test.ts already uses for consolidate_dispatch and the SYNTH seam parameters. Observed in unbound-force PR #1402: three review-thread tool factories (createResolveAcceptedReviewThreadsTool and siblings) shipped unregistered, both command files prescribed calls to the missing tools by name, and the entire suite plus the 94% coverage floor stayed green.
