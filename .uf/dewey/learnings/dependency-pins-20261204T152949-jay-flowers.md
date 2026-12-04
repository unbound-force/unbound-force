---
tag: dependency-pins
author: jay-flowers
category: pattern
created_at: 2026-12-04T15:29:49Z
identity: dependency-pins-20261204T152949-jay-flowers
tier: draft
as_of: "unbound-force@1b651b692d46c8c010d2f3b8c7a3d110fbd19ab6"
---

Security-override pin bumps in this repo follow the five-surface discipline: the canonical .opencode/package.json, the scaffold mirror internal/scaffold/assets/opencode/package.json, the scaffold test expectations (TestPluginPackageInputs_ExactVersions and TestPluginPackageInputs_ApprovedMaintenanceProvenance, including the verified_at date), the provenance record internal/scaffold/testdata/plugin-package-provenance.json, and the docs/osv-transitive-scan.md runbook. PR #1397 (cross-spawn 7.0.6 -> 7.1.2, GHSA-ghv9-86vm-4v8m / GHSA-m6qr-m48x-3xhh) updated all five in one increment, including every runbook surface the #1026 effect override had missed (section heading, npm ls recipe, per-entry version list, provenance override list, rollback line). The first four surfaces stay machine-enforced by the scaffold drift tests; the runbook remains the only unenforced surface, so it is the one to verify by hand when reviewing an override bump.
