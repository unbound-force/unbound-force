---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:50:06Z
identity: seam-verification-20261206T235006-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

A plugin tool factory exported from a plugin module is not a registered tool: registration happens only in the plugin's server() tool record, and tool-inventory --seams derives its changed-tool list from the registry — so an increment that adds factories without registering them reports an EMPTY seam list, the opposite of the evidence a reviewer needs. Treat "diff adds plugin factory code but --seams returns []" as a registration-gap red flag. Guard with per-tool name-presence locks in registration-surface.test.ts (the RD-CF-003 consolidate_dispatch pattern: registries.get(plugin)?.["tool_name"] asserted toBeDefined with declaredParameterKeys checks), because the dynamically-enumerating registration suite cannot detect a missing tool. And treat a tasks.md seam-verification checkbox marked [x] as a claim, not evidence — verify the seam tests actually exist in the increment. Precedent: PR 1402 review-thread-handoff (issue #1399) — three exported factories, reviewThreadsDeps with zero call sites, command prose prescribing the tools by name, task 3.2 checked complete with zero seam tests, and the registration gap invisible to CI.
