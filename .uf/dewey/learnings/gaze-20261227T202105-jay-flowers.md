---
tag: gaze
author: jay-flowers
category: gotcha
created_at: 2026-12-27T20:21:05Z
identity: gaze-20261227T202105-jay-flowers
tier: draft
as_of: "unbound-force@e2d69cf22c7ec730f8e56d3a8effeaf0992b0ea1"
evidence:
  - ".gaze/baseline.json"
  - "Makefile"
  - ".github/workflows/ci_crapload.yml"
---

The tracked .gaze/baseline.json in unbound-force/unbound-force embeds absolute file paths from the checkout that generated it (a different machine's root), so gaze refuses local baseline comparisons with an exit-1 guard ("N baseline entries use absolute paths outside the current module ... Regenerate the baseline"). make crapload-check fails the same way on every branch: classify that failure pre-existing, never regenerate the baseline on a feature branch (it is a tracked quality-governance artifact and regenerating it resets CRAP regression tracking), and verify the CRAP impact of a small change instead by counting the cyclomatic-complexity delta on the exact diff against the merge base.
