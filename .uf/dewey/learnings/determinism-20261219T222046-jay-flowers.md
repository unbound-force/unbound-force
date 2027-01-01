---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-19T22:20:46Z
identity: determinism-20261219T222046-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

When an increment adds a state-read to a tool (reader) that consumes a field another tool stamps (writer), DE-007's round-trip layer can be satisfied only compositionally — writer-side assertions pin the stamped shape in one suite, reader-side assertions pin the consumed shape in another, and no test flows through both. Compositionally pinned seams still drift when changes are mis-coordinated (writer renames the key and updates its tests; reader keeps the old key and its hand-seeded fixtures stay green), and the drift direction matters: a discharge-style seam fails closed, so the regression returns as the original user pain (eternal re-pause, re-asked human) with no red test. One continuous test that produces the field through the writer tool and asserts the reader's behavior closes the loop cheaply when the writer is already wired in a sibling test. Precedent: PR #1619's spec-review-advisory-discharge.test.ts hand-seeds data.human_decision_ref while spec-review-escalated-advisory.test.ts:489-527 already wires createCheckpointTool to stamp it — a single checkpoint→relay chaining test would pin writer and reader to each other.
