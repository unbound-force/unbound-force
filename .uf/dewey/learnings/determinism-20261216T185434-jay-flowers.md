---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-16T18:54:34Z
identity: determinism-20261216T185434-jay-flowers
tier: draft
as_of: "unbound-force@0d3eeda9e3c57dfc6f9bcd0b3a1d02fc7e12c84e"
---

In PR-mode council review from a checkout sitting at the PR base, the determinism persona's Step 1 change-scoped evidence comes back empty for a non-empty diff: `instruction-lint --changed` and `tool-inventory --seams` both resolve mergeBase to the PR base SHA and report delta.files/seams as empty because HEAD equals the merge base, and the pre-flight's head worktree (.uf/review-head/) is released before child reviewers run. Signature: mergeBase == base_sha with empty delta plus a caller diff that clearly changes instruction files. Degrade per the persona's table (skip DE-004 with an informational note, review DE-007 by reading test references to the changed tool, review changed text from the diff hunks) instead of reading "no changes"; verify tree placement first by reading one changed line (e.g. a command's augment line) before trusting the empty evidence.
