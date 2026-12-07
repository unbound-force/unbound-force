---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-07T04:34:23Z
identity: seam-verification-20261207T043423-jay-flowers
tier: draft
as_of: "unbound-force@c2d987ccd282efce4208188e895a673e9e2835a0"
---

DE-007 write→read round-trip seam tests require a stateful test double: a scripted stateless gh fake verifies call sequences and envelope pass-through but cannot demonstrate that a mutation's effect is visible to a subsequent read — the count assertion degenerates to checking a canned value disconnected from the write. When a tool handler composes a write with an immediate read (e.g., resolveAcceptedThreadsBatch then fetchUnresolvedCount), give the fake executor mutable thread state so the test asserts the read reflects the write. Second blind spot: output mappings that live in the plugin handler (lib returns null → handler maps to {count: "unknown", warning}) are invisible to lib-level tests, so every documented tool output shape needs a handler-level test; a seam-verification task naming three layers is not complete until each layer has a test that could fail.
