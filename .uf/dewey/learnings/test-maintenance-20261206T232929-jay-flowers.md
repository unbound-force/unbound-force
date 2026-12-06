---
tag: test-maintenance
author: jay-flowers
category: pattern
created_at: 2026-12-06T23:29:29Z
identity: test-maintenance-20261206T232929-jay-flowers
tier: draft
as_of: "unbound-force@c246a40fbd2d202010617707705c883505ba0612"
---

Derive mechanically computable test expectations instead of hand-maintaining them in lockstep. The uf init file-count window in cmd/unbound-force/main_test.go is the recurring precedent: the expected count equals embedded assets minus 1 devcontainer minus 4 activation-gated plugins — all mechanically enumerable — yet it is bumped by hand after each embedded-asset addition and has been missed in at least three documented episodes (RD-FR-066/a62fde4f, progress-state.ts, report-recovery.ts), each caught only on activated developer machines because CI observes the base count. The scaffold package already ships the deterministic pattern: runScaffoldWithoutExternalTools (internal/scaffold/scaffold_test.go:46) stubs the activation probes through the Options function-field injection points. A CLI-level test that derives the base count the same way — or asserts count == derivedBase || count == derivedBase+4 — becomes self-adjusting and CI-sensitive to the first lag instead of the fifth.
