---
tag: quality-gates
author: jay-flowers
category: decision
created_at: 2026-12-28T17:19:17Z
identity: quality-gates-20261228T171917-jay-flowers
tier: draft
as_of: "unbound-force@3e2e4954057ecf3c0795eab6585d44556036d4bb"
---

Replacing whole-repo count caps with a per-change over-threshold gate is non-weakening when the per-change gate blocks every function that would newly count toward the cap — new functions above the threshold, and existing functions crossing it from below: the counted set is then monotonically non-increasing across merges, so the whole-repo count can only fall and the old caps become redundant as required gates. They can then move to an advisory, non-required report job without weakening any required check. Applied in unbound-force's ci_local.yml: the CRAP gate moved from whole-repo CRAPload<=30 / GazeCRAPload<=12 to gaze's reusable change gate at threshold 15, keeping min-contract-coverage 55 blocking on PRs.
