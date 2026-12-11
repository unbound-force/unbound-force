---
tag: ci-dependency-bumps
author: jay-flowers
category: gotcha
created_at: 2026-12-11T04:37:41Z
identity: ci-dependency-bumps-20261211T043741-jay-flowers
tier: draft
as_of: "unbound-force@4fc82862e71f04994ac0b3313f72bf58bceb57ab"
---

Dependabot bumps of a SHA-pinned reusable workflow used by a push-to-main-only job are unexercised by the PR's CI checks. When reviewing such a bump, confirm the pin resolves upstream (CI-002) and note the prior SHA as the rollback target, because a defect in the new version surfaces post-merge on main rather than in the PR's green checks.
