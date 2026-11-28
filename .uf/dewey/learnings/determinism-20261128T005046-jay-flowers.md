---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-11-28T00:50:46Z
identity: determinism-20261128T005046-jay-flowers
tier: draft
as_of: "unbound-force@994686e518aee1a8ed8420429a246ed2d2c3d915"
---

Replacing a repo-local tested CI detector script with an external SHA-pinned reusable workflow (jflowers/ship pr-scope.yml) shifts determinism obligations to the consumer side rather than removing them: the pin must be verified against the upstream commit (CI-001/CI-002, with a .pinact.yaml rules exemption scoped to the exact SHA when the pin targets an untagged main commit, self-expiring when the pin moves to a tag), and the deleted script's test suite is replaced by a fail-closed aggregate job that maps the workflow's scope output to an expected gated-job conclusion (code=true wants success, code=false wants skipped, any other value errors) — the reusable-workflow-consumption analogue of DE-007 seam verification. Documenting the consumed output shape (needs.<job>.outputs.code == 'true') in AGENTS.md near the gating decision points preserves the DE-002 discipline for future workflow editors.
