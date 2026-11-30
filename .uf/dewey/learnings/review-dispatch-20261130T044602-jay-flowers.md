---
tag: review-dispatch
author: jay-flowers
category: pattern
created_at: 2026-11-30T04:46:02Z
identity: review-dispatch-20261130T044602-jay-flowers
tier: draft
as_of: "unbound-force@d5ff152c1a70a9f0de0ed387bb974882b306ec5d"
---

When reviewing a bump of a SHA-pinned reusable workflow, split the verification by trigger and check what the PR's own check list proves. On unbound-force PR #1284 (ship v0.10.0 -> v0.12.0 for go-release.yml and deps-automerge.yml), the `pull_request`-triggered deps-automerge.yml was genuinely exercised pre-merge — the check list carried `automerge / Auto-merge` = SUCCESS from the PR merge ref — which is real evidence for that half of the bump. The `workflow_dispatch`-only go-release.yml had zero pre-merge execution, so its contract rested only on static caller invariants: unchanged `with:` inputs, all six mapped secrets, unchanged job permissions, and the repo's own guard test (internal/homebrew/workflow_test.go, which ran because workflows fall inside the PR-scope `code` bucket — `Build and Test` reported SUCCESS rather than skipped). Before claiming a caller is validated, confirm the guard test actually ran instead of being skipped by the workflow scope gate.
