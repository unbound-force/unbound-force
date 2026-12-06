---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-06T23:14:11Z
identity: instruction-quality-20261206T231411-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

When instruction prose names a required input as "from the tool's cache" or "from gh api" without the endpoint, field, and matching rule, the executing agent improvises or silently skips — and a wrong fallback can corrupt the step's core discriminator. In opsx/resolve-rejected-review-threads (PR #1402), uf.address-feedback §4.6b named three inputs without sources: threadId ("from the reviewThreads lookup the tool already cached" — no tool or cache named; the command's own REST fetches carry no GraphQL thread IDs), replyCreatedAt ("from gh api when available, else the item's timestamp" — no endpoint, and the nearest defined timestamp is the Phase-1 fetch time, which predates the reply and admits pre-reply approvals as post-rebuttal), and a descendant check elided as "gh api repos/{owner}/{repo}/compare/..." with no field or pass condition. Every condition an agent must evaluate needs the exact call, the exact field, and the failure behavior named — or a tool that owns the check.
