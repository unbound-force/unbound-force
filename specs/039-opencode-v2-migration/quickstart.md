# Quickstart: Verify the OpenCode v2 Migration Locally

**Feature**: `039-opencode-v2-migration` | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md) | **Branch**: `039-opencode-v2-migration`

This is the manual parity check for the dual-compatible `main`. It runs without a provider key (no model calls except the optional weekly #1858 path).

## Prereqs

- Go 1.25+, Node 22+ (`engines` floor), `npm` 11.6.2 via `npx -y npm@11.6.2`, Podman 4.3+ optional.
- Checkout on `039-opencode-v2-migration` (or `main` post-merge). No `make coverage && make crap-gate` secrets needed.

```bash
git checkout 039-opencode-v2-migration
git status --short  # clean
```

## 1. Both-leg suite on `main` checkout (US1 scenario 1+3)

```bash
make check              # Go vet + lint + tests -race -count=1 + coverage-gate + plugin-test (94% floor) + eval-scenarios
# Expected: CI OK path — all checks pass, both v1+mimicked-v2 plugin paths green, no v1 regression.
```

Sanity of committed config staying v1-shaped (D1):

```bash
jq '.plugin' opencode.json            # file-path entries until cutover (no dir entries on main yet)
jq 'has("experimental")' opencode.json
cat .opencode/package.json | jq '{deps: .dependencies, ov: .overrides}'
# deps: "@opencode-ai/plugin":"1.19.0" (+ after FR-014: "@opencode/plugin":"2.6.6") , ov.effect="4.1.0" when pinned
```

## 2. v2 plugin load probe without a real v2 binary (US1 scenario 2, FR-010)

This is the fake-`ctx` leg that #800 runs for real:

```bash
make plugin-test         # 94% floor, exercises server() + define/setup fakes
# Expected: all plugins declare their tools; pending ones noted "pending: <id> — expected" until ported.

# Optional — real-binary probe when you have the wrapper:
opencode --version
opencode-v2 --version    # jflowers/dotfiles wrapper: own XDG + mandatory worktree + explicit --port
opencode-v2 --port 0 --print-logs 2>&1 | head   # v2 load without auto-installing deps
(cd .opencode && npx -y npm@11.6.2 install --no-package-lock)  # parity install (R2)
opencode-v2 run "Reply with exactly: pong"   # smoke that plugins load (requires Ollama or provider)
```

## 3. Scaffold dual-emission on this checkout (US4 / FR-018)

```bash
tmp=$(mktemp -d)
opencode --version  # note major v1
uf init --target "$tmp/proj-v1"   # or: go run ./cmd/unbound-force init ...
jq '.plugin' "$tmp/proj-v1/opencode.json"   # v1 shape

opencode-v2 --version || echo "no v2 wrapper — second line skipped"
# uf init --target "$tmp/proj-v2" emits v2-native (dir entries, mcp.servers, permissions array, experimental.todo, external_directory ask)
# Verify:
#   jq '.plugin' "$tmp/proj-v2/opencode.json"      # directory entries
#   jq '.permissions' "$tmp/proj-v2/opencode.json"  # array, deny-by-default
#   jq '.experimental.todo' "$tmp/proj-v2/opencode.json"
rm -rf "$tmp"
```

Drift tests (CI-enforced) assert both shapes; this step is the human analogue.

## 4. Installer pin honor + accident detection (FR-019/FR-020)

```bash
uf doctor 2>&1 | sed -n '/opencode/p'
# Expected: which major is installed, and no CRITICAL for v2 shadowing when pinned to v1.
# Inject a fake shadowing binary on PATH in a temp HOME to see the advisory fire:
PATH_WITH_SHADOW="$(mktemp -d):$PATH"; printf '#!/bin/sh\necho 2.6.6\n' > "$PATH_WITH_SHADOW/../shadow-bin" 2>/dev/null || true
# (Unit tests in internal/setup + internal/doctor cover this deterministically; manual host injection is not portable.)
```

## 5. Sandbox version matching (FR-021)

```bash
uf sandbox --help | sed -n '/--image/p'
# When Podman is present:
#   uf sandbox --dry-run 2>&1 | grep -E 'host .* major|mapped image'
#   Explicit flag still wins: uf sandbox --image localhost/opencode-dev:local-v1
```

## 6. What "green both majors" looks like on a port PR

A port pull request is well-formed when (per FR-004/FR-007/FR-008/FR-016/SC-001–SC-003):

- [ ] `make check` + `make plugin-test` (94%) + `make coverage-gate` green on the v1 leg.
- [ ] CI shows both v1 and v2 legs (v2 leg #800 added before `uf-finale` port) — regression on either major fails.
- [ ] Council approval on v1 recorded for the merging commit (PRs touching council plugins/lib reviewed from stable `main`/release, never self-only).
- [ ] `plugin-package-provenance.json` cites `dist.integrity` + git head for every new exact pin; rollback is documented as "revert PR".
- [ ] No committed file flipped to v2-native (committed config stays v1-shaped, D1).

## 7. Rollout + cutover signals (for the release owner)

- Rollout (Phase 3/#1855): `uf 0.33.0` calibration release is everywhere before any port release ships; canary re-scaffold sees both majors council wait; Go tests on the re-scaffold PR; weekly council-eval baseline re-run if not just after a weekly baseline.
- Cutover (Phase 5/FR-027): five gate criteria recorded holding (`temperature`, todo stabilization, plugin API stable, no critical v2 bugs, dogfood friction cleared); per-repo all-at-once-per-file conversion; default flips; `support/v1` cut from pre-cutover commit (90-day critical/security only); revert is the rollback; `server()` removed only after no v1 consumer remains.

