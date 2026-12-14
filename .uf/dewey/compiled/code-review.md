---
topic: code-review
tier: draft
compiled_at: 2026-12-14T09:23:17Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - code-review-20261103T211847-jay-flowers
  - code-review-20261103T211848-jay-flowers
  - code-review-20261110T202829-jay-flowers
---

# code-review

## Verify scaffold and registry mirrors from diff headers

In manifest-delivered reviews, compare the canonical file’s `index <old>..<new>` line with the mirror’s before retrieving both full diffs. [code-review-20261103T211847-jay-flowers, code-review-20261103T211848-jay-flowers] Git blob hashes are content hashes, so matching old hashes and matching new hashes establish byte-for-byte identity before and after the change. [code-review-20261103T211847-jay-flowers, code-review-20261103T211848-jay-flowers]

This check is useful in unbound-force, where `.opencode/` files are shipped twice, with copies under `internal/scaffold/assets/`, and `schemas/` files are shipped three ways. [code-review-20261103T211847-jay-flowers] The check was verified on PR #949 for `.opencode/plugins/review-dispatch/index.ts` and its embedded mirror. [code-review-20261103T211848-jay-flowers]

## Use the frozen diff as the review scope

In a child code-review session, the live PR head returned by `fetch_pr_review_context` can lag the frozen input’s `head_sha` when local fix commits have not been pushed. [code-review-20261110T202829-jay-flowers] On PR #1006, frozen head `744a39bb` included the effect-security-override commit, while live head `7c012279` predated it. [code-review-20261110T202829-jay-flowers] The live PR’s file list therefore omitted the override files, and the plugin-transitive CI check still failed at the live head. [code-review-20261110T202829-jay-flowers]

Review the frozen diff rather than substituting the live PR’s file list or CI results. [code-review-20261110T202829-jay-flowers] For change-record checks such as DE-004 delta checks, use artifacts in the frozen diff as evidence rather than relying on the live PR body alone. [code-review-20261110T202829-jay-flowers]
