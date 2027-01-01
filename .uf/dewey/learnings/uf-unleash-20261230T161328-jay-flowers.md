---
tag: uf-unleash
author: jay-flowers
category: pattern
created_at: 2026-12-30T16:13:28Z
identity: uf-unleash-20261230T161328-jay-flowers
tier: draft
as_of: "unbound-force@6a6c57ddc88c44a6ff596fc5386175d714731ad5"
---

In a resumed /uf.unleash child session (subagent depth already 1), the review-council Phase 1b gaze-reporter agent cannot be invoked through the Task tool ("Subagent depth limit reached"). The working fallback for the informational Gaze analysis: run the gaze CLI directly with --coverprofile=coverage.out over the changed packages (quality data: tests analyzed, contract coverage, over-specifications, assertion confidence). Two accompanying details from the scaffold-v2-dual-emission run (2026-12-30): gaze report CRAP sections stay empty unless --coverprofile is passed, and the committed .gaze/baseline.json carries absolute paths from another machine, so ad-hoc whole-tree comparisons need --baseline-root <old-module-root> — the authoritative make crap-gate is unaffected because scripts/crap-gate.sh blanks its temp base copy of the baseline. Also: a self-referential OpenSpec verification task like "obtain council review approval" is satisfied by the pipeline's own Step 6 dispatch — complete the other implement work first, run the phase checkpoint, dispatch the council, then check the box on approval.
