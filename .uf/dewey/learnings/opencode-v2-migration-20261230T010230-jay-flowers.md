---
tag: opencode-v2-migration
author: jay-flowers
category: gotcha
created_at: 2026-12-30T01:02:30Z
identity: opencode-v2-migration-20261230T010230-jay-flowers
tier: draft
as_of: "unbound-force@a068179f092c0e2fe89edb4f065de1c1f388b07b"
---

OpenCode v2 (pinned @opencode/plugin 2.6.6) `session.context` has no server-side window/limit parameter: a v1-envelope probe adapter built over it fetches the full transcript on every poll and must slice client-side, making each activity poll O(transcript) — the v1 client's server-side `limit` query has no v2 equivalent. invoke-agent's createV2ProbeClient documents the trade-off; plan a caching or incremental-read strategy (or upstream windowing) before porting the remaining review plugins, and state per-poll cost in the adapter comment as it does.
