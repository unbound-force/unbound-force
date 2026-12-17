---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-17T20:13:53Z
identity: determinism-20261217T201353-jay-flowers
tier: draft
as_of: "unbound-force@517753adbdb8bb426a1860a136a8d514eff141a3"
---

PR-mode determinism reviews can run from a checkout positioned at the PR base (the orchestrator releases the .uf/review-head worktree after pre-flight gates): instruction-lint --base <sha> --changed and tool-inventory --seams --base <sha> then run clean but degenerate — HEAD equals the merge base, so delta.files: [] and seams: [] report tree position, not the PR. Never read seams: [] as "no tool code changed" when the caller's diff manifest names .opencode/plugins/ or .opencode/lib/ paths. Corroborate delta.files: [] against the diff manifest's instruction-file globs (.opencode/agents/, .opencode/commands/, .opencode/skills/*/SKILL.md, .opencode/uf/packs/, AGENTS.md), then verify DE-007 by reading whether the change adds or edits tests referencing each changed tool (generic registration-surface suite coverage for the plugin, golden output-shape mock updates in lockstep with changed command forms, behavior suites asserting the envelope), and disclose the degeneracy in the review summary. Precedent: PR #1589 (uf_finale_pr_context fork detection) — seams: [] from the base-positioned tree while the diff modified one plugin tool whose seams all verified by reading: registration surface unchanged and covered generically, golden mock re-anchored to the combined `--json isFork,parent` form, and a 20-case regression suite with exact-command assertions pinning the single-call contract.
