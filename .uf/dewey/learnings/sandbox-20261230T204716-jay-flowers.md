---
tag: sandbox
author: jay-flowers
category: gotcha
created_at: 2026-12-30T20:47:16Z
identity: sandbox-20261230T204716-jay-flowers
tier: draft
as_of: "unbound-force@bbdd11c22925ab41a6078a26dfc0ed4a0fab8eeb"
---

opencode v2 `serve` has no auth-disable flag: the v2 server generates a random password printed only to the container logs, so `uf sandbox attach` against a v2 host fails with 401 because nothing plumbs the password to the attach client. Isolation proof from the manual verification on opsx/sandbox-opencode-major-matching, 2026-12-30: exporting OPENCODE_PASSWORD (v2's own env passthrough) renders the full v2 TUI over attach — the transport, port selection, and health path all work; only auth plumbing is missing. Kept out of scope by design.md D4 (flags + health paths audit only) and tracked as unbound-force/unbound-force#1908; docs/usage.md, docs/cli-reference.md, and CHANGELOG.md state the limitation so users are not surprised. Any future work adding v2 attach support should read the server password from the container logs (or inject one) rather than trying a v1-style --no-auth flag that v2 does not offer.
