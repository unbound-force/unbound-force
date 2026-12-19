---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:35:30Z
identity: test-quality-20261219T233530-jay-flowers
tier: draft
as_of: "unbound-force@ff647b4097095a6fa71f88f3fadc57f4e26a9de2"
evidence:
  - "dewey:internal/scaffold/agent_model_pins_test.go"
  - "dewey:internal/doctor/doctor_test.go"
---

When narrowing a scan to exclude a class of files, pair the exclusion assertion with a same-shape control that still reports — e.g. a user-owned agent's stale model pin in the same repo alongside the excluded shipped persona (TestWarnStaleAgentModelPins_ShippedPersonaExcluded, TestCheckStaleAgentModelPins_ExcludesShippedPersonas). Without the control, the exclusion test passes vacuously through any wiring bug that skipped every file. Assert both directions: the excluded name is absent from the output AND the control name is present with its exact value. Observed on branch opsx/uf-init-update-divisor-personas (issue #1617) on 2026-12-19.
