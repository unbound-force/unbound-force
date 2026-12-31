---
tag: uf-unleash-spec-review
author: jay-flowers
category: gotcha
created_at: 2026-12-29T23:38:43Z
identity: uf-unleash-spec-review-20261229T233843-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
---

Spec-review iteration budget gotcha in /uf.unleash: the dispatch layer enforces a hard cap of 4 spec-review iterations (initial review plus 3 fix iterations) and refuses iteration 5 with spec_review_iteration_cap_exceeded. Per HARDEN-006, a per-finding "apply" decision completes only when a subsequent APPROVE iteration is recorded — so the confirming re-run consumes iteration budget too. On the scaffold-v2-dual-emission change (opsx branch, issue #801), four REQUEST CHANGES iterations were recorded and the iteration-4 gate adjudication (6 apply + 3 override) left the gate at pending_approving_iteration with no budget left for the approving run: the pipeline exited through the spec-review paused path with all fixes applied but unconfirmed. Weigh fix batches against the remaining iteration budget: adjudicating a full finding set late in the budget can exhaust the cap before the confirming re-run can dispatch, and the cap is durable across resumes so a plain re-run hits the same refusal.
