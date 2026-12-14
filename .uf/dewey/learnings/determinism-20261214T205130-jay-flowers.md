---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-14T20:51:30Z
identity: determinism-20261214T205130-jay-flowers
tier: draft
as_of: "unbound-force@4bb477bbc05e89d8136c47ae8ea4fb681e6e8e97"
---

Scaffolded instruction that gates guardrails on a mechanical environment fact implements a runtime existence check in prose. uf.run-pipeline-plan's rewritten PR-targeting guardrail correctly defers fork detection to uf_finale_pr_context (isFork/forkParent), but the same change added a prose "uf repository only" condition keyed on internal/scaffold/assets/ presence — the same class of environment detection left for every executing agent to re-derive, and already mis-read ("in the uf repository itself" vs the directory condition, which disagree for uf forks). A tool-returned applicability boolean (or a field on an existing context tool's envelope) removes the interpretive gap; keep one decision-point example in the prose per DE-002, and give the extraction a DE-007 three-layer seam task with the negative test proving the value is tool-derived.
