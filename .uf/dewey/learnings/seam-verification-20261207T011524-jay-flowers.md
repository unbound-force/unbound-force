---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:15:24Z
identity: seam-verification-20261207T011524-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

A plugin-tool factory is dead code until the registry entry lands, and command prose naming an unregistered tool is an instruction to call something that does not exist. Pre-submit seam check for any change that adds createXxxTool factories: (1) run `node .opencode/lib/tool-inventory.ts --seams --base <merge-base> --json` — an empty seams list while the diff adds factories means nothing was registered; (2) grep every tool name the changed command prose mentions against the plugin registry (the object where sibling tools like post_feedback_replies map to factories) and against .opencode/test/ — a name that appears only in factory JSDoc and command prose is unregistered and untested. Observed on unbound-force PR 1402 (resolve-rejected-review-threads): three factories added at .opencode/plugins/uf-workflow/index.ts:4150-4219 with reviewThreadsDeps never invoked, zero registry entries, zero test references, while both changed commands instructed calls to resolve_accepted_review_threads / fetch_unresolved_thread_count / resolve_review_thread — and tasks.md 3.2 had already checked the DE-007 seam-verification box.
