---
tag: scaffold-migration
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:38:09Z
identity: scaffold-migration-20261219T233809-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

Sticky-template migration in unbound-force: assets protected by isNeverOverwrite (for example .specify/memory/constitution.md) are user-owned once scaffolded and survive even `uf init --force`, so a template fix never reaches already-scaffolded repos. The migration path is a `uf doctor` advisory: Severity Warn, never Fail (exit-code neutral so CI pipelines gating on doctor failures stay green), fail-open on unreadable or oversized content (stat gate plus byte cap plus post-read bound), reads through the injected ReadFile seam with a nil fallback, and an InstallHint naming a hand remedy — never a command that auto-mutates the user-owned file. Precedents: checkStaleAgentModelPins, checkOpencodeGitignoreVisibility, and checkStaleWebsiteRule (DR-FR-001, which flags deployed constitutions still carrying the removed Cross-Repo Documentation bullet).
