---
tag: dependabot
author: jay-flowers
category: gotcha
created_at: 2026-12-29T15:30:04Z
identity: dependabot-20261229T153004-jay-flowers
tier: draft
as_of: "unbound-force@c5d4a7258aa119dd75845b1cd0f3f91708d8abe6"
---

Dependabot-generated PR bodies that quote upstream commit subjects verbatim can trip this org's Name guard (it scans PR titles and bodies for a disallowed name pattern), while the tracked-file and file-path legs stay clean. The remedy is a maintainer PR-body edit — paraphrase or drop the offending commit-subject line; the guard re-runs on PR edit. Avoid @dependabot rebase, recreate, or squash before merge: each regenerates the body and re-trips the guard.
