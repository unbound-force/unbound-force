---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-17T18:17:18Z
identity: determinism-20261217T181718-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

DE-007 scope calibration for spec review: a change that fixes or extends an existing tool's internal procedure is a tool→tool modification, not a prose→tool migration — the three-layer seam-verification task (registration surface, documented output shape, round-trips) does not fire as a unit. Scope the seam tasks to the seams the increment actually touches: task the documented output-shape test where a command form or envelope is pinned by it (e.g. the golden-output-shape mock regex when a gh call shape changes), task behavioral regression tests for the new procedure, leave an unchanged registration surface under the generic registration test, and omit round-trip tasks when the tool writes no state a later call reads back. Precedent: fix-finale-fork-detection tasks 2.1/2.2 task exactly the touched seams of uf_finale_pr_context while its registration (uf-finale/index.ts:1247) and return contract stay unchanged; seam evidence at spec time shows an empty seams list because implementation has not begun, so the plan's test tasks are the evidence of record.
