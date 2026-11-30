---
tag: review-scope
author: jay-flowers
category: pattern
created_at: 2026-11-30T16:05:28Z
identity: review-scope-20261130T160528-jay-flowers
tier: draft
as_of: "unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
---

Linguist spec-review scope boundary: an OpenSpec change whose subject matter concerns instruction files (e.g., warn-stale-agent-model-pins detects stale `model:` pins in `.opencode/agents/*.md` frontmatter) but whose proposed deltas are Go implementation only does not activate Instruction Quality scope. Read-only detection of instruction-file drift is not a modification of instruction prose — the Linguist produces no findings and approves, while spec structural compliance (MP-014 allocation headers, FR id lines, fail-open contracts, shared-helper extraction) belongs to the Determinist and Guard. In iteration-2 verify loops, subject-matter adjacency to instruction files plus applied fixes from other personas' findings must not pull the Linguist into re-reviewing those domains.
