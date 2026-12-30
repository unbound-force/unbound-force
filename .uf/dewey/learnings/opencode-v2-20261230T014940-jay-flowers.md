---
tag: opencode-v2
author: jay-flowers
category: gotcha
created_at: 2026-12-30T01:49:40Z
identity: opencode-v2-20261230T014940-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
evidence:
  - ".opencode/lib/plugin-load-check.ts"
  - ".github/workflows/ci_local.yml"
---

Local runs of the OpenCode v2 plugin load check (.opencode/lib/plugin-load-check.ts, the plugin-tests-v2 job's probe) fail with exit 2 and "unrecognized plugin list output: \"\"" when a stale opencode v2 `serve --service` process from an earlier probe session still holds the managed service port the fresh CLI computes for the checkout (49374 on this repo). The CLI writes its port-in-use boot error to stderr and nothing to stdout, so the probe fails closed on output-shape drift before the settle loop can retry. Fix: walk your own PPID chain first to identify your live host, then with ps + `ss -tlnp` kill only the stale service holding the port — other concurrent v2 services on different ports (other repos' probes) must be left alone. The plugin-tests-v2 CI job cannot hit this: fresh runner plus its `if: always()` pkill step. The probe's own stopBackgroundService only cleans the XDG dir it was given, so a probe whose scratch XDG dir was removed leaks the daemonized service.
