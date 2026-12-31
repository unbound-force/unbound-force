---
tag: gaze
author: jay-flowers
category: gotcha
created_at: 2026-12-29T23:57:05Z
identity: gaze-20261229T235705-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
evidence:
  - "dewey:.github/workflows/ci_local.yml"
  - "dewey:scripts/crap-gate.sh"
  - "dewey:Makefile"
---

Running `make crap-gate` locally in unbound-force/unbound-force requires a gaze binary built from the exact repo ref pinned in ci_local.yml (reusable_gaze_gate.yml at commit 9b13f896…, gaze-version v2.11.0). `go install github.com/unbound-force/gaze/cmd/gaze@latest` resolves an older release that lacks `--baseline-regressions`/`--baseline-root`, so crap-gate.sh fails with "unknown flag"; the module proxy publishes no versions for that module path, so the working local recipe is: clone unbound-force/gaze, `git checkout <pinned ref>`, `go install ./cmd/gaze`. Also: `make coverage-gate` scopes changed packages from `git merge-base` — uncommitted working-tree changes are invisible to it ("0 changed packages"), so it only gates after commit.
