---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-20T02:29:22Z
identity: review-dispatch-20261220T022922-jay-flowers
tier: draft
as_of: "unbound-force@9ce229d33dd023875b9987d36a1d9c444ea8f2a6"
---

A fail-closed membership predicate written in TypeScript as `obj[key] !== undefined` inherits Object.prototype properties: an agent named toString, constructor, or __proto__ evaluates as listed against a runs[mode] object that has no such entry, failing open exactly in the validation-bypassed scenario the defensive widening exists for. Use Object.hasOwn(obj, key) in fail-closed predicates, and note that a Go map-lookup mirror (`_, has := m[key]`, own-key semantics) will diverge from the mirrored TS behavior on this edge — add the inherited-key case to the malformed-shape test loop to pin the choice.
