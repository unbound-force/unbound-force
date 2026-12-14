---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-14T00:05:20Z
identity: test-quality-20261214T000520-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
evidence:
  - "internal/scaffold/scaffold_test.go"
  - "internal/scaffold/scaffold.go"
---

Constant-relative assertions (region == gitignoreBlock, wantContent built from the constant) cannot catch the constant itself losing a spec-mandated entry — both sides of the comparison move together. When a spec enumerates mandatory values by name, add a named-membership assertion beside the parity check: exact line equality anchored at both ends (checking "\n"+content for "\n"+path+"\n"), which rejects negations, substrings, and suffixed variants that merely contain the path. Precedent: assertRegionCarriesRuntimePaths in unbound-force internal/scaffold/scaffold_test.go (SC-FR-013, issue #1465) pins .uf/gateway.pid, .uf/replicator/replicator.log, and .opencode/undefined/ by name beside the byte-parity drift test, so a splice or constant edit dropping one fails naming the missing path.
