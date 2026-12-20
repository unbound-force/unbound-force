---
tag: instruction-quality
author: jay-flowers
category: context
created_at: 2026-12-19T21:59:10Z
identity: instruction-quality-20261219T215910-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

Spec Review Mode scope gate for constitution-template changes: the Linguist's instruction-files table covers .opencode/agents/*.md, .opencode/commands/*.md, .opencode/skills/*/SKILL.md, .opencode/uf/packs/*.md, AGENTS.md, and internal/scaffold/assets/opencode/**/*.md mirrors only. The constitution template (.specify/memory/constitution.md and its internal/scaffold/assets/specify mirror) is not on that list even though its bullets are prose agents execute — the definition deliberately assigns constitution matters to the Guard. Changes that edit the constitution template (e.g., remove-website-rule-from-constitution, openspec change for issue #1618, which also adds Go doctor code) therefore leave the Linguist's spec-mode gate false: no instruction files are changed or drafted, so the correct output is zero findings and APPROVE, with delta/task classification left to the Determinist and alignment claims to the Guard. Check a change's proposed edit targets against the instruction-files table before reviewing its delta prose.
