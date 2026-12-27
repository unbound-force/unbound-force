# Design: init-keep-speckit-files

## Context

`uf init` initializes sub-tools through the `simpleTools` table
(`internal/scaffold/scaffold.go`). Each entry has a sentinel
path, first-time args, and — since commit 37a97665 — optional
`installed` globs and `keepArgs`. When a sentinel is missing but
an installed glob matches, `initSimpleTool` runs the tool with
`keepArgs` so the agent files already in the repo survive. The
openspec entry has this; the specify entry does not, and the
customizations refresh (`RefreshCustomizations`) misclassifies
what keep mode writes.

## D1: specify keepArgs is `--integration none`

Verified against specify 1.5.1:

- `specify init --here --integration none --offline --force`
  creates `.specify/scripts` (the sentinel) and the shared
  `.specify/` scaffolding, writes NOTHING outside `.specify/`,
  preserves `.specify/memory/`, and rewrites
  `.specify/templates/*` (a no-op for repos whose templates
  match stock).
- `--integration generic` errors without `--integration-options`
  carrying `--commands-dir`.
- Omitting `--integration` defaults to copilot and writes
  `.github/skills/`.
- `--force` is required: the asset walk always leaves the target
  non-empty, and without it specify refuses non-interactively.
- `--ignore-agent-tools` (used in staging stock generation) only
  skips CLI checks, not agent file writes — it is not a keep
  mode.

Rejected: skipping the delegation when the glob matches. The
sentinel would stay missing on every future run, and a fresh
clone would never get the shared `.specify/` scaffolding
(templates, workflows, state files) that committed commands
expect around them. Keep mode creates the sentinel once and
leaves the rest to the refresh.

`installed` covers `.opencode/commands/speckit.*.md` only:
specify 1.5.1 writes no skills, and every file it writes in
`.opencode/` matches that glob.

## D2: stock scripts classify as ScriptFixes, not Edited

Keep mode writes stock `.specify/scripts` — the pre-shellcheck
form. The lock holds the fixed form. `compareLock`'s first case
(hash mismatch → Edited) therefore blocks the refresh on files
`uf init` itself just wrote.

The classification lives in `compareLock` because that is where
"what is an edit" is defined. The new case: when the on-disk
Speckit script's `fixScriptLint` output hashes to the locked
value, the file is the stock form of the locked, fixed script —
uf's own doing — and classifies as a missing shellcheck fix,
which a refresh restores. Guards:

- `!f.Accepted`: an accepted edit never reclassifies; acceptance
  is the user's explicit override.
- `isSpeckitScript(path)`: only Speckit scripts go through
  `fixScriptLint`; commands and skills keep the strict
  hash check.
- Hash equality of the FIXED form: content that does not
  transform back to the locked bytes stays Edited.

Version-drift safety follows from the last guard: if the
installed specify version differs from the one the lock
records, its stock scripts do not fix to the locked bytes and
the refresh stays blocked — the conservative behavior.

Rejected: restoring the fixed scripts inside `initSubTools`
after keep mode. That duplicates refresh logic in the sub-tool
phase, races the refresh that runs moments later, and hides the
transition from `git diff`.

## D3: keep mode's tracked-file churn is accepted

`--integration none` rewrites `.specify/` state files
(`integration: none` in `init-options.json` and
`integration.json`, fresh `installed_at` in the manifests).
The refresh that follows in the same `uf init` run restores
them — they are installed but not locked, so `selectFiles`
copies the shipped content over them unconditionally. If the
refresh fails, the churn is git-visible and revertable, and the
error states why. This matches how the openspec keep mode
creates `openspec/` files that a repo ignoring `openspec/`
never tracks.

## D4: test strategy — overwriting, argument-aware stand-ins

The fake `specify`/`openspec` in `customization_test.go` already
overwrites files for any `init` call. It becomes
argument-aware: keep-mode invocations (an arg equal to `none`,
from `--integration none` / `--tools none`) write no agent
files, and `specify init` only creates
`.specify/memory/constitution.md` when absent — specify's
`--force` merge semantics preserve user-owned memory (verified
against 1.5.1).

The end-to-end tests run `initSubTools` and
`RefreshCustomizations` back to back — the two phases of
`cmd/unbound-force`'s init — with the stand-ins writing real
files, then assert:

1. Keeper repo (shipped files + lock, `openspec/` absent):
   keep-mode openspec init runs, no stock lands on any command
   or skill, the refresh is up to date, and a second run changes
   nothing.
2. A user-edited command plus a refresh trigger (changed
   instructions hash, as on a uf upgrade): the refresh stops,
   naming ONLY the edited file, and the edit survives.
3. An empty repo: both tools run their first-time invocations,
   and the refresh installs the customized shipped files over
   the stand-ins' stock.
4. The speckit analog: a custom injected shipped set (supported
   versions, rule-complete commands, `lintedScript` as the
   locked script) with `.specify/scripts` removed. Keep mode
   writes the stock script; `fixScriptLint(stock) == locked`
   classifies it as a fix; the refresh restores it; the whole
   run is tree-neutral and the second run changes nothing.

The speckit analog uses a custom `shippedSet` (the
`CustomizationOptions.shipped` injection point) because the real
embedded set's stock preimage cannot be reconstructed
hermetically from the fixed files it ships; the custom set
carries a hand-built stock/fixed pair whose fixed form is
computed by the real `fixScriptLint` in the test.

A recorder-level test (`TestInitSubTools_SpecifyKeepsInstalled
Files`) pins the invocation table next to its openspec twin,
and a `compareLock` unit test pins the classification directly.
