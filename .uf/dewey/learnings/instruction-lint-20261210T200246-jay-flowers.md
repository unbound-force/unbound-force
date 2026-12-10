---
tag: instruction-lint
author: jay-flowers
category: gotcha
created_at: 2026-12-10T20:02:46Z
identity: instruction-lint-20261210T200246-jay-flowers
tier: draft
as_of: "unbound-force@5a7f3e306108b0ebdeb4f54b6194e81dbf4eff33"
---

In review-council PR-mode dispatch, child personas run in the primary checkout pinned at the PR BASE commit — the review-head worktree (where pre-flight gates ran) is released before children execute. `.uf/scripts/instruction-lint --json --base <base> --changed` in that tree scopes to an empty delta (merge-base(base, HEAD) == HEAD, delta.files []), so it yields no evidence about the change and must not be read as a clean lint result. The mechanism-of-record lint evidence for the changed prose is the whole-repo instruction-lint row in the caller's pre-flight results, which ran in the head worktree: attribute findings to the change by comparing its summary counts against an unfiltered base-tree run of the same linter (identical warning/info counts ⇒ no new lint findings; changed token numbers ⇒ growth of pre-existing IL-030/IL-031 budget warnings). Verified on PR #1442: base 0 errors/17 warnings/23 info, head pre-flight 0 errors/17 warnings/23 info.
