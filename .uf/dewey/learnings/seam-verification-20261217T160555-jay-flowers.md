---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-17T16:05:55Z
identity: seam-verification-20261217T160555-jay-flowers
tier: draft
as_of: "unbound-force@2f57348e539c11d20dc0e35757f5fcb131659fa3"
---

Stubbed-response unit tests cannot catch a schema-invalid GraphQL query: the stub validates nothing against the server schema, so a selection naming a field the type does not expose (PullRequestReviewThread.author, unbound-force issue #1575) passed every stubbed test in .opencode/test/review-threads.test.ts and failed only against the live GitHub API — the thread-state fetch failed closed in production and no review thread was ever auto-resolved. Pin the query selection-set text itself (expect(QUERY).toContain('<exact nodes selection>')) so any edit reintroducing a schema-invalid field breaks the build, and treat query-text pinning as part of the output-shape seam layer for tools that shell out to gh api graphql: the stub proves the parser, the pin proves the wire format. (Found by the review council on branch quick/fix-review-threads-author-query, 2026-12-17.)
