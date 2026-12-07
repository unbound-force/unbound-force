---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-07T01:47:23Z
identity: test-quality-20261207T014723-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

Adding a coverage-gate.json entry for an internal/ package with zero importers turns the scope-based coverage gate into a false assurance signal: make coverage-gate reports green changed-code coverage for code that never executes while the shipped runtime path carries no tests. Before listing a new package in coverage-gate.json, grep the module for importers of the package path; when a capability's runtime consumers are TypeScript plugin tools (Markdown commands delegating to plugin tool factories), its tests and its coverage signal must land in the plugin suite (vitest, injectable gh executor — no network), not in a Go twin the commands never import. A capability implemented in two languages needs exactly one tested path: the twin that runs. In PR 1402 the dead Go twin's suite stayed green through a real RTH-FR-004 violation (IsHumanThread fail-open on empty authorType) that the untested TS runtime twin actually shipped.
