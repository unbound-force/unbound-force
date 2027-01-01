---
tag: crapload
author: jay-flowers
category: pattern
created_at: 2026-12-27T20:21:06Z
identity: crapload-20261227T202106-jay-flowers
tier: draft
as_of: "unbound-force@e2d69cf22c7ec730f8e56d3a8effeaf0992b0ea1"
evidence:
  - "internal/scaffold/customization.go"
  - ".github/workflows/ci_local.yml"
---

To check whether a small Go change moves a repository's CRAPload count (functions with CRAP >= 15), a baseline worktree run is unnecessary: count the cyclomatic-complexity delta on the exact diff and compare it to the pre-branch complexity of the touched functions. For the init-keep-speckit-files change, compareLock gained three branches (complexity 15 to 18), which kept it inside the >= 15 set it already occupied (CRAP about 15.1 to 18.15 at roughly 91 percent coverage), so CRAPload stayed 30 and GazeCRAPload stayed 12 — both exactly at the ci_local gaze-ai-report thresholds (max-crapload 30, max-gaze-crapload 12) — and no new function entered the set.
