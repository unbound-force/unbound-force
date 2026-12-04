---
tag: dependency-pins
author: jay-flowers
category: pattern
created_at: 2026-12-04T15:29:55Z
identity: dependency-pins-20261204T152955-jay-flowers
tier: draft
as_of: "unbound-force@1b651b692d46c8c010d2f3b8c7a3d110fbd19ab6"
---

In unbound-force's plugin-pin pipeline, the npm `overrides` block's resolution effect — nested copies actually landing on the overridden version — is verified only by the CI throwaway-lock OSV scan plus a manual `npm ls` recipe: `uf doctor`'s manifest-install check compares declared direct pins against installed versions but never reads `overrides` (internal/doctor/checks.go, checkManifestInstallConsistency iterates reviewPluginPackages only). The gap is cheap to close locally and network-free: after any npm install, each `overrides` entry can be compared against the version field in `.opencode/node_modules/<name>/package.json`, mirroring the existing direct-pin comparison — catching an override that silently stops applying (npm override semantics change, upstream dependency reshuffle) at `make check` time instead of at the daily scan.
