---
tag: review-dispatch
author: jay-flowers
category: pattern
created_at: 2026-12-16T18:52:31Z
identity: review-dispatch-20261216T185231-jay-flowers
tier: draft
as_of: "unbound-force@0d3eeda9e3c57dfc6f9bcd0b3a1d02fc7e12c84e"
---

In review-council dispatch, a divisor-linguist Code Review Mode run is a deterministic no-op when the diff contains no instruction files — no .opencode/agents/*.md, .opencode/commands/*.md, .opencode/skills/*/SKILL.md, .opencode/uf/packs/*.md, AGENTS.md, or internal/scaffold/assets/opencode/**/*.md mirrors: the linter step is skipped by rule, zero findings are produced, and the verdict approves by rule. PRs touching only eval pin bumps (e.g. .eval/lib/pins.sh EVAL_DRIVER_SHA), spec contracts/schemas and spec data models under specs/, or CHANGELOG.md (as in PR #1560) land in this gap; dispatch planning can skip the Linguist for such diffs — pin gatekeeping belongs to the Guard/SRE personas and docs to the Curator.
