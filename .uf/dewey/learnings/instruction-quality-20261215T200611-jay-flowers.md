---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-15T20:06:11Z
identity: instruction-quality-20261215T200611-jay-flowers
tier: draft
as_of: "unbound-force@8d92688ba602fb7590c9c3e08c745b7993da39e5"
---

When a command template carries $ARGUMENTS in a '## User Input' body block, its parsing step must define behavior for every state an executing agent can encounter: argument present, empty (no argument), flags-only, unrecognized content, and the unsubstituted literal `$ARGUMENTS` visible after a session-resume guard re-reads the template from disk. The PR #1552 rollout across seven unbound-force commands covered 'present' and 'empty' but left 'flags-only' (uf.review-pr), 'unrecognized' (uf.agent-brief), and 'literal after resume' (the five guarded commands) undefined or hard-stopping — and the strictest precedent (uf.review-council) already rejects unknown tokens, so the parsing grammar is the place to enforce it.
