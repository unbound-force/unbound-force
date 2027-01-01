---
tag: openspec-validation
author: jay-flowers
category: gotcha
created_at: 2026-12-19T23:59:10Z
identity: openspec-validation-20261219T235910-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

On the opsx/remove-website-rule-from-constitution change (2026-12-19), openspec 1.14.1 strict validation (`openspec validate <change> --type change --strict`) rejects `.openspec.yaml` files carrying the `originating_issue` key that AGENTS.md documents as the convention for threading a GitHub issue number through to the PR body — the 1.14.1 schema knows only schema, created, goal, affected_areas, initiative, skip_specs, and retire_capabilities. The issue linkage survives the removal anyway: on a branch routed by /uf.unleash tier routing, the route decision's recorded issue_number (branch-scoped checkpoint state under .uf/progress/<key>/uf.unleash.json) takes precedence over .openspec.yaml, and /uf.finale reads it from there; the change's proposal.md also carries the Closes reference. Roughly 13 other active openspec changes in the repo carry the key and will fail strict validation until either AGENTS.md is amended or the openspec schema grows the key — a governance decision flagged for follow-up, not to be fixed piecemeal inside a feature change.
