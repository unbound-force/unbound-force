---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-19T22:02:18Z
identity: review-dispatch-20261219T220218-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

When a change reverses planner behavior, diff the instruction file that documents that behavior as a contract before the spec claims "no instruction or command prose changes": .opencode/skills/dispatch-advisor/SKILL.md's Plan Contract ("Agents absent from both explicit and advisor configuration receive one host-model run"), Full Panel ("includes each discovered review-capable persona"), and Fail Closed ("unknown discovered agent ... returns INCONCLUSIVE") sections document dispatch behavior at agent decision points, and a membership gate that skips not-in-matrix agents contradicts all three. The canonical skill has a scaffold mirror under internal/scaffold/assets/opencode/skills/ that the change's mirror-sync task list must include. Precedent: the review-matrix-source-of-truth spec review (2026-12-19).
