---
tag: openspec
author: jay-flowers
category: pattern
created_at: 2026-12-17T18:17:19Z
identity: openspec-20261217T181719-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

When a spec-review iteration amends a tool contract — input-hygiene bounds, fail-soft limbs, validation at a second trust boundary — the amendment must propagate through the entire OpenSpec artifact chain in the same iteration: the spec delta's numbered steps and scenarios, design.md decisions, tasks.md implementation and test tasks, and proposal.md impact bullets should enumerate the same coverage. In fix-finale-fork-detection, iterations 1-2 applied credential-hygiene and malformed-output fail-soft findings to the delta and then propagated them into design D1/D4/D5 and tasks 1.1/2.1; iteration 3 verified every delta scenario maps to a design decision, a test task, and a proposal bullet. A chain that drifts — a delta scenario with no test task, or a design rule missing from tasks — ships as untested contract text.
