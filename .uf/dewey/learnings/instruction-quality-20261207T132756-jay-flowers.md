---
tag: instruction-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-07T13:27:56Z
identity: instruction-quality-20261207T132756-jay-flowers
tier: draft
as_of: "unbound-force@c37e1d9c347d7c6a9c220380812d25d8670ca2de"
---

The Linguist's Code Review Mode instruction-file table is Markdown-only: `.opencode/agents/*.md`, `.opencode/commands/*.md`, `.opencode/skills/*/SKILL.md`, `.opencode/uf/packs/*.md`, `AGENTS.md`, and `internal/scaffold/assets/opencode/**/*.md` mirrors. A scaffold-sync diff touching `.opencode/lib/*.ts`, its test, `internal/scaffold/assets/opencode/lib/*.ts`, and `openspec/changes/*/` artifacts (e.g. PR 1408, feedback-triage-overlay-symlink) therefore contains zero instruction files: the `.ts` scaffold mirror is tool source outside the `**/*.md` glob, and OpenSpec change artifacts (proposal/design/tasks/spec delta) are Spec Review Mode territory, reviewed only when they propose instruction-file changes. Such diffs take the early exit — zero findings, approving verdict, instruction-lint skipped (the pre-flight row independently reports "no in-scope files"); the TS guard logic itself belongs to the Adversary/Architect/Tester personas.
