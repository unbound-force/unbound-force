---
tag: instruction-quality
author: jay-flowers
category: context
created_at: 2026-12-17T17:02:16Z
identity: instruction-quality-20261217T170216-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

divisor-linguist Spec Review Mode is scope-bounded to artifacts that propose new or changed instruction files (.opencode agents/commands/skills/packs, AGENTS.md, internal/scaffold/assets/opencode/**/*.md mirrors). A tool-only OpenSpec change — e.g. fix-finale-fork-detection, whose impact list contains only TypeScript plugin source, tests, a spec-delta annotation, and CHANGELOG — produces zero Linguist findings and an APPROVE verdict. Watch the false-positive trap: the change's headline file lives under internal/scaffold/assets/opencode/plugins/uf-finale/index.ts, whose path prefix resembles the scaffold-mirror instruction category, but that category's glob matches only *.md; TypeScript plugin source is tool code, outside Linguist scope in both modes. Delta structure, classification, and seam-verification tasks belong to the Determinist; constitution alignment to the Guard.
