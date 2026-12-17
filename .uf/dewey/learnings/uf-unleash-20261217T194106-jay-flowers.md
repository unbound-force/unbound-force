---
tag: uf-unleash
author: jay-flowers
category: pattern
created_at: 2026-12-17T19:41:06Z
identity: uf-unleash-20261217T194106-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

When an /uf.unleash phase checkpoint's failure is the next phase's work (implementation landed ahead of its tests, so the gate fails on a stale mock), instruct the fix-loop child with the FULL next-phase contract — point it at the next phase's tasks.md entries and design case list — instead of just the failing command. The loop then completes both the fix and the next phase's tasks in one delegation, and the next phase's checkpoint can honestly cite the same tree and gate run (marking its tasks complete against first-hand verification) instead of re-delegating duplicate work or re-running a 15-minute gate on a bit-identical test surface. Worked on fix-finale-fork-detection: phase 1's fix loop delivered phase 2's 20-test D5 regression suite; phases 3/4 (doc-only edits, grep-verified unread by any gate-covered test) cited the code-identical green gate rather than re-running it.
