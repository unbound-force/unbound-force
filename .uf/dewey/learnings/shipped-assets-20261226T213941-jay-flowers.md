---
tag: shipped-assets
author: jay-flowers
category: pattern
created_at: 2026-12-26T21:39:41Z
identity: shipped-assets-20261226T213941-jay-flowers
tier: draft
as_of: "unbound-force@a5ded5f12446687e323621f85abfa1275dd32856"
---

When shipping generated assets via Go embed.FS, embedding drops file modes and an interrupted regeneration can leave a half-written tree. Record modes and SHA-256 hashes in a sidecar manifest, validate manifest paths at load (filepath.IsLocal + path.Clean equality + backslash rejection), verify every file's hash before use, and write the manifest LAST — an interrupted write then fails the next load loudly instead of silently passing with a partial set. Single-source the tool version pins in that manifest so CI installs, setup, and strict checks read one file.
