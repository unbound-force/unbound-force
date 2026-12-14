---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-14T00:31:53Z
identity: test-quality-20261214T003153-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
---

Byte-parity tests between a Go constant and a file (or file region) built from the same constant share a structural blind spot: both sides move together, so the constant losing a mandated entry or gaining a duplicate passes the suite. Pin mandated entries by name beside the parity check — exact line membership anchored at both ends — and scope drift tests to the full surface the spec clause governs: a managed-region parity test cannot see a repo .gitignore's unmanaged head/tail, so clauses about unmanaged content need their own enumerated-line assertion (exact-line set intersection needs no wildcard exemption: a bare *.log line never equals a block line like .uf/dewey/dewey.log). Precedent: assertRegionCarriesRuntimePaths in internal/scaffold/scaffold_test.go (PR #1467, SC-FR-013).
