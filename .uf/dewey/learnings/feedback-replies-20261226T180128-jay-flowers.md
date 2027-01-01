---
tag: feedback-replies
author: jay-flowers
category: gotcha
created_at: 2026-12-26T18:01:28Z
identity: feedback-replies-20261226T180128-jay-flowers
tier: draft
as_of: "unbound-force@0b59d250542533c144c306f84e41ab7f326e7b08"
evidence:
  - "session:ses_d4ca0d601ffeTRhnj02leHBD1r"
  - "dewey:.opencode/lib/feedback-replies.ts"
  - ".uf/feedback/pr-1753/state.json"
---

post_feedback_replies (and other gh-backed plugin tools) can fail atomically with code rate_limited — "GraphQL: API rate limit already exceeded for user ID <N>" — while `gh api rate_limit` still shows thousands of GraphQL points remaining, and the tool's exact query run directly via `gh api graphql` succeeds. Observed on PR unbound-force/unbound-force#1753 (2026-12-26): three consecutive tool attempts failed over 17:52–17:56Z while remaining sat near 4755/5000; a direct viewer probe failed then succeeded inside the same minute; the fourth tool attempt with unchanged args succeeded at ~17:58Z. Rejected GraphQL queries consume no points, and the per-item progress cache (.uf/feedback/pr-<N>/state.json) makes retries idempotent — a retry never double-posts or double-files. Remedy: treat rate_limited as possibly transient, not budget exhaustion — probe the exact tool query directly (judge success by grepping the response body, never piped exit codes), wait a few minutes, and retry the identical tool call.
