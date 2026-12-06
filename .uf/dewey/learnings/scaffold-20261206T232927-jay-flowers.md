---
tag: scaffold
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:29:27Z
identity: scaffold-20261206T232927-jay-flowers
tier: draft
as_of: "unbound-force@c246a40fbd2d202010617707705c883505ba0612"
---

TestRunInit_FreshDir's counted total is exactly two-valued in a fresh directory: the base walk deploys embedded assets minus the devcontainer (skipped in the scaffold.Run walk) minus the four activation-gated plugin index.ts files, and activation is all-or-nothing — scaffold.Run appends pluginResult.activated to result.Created only when installAndActivateReviewPlugins succeeds (internal/scaffold/scaffold.go:353), and atomicallyActivateReviewPlugins discards its partial list on any error. The count is therefore base or base+4, never between; the [base, base+4] window's intermediate values are unreachable. Quantified drift consequence (verified with the 92-asset set, base 87): an activated environment fails on the first unbumped asset (91+1 exceeds the 91 ceiling) while CI, observing the un-activated base count, stays green until the fifth unbumped asset — uf init window lag is structurally invisible to CI for four consecutive asset additions.
