---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-08T14:36:17Z
identity: determinism-20261208T143617-jay-flowers
tier: draft
as_of: "unbound-force@c1f8768753a30b66b8588be4874ed4f02447837b"
---

When a command template gains a step whose text carries an execution-order precondition ("run this step after A, before B"), the section must sit physically between A and B in the document; appending it as the next numbered sibling section places it after B and makes the precondition unsatisfiable. Observed: unbound-force PR #1402 appended "### 5a. Review Thread Resolution" after "### 5. Finalize Dispatch" (which contains the Lesson storage block) in .opencode/commands/uf.review-pr.md while section 5a's text required running before lesson storage — a document-order/execution-order contradiction that cost a review round-trip to fix. Check every stated ordering precondition against the insertion point at authoring time; sibling-section appends follow numbering order, not execution order. Before moving or demoting a heading, grep the repo for inbound section-number references and distinguish live references (current command text, current change's spec artifacts) from archived ones (past changes' and learnings' references describe past file states and do not constrain).
