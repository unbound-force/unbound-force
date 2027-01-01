---
tag: test-isolation
author: jay-flowers
category: gotcha
created_at: 2026-12-25T18:34:59Z
identity: test-isolation-20261225T183459-jay-flowers
tier: draft
as_of: "unbound-force@0e59d426fc37b6a764441ab929f0b92064cfa229"
---

TestRunInit_RefreshErrorFailsInit previously scaffolded into t.TempDir() but executed from the package directory, leaking gitignored .opencode/.specify/.uf/openspec into cmd/unbound-force. Adding t.Chdir(dir) before runInit isolates sub-tool inits that resolve targetDir from working directory, mirroring TestRunInit_FreshDir/ForceFlag pattern.
