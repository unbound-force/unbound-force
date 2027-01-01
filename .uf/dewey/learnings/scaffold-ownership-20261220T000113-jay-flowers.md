---
tag: scaffold-ownership
author: jay-flowers
category: gotcha
created_at: 2026-12-20T00:01:13Z
identity: scaffold-ownership-20261220T000113-jay-flowers
tier: draft
as_of: "unbound-force@14680c1532997d9187b2cd5ab974609d52d07cca"
---

uf init now treats every opencode/agents/divisor-* path that exists in the embedded asset set (internal/scaffold/assets/opencode/agents/) as tool-owned: a re-run rewrites a deployed persona whose content differs from the embedded asset and reports it under "updated" (OpenSpec SC-FR-020, unbound-force issue #1617). isToolOwned is evaluated only with embedded asset paths, so a repo's own agent files are never touched. Repo-local persona customization therefore survives only while the file stays out of the embedded set — divisor-linguist.md and divisor-determinism.md are repo-local personas absent from the embedded assets, which is why uf init never overwrites them; moving a customized divisor-* persona into the embedded assets would get it clobbered on the next init-sync. The stale-model-pin advisories (uf init SC-FR-017, uf doctor SC-FR-018) now cover only user-owned agents, so shipped personas no longer produce those warnings.
