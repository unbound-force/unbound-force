---
tag: path-handling
author: jay-flowers
category: gotcha
created_at: 2026-12-19T23:35:28Z
identity: path-handling-20261219T233528-jay-flowers
tier: draft
as_of: "unbound-force@ff647b4097095a6fa71f88f3fadc57f4e26a9de2"
evidence:
  - "dewey:internal/scaffold/agent_model_pins.go"
  - "dewey:internal/scaffold/scaffold.go"
---

When a predicate is defined over embedded asset paths (forward-slash, GOOS-independent — e.g. isToolOwned matching the "opencode/agents/divisor-" prefix), any call site mapping a deployed OS path into that space must use path.Join, never filepath.Join: on Windows filepath.Join emits backslashes that never match the predicate's prefixes, silently disabling the check. The divergence is invisible on unix CI because both functions produce identical strings there, so functional tests cannot distinguish them without GOOS=windows execution — the contract can only live in the mapping helper's comment (see agentAssetPath in internal/scaffold/agent_model_pins.go, SC-FR-020 change). Centralize the mapping in one helper rather than repeating the join at call sites, so the comment has a single anchor. Observed on branch opsx/uf-init-update-divisor-personas (issue #1617) on 2026-12-19.
