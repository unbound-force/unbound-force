---
tag: gitignore
author: jay-flowers
category: gotcha
created_at: 2026-12-14T00:31:51Z
identity: gitignore-20261214T003151-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
---

A nested .gitignore can ignore itself and silently keep itself out of every commit: a `.gitignore` (unanchored) or `/.gitignore` (root-anchored) line inside `.opencode/.gitignore` matches that file's own path, and a `package.json`/`/package.json` line likewise ignores the tracked plugin manifest in the same directory. OpenCode's plugin activation writes exactly such lines into `.opencode/.gitignore` on the targets it touches, so the scaffold-deployed file never reached a committed tree (unbound-force issue #1465, PR #1467). Detection and repair belong in tool code, not prose: uf doctor probes with `env LC_ALL=C git -C <dir> check-ignore -q -- .opencode/.gitignore` (exit 0 = ignored → Warn; exit 1 = visible → Pass; the locale-stable not-a-repository signature is matched before other error handling), and the scaffold merge path removes the subverting lines by exact line equality under trailing-\r normalization (closed set: `.gitignore`, `/.gitignore`, `package.json`, `/package.json`) — never substring or case-insensitive matching, so user patterns merely containing those strings survive.
