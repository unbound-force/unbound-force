---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-19T22:02:17Z
identity: determinism-20261219T220217-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

Before a spec change deletes a planner reason code (or any enum-like signal a tool emits), grep the tool for every reader of that value: derivations such as tier-cap floors (count of included agents whose code equals X, clamping a tier cap) and priority buckets (array-membership routing) key off emitted codes, so deleting the sole emitter silently zeroes the derivation and strands a dead priority entry. A design claim of the form "no other code depends on X as a signal" is falsifiable in one grep; when false, the claimed automatic consequence ("the floor will track the new set") becomes an untasked spec MUST. Precedent: openspec/changes/review-matrix-source-of-truth design D3 vs .opencode/plugins/review-dispatch/index.ts TIER_CAP_PRIORITY (L2038) and alwaysRequiredCount (L2053), whose only emitter (relevance() L1630-L1631) the same change deletes.
