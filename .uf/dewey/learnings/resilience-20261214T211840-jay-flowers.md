---
tag: resilience
author: jay-flowers
category: gotcha
created_at: 2026-12-14T21:18:40Z
identity: resilience-20261214T211840-jay-flowers
tier: draft
as_of: "unbound-force@7e51a9aab9f4b7b0fae7fb6fbcc47c2379f0b793"
---

When a guardrail controls file staging/push (scaffold drift sync, stray file removal), its applicability condition (e.g., existence of internal/scaffold/assets/) must be a tool-returned boolean, not prose. Prose re-derivation diverges across agents (line 253 vs 448 wording) and has no error contract for permission-denied or I/O failure, allowing silent guardrail bypass that uf_finale_stage would then stage and push. The shipped precedent is PR-targeting via uf_finale_pr_context (isFork/forkParent) — defer, keep one DE-002 example, and add DE-007 three-layer seam tests with a negative case proving the value is tool-derived.
