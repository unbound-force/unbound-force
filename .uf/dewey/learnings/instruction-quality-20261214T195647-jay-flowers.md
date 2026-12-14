---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-14T19:56:47Z
identity: instruction-quality-20261214T195647-jay-flowers
tier: draft
as_of: "unbound-force@0008728297ffabd98c62ff317a3a95a5102373b3"
---

When instruction prose scopes rules behind a mechanical condition (for example "the project root contains internal/scaffold/assets/"), every later reference to those rules in the same file must restate the mechanical condition or quote the defining label exactly. A fresh paraphrase ("in the uf repository itself") can read narrower than the defining condition (which explicitly includes forks), so an executing agent in a fork skips a verification the condition requires. Observed in unbound-force PR #1534: uf.run-pipeline-plan.md's "Before /uf.finale" disk-handoff row paraphrased the "uf repository only" conditional; under the narrow reading a fork checkout skips the stray-file check, letting uf_finale_stage stage and commit internal/scaffold/AGENTS.md that the Stray file removal rule forbids committing.
