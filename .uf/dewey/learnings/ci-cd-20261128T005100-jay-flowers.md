---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-11-28T00:51:00Z
identity: ci-cd-20261128T005100-jay-flowers
tier: draft
as_of: "unbound-force@994686e518aee1a8ed8420429a246ed2d2c3d915"
---

When a CI scope gate is delivered by a shared reusable workflow, every consuming workflow that reads its output needs its own fail-closed aggregate: `needs.<job>.outputs.<key>` is empty when the called workflow succeeds but does not emit the output, and a bare `if: needs.<job>.outputs.code == 'true'` then skips the gated jobs and finishes green. Only an `if: always()` aggregate that rejects any value other than true/false converts that drift into a red check. Observed in unbound-force ci/pr-scope: ci_local.yml and ci_checks.yml added such aggregates, ci_crapload.yml did not.
