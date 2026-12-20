---
tag: instruction-quality
author: jay-flowers
category: context
created_at: 2026-12-20T00:23:40Z
identity: instruction-quality-20261220T002340-jay-flowers
tier: draft
as_of: "unbound-force@c6dddad24a0247c722d86d7b3934358c45f6cb10"
---

In review-council Code Review Mode, the Linguist's Instruction Files table excludes constitution templates: `.specify/memory/constitution.md` matches no table row, and the scaffolded-mirror row covers only `internal/scaffold/assets/opencode/**` — the mirror `internal/scaffold/assets/specify/memory/constitution.md` lives outside it. A PR removing an agent-executed MUST rule (Cross-Repo Documentation) from the constitution template therefore yields zero Linguist findings even though the deleted text reads as instruction prose: constitution alignment is the Guard's domain, and `openspec/changes/**` artifacts are Spec Review Mode scope (and propose no instruction-file changes here). The instruction-lint pre-flight row independently corroborates with "SKIP — no in-scope files"; the changed-files list settles scope before any diff-chunk retrieval.
