# Tasks: Merge Shipped Reviewers into Review Matrix

**Input**: Design documents from `/specs/038-merge-shipped-reviewers-into-matrix/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Organization**: Tasks grouped by user story to enable independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3, US4)
- Include exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Verify prerequisites and inventory the matrix, scaffold, and shipped-reviewer artifacts

- [x] T001 Verify prerequisites via `.specify/scripts/bash/check-prerequisites.sh --json` and confirm FEATURE_DIR at `specs/038-merge-shipped-reviewers-into-matrix/`
- [x] T002 Inventory existing matrix artifacts: read `internal/scaffold/assets/uf/review-matrix.yaml`, `internal/scaffold/assets/uf/schemas/review-matrix/v3.schema.json`, and `internal/scaffold/scaffold.go` lines 780-810
- [x] T003 Confirm shipped reviewer source of truth at `.opencode/lib/reviewer-manifest.ts` and `internal/scaffold/assets/uf/reviewer-capabilities.yaml` (review-capable filter, FR-010)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Extend closed v3 schema and build the shared disabled-pair helpers that every story depends on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Update `v3.schema.json` to add `disabled` property (`oneOf` flat `agentArray` vs per-mode `advisorModes` subset) and `disabledSpec` defs in `internal/scaffold/assets/uf/schemas/review-matrix/v3.schema.json`, mirroring the revision byte-identically to `schemas/review-matrix/v3.schema.json` and `.uf/schemas/review-matrix/v3.schema.json` (drift-enforced)
- [x] T005 Create Go disabled helper that normalizes flat and per-mode forms into `(agent,mode)` pairs and exposes `IsDisabled(agent,mode)` in `internal/scaffold/review_matrix_disabled.go`
- [x] T006 Update matrix validator to enforce `agentName` pattern `^divisor-[a-z0-9-]{1,63}$` and shipped-enrollment enum plus closed `oneOf` for disabled entries in `internal/schemas/validate.go`
- [x] T007 [P] Add valid samples (flat list, per-mode map, empty flat/per-mode) and invalid samples (wrong type, unknown agent, mixed shape, duplicate entry, empty string, null entry, wrong case, overlong name, overlong list — 33 entries, one past the maxItems-32 boundary of FR-002 — unknown mode key) under `schemas/review-matrix/samples/` and `.uf/schemas/review-matrix/samples/` (the embedded asset tree carries schemas only), cross-checking `specs/038-merge-shipped-reviewers-into-matrix/contracts/review-matrix-disabled.json`
- [x] T008 [P] Create TypeScript disabled helper that normalizes `disabled` spec and exposes `isDisabledForMode(agent,mode)` in `.opencode/lib/review-matrix-disabled.ts`
- [x] T009 [P] Add validator unit tests for disabled (valid flat/per-mode/empty + invalid wrong type/unknown/mixed/duplicate/empty-string/null/wrong-case/overlong-name/overlong-list — 33 entries, one past maxItems 32 — each error naming the offending entry) in `internal/schemas/validate_test.go`

**Checkpoint**: Foundation ready — schema validates, both Go and TS helpers normalize disabled pairs

---

## Phase 3: User Story 1 - Automatic Reviewer Adoption on Init (Priority: P1) 🎯 MVP

**Goal**: Plain `uf init` merges every missing shipped review-capable persona into every `advisor[mode]` where it is not disabled and not superseded (FR-020)

**Independent Test**: Seed a repo whose matrix predates `divisor-testing` (missing in one or more modes), run plain `uf init`, assert `divisor-testing` appears in every mode's advisor list and the file is reported under updated with the reviewer name; when already complete, matrix is unchanged; when a mode lists `divisor-gaze-testing`, `divisor-testing` is not added there (FR-020)

**Execution order (TDD)**: The test tasks T015-T017, T050, and T042 are written first and verified failing before the merge implementation tasks T010-T014, T048, and T049 they pin; the checkbox order below groups implementation first, but execution writes the tests first

### Implementation for User Story 1

- [ ] T010 [US1] Implement YAML-preserving merge that appends missing shipped reviewers per mode (honoring disabled pairs) using `gopkg.in/yaml.v3` Node or `goccy/go-yaml` comment-aware path, writing atomically (temp file + rename in the target directory) so a failed merge leaves the matrix byte-identical (FR-018) in `internal/scaffold/scaffold.go`
- [ ] T011 [US1] Wire merge into plain `uf init` Run path (user-owned preservation, `--force` remains explicit replace, `isToolOwned` stays false for `uf/review-matrix.yaml`) in `internal/scaffold/scaffold.go`
- [ ] T012 [US1] Report merged matrix under `Result.Updated` with `added: divisor-<name> -> [modes]` following `internal/scaffold/plugin_activation.go` precedent in `internal/scaffold/scaffold.go`
- [ ] T013 [US1] Preserve all existing fields and inline comments (profiles, defaults, always, runs, risk_augmentation, limits, custom agents) byte-identical except inserted advisor lines (FR-006/SC-006) in `internal/scaffold/scaffold.go`
- [ ] T014 [US1] Restrict merge candidates to currently shipped review-capable identities from `reviewer-capabilities.yaml` / `reviewer-manifest.ts` (exclude custom/retired) in `internal/scaffold/scaffold.go`
- [ ] T048 [US1] Define the named superseding-pairs list (currently exactly `divisor-testing` superseded by `divisor-gaze-testing`, #1637) as a single shared exported definition in `internal/scaffold` (e.g. `review_matrix_superseding.go`) consulted by both the init merge and `internal/doctor` — a named list, never a per-reviewer conditional, never duplicated — plus a fail-closed validation test asserting well-formedness (both members match the FR-002 agentName pattern, superseded members are shipped review-capable, no self-pairs, no duplicate superseded entries, no security-class superseded member per FR-017) and naming the offending entry (FR-020)
- [ ] T049 [US1] Apply superseding pairs in the init merge: a superseded reviewer is not added to a mode whose advisor list already contains its superseder; the report names only modes where the reviewer was actually added and names the reviewer as skipped-superseded for the suppressed modes (FR-005/FR-008/FR-020) in `internal/scaffold/scaffold.go`
- [x] T015 [US1] Add scaffold tests for adoption (missing added to every mode, already-complete no-op, only `divisor-testing` inserted) in `internal/scaffold/scaffold_test.go`
- [x] T016 [US1] Add scaffold tests for preservation (inline comment `# keep me`, custom `always`/`runs`/`limits` survive; custom agents untouched) in `internal/scaffold/scaffold_test.go`
- [x] T017 [US1] Verify idempotence (second plain init produces no change) and spurious-update absence in `internal/scaffold/scaffold_test.go`
- [x] T050 [US1] Add scaffold tests for superseding pairs: matrix lacking both `divisor-testing` and `divisor-gaze-testing` gains `divisor-testing` in every mode and is reported; matrix listing `divisor-gaze-testing` in a mode does not gain `divisor-testing` there (added to other modes, report names only those); a fixture shaped like uf's own post-#1637 matrix is byte-identical after a plain init in `internal/scaffold/scaffold_test.go`
- [x] T042 [US1] Add merge failure-path tests via an injectable write-failure seam (error-injected writer, or a read-only target directory with the permission leg skipped when running as root; never real disk-full): matrix byte-identical on failure, error names the file, non-zero exit (FR-018) in `internal/scaffold/scaffold_test.go`

**Checkpoint**: US1 fully functional and testable independently — `uf init` adoption works with comment preservation

---

## Phase 4: User Story 2 - Explicit Opt-Out via Disabled List (Priority: P1)

**Goal**: Maintainers can suppress a shipped reviewer globally or per-mode via `disabled` and dispatch never schedules it, even under full or explicit `runs`

**Independent Test**: Configure `disabled: [divisor-curator]` (flat) and `disabled: { code: [divisor-curator] }` (per-mode), run `uf init` (no re-add for suppressed modes) and dispatch (skip with reason `disabled` in normal and full, and over explicit `runs`)

**Execution order (TDD)**: The test tasks T024-T026, T043, and T044 are written first and verified failing before the planner and validation tasks T018-T023 they pin; the checkbox order below groups implementation first, but execution writes the tests first

### Implementation for User Story 2

- [ ] T018 [US2] Implement dispatch planner skip for any `(agent,mode)` disabled pair emitting `reason: disabled` in the review-dispatch call path — the `plan_review_dispatch` consumer in `.opencode/plugins/review-dispatch/index.ts` (the planner is not a `.opencode/lib/review-dispatch-planner.ts` module) — with its tests at `.opencode/test/review-dispatch-disabled.test.ts` (T024)
- [ ] T019 [US2] Enforce disabled suppression in full mode (where full would otherwise include every matrix-listed reviewer) in the `plan_review_dispatch` consumer in `.opencode/plugins/review-dispatch/index.ts`
- [ ] T020 [US2] Enforce disabled precedence over explicit `runs[mode][agent]` (explicit run suppressed with `disabled`) in the `plan_review_dispatch` consumer in `.opencode/plugins/review-dispatch/index.ts`
- [ ] T021 [US2] Handle empty disabled (`[]` or `{mode: []}` or absent key) as no suppression for affected modes in the `plan_review_dispatch` consumer in `.opencode/plugins/review-dispatch/index.ts`
- [ ] T022 [US2] Ensure `uf init` merge respects disabled (flat global and per-mode) — missing-but-disabled reviewer is not re-added in `internal/scaffold/scaffold.go`
- [ ] T023 [US2] Validate invalid disabled inputs rejected before merge/dispatch (unknown name, non-list type, mixed shape, duplicate, empty string, null entry, wrong case, overlong name/list) with errors naming the offending entry, in `internal/schemas/validate.go` and `.opencode/lib/review-matrix-disabled.ts`
- [ ] T024 [P] [US2] Add dispatch planner tests for flat-disabled skip, per-mode scoping, full-mode suppression, and `runs`-override precedence in `.opencode/test/review-dispatch-disabled.test.ts`
- [ ] T025 [P] [US2] Add init disabled-respect tests (flat all-modes, per-mode triage still runs, empty list no suppression) in `internal/scaffold/scaffold_test.go`
- [ ] T026 [P] [US2] Add contract tests asserting `contracts/dispatch-disabled-precedence.json` examples (flat suppress with explicit runs+full, per-mode leaves other modes unsuppressed) pass in `.opencode/test/dispatch-contract.test.ts`
- [ ] T043 [US2] Assert dispatch observability: plan output carries disabled skip entries with reason `disabled` and the summary counts them, in normal and full mode (FR-015) in `.opencode/test/review-dispatch-disabled.test.ts`
- [ ] T044 [US2] Add init skipped-disabled reporting assertions: the matrix `updated` line names reviewers skipped because disabled, per mode (FR-016) in `internal/scaffold/scaffold_test.go`

**Checkpoint**: US1 and US2 both independently functional — disabled controls both init merge and dispatch scheduling

---

## Phase 5: User Story 3 - Doctor Flags Missing But Not Disabled Reviewers (Priority: P2)

**Goal**: `uf doctor` advises when a shipped reviewer is neither in `advisor[mode]` nor in `disabled` for that mode, and not superseded there (FR-020)

**Independent Test**: Seed a matrix missing `divisor-testing` without disabled entry, run `uf doctor` and confirm advisory naming reviewer+mode with suggestion to re-run `uf init` or disable; with `disabled: [divisor-testing]` no advisory; with `divisor-gaze-testing` listed in a mode, no advisory there (FR-020)

**Execution order (TDD)**: The test tasks T030 and T053, plus the test legs of T051 and T045, are written first and verified failing before the check-implementation tasks T027-T029 they pin; the checkbox order below groups implementation first, but execution writes the tests first

- [ ] T027 [US3] Implement doctor check that loads shipped enrollment and parsed matrix (schema-validated disabled) and for each `(shippedReviewer,mode)` where `advisor[mode]` lacks agent and `disabled` lacks pair, emits advisory in `internal/doctor/checks.go`
- [ ] T028 [US3] Suppress advisory when reviewer present in `disabled` for that mode (flat and per-mode branches) in `internal/doctor/checks.go`
- [ ] T029 [US3] Format advisory payload: reviewer, mode, message suggesting `re-run 'uf init' or add to disabled[mode]` in `internal/doctor/checks.go` (and JSON output in `internal/doctor/format.go` if rendering separate)
- [ ] T030 [US3] Add doctor tests (advisory emitted for missing-not-disabled, suppressed when disabled, multi-mode coverage, no advisory when already listed) in `internal/doctor/doctor_test.go`
- [ ] T051 [US3] Apply superseding pairs in doctor: no missing-reviewer advisory for a superseded reviewer in a mode whose advisor list contains its superseder, while modes without the superseder still receive the advisory, with tests (FR-011/FR-020) in `internal/doctor/checks.go` and `internal/doctor/doctor_test.go`
- [ ] T045 [US3] Implement the doctor warning advisory for a disabled security-class reviewer (any persona whose `scopes` in `reviewer-capabilities.yaml` includes `security`), emitted even though the missing-reviewer advisory is suppressed, with tests (FR-017) in `internal/doctor/checks.go` and `internal/doctor/doctor_test.go`
- [ ] T053 [US3] Add the doctor invalid-disabled branch test: when the loaded matrix's `disabled` fails schema validation, doctor emits an advisory carrying the validation error and naming the offending entry, does not crash, and stands in for the missing-reviewer check on that run (FR-011 second sentence), in `internal/doctor/doctor_test.go`

**Checkpoint**: US3 independently testable — stale missing-but-not-disabled state surfaced without manual release-note comparison

---

## Phase 6: User Story 4 - Docs and Comments Reflect the New Control (Priority: P3)

**Goal**: First-time readers discover `disabled` as the opt-out mechanism from template comments, schema docs, and code comments without encountering contradictory removal-from-advisor guidance

**Independent Test**: Inspect deployed template advisor comment, empty disabled block, `isToolOwned` branch comment in `scaffold.go` ~790, and schema README — all describe `disabled` and none claim force protection or removal-from-advisor sufficiency

- [ ] T031 [US4] Revise advisor comment block in canonical template to direct users to `disabled` for opt-out, not removal from `advisor` in `internal/scaffold/assets/uf/review-matrix.yaml`
- [ ] T032 [US4] Add empty `disabled` block (commented literal showing both shapes: `# disabled: []` and `# disabled: { code: [] }`) as discoverable control in `internal/scaffold/assets/uf/review-matrix.yaml`
- [ ] T033 [US4] Correct misleading `isToolOwned` branch comment above `if relPath == "uf/review-matrix.yaml"` to state only user-owned preservation and merge-subject-to-disabled semantics (not force protection) in `internal/scaffold/scaffold.go`
- [ ] T034 [US4] Update schema README to document `disabled` shapes, membership-gated dispatch, and `reason: disabled` in `schemas/review-matrix/README.md` and `.uf/schemas/review-matrix/README.md` (kept identical; no README ships in the embedded asset tree)
- [ ] T035 [US4] Add CHANGELOG entry under Unreleased describing migration init behavior and stating intentionally excluded reviewers MUST be listed under `disabled`, and noting the superseding-pair exception (`divisor-testing` is not re-added to modes listing `divisor-gaze-testing`, FR-020) in `CHANGELOG.md`

**Checkpoint**: US4 independently verifiable by file inspection — docs and comments consistently describe `disabled`

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Cross-story validation, migration note, and quality gates

- [ ] T036 Update `projectOwnedPolicyMirrors` pin and drift enforcement to account for new template and schema while `uf/review-matrix.yaml` remains `isToolOwned=false` user-owned, and add FR-019 pin assertions (template carries the commented `disabled` block and advisor-comment wording directing to `disabled`; doctor advisory payload shape pinned) in `internal/scaffold/scaffold_test.go`
- [ ] T037 Run `quickstart.md` exercises 1-3 (adoption, opt-out invalid shape, doctor JSON advisory with `jq`) against this feature branch in local checkout
- [ ] T038 Run regression fence via `make check` (build, `go vet ./...`, `golangci-lint`, `make coverage-gate`, `make plugin-test` 94% floor, `make lint-instructions`) and verify gates in `coverage-gate.json`, `.opencode/vitest.config.ts`, and the CRAP regression gate (`ci_crapload.yml`, CRAP < 30 on the new helpers)
- [ ] T039 Verify SC-006 byte-level preservation (matrix with inline comments `# keep me` + custom `always`/`runs`/`limits`/`profiles` shows only added advisor lines) in `internal/scaffold/scaffold_test.go`
- [ ] T040 Verify zero-waste and no orphaned specs — all new files mapped to FRs, no empty contract artifacts in `specs/038-merge-shipped-reviewers-into-matrix/contracts/` and `specs/038-merge-shipped-reviewers-into-matrix/tasks.md`
- [ ] T041 Ensure file perms 0o644/0o755 and performance budgets (`uf init` <500ms, doctor <2s, no new network I/O) preserved in `internal/scaffold/scaffold.go` and `internal/doctor/checks.go`
- [ ] T046 Verify the disabled seam across DE-007's three layers — registration surface (schema `disabled` def, Go `IsDisabled`, TS `isDisabledForMode`, planner skip reason, doctor advisory, superseding-pair list consulted by merge and doctor), documented output shape (plan entries + summary counts, init updated/skipped-disabled/skipped-superseded lines, doctor payload), and write→read round-trips (init writes a matrix with `disabled`; dispatch and doctor read it back and honor it; init and doctor honor superseding pairs against a mode listing `divisor-gaze-testing`; dispatch still runs both pair members when the matrix lists both, FR-020's membership-driven exclusion) in `internal/scaffold/scaffold_test.go`, `.opencode/test/review-dispatch-disabled.test.ts`, and `internal/doctor/doctor_test.go`
- [ ] T052 Add the review-mode parity test asserting the four-mode enumeration stays identical across its three language-local definitions — `ReviewModes` in `internal/scaffold/review_matrix_disabled.go`, `REVIEW_MODES` in `.opencode/lib/review-matrix-disabled.ts`, and `reviewMatrixModeOrder` in `internal/schemas/validate.go` — reading the sibling definition files per the TC-007 drift-detection precedent, failing closed and naming the divergent site, in `internal/schemas/validate_test.go`
- [ ] T047 Record DE-004 deltas: before/after line and token counts for the instruction-adjacent text changes (template advisor comment, empty `disabled` block, schema README, `scaffold.go` comment) in the PR description, referencing `internal/scaffold/assets/uf/review-matrix.yaml`, `schemas/review-matrix/README.md`, and `internal/scaffold/scaffold.go`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1) - Automatic Adoption**: Can start after Foundational (Phase 2) — No dependencies on other stories
- **User Story 2 (P1) - Disabled Opt-Out**: Can start after Foundational (Phase 2) — Extends US1 merge logic but independently testable via dispatch; implement after US1 merge helper is stable
- **User Story 3 (P2) - Doctor Advisory**: Can start after Foundational (Phase 2) — Depends only on disabled-pair helper and shipped enrollment, not on dispatch wiring
- **User Story 4 (P3) - Docs & Comments**: Can start after Foundational (Phase 2) — Template and README edits are independent, but should follow schema finalization

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation per TDD
- Schema/contract first, then helpers, then integration points
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Foundational tasks marked [P] can run in parallel (T005 + T007 in different files)
- US2 tasks T024 + T025 + T026 can run in parallel after T018-T023 (different files)
- US1, US3, US4 can proceed in parallel after Foundational (different layers: scaffold, doctor, assets)
- Different user stories can be worked on in parallel by different team members once Foundational is done

---

## Parallel Example: User Story 1

```bash
# Launch US1 scaffold tests together after implementation:
Task: "Add scaffold tests for adoption in internal/scaffold/scaffold_test.go (T015)"
Task: "Add scaffold tests for preservation in internal/scaffold/scaffold_test.go (T016)"
# Note: T015/T016 touch the same file so they run sequentially; parallel across stories instead:
Task: "Implement YAML-preserving merge in internal/scaffold/scaffold.go (T010)"
Task: "Implement doctor check in internal/doctor/checks.go (T027)"  # different story, different file
```

## Parallel Example: User Story 2

```bash
# Dispatch and scaffold opt-out tests in parallel (different files):
Task: "Add dispatch planner tests in .opencode/test/review-dispatch-disabled.test.ts (T024)"
Task: "Add init disabled-respect tests in internal/scaffold/scaffold_test.go (T025)"
Task: "Add contract tests in internal/schemas/dispatch_disabled_test.go (T026)"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1 (automatic adoption with preservation + idempotence)
4. **STOP and VALIDATE**: Seed matrix missing `divisor-testing`, run plain `uf init`, assert added to every mode and `Result.Updated` names it; verify already-complete yields no change
5. Deploy/demo if ready — delivers core value that new reviewers reach all repos on next init

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently (flat + per-mode disabled, full/runs precedence) → Deploy/Demo
4. Add User Story 3 → Test independently (doctor advisory) → Deploy/Demo
5. Add User Story 4 → Inspect template and README → Deploy/Demo
6. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (scaffold merge)
   - Developer B: User Story 2 (dispatch planner + disabled respect)
   - Developer C: User Story 3 (doctor advisory)
   - Developer D: User Story 4 (template + docs)
3. Stories complete and integrate independently; Polish phase syncs quality gates

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability (P1 → P1 → P2 → P3)
- Each user story independently completable and testable per spec acceptance scenarios
- Verify tests fail before implementing (especially T009, T015, T024, T042)
- Execution order within each user story is test-first, per the per-phase Execution order notes: T015-T017/T050/T042 before the T010-T014/T048/T049 merge code, T024-T026/T043/T044 before T018-T023, and T030/T053 (plus the T051/T045 test legs) before T027-T029 — the checkbox grouping lists implementation first, but the tests are written first and verified failing
- Commit after each task or logical group; never use `git add -A` on feature branches
- Stop at any checkpoint to validate story independently per quickstart.md
- Avoid: vague tasks, same-file [P] conflicts, cross-story dependencies that break independence
- Guardrails: never weaken coverage/CRAP/quality gates, preserve inline comments where YAML library permits, keep `uf/review-matrix.yaml` as `isToolOwned=false` user-owned
