---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-13T21:04:53Z
identity: determinism-20261213T210453-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
---

A spec can pin determinism inside the tool contract itself: contract fixed behavior as MUST clauses over a closed, constant-enumerated set with exact-equality semantics, explicitly forbid drift toward pattern-matching/substring/case-folding, and name the owning function so the plan self-documents the DE-001 owner. Precedent: openspec/changes/fix-init-gitignore-gaps SC-FR-015 modification (removal set `.gitignore`, `/.gitignore`, `package.json`, `/package.json` contracted as a Go constant enumerated beside `opencodeGitignore` with the pure helper `subvertingOpencodeGitignoreLines` as owner) and SC-FR-019 (git check-ignore exit-code-to-Pass/Warn/Fail routing entirely inside `checkOpencodeGitignoreVisibility`). Reviewer effect: when a change touches only Go tool code and data assets with no `.opencode` instruction file and no plugin tool change (step-1 evidence: instruction-lint `delta.files: []`, tool-inventory `seam-s: []`), the spec-mode determinism checklist resolves from the design's named owners without an owner lookup, and the effort estimate stays anchored to exact-CI-command verification.
