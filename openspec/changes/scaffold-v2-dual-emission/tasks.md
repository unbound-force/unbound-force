<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Embedded Mirror & Provenance

- [x] 1.1 Update
  `internal/scaffold/assets/opencode/package.json` to
  add pinned `@opencode/plugin@2.6.6` alongside
  `@opencode-ai/plugin@1.19.0` and `zod@4.6.6` with exact
  pins, keeping `engines` and `overrides` intact
- [x] 1.2 Update
  `internal/scaffold/testdata/plugin-package-provenance.json`
  to include `@opencode/plugin@2.6.6` in the pin set and
  set `VerifiedAt` to merge date, naming `2.6.6` in PR

Checkpoint: `go test -race -count=1
./internal/scaffold/...` passes; drift gate unchanged yet

## 2. Version-Gated Dual Emission

- [x] 2.1 Create the shared version-sniff helper as a new
  leaf package `internal/runtimeversion` (strategic spec
  task T012): major detection from `opencode --version`;
  relocate the existing `runtimeVersion` probe (today at
  `internal/scaffold/plugin_activation.go:19`) into the
  leaf package, which imports neither scaffold nor setup
  (no import cycle), with scaffold re-exporting it for
  existing callers; a well-formed major other than 1 or 2
  MUST be treated as probe failure (fail closed); the
  scaffold gate, doctor, and installer MUST delegate to
  it — single version decision point, no second detector
- [x] 2.2 Gate `uf init` emission on the shared helper per
  SC-FR-025: v1-shaped `opencode.json` / package assets
  for v1 runtimes; v2-native shapes when v2 is detected
  (`plugins` object form, `mcp.servers` nesting,
  `permissions` array, `agents`/`system`,
  `experimental.todo: true`, and the `external_directory`
  ask rule preserving v1 deny posture — an `ask`-typed
  `permissions` entry covering external directories,
  byte-matched against the golden excerpt captured from
  the verified `@opencode/cli@2.6.6` surface into
  `internal/scaffold/testdata/`, per the `ask_rule_excerpt`
  entity in data.md); fail closed on probe error,
  probe-bound expiry, or a well-formed major other than
  1 or 2 (no silent shape fallback, no partial config);
  validate operator-configured probe timeouts against the
  1–60 second range, failing fast on invalid values;
  writes stay within the target through the existing
  scaffold write path, refusing symlink escapes and
  symlink loops
- [x] 2.3 Extend scaffold drift tests in
  `internal/scaffold/scaffold_test.go` (and related) to
  assert both v1 and v2 golden shapes per SC-FR-027 with
  mocked `runtimeVersion`, including the ask-rule
  byte-match assertion and a failing case for a v2
  emission omitting the entry; keep `*-custom.md` exempt
  via `isToolOwned`
- [x] 2.4 Migrate existing individual-file plugin entries
  to v2 directory-form entries without duplicate
  registration on upgrade, idempotent on re-run, per
  SC-FR-031
- [x] 2.5 Verify the shared helper's seam per DE-007:
  registration surface (the scaffold gate, doctor, and
  installer all delegate to `internal/runtimeversion` —
  no second version detector anywhere), documented
  output shape (the helper's major-version result type),
  and a write→read round-trip test — emit a v1-shaped
  config through the scaffold path, then sniff it back
  through the helper

Checkpoint: `go test -race -count=1 ./...` passes; `make
plugin-test` plugin suite 94% floor green

## 3. Doctor

- [x] 3.1 Update `reviewPluginPackages` in
  `internal/doctor/checks.go` to include
  `@opencode/plugin` and report installed major (v1 vs v2)
  with exact version per SC-FR-030, exposing named fields
  (`installed_major`, `installed_version`) in the doctor
  JSON payload and the text output
- [x] 3.2 Update
  `internal/doctor/review_plugins_test.go` fixtures to
  cover the new pin, including the `9.9.9` broken-lock
  case and a v2-installed case asserting the named fields

Checkpoint: `go test -race -count=1 ./internal/doctor/...`
passes

## 4. Installer

- [x] 4.1 Add explicit opt-in v2 install path in
  `internal/setup/setup.go` behind the `--opencode
  <major>` value flag (`uf setup --opencode v2`),
  accepting exactly `v1` or `v2` case-sensitive and
  rejecting any other value fail-closed (empty, wrong
  case, unknown token, overlong, injection payload —
  abort before any install or detection step naming the
  received value and the accepted set, no default
  fallback, no partial state), installing
  `@opencode/cli@2.6.6` via
  npm at exact version with fail-closed integrity
  verification against the recorded sha512
  `dist.integrity` (not Homebrew), with each network step
  bounded at a 120-second configurable default validated
  against the 1–900 second range (fail fast on invalid
  values); honor
  existing
  `mise` / version-manager pins per SETUP-FR-001 — skip
  brew/dnf when a pin exists, never install unpinned on
  pinning hosts, treat detection failures as pinned, and
  keep detection reads path-safe (reject symlink-escaped,
  symlink-loop, or traversal candidates as unreadable,
  fail-safe);
  pin-honoring is absolute (no override flag); install
  failures abort with wrapped errors and no partial state
- [x] 4.2 Add post-install and doctor guidance in
  `internal/setup/setup.go` and `internal/doctor/checks.go`
  reporting which major is installed per SETUP-FR-002
  (doctor output contract owned by SC-FR-030):
  post-install summary names the installed major and
  exact version; skip reports name the detected manager

Checkpoint: `go test -race -count=1 ./internal/setup/...`
and `./internal/doctor/...` pass

## 5. Devcontainer & Provenance Probe

- [x] 5.1 Verify `opencode serve --port 4096` flags in
  `internal/scaffold/assets/devcontainer/devcontainer.json`
  remain valid on v2 CLI per SC-FR-028; add check against
  `opencode serve --help` for both majors
- [x] 5.2 Verify `plugin_activation.go`
  `runReviewPluginProbe` resolves tool definitions under
  v2 per SC-FR-029 (directory-form plugin paths,
  `pluginProbeDirectoryName` isolation, both probe phases)

Checkpoint: `go test -race -count=1
./internal/scaffold/...` passes including new probe tests

## 6. Verification

- [x] 6.1 Run full CI parity locally: `make check` (vet,
  golangci-lint, `go test -race -count=1 ./...`,
  `coverage-gate`, `plugin-test` with 94% floor, `crap-
  gate`) — v1 suite green, no gate weakened, v2 pin named
  `2.6.6` in PR per Gatekeeping
- [x] 6.2 Verify constitution alignment: autonomous
  collaboration (artifact-based, no coupling), composability
  (standalone `uf init` on either major), observable
  quality (doctor/provenance/post-install provenance with
  named fields), testability (injected deps, table-driven
  drift/doctor/setup/probe tests), security (deny-preserved
  ask rule, pin-honoring, fail-closed probe and integrity),
  determinism (single shared version gate, no
  prose-mediated branching)
- [ ] 6.3 Obtain council review approval on v1 before merge
  per epic #1854 rule; rebase onto `main` before start,
  committed config stays v1-shaped until cutover (FR-006)
- [x] 6.4 Documentation: add a CHANGELOG entry; update
  README/docs for the `--opencode v2` flag, version-manager
  pin honoring, doctor major reporting, and v2-native
  emission; file the in-repo and `unbound-force/website`
  documentation issues before PR merge (AGENTS.md
  Documentation gate)

Checkpoint: `make check` green; documentation issues filed
