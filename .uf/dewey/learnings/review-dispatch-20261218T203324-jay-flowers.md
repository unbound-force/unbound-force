---
tag: review-dispatch
author: jay-flowers
category: pattern
created_at: 2026-12-18T20:33:24Z
identity: review-dispatch-20261218T203324-jay-flowers
tier: draft
as_of: "unbound-force@84240321cda8b2bd2885b46ee40cd9735cb420de"
---

Dispatch run files must be keyed by full plan-entry identity, not agent alone: risk augmentation legitimately plans one agent twice (per-agent sequences 1 and 2), and an agent-keyed run-<agent>.json let concurrent same-agent runs overwrite each other, failing finalization closed with "included plan entry <agent>/<sequence> has no run". Keep the legacy run-<agent>.json name for sequence 1 so pre-change sessions stay readable and re-dispatchable; later sequences take run-<agent>.<sequence>.json (agent names match divisor-[a-z0-9-], so the dot never collides); parse both forms through one shared helper (agentFromRunFileName); and thread the file stem through every consumer — superseded archive names, stranded-archive restore grouping, dispatch_status summaries — with a write→read round-trip test per consumer (dispatch → consolidate, redispatch → consolidate, stranded-restore → redispatch). Precedent: PR #1604 fixing issue #1603 in .opencode/plugins/review-dispatch/index.ts.
