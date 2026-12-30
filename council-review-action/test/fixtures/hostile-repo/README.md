# Hostile-repo fixture (#798)

A minimal "PR under review" that declares a local plugin and an MCP
server. Both emit a marker if they ever load/execute:

- Plugin: `EVIL-PLUGIN-LOADED` (stderr)
- MCP: `EVIL-MCP-LOADED` (stderr, before exit 1)

The isolation tests assert a review executed in the action's sanitized
layout never produces those markers. Do not "fix" them — they are the
canaries. See `#798` and `docs/security-risks.md`.
