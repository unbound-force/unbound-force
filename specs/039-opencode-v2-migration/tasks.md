# Tasks: OpenCode v2 Migration

**Input**: Design documents from `/specs/039-opencode-v2-migration/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/
**Branch**: `039-opencode-v2-migration` | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)

**Tests**: All tasks include gatekeeping validation (`make check`, `make plugin-test` 94% floor, `make coverage-gate`, `make crap-gate`). Dedicated test tasks are included where FR-010 requires dual-path fake coverage. No model-call tests on PR path (per FR-016/FR-017).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story. Phase numbering matches AGENTS.md workflow: Setup → Foundational (blocking) → User Stories in priority order → Polish. Story label `[USx]` traces each task to its spec acceptance scenarios and FRs.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Go business logic**: `internal/{scaffold,setup,doctor,sandbox,coveragegate}/`
- **Plugin suite**: `.opencode/plugins/{invoke-agent,uf-finale,uf-workflow,review-dispatch}/` + `.opencode/lib/`
- **Scaffold mirror**: `internal/scaffold/assets/opencode/`
- **Provenance**: `internal/scaffold/testdata/plugin-package-provenance.json` + `.opencode/package.json`
- **CI**: `.github/workflows/{ci_local.yml,ci_checks.yml,ci_eval_council.yml}`
- **Review action**: `council-review-action/{action.yml,scripts/,test/,docs/security-risks.md}`
- **Container**: `unbound-force/containerfile` (external, PR 37)
- **Fleet / wrapper**: `jflowers/dotfiles` + local `scripts/opencode-v2` (tracked via FR-015)
- **Docs**: `docs/{opencode-v2-spike.md,decisions/}` + `CHANGELOG.md` + `AGENTS.md`

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Establish the pin, provenance, and workspace baseline that every later phase assumes. No story work begins until pinned version is named and verified everywhere.

- [ ] T001 Verify prerequisites on branch `039-opencode-v2-migration` with clean worktree in `specs/039-opencode-v2-migration/plan.md`
- [ ] T002 [P] Re-resolve pinned v2 version at work start and record it in `specs/039-opencode-v2-migration/plan.md` header (FR-012) — verify `2.6.6` via `npm view @opencode/plugin@2.6.6 dist.integrity` and `npm view @opencode/cli@2.6.6 dist.integrity`
- [ ] T003 [P] Add `@opencode/plugin@2.6.6` exact pin alongside `@opencode-ai/plugin@1.19.0` in `.opencode/package.json` with `effect@4.1.0` override and `engines` floor unchanged
- [ ] T004 [P] Mirror pin to scaffold asset `internal/scaffold/assets/opencode/package.json` (minus `devDependencies` per D2a) so drift test holds
- [ ] T005 Update provenance record `internal/scaffold/testdata/plugin-package-provenance.json` with `dist.integrity` sha512 + git head + `verified_at` for `@opencode/plugin@2.6.6` (FR-014, FR-005 witness)
- [ ] T006 Update scaffold test expectations in `internal/scaffold/scaffold_test.go` for new pin (`TestPluginPackageInputs_ExactVersions`, `TestPluginPackageInputs_ApprovedMaintenanceProvenance`, `TestPluginPackageInputs_MirrorsMatchCanonical`)
- [ ] T007 Verify invoke-agent dual-entry proof still passes (`make plugin-test`): `.opencode/plugins/invoke-agent/index.ts` exports `{ ...Plugin.define({id, setup}), server() }` per `specs/039-opencode-v2-migration/contracts/plugin-dual-entry.contract.md` (FR-007 baseline, PR #1702)

**Checkpoint**: `make check` green (build + `coverage-gate` + `plugin-test` 94% + lint + eval-scenario sanity), no committed config flipped (v1-shaped `opencode.json` per D1/FR-006).

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core contracts, test harness, and detection infrastructure that MUST be complete before ANY user story implementation begins. Blocks all story phases per FR-003.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [ ] T008 Create runtime-agnostic domain client interface and fake implementations in `.opencode/lib/agent-executor.ts` — extract shared `InvocationProvenance` / `InvokeAgentResult` types for reuse by all ports (FR-010, RQ-04)
- [ ] T009 Create v2 execution-semantics helper handling `session.prompt` non-blocking → `wait` → `context`, `finish:"error"` guard (no throw), synthetic-parent-message filter, abort→interrupt mapping in `.opencode/lib/agent-executor.ts` (FR-011, R7)
- [ ] T010 Create fake `ctx` builder implementing domain-shaped `{ prompt, wait, context, session.* }` plus `Bun.spawn`/`Bun.YAML` pass-through stubs in `.opencode/lib/agent-executor.ts` for v2-path unit tests (FR-010)
- [ ] T011 Create per-pin-bump 11-item re-check checklist as doctor advisory check in `internal/doctor/checks.go` (temperature, todos, plugin API stability, Bun availability, review-action tool surface, dispatcher CLI surface `session export`/`--server`/no `attach`, message shapes, permission delivery `OPENCODE_CONFIG_CONTENT`, fixed serve ports `4096`, directory-form plugin path, `experimental.todo` behavior) per FR-013
- [ ] T012 Create opencode version-sniff helper (`opencode --version` major detection) in `internal/setup/pins.go` shared by scaffold, doctor, sandbox, and wrapper (FR-012/FR-015)
- [ ] T013 Implement fleet pin enforcement helper detecting `which -a opencode`, `brew list`/`brew --prefix` at `/opt/homebrew/bin/opencode`, mise pin state, and PATH-order shadowing in `internal/doctor/checks.go` (FR-020, R5 Homebrew 2.4.5 hazard)
- [ ] T014 Update AGENTS.md technology-stack pin table to reflect dual SDK pins `@opencode-ai/plugin@1.19.0` + `@opencode/plugin@2.6.6` + `zod@4.6.6` and `engines` floor `^22.22.2 || ^24.15.0 || >=26` per FR-028
- [ ] T015 Record locked decisions D1–D5 governance check in `specs/039-opencode-v2-migration/plan.md` constitution gate (FR-002) and add PR-description citation guideline to `.opencode/packs/default.md` (each migration PR cites locked decisions it touches)

**Checkpoint**: Foundation ready — domain client fakes compile, doctor 11-item checklist renders `tool-rendered prescribed output`, `make plugin-test` still green with no port yet, user story implementation can now begin in priority order per FR-008.

---

## Phase 3: User Story 1 — A Contributor Keeps Working on v1 While `main` Gains v2 Support (Priority: P1) 🎯 MVP

**Goal**: Every merged migration PR leaves `main` working on both v1 (daily workflows unchanged) and v2 (agents/commands/skills/MCP + dual-entry plugins load), with committed config v1-shaped and 94% coverage held. Covers the entire plugin-port track in order (FR-006 through FR-014).

**Independent Test**: Check out `main` with v1 binary → `make check` + daily workflows pass; same checkout with v2 binary → agents/commands/skills/MCP + dual-entry plugins load and tool list is complete. Both on same committed files (spec US1 independent test).

### Shared lib refactor (must land first per FR-008 shared `.opencode/lib` + scaffold mirror)

- [ ] T016 [US1] Extract runtime-agnostic tool cores from `.opencode/lib/review-dispatch-*.ts` into shared modules with no `opencode` import — domain contracts only, injected `client: { prompt, wait, context }` shape (FR-009a, FR-010)
- [ ] T017 [US1] Add v1-path tests driving `server()` with fake opencode client for extracted cores in `.opencode/lib/review-dispatch-*.ts` — must pass under `make plugin-test` without a real binary (FR-010)
- [ ] T018 [US1] Add v2-path tests driving `setup()` via fake `ctx` with domain-shaped client (`prompt`/`wait`/`context`) for same cores in `.opencode/lib/review-dispatch-*.ts` — both paths under `make plugin-test` (FR-010, contracts/plugin-dual-entry.contract.md acceptance)
- [ ] T019 [US1] Verify scaffold drift tests assert both emission shapes (v1-shaped vs v2-native) still only v1 on committed files — `internal/scaffold/scaffold_test.go` drift for `opencode.json` plugin entries as file paths (FR-006, D1)
- [ ] T020 [US1] Verify repo-write check after refactor (repeat spike R2): fresh checkout after `npm install --no-package-lock` leaves zero v1-relevant writes on both majors in `.opencode/` (FR-012 caveat, contracts/scaffold-dual-emit.contract.md)

### uf-finale port (position 2, depends on #800 landing per FR-008 — see T034)

- [ ] T021 [US1] Create v2 executor and shared watchdog pattern donor from PR #1702 in `.opencode/lib/agent-executor.ts` for uf-finale — adapt `prompt` non-blocking + `wait`/`context` + `finish:"error"` guard (FR-009b, FR-011)
- [ ] T022 [US1] Implement uf-finale dual entry in `.opencode/plugins/uf-finale/index.ts` — `{ ...Plugin.define({ id: "uf-finale", setup }), server() }` with zod schema → `z.toJSONSchema()` adapter, `ctx.location.directory` capture, `content` vs `output` adapter (FR-007, FR-009c, contracts/plugin-dual-entry.contract.md shape)
- [ ] T023 [US1] Add v1-path tests for uf-finale tools via fake client in `.opencode/plugins/uf-finale/index.ts` test file (FR-010, cover `Bun.spawn` sites if any)
- [ ] T024 [US1] Add v2-path tests for uf-finale via fake `ctx` domain client + `Bun.spawn`/`Bun.YAML` stubs in `.opencode/plugins/uf-finale/index.ts` test file (FR-010, FR-011 synthetic guard)
- [ ] T025 [US1] Add real-binary smoke verification (one-time manual, recorded in PR description) for uf-finale — v1 `opencode --version` + v2 `opencode-v2 --version` load with tool list complete, no model call (FR-010 continuous verification via #800)
- [ ] T026 [US1] Record uf-finale port PR with council approval on v1, `plugin-package-provenance.json` provenance, 94% floor green, committed config v1-shaped per `specs/039-opencode-v2-migration/quickstart.md` section 6 checklist

### uf-workflow port (position 3)

- [ ] T027 [US1] Implement uf-workflow dual entry in `.opencode/plugins/uf-workflow/index.ts` — spread `Plugin.define({ id: "uf-workflow", setup })` + `server()`, shared tool cores via `.opencode/lib/uf-workflow-types.ts` adapters (FR-007, FR-009c)
- [ ] T028 [US1] Add v1-path tests for uf-workflow in `.opencode/plugins/uf-workflow/index.ts` — fake client, zod-validated `tool()` wrappers (FR-010)
- [ ] T029 [US1] Add v2-path tests for uf-workflow in `.opencode/plugins/uf-workflow/index.ts` — fake `ctx`, `ctx.tool.transform` with `z.toJSONSchema()` output, `ctx.location.directory` captured at setup (FR-010, FR-011)
- [ ] T030 [US1] Handle uf-workflow v2 result shape (`content` field) and location plumbing (`ctx.location.directory`) end-to-end in `.opencode/lib/uf-workflow-types.ts` (FR-009c)
- [ ] T031 [US1] Record uf-workflow port PR checklist: council on v1, both CI legs visible, 94% held, no early flip, rollback = revert PR (FR-005, US1 scenario 4)

### review-dispatch port — split 14,118 lines per FR-009 (position 4, position 3 prerequisite)

- [ ] T032 [US1] Implement review-dispatch v2 executor + shared watchdog probe adapter mapping v2 responses onto shared probe machinery in `.opencode/lib/agent-executor.ts` (FR-009b, reuse PR #1702 pattern: `agent-executor-v2`, probe adapter)
- [ ] T033 [US1] Implement review-dispatch dual entry and registration adapters in `.opencode/plugins/review-dispatch/index.ts` — `ctx.location.directory` at setup, v2 `content` vs v1 `output` shape, registration of all tool groups (FR-009c, contracts/plugin-dual-entry.contract.md)
- [ ] T034 [US1] Implement per-tool-group migrations for review-dispatch tool surface + `Bun.spawn` gh-CLI subprocess calls in `.opencode/plugins/review-dispatch/index.ts` (FR-009d, R7 `Bun.spawn` stays — no replacement)
- [ ] T035 [P] [US1] Add v1-path tests per tool group with fake client in `.opencode/plugins/review-dispatch/index.ts` and `.opencode/lib/review-dispatch-*.ts` (FR-009d, FR-010)
- [ ] T036 [P] [US1] Add v2-path tests per tool group via fake `ctx` with domain client + watchdog probe mapping in `.opencode/plugins/review-dispatch/index.ts` (FR-009d, FR-010)
- [ ] T037 [US1] Implement load + end-to-end verification harness for review-dispatch (load probe asserts full tool list present, not just registration, via `opencode` load or `tool-inventory.ts` CLI) in `.opencode/plugins/review-dispatch/index.ts` (FR-009e, FR-011 mechanism note: record direct visibility vs Code Mode mediation)
- [ ] T038 [US1] Verify per-port repo-write parity (R2 caveat) and tool reachability for each review-dispatch PR slice (a–e) per FR-009 — each PR leaves v1 suite green and adds v2-path tests alongside unchanged v1 tests

**Checkpoint**: All four plugins dual on `main`, `make plugin-test` 94% on both v1-path and v2-path fakes, committed `opencode.json` stays v1-shaped (D1), every port PR cited D1/FR-007 and kept v1 suite green (SC-001, SC-002).

---

## Phase 4: User Story 2 — Every Migration Pull Request Is Gated by the Council and Shows Both-Majors Status (Priority: P1)

**Goal**: The council operator merges with confidence: council approval on v1 for every migration PR (stable checkout for council-lib PRs, revert on break), CI shows both v1 and v2 status, regressions on either major fail CI.

**Independent Test**: Open a port PR → council approves from stable checkout before merge, CI reports both legs green on the same commit; inject a regression on either major → CI fails (spec US2 independent test, FR-004/FR-016).

### CI v2 leg #800 (must land before uf-finale per FR-008)

- [ ] T039 [US2] Implement CI v2 per-PR job `#800` in `.github/workflows/ci_local.yml` — installs pinned `npm i -g @opencode/cli@<exact>` with integrity check, runs `npm install --no-package-lock` parity in `.opencode/` (v2 does not auto-install, R2), runs `make plugin-test` covering both v1-path + v2-path fakes at 94% floor (FR-016, contracts/ci-duall-legs.contract.md #800)
- [ ] T040 [US2] Implement load probe in `.github/workflows/ci_local.yml` v2 leg — launches pinned v2, confirms each ported plugin's full tool list present (registration + reachability, not just registration) via `opencode` load or `.opencode/lib/tool-inventory.ts` CLI, names pending plugins as `pending: <id> — expected` rather than silently skipping (FR-016, RQ-06)
- [ ] T041 [US2] Add containerfile v2 image leg companion job in `.github/workflows/ci_local.yml` for `:v2` publish path (ties to FR-021 `unbound-force/containerfile` pin, RQ-06)
- [ ] T042 [US2] Assert v1 leg unchanged throughout dual period in `.github/workflows/ci_local.yml` — same `make plugin-test` suite, only additive checks, failure on either major visible as separate required status (FR-005, FR-016 SC-003)
- [ ] T043 [US2] Pin `unbound-force/containerfile` PR 37 `2.6.6` image before any other change in that repo (until then every push rebuilds `:latest` with latest npm tag → v2) and tag `:v1`/`:v2` with version labels per architecture in `unbound-force/containerfile` (FR-021, FR-012 everywhere-same-pin) — external repo, tracked as prerequisite doc in `specs/039-opencode-v2-migration/plan.md`

### Full council on v2 #1858 (after review-dispatch port per FR-008)

- [ ] T044 [US2] Implement weekly full review council job `#1858` in `.github/workflows/ci_eval_council.yml` — runs on `main` weekly + `workflow_dispatch`, real council against small canned `.eval/council` scenario with deterministic answer key, calls providers via same dispatch matrix (FR-017, contracts/ci-duall-legs.contract.md #1858)
- [ ] T045 [US2] Assert finalized verdict + intact provenance (`head_sha`, `correlation_id`, `run_id`) and usage (`cost`, `tokens`, `model: { id, providerID, variant? }` per R7) plus model-mismatch reporting (`expected_model` vs `actual_model`) in `.github/workflows/ci_eval_council.yml` job (FR-017, FR-011)
- [ ] T046 [US2] Assert synthetic-parent-message guard and `finish:"error"` path covered in `#1858` scenario in `.github/workflows/ci_eval_council.yml` — `wait` does not throw on interrupt, cost/tokens absent (FR-011, R7)
- [ ] T047 [US2] Exclude `council-review-action` from v2 leg until #1707 lands — gate `ci_local.yml` job matrix ensures action stays v1-pinned per FR-017/FR-022 (contracts/review-action-isolation.contract.md)

### Council gating rule (FR-004)

- [ ] T048 [P] [US2] Implement stable-checkout guard for PRs touching council plugins/lib — council reviews from `main` or latest release, never self-only, approval covers merging commit, new commit after approval needs new approval, break → revert to last good release in `AGENTS.md` and `.opencode/packs/content.md` (FR-004, Dependencies #1849)
- [ ] T049 [US2] Wire council `APPROVE` required check for migration PRs in `.github/workflows/ci_local.yml` branch protection semantics — verified via per-PR checklist in `specs/039-opencode-v2-migration/quickstart.md` section 6 (FR-004)
- [ ] T050 [US2] Add weekly baseline comparison for council scores — switch lands just after weekly council eval or baseline re-run on both sides for fair comparison in `.eval/council/` harness per FR-026 (cross-story, consumed here for gating confidence)

**Checkpoint**: Port PRs show both v1 and v2 required checks, council on v1 green, `#800` load probe names pending plugins and fails on regression of any ported plugin, `#1858` weekly verdict green with provenance/usage/mismatch intact (SC-003, SC-004).

---

## Phase 5: User Story 3 — The Fleet Stays on v1 and Gains a v2 Machine Safely (Priority: P2)

**Goal**: Fleet operator keeps every dispatch machine on v1 through dual period, then brings `ocv2@mini2` (`mini2-v2`) alongside v1 with instant rollback, while fleet plugins, dispatcher, and `uf sandbox` keep working across the transition.

**Independent Test**: Fleet pinned v1 → dispatch → no machine resolves v2; enable `mini2-v2` → takes dispatches; disable → fleet returns to v1-only (spec US3 independent test). Note: waves 1b tracked in fleet dispatcher's own tracker; this phase records main-repo prerequisites and isolation contracts.

### Pin and isolation prerequisites (FR-015, FR-020)

- [ ] T051 [P] [US3] Implement `opencode-v2` wrapper enforcing three properties — own XDG (`XDG_CONFIG_HOME/DATA_HOME/CACHE_HOME/STATE_HOME` under `~/.local/share/opencode-v2/xdg/...`), mandatory git worktree (`git worktree add .opencode-v2-wt <branch>` per R4), explicit `--port` when concurrent (`--port 0` ephemeral observed `38171`, R3 default `4096` collision) in `jflowers/dotfiles` + local `scripts/opencode-v2` (FR-015, contracts/installer-pin.contract.md, research.md RQ-08)
- [ ] T052 [P] [US3] Document one-major-per-user/HOME isolation rule (second user on same host safe, second binary in same HOME only behind wrapper, `/tmp/opencode` shared per R5) in `docs/opencode-v2-spike.md` wrapper section and `internal/doctor/checks.go` advisory text (FR-015)
- [ ] T053 [US3] Verify v1 fleet pin via `jflowers/dotfiles#37` (mise `opencode 1.19.6` pinned everywhere + Homebrew + PATH order coverage per FR-020) and ensure `uf doctor` surfaces accidental v2 binary with fix `mise use opencode@1.19.6` in `internal/doctor/checks.go` (FR-020, US3 scenario 1)

### Fleet plugins and dispatcher (FR-023, FR-024 — execution in fleet tracker, prerequisites recorded here)

- [ ] T054 [US3] Record fleet plugins port order prerequisite (auto-question first → supervisor → session-search → session-notes → research-harness → debug-harness, one short-lived branch+PR per repo, v2 CI job in each org-owned repo, third-party `dynamic-context-pruning`/`hashline`/`ripwire` decision, herdr blocker) in `specs/039-opencode-v2-migration/plan.md` and `docs/decisions/` ADR for fleet waves (FR-023, US3 scenario 3)
- [ ] T055 [US3] Record fleet dispatcher dual-binary contract (detect major per machine at point of use, handle `opencode session export` replacing `opencode export`, `--server` replacing `opencode attach`, `session list --format json` unchanged, `OPENCODE_CONFIG_CONTENT` with `external_directory` allow-by-default compensation, busy/idle/done vs non-blocking re-verification) in `specs/039-opencode-v2-migration/plan.md` (FR-024, RQ-14)
- [ ] T056 [US3] Ensure `podman` availability on `mini2`/`lap2` prerequisite (`jflowers/dotfiles#388`) documented as FR-025 dogfood blocker in `specs/039-opencode-v2-migration/data-model.md` Fleet Machine entity (FR-025)

### Dogfood `mini2-v2` (FR-025)

- [ ] T057 [US3] Create `ocv2@mini2` dogfood machine definition (`mini2-v2`, own HOME, mise v2 pin, checkouts, podman storage, herdr server) in `jflowers/dotfiles#37` with scope `unbound-force checkouts only`, `enabled=false` rollback, prerequisites: plugin ports + fleet plugins/dispatcher + both CI legs green (FR-025, contracts/ci-duall-legs.contract.md)
- [ ] T058 [US3] Withhold review tasks from `mini2-v2` dispatcher list while cutover gate `c1_temperature` fails, record start-date for before/after council comparison and friction log (broken workflows, plugin diffs, normalization warnings, permission surprises) in `jflowers/dotfiles#37` dispatch config (FR-025, FR-027)

**Checkpoint**: Fleet pinned v1 everywhere, wrapper isolates v2 to `ocv2@mini2` with own XDG/worktree/port, dispatcher contract recorded, `mini2-v2` can join with instant rollback and withheld review tasks until gate 1 passes (SC-006, US3 scenarios 2–4).

---

## Phase 6: User Story 4 — Downstream Projects Keep Working on Either Major (Priority: P2)

**Goal**: Project owner running `uf init` (or upgrade) gets a project working on whichever binary the machine runs, installer respects pins, and the #962 failure class (scaffolded workflow tools absent on v2) is closed for org-internal repos.

**Independent Test**: `uf init` on v1 host → v1-shaped working project; same on v2 `ocv2@mini2` host → v2-native working project; neither disturbs machine pin; downstream repo runs either major with tools present (spec US4 independent test).

### Scaffold dual-emission (FR-018, #801)

- [ ] T059 [US4] Implement `uf init` version-gated dual emission in `internal/scaffold/scaffold.go` — sniff `opencode --version` at runtime, emit v1-shaped (file-path `plugin` entries, legacy `mcp` nesting) vs v2-native (directory `plugin` entries, `mcp.servers` nesting, `permissions` array, `experimental.todo: true`, `external_directory` ask rule) (FR-018, contracts/scaffold-dual-emit.contract.md Emission)
- [ ] T060 [US4] Handle individual-file plugin paths upgrade to directory entries idempotently (no duplicate registration) in `internal/scaffold/scaffold.go` via `plugin_activation.go` resolution (FR-018, contract drift downstream)
- [ ] T061 [US4] Add scaffold drift tests asserting both emission shapes (v1 vs v2-native) per invocation path in `internal/scaffold/scaffold_test.go` and `internal/scaffold/plugin_activation_test.go` — provenance probe resolves v2-native tool definitions (FR-018, contracts/scaffold-dual-emit.contract.md Acceptance)
- [ ] T062 [US4] Ensure `replicator init`/`gaze init`/`vibe-check` init (all `.opencode/` writers) safe on v2 and `dewey` checked per FR-026, plus handle `CLAUDE.md` still present in `gaze`/`replicator`/`eval-infra`/`intake-kit`/`snake-eyes` losing imports when only `AGENTS.md` discovered in `internal/scaffold/scaffold_test.go` (FR-026)

### Installer pin honor + accident detection (FR-019, FR-020)

- [ ] T063 [P] [US4] Implement `uf setup` pin honor in `internal/setup/setup.go` — if mise pin or explicit pin detected, leave binary alone, no second unpinned `brew`/`dnf` install, v2 path opt-in flag only until cutover, v2 installs via `npm i -g @opencode/cli@<exact>` with `dist.integrity` (verified wrapper pattern), never Homebrew (FR-019, contracts/installer-pin.contract.md Behavior, R5 hazard)
- [ ] T064 [P] [US4] Add post-install guidance printing installed major (`opencode --version` major) in `internal/setup/setup.go` (FR-019)
- [ ] T065 [US4] Ensure `uf doctor` pin-bump advisory fires naming shadowing path + fix on `opt/homebrew/bin/opencode` or PATH-order v2 in `internal/doctor/checks.go` — covers `which -a`, `brew list`, mise state (FR-020, contracts/installer-pin.contract.md Acceptance)

### Sandbox version matching (FR-021, #1180)

- [ ] T066 [P] [US4] Implement `uf sandbox` host-major sniff → default image tag `:v1` or `:v2` in `internal/sandbox/sandbox.go` (explicit `--image` wins) (FR-021, contracts/sandbox-image.contract.md Sandbox Matching)
- [ ] T067 [P] [US4] Implement mismatch hard-fail before connect (compare host vs container `opencode --version`, fail naming both versions) in `internal/sandbox/sandbox.go` (FR-021, observable quality SC-003)
- [ ] T068 [US4] Implement dual-period free-port pick (`--port 0` handshake per R3) for concurrent sandboxes (`mini2` v1 user + `ocv2`) in `internal/sandbox/sandbox.go` (FR-021)
- [ ] T069 [US4] Add doctor reporting of host major + mapped image tag in `internal/doctor/checks.go` and ensure `unbound-force/containerfile` PR 37 pins verified (separate `:v1`/`:v2` with version labels per arch, `:latest→v1` until cutover) per FR-021 (contracts/sandbox-image.contract.md Image Pins)

### Review action isolation (FR-022, #1707 — blocks v2 leg inclusion)

- [ ] T070 [US4] Implement review action v2 isolation two-layer replacement in `council-review-action/action.yml` + `council-review-action/scripts/` — layer 1 isolation by absence (sanitized PR-tree copy with `.opencode/` removed + Divisor agents copied in, `opencode --server`), layer 2 deny-by-default v2 permissions (wildcard `deny`, explicit `read`/`glob`/`grep` via `OPENCODE_CONFIG_CONTENT` since `OPENCODE_PERMISSION` inert on v2) as one fused versioned artifact (FR-022, contracts/review-action-isolation.contract.md)
- [ ] T071 [US4] Add hostile-repo fixture canary + tool-surface assertion (upstream tool additions bypassing `read`/`glob`/`grep` allow list fail suite) in `council-review-action/test/` (FR-022, contracts/review-action-isolation.contract.md Security Properties)
- [ ] T072 [US4] Document accepted costs (read-only `comments` only, allow-list entry needs test, fail-closed permission errors need careful path handling, per-mode single code path, PR-tree duplication cost) in `council-review-action/docs/security-risks.md` Layer 2 table v2 rows (FR-022, FR-028)

### Rollout prerequisites (FR-026, #1855 wave 2)

- [ ] T073 [US4] Cut and roll out `uf 0.33.0` verdict calibration everywhere before any port release (mixing verdicts invalidates comparison) per FR-026 in `CHANGELOG.md` entry
- [ ] T074 [US4] Create rollout inventory verification: each downstream repo in FR-026 table (14) checked on both majors (agents/commands/skills/plugins/MCP + one real command) and Go tests on re-scaffold PR (Gaze skips them, gaze#596) in `.uf/sibling-repos.yaml` cache (`sibling-clones/`, `sibling-cache/`) verification scripts (FR-026, data-model.md Repository entity)
- [ ] T075 [US4] Ensure switch lands just after weekly council eval or baseline re-run on both sides per FR-026, recorded in `.eval/council/` harness (FR-026, US4 cross-phase)

**Checkpoint**: `uf init` emits correct shape per host major (verified via `quickstart.md` section 3), installer honors pins, doctor detects accidental v2, sandbox version-matches with port isolation, review-action two-layer ships with canary green, rollout canary waits for both-version council before rest (SC-005, US4 scenarios 1–4).

---

## Phase 7: User Story 5 — The Release Owner Cuts Over With an Escape Hatch (Priority: P3)

**Goal**: When five gate criteria hold, release owner converts each repo to v2-native config one repo at a time (all-at-once per file), flips scaffold/installer defaults, cuts `support/v1` from pre-cutover commit, and rollback is documented as reverting conversion commits.

**Independent Test**: Record five gate criteria holding → convert one repo → verify conversion + rollback (reverting commits restores v1 operation) per US5 independent test and FR-027.

- [ ] T076 [US5] Record five cutover gate criteria evaluation before any cutover start — (1) temperature sent with model requests, (2) todos stable past `experimental`, (3) plugin API stable, (4) no open critical v2 compat bugs, (5) Phase 4 dogfood friction cleared — as `specs/039-opencode-v2-migration/data-model.md` Cutover Gate entity with date, in `docs/decisions/` ADR (FR-027, SC-007, gate MUST hold before start)
- [ ] T077 [US5] Implement per-repo staggered cutover conversion (committed config + agent frontmatter all-at-once per file, never mixed, add `experimental.todo: true` if still required + `external_directory` ask rule) in `internal/scaffold/scaffold.go` flip of `opencode.json` emission defaults plus migration script(s) for existing repos (FR-027, Out of Scope native shapes before cutover now lands per-file atomically)
- [ ] T078 [US5] Flip scaffold and installer defaults to v2-native after per-repo verification in `internal/scaffold/scaffold.go` and `internal/setup/setup.go` — defaults `v2` (FR-027)
- [ ] T079 [US5] Tag cutover release and cut `support/v1` from pre-cutover commit (not before) in `CHANGELOG.md` and git branch `support/v1` — receives only critical/security fixes for 90 days, then archived (FR-027, D2, data-model.md support/v1 Branch entity)
- [ ] T080 [US5] Document rollback as reverting conversion commits (restores v1 operation) in `docs/decisions/` and `CHANGELOG.md` (FR-027, US5 scenario 3)
- [ ] T081 [P] [US5] Migrate fleet hub order after cutover — `lap2` first, then `mini2` v1 user, other machines, hub last; flip container image `:latest→v2` in `unbound-force/containerfile` and make `uf sandbox` default to `v2` image in `internal/sandbox/sandbox.go` (FR-027)
- [ ] T082 [US5] Gate `server()` removal until after 90-day `support/v1` window and no v1 consumers remain — remove plugins' `server()` entrypoints only then, in `.opencode/plugins/*/index.ts` (FR-027, Out of Scope until window closes)

**Checkpoint**: Five gate criteria recorded holding, one repo converted + rolled back successfully, `support/v1` cut from pre-cutover commit, default flips documented with rollback path, `server()` still present until window closes (SC-007, SC-008, US5 scenarios 1–4).

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories — gatekeeping, documentation, coverage, and migration completeness signals.

- [ ] T083 [P] Enforce gatekeeping throughout — exact pins, named version per PR, documented rationale + verified SHA + rollback + review + CI, no gate weakened (94% floor only via governance #780, CI only adds checks) in `internal/scaffold/scaffold_test.go` and `internal/scaffold/testdata/plugin-package-provenance.json` checks (FR-005)
- [ ] T084 [P] Document `CHANGELOG.md` entries per user-facing change (FR-028, doc-gate issue filed before merge) and ensure `AGENTS.md` pin table stays current
- [ ] T085 [P] Update website install/getting-started pages and container image README for v2 image usage — `internal/scaffold/assets/` website scaffolding carry-forward per FR-028, at cutover (FR-028)
- [ ] T086 [P] Harden `docs/osv-transitive-scan.md` runbook for every pin bump (heading, table, `npm ls` verification recipe, provenance enumeration, per-override rollback `revert of the pin commit for the override in question`) per learnings `dependency-pins-*` (FR-005 lockstep discipline)
- [ ] T087 [P] Verify `docs/opencode-v2-spike.md` R1–R7 evidence still referenced and `docs/decisions/` ADRs for pin-bump (FR-013), isolation (FR-022), and image tags (FR-021) are complete
- [ ] T088 [P] Run `specs/039-opencode-v2-migration/quickstart.md` validation — `make check` + plugin-test 94% + `make plugin-test` both-path fakes + scaffold dual-emission manual + doctor pin detection + sandbox matching (SC-001 through SC-008)
- [ ] T089 [P] Verify all contracts green: `contracts/plugin-dual-entry.contract.md`, `contracts/ci-duall-legs.contract.md`, `contracts/scaffold-dual-emit.contract.md`, `contracts/installer-pin.contract.md`, `contracts/sandbox-image.contract.md`, `contracts/review-action-isolation.contract.md`
- [ ] T090 [P] Record v2 tool-exposure mechanism (direct visibility vs Code Mode mediation) per port PR per FR-011 assumption — documented in `docs/opencode-v2-spike.md` or PR descriptions, load manifest asserts reachability (FR-011)
- [ ] T091 [P] Audit `CLAUDE.md` carry repos (`gaze`, `replicator`, `eval-infra`, `intake-kit`, `snake-eyes`) for lost imports under only-`AGENTS.md` discovery after re-scaffold per FR-026
- [ ] T092 [P] Final `make check` + `crap-gate` + `coverage-gate` (scope-based `coverage-gate.json`) green with 0 v1-regression merges during dual period (SC-001, SC-002, technical context Target Platform / Testing)

**Checkpoint**: All contracts green, docs gate satisfied, `make check` + `crap-gate` pass, `support/v1` semantics recorded, migration traceable via decision log.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately. Establishes pin provenance witness (T005) that every later PR assumes.
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories. Domain client fakes (T008–T010) and 11-item checklist (T011) must exist before any port trusts its test harness.
- **User Stories (Phase 3+)**: All depend on Foundational completion (FR-003). Then proceed in priority / FR-008 mandated order:
  - Phase 3 US1 (P1) → Phase 4 US2 (P1) is technically interleaved: **#800 (T039–T043) MUST land before uf-finale (T021–T026)** per FR-008. Treat this as a milestone inside US1; US2's remaining work (#1858 + gating) completes after review-dispatch.
  - Phase 5 US3 (P2) → Phase 6 US4 (P2) → Phase 7 US5 (P3)
  - Or sequentially in priority order (P1 → P2 → P3) if single-track. P3 (cutover) MUST NOT start until five gate criteria held (FR-027).

- **Polish (Phase 8)**: Depends on all desired user stories being complete. Runs after Phase 7 or incrementally as each story lands.

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational. Internally ordered: lib refactor (T016–T020) → uf-finale (T021–T026, gated on #800 T039) → uf-workflow (T027–T031) → review-dispatch split (T032–T038, 5 PRs a→e). Each PR leaves v1 green (SC-001).
- **User Story 2 (P1)**: Can start after Foundational. Its `#800` slice is a prerequisite for US1's second port; its `#1858` slice and council gating (T048–T050) depend on review-dispatch (T038) completing. So US2 starts early, finishes late — coordinate via shared milestone.
- **User Story 3 (P2)**: Can start after Foundational + US1/US2 both CI legs green. Fleet plugins/dispatcher prerequisites (T054–T056) are in fleet tracker but their contracts are recorded here before `mini2-v2` joins.
- **User Story 4 (P2)**: Can start after Foundational + US1 (any port proves dual shape). Scaffold dual-emit (T059–T062), installer (T063–T065), sandbox (T066–T069), review-action isolation (T070–T072) are parallelizable except action stays out of v2 leg until T070–T072 land.
- **User Story 5 (P3)**: Can start after US1–US4 + five gate criteria recorded (T076). Staggered per repo (T077), tag + support/v1 (T079), fleet/image flips (T081), deferred server() removal (T082) after window.

### Within Each User Story

- Fakes / contracts before adapters (T008 → T016 → T022/T027/T033)
- Tool cores before tool-group migrations (T016 → T034)
- V1-path tests alongside V2-path tests per PR (FR-010) — both under `make plugin-test`
- Core implementation before integration (e.g., executor b → entry c → per-tool d → e2e e per FR-009)
- Drift tests + load probe before merge (quickstart.md section 6 checklist)
- Story complete before next priority per FR-008 one-at-a-time (except US1/US2 interleaving noted)

### Parallel Opportunities

- All Setup `[P]` tasks marked can run in parallel (T002–T004)
- Foundational `[P]` tasks T009–T010, T012–T013 can run in parallel within Phase 2 (different files)
- After lib refactor (T016), uf-finale v1-test / v2-test / dual-entry (T022–T024) can run in parallel (different test files within one plugin)
- After Foundational, T059 scaffold vs T063 installer vs T066 sandbox can run in parallel (different packages)
- Polish tasks T083–T092 all marked `[P]` can run in parallel after stories
- Different user stories can be worked on in parallel by different team members only if FR-008 one-at-a-time is honored within US1 (sequential ports, parallel tasks limited to tests within one port PR)

---

## Parallel Example: User Story 1 (uf-finale slice)

```bash
# Launch independent tasks for the uf-finale port slice together:
Task: "Implement uf-finale dual entry in .opencode/plugins/uf-finale/index.ts"            # T022
Task: "Add v1-path tests for uf-finale via fake client in .opencode/plugins/uf-finale/index.ts"  # T023
Task: "Add v2-path tests for uf-finale via fake ctx in .opencode/plugins/uf-finale/index.ts"     # T024

# Launch scaffold drift assertions in parallel with installer checks:
Task: "Add scaffold drift tests asserting both emission shapes in internal/scaffold/scaffold_test.go"  # T061
Task: "Implement uf setup pin honor in internal/setup/setup.go"                                  # T063
```

## Parallel Example: User Story 2 (#800 leg)

```bash
# #800 leg and its companion are independent jobs:
Task: "Implement CI v2 per-PR job #800 in .github/workflows/ci_local.yml"                  # T039
Task: "Add containerfile v2 image leg companion job in .github/workflows/ci_local.yml"    # T041
Task: "Implement stable-checkout guard for council plugins/lib PRs in AGENTS.md"          # T048
```

## Parallel Example: Phase 2 Foundational

```bash
Task: "Create v2 execution-semantics helper in .opencode/lib/agent-executor.ts"           # T009
Task: "Create fake ctx builder in .opencode/lib/agent-executor.ts"                        # T010
Task: "Create opencode version-sniff helper in internal/setup/pins.go"                   # T012
Task: "Implement fleet pin enforcement helper in internal/doctor/checks.go"               # T013
```

---

## Implementation Strategy

### MVP First (User Story 1 Only — but note US2 coupling)

1. Complete Phase 1: Setup — pin everywhere, provenance witness, invoke-agent still dual (T001–T007)
2. Complete Phase 2: Foundational — runtime-agnostic contracts, fakes, 11-item checklist, version sniff, doctor pin detection (T008–T015) **CRITICAL — blocks all stories**
3. Land CI v2 leg #800 (T039–T043) — required before uf-finale per FR-008, so front-load this slice of US2 even in MVP
4. Complete US1 lib refactor (T016–T020) + uf-finale port (T021–T026) — smallest increment that proves `main` dual-compatible
5. **STOP and VALIDATE**: `make check` green (v1 + v2 legs), committed config v1-shaped, council approved on v1, both CI legs visible per quickstart.md section 1–2–6 (US1 scenarios 1–3, SC-001/SC-002)

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add `#800` leg → per-PR v2 signal live without model calls
3. Add US1: uf-finale → Test independently (`make plugin-test` both paths) → Demo both binaries (MVP: one plugin dual beyond proof)
4. Add US1: uf-workflow → Test independently → Demo
5. Add US1: review-dispatch split a→e → Test each PR independently → Demo (5 PRs, each leaves v1 green, each adds v2-path tests alongside v1)
6. Add US2: `#1858` weekly council + council gating polish → full SC-004
7. Add US3: Fleet wrapper + pin contracts → `mini2-v2` joins (`enabled=false` rollback)
8. Add US4: Scaffold dual-emit + installer + sandbox + review-action isolation + rollout canary → SC-005
9. Add US5: Cutover (gated on five criteria) → `support/v1` + flips → server() removal deferred
10. Polish: Docs, gatekeeping, runbook, CLAUDE.md audit, final `crap-gate`
11. Each story adds value without breaking previous stories (FR-005 FR-006 FR-016 FR-026 invariants)

### Parallel Team Strategy

With multiple developers (subject to FR-008 one-at-a-time within US1):

1. Team completes Setup + Foundational together
2. After #800 lands (T039 milestone):
   - Developer A: US1 uf-workflow (T027–T031)
   - Developer B: US3 fleet prerequisites / wrapper (T051–T058) — fleet tracker
   - Developer C: US4 scaffold drift + installer pin honor (T059–T065)
3. Serialize review-dispatch slices a→e on one developer (shared lib collision)
4. After review-dispatch e (T038): Developer A picks up US2 #1858 (T044–T047), Developer B US4 sandbox + action (T066–T072), Developer C US4 rollout inventory (T073–T075)
5. Stories complete and integrate via council-gated merges (FR-004); every merge rebased onto `main` (council plugins change most days per FR-006)

---

## Notes

- `[P]` tasks = different files, no dependencies. Absence of `[P]` means task depends on an earlier task in the same phase (e.g., lib refactor before executor) — execute that dependency first.
- `[Story]` label maps task to specific user story for traceability — e.g., `[US1]` traces to spec § User Story 1 acceptance scenarios (dual-compatible `main`).
- Each user story should be independently completable and testable per its Independent Test (spec). For US1 that means both binaries on same commit; for US2 that means CI shows both legs with regression failure; for US3 that means fleet `enabled` toggle; for US5 that means revert restores v1.
- Verify tests fail before implementing — especially `make plugin-test` v2-path fakes: add placeholder failing test first, then implementation, per TDD (FR-010).
- Commit after each task or logical group (one PR per port slice per FR-009, not one commit per file).
- Stop at any checkpoint to validate story independently — the spec's FR-003 entry gate prevents starting the next phase without the prior exit signal recorded.
- Avoid: vague tasks (every task names a file), same file conflicts (parallel marker respects file ownership), cross-story dependencies that break independence (except the documented #800→uf-finale coupling, which is explicitly gated).
- **Scaffold/tool scope reminder**: `.opencode/lib/` refactor is runtime-agnostic (no opencode import) — if a task introduces an opencode import there, it has crossed a boundary and must be reworked (FR-010).
- **Gaze floor**: 94% statements floor changes only via governance (#780) per FR-005 — do not weaken `vitest.config.ts` threshold to make a port pass.
- **Invoke-agent proof**: PR #1702 already landed; T007 is verification, not re-implementation.
- **External repos**: `unbound-force/containerfile` and `jflowers/dotfiles` tasks produce PRs in those repos, not in this one — track them via #37 / #800 context and link from migration PR descriptions.

