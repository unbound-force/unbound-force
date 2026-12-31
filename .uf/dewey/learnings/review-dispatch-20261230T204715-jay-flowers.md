---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-30T20:47:15Z
identity: review-dispatch-20261230T204715-jay-flowers
tier: draft
as_of: "unbound-force@bbdd11c22925ab41a6078a26dfc0ed4a0fab8eeb"
---

capture_review_diff (the review-dispatch diff capture) in uncommitted-local mode assembles tracked changes plus untracked and git-ignored files ONLY under the feature dir — new untracked source files elsewhere in the tree are silently absent from the review diff. Learned on opsx/sandbox-opencode-major-matching, 2026-12-30: the two brand-new files internal/sandbox/port.go (+185) and internal/sandbox/version.go (+337) — the core of the change — were missing from the captured patch because they sat outside openspec/changes/sandbox-opencode-major-matching/, and git diff cannot see untracked files. Remedy: before capture_review_diff, register new paths with `git add -N <paths>` (intent-to-add; no content staged, uf_finale_stage stages properly later), re-run capture_review_diff, and verify every expected new file appears in the files array before dispatching — a reviewer panel that never sees a new file approves a hollow diff. Corroborating the 2026-10-25 learning: the glob tool still returns nothing for .opencode/agents/divisor-*.md (dot-directory patterns); bash ls remains the working discovery path.
