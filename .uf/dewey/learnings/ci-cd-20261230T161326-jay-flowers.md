---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-30T16:13:26Z
identity: ci-cd-20261230T161326-jay-flowers
tier: draft
as_of: "unbound-force@6a6c57ddc88c44a6ff596fc5386175d714731ad5"
---

The AGENTS.md local lock race recurs reliably in this checkout: a concurrent opencode host re-installs .opencode/ plugins and writes a gitignored .opencode/package-lock.json mid-make-plugin-test, tripping the no-lock-shipped assertion. It hit both the phase-1 and the phase-6 hard-gate checkpoints of the scaffold-v2-dual-emission run (2026-12-30). The documented remedy always works: remove the stray .opencode/package-lock.json and re-run plugin-test green; never delete node_modules. CI is unaffected. Under the /uf.unleash causality classification contract this failure is environmental — it never enters the build/test fix loop; record it in the phase checkpoint inventory and treat the gate as green over it.
