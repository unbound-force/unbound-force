---
tag: documentation-gate
author: jay-flowers
category: context
created_at: 2026-12-19T23:38:12Z
identity: documentation-gate-20261219T233812-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

The remove-website-rule-from-constitution change removes the org constitution's Cross-Repo Documentation bullet (a GitHub issue in unbound-force/website for user-facing changes) from both .specify/memory/constitution.md and the embedded scaffold mirror; uf doctor's stale-website-rule advisory (DR-FR-001) now flags deployed constitutions that still carry it. Prior learnings citing that rule as an active MUST gate — documentation-20261110T203028, documentation-20261024T160645, issue-triage-20261102T021343, issue-triage-20261102T014944, issue-triage-20261102T001327 — describe the pre-change state for this repo and must not be applied unchanged after merge. The AGENTS.md documentation gate (an in-repo docs issue for user-facing changes before PR merge) is a separate rule and remains fully in force; only the cross-repo website-repo requirement is retired.
