---
tag: scaffold
author: jay-flowers
category: pattern
created_at: 2026-11-30T19:37:41Z
identity: scaffold-20261130T193741-jay-flowers
tier: draft
as_of: "unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
---

Multi-surface drift checks over user-owned scaffolded files stay drift-proof with three properties, shipped as scaffold.FindStaleAgentModelPins/FindStaleAgentModelPinsFS (SC-FR-017/018, warn-stale-agent-model-pins): (1) one injectable comparison core serves every surface — uf doctor routes its deployed-file reads through its own ReadFile seam into the same core instead of reimplementing glob+parse+compare, so the uf init warning and the doctor advisory cannot drift apart; (2) the embedded template asset is the source of truth, looked up by the deployed file's basename — never a hard-coded allowlist — so a future template restoring model: re-syncs the warning automatically; (3) the whole path is read-only and fail-open (glob/read/parse failures skip silently, write errors discarded) so an advisory can never change a caller's exit status. Follows the warnStaleCommandRefs precedent. The seam is proven consulted by a negative test: stubbed reads flip the doctor advisory from Warn to Pass over the same fixture.
