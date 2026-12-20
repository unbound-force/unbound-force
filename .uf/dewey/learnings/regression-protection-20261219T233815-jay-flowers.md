---
tag: regression-protection
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:38:15Z
identity: regression-protection-20261219T233815-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

When a change removes content from a scaffolded template and the change's spec scenarios assert substring absence, an automated anchor-absence regression test must accompany the deletion — a one-time manual grep is not regression protection. Drift tests that exempt the asset class (scaffold_test.go TestEmbeddedAssets_MatchSource skips specify/ assets because the embedded starter constitution is its own source of truth) and Warn-only doctor advisories that scan only deployed copies leave the embedded template itself unguarded: re-introducing removed content passes the whole suite silently. The established patterns are TestScaffoldOutput's negative content assertions on the deployed constitution ([PLACEHOLDER] absent, version marker present) and specs/025's TestScaffoldOutput_NoOldPathReferences, which greps all scaffold asset content for removed path patterns and fails on any hit. Observed in the remove-website-rule-from-constitution change (unbound-force/unbound-force, #1618): nine dedicated tests covered the doctor advisory (all six DR-FR-001 scenarios) while the template deletion — the change's headline deliverable — got zero automated coverage against its own SC-FR-001 scenarios.
