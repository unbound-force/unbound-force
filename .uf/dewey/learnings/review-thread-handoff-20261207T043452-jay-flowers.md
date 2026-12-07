---
tag: review-thread-handoff
author: jay-flowers
category: gotcha
created_at: 2026-12-07T04:34:52Z
identity: review-thread-handoff-20261207T043452-jay-flowers
tier: draft
as_of: "unbound-force@c2d987ccd282efce4208188e895a673e9e2835a0"
---

In the review-thread-handoff design (PR 1402), RTH-FR-001's Get-Out replay and RTH-FR-004's human-consent gate cannot both be satisfied by any single automation_allowlist value when the reviewing automation account is GitHub account type User: passing prior_review.author.login (the uf.review-pr.md:481 template) makes the tool's ownership-bounded consent branch unreachable — every resolvable thread's author is the allowlisted prior review author — while passing [] routes the User-typed automation account's (uf-divisor's) threads to the consent path and breaks the replay acceptance scenario (issue #1399). The discriminator — whether the prior review author is the reviewing automation account — is not derivable from the GitHub API (automation account and human operators are both author.type User). General rule: when an intent-level tool's safety guard depends on a caller-supplied classification input, a command template must not populate that input from the caller's own identity; the fix needs a configured automation identity, a tool-level self-ownership consent concept, or an explicit consent gate — a design choice, not a parameter tweak.
