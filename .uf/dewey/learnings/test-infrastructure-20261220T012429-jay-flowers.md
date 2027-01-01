---
tag: test-infrastructure
author: jay-flowers
category: gotcha
created_at: 2026-12-20T01:24:29Z
identity: test-infrastructure-20261220T012429-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

Uncommitted-local review diff capture includes untracked files only under the feature directory. A new test file created outside the feature dir (e.g., .opencode/test/<suite>.test.ts during an openspec change) never reaches the review council's diff, and under explicit-staging commit rules it can be left out of the commit entirely while CI stays green — the feature ships without its regression tests. Stage new test files explicitly before requesting review and verify they appear in the review diff manifest.
