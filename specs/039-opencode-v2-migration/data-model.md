# Data Model: OpenCode v2 Migration

**Feature**: `039-opencode-v2-migration` | **Date**: 2026-12-29 | **Spec**: [spec.md](./spec.md)

This is a strategic migration spec, not a domain-data spec. Its entities are the migration's governance and technical concepts. They map to observable artifacts (files, workflows, branches, images, flags) rather than database tables.

## Entity: Locked Decision

Locked decisions D1–D5 govern every phase (spec § Locked Decisions, FR-002).

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | `enum<D1..D5>` | required | |
| name | `string` | required | e.g. "Dual-compatible `main`" |
| binding_detail | `string` | required | The table cell text |
| source | `ref` | umbrella #797 | The amendment authority — reopening the umbrella, not a port PR, is the only way to change one |

Validation: every migration PR's description MUST cite any locked decision it touches; if it conflicts, the decision wins (FR-002).

## Entity: v2 Pin

The single exact version consumed everywhere (FR-012, FR-014, spec § Verified facts).

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| version | `string` | `^2.\d+.\d+$`, exact, no range | `2.6.6` at spec time; R7 re-verified on `2.7.0`; last v1 is `1.19.6` |
| last_v1 | `string` | `^1.\d+.\d+$` | `1.19.6` at spec time |
| companion_effect | `string` | exact npm version | `effect@4.1.0` required by `@opencode/plugin@2.6.6` (FR-014 provenance) |
| proven_on | `string` (`2.6.6`\|`2.7.0` at spec time, `^2.\d+.\d+$` thereafter) | | Spike ran R1–R6 on `2.6.6`, R7 on `2.7.0`; next bump re-checks FR-013 list |
| dual_entry_min_v1 | `string` | `>=1.18.29` | Satisfied by pinned `1.19.0` SDK (spec Assumptions) |

Surfaces that MUST carry the same pin: `.opencode/package.json` + `internal/scaffold/assets/opencode/package.json` + `unbound-force/containerfile` image + `.github/workflows/ci_local.yml` v2 leg + `.eval/lib/pins.sh` (at cutover) — FR-012.

Pin-bump re-check list (FR-013): 11 items — temperature, todos, plugin API stability, Bun availability, review-action tool surface, dispatcher CLI surface (`session export`, `--server`, no `attach`), message shapes, permission delivery (`OPENCODE_CONFIG_CONTENT` vs inert `OPENCODE_PERMISSION`), fixed serve ports, directory-form plugin path, `experimental.todo` behavior.

## Entity: Dual Entry

The plugin export form every plugin MUST carry (FR-007, FR-009, spike R2/R7).

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| plugin_id | `enum<invoke-agent,uf-finale,uf-workflow,review-dispatch>` | | Source `def id` |
| export_shape | `{ define, setup, server }` | all three present | `define = Plugin.define({ id, setup })`, spread; `server()` retained |
| host_reads | `map<major,field>` | v1 ≥1.18.29 → `server()`, v2 → `define+setup` | Schema check: v1-only never loads on v2 |
| tool_core | `shared function` | no runtime import | Business logic, testable without a binary (FR-010) |
| v1_adapter | `tool(opts)` | `zod` input | Current shape |
| v2_adapter | `ctx.tool.transform` | `JSONSchema` via `z.toJSONSchema()` | Zod→JSON Schema mapping; location captured via `ctx.location.directory` |
| invariant | `v1 suite green per PR` | FR-007/FR-008 | The 94% floor holds on every port PR |

State transition: `v1-only` → `a) lib refactor` → `b) v2 executor` → `c) dual entry` → `d) per-tool-group` → `e) verified dual` → (after `support/v1` window + no v1 consumer) `v2-only` per FR-027 cleanup.

## Entity: Phase

Phases 0–5 with prerequisites (FR-003, spec § Background + Dependencies).

| Field | Type | | Notes |
|-------|------|------|-------|
| ordinal | `0..5` | | |
| name | `string` | | spike/spec, plugin port, scaffold/installer/sandbox/action, rollout, dogfood, cutover |
| entry_gate | `criterion[]` | | See per-phase below |
| exit_signal | `string` | | What "complete" means for the next phase to start |
| tracker | `ref` | | #1854 wave 1a (here), fleet tracker's wave 1b, #1855 wave 2, #806/#807 dogfood/cutover |

| Phase | Entry gate | Exit signal |
|-------|-----------|-------------|
| 0 spike+spec | Umbrella #797 landed | This spec + `docs/opencode-v2-spike.md` merged |
| 1 plugin port | #800 v1 CI leg baseline green, council gating PR #1849 (separate) | All four plugins dual + `make plugin-test` 94% on v2 leg + #1858 scenario pass |
| 2 scaffold/installer/sandbox/action | Phase 1 + containerfile#14 first | `uf init` dual-emit, `uf setup` pin honor, `uf sandbox` version-matched, action two-layer (or v1-pinned) |
| 3 rollout | `uf 0.33.0` verdict calibration (FR-026) before any port release | Every repo re-scaffolded + both-version council wait per FR-026 |
| 4 dogfood | Phase 1–2 green + fleet plugins/dispatcher (wave 1b) + both CI legs green | `mini2-v2` friction log with no blocking item + review-task-withhold lifted at gate 1 pass |
| 5 cutover | Five gate criteria recorded holding (FR-027) | Per-repo conversions + `support/v1` + default flips + `server()` removal when no v1 consumer |

Invariant: A phase MUST NOT start before prerequisites are recorded complete (FR-003).

## Entity: Dual Period

The span from the first port to cutover (Key Entities, D1).

| Field | Type | Notes |
|-------|------|-------|
| start | commit — first port PR merge (PR #1702 already; next is uf-finale) | |
| end | commit — cutover tagged release | |
| invariants | `main` v1-shaped, `main` works on both majors, fleet stays v1, `make plugin-test` + v1 suite green per PR | SC-001/SC-002 |
| pin_enforcement | `jflowers/dotfiles#37` on every machine | FR-020/SC-006 |

## Entity: v2 Verification Surface

Surfaces that prove both-majors status (FR-015–FR-017, FR-021, spec § Spike).

| Field | Type | Notes |
|-------|------|-------|
| ci_v2_leg | workflow job #800 | per-PR, both-leg suite + load manifest (no model calls) |
| weekly_council_v2 | workflow job #1858 | weekly on `main` + manual dispatch, real council against canned scenario, finalized verdict + provenance/usage/mismatch |
| opencode_v2_wrapper | `opencode-v2` (jflowers/dotfiles + local scripts) | own XDG, mandatory worktree, explicit port (R3/R4/FR-015) |
| v2_image | `unbound-force/containerfile` | `:v1` + `:v2` Tags + version labels, `:latest→v1` until cutover |
| ocv2_user | `ocv2@mini2` / `mini2-v2` (FR-025) | Fleet dogfood machine, dual USER/HOME isolation |

## Entity: Cutover Gate

Five criteria that MUST all be recorded as holding before cutover starts (FR-027, Dependencies).

| Field | Type | Notes |
|-------|------|-------|
| c1_temperature | bool | v2 sends temperature with model requests |
| c2_todos | bool | todos stable past `experimental` |
| c3_plugin_api | bool | plugin API stable |
| c4_critical_bugs | bool | no open critical v2 compat bugs (UF) |
| c5_dogfood | bool | Phase 4 friction log clear, dogfood window completed |

All `null`/`false` → cutover MUST NOT start. Logged alongside the recorded date (SC-007).

## Entity: support/v1 Branch

Cut once at cutover from the pre-cutover commit (FR-027, D2).

| Field | Type | Notes |
|-------|------|-------|
| ref | `support/v1` | |
| cutpoint | `pre-cutover HEAD` | Not before; not after |
| receives | `critical + security fixes only` | |
| lifespan | `90 days`, then archived | D2 |
| removal_gate | no v1 consumers remain (downstream + fleet + images) | FR-027 cleanup removes `server()` only after this |

Rollback during window: revert the conversion commits → v1 operation restored (FR-027, US5 scenario 3).

## Entity: Repository (Rollout Inventory)

From FR-026's exact table (the plan's inventory of record, drift-controlled via scaffold parity test).

| Field | Type | Example |
|-------|------|---------|
| name | `string` | `gaze`, `replicator`, `snake-eyes` |
| organization | `unbound-force \| zero-dot-force` | |
| uf_plugins | `source \| scaffolded \| none` | `source` only for `unbound-force/unbound-force` |
| claude_carry | `bool` | `gaze, replicator, eval-infra, intake-kit, snake-eyes` still have `CLAUDE.md` (checked against only-AGENTS.md discovery) |
| notes | `string` | Go-tests-on-rescaffold, hand-cut image, init writer, etc. |

Full roster at plan time: `unbound-force` `unbound-force` (source), `gaze`, `dewey`, `replicator`, `website`, `eval-infra`, `intake-kit`, `containerfile` (hand), `.github` (none), `homebrew-tap` (none), `zero-dot-force` `snake-eyes`, `bump-bot`, `vibe-check`, `reading-stone`. Count derived from filesystem at execution time; the spec's table is authoritative for wave 2 scope.

## Entity: Fleet Machine

Fleet-owned dispatch target (FR-023–FR-025, US3, Dependencies).

| Field | Type | Notes |
|-------|------|-------|
| id | `string` | `mini2-v2`, `mini2`, `lap2`, fleet hub |
| os_user | `string` | `ocv2@mini2` uses its own HOME/mise/config/podman/herdr |
| major | `enum<v1,v2>` | Until Phase 4, all pinned v1 (`jflowers/dotfiles#37`); `mini2-v2` is the first v2 |
| podman | `bool` | `mini2`, `lap2` still lack — jflowers/dotfiles#388 before dogfood |
| enabled_for_dispatch | `bool` | `ocv2@mini2` toggle; `enabled=false` is the rollback (FR-025) |
| task_list_filter | `string` | Review tasks withheld while gate c1 fails; council compare split at start date |

## Entity: Third-Party Plugin Decision

Per fleet plugin not owned by UF (FR-023, dependency jflowers/dotfiles#391).

| Field | Type | Notes |
|-------|------|-------|
| plugin_id | `dynamic-context-pruning \| hashline \| ripwire` | |
| decision | `upstream-supports-v2 \| drop-or-disable-for-v2` | Documented before any fleet machine moves to v2 |
| blocker | `bool` | Only `herdr` (dispatcher integration) is a true blocker — no substitute |

## Entity: Port PR (review-dispatch Split)

Shape mandated by FR-009, ordered by FR-008.

| Field | Type | Notes |
|-------|------|-------|
| phase1_pos | `4` | review-dispatch is last of four (after invoke-agent landed, uf-finale, uf-workflow) |
| split | `(a) lib refactor — runtime-agnostic cores; (b) v2 executor+watchdog; (c) dual entry+registration; (d) per-tool-group; (e) load+e2e` | Each PR: v1 still green, v2-path tests added alongside |
| shared_probe | `map<v2 response → probe machinery>` | Part of (b) |
| registration_capture | `ctx.location.directory` | Part of (c) — v2 `content` vs v1 `output` |
| tool_groups | `review-dispatch surface + gh-CLI Bun.spawn calls` | Part of (d) |
| ci_leg | `must be landed before (c)` | FR-008: `#800` before uf-finale; `#1858` after dispatch |

## Relationships

```text
LockedDecision D1–D5 ─governs─> Phase 0..5 ─gated by─> EntryGate
                    ─binds─> PortPR (one-at-a-time) + SupportV1 + DualPeriod

Pin ─must match across─> .opencode/package.json / scaffold mirror / containerfile / CI
    ─has integrity─> plugin-package-provenance.json
    ─bump re-checks─> 11-item list (FR-013) via doctor
    ─carries─> DualEntry { server() + define/setup + zod→JSONSchema }

Phase0 spike R1–R7 ─evidence for─> DualEntry + Isolation (XDG+worktree+port) + Adapter shapes
                  ─needs re-check─> repo-write after each port (R2 caveat)

CIv2Leg #800 ─enables visibility─> PortPR (a..e) merges (both legs green)
FullCouncilV2 #1858 ─needs─> all four dual plugins + fleet (for dogfood, not for #800)
OpencodeV2Wrapper ─isolates─> one HOME per major (FleetMachine ocv2@mini2)
Sandbox ─negotiates with─> V2Image via host major sniff + --port 0
ReviewAction ─stays v1 until─> two-layer isolation (#1707) ─replaces─> --pure
Scaffold DualEmit ─serves─> Repository roster (14 org-internal downstreams + source)
Repository ─has─> CLAUDE.md carry, Go-tests-on-rescaffold, init writer flag
ThirdPartyPluginDecision ─blocks─> FleetMachine ocv2@mini2 (herdr)
CutoverGate(5) ─unlocks─> per-repo Conversions + SupportV1 cut + Default flips + server() removal
```

No database schema: every entity maps to a deterministic filesystem/CI/branch/image state witnessable via `make check`, `.git log`, or the artifact envelope.
