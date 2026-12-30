---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-30T03:27:25Z
identity: ci-cd-20261230T032725-jay-flowers
tier: draft
as_of: "unbound-force@58dcd93803a1627d207bc12d9201ee4c1879336c"
evidence:
  - ".opencode/lib/plugin-load-check.ts"
  - ".uf/artifacts/dispatch/7b810cff-7a90-434b-9cb1-d9a86e28a873.json"
---

A CI probe that polls a service-backed CLI must bound every spawn, not just the loop. A settle deadline checked between spawnSync calls can never fire while one spawn is stuck, so a wedged service stalls the job to the platform's default timeout (GitHub: 360 minutes) instead of the probe's own fail-closed exit. Pass spawnSync's timeout option — a timeout kill sets result.error, which the probe's existing error funneling already carries into settle diagnostics, so a hang degrades to the could-not-run exit path with no new error handling.
