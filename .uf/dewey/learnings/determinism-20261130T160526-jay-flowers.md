---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-11-30T16:05:26Z
identity: determinism-20261130T160526-jay-flowers
tier: draft
as_of: "unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
---

Spec-mode determinism review of a Go-only OpenSpec change (no instruction files, no plugin tools): run instruction-lint --changed and tool-inventory --seams first. When delta.files and seams are both empty, DE-004 (instruction deltas), DE-006/DE-007 (plugin-tool contracts and seam layers), and DE-008 (delegation contracts) are conditional and do not trigger; the review reduces to Spec Review checklist item 1 — the proposal's Constitution VI section must classify the new logic as deterministic, and the design must assign it to a named, tested helper. Precedent: warn-stale-agent-model-pins (issue #1286) exports one shared detection helper (FindStaleAgentModelPins) consumed by both the uf init warning and the uf doctor advisory, with the spec forbidding reimplemented glob+parse+compare in the second surface — the internal-Go analogue of DE-006's judgment-at-the-boundary discipline: one comparison core, two presentation surfaces, no drift.
