---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-19T22:58:49Z
identity: determinism-20261219T225849-jay-flowers
tier: draft
as_of: "unbound-force@e94d198c4b9dffbf0b4fdd6fc244c9e49f6e7c01"
---

Empty Step 1 tool-evidence output from a determinism review is vacuous, not exculpatory, when the session's working tree is not the PR head: in the PR #1621 review the ambient tree sat at the merge base (the diff-added symbol PROBE_MESSAGE_WINDOWS was absent from .opencode/lib/delegation-budget.ts, which showed its base 1043-line layout, and the released .uf/review-head/ worktree left only a .gitignore), so instruction-lint delta.files: [] and tool-inventory seams: [] described a tree without the change. Detect it per the PR #1604 precedent (grep a diff-added symbol and check its position against the diff's new-file line numbers), then corroborate against the diff itself: a changed-file list with no .opencode/plugins/** path and a changed lib file that registers no tool() or args: means the empty seam list follows from the diff, and DE-007 is completed by reading whether the changed tests reference and exercise the changed tool code.
