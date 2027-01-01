---
tag: scaffold
author: jay-flowers
category: context
created_at: 2026-12-26T22:19:24Z
identity: scaffold-20261226T221924-jay-flowers
tier: draft
as_of: "unbound-force@f1fd48eb2c3b0bcf81eb2c0c39787b5d9ec58f91"
evidence:
  - "internal/scaffold/customization_test.go"
  - "openspec/changes/init-retry-model-run/specs/scaffold/spec.md"
---

The code review of openspec/changes/init-retry-model-run (council correlation 92dab7d1, APPROVE WITH ADVISORIES) left two LOW follow-ups for whoever extends internal/scaffold/customization_test.go next: first, the withMaxAttempts/withCustomizationTimeout substitution helpers enforce their no-t.Parallel constraint only through a comment — adding t.Parallel to those tests or running with -parallel greater than 1 would race the package-level vars and the deadline test's shared TMPDIR; second, the staging-lifecycle fail-fast contract asserts modelRuns==1 only for repair-sidecar write failure and transport failure, so new lifecycle-failure tests (snapshotStaging symlink rejection, generateStock via ToolErrors) should also pin the attempt count to keep an environmental error from being silently retried as a check failure.
