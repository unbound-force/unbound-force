---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-11-30T18:42:30Z
identity: review-dispatch-20261130T184230-jay-flowers
tier: draft
as_of: "unbound-force/unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
evidence:
  - "dewey:.uf/artifacts/dispatch/4652bf9e-90b0-433d-92b9-848da176db6e.json"
  - "session:uf.unleash warn-stale-agent-model-pins"
---

capture_review_diff assembles tracked changes plus untracked and git-ignored files only under the feature dir (openspec/changes/<name>/ or specs/<branch>/). New source files created elsewhere in the repo (e.g. internal/scaffold/agent_model_pins.go) are untracked and silently EXCLUDED from the review diff — the council then reviews an incomplete diff (observed: an 843-line diff missing both new Go files, 727 lines of core implementation). Before capturing a code-review diff on an uncommitted working tree, explicitly stage the change's files (git add <files>, never -A, per the commit-scope rule) so new files outside the feature dir enter the diff; verify total_files matches the intended change set before dispatching.
