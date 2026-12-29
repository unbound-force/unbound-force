# Implementation Plan: OpenCode v2 Migration

**Branch**: `039-opencode-v2-migration` | **Date**: 2026-12-29 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/039-opencode-v2-migration/spec.md`

## Summary

Make `main` dual-compatible (v1 + v2) across six phases (0 spike/spec, 1 plugin ports, 2 scaffold/installer/sandbox/review-action, 3 sibling-repo rollout, 4 dogfood, 5 cutover) so every merged migration pull request leaves v1 working while `main` also works on the pinned v2 (2.6.6 at spec time). Each of the four plugins (invoke-agent, uf-finale, uf-workflow, review-dispatch) gains a dual entry `{ ...Plugin.define({ id, setup }), server() }` with shared tool cores behind thin v1/v2 adapters (zod stays the source of truth, mapped to JSON Schema via `z.toJSONSchema()` for v2); committed config stays v1-shaped until cutover (v2 normalizes in memory); CI grows a v2 leg (#800) and a weekly full-council-on-v2 job (#1858); scaffold/installer/sandbox/review-action learn dual-emission, pin honor, version-matched images and two-layer isolation respectively. The approach follows the spike's evidence (R1–R7) and the locked decisions D1–D5, preserving the v1 suite, the 94% plugin coverage floor and council-gated merges throughout.

## Technical Context

**Language/Version**: Go 1.25 (`module github.com/unbound-force/unbound-force`, toolchain `go 1.25.0`) and TypeScript 5+ for the plugin suite (Node `^22.22.2 || ^24.15.0 || >=26` per `engines` — `ini@7.0.0` forces the floor; `npx -y npm@11.6.2` avoids the npm 10.9.9 Arborist crash). Plugin runtime is Bun (ships inside the opencode binary per R7; `Bun.spawn` and `Bun.YAML` stay).

**Primary Dependencies**: Go — `github.com/spf13/cobra` (CLI), `github.com/charmbracelet/log` + `lipgloss` (output), `gopkg.in/yaml.v3` + `github.com/goccy/go-yaml` (YAML preservation), `github.com/invopop/jsonschema` + `github.com/santhosh-tekuri/jsonschema/v6` (schema), `github.com/muesli/termenv`; TS — `@opencode-ai/plugin@1.19.0` (v1 SDK, retained), `@opencode/plugin@2.6.6` (v2 SDK, new exact pin alongside v1 — FR-014, `effect` override `4.1.0` via its `dist.integrity`), `zod@4.6.6` (single source of truth for args; v2 path uses `z.toJSONSchema()` + `ctx.tool.transform`), `vitest@5.0.3` + `@vitest/coverage-v8@5.0.3` + `yaml@2.9.1` (plugin tests), `@opencode/cli@2.6.6` (v2 binary source via npm exact pin + integrity, never Homebrew).

**Storage**: Filesystem only (N/A for DB). Key paths: `.opencode/plugins/{invoke-agent,review-dispatch,uf-finale,uf-workflow}/*.ts` (registered in `opencode.json`), `.opencode/lib/*.ts` (23 shared modules), `.opencode/package.json` + `internal/scaffold/assets/opencode/package.json` (dual SDK pins + provenance `plugin-package-provenance.json`), `opencode.json`/per-repo `.opencode.json` (plugin registration — stays v1-shaped on `main`, D1), `.uf/{review-matrix,model-matrix,preflight}.yaml`, `internal/scaffold/*` (embed.FS deployment + drift tests), `docs/opencode-v2-spike.md` (Phase 0 evidence), `.eval/{fixtures,council,lib/}` (eval harness), `council-review-action/` (GitHub Action), `unbound-force/containerfile` external repo (image pins `:v1`/`:v2`/`:latest`), `jflowers/dotfiles` (fleet pins, `opencode-v2` wrapper).

**Testing**: `make check` is the gate (build + `make coverage-gate` + `make plugin-test` + lint + eval-scenario sanity). Go: `go test -race -count=1 ./...`, scope-based `coverage-gate.json`, Gaze `crap-gate` (CRAP 15 / GazeCRAP 15, coverage 55, CRAPload 30/12). TS: `make plugin-test` (`vitest` 94% statements floor, enforced in `vitest.config.ts` and via FR-005 governance). Dual-period CI adds v2 leg #800 (both-leg suite, load-only-no-model-calls) and weekly full council on v2 #1858 (finalized verdict + provenance, not per-PR). Per-plugin real-binary smoke (v1 + v2) is a one-time manual check; continuous v2 confidence comes from #800. `make eval-scenarios` validates `.eval/council` key shape.

**Target Platform**: Linux primary (CI runners `ubuntu-*`, fleet dispatch `mini2`/`lap2`, Podman `>=4.3` containers, DevPod `>=0.5` optional). macOS secondary (devs, Homebrew-v2 hazard per R5 — wrapper detection must cover it). Containers: `unbound-force/containerfile` publishes `:v1`/`:v2` per-arch images. Host: single binary + Node/Bun via opencode.

**Project Type**: Single binary CLI (`cmd/unbound-force` entry) + embedded TypeScript plugin suite (scaffold `Options`/`Result`/`Run()`, `isToolOwned`, version markers) + GitHub Action composite (`council-review-action`) + container image consumer — polyglot meta repository (specs/governance/standards + shared data model).

**Performance Goals**: No new latency budget beyond current gates: `make plugin-test` < 30s, Go suite < 60s, CI v2 leg adds < 15 min and only appends checks (FR-016), weekly #1858 bounded by `3 reps × profiles` weekly on `main` (not per-PR). Plugin dual-entry adds no measurable startup cost (spread of one object + two thin adapters). `uf sandbox` version negotiation pings `opencode --version` once; `opencode-v2` wrapper XDG + worktree setup < 200ms.

**Constraints**: Gatekeeping integrity — exact SDK pins with `dist.integrity` in `plugin-package-provenance.json`, drift tests, Gaze thresholds (94% floor changes only via #780 governance), no weakened `make crap-gate`/`coverage-gate`, no mutable tags (commit SHA for actions, exact npm version for binaries). Dual-compatible `main` — no flip, no long-lived branch, committed config v1-shaped (D1); one port at a time (FR-008, shared `.opencode/lib` + scaffold mirror); every port PR keeps v1 suite green. Isolation — wrapper mandatory worktree + private XDG + explicit port when concurrent (R3/R4, FR-015). Council-gated merges (FR-004) on v1; action stays on v1 until #1707 lands (FR-022). Supply-chain — v2 installs from npm `@opencode/cli` exact version, never Homebrew; fleet pins via `jflowers/dotfiles#37`; `uf setup` defers to version managers.

**Scale/Scope**: 4 plugins (one landed as PR #1702 proof, one 14,118-line dispatch target split per FR-009 across 5 PRs), 23 `.opencode/lib` modules, 21 agents + 33 commands + packs, 14 sibling repos carrying the four plugins (FR-026 inventory) plus 2 tool-only repos (.github, homebrew-tap), 24 org repositories total in #1855 wave 2. Six phases (0–5) across 3 trackers (#1854 wave 1a here, fleet tracker wave 1b, #1855 wave 2) plus dogfood #806 and cutover #807, with `support/v1` 90-day tail and per-repo staggered cutover (FR-027).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Autonomous Collaboration — PASS

Each phase's artifacts are self-describing and discoverable via the existing envelope paths (`.uf/artifacts/{quality-report,review-verdict,unleash-summary}/`, `plugin-package-provenance.json`, `.uf/sibling-cache/`). Heroes stay async: the v2 CI legs (#800, #1858) add machine-parseable outputs (load manifest + verdict JSON) without synchronous coupling — the v1 council still reviews while the v2 legs report in parallel. No new mandatory inter-hero dependency is introduced (D4: downstream courtesy window, fleet v2 opt-in). Risk of coupling the review action to plugin internals is mitigated by the fused artifact requirement (FR-022).

### II. Composability First — PASS

Every hero remains independently installable during the dual period: Gaze (`make coverage && make crap-gate`) still runs alone against the v1 leg, the review action stays pinned to v1 until #1707, and `uf sandbox`'s version-matching is opt-in (explicit `--image` wins, FR-021). Combining v1 + v2 produces additive value (both CI legs visible, one rollback lever) without a hard prerequisite — a v1-only checkout keeps working per US1. Extension points used: convention packs, `.uf/*` matrices, scaffold ownership markers, container tags `:v1`/`:v2`; no hero requires patching another to integrate.

### III. Observable Quality — PASS

All new surfaces produce machine-parseable outputs alongside human text: #800 (CI JSON leg results + plugin load manifest), #1858 (weekly finalized verdict + provenance `correlation_id`/`head_sha`/usage/model-mismatch JSON), scaffold drift tests (both emission shapes asserted), fleet pin inventory (`.uf/sibling-repos.yaml`-style tracking). Every artifact carries provenance (`head_sha`, pinned v2 version, `plugin-package-provenance.json` integrity). Quality claims (SC-001–SC-008) are backed by rerunnable gates: `make plugin-test` at 94%, `make crap-gate`, both-leg CI, and `support/v1` 90-day archive witness. Output formats are stable (closed JSON schemas, `additionalProperties: false` on new flags like `external_directory` ask rule) so downstream tooling does not break across minor bumps.

### IV. Testability — PASS

Every new or ported component is testable without a live opencode binary by default (FR-010): `.opencode/lib` refactor yields runtime-agnostic tool cores exercised by dual-path fake clients (`server()` path vs `ctx.prompt/wait/context` path) under `make plugin-test`; scaffold dual-emission is asserted by drift tests on both shapes; installer pin honor and `external_directory` ask rule are unit-tested with `t.TempDir()` + injected PATH/mise state. Coverage strategy is named in the plan (next section): changed Go packages hit `coverage-gate.json` thresholds, plugin suite holds 94% statements, one-time real-binary smoke per plugin validates `Bun.spawn`/`Bun.YAML` and non-blocking session semantics without making CI model-call-dependent. Missing coverage blocks the build per principle.

### V. Security by Default — PASS

Supply chain: all new pins are exact with integrity — `@opencode/plugin@2.6.6` (with its `effect@4.1.0` requirement) recorded in `plugin-package-provenance.json` with `dist.integrity` + git head, and `council-review-action` pins CI actions by commit SHA (FR-005). Input validation: every new external input (v2 `OPENCODE_CONFIG_CONTENT` permission payload, `--server`/`session export` CLI shape, per-machine mise state read by dispatcher) is validated and denied by default — FR-022's fused two-layer isolation is deny-by-default (`read`/`glob`/`grep` allow list only) with a hostile-repo canary. Least privilege: `0o644`/`0o755`, no `--privileged` containers, wrapper isolates per-user HOME/XDG/worktree so a second major cannot leak. Dependency necessity: only `@opencode/plugin` is added (the `is needed` class of pin change per gatekeeping — PR #1702 precedent — alongside the already-required `@opencode-ai/plugin`); no other new dependency without a `Dependency necessity` justification.

### VI. Deterministic Execution — PASS

All mechanical procedures introduced for the migration are codified in tools with tests, not as prose to be re-reasoned: dual-emission routing (`opencode --version` major sniff), per-major config normalization check, wrapper XDG/worktree/port wiring (new `internal/setup/pins.go`-style helper with unit test), scaffold dual-shape drift assertions, and the pin-bump re-check list (FR-013: 11 items) as a `doctor` sub-check that renders `tool-rendered prescribed output` (DE-001). The only judgment stays in prose — council verdicts, cutover-gate readiness (5 criteria, FR-027), PR split sizing (FR-009). Prescribed outputs (CI leg summary, load manifest, fused permission artifact) ship with format examples adjacent to their decision points per principle.

Re-check after Phase 1: no principle flipped. If a phase later weakens a gate or relaxes validation, it fails this gate and stops.

## Project Structure

### Documentation (this feature)

```text
specs/039-opencode-v2-migration/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
unbound-force/
├── .opencode/
│   ├── agents/                 # 21 agents (AGENTS.md guidance via spec 030)
│   ├── commands/               # 33 slash commands (v1-shaped — v2 normalizes, D1)
│   ├── plugins/
│   │   ├── invoke-agent/       # Landed dual-entry proof PR #1702; pattern donor for FR-009(b)
│   │   ├── uf-finale/          # Phase 1 order position 2 (FR-008); depends on #800
│   │   ├── uf-workflow/        # Phase 1 position 3
│   │   └── review-dispatch/    # Phase 1 position 4 — 14,118 lines, split FR-009(a)–(e)
│   ├── lib/                    # 23 modules — FR-009(a) runtime-agnostic refactor target
│   │   ├── agent-executor.ts   # FR-009(b) basis for agent-executor-v2 shim
│   │   ├── preflight-declared.ts
│   │   ├── review-dispatch-*.ts
│   │   ├── review-matrix-disabled.ts
│   │   └── ...                 # 18 more
│   ├── skills/                 # Init-migrated; packs carry the same migration
│   ├── packs/                  # Convention packs (review voice, severity, etc.)
│   └── package.json            # Dual SDK pins live here (FR-014): 1.19.0 + 2.6.6
├── opencode.json               # Plugin registration (directory-form on v2, FR-018)
├── internal/
│   ├── scaffold/               # Dual-emission + mirror (#801), assets/opencode/package.json mirror,
│   │   ├── assets/             #   plugin-package-provenance.json, drift tests
│   │   ├── plugin_activation.go # Scaffold-time v2-native probe resolution
│   │   └── ...
│   ├── setup/                  # Installer pin honor (#801), mise/Homebrew detection, v2 XDG
│   ├── doctor/                 # Pin/mismatch detection (FR-015/FR-020), checks.go
│   ├── sandbox/                # Version-matched image selection (#1180), port pick
│   └── coveragegate/           # Gaze gate consumer (kept green on every port PR)
├── council-review-action/      # Phase 2 isolation replacement (#1707): fused artifact, canary
│   └── action.yml              # Stays v1-pinned until #1707; out of v2 leg until then
├── docs/
│   ├── opencode-v2-spike.md    # Phase 0 R1–R7 evidence (FR-001 artifact of record)
│   └── decisions/              # ADRs for FR-013 pin bump, FR-022 isolation, FR-021 images
├── .eval/
│   ├── fixtures/               # Nightly command evals (pins in .eval/lib/pins.sh stay v1 till cutover)
│   ├── council/                # Scored council scenarios + answer keys (baseline for #1858)
│   └── lib/pins.sh             # v1 pins through dual period; re-pinned at cutover (Assumptions)
├── cmd/
│   ├── unbound-force/          # CLI entry — no change shape, just version-aware scaffold/setup
│   └── coverage-gate/          # Scope-based gate CLI
├── .uf/                        # Matrices, preflight, sibling repos (internal, not a package)
│   ├── model-matrix.yaml       # Model provisioning (unchanged by migration; env: v2 gate items)
│   ├── review-matrix.yaml      # Reviewer registry (tool-path fix per FR-009(d) gh-CLI calls)
│   └── preflight.yaml          # Project-declared checks (v2 leg plugs in via #800)
├── schemas/                    # JSON Schemas for artifacts (HCI-01 envelope, feedback triage)
├── opencode.json               # Root registration — stays v1-shaped on main (D1), scaffold emits v2 dir
├── AGENTS.md                   # Updated for #1849 council-gating + stack pins
└── CHANGELOG.md                # Entries per FR-028, doc-gate issue before each merge
```

External repos (FR-026 rollout order, FR-003 phase boundary):
`unbound-force/gaze` · `unbound-force/dewey` · `unbound-force/replicator` · `unbound-force/website` · `unbound-force/eval-infra` · `unbound-force/intake-kit` · `unbound-force/containerfile` (hand-cut image pins, PR 37) · `unbound-force/.github` · `unbound-force/homebrew-tap` · `zero-dot-force/snake-eyes` · `zero-dot-force/bump-bot` · `zero-dot-force/vibe-check` (its init too) · `zero-dot-force/reading-stone` — plus fleet repo `unbound-force/unbound-force` itself as source of truth.

**Structure Decision**: Single binary CLI + embedded plugin suite + scaffold mirror + action + container consumer (the existing polyglot layout). No new top-level package: every new helper lives under `internal/{scaffold,setup,doctor,sandbox}` (Go, DI-friendly) or `.opencode/lib/` (TS, runtime-agnostic tool cores), preserving the `internal/` no-external-import rule. Cross-repo coordination is version-pinned, not code-shared (sibling cache + provenance JSON, not a shared library).

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| *No violations* | — | — |

The migration introduces no constitution violation to justify: it adds one SDK pin through the documented `is needed` pin-change path, enforces every existing gate (94% floor, CRAP, council), and codifies its mechanical steps in tools with coverage rather than weakening them. If a future phase proposes a gate relaxation, it must fill this table or fail the gate.

