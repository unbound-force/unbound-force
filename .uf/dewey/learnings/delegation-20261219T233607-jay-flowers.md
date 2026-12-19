---
tag: delegation
author: jay-flowers
category: gotcha
created_at: 2026-12-19T23:36:07Z
identity: delegation-20261219T233607-jay-flowers
tier: draft
as_of: "unbound-force@ff647b4097095a6fa71f88f3fadc57f4e26a9de2"
evidence:
  - "dewey:internal/scaffold/scaffold_test.go"
  - "session:ses_d6f702020ffeGZ81eIfKH5NALl"
---

When a delegated fix run fails with a wall-clock timeout but the error envelope shows child_active true with recent progress, inspect the working tree before re-delegating: the child may have completed its edits and expired mid-verification. In the uf-init-update-divisor-personas fix loop (2026-12-19) a 600s default timeout landed while the child ran its final scaffold test suite; the diff showed both findings fully addressed (t.Run subtests in TestSCFR020_DivisorPersonaWalkDispositions, plus the new TestSCFR020_DivisorOnlyRefreshesOutdatedPersona), go vet passed, and re-running the interrupted verification (targeted SCFR020 tests, then the full package suite under -race -count=1, 79s) confirmed the fix — no retry delegation needed and the fix-loop iteration was not wasted.
