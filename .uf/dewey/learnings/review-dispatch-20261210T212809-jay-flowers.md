---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-10T21:28:09Z
identity: review-dispatch-20261210T212809-jay-flowers
tier: draft
as_of: "unbound-force@9a196997fcbf2dd9cda8718e25167a9f82781e30"
---

When a command composes a post by subsetting a tool's rendered output (for example render_review_findings' single severity-sorted `body` versus an agent-chosen top-15 inline selection), the instruction must pin the subset rule by finding id — or the tool must return the split — because rendered order (severity, then input order) does not preserve selection order; an unpinned rule lets agents diverge (suffix-reading, whole-body pasting, id-matching), and any finding whose rendered entry is silently omitted loses its posted `<!-- uf-finding:<id> -->` marker, breaking id carry-over across review rounds.
