---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-30T09:13:28Z
identity: review-dispatch-20261230T091328-jay-flowers
tier: draft
as_of: "unbound-force@5b5389216dd8f1d513b0e436b9d6d92ea7b97104"
evidence:
  - "session:uf.unleash phase-1-port-uf-finale-to-run-on-opencod"
  - ".opencode/agents/gaze-reporter.md"
---

In a session that already runs as a subagent (depth 1), spawning the gaze-reporter agent through the Task tool fails with "Subagent depth limit reached (1)". For /uf.unleash Step 6 Phase 1b (Gaze quality analysis), run the CLI directly instead: `gaze report --format=markdown ./...` (exit 0 prints the full report; a non-zero exit with output means a threshold failed but the report still prints). The per-function detail is thousands of lines; the useful summary sections (CRAP Summary, Quality Summary, Classification Summary, Overall Health Assessment) are at the END of the output, so read the tail and pass that block plus a scope note into the dispatch's review_context.
