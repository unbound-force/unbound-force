---
tag: scaffold
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:29:24Z
identity: scaffold-20261206T232924-jay-flowers
tier: draft
as_of: "unbound-force@c246a40fbd2d202010617707705c883505ba0612"
---

Adding an always-deployed asset to internal/scaffold/assets (e.g. .opencode/lib/report-recovery.ts) shifts the uf init file-count window in TestRunInit_FreshDir (cmd/unbound-force/main_test.go): base = total embedded assets − 1 devcontainer − 4 activation-gated plugin sources, window = [base, base+4]. The scaffold inventory/drift tests pin the exact asset list, but the CLI-level window is a hand-maintained range, and a green CI run never exercises its upper bound because review plugin activation (Node/npm/OpenCode present plus install/probe success) does not happen on CI runners — a missed bump fails only on developer machines where activation materializes all four gated plugins (count = base+4). When a change adds a deployed asset, bump the window and its comment arithmetic in the same change and verify on an activation-capable machine; report-recovery.ts missed this and broke the test on main at count 91 while CI stayed green.
