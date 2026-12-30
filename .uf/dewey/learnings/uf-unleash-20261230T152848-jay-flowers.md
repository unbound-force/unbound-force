---
tag: uf-unleash
author: jay-flowers
category: gotcha
created_at: 2026-12-30T15:28:48Z
identity: uf-unleash-20261230T152848-jay-flowers
tier: draft
as_of: "unbound-force@62f854fa189fbfab209eb786953793ce98a1aec7"
evidence:
  - "session:/tmp/opencode/review-diff-77862d45-7223-41c3-b599-3b22d1526d09.patch"
---

capture_review_diff includes untracked files only when they live under the feature dir; untracked new files elsewhere in the tree are silently absent from the council diff. In the uf-workflow port's /uf.unleash Step 6, the first capture (mode base, head 2744a6e0 + uncommitted work) showed 14 files and missed the ~1,700 lines of new test files under .opencode/test/, which reviewers would never have seen. Remedy: commit the implementation before the Step 6 diff capture (the uf-finale run had done this — its tests appeared as tracked files in its council diff), then re-capture; the reviewers must see the full change including its tests. Also note: diffs above the 1,500-line DIFF_THRESHOLD switch to manifest delivery — reviewers read chunks via read_diff_chunk and must attest a **Files Reviewed** list; a run whose final text omits it draws an empty_coverage_attestation warning (advisory only, no verdict change).
