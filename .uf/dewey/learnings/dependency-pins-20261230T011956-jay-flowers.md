---
tag: dependency-pins
author: jay-flowers
category: gotcha
created_at: 2026-12-30T01:19:56Z
identity: dependency-pins-20261230T011956-jay-flowers
tier: draft
as_of: "council-main@c8c3d2a575f84d31a377ec2188e5da42e4532530"
---

The plugin-package provenance lockstep has an enforcement asymmetry: security_overrides entries get git_head + integrity test-enforced by TestPluginPackageInputs_ApprovedMaintenanceProvenance, but packages entries assert only version/project/license. When a direct pin starts carrying Gatekeeping evidence fields (as @opencode/plugin 2.6.6 does with its git head and dist integrity), extend the packages assertion in the same PR, or the evidence can drift silently while the test stays green.
