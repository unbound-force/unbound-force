---
tag: graphql
author: jay-flowers
category: gotcha
created_at: 2026-12-17T16:28:12Z
identity: graphql-20261217T162812-jay-flowers
tier: draft
as_of: "unbound-force@eac752934d98105b5915595457a443fb2d78d94f"
---

GitHub's GraphQL schema exposes no `author` field on PullRequestReviewThread. Selecting `author { login }` directly on a reviewThreads node fails the entire query with `Field 'author' doesn't exist on type 'PullRequestReviewThread'`, and every fail-closed consumer degrades silently — the /uf.review-pr re-review never resolved accepted threads and reported the global unresolved count as `unknown` (unbound-force issue #1575). The thread owner must be selected inside the comments connection (`comments(first: 100) { nodes { databaseId author { login } } }`) and taken from the FIRST comment's author. Stubbed-response unit tests cannot catch this defect class — the stub echoes whatever shape the test author wrote — so pin each query's selection set verbatim in a unit test so a regression to a schema-invalid query fails fast (precedent: review-threads.test.ts).
