---
tag: opencode-v2-port
author: jay-flowers
category: context
created_at: 2026-12-30T20:46:35Z
identity: opencode-v2-port-20261230T204635-jay-flowers
tier: draft
as_of: "unbound-force@08ef85d69433bbe90c2fa32f68fe937451ab3405"
evidence:
  - "openspec/changes/port-review-dispatch-v1-v2/tasks.md"
  - "openspec/changes/port-review-dispatch-v1-v2/specs/review-dispatch/spec.md"
  - "unbound-force#1853"
  - "unbound-force#1858"
  - "session: opsx/port-review-dispatch-v1-v2 2026-12-30"
---

Running a full /uf.review-council on the pinned OpenCode v2 binary from inside an automated session is blocked by the session permission envelope: copying the user-level model config (opencode.jsonc) into an isolated XDG prefix triggers a permission ask that parented child sessions cannot answer. Deferred from task 3.3 of the review-dispatch port (per the task's own provision: manual validation is enough per #1853 — #1858 adds the CI council run). Manual recipe for the human: npm install @opencode/cli@2.6.6 into an isolated prefix (proven in task 3.2), point XDG_CONFIG_HOME/XDG_DATA_HOME/XDG_CACHE_HOME at isolated dirs, copy the user opencode.jsonc into XDG_CONFIG_HOME/opencode/, cd into the repo, run /uf.review-council through the isolated binary, and keep the resulting .uf/artifacts/dispatch/<correlation>.json — it is stamped with opencode_version 2.6.6, so read_dispatch_artifact / consolidate_dispatch / field-outcomes attribute its runs to v2. Everything short of a real model run is covered by the v2 load probe (26 declared, 4 ported, 0 unported, 0 broken) and the fake-driven executor/artifact tests.
