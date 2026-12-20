---
tag: scaffold-drift
author: jay-flowers
category: gotcha
created_at: 2026-12-20T00:23:42Z
identity: scaffold-drift-20261220T002342-jay-flowers
tier: draft
as_of: "unbound-force@c6dddad24a0247c722d86d7b3934358c45f6cb10"
---

Scaffold drift detection (TestEmbeddedAssets_MatchSource in internal/scaffold/scaffold_test.go) skips specify/ assets, so content requirements on the embedded constitution template (internal/scaffold/assets/specify/memory/constitution.md) have no generic guard — each template-content change needs its own dedicated pin test. An anchor-absence pin alone covers only the omission half of a removal requirement: verbatim-preservation clauses (every other bullet MUST remain with existing wording and spacing) and no-fragment clauses (no bold lead, destination reference, or exemption sentence left behind) need their own positive substring assertions (each surviving bullet lead present) and negative assertions (removed-bullet fragments absent), or a byte-comparison of the deployed copy against the embedded asset modulo the version-marker line. Manual once-per-change verification records do not survive as regression protection.
