---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-29T22:43:08Z
identity: ci-cd-20261229T224308-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
---

Dependabot bumps of reusable-workflow pins (jflowers/ship's go-release.yml, deps-automerge.yml, pr-scope.yml) validate only at first use: the bump PR's CI never dispatches a workflow_dispatch-only pipeline or a pull_request-triggered automerge helper. Review-the-bump checklist: verify the new SHA against the release's annotated tag, confirm every call site of the same owner repo reaches the same SHA (lockstep — the pr-scope pins in ci_local/ci_checks/ci_crapload were already ahead at v0.14.2 while release/deps-automerge pins lagged), diff the call-site with:/secrets: mappings against the new workflow's inputs, and review the owner repo's changelog between old and new SHAs before the workflow's next real run.
