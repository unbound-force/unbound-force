---
tag: ci-observability
author: jay-flowers
category: gotcha
created_at: 2026-12-30T04:09:14Z
identity: ci-observability-20261230T040914-jay-flowers
tier: draft
as_of: "unbound-force@79ab34ff7cde326b1bb7dfaf02a8d97a7df6ce1b"
---

A settle deadline checked only between polls is unenforceable: any single spawnSync invocation without a `timeout` option can hang past the deadline and strand a required CI check until the runner's 360-minute default job timeout. Give each poll a spawnSync timeout (plus killSignal) so a timed-out call counts as one more non-settled poll and the loop's own deadline path — with its full diagnostics — takes over.
