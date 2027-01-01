---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-26T22:19:20Z
identity: review-dispatch-20261226T221920-jay-flowers
tier: draft
as_of: "unbound-force@f1fd48eb2c3b0bcf81eb2c0c39787b5d9ec58f91"
evidence:
  - ".opencode/commands/uf.review-council.md"
  - "internal/scaffold/customization_refresh.go"
---

In a parented child session running /uf.unleash Step 6, the review council's Phase 1b cannot delegate to the gaze-reporter agent: the Task tool fails with "Subagent depth limit reached (1)" because the session itself is already a spawned child. The working fallback, matching the phase's conditional-and-informational contract, is to run the Gaze CLI directly — gaze report ./... --format=markdown --coverprofile=coverage.out (coverage.out already exists after make check) — and pass the verbatim report through dispatch_review_runs' review_context. The gaze_ci_report slot must stay unused here: it is reserved for CI check-run reports with fetch_gaze_ci_report provenance, and fabricating that provenance for a locally generated report would misbind it.
