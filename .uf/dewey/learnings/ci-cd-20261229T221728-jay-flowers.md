---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-29T22:17:28Z
identity: ci-cd-20261229T221728-jay-flowers
tier: draft
as_of: "unbound-force@feae5c037b390c4d6b698fb0b2bd8696f8ce30c0"
---

Bumping a SHA-pinned reusable workflow can silently invalidate adjacent consumer comments that describe the pinned workflow's behavior. The pin diff never shows those comments, so grep the pinned workflow's callers for comments restating its logic (skip conditions, defaults, outputs) and update them in the same PR. Example: unbound-force PR #1860 bumped jflowers/ship pr-scope.yml v0.13.0 -> v0.14.2, whose toolkit_paths default gained .uf/schemas/, leaving 'all under .opencode/' comments stale in ci_checks.yml and ci_local.yml.
