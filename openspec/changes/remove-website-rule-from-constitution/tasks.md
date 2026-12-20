<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the same group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Constitution template fix

- [x] 1.1 Remove the Cross-Repo Documentation bullet from
  `.specify/memory/constitution.md`: delete the entire
  bullet including bold lead, the `unbound-force/website`
  sentence, the before-merge sentence, and the exempt
  sentence, preserving surrounding blank-line spacing
  and all other Development Workflow bullets verbatim
- [x] 1.2 Mirror the same deletion to
  `internal/scaffold/assets/specify/memory/constitution.md`
  so the `embed.FS` copy carries the same 7-line deletion;
  verify by the identical removed hunk, anchor absence in
  both files, and a green scaffold suite (no drift test
  compares the pair)
  - Record (task 1.2): mirrored; the removed 7-line hunk
    is byte-identical to task 1.1's runtime deletion and
    nothing else changed (git diff: 7 deletions, 0
    insertions; scaffold suite green under
    `go test -race -count=1 ./internal/scaffold/...`).
    `cmp` between the two files still exits 1 at line 4 —
    pre-existing divergence: the starter template
    (v1.3.1) and the org constitution (v1.4.0) were
    byte-identical until dfb14133 amended only the
    runtime file, and TestEmbeddedAssets_MatchSource
    skips `specify/` assets, so no drift test compares
    them. The pair was not byte-identical before this
    change; the byte-identity premise in proposal §Impact,
    design D2, and SC-FR-001 was corrected per recorded
    human decision 5c514ea6-b2b7-4119-836e-0a5bbc5a68cf.
    Reconciling the remaining divergence is out of scope
    per proposal §What Changes ("No other constitution text
    is changed").
- [x] 1.3 Run `make test -run TestScaffold` (or the
  full scaffold drift suite) to confirm no drift-test
  failures — both files MUST be free of
  `unbound-force/website` and the scaffold suite MUST stay
  green
  - Record (task 1.3): green under both sanctioned forms —
    full scaffold drift suite `go test -race -count=1
    ./internal/scaffold/...` ok 121.592s (drift tests
    TestEmbeddedAssets_MatchSource and
    TestEmbeddedAssets_SingleMarker green; MatchSource
    skips `specify/` assets, so no test compares the
    runtime/mirror pair) and the `-run TestScaffold`
    filter with all five TestScaffoldOutput_* tests
    passing (ok 3.904s). Ran the go commands directly
    with the Makefile `test` recipe's exact flags
    because `make test -run TestScaffold` hands `-run`
    to make as options (this make exits 2: "invalid
    option -- 'u'"), not to go test. Anchor check:
    grep count 0 for `unbound-force/website` in both
    files; each diff stays 7 deletions, 0 insertions,
    removed hunks byte-identical.

## 2. Doctor advisory

- [x] 2.1 Add a helper in `internal/doctor/checks.go` that
  scans `specify/memory/constitution.md` under `TargetDir`
  for `unbound-force/website` (case-insensitive), returns
  `Severity: Pass` when absent or file missing, and
  `Severity: Warn` with a message naming the file and
  recommending deletion of the Cross-Repo Documentation
  bullet when present; wire the helper into the
  appropriate doctor check group (e.g., Scaffolded Files
  or a dedicated advisory section) — MUST be Warn, never
  Fail, and MUST NOT set an InstallHint that mutates the
  file
- [x] 2.2 Add unit tests in `internal/doctor/doctor_test.go`
  (or `checks_test.go`) covering: constitution with the
  stale rule returns Warn, constitution without the rule
  returns Pass, missing constitution does not error, and
  the check is Warn not Fail when firing; test both
  clean and stale fixtures
- [x] 2.3 Verify the advisory copy does not itself contain
  a well-formed clarification marker — the message text
  MUST NOT contain a bracketed phrase beginning with the
  two-word needs-clarification phrase in any of its three
  grammar forms

## 3. Verification

- [x] 3.1 Run `make check` (build, vet, lint, tests,
  coverage gate, plugin tests) — all checks MUST pass
  - Record (task 3.1): `make check` exit 0, run twice; the
    second run captured the exit status explicitly with the
    full log on disk (0 FAIL / `make: ***` lines). lint: go
    vet clean and golangci-lint "0 issues."; test: `go test
    -race -count=1 ./...` all 14 packages ok (scaffold 122s,
    sandbox 67s); build: `go build ./...` clean;
    coverage-gate: green — "0 changed package(s) within
    scope thresholds" because the gate derives changed
    packages from committed files (merge base..HEAD) and this
    change is not yet committed; internal/doctor sits in the
    manifest's helper scope (threshold 80) and measured 91.6%
    statement coverage in the profiled run, above the
    threshold it will be held to once committed.
    plugin-test: 80 files / 2891 tests passed, statements
    96.53% against the 94% floor, and the no-package-lock
    assertion held.
- [x] 3.2 Run `openspec validate
  remove-website-rule-from-constitution --type change
  --strict` — strict validation MUST pass
  - Record (task 3.2): PASS after two artifact repairs;
    the re-run exits 0 ("Change
    'remove-website-rule-from-constitution' is valid").
    The initial run exited 1 with three warnings and zero
    errors: doctor/spec.md ADDED "Doctor flags stale
    website rule" and scaffold-constitution/spec.md
    ADDED "Constitution template without website rule"
    both exceeded the 500-character requirement-text
    limit, and .openspec.yaml carried an unrecognized
    `originating_issue` key (openspec 1.14.1 knows only
    schema, created, goal, affected_areas, initiative,
    skip_specs, retire_capabilities). Repairs: (a)
    restructured DR-FR-001 and SC-FR-001 bodies under
    500 characters per the validator's own guidance,
    moving scan scope, case-insensitivity,
    target-directory, file-path, bullet-enumeration, and
    no-fragment detail into scenarios — normative
    content preserved, no requirement meaning changed;
    (b) removed the optional `originating_issue: 1618`
    key from the change's .openspec.yaml. Issue linkage
    is unaffected: /uf.finale reads the branch-scoped
    tier-routing checkpoint state
    (.uf/progress/opsx-remove-website-rule-from-
    constitution/uf.unleash.json, issue_number 1618)
    with precedence over .openspec.yaml, proposal.md
    carries "Fixes #1618" and "Closes #1618", and the
    pipeline's Closes-linkage backstop verifies the PR
    body. Unlike the unleash-interactive-clarify task
    5.4 precedent (exit 1 accepted as the warnings-only
    profile because its INFO items were archive-gated
    and structurally unfixable), every warning here was
    fixable inside this change's own artifacts and the
    task mandates a pass, so the artifacts conform to
    the validator instead of documenting an accepted
    failure profile.
- [x] 3.3 Verify fresh scaffold: run `go run ./cmd/...
  init` (or `uf init` in a temp dir) and confirm the
  deployed `.specify/memory/constitution.md` contains no
  `unbound-force/website` substring
  - Record (task 3.3): PASS — built the CLI from the
    current tree (go build -o /tmp/opencode/uf-bin
    ./cmd/unbound-force) and ran `unbound-force init` in
    a fresh git-initialized temp directory (exit 0). The
    deployed .specify/memory/constitution.md exists and
    grep counts are 0 for both `unbound-force/website`
    and "Cross-Repo Documentation" (grep exit 1 = no
    match). All eight remaining Development Workflow
    bullets are present — Branching, Code Review,
    Continuous Integration, Releases, Commit Messages,
    Spec-Driven Development, Gatekeeping Integrity,
    Phase Discipline — and the deployed file byte-matches
    the embedded mirror except for the
    `<!-- scaffolded by uf vdev -->` marker line the
    scaffold appends on deployment.
- [x] 3.4 Verify doctor flags existing constitution: copy
  a stale constitution containing `unbound-force/website`
  into a temp `TargetDir`, run `uf doctor`, and confirm
  the Warn advisory appears; then confirm a clean
  constitution produces no Warn
  - Record (task 3.4): PASS both cases, end-to-end
    through the real CLI. Stale: a temp TargetDir seeded
    with the true pre-change constitution (git show
    HEAD:.specify/memory/constitution.md, one anchor
    occurrence); `unbound-force doctor --dir <target>
    --format json` reports the check "stale website rule"
    with severity warn, a message naming
    .specify/memory/constitution.md and the legacy
    Cross-Repo Documentation rule, and an install_hint
    naming hand deletion. The run's seven failed checks
    are all environmental (podman plus missing scaffold
    files in a bare temp dir); the stale-rule check is
    not among them, so the advisory never fails the run.
    Clean: the fresh-scaffold constitution from task 3.3
    in a second temp TargetDir reports the same check as
    severity pass ("rule absent") — no Warn.
- [x] 3.5 Constitution alignment verification — confirm
  the implemented change still satisfies proposal
  §Constitution Alignment: no new cross-repo coupling,
  composable template, observable doctor output, testable
  in isolation
  - Record (task 3.5): PASS — all four assessed
    principles hold against the implemented diff (4
    files: two 7-line template deletions, +108
    checks.go, +417 doctor_test.go; go.mod untouched and
    the diff adds no imports). I Autonomous
    Collaboration: both template copies now carry zero
    `unbound-force/website` references and the doctor
    check is a local scan (os.Stat + ReadFile seam +
    strings.Contains under TargetDir) surfaced in local
    diagnostic output — no cross-repo side effect. II
    Composability First: a fresh `unbound-force init` in
    a bare temp dir deploys a constitution free of
    org-specific routing with no new dependencies. III
    Observable Quality: `unbound-force doctor --format
    json` emits the structured check (name, severity,
    message, install_hint) naming the file and the rule,
    and the false MUST that produced spurious compliance
    failures in non-UF repos is gone from the template.
    IV Testability: the check is a pure file-content scan
    behind the injected ReadFile seam with t.TempDir
    fixtures — re-verified green under `go test -race
    -count=1 ./internal/doctor/` (ok 1.163s, five
    dedicated tests including case-insensitivity and
    bounded-read), and the template side is verified by
    anchor absence in both files plus the green scaffold
    suite (task 1.3). V Security by Default and VI
    Deterministic Execution remain N/A per proposal.
