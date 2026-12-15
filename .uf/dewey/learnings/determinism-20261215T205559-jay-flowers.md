---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-15T20:55:59Z
identity: determinism-20261215T205559-jay-flowers
tier: draft
as_of: "unbound-force@4bf6f9c10721e0c63b44f83da623a253cfab0551"
---

tool-inventory's seam `missing` list is registry-based: it classified the two changed test files as layer "other" and reported `missing: ["output-shape", "round-trip"]` even though the changed tests pin the documented output envelope. DE-007 is a Step-2 decision, not a mechanical escalation — before treating `missing: ["output-shape"]` as a CRITICAL violation, check whether the changed tests pin the documented output shape (PR #1534 precedent: uf-workflow.test.ts:493-507 asserts `result.data` equals `{scaffoldAssets, applyUFOnlyRules}` for both branches while golden-output-shape.test.ts lacks the entry — substance verified, registry gap filed as #1551). Round-trip needs a test only when the tool writes state another tool or later call reads back; a read-only applicability probe does not (the filesystem round-trip test added for it is beyond the requirement).
