---
tag: instruction-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-14T19:56:48Z
identity: instruction-quality-20261214T195648-jay-flowers
tier: draft
as_of: "unbound-force@0008728297ffabd98c62ff317a3a95a5102373b3"
---

An orchestrator-level guardrail that restates a delegated command's human gate must match the gate's actual shape. In unbound-force PR #1534, uf.run-pipeline-plan.md's rewritten PR-targeting guardrail said "the PR targets the fork parent ... /uf.finale asks the human to confirm the target on a fork", but uf.finale.md's gate is an open question: "If isFork, ask user where to target (upstream parent or fork origin)". Presenting the default outcome as an unconditional MUST and the gate as a "confirmation" makes a legitimate human choice (fork origin as PR target) read as a guardrail violation. When instruction prose describes another artifact's gate, enumerate that artifact's actual options rather than summarizing them as confirmation of a default.
