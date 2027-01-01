---
tag: scaffold
author: jay-flowers
category: gotcha
created_at: 2026-12-26T18:20:12Z
identity: scaffold-20261226T182012-jay-flowers
tier: draft
as_of: "unbound-force@f1fd48eb2c3b0bcf81eb2c0c39787b5d9ec58f91"
evidence:
  - "unbound-force#1753"
  - ".uf/artifacts/dispatch/a6e3e18e-997f-4fba-90d6-731d400376f0.json"
---

Go's embed.FS drops file permission bits, so shipping executable assets through it loses the mode. The shipped-spec-files change (unbound-force PR #1753) solves this with a sidecar manifest that records a sha256 and an octal mode per file, validates modes against a whitelist (0644/0755 only — rejects 4755 and friends), and re-verifies every file's sha256 at load time. Generation normalizes modes with a git-recordable reduction (any owner-execute bit becomes 0755, else 0644) so the recorded mode never depends on the generating machine's umask. Reuse this pattern whenever embedded assets must install with correct permissions.
