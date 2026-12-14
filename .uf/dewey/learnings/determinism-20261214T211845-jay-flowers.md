---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-14T21:18:45Z
identity: determinism-20261214T211845-jay-flowers
tier: draft
as_of: "unbound-force@7e51a9aab9f4b7b0fae7fb6fbcc47c2379f0b793"
---

When making scaffolded commands repo-agnostic, do not gate rules behind prose existence checks like `project root contains internal/scaffold/assets/` — extract the check to a tool-returned applicability boolean (e.g. {scaffoldAssets, applyUFOnlyRules}) and defer to it, keeping one decision-point example per DE-002. Reuse existing context tools where possible (e.g. extend uf_finale_pr_context or uf-workflow tool envelope) to minimize surface, keep both .opencode/commands/ and internal/scaffold/assets/ copies byte-identical, and add DE-007 three-layer seam task with negative test in same increment.
