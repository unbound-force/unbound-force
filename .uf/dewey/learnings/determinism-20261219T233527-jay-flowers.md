---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:35:27Z
identity: determinism-20261219T233527-jay-flowers
tier: draft
as_of: "unbound-force@ff647b4097095a6fa71f88f3fadc57f4e26a9de2"
evidence:
  - "dewey:internal/scaffold/agent_model_pins.go"
  - "dewey:internal/scaffold/scaffold.go"
  - "dewey:internal/scaffold/agent_model_pins_test.go"
  - "dewey:internal/doctor/doctor_test.go"
---

Narrow a compensating advisory by reusing the owning tool's classification predicate, never by restating the rule: the stale-model-pin scan (internal/scaffold/agent_model_pins.go) excludes shipped Divisor personas by calling isToolOwned(agentAssetPath(base)) inside the shared FindStaleAgentModelPinsFS core, where agentAssetPath maps a deployed basename into the embedded forward-slash asset path space the predicate is defined over (path.Join, never filepath.Join — OS-native separators would never match the predicate's slash prefixes on Windows). One predicate then serves both consumers (the uf init warning and the uf doctor advisory), so the surfaces cannot drift; each consumer's test pins the exclusion alongside a user-owned control file so it cannot pass vacuously (TestWarnStaleAgentModelPins_ShippedPersonaExcluded, TestCheckStaleAgentModelPins_ExcludesShippedPersonas). Observed on branch opsx/uf-init-update-divisor-personas (issue #1617) on 2026-12-19.
