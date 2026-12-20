---
tag: review-dispatch
author: jay-flowers
category: pattern
created_at: 2026-12-19T22:02:20Z
identity: review-dispatch-20261219T220220-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

Spec Review Mode no-op confirmation: openspec/changes/review-matrix-source-of-truth rewords operator-facing prose in three synchronized non-instruction sites (the scaffold template comments in internal/scaffold/assets/uf/review-matrix.yaml, the schema README .uf/schemas/review-matrix/README.md and its embedded mirror, and the advisory string inside .opencode/plugins/review-dispatch/index.ts) plus TypeScript doc comments, and its design non-goals explicitly declare "No instruction or command prose changes" — none of those paths match the Linguist instruction-files table (.opencode/agents|commands|skills|uf/packs, AGENTS.md, internal/scaffold/assets/opencode/**/*.md), so the spec-mode review correctly produces zero findings and APPROVE. Extends the Code Review Mode no-op pattern (learning/review-dispatch-20261216T185231, PR #1560) to Spec Review Mode: the instruction-files table, not prose-adjacency, is the gate in both modes. The multi-site prose-synchronization drift risk those rewordings carry (same membership-decides semantics restated in template, README, and advisory) belongs to the Guard/Architect at implementation time, not to the Linguist at spec time.
