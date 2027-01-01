---
tag: opencode-v2-migration
author: jay-flowers
category: pattern
created_at: 2026-12-30T04:55:26Z
identity: opencode-v2-migration-20261230T045526-jay-flowers
tier: draft
as_of: "unbound-force@a799fd189242acd42bf6e3bfc5b1dda7308979a9"
---

Exact-pinned npm CLI installs in CI legs get a two-link provenance chain: npm's install-time tarball-vs-manifest integrity check, plus a separate post-install step asserting `npm view <pkg>@<exact-version> dist.integrity` equals a witnessed sha512 recorded beside the pin (with dist.shasum and the upstream release commit as provenance witness). A republished registry artifact then fails the job with an actionable error before the binary ever executes. Observed in unbound-force PR #1870's OpenCode v2 CI leg (the OPENCODE_V2_VERSION / OPENCODE_V2_DIST_INTEGRITY env pair in ci_local.yml), where it also answers Scorecards' pinned-dependencies flag on the unpinned npm command. Reusable for any future pinned-CLI CI leg (e.g. the v2 council eval, #1858) and for container image tags.
