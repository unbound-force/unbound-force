---
tag: review-thread-handoff
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:54:43Z
identity: review-thread-handoff-20261207T015443-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Fail-closed human-thread guard: unknown or empty authorType (__typename missing) must be treated as human-requiring-consent in isHumanThread, with only Bot, allowlist, and [bot] suffix as automation signals — prevents deterministic tool bypass of RTH-FR-004 consent gate; mirror fix in both Go and TS implementations and add empty-type test case.
