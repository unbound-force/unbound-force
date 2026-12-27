---
tag: review-council
author: jay-flowers
category: pattern
created_at: 2026-12-27T20:21:08Z
identity: review-council-20261227T202108-jay-flowers
tier: draft
as_of: "unbound-force@e2d69cf22c7ec730f8e56d3a8effeaf0992b0ea1"
evidence:
  - "internal/scaffold/scaffold_test.go"
  - "openspec/changes/init-keep-speckit-files/proposal.md"
---

The review council approved the uf init speckit keep-mode change (opsx/init-keep-speckit-files) on both gates with only LOW advisories: five spec-prose items from the spec review (keep-mode invocation failure mode undefined, no adversarial enumeration for the installed-glob trigger, no Given/When/Then scenario for the version-drift guard, constitution alignment assessing only principles I-V although the org constitution v1.4.0 adds VI Deterministic Execution, and the proposal Impact file list omitting docs/architecture.md and CHANGELOG.md) and one test-contract item from the code review (TestInitSubTools_SpecifyKeepsInstalledFiles asserts call absence rather than the data-preservation contract — the staged file still present with its original SHA256 after the second init). Pattern: LOW council advisories are improvement suggestions that do not block; record them for the PR process instead of editing code after an approving verdict, because no code changes are allowed between APPROVE and PR. When writing an OpenSpec proposal in this org, assess all six constitution principles and list every file the change touches, or reviewers flag the gaps as LOW advisories that escalate the verdict to APPROVE WITH ADVISORIES.
