---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:47:16Z
identity: determinism-20261207T014716-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

When a tasks.md item pins a helper's file location (PR 1402 task 3.1 pinned internal/reviewthreads/resolve.go as the "single path") but the runtime consumer is a different surface (the OpenCode plugin host), the extraction can ship as three implementations of one procedure: a Go twin with 175 lines of tests and zero importers, a TypeScript lib whose plugin tool factories are never added to the registration map, and live command prose calling the unregistered tools — with the seam-verification task (3.2) already checked [x] and coverage-gate.json green on the dead twin. The tell is mechanical and takes two greps: (1) importers of the pinned location (PR 1402: none outside the package), and (2) call sites of any new create*Tool factories (PR 1402: zero, vs createPostFeedbackRepliesTool invoked at .opencode/plugins/uf-workflow/index.ts:9150). Run tool-inventory --seams alongside: an empty seams result next to newly added factories means the tools are ghosts and the commands reference tools that do not exist at runtime.
