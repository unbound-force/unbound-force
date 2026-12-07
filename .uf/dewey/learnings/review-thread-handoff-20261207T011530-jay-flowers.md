---
tag: review-thread-handoff
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:15:30Z
identity: review-thread-handoff-20261207T011530-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Human-thread guard Must fail-closed: unknown/empty authorType means human-requiring-consent. Classification Must allowlist the automation (Bot type, allowlisted login, [bot] suffix) and default to human; gating on `authorType == "User"` inverts the invariant and makes schema drift or missing __typename auto-resolvable. Fix: return true for any non-Bot-allowlisted type and keep both Go and TS twins plus scaffold mirror in parity, with empty-type test cases.
