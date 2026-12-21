---
tag: review-matrix-merge
author: jay-flowers
category: context
created_at: 2026-12-20T22:46:32Z
identity: review-matrix-merge-20261220T224632-jay-flowers
tier: draft
as_of: "unbound-force@377ffabd"
evidence:
  - "dewey:internal/scaffold/review_matrix_merge.go"
  - "dewey:internal/scaffold/review_matrix_merge_test.go"
  - "dewey:internal/scaffold/scaffold_test.go"
  - "learning:specs/038-merge-shipped-reviewers-into-matrix"
---

specs/038 T012 (review-matrix merge reporting): the Result.Updated entry for a changed matrix merge deliberately mixes arrows — added clauses use the Unicode → ("added divisor-testing → [code spec triage feedback]", the 038 data-model state-transition contract) while every skip clause uses ASCII " -> " ("skipped superseded: divisor-testing -> [code spec]", "skipped disabled: divisor-x -> [code]", FR-016's example form). Clause order inside the single parenthesized block: all added clauses (agents sorted alphabetically), then skipped superseded (sorted), then skipped disabled (sorted), "; "-joined, empty groups omitted; modes render in the ReviewModes order the engine's reporting maps already carry. The renderer is formatReviewMatrixMergeEntry in internal/scaffold/review_matrix_merge.go; applyReviewMatrixMerge only calls it on a changed merge, and the engine invariant Changed ⟹ at least one Added entry means a skip-only whole entry is unreachable through Run (a reviewer-level skip-only clause IS reachable when another reviewer's adoption changed the merge). Phase 4 reporting tests (T044) and any consumer must reuse these exact glyphs — the FR-005/FR-020 integration tests and TestFormatReviewMatrixMergeEntry_RendersDeterministicClauseOrder pin them byte-for-byte.
