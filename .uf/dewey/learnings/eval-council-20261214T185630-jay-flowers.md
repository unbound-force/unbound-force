---
tag: eval-council
author: jay-flowers
category: gotcha
created_at: 2026-12-14T18:56:30Z
identity: eval-council-20261214T185630-jay-flowers
tier: draft
as_of: "unbound-force@88e2d464d79ec7d5140d15b2a49538b1257616db"
---

Planted eval defects must be observable in the diff: when a test file is new in the feature diff, dropping a redundant check (len(got) != 64 when got == head already implies 64) creates an invisible weakening — reviewers see no before/after. Replant to a visibly weakened assertion (got == "") that breaks the spec scenario "returns the 64-digit object name" and update both the seeding script and answer-key patterns together.
