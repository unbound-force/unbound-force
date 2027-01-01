---
tag: ci-supply-chain
author: jay-flowers
category: pattern
created_at: 2026-12-26T17:32:07Z
identity: ci-supply-chain-20261226T173207-jay-flowers
tier: draft
as_of: "unbound-force@38831c81fba5187c5b6b0746a53eed2aee950a3c"
---

A Scorecards 'npmCommand not pinned by hash' alert on a CI job whose only purpose is verify-and-compare carries a compensating control that lowers its effective severity: a strict version gate (opts.checkStrict in internal/scaffold/shipped_generate.go) fails the job unless the installed tool equals the manifest pair, and make check-shipped byte-compares freshly generated stock files against the committed, per-file-sha256-anchored shipped files, so output-changing tampering turns a required CI gate red instead of corrupting an artifact — a tampered tool can only slip through by reproducing the committed files exactly, a pipeline no-op. Combined with exact-version npm installs sitting inside npm's registry-integrity verification (Constitution V's package-manager carve-out) and --ignore-scripts, such alerts triage to AUTHOR-DECIDES/LOW per learning ci-supply-chain-20261211T185321. The residual exposure is registry/packument compromise; if the maintainer opts in, address it with manifest-recorded tarball digests verified at install time (content-verified, not content-anchored, per learning supply-chain-20261105T162112) covering every install surface of the package — the CI job and uf setup's npm install alike — noting npm has no native digest-addressed install syntax, so the fix is pack-verify-then-install choreography. Also: code scanning only flags new diff lines, so the alert can fire on a change that raised pinning discipline (the same PR moved uf setup's @fission-ai/openspec from @latest to a manifest-pinned exact version) — read the alert against what the code replaced, not only against the scanner's ideal.
