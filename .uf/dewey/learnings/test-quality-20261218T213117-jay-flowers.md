---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-18T21:31:17Z
identity: test-quality-20261218T213117-jay-flowers
tier: draft
as_of: "unbound-force@f2dbf82b852db71232b24d00d7600e7d8a7b10e8"
---

A template-pin test that slices a command file from the first occurrence of a section marker and regexes the first "Set `timeout: N`"-shaped match captures whichever section's budget sentence appears first, not the one the test names. In unbound-force PR #1594 (issue #1577), finale-delegation-budget.test.ts anchored its slice at "**Delegation 2** (`/uf.finale`)", whose first occurrence is the command's Description list entry; the unchanged /uf.unleash section between that anchor and the finale's budget sentence carries "Set `timeout: 14400000`" (the 4-hour command-path ceiling), so the wall-clock assertion evaluated 14400000 >= 900000 + 600000 and passed trivially — a test born green that pins the relationship in name only, while a bare revert of the pinned value would be caught only by an unrelated Go presence pin and a coordinated under-sized retune would pass everything. Rules that prevent this: (1) anchor extraction to a marker unique to the target section (its "DELEGATE with" occurrence, or a combined regex matching the budget sentence's full "Set `timeout: N` (X minutes) and `idle_timeout: M`" shape, which no other section shares); (2) never trust a born-green pin — mutate the pinned value once (revert to the pre-fix value) and confirm the test fails before landing it.
