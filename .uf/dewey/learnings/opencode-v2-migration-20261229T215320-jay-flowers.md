---
tag: opencode-v2-migration
author: jay-flowers
category: gotcha
created_at: 2026-12-29T21:53:20Z
identity: opencode-v2-migration-20261229T215320-jay-flowers
tier: draft
as_of: "unbound-force@d84a591cb644d93f06a5ccd9909e1614a31c91aa"
---

Gotcha: Speckit branch naming must be NNN-<name> without speckit/ prefix — AGENTS.md requires Speckit branches as NNN-<name> and uf_unleash_branch_gate rejects speckit/039- prefix as UNRECOGNIZED_BRANCH, blocking tier-routing verification. The create-new-feature.sh script incorrectly emits speckit/039-opencode-v2-migration while FEATURE_DIR strips the prefix (specs/039-...), causing spec.md Feature Branch field to diverge from actual git branch and plan.md/tasks.md. Fix by renaming branch with git branch -m to 039-opencode-v2-migration and editing spec.md line 3, so branch gate reports status ok with workflow_tier speckit and feature_dir specs/039-opencode-v2-migration/.
