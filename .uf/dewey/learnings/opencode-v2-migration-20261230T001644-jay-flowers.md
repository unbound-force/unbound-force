---
tag: opencode-v2-migration
author: jay-flowers
category: gotcha
created_at: 2026-12-30T00:16:44Z
identity: opencode-v2-migration-20261230T001644-jay-flowers
tier: draft
as_of: "unbound-force@e4074108a1eef82e01dfc4393c69fe4c5550fa54"
---

When a dual-runtime plugin port tightens an input's acceptance criteria (e.g. confining invoke_agent's promptFile to the project root), the tool's parameter description must be updated in the same change: the description is the model-facing contract, and enforcement that contradicts it turns documented usage into a runtime failure. Before shipping the tightening, check whether sibling tools in the same family still demonstrate the now-rejected pattern — build_review_prompts writes prompt files under /tmp/opencode and review-dispatch's own diff_path validation explicitly allows tmpdir() and /tmp, so a model following both conventions reasonably hands invoke_agent a /tmp promptFile that the new confinement rejects.
