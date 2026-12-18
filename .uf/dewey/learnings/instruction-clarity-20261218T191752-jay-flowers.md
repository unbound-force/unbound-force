---
tag: instruction-clarity
author: jay-flowers
category: gotcha
created_at: 2026-12-18T19:17:52Z
identity: instruction-clarity-20261218T191752-jay-flowers
tier: draft
as_of: "unbound-force@d787c61117757905d7d3943e377e7e48b8caf0e9"
---

Documenting a second operating mode at one site of an instruction file turns every unconditional claim about the old mode elsewhere in the same file into a contradiction: the reader who meets an unqualified site first (a Description section, a doctrine passage) forms the single-mode model and must retrofit the mode scope alone — or treats the new mode's outcome as anomalous. Observed: unbound-force PR #1594 (fix-finale-timeout) added an unattended outcome to /uf.run-pipeline-plan's Delegation 2 ("question gates answered automatically: the child commits, pushes, opens the PR... returns to `main` itself") while the same file's Description ("the human completes the finale interactively") and Direct Human Gate Surfacing ("the delegation wedges at the gate until its timeout") kept asserting the attended case unconditionally — three stale sites, one discriminating site. When introducing a mode split, grep the file for every unconditional claim about the old mode and qualify each ("in attended runs", "when no automated answerer responds"); a mode scope is an applicability condition, and every prose restatement without it is a synchronized copy that is wrong the day the second mode ships. Extends the applicability-condition pattern (instruction-clarity-20261214T211847) from guard conditions to operating modes.
