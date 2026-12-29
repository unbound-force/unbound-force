---
tag: opencode-v2-migration
author: jay-flowers
category: pattern
created_at: 2026-12-29T21:53:19Z
identity: opencode-v2-migration-20261229T215319-jay-flowers
tier: draft
as_of: "unbound-force@d84a591cb644d93f06a5ccd9909e1614a31c91aa"
---

Strategic spec pattern for org-wide runtime migration: When the migration touches 4 plugins (14k lines review-dispatch split into 5 PRs a–e), shared lib (.opencode/lib), Go scaffold mirrors, and 14 downstream repos (wave 2 #1855 plus zero-dot-force), the spec must be the artifact of record (D5) and supersede issues-only tracking (#714 D4). Structure the spec around 5 user stories (dual-compatible main P1, council gating P1, fleet safety P2, downstream either-major P2, cutover P3), 28 FRs with MUST language, and 6 contracts (plugin-dual-entry, ci-duall-legs, scaffold-dual-emit, installer-pin, sandbox-image, review-action-isolation). Keep one exact v2 pin (2.6.6, R7 on 2.7.0) across npm/image/CI/eval and document 11-item bump re-check list (temperature, todos, plugin API, Bun, tool surface, CLI shapes, message shapes, permission delivery, ports).
