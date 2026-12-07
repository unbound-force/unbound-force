---
tag: coverage-strategy
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:24:48Z
identity: coverage-strategy-20261207T002448-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

An OpenSpec change can mark its DE-007 seam-verification and constitution-alignment tasks [x] while the code that actually ships has no test task at all. In PR 1402 (resolve-rejected-review-threads), tasks 3.1/3.2 scoped tests to the planned Go helper (internal/reviewthreads/resolve.go) while the implementation shipped in .opencode/lib/review-threads.ts (+439 lines, zero tests) consumed by the plugin, and task 4.8 recorded Testability PASS by consulting proposal.md's alignment list rather than a design.md Coverage Strategy section. Coverage obligations in tasks.md must be scoped by file to every new artifact the change ships (lib, plugin registration surface, commands, scaffold mirrors), and the constitution-alignment verification task must check that a Coverage Strategy section exists in design.md — not that proposal.md names Testability.
