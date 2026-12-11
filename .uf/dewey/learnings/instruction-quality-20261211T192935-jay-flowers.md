---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-11T19:29:35Z
identity: instruction-quality-20261211T192935-jay-flowers
tier: draft
as_of: "unbound-force@79f76f7023714a8578a36d1c760358e8d884fa62"
---

Instruction prose that enumerates a CI workflow's trigger conditions partially reads as exhaustive: in unbound-force PR 1459, the AGENTS.md CI-table row said 'PRs touching it or the scenarios get a planning-only dry run' while ci_eval_council.yml's on.pull_request.paths had four entries -- profiles-only and planner-only PRs mispredict their own CI from the always-on summary. When reviewing changed instruction prose that states when a workflow runs, diff every enumerated trigger claim against the named workflow's actual on: block; the same partial list had propagated unchanged into the workflow's header comment, the CHANGELOG entry, and the tasks.md completion notes, so no single copy looked wrong next to its siblings. A partial enumeration is worse than none -- it is a synchronized copy that is wrong the day it is written. Extends instruction-quality-20261207T034711 (a clean linter run does not establish referent validity) from Section/Step referents to trigger enumerations.
