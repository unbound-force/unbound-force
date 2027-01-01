---
tag: uf-unleash
author: jay-flowers
category: pattern
created_at: 2026-12-26T22:19:21Z
identity: uf-unleash-20261226T221921-jay-flowers
tier: draft
as_of: "unbound-force@f1fd48eb2c3b0bcf81eb2c0c39787b5d9ec58f91"
evidence:
  - "openspec/changes/init-retry-model-run/"
  - ".opencode/commands/uf.unleash.md"
---

When /uf.unleash resumes on a stacked OpenSpec branch whose local upstream/main ref equals the branch HEAD, capture_review_diff resolves base=upstream/main and reports mode "base" with head_sha equal to the base sha while the working tree carries uncommitted implementation work. The correct immutable input context is then the uncommitted-local path — kind local with uncommitted true and pr_number null — so the council reviews exactly the working-tree change plus untracked feature-dir files instead of the full stack of commits sitting against a stale origin/main ref. Checking "HEAD equals the base SHA and the tree is dirty" before dispatching keeps the review scope faithful to the active change; in the init-retry-model-run review this scoped 7 Divisor reviewers to a 2196-line diff instead of 132 commits.
