---
tag: ci-supply-chain
author: jay-flowers
category: decision
created_at: 2026-12-31T20:17:13Z
identity: ci-supply-chain-20261231T201713-jay-flowers
tier: draft
as_of: "unbound-force@561dcc3a"
evidence:
  - "dewey:.github/workflows/ci_eval_council.yml"
  - "dewey:.github/workflows/ci_local.yml"
  - "learning/opencode-v2-migration-20261230T045526-jay-flowers"
---

Pinned-CLI CI legs should verify the registry provenance witness (npm view <pkg>@<exact-version> dist.integrity against a witnessed sha512 in workflow env) BEFORE the npm install step, not after it as the first OpenCode v2 leg in ci_local.yml's plugin-tests-v2 did. Verify-then-install rejects a republished registry artifact before any tarball enters the runner; post-install ordering lets the tampered package's install and postinstall scripts execute before the job can fail. Approved as a human decision on the spec review's MEDIUM supply-chain advisory for the council-v2 job in ci_eval_council.yml (openspec change phase-1-ci-full-review-council-run-under, task 2.1, spec 039 FR-014/FR-015); npm's install-time tarball-vs-manifest check stays the second link of the chain. Future pinned-CLI CI legs and container image tag pins should default to this order, and reviewers should not "fix" the order to match the older ci_local.yml leg.
