---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-13T21:29:08Z
identity: determinism-20261213T212908-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
evidence:
  - ".uf/artifacts/dispatch/d74f07e9-9b91-4ebe-b504-7444db8892b5.json"
---

Spec Review Mode determinism checklist pass exemplar (fix-init-gitignore-gaps, openspec, iteration 2 — zero findings): when a change's artifacts plan only Go tool code and touch no .opencode/ instruction files and no plugin .ts, DE-004/DE-006/DE-007/DE-008 are not applicable rather than violated, and the checklist passes on evidence the artifacts themselves supply: (a) proposal.md explicitly assesses Constitution Principle VI naming the owning function per deterministic procedure (design D1 names subvertingOpencodeGitignoreLines for the closed-removal-set line filter; D5 names checkOpencodeGitignoreVisibility for git exit-code-to-Pass/Warn/Fail routing), (b) tasks.md lands every fixed procedure in that Go code with table tests through injected ReadFile/WriteFile/ExecCmd seams and pins exact CI-derived verification commands (go test -race -count=1 ..., make lint, make check). Deterministic tool evidence scopes the rules cheaply: instruction-lint --base <base> --changed returning delta.files: [] proves no instruction file changed (no IL-040/041/042 hints, DE-004 untriggered) and tool-inventory --seams returning [] proves no plugin tool changed (DE-006/DE-007 untriggered); owner lookups for the planned procedures confirm no existing plugin tool or script performs them, so the existing Go CLI surface extended in place (uf init's ensureOpencodeGitignore merge path, uf doctor's checkScaffoldedFiles group) is the owner of record — a new pure helper (content-string in, present-subverting-lines out) plus a new check (Options in, CheckResult out) is the contract shape.
