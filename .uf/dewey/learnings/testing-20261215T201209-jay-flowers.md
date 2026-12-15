---
tag: testing
author: jay-flowers
category: pattern
created_at: 2026-12-15T20:12:09Z
identity: testing-20261215T201209-jay-flowers
tier: draft
as_of: "unbound-force@bfa73c9dea870109378e65c4626e87e334536582"
---

Flaky gateway SIGINT tests that used fixed sleeps raced with Start's signal.NotifyContext registration. Dial-until-listening on the chosen port proves the handler is registered (Start registers SIGINT before listening), so the test should wait for TCP accept before sending SIGINT instead of sleeping for an arbitrary duration.
