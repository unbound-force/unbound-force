---
tag: dependency-management
author: jay-flowers
category: gotcha
created_at: 2026-12-04T15:29:54Z
identity: dependency-management-20261204T152954-jay-flowers
tier: draft
as_of: "unbound-force@1b651b692d46c8c010d2f3b8c7a3d110fbd19ab6"
---

In unbound-force's security-override lockstep, sweeping the runbook's `npm ls <pkg>` verification recipe for the newly-added package is necessary but not sufficient: the recipe must enumerate the FULL current overrides set, not just the packages touched by the change. On the cross-spawn 7.1.2 override (fix/osv-cross-spawn), the recipe was extended from `npm ls zod toml` to `npm ls zod toml effect cross-spawn` — adding the new package but still omitting the pre-existing `uuid` override — while the changed provenance sentence correctly lists all five overrides (cross-spawn, effect, toml, uuid, zod). Since uf doctor's manifest-install check never reads `overrides`, this recipe is the sole adopter-facing control. Rule: when a change edits the runbook's `npm ls` line or expected-version sentence, reconcile it against the manifest's entire `overrides` key set (not the diff's touched subset) and extend it to include every key, including ones the change did not touch.
