---
tag: review-thread-handoff
author: jay-flowers
category: pattern
created_at: 2026-12-07T17:43:45Z
identity: review-thread-handoff-20261207T174345-jay-flowers
tier: draft
as_of: "unbound-force@6f20f0b5c8929ed6777ff8311733b668338683c1"
---

Ownership-bounded consent (authenticated user == thread author == prior review author) replaces static automation allowlists for thread resolution, making operator's re-review acceptance the author's consent and routing non-operator threads to interactive gate; validated by stateful fake gh where resolve mutation mutates the same state count queries derive from (DE-007 seam test).
