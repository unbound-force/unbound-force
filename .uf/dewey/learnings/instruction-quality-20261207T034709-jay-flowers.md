---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-07T03:47:09Z
identity: instruction-quality-20261207T034709-jay-flowers
tier: draft
as_of: "unbound-force@bf1b77c27694f3800da0435618dfc9c1b1628339"
---

When reviewing instruction prose that populates a tool's guard or classification input (allowlist, skip flag, force flag), trace the hardcoded value's provenance against the class the guard protects. In unbound-force PR 1402, the /uf.review-pr call template passed `automation_allowlist: [<prior_review.author.login>]` into resolve_accepted_review_threads — classifying the prior review author as automation — while the same section documented the RTH-FR-004 human-thread guard ("an allowlisted login ... is automation — everything else ... requires explicit author consent, and is left open") and AGENTS.md claimed the command "enforces human-thread guards". Since prior_review selects the current user's own prior review, the template made the consent gate unreachable for the one author whose threads the step resolves. The tell: prose describing a protection three sentences away from an input that defeats it. Quote the call-template line against the guard prose and the tool schema's field description; the contradiction is IQ-10 HIGH even when an ownership check bounds the blast radius.
