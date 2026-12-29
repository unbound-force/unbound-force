---
tag: opencode-v2-migration
author: jay-flowers
category: gotcha
created_at: 2026-12-29T21:53:21Z
identity: opencode-v2-migration-20261229T215321-jay-flowers
tier: draft
as_of: "unbound-force@d84a591cb644d93f06a5ccd9909e1614a31c91aa"
---

Review insight: Parallel markers [P] in tasks.md must respect file ownership — AGENTS.md defines [P] as different files, no dependencies. Marking T009+T010 both [P] on .opencode/lib/agent-executor.ts, T022/T023/T024 all [P] on .opencode/plugins/uf-finale/index.ts, and T039/T041 both [P] on .github/workflows/ci_local.yml causes merge conflicts when workers dispatch per [P]. Review council flagged this as MEDIUM act-now; fix by keeping only sequential or different-file tasks as [P]. Similarly, data-model field proven_on as enum<2.6.6,2.7.0> rejects next pin bump to 2.7.1+ — type it as string with ^2.\d+.\d+$ pattern and note R1-R6/R7 provenance separately.
