---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:29:07Z
identity: seam-verification-20261207T012907-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

A plugin-suite statements-coverage floor cannot detect a new .opencode/lib module that no test imports, and an empty seam inventory does not mean a change is seam-clean. On PR 1402 (unbound-force), a 439-line production module (.opencode/lib/review-threads.ts) shipped with zero test references while the 94% floor stayed green (coverage only measures files the test run loads), its tasks.md DE-007 seam-verification task was checked [x] with only the Go twin tested, and three tool factories were exported from the plugin index but never registered in server() — so `node .opencode/lib/tool-inventory.ts --seams --base <merge-base> --json` returned [] (it lists registered tools; defined is not registered) while both commands instructed agents to call the unregistered tool names. Reliable pre-merge checks: grep .opencode/test/ for the new module name; run the seam inventory AND cross-check an empty result against factories added in the diff; verify a checked seam-verification task against actual test files, not the twin runtime's suite.
