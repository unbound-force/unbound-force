---
tag: instruction-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-14T20:51:31Z
identity: instruction-quality-20261214T205131-jay-flowers
tier: draft
as_of: "unbound-force@4bb477bbc05e89d8136c47ae8ea4fb681e6e8e97"
---

When an instruction file gates a guardrail on a mechanical condition (e.g., "the project root contains internal/scaffold/assets/"), every cross-reference to that guardrail elsewhere in the file must restate the mechanical condition or explicitly defer to it. A named-repo paraphrase ("in the uf repository itself") silently narrows the condition — excluding forks it includes — and the two phrasings diverge at edit time. In uf.run-pipeline-plan (PR #1534), the "Before /uf.finale" handoff row and the "uf repository only" guardrail block stated one condition two ways, letting a fork-of-uf orchestrator skip the stray-file check that keeps internal/scaffold/AGENTS.md out of commits.
