---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-07T04:34:24Z
identity: seam-verification-20261207T043424-jay-flowers
tier: draft
as_of: "unbound-force@c2d987ccd282efce4208188e895a673e9e2835a0"
---

A checked tasks.md checkbox is a completion claim that resume detection, phase gates, and audits read as ground truth — flip [x] only after enumerating every verification layer the task's own text names against the shipped tests (MP-019: a task is complete only when its own verification passes, not when its code is merely written). Gotcha that hides write→read round-trip gaps: a stateless scripted test fake (routes yield canned responses in order) makes "the handler reads the count after its mutations" look covered while proving nothing — the read returns scripted data regardless of the mutations. Round-trip verification requires the fake to persist write state across calls (e.g., a mutable thread-id → resolved map the mutation route updates and the count query derives from) so a subsequent read observes the write.
