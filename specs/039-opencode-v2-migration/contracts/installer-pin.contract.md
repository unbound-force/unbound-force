# Contract: Installer Pin Honor + Accident Detection (FR-019, FR-020)

**Status**: Phase 2 contract — enforced by `internal/setup/*` tests + `internal/doctor` advisory.
**Version**: 1

## Producer

`internal/setup/*` (installer) + `internal/doctor/checks.go` (detection) + `jflowers/dotfiles#37` (fleet pin source) + `opencode-v2` wrapper (jflowers/dotfiles + local `scripts/opencode-v2`).

## Behavior

- `uf setup`: if mise (`opencode` pinned) or another explicit pin is detected, leave the binary alone — do not install a second unpinned copy via `brew` or `dnf`. The v2 install path is `npm i -g @opencode/cli@<exact>` with `dist.integrity` (verified wrapper pattern), opt-in flag only until cutover.
- Post-install guidance prints which major is installed (`opencode --version` major).
- `uf doctor`: fails (or `CRITICAL` advisory with fix: `mise use opencode@1.19.6`) when any of the following resolves v2 unexpectedly — `which -a opencode`, `brew list`/`brew --prefix` under `/opt/homebrew/bin/opencode`, mise state, PATH-order shadowing. Covers Homebrew's current `2.4.5` (R5) and unpinned `uf setup` future installs.

## Constraints

- Pin covers Homebrew copies + PATH order, not just the primary install (FR-020).
- One major per user/HOME, not per host (FR-015): detection is per-`HOME` (`which -a` respecting the current user's PATH, not a global scan).

## Acceptance

- `uf setup` when pinned: no `brew`/`dnf` invocation recorded, no PATH mutation, exit 0 with "pinned to v1" guidance.
- `uf setup --v2` (opt-in): exact npm version + integrity, target dir owned by the wrapper's XDG, never the v1 user's dirs.
- `uf doctor` on a machine with `opt/homebrew/bin/opencode` shadowing v1: advisory fires naming the shadowing path and the fix.

