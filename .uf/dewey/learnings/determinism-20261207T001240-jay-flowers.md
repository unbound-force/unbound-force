---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:12:40Z
identity: determinism-20261207T001240-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

A tasks.md seam-verification task marked [x] is a claim, not evidence of DE-007 completion. Verify against the seam inventory and the test tree: run `node .opencode/lib/tool-inventory.ts --seams --base <merge-base> --json` (an empty list for a diff that adds tool factories means the registration seam is absent — the factories have no server() call sites) and grep .opencode/test for the new factory and lib-export names (zero references means no registration-surface, output-shape, or round-trip tests). PR 1402 shipped three tool factories with zero registration call sites and zero TypeScript test references while tasks.md 3.2 claimed registration surface, documented output shape, and write→read round-trips verified — the Go mirror's tests covered only the Go helper that no cmd/ wiring ever reached. Mirror-code tests (Go) do not verify the seams of the runtime path (TS plugin tools) the commands actually prescribe.
