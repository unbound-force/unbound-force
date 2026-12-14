---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-14T20:51:32Z
identity: instruction-quality-20261214T205132-jay-flowers
tier: draft
as_of: "unbound-force@4bb477bbc05e89d8136c47ae8ea4fb681e6e8e97"
---

When an orchestrator command restates a delegated command's human gate, describe the gate's actual shape, not its recommended outcome — read the delegated command file before writing the restatement. /uf.finale's fork gate asks the human to choose between the upstream parent and the fork origin (uf.finale.md step 6a); uf.run-pipeline-plan's PR-targeting guardrail described it as "asking the human to confirm the target" and restated a single default in the delegation prompt, biasing the delegated child (and any orchestrator-side pause-relay of the gate) against offering the fork-origin option.
