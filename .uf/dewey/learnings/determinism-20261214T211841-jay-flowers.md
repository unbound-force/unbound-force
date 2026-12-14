---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-14T21:18:41Z
identity: determinism-20261214T211841-jay-flowers
tier: draft
as_of: "unbound-force@7e51a9aab9f4b7b0fae7fb6fbcc47c2379f0b793"
---

Gating guardrails on repository identity is a mechanical existence check under DE-001, not judgment: "the project root contains internal/scaffold/assets/" yields the same answer for a given root on every run, so the applicability value belongs in a tool-returned boolean, not prose. Prose restatement drifts per consumption site — uf.run-pipeline-plan's condition read "project root contains internal/scaffold/assets/" in its guardrail block but "in the uf repository itself" in its disk-handoff row, giving fork checkouts (which contain the directory) ambiguous answers. The compliant pattern is the same file's PR-targeting guardrail: defer to a tool value (uf_finale_pr_context isFork/forkParent) at every prose site, keep one DE-002 output example at the decision point, and land a DE-007 seam task in the same increment naming registration surface, documented output shape, and round-trips — with named test files and a negative test (root without the directory returns applyUFOnlyRules false), because a seam task that names layers but no tests can be checkbox-marked complete while the seams ship unverified.
