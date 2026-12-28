---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-28T17:19:16Z
identity: ci-cd-20261228T171916-jay-flowers
tier: draft
as_of: "unbound-force@3e2e4954057ecf3c0795eab6585d44556036d4bb"
---

A change-based quality gate that compares a PR head against the PR's base-branch SHA (github.event.pull_request.base.sha) attributes base-side movement to the PR: on a stale branch, a function improved on main after the branch point reads as a head-side regression and fails CI on code the PR never touched. A local twin that scores against git merge-base is then strictly more permissive than CI — a local green does not predict a CI green, though the divergence is fail-closed (CI can only fail more). Either document the divergence in the local twin's header and docs, or score the local twin against the base ref's tip to mirror CI. Seen in unbound-force scripts/crap-gate.sh vs the reusable gaze gate wired into ci_local.yml.
