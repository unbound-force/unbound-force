---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-06T22:27:36Z
identity: determinism-20261206T222736-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

Spec Review Mode determinism check for tool-internal changes: an OpenSpec change that narrows or modifies logic inside an existing executable tool — like refuseSymlinkedArtifactParents in .opencode/lib/feedback-replies.ts — without altering its registration surface, documented output shape, or write→read round-trips creates no new seams, so DE-007's seam-verification task requirement does not trigger; it applies to prose→tool migrations that bind a prose procedure to a tool contract. The spec-mode review then reduces to three checks: the modified procedure is classified mechanical and stays tool-owned (design decisions plus the proposal's Principle VI assessment), behavioral tests for the new boundary are tasked, and exact verification commands (make plugin-test / make check) are stated. Evidence pattern: tool-inventory --seams returns [] against the merge base for the spec-only diff, and the tool's three seam layers were verified green in the original extraction increment (extract-feedback-triage-artifact-tool task 1.6: "tool-inventory.ts --seams reports no missing layer").
