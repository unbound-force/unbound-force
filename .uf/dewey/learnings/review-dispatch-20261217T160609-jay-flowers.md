---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-17T16:06:09Z
identity: review-dispatch-20261217T160609-jay-flowers
tier: draft
as_of: "unbound-force@2f57348e539c11d20dc0e35757f5fcb131659fa3"
---

GitHub's GraphQL schema exposes no `author` field on PullRequestReviewThread — selecting one fails the entire reviewThreads query with `Field 'author' doesn't exist on type 'PullRequestReviewThread'`, which makes the thread-state fetch in .opencode/lib/review-threads.ts fail closed and silently disables thread resolution in /uf.review-pr re-reviews (the global count degrades to `Unresolved threads (all): unknown`). The thread owner must instead be derived from the author of the thread's FIRST comment: select `author { login }` inside the comments connection (schema-valid on PullRequestComment), take comments.nodes[0].author.login as the owner, and treat a missing author (deleted user) or empty comment list as an empty login so the ownership-bounded consent check fails closed and the thread stays open. The same ownership semantics back find_backstop_candidates and resolve_accepted_review_threads, so any future query touching review threads must respect this shape. (Branch quick/fix-review-threads-author-query, issue #1575, 2026-12-17.)
