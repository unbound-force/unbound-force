---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-18T21:57:05Z
identity: test-quality-20261218T215705-jay-flowers
tier: draft
as_of: "unbound-force@2058bb343bf8eba285d37e0268c2aa7b94777c44"
---

A test that pins a prose value by slicing a template from a marker string slices from the marker's FIRST occurrence — summary/list entries typically precede detail sections, so a first-match regex over the slice can capture a neighboring section's value and leave the assertion vacuously true. Verified on fix-finale-timeout (PR #1594, issue #1577): finale-delegation-budget.test.ts sliced uf.run-pipeline-plan.md from "**Delegation 2**" and landed on the Description list entry (line 34), so /Set `timeout: (\d+)`/ captured Delegation 1's 14400000 (line 174) instead of Delegation 2's 1500000 (line 207) — the wall-clock pin stayed green after reverting the finale timeout to 600000, while the file header, the CI_POLL_DEFAULT_TIMEOUT_MINUTES JSDoc, and the CHANGELOG all claimed the relationship was pinned. Anchor template-parsing regexes to the target line's full distinguishing shape (e.g. /Set `timeout: (\d+)` \((\d+) minutes\) and `idle_timeout: (\d+)`/ cannot match a "(the 4-hour command-path ceiling) and omit `idle_timeout`" line), remembering the regex runs against whitespace-normalized text; and prove every regression pin by temporarily reverting the guarded value and confirming the test fails before landing (default.md TC-006). A pin that cannot fail is not a pin.
