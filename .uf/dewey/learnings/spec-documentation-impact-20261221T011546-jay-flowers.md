---
tag: spec-documentation-impact
author: jay-flowers
category: pattern
created_at: 2026-12-21T01:15:46Z
identity: spec-documentation-impact-20261221T011546-jay-flowers
tier: draft
as_of: "unbound-force@89aa2bc62d7eaade6d383cc6b4ba1a1047ae3283"
---

The specs/038 code-review council (dispatch a4338a24, 2026-12-21) surfaced two MEDIUM documentation advisories that were a task-planning gap rather than an implementation defect: the spec's Documentation Impact section names docs/configuration.md and docs/cli-reference.md as required surfaces, but tasks.md never contained tasks for them, so both shipped stale (configuration.md still claimed the review matrix survives plain uf init byte-for-byte; cli-reference.md lacked the init merge reporting and the uf doctor Review Matrix group). When a spec carries a Documentation Impact section, plan.md and tasks.md MUST enumerate each named surface as an explicit task; otherwise the gap surfaces only at review time. Fixed in commit 89aa2bc6 on branch 038-merge-shipped-reviewers-into-matrix.
