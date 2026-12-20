---
tag: scaffold
author: jay-flowers
category: gotcha
created_at: 2026-12-20T00:01:14Z
identity: scaffold-20261220T000114-jay-flowers
tier: draft
as_of: "unbound-force@14680c1532997d9187b2cd5ab974609d52d07cca"
---

When reusing an ownership predicate defined over embedded asset paths (forward-slash prefix matches such as isToolOwned's "opencode/agents/divisor-") from a scan over deployed OS files, map the deployed basename into asset-path space with path.Join, never filepath.Join — filepath.Join emits OS-native separators that would never match the prefix predicates on Windows. Applied as agentAssetPath in internal/scaffold/agent_model_pins.go (SC-FR-020 change, PR for issue #1617).
