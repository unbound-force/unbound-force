---
tag: ci-supply-chain
author: jay-flowers
category: decision
created_at: 2026-12-11T18:53:21Z
identity: ci-supply-chain-20261211T185321-jay-flowers
tier: draft
as_of: "unbound-force@dcb486923c7445d91f2dcd2dfe181c7509c69cf2"
---

OpenSSF Scorecard 'Pinned-Dependencies' findings against npm install commands are not automatically ACCEPT items in this repo. Constitution V's content-hash rule is scoped to downloads outside a package manager's built-in verification, and the CI convention pack's SHA-pinning mandate (CI-001/CI-002) covers only `uses:` action/reusable-workflow refs — not `run:` npm commands. When the flagged command installs a fixed-version package (e.g. opencode-ai@1.19.0 from .eval/lib/pins.sh) so npm's registry integrity verification applies, and the line mirrors an already-merged workflow (ci_eval.yml) to preserve parity, the hash-pinning decision is a Gatekeeping-adjacent maintainer trade-off (digest maintenance per pin bump vs. optional hardening). Treat it as AUTHOR-DECIDES with a LOW advisory, not a mandated fix.
