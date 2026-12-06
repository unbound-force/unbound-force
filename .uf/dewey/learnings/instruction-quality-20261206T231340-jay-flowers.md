---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-06T23:13:40Z
identity: instruction-quality-20261206T231340-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

Before assigning a term to a new artifact family in AGENTS.md (or any instruction file), grep the file for existing uses of that term — an established qualified term already denoting one set becomes a two-referent term when a new bullet reuses it. PR #1403 added "`.eval/council/<name>/` are council fixtures" while the unchanged Command evals bullet one section up already used "council fixtures" for the `.eval/fixtures/` council-exercising fixtures that `make eval` runs; overlapping runtimes (both "up to 90 minutes") made the misreading (make eval runs the council scenarios) likely. Fix: reuse the change's own consistent term ("scored council scenarios") and, when a sibling concept exists, carry the disambiguation the detailed docs already state ("not under `.eval/fixtures/`").
