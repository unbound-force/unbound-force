---
tag: scaffold-sync
author: jay-flowers
category: gotcha
created_at: 2026-12-15T19:29:28Z
identity: scaffold-sync-20261215T192928-jay-flowers
tier: draft
as_of: "unbound-force@c6dcf7c7b632f62633b487e02f66cfc8108cbaa6"
---

Scaffold drift sync requires byte-identical mirrors: every change to internal/scaffold/assets/opencode/commands/ must be replicated to .opencode/commands/ or TestEmbeddedAssets_MatchSource fails. For the $ARGUMENTS fix this meant 14 files (7 commands × 2 locations) changed together. Verifying with go test ./internal/scaffold -run TestEmbeddedAssets catches drift, while full make check's TestStealthInit failure is environmental (missing specify binary) and pre-existing on main.
