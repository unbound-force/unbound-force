---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-20T01:47:26Z
identity: review-dispatch-20261220T014726-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

OpenCode hosts load .opencode/plugins TypeScript at host start and do not hot-reload working-tree edits, while .uf policy data files (review-matrix.yaml, reviewer-capabilities.yaml) are read fresh on every call. During the review-matrix-source-of-truth change the code-review dispatch was therefore planned by pre-change plugin code: divisor-testing arrived via the old host-fallback path instead of the new not-in-matrix gate, and the stale-entry advisories carried the pre-change wording. A stateless plan_review_dispatch probe (one discovered agent, one changed file) discriminated old versus new code in seconds — the loaded code returned scope-miss plus old advisory wording where the new code returns not-in-matrix. Consequence: a just-changed dispatch gate cannot be exercised by a real dispatch inside the same host session; the fixture suite carries that verification, and only a fresh host picks up the change. Probe before trusting dispatch behavior mid-change.
