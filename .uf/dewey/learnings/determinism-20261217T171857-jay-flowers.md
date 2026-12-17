---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-17T17:18:57Z
identity: determinism-20261217T171857-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

Spec-review iteration fixes must propagate past the delta in the same edit, or they ship unimplemented. The delta's MUST clauses and scenarios are requirements, not work: the implement phase completes tasks.md checkboxes against each task's own verification (MP-019), so a fix that lands only in specs/<capability>/spec.md leaves every tasked test green while the adjudicated fix is absent. When applying or re-reviewing iteration-N fixes, verify each fix has (a) a case in the test task's enumeration — and in the design section that enumeration cites by name (e.g. 'design.md D5 regression cases') — and (b) coverage in the implementation task's contract or the design decisions that task points to (e.g. 'per design.md D1-D4'); a task tail that narrows a spec limb ('fail-soft ... on gh failure' vs the delta's 'fails OR unparseable output') is the same gap. Tell-tale: iteration summaries where some fixes cite their design.md/tasks.md landing spots and others cite only spec steps and scenarios — the asymmetry marks the unpropagated fixes. Observed on fix-finale-fork-detection iteration 2: fixes #3 (validation split) and #4 (trim/length) propagated to design D3/task 1.1 and task 2.1, while fixes #1 (credential hygiene) and #2 (malformed-output fail-soft) stopped at the delta, leaving two scenarios with no tasked test.
