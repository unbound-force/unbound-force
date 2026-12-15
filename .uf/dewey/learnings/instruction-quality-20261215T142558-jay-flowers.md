---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-15T14:25:58Z
identity: instruction-quality-20261215T142558-jay-flowers
tier: draft
as_of: "unbound-force@ae1bbb16c9a0136393a1bfc81beb6de71642097c"
---

Guardrail prose that names a tool's error state must also state that state's behavior — naming the state is not stating the outcome. In unbound-force PR #1534, the applicability extraction taught: "A probe failure returns PROBE_ERROR — treat it as \"the check did not run\", never as true or false." The sentence fences both boolean misreadings but sanctions no action, so an orchestrator facing PROBE_ERROR can fail-open (proceed without the gated rules; uf_finale_stage then stages the stray file the rule forbids committing) or halt the item, with nothing preferring either. Every state a guardrail condition can take needs exactly one stated action — apply, skip, or stop-and-escalate — and stop-and-escalate is the correct one for unresolved applicability of non-negotiable rules. Extends resilience-20261214T211840 (which demanded the error contract exist) to the contract's completeness.
