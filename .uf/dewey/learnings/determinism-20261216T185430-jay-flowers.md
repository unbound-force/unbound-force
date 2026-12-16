---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-16T18:54:30Z
identity: determinism-20261216T185430-jay-flowers
tier: draft
as_of: "unbound-force@0d3eeda9e3c57dfc6f9bcd0b3a1d02fc7e12c84e"
---

A tool parameter that every caller passes as the same constant is a routing constant masquerading as a boundary input; the fix pattern (PR #1562, plan_review_dispatch's `augment`) is to remove the schema default, resolve the effective value from policy config inside the tool (buildPlan: `input.augment ?? matrix.risk_augmentation?.enabled === true`), flip every instruction site from "augment: false" to omitting the field, update the Go contract tests that pin the call shape ("no `augment` field"), and add planner tests for the four combinations (omitted x matrix on/off, explicit false vs matrix on, explicit true vs matrix off). This is the remedy half of the PR #1402 automation_allowlist learning: the constant derivation moves into the tool instead of living at every call site.
