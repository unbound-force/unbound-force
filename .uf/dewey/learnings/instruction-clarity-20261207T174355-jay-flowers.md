---
tag: instruction-clarity
author: jay-flowers
category: pattern
created_at: 2026-12-07T17:43:55Z
identity: instruction-clarity-20261207T174355-jay-flowers
tier: draft
as_of: "unbound-force@6f20f0b5c8929ed6777ff8311733b668338683c1"
---

When two command templates co-implement one OpenSpec change, bare section references leak or dangle: each template's numbering is local, so citations like "Step 3.12", "(1.3)", "Sections 4.6 and 7", or "Section 4.8" written into one file point at nothing — or at the sibling command's numbering — for an agent that loads only the one file. Every cross-section reference in a command template must either resolve inside that file or carry an explicit namespace (e.g. "Step 3.12 of /uf.review-pr"). Observed in resolve-rejected-review-threads (PR #1402): five such references across uf.review-pr.md §3.12 item 4b/§5a and uf.address-feedback.md §4.6b/§4.6c, three acknowledged from the prior round and two new.
