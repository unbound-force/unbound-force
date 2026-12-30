---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-30T20:46:38Z
identity: review-dispatch-20261230T204638-jay-flowers
tier: draft
as_of: "unbound-force@08ef85d69433bbe90c2fa32f68fe937451ab3405"
evidence:
  - ".opencode/plugins/review-dispatch/index.ts:659"
  - ".opencode/lib/model-matrix.ts:562"
  - ".uf/artifacts/dispatch/c4d14efe-f577-436f-8bdb-4f4d9983b9fa.json"
  - "unbound-force#1853"
---

Council advisories from the review-dispatch v1+v2 port review (correlation c4d14efe, 2026-12-30, both LOW severity, verdict APPROVE WITH ADVISORIES — no action required for merge): (1) The dispatch artifact's opencode_version field is validated with /^[0-9]/ only — the leading digit is checked but the remaining 63 characters are unrestricted (control chars, newlines, semicolons pass). Safe today because the field is persisted to JSON and consumed via safeParse with degrade-to-absent, never executed — but a future shell or log consumer interpolating it without escaping would be an injection vector. Tighten to a semantic-version character allowlist when the field is touched next. (2) readAgentTemperature in .opencode/lib/model-matrix.ts validates the agent name against AGENT_DEFINITION_NAME_PATTERN (blocking ../ traversal) but the subsequent readText(`${AGENTS_DIRECTORY}/${agent}.md`) will follow a symlink planted inside .opencode/agents/ to a file outside the project. Exploit requires repo write access (already privileged), so low blast radius — worth documenting the trusted-content assumption rather than changing behavior now.
