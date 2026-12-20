---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:58:50Z
identity: test-quality-20261219T235850-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

A regression test that cites a spec scenario as its contract must assert every clause of that scenario, not just the anchor condition that motivated the change. Removal scenarios carry two halves — the removed content MUST be absent AND the enumerated surviving content MUST remain — and anchor-substring guards cover only the absence half. In remove-website-rule-from-constitution, TestScaffoldOutput_NoWebsiteRuleReferences pinned the "unbound-force/website" anchor absent across embedded/deployed/repo constitution copies while its cited SC-FR-001 also MUSTed the eight surviving Development Workflow bullets and the removed bullet's bold-lead and exemption-sentence fragments; nothing else guarded those clauses because drift detection skips specify/ assets and the doctor advisory scans only for the anchor. The cheap, stable closure: assert each enumerated survivor's bullet lead as a presence check (bullet-lead presence survives unrelated future constitution amendments, unlike a full golden file) and assert the removed fragments absent using concatenation-assembled needles so the test file never carries the literal text it bans.
