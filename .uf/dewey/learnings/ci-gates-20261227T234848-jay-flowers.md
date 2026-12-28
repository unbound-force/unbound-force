---
tag: ci-gates
author: jay-flowers
category: pattern
created_at: 2026-12-27T23:48:48Z
identity: ci-gates-20261227T234848-jay-flowers
tier: draft
as_of: "unbound-force@2d836b6e069432fb6485182ff4d802f2eba741c4"
---

When a blocking CI gate duplicates governance limits that another enforcement surface also applies (a reusable workflow's threshold inputs, a separate regression workflow), cross-reference comments are the only guard against drift. Pin the pairing mechanically — a drift test that parses both sources and asserts equality (gaze's TestCIWorkflow_* pattern), or generate one side from the other. Without it, a one-sided limit edit reintroduces the post-merge red-main failure mode the PR-time gate exists to prevent.
