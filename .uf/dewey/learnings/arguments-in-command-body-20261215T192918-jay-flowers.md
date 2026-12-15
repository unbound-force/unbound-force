---
tag: arguments-in-command-body
author: jay-flowers
category: pattern
created_at: 2026-12-15T19:29:18Z
identity: arguments-in-command-body-20261215T192918-jay-flowers
tier: draft
as_of: "unbound-force@c6dcf7c7b632f62633b487e02f66cfc8108cbaa6"
---

Placing $ARGUMENTS in command body prevents opencode's fallback appending after </protect>. Seven commands (uf.review-pr, uf.address-feedback, uf.rebase-pr, uf.fix-ci, uf.triage-issue, uf.agent-brief, uf.init) only had $ARGUMENTS in frontmatter description or not at all, so arguments appeared ~1000 lines past the parsing step after </protect>. The fix uses a User Input section with fenced $ARGUMENTS block near the top before Argument parsing, matching uf.run-pipeline-plan's existing pattern, and rewords parsing to read from that block. Both scaffold assets and .opencode mirrors must stay byte-identical or drift checks fail.
