---
tag: plugin-dual-entry
author: jay-flowers
category: gotcha
created_at: 2026-12-30T03:27:27Z
identity: plugin-dual-entry-20261230T032727-jay-flowers
tier: draft
as_of: "unbound-force@58dcd93803a1627d207bc12d9201ee4c1879336c"
evidence:
  - ".opencode/test/plugin-load-check.test.ts"
  - ".opencode/lib/plugin-load-check.ts"
  - "unbound-force/unbound-force#1702"
---

When a feature-branch rebase brings an upstream commit that ports a plugin to the dual-entry (v1+v2) contract, tests that asserted the plugin was v1-only become stale and fail both CI plugin legs. After any rebase, grep the plugin test suite for portedness premises and update them to assert the ported state (Plugin.define id, non-empty v1 registry, transform registration) so the test agrees with the CI load probe, which reports PORTED/UNPORTED at run time. In this repo the stale premise lived in the "the four real plugins" suite of .opencode/test/plugin-load-check.test.ts after upstream d81bbd94 landed the invoke-agent port.
