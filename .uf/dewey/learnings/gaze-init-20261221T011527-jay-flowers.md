---
tag: gaze-init
author: jay-flowers
category: gotcha
created_at: 2026-12-21T01:15:27Z
identity: gaze-init-20261221T011527-jay-flowers
tier: draft
as_of: "unbound-force@89aa2bc62d7eaade6d383cc6b4ba1a1047ae3283"
---

When exercising uf init end-to-end on a machine with gaze installed, gaze runs as a uf init sub-tool and afterwards rewrites .uf/review-matrix.yaml (it substitutes divisor-gaze-testing for divisor-testing in the advisor lists) and appends a divisor-gaze-testing entry to .uf/reviewer-capabilities.yaml. This is gaze's own tooling sync, not a bug in the specs/038 init merge: the UF merge correctly reported "skipped superseded: divisor-testing -> [code]" on a second init run because gaze-testing supersedes testing for code review. E2e exercises that need a stable matrix must pin setup.tools.<name>.method: skip entries (dewey, replicator, specify, openspec, gaze) in .uf/config.yaml before running uf init. Observed on branch 038-merge-shipped-reviewers-into-matrix, 2026-12-21.
