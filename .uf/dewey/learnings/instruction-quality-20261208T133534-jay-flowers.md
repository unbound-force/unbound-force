---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-08T13:35:34Z
identity: instruction-quality-20261208T133534-jay-flowers
tier: draft
as_of: "unbound-force@4cee9d770aac5ad1649c40416813f67f90380510"
---

AGENTS.md check-documentation bullets pair a coverage list (what a check verifies) with a run-trigger sentence (when to run it). When a change extends a check's coverage to a new component, the trigger sentence must be extended in the same edit: a pre-existing trigger that names only a fixture source (e.g. `.eval/lib/mini-repo/`) implicitly covers every check derived from that source but silently omits independently added components. In PR 1430, `make eval-scenarios` gained the CI key extractor (`.eval/lib/key-from-opencode-config.sh`) in its coverage clause while the trigger stayed mini-repo-only, leaving two readers to diverge on whether an extractor edit requires a local run before push. Review signal for The Linguist: any diff hunk that adds a coverage clause to a check bullet without touching that bullet's run-trigger sentence.
