---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-30T09:13:26Z
identity: review-dispatch-20261230T091326-jay-flowers
tier: draft
as_of: "unbound-force@5b5389216dd8f1d513b0e436b9d6d92ea7b97104"
evidence:
  - "session:uf.unleash phase-1-port-uf-finale-to-run-on-opencod"
  - ".opencode/commands/uf.unleash.md"
---

capture_review_diff only includes untracked and git-ignored files that live UNDER the feature dir; new change files created outside it (e.g. scripts/opencode-v2-bun-probe.sh, .opencode/test/uf-finale-v2.test.ts) are silently excluded from the review diff unless they are explicitly staged with `git add` before the capture. In the /uf.unleash Step 6 code-review dispatch, stage every new file that belongs to the change before calling capture_review_diff, or the council never sees it and coverage of the change is incomplete.
