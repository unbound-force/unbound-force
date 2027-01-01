---
tag: review-scope
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:58:46Z
identity: review-scope-20261219T235846-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

When a diff deletes a rule from a governing document outside the Linguist's instruction-file table (the org constitution's Cross-Repo Documentation bullet, removed from .specify/memory/constitution.md and its internal/scaffold/assets/specify mirror), the Linguist code review yields zero findings and instruction-lint skips ("no in-scope instruction files") — but before a no-findings pass, grep instruction files for the removed rule's anchor terms and classify every hit: only references the diff itself orphans are reportable downstream impact. On remove-website-rule-from-constitution: divisor-curator.md's website wording was already retargeted to the detected repo by prior change cfd5b68c, and uf.agent-brief.md's "Website gate" governance item is pre-existing staleness tracked as issue #825 and declared a design Non-Goal — neither is caused by the diff, so neither is reportable under the changed-lines-plus-downstream-impact confinement rule.
