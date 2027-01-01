---
tag: ci-wiring
author: jay-flowers
category: gotcha
created_at: 2026-12-29T23:57:19Z
identity: ci-wiring-20261229T235719-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
---

Wiring a new job into ci-ok in .github/workflows/ci_local.yml (needs list + env var + for-pair verification entry) has a hidden Go consumer: TestCIWorkflow_CIOKVerdicts in internal/coveragegate/crap_gate_workflow_test.go executes the real ci-ok script and resolves each step.Env expression through the needsExpr regex, which was `^\$\{\{ needs\.([a-z-]+)\.result \}\}$`. Job ids containing digits (e.g. plugin-tests-v2) do not match `[a-z-]+`, so the test fatals with "unknown expression" even though the YAML and actionlint are clean. Widening the class to `[a-z0-9-]+` is the minimal enabling fix; the test still fails closed when ci-ok reads a job it does not need. Any future *-v2 or otherwise digit-bearing job added to ci-ok (e.g. the reserved council-v2) hits this only if the regex is narrowed back.
