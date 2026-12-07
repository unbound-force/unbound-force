---
tag: review-threads
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:15:35Z
identity: review-threads-20261207T011535-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Consent gates that classify by an external author-type field must fail closed, and behavior-parity twins need test parity. In PR 1402 (resolve-rejected-review-threads), both IsHumanThread twins ended with `return authorType == "User"`, so an absent or schema-drifted authorType — the TS parse fallback yields "" when __typename and type are missing — classified a possibly-human thread as non-human and auto-resolvable, violating RTH-FR-004, while the Go test table's only unknown-type case paired with a [bot] suffix and the TS twin had no tests at all, so every suite stayed green. Durable pattern: after excluding Bot type, allowlisted logins, and [bot] suffixes, return true (unknown means human-requiring-consent); duplicate the empty-type and unexpected-typename table cases into each twin's suite — the Go twin's tests protect neither the TS runtime twin nor the scaffold mirror (drift tests pin bytes, not behavior); and register extracted tool factories in the plugin's tool map with registration-surface tests in the same increment (DE-007), or the guard is unreachable no matter how well tested.
