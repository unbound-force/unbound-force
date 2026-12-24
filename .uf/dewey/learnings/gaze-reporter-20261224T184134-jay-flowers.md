---
tag: gaze-reporter
author: jay-flowers
category: gotcha
created_at: 2026-12-24T18:41:34Z
identity: gaze-reporter-20261224T184134-jay-flowers
tier: draft
as_of: "unbound-force@13c7371b4e3936427318bff25ae35cd9dc02d193"
---

From a nested opencode session (subagent depth 1), the Task tool cannot spawn the gaze-reporter agent for review-council Phase 1b Gaze quality analysis — it fails with "Subagent depth limit reached (1)". The gaze CLI itself is a sufficient substitute: gaze report ./... --format=markdown renders the full informational report (CRAP summary, top offenders, quadrant distribution, quality, classification, health) directly without needing an external --ai adapter, and passing --coverprofile=coverage.out with an existing profile skips the internal go test run entirely (minutes saved). Used for the code review of opsx/review-pr-ci-gaze-report (2026-12-24): the local full report (608 functions, avg CRAP 5.8, CRAPload 28) proved the diff's TypeScript/test-file changes left every top CRAP offender (Run, merge, configureOpencodeJSON — all pre-existing) untouched, which fed the review context as informational baseline.
