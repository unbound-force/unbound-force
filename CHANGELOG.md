# Changelog

All notable changes to this project are documented in this file.
Each entry follows the format: `- <change-name>: <summary>`.

## Unreleased

### Added
- nightly-eval-setup: fixed the nightly command evals, which had
  failed every night. `review-council-empty-reviewer` changed
  `opencode.json` without committing it, so its rebase failed once
  that file stopped being gitignored. It now also pins every
  reviewer the matrix enrolls and turns risk augmentation off, so
  no reviewer escapes the 64-token limit. The mini repo build used
  `rsync` without `--checksum`, which could skip the ticked
  `tasks.md` when two files shared a size and mtime.
  `feature-clean`, the change meant to have no defects, now follows
  MP-013, MP-016 and MP-018, and its `Lookup` no longer resolves
  `refs/heads/x` to a tag named `x`. `make eval-scenarios` now builds
  every nightly fixture too, offline, so a broken setup fails on the
  PR. Scored council scenarios share `feature-clean`, so their
  results are not comparable with baselines from before this change.
- phase-1-ci-full-review-council-run-under: CI now runs the full
  review council under OpenCode v2 weekly. The new `council-v2`
  job in `ci_eval_council.yml` installs the pinned
  `@opencode/cli@2.6.6` into an isolated prefix behind a
  `dist.integrity` provenance witness (fails before install if the
  registry artifact changed under the pin), runs the canned
  `defective-seeded` scenario with a planted deterministic child
  interrupt — the variant's `0-base` hook, gated on a job-local
  env var, remaps `divisor-determinism` to the lightweight
  profile and the 30 s tier window in the mini repo's
  base-commit review matrix, so one advisor-planned reviewer is
  wall-clock-interrupted every run without touching the reviewed
  diff or the answer key — and fail-closed asserts the finalized
  verdict, provenance, usage and model reporting plus the two v2
  execution semantics (CI-FR-010: the synthetic parent-message
  guard, one answer per child, and the `finish:"error"` path with
  absent cost/tokens). The v1 weekly legs and the nightly fixture
  sharing the variant build it unchanged, and `make
  eval-scenarios` checks the plant offline (inert without the
  env, anchor-named failure, invisible to the diff). No existing
  job, threshold or pin changed, and the v2 binary never feeds
  `council-review-action/`. (Spec:
  openspec/changes/phase-1-ci-full-review-council-run-under,
  #1858)
- opencode-v2-review-dispatch-port: the `review-dispatch`
  plugin exports a dual v1+v2 entry
  (`{ ...Plugin.define({ id, setup }), server() }`) so the same
  source loads under OpenCode v1 and OpenCode v2 (#1853, Phase 1
  fourth and final port after invoke-agent's proof-of-pattern #1702,
  uf-finale #1851 and uf-workflow #1852 — all four plugins are now
  ported). All 26 tools register on both majors from one shared
  registry built data-driven — one zod 4 schema and one core per
  tool: the v1 `server()` keeps the `{ tool: { ... } }` registry map
  returning `{output}`, and the v2 path registers all 26 through one
  `ctx.tool.transform` call with a JSON Schema input derived via
  `z.toJSONSchema`, returning `{content}`; the JSON envelope inside
  is unchanged and every v2 description equals its v1 descriptor's.
  The gh subprocess surface is consolidated onto the new
  runtime-agnostic `.opencode/lib/gh-spawn.ts` — the plugin itself
  now has zero direct `Bun.spawn` sites, and every spawn in the seam
  is an argument array (`["gh", ...args]`, no shell, no BunShell;
  Bun 1.4.4 probe-verified on the pinned `@opencode/cli@2.6.6`).
  The dispatch executor fan-out runs through the shared
  `agent-executor-v2` + `executor-watchdog.ts` on v2 (non-blocking
  `session.prompt`, `wait`+`context` reads, abort handling, usage
  from the assistant message), and model-matrix temperature is
  carried on v2 through the `context` session hook
  (`SessionDomain.hook("context")` writing
  `SessionRequestOptions.temperature`, scoped to the dispatched
  agent's primary requests, advisory) — the first plugin to carry
  temperature on v2. Dispatch artifacts record the running OpenCode
  version in one additive payload field `opencode_version`
  (schema 1.1.0 → 1.2.0: new `schemas/review-dispatch/v1.2.0.schema.json`
  + `samples/v1.2.0/` + README version-table row; `v1.1.0`
  untouched; old artifacts validate without the field and existing
  consumers — `read_dispatch_artifact`, `consolidate_dispatch`,
  field-outcomes, the feedback-triage join — parse new artifacts
  unchanged). The scaffold mirrors (the plugin plus
  `.opencode/lib/gh-spawn.ts` as a new tool-owned lib asset and the
  extended `model-matrix.ts`) are overwritten byte-identical in the
  same commit, so `uf init` emission stays in sync, and the v2
  plugin load check now classifies `review-dispatch` as dual-entry,
  asserting its 26-tool registration. v2-path seam tests
  (`.opencode/test/review-dispatch-v2.test.ts`,
  `dispatch-agent-run-v2.test.ts`,
  `review-dispatch-opencode-version.test.ts`) drive the tool groups
  through a fake v2 Context — registration parity, input-schema
  parity, `{content}` output shapes, temperature carriage and
  cross-major artifact round-trips; all v1 tests pass unchanged.
  Package pins are unchanged — `@opencode/plugin` 2.6.6,
  `@opencode-ai/plugin` 1.19.0, `zod` 4.6.6 and `effect` 4.1.0 were
  already exact-pinned by the earlier ports. (Spec:
  openspec/changes/port-review-dispatch-v1-v2, #1853)
- scaffold-v2-dual-emission: `uf init` now emits version-gated output,
  branching on the shared version probe relocated into the new
  `internal/runtimeversion` leaf package (SC-FR-025, strategic task
  T012) — the single version decision point, importing neither scaffold
  nor setup: scaffold re-exports it for existing callers, doctor and
  setup delegate to it. A v1 runtime receives today's v1-shaped
  `opencode.json` and package assets unchanged; a v2 runtime receives
  v2-native shapes: `plugins` object form, `mcp.servers` nesting, a
  `permissions` array, `agents`/`system` entries,
  `experimental.todo: true`, and the `external_directory` ask rule
  that preserves v1's deny-by-default posture under v2's
  allow-by-default — the entry travels in the emitted `opencode.json`
  and byte-matches the golden excerpt captured from the verified
  `@opencode/cli@2.6.6`. When the version cannot be determined — probe
  error, expiry (5 s default, configurable 1–60 s via
  `scaffold.probe_timeout_seconds`), or a well-formed major other than
  1 or 2 — `uf init` fails closed: a prominent error, no silent shape
  fallback, no partial configuration. Existing v1 individual-file
  plugin entries migrate to v2 directory form without duplicate
  registration, idempotent on re-run (SC-FR-031), and scaffold drift
  tests assert both golden shapes against a mocked probe — including a
  failing case for a v2 emission omitting the ask rule — with
  `*-custom.md` packs staying exempt (SC-FR-027). The embedded mirror
  `internal/scaffold/assets/opencode/package.json` gains the pinned
  `@opencode/plugin@2.6.6` alongside `@opencode-ai/plugin@1.19.0`,
  with the `plugin-package-provenance.json` pin set updated
  (SC-FR-026). `uf doctor`'s `reviewPluginPackages` covers the new pin
  (the `9.9.9` broken-lock fixture included), and the opencode check
  reports the installed major and exact version through named fields —
  `installed_major` and `installed_version` in the JSON payload,
  "installed — v2 (2.6.6)" in the text output (SC-FR-030, the single
  owner of that doctor output contract). `uf setup --opencode v2` is
  the opt-in v2 install path until cutover (SETUP-FR-002): the flag
  accepts exactly `v1` or `v2`, case-sensitive — anything else aborts
  before any install or detection step, naming the received value and
  the accepted set, with no default fallback and no partial state —
  and installs `@opencode/cli@2.6.6` via npm (never Homebrew), each
  network step bounded (120 s default, configurable 1–900 s via
  `setup.npm_timeout_seconds`) and verified fail-closed against the
  recorded sha512 `dist.integrity`. Version-manager pins are honored
  absolutely (SETUP-FR-001): an opencode managed by `mise`/`asdf` or
  explicitly pinned is left alone — never a second unpinned copy
  through brew or dnf, no override flag, detection failures treated as
  pinned — and the post-install summary names the installed major and
  exact version. The devcontainer's `opencode serve --port 4096` flags
  are verified against both majors' serve help (SC-FR-028), and the
  provenance probe resolves tool definitions under v2 with
  directory-form plugin paths (SC-FR-029). Committed config stays
  v1-shaped until cutover (D1, FR-006); on a v1 runtime there is no
  observable change. (Spec: openspec/changes/scaffold-v2-dual-emission,
  Fixes: #801, Docs: #1905, unbound-force/website#877)
- opencode-v2-uf-workflow-port: the `uf-workflow` plugin exports a dual
  v1+v2 entry (`{ ...Plugin.define({ id, setup }), server() }`) so the
  same source loads under OpenCode v1 and OpenCode v2 (#1852, Phase 1
  third port after invoke-agent's proof-of-pattern #1702 and uf-finale
  #1851). All 42 tools (checkpoint/progress state, git operations, PR
  checkout, review-thread handling, feedback triage, and the unleash
  delegate/branch-gate machinery) register on both majors from one
  shared registry built data-driven — one zod 4 schema and one core
  per tool: the v1 `server()` keeps the `{ tool: { ... } }` registry
  map returning `{output}`, and the v2 path registers all 42 through
  one `ctx.tool.transform` call with a JSON Schema input derived via
  `z.toJSONSchema`, returning `{content}`; the JSON envelope inside is
  unchanged, every v2 description equals its v1 descriptor's, and
  `setup()` captures `location.directory` once because ToolContext no
  longer carries it on v2. Checkpoint files under `.uf/progress/` keep
  their format and path layout, so a workflow started on one major
  resumes on the other. `/uf.unleash`'s todos dependency is surfaced,
  not assumed: `setup()` probes the host's registered tool list
  (fail-open) and, when the todo tool is absent (v2 hides it behind
  `experimental.todo`), threads a diagnostic naming the missing tool
  and the config fix into the two todo-tracking tools' envelopes
  (`uf_delegate_command`, `uf_unleash_detect_resume`). No Bun probe was
  needed — the plugin has no direct subprocess spawns (0 `Bun.spawn`
  sites; git and gh run through the injected `GitExec`/`GhRunner`
  seams). Package pins are unchanged — `@opencode/plugin` 2.6.6,
  `@opencode-ai/plugin` 1.19.0, `zod` 4.6.6 and `effect` 4.1.0 were
  already exact-pinned by the earlier ports. The scaffold mirrors (the
  plugin plus `.opencode/lib/agent-executor.ts` and
  `agent-executor-v2.ts`) are overwritten byte-identical in the same
  commit, so `uf init` emission stays in sync, and the v2 plugin load
  check now classifies `uf-workflow` as dual-entry, asserting its
  42-tool registration (`review-dispatch` remains v1-only until
  ported). v2-path seam tests (`.opencode/test/uf-workflow-v2.test.ts`)
  drive the tools through a fake v2 Context with a shared per-test
  subprocess router (`.opencode/test/helpers/subprocess-router.ts`)
  faking git and gh — registration parity, input-schema parity, the
  documented `{content}` output shape, and ok/error round-trips
  through both majors; all v1 tests pass unchanged. (Spec:
  openspec/changes/port-uf-workflow-v1-v2, #1852)
- uf-finale-gh-argv: `uf-finale`'s four `gh` subprocess call sites
  (`uf_finale_pr_context`'s pr-view and repo-view, `uf_finale_create_pr`,
  `uf_finale_ci_poll`'s merge pre-check) now execute through
  `execFileSync("gh", [argv])` argument arrays instead of `execSync`
  shell strings, removing the shell layer from every call so no
  metacharacter in a user- or LLM-controlled title, body-file path,
  repo slug, or PR number can alter the command (#1896 review
  feedback, UF-FR-003). The `--body-file` temp path, `--repo` flag,
  and `String(pr)` each pass as single argv elements, and the title
  escaping machinery (backtick, `$()`, `${}`, quote doubling) is
  deleted with the shell it defended. The scaffold mirror
  (`internal/scaffold/assets/opencode/plugins/uf-finale/index.ts`)
  is overwritten byte-identical in the same commit. All three suites
  (`.opencode/test/uf-finale.test.ts`, `uf-finale-v2.test.ts`,
  `golden-output-shape.test.ts`) now mock ONE `execFileSync`
  subprocess router (git exact-key, gh ordered-regex over the joined
  argv), and the create-PR assertion joins `mock.calls[0][1]` argv
  instead of matching a shell string.
- opencode-v2-uf-finale-port: the `uf-finale` plugin exports a dual
  v1+v2 entry (`{ ...Plugin.define({ id, setup }), server() }`) so the
  same source loads under OpenCode v1 and OpenCode v2 (#1851, Phase 1
  second port after invoke-agent's proof-of-pattern #1702). All nine
  tools (`uf_finale_startup`, `uf_finale_stage`,
  `uf_finale_commit_context`, `uf_finale_base_state`,
  `uf_finale_push_state`, `uf_finale_pr_context`,
  `uf_finale_create_pr`, `uf_finale_ci_poll` and
  `uf_finale_return_to_main`) register on both majors from one zod
  schema and one core per tool: the v1 adapter keeps
  `tool({args, execute})` returning `{output}`, and the v2 path
  registers through `ctx.tool.transform` with a JSON Schema input
  derived via `z.toJSONSchema`, returning `{content}`; the JSON
  envelope inside is unchanged, and `setup()` captures
  `location.directory` once because ToolContext no longer carries it
  on v2. Bun availability is probed, not assumed (spec 039 FR-013
  re-check): `scripts/opencode-v2-bun-probe.sh` ran against the pinned
  `@opencode/cli@2.6.6` (2026-12-30) and its in-runtime probe reported
  `typeof Bun` = "object" (Bun 1.4.4) and `Bun.spawn(["echo","ok"])`
  -> "ok" with exit 0 — PASS, so the direct call stays (the file's
  only `Bun.spawn` site; the #798 R6 count of 2 included a doc
  mention); a `node:child_process` fallback is built only if a
  re-probe on a future pin fails. Package pins are unchanged —
  `@opencode/plugin` 2.6.6, `@opencode-ai/plugin` 1.19.0, `zod` 4.6.6
  and `effect` 4.1.0 were already exact-pinned by the invoke-agent
  port. The scaffold mirror
  (`internal/scaffold/assets/opencode/plugins/uf-finale/index.ts`) is
  overwritten byte-identical in the same commit, so `uf init` emission
  stays in sync, and the v2 plugin load check now classifies
  `uf-finale` as dual-entry (`review-dispatch` and `uf-workflow`
  remain v1-only until ported). v2-path seam tests
  (`.opencode/test/uf-finale-v2.test.ts`, design D6) drive each tool
  through a fake v2 Context and verify the three DE-007 seams —
  registration surface with v1-zod vs v2-JSON-Schema input parity,
  the documented `{content}` output shape, and ok/error round-trips
  through both majors — with faked subprocesses and no real binary;
  all v1 tests pass unchanged. (Spec:
  openspec/changes/phase-1-port-uf-finale-to-run-on-opencod, #1851)
- phase-1-ci-v2-leg-plugin-suite-and-load: Local CI now runs an
  OpenCode v2 leg beside the v1 plugin-suite leg, so a plugin
  regression on either major fails `CI OK`. The new
  `plugin-tests-v2` job in `ci_local.yml` installs the exact pinned
  `@opencode/cli@2.6.6` under a job-scoped prefix with dedicated XDG
  directories (never on PATH as `opencode`), fails the job when the
  registry's `dist.integrity` no longer matches the witnessed sha512
  (spec 039 FR-014), runs the same
  `make plugin-test` suite as the v1 leg, then loads every
  `opencode.json`-registered plugin through the v2 binary with no
  model calls (`.opencode/lib/plugin-load-check.ts`). A ported
  plugin must register its full declared tool list; plugins still
  on v1 are named — a `PORTED`/`UNPORTED` table plus `pending:
  <id> — expected` lines — rather than failing or being skipped
  silently. Both legs sit in `CI OK`'s `needs:` behind the same
  job-level `if:` scope gating; no existing job, threshold, or pin
  changed. (Spec:
  openspec/changes/phase-1-ci-v2-leg-plugin-suite-and-load, #800)
- review-action-v2-isolation: council-review-action can now run
  on OpenCode v2 (issue #1707, FR-022). The `opencode-version`
  input installs the requested major exactly (2.x →
  `@opencode/cli@2.6.6`, verified; the default stays
  `opencode-ai@1.15.13` on v1, whose `--pure` path is unchanged).
  v2 has no `--pure` and `OPENCODE_CONFIG_CONTENT` cannot
  subtract a hostile checkout's own config, so the new
  `scripts/sanitize-layout.sh` builds a sanitized scratch copy of
  the workspace (no `.opencode/` plugins, no repo config files,
  no `.git`; only the agent, command, and pack files return) and
  the fused, checksum-verified artifact
  `isolation/sanitized-opencode.json` (`plugin: []`, `mcp: {}`,
  wildcard-deny `permissions` allowing only read/glob/grep)
  becomes its `opencode.json`. `run-review.sh` detects the major
  from the binary and fails closed on unknown versions or a
  missing scratch dir; the v2 run uses `--standalone
  --print-logs` with XDG homes pointed at a throwaway dir. The
  `isolation-version` input must match `isolation/manifest.json`
  (version → sha256), so isolation changes are conscious. Tests
  36-41 cover the hostile-repo fixture (landed from the #1708
  spike), neutralization, fail-closed drift, and the v2
  invocation shape (141 assertions total); `test/canary-v2.sh`
  verifies both layers live with a real v2 binary and model
  (manual/opt-in). v2 reviews run single-agent and read-only
  (accepted costs in council-review-action/docs/security-risks.md
  A8). (Spec: specs/039-opencode-v2-migration FR-022)
- finding-action-verdict: every council finding now says whether
  acting on it is worth the cost: `action` (`act-now`, `defer` or
  `dont-act`), a one-line `value_reason` and an `effort` (`S`, `M`
  or `L`), defined in the new `.opencode/uf/packs/action.md`.
  `submit_review_findings` requires them and enforces severity
  floors (CRITICAL is `act-now`, HIGH is never `dont-act`); the
  merge verdict still uses severity alone. Dispatch artifacts are
  written as review-dispatch 1.1.0, which adds the fields as
  optional; 1.0.0 stays for historical reads. Merged duplicates
  keep the most urgent action and largest effort. `/uf.review-pr`
  renders an `Action` bullet after Change and Check and records the
  fields in `--result`. `/uf.address-feedback` files MEDIUM and LOW
  findings marked `act-now` or `defer` and replies to `dont-act`
  ones with their reason; findings with no verdict keep the old
  rule. Filed issues end with a hidden `uf-finding` JSON marker
  built by the tool, and get the label in `feedback.issue_label`
  (`.uf/config.yaml`) when set. field-outcomes reads 1.1.0 and
  reports outcomes by action and per-reviewer calibration. (Spec:
  openspec/changes/finding-action-verdict)
- field-outcomes-evidence: `field-outcomes collect -evidence`
  records, beside each council finding's outcome, whether the
  finding was posted (`inline`, `summary` or `no`, counting only
  `-council-login` accounts when given), the form of the first
  reply to its comment (`addressed` with the commit checked
  against the PR, `filed`, `acknowledged`, `declined`, `other`),
  and whether the PR's later commits touched its lines. The report
  adds an evidence section that checks each signal against triage
  decisions and shows untriaged and unmatched findings as
  inferred; outcomes and rates are unchanged. Lookups use gh's
  REST calls, cached on disk, and stop after a rate limit. An
  addressed reply's commit that a rebase rewrote still counts as
  in the PR when a PR commit has the same message (`rewritten_as`)
  (Spec: openspec/changes/field-outcomes-evidence)
- triage-dispatch-link: feedback-triage schema 1.2.0 adds optional
  `dispatch_correlation_id` and `head_sha`, so a triage round names
  the council dispatch it answers. `write_feedback_triage_artifact`
  writes 1.2.0: it records the frozen head `/uf.address-feedback`
  now passes, and the caller's dispatch id or else the newest
  review-council dispatch for the PR at that head. field-outcomes
  reads 1.2.0 and joins a triage to the dispatch it names, keeping
  the time rule when it names none or one it did not collect. 1.1.0
  and 1.0.0 stay for historical reads. (Spec:
  openspec/changes/triage-dispatch-link)
- review-pr-quality-gates: `/uf.review-pr` no longer approves over a
  failing quality gate or without delivering the Gaze report. The
  review-dispatch plugin keeps every `fetch_gaze_ci_report` result
  for its PR and head SHA, and `dispatch_review_runs` puts it (or
  the note saying why it is absent) into `divisor-gaze-testing`'s
  prompt itself, fetching it when it holds none or only a retryable
  one, and refusing a caller's report for another head SHA. The
  model no longer copies it into `gaze_ci_report`. A new
  `assess_quality_gates` tool, run as Step 5.5 in full and light
  mode, reads the gate checks on the head (Gaze and vibe-check by
  default, or `.uf/quality-gates.yaml`) and turns APPROVE into
  REQUEST CHANGES when one fails, unless Gaze's own threshold
  lines show a whole-repo limit the base already broke with the
  head no worse. Missing, running, cancelled and skipped gates are
  reported as not measured, an unreadable gate set turns an
  approval into INCONCLUSIVE, and the posted review carries the
  tool's `### Quality Gates` section. Step 3a no longer calls a
  failing quality gate pre-existing. (#1793)
- field-outcomes-backfill: `field-outcomes backfill` picks out the
  council dispatch and feedback-triage artifacts that a
  dispatcher's own dispatched runs left in its checkouts, by
  matching each artifact's checkout, PR number and time to a run
  from the dispatch log (`auto <task> <owner/repo#N> → <ws>`) or
  the run records. Artifacts from interactive work stay out, and
  the summary counts every skip by reason. With `-out` it stages
  the kept artifacts and a `.uf/provenance.json` per checkout for
  a telemetry store; without it, it is a dry run. (Spec:
  openspec/changes/field-outcomes-backfill)
- init-retry-model-run: `uf init` now retries the customization
  model run when its checks fail, up to three attempts in all:
  it repairs in place when the model made edits, and restarts
  from fresh stock when it made none. When the model stops
  before editing anything, the error now names that ("model
  made no edits (likely stopped early)", with the finish reason
  when detectable) instead of only listing missing customizations.
  The model-run timeout rises from 30 to 40 minutes so the
  retries fit. (Spec: openspec/changes/init-retry-model-run)
  (#1750)
- review-council-gaze-root: `/uf.review-council` Phase 1b no longer
  unconditionally skips the local Gaze report when the PR head sits
  in a `review_head_root` worktree (the normal dispatched-PR path).
  The command probes the installed `gaze-reporter` for
  `--analysis-root` support and, when supported, invokes it with
  `"--analysis-root <root> full"` so the report covers the prepared
  PR head tree (config and baseline stay in the invocation
  directory); reporters without the flag keep the tool-rendered
  skip note verbatim, so older scaffolds never score the wrong
  tree. Checkout and local reviews are unchanged. Scaffold command
  mirror and contract tests updated. Refs #1722. (Spec:
  openspec/changes/review-council-gaze-root)
- council-field-outcomes: `field-outcomes collect` now reports
  review comments known only from feedback triage. A triage with no
  council dispatch at or before it for its PR (another reviewer,
  such as a review bot or a person, or a council run whose dispatch
  was not collected) was counted as skipped; each of its items is
  now a `source: "triage"` row attributed to the reviewer the item
  names and labelled with the same outcome rules, one row per
  review thread with the later round winning. The report, now
  "Review finding outcomes", counts these apart from council
  findings and lists their reviewers marked `(triage only)`.
  (Spec: openspec/changes/council-field-outcomes, design D9)
- council-field-outcomes: `field-outcomes collect` no
  longer stops when a GitHub issue lookup fails. The findings
  behind that issue get the new outcome `lookup-failed` with the
  error in `lookup_error`; the report counts them outside the
  rates and lists the reasons; after a rate limit no further
  lookups are made that run. The lookup error now carries gh's
  stderr and the GraphQL `errors[].message` instead of only
  `exit status 1`. `collect` still writes its dataset and report,
  and exits 1 only when every lookup failed. `merge` prefers a
  looked-up row over a `lookup-failed` copy. (Spec:
  openspec/changes/council-field-outcomes, design D8)
- ship-customized-spec-files: `uf` now ships the customized Speckit
  and OpenSpec files for one supported version pair (Speckit 1.5.1,
  OpenSpec 1.14.1). With both installed, `uf init` copies them in
  seconds, without OpenCode or a model, and every repo gets identical
  files. Other versions still use the model run, and `uf init` prints
  the installed and supported versions first. `uf init --strict` exits
  1 before changing any file when the versions differ or a tool is
  missing. `uf setup` installs the supported versions instead of the
  latest and reports others without replacing them. `uf doctor` warns
  about unsupported versions and outdated files. Repos whose files came
  from a model run get one more refresh. Upgrade `uf` before moving
  machine pins for the two tools. `make ship-spec-files` regenerates
  the files and `make check-shipped` compares them with the stock ones
  in CI. (Spec: openspec/changes/ship-customized-spec-files)
- field-outcomes-provenance: `field-outcomes collect` reads a
  checkout's repo from `.uf/provenance.json` (`owner_repo`, else
  `remote_url`) when the checkout has no `.git` of its own or its
  remotes name no GitHub repo, so it runs over a central telemetry
  store's copies of fleet artifacts. A copy inside another
  repository no longer takes that repository's remote.
- init-customization-lock: `uf init` now updates the Speckit and
  OpenSpec files and keeps our customizations. When the tools or the
  `/uf.init` instructions changed, it generates fresh files in a
  temporary directory, runs `/uf.init` there through OpenCode, checks
  the result and records it in `.uf/init.lock.json`; otherwise no
  model runs. `uf doctor` reports drift from the lock and misplaced
  rules, and `uf init --accept <path>` keeps an edited file.
  **Breaking**: `uf init` exits 1 when a needed refresh cannot be
  completed, for example without OpenCode, and `--force` no longer
  writes stock Speckit and OpenSpec files. Opt out with
  `setup.tools.opencode.method: skip`. (Spec:
  openspec/changes/init-customization-lock) (#1730)
- review-pr-ci-gaze-report: `/uf.review-pr` now fetches the Gaze
  report CI already produced for the PR head SHA under review and
  gives it to `divisor-gaze-testing` inside untrusted-evidence
  delimiters with provenance — the new `fetch_gaze_ci_report`
  plugin tool reads the Gaze AI Report check-run log read-only
  (SHA-bound selection, bounded report with truncation marker,
  report still used when the job fails a CRAPload threshold) —
  or inserts the tool-rendered "Gaze data is unavailable:
  <reason>" note and carries on. Non-blocking; the log is
  untrusted data. Scaffold command mirror and contract tests
  updated. Refs #1722. (Spec:
  openspec/changes/review-pr-ci-gaze-report)
- council-field-outcomes: `cmd/field-outcomes` (`make eval-field`)
  labels the real-world outcome of each review council finding
  from the fleet's dispatch and feedback-triage artifacts: fixed in
  the PR, fixed later through a filed issue, declined, open,
  acknowledged, untriaged or unmatched, attributed to reviewer and
  model, with a report of outcome rates. Read-only; datasets go to
  the gitignored `.uf/field/`. Dispatch artifacts whose only schema
  errors are in run model fields are kept and counted (#1713).
  `make eval-field-test` runs its tests offline. (Spec:
  openspec/changes/council-field-outcomes)
- opencode-v2-invoke-agent-poc: the `invoke-agent` plugin exports a
  dual v1+v2 entry (`{ ...Plugin.define({ id, setup }), server() }`) so
  the same source loads under OpenCode v1 and OpenCode v2 (#714,
  Phase 1 proof-of-pattern). The v2 path registers `invoke_agent`
  through `ctx.tool.transform` with a JSON Schema input derived from
  the shared zod schema, executes against the v2 session domain
  (`session.create` with parent/agent/model/location, blocking-free
  `session.prompt` + `session.wait`, final assistant message read via
  `session.context`, usage/cost from the assistant message,
  `session.interrupt({resume: false})` on abort), and enforces the
  same provenance, model-mismatch, empty-response, idle-watchdog and
  compaction-storm contracts as v1 via the new
  `.opencode/lib/agent-executor-v2.ts` (probe/ancestry adapted through
  a structural v1-envelope client so `delegation-budget.ts` runs
  unchanged). The v1 and v2 executors share one child-session watchdog
  (`.opencode/lib/executor-watchdog.ts`): budget resolution, the wall
  clock, the idle watchdog, the compaction-storm detector, best-effort
  interrupt, and probe teardown have a single implementation. Behavior
  delta versus v1: a parent abort landing after an idle/storm/wall-clock
  abort no longer overwrites the recorded cause (first cause wins). `promptFile` reads are confined to the project root in
  both paths (absolute paths, `../` escapes, and escaping symlinks are
  rejected). `.opencode/package.json` adds `@opencode/plugin` pinned
  at `2.6.6` (verified against the registry: MIT, maintainer thdxr,
  `dist.integrity` and git head recorded in the provenance file;
  rollback is reverting this entry and the scaffold mirror to
  v1-only) and bumps the `effect` override to `4.1.0` as required
  exactly by `@opencode/plugin` 2.6.6 — a dependency-requirement
  migration, not a Gatekeeping security exception; rollback is
  reverting both together. Scaffold mirror, activation
  staging, doctor dependency checks and package-provenance fixtures
  updated in lockstep; `.opencode/` vitest suite covers the v2 path
  (`invoke-agent-v2.test.ts`, plus prompt-file confinement cases in
  `invoke-agent-boundaries.test.ts`). Child message errors follow the
  pinned v2 SDK shape (`{ type, message, status?, response?,
  retryAfterMs? }`): an interrupted child (`error.type: "aborted"`,
  spike R7) reports its type with `retryable: false`, and a linked
  abort that fires before classification reclassifies the result by
  the watchdog's cause (timeout, idle, storm or cancelled) instead of
  surfacing as `child_message_error` — the v1-shaped `name` /
  `data.isRetryable` fields the first cut read are never sent by v2.
  Real-binary v2 verification (pinned `@opencode/cli@2.6.6`,
  throwaway worktree in a `node:22-slim` container,
  EnMaaS-driven sessions): the plugin loads with no load errors
  while the three unported plugins fail v2's schema check as
  expected; the model reaches `invoke_agent` through v2's
  `execute` tool (Code Mode mediation, matching spike R7); a
  child run returns text, model, cost and tokens with a parented
  child session; a 2 s wall-clock timeout interrupts the child
  and reports `code: "timeout"` (`kind: "wall_clock"`, elapsed
  2003 ms) while the child ends `finish: "error"`,
  `error.type: "aborted"` — the watchdog cause wins over the
  raw child error; a parent SIGINT mid-child interrupts the
  child (finish error, no cost or tokens, no orphaned session)
  and the aborted tool part persists v2's canonical `aborted`
  error — v2 discards the executor's return value on parent
  abort, so the durable contract is the interrupt; `git status
  --ignored` before and after is byte-identical. All v1 tests
  pass unchanged. Instruction-text delta (instruction-lint):
  AGENTS.md lines 585 -> 587 (+2), tokens 7748 -> 7802 (+54).
  (Spec: specs/039-opencode-v2-migration/spec.md)
- storm-replay-test: `.opencode/test/delegation-budget-storm-replay.test.ts`
  replays three recorded delegated-child timelines (trimmed JSON  under `.opencode/test/fixtures/storm-replay/`) through the real
  compaction-storm detector at every 30 s sampling phase and pins
  how many phases reach the storm threshold: a 4-compaction storm
  21/30 at threshold 3, a 2-compaction child 0/30, and an
  8-compaction control 30/30 at 3 and 0/30 at 10. Test-only;
  removes the sampling luck behind live storm runs (#1576,
  eval-infra#138).
- review-council-evals blocking regressions: the council eval
  baseline comparison now also flags a planted defect the council
  still finds but no longer rates CRITICAL or HIGH (measure
  `blocking`), which the hit count alone missed. The eval-infra
  driver pin moves to `cbff6988` (eval-infra#124); rollback
  `888a1191`. (Spec: specs/037-review-council-evals/spec.md,
  FR-011)
- review-council-evals workflow: `ci_eval_council.yml` runs the
  council scenarios from CI, by hand (`ref`, `set` quick or full,
  `profiles`, `reps`, `compare`) and weekly on `main` as the
  baseline, one job per scenario, profile and rep, then scores
  them and writes the report to the job summary, compared with the
  last three weekly runs. Report-only. `.eval/lib/plan-council.sh`
  validates the inputs and plans the matrix; PRs that touch the
  workflow or the scenarios get a planning-only dry run.
  (Spec: specs/037-review-council-evals/spec.md)
- review-pr-headless: `/uf.review-pr` gains `--body-only` (every
  finding, advisories included, as a numbered review-body entry with
  severity, `file:line`, the change wanted, how to check it, and a
  hidden `<!-- uf-finding:<id> -->` marker; no inline comments) and
  `--result <path>` (the verdict, event, posted flag, review id and
  URL, head SHA, mode, findings, and resolved ids as JSON, written on
  every exit). Findings keep stable `UF-<n>` ids across rounds
  through the new `render_review_findings` tool, and the new
  `write_review_result` tool writes the result file.
  `resolve_review_mode` and `assess_prior_review_staleness` now read
  prior findings from the body markers too, so a re-review after a
  body-only review still gets the light check.
  (Change: openspec/changes/review-pr-headless)
- review-council-evals: scored council eval scenarios
  (`.eval/council/`): `recall-seeded` (five planted spec
  departures), `recall-clean` (false-block control) and
  `defective-seeded` (the nightly fixture's shell injection and
  lowered coverage threshold), each with an `answer-key.yaml`.
  `.eval/score.sh` scores stored runs offline with the eval
  driver's `score` command; `make eval-scenarios` builds every
  scenario and checks its key, presence probes and planting
  anchors without model calls. Planting hooks now name the
  defect when an anchor is missing, and `.eval/run.sh` records
  the commit and branch under test in every run. The eval-infra
  driver pin moves to `90b84fad` (eval-infra#11), which adds
  `score` and `check-key`. (Spec:
  specs/037-review-council-evals/spec.md)
- review-council-evals variants: `.eval/profiles/` holds the
  `baseline` and `reviewers-t07` variants, and `.eval/run.sh`
  adds `weakened-no-spec-check`, built at run time from the
  current Divisor prompts with a notice to skip the spec check.
  Profiles record each reviewer's resolved settings per run.
  `.eval/score.sh --baseline` compares a run with pooled earlier
  runs and flags improbable drops in a defect's hits or rises in
  false blocks. The eval driver pin moves to `c62c9393`
  (eval-infra#33), which adds the comparison and `--profiles-dir`.
  (Spec:
  specs/037-review-council-evals/spec.md)
- review-council-evals fix loop: scored runs now report how the
  council's fix loop went, round by round: findings an earlier
  round already raised, planted defects a later round stopped
  reporting while they were still in the code (from presence
  probes the driver records before removing a run's workdir),
  incomplete loops and final verdicts. The eval driver pin moves
  to `888a1191` (eval-infra#119). (Spec:
  specs/037-review-council-evals/spec.md)
- review-council-evals catalog: three new council scenarios,
  `fix-induced-seeded`, `stale-instruction-seeded` and
  `uncovered-seeded`, bring the catalog to 13 planted defects
  across every FR-018 class, two of them escapes from real
  branches (`unleash-deterministic-tools`, `opsx/uf-gate`).
  `.eval/check-scenarios.sh --catalog` lists the catalog, and
  `make eval-scenarios` fails when it falls short. A mini repo
  variant can plant text in the base commit with a `0-base`
  step. (Spec: specs/037-review-council-evals/spec.md)
- resolve-rejected-review-threads: `uf.review-pr` now auto-resolves its
  own prior threads when a re-review (light-check or full council)
  judges them fixed or accepts the author's rebuttal (RTH-FR-001),
  with 404/422 no-op and ownership-bounded consent
  (the operator's re-review acceptance resolves only
  threads the operator authored);
  `uf.address-feedback` gains a backstop that surfaces Reject/Ask
  threads where the same reviewer later Approved after the reply
  (RTH-FR-002); both commands now report global unresolved thread
  count `Unresolved threads (all): N|unknown` (RTH-FR-003) and
  bound resolution to the operator's own threads
  (RTH-FR-004). Deterministic
  logic extracted to `.opencode/lib/review-threads.ts` (TS, the
  single runtime path). Docs tracked in #1400.
  (Fixes: #1399)
- warn-stale-agent-model-pins: `uf init` and `uf doctor` now
  warn when a user-owned `.opencode/agents/*.md` file pins a
  `model:` its embedded template no longer sets (drift left by
  the template pin removal in ba55b8eb, which breaks pinned
  agents with `Model not found` on machines without the
  provider). The warning names each file and pinned model and
  states the file is user-owned — `uf init` never edits agent
  files, so the pin is removed by hand or kept on purpose.
  `uf doctor` reports the same drift as a Warn-severity
  advisory in the existing "Scaffolded Files" group (never
  Fail, Pass when clean). Detection is one shared fail-open
  helper (`scaffold.FindStaleAgentModelPins`) reused by both
  surfaces: glob `.opencode/agents/*.md`, parse the
  frontmatter for a top-level scalar `model:`, compare
  against the matching embedded template by basename; files
  without a matching template and glob/read/parse failures
  are skipped silently. (Spec:
  openspec/changes/warn-stale-agent-model-pins/proposal.md)
  (Fixes: #1286)
- review-head-preflight: PR-mode `/uf.review-pr <N>` and
  `/uf.review-council <N>` now run their local gates against the
  PR's frozen `head_sha` instead of whatever the agent had checked
  out. The new `review_head_root` tool (`uf-workflow`) prepares the
  root:
  - It reuses a clean checkout of the head (untracked files count).
  - Otherwise it adds a detached worktree under a self-ignoring
    `.uf/review-head/<id>`. The user's branch, index, and working
    tree are never touched.
  - A fork PR whose author lacks write, maintain, or admin
    permission fails `UNTRUSTED_HEAD` before anything is fetched.
  - Missing commits are fetched from the base repo's remote and
    verified with `git cat-file` (no `FETCH_HEAD`).
  - `release` removes only review-head worktrees, using exact root
    validation.

  `uf_preflight_declared_checks` gains optional `root` and
  `base_sha` (scope and baseline at `merge-base(base_sha, HEAD)`;
  config and scripts still from the plugin directory;
  `INVALID_ROOT`). The `pre-flight` skill takes `root`,
  `changed_files`, and `base_sha`: Phases 1, 2, and 4 run in the
  root (Phase 4a creates its baseline worktree from the root and
  runs the failing tools inside it), Phase 2a uses the PR's
  `base_sha...head_sha` file list, the Phase 4a baseline keys on
  the PR base, and Phase 5 inserts the prepare result's rendered
  `provenance_line` verbatim.

  On a `prepare` failure, `/uf.review-pr` records the failure
  envelope's rendered `not_run_line` (`Local gates: not run
  (<code>): <message>`) and continues on CI evidence.
  `/uf.review-council` keeps Phase 1a mandatory (coverage `FAIL`,
  `INCONCLUSIVE`) and runs Gaze only on the reused checkout,
  skipping Phase 1b with the prepare result's rendered
  `gaze_skip_note` when the head root is a worktree. The report
  lines (`provenance_line`, `not_run_line`, `gaze_skip_note`) are
  rendered by `review_head_root` itself (DE-003), not assembled
  from prose templates; their exact strings are pinned in
  `golden-output-shape.test.ts`.

  DE-004 deltas (`instruction-lint --changed`):
  `skills/pre-flight/SKILL.md` 599 → 646 lines (+525 tokens),
  `commands/uf.review-pr.md` 1309 → 1356 (+634 tokens),
  `commands/uf.review-council.md` 1487 → 1551 (+864 tokens), per
  copy; +158 lines and +2023 tokens in total. The
  worktree, fetch, trust, and validation choreography lives in the
  tool, not the prose. Known gaps: submodules and LFS are not
  initialised in a head worktree, and non-PR input keeps #1063's
  behavior. (Spec:
  openspec/changes/review-head-preflight/proposal.md)
  (Fixes: #1203, #1204)
- delegate-abort-recovery: `uf_delegate_command` failures with
  `child_message_error` or `model_mismatch` now keep the child's
  final text (`final_text`, sanitized and tail-bounded to 16 384
  characters; recovered from the child transcript when the response
  is empty, per `final_text_source`) and carry `report_diagnostics`
  (error name, elapsed time, last tool, last input tokens, and the
  final turn's agent, model and `injected` flag). A command-path
  `MessageAbortedError` also carries the timeout path's `resume`
  payload and is retryable when that state is readable.
  `model_mismatch` stays non-retryable, and `invoke_agent` and review
  dispatch keep their classification; the executor only adds
  `message_error_name`. Issue 1199: the aborts and mismatches came
  from opencode-agent-supervisor injecting turns into child sessions.
- ci-skip-learnings-only-prs: pull requests whose changed
  files are all regular `.md` files under
  `.uf/dewey/learnings/` now skip the build, test, and
  lint jobs. A new `changes` job in `ci_local.yml` and
  `ci_checks.yml` diffs each pull request rename-safely
  (NUL-delimited `git diff -z --no-renames --raw`,
  git-file-mode aware) and outputs `code` `'true'` unless
  every changed entry is a regular `.md` file under the
  prefix, added, edited or deleted -- mixed PRs, renames
  into or out of the prefix, non-Markdown or non-regular
  files (symlinks, submodules) on either side of a change,
  and indeterminate states fail safe to full CI
  (CI-FR-001).
  `build-and-test`, `plugin-tests`, and
  `council-review-action-tests` in `ci_local.yml` and
  `call_reusable_ci` in `ci_checks.yml` gate on that
  output with `needs: [changes]`; steps, thresholds, and
  pins unchanged (CI-FR-002). Two always-running
  aggregates -- `CI OK` and `Standardized CI OK` -- report
  a verdict for every PR, failing unless detection
  succeeded and every gated job succeeded or was skipped
  (CI-FR-003);
  the repository ruleset swaps its required checks to
  the aggregate names after merge, while security,
  dependency, and CRAP scans stay ungated and push runs
  on `main` are unchanged (CI-FR-004). Both workflows run
  one shared detector, `scripts/detect-learnings-only.sh`,
  whose 24-scenario test (including every adversarial
  CI-FR-001 scenario) runs in each `changes` job before
  detection; constitution alignment verified
  against the proposal (six principles PASS).
  (Spec: openspec/changes/ci-skip-learnings-only-prs/)
  (Fixes: #1194, Docs: #1201)

- toolkit-gaze-2.4.0-reconciliation: `.opencode/agents/divisor-gaze-testing.md`
  is registered as a repo-local, non-embedded agent in
  `knownNonEmbeddedFiles` (the embedded canonical testing persona
  stays `divisor-testing.md`).
- review-matrix-policy-mirror: `.uf/review-matrix.yaml` is now a
  project-owned policy mirror alongside `.uf/preflight.yaml` and
  `.uf/reviewer-capabilities.yaml`. The repository copy may diverge
  from the embedded scaffold asset so external tools can integrate
  with the review matrix; `TestReviewMatrixSchema_RepositoryPolicyValidates`
  (internal/schemas/ci_test.go) pins the repository copy to v3 schema
  validity in place of byte identity.
- per-task-delegation-budgets: `/uf.unleash` per-task
  implementation delegations (`uf_delegate_command` prompt-only,
  `checkpoint_step: "implement"`, `phase`) now derive their wall
  clock from the phase's work signals rather than a flat
  per-delegation default. The pure `derivePerTaskTimeoutMs`
  helper in `.opencode/lib/run-timeout.ts` composes the base
  window with the phase's `tasks.md` task count and file surface,
  measured prompt bytes, model tier, and parallel-run contention
  (0.15 per run above one, capped at 1.5) -- monotonic in phase
  size, clamped to the existing `1_800_000` ms ceiling with
  floor-at-base precedence; an explicit caller `timeout` still
  wins outright (PTB-FR-001). Per-task children of a budgeted
  command-path parent inherit the parent's idle watchdog through
  the existing delegation-budget registry -- no new global idle
  default: a progressing child (`child_active` or a running tool
  part) is not aborted by wall clock while it progresses, a
  stalled child aborts retryably via `idle_timeout`, wall clock
  stays the absolute backstop, and hierarchical clamping plus the
  non-retryable `budget_exhausted` fail-fast are unchanged from
  #930/#950 (PTB-FR-002). Wall-clock, idle, and budget
  terminations of those delegations carry an advisory `resume`
  hint (`files_modified`, `tasks_completed`), assembled from
  `git status --porcelain` deltas and `tasks.md` checkbox diffs
  snapshotted at delegation start and diffed at abort time;
  `null` when the abort-time state is unreadable (fail-closed),
  paths and task ids only -- never message content (PTB-FR-003).
  The bounded retry is executor-owned (DE-005): the per-task
  executor re-issues a retryable wall-clock or idle termination
  exactly once, tool-rendering the resume context -- the relayed
  hint, or the `tasks.md` checkbox state when the hint is null --
  into the retry prompt, and marks the result with `retry`
  provenance (`first_attempt_kind`, `resume_relayed`); a failure
  carrying it consumed the bound, non-retryable terminations
  (`budget_exhausted`) are never retried, and `/uf.unleash` stops
  at the failure decision point instead of re-issuing. Per-task
  results report `remaining_ms` (remaining
  budgeted-ancestor budget, omitted when unbudgeted), and the
  `checkpoint` tool derives it itself at record time from the
  delegation-budget registry -- the agent never supplies it
  (DE-001) -- so phase checkpoints record it; a phase-recorded
  checkpoint also returns a tool-rendered `phase_checkpoint_line`
  (remaining-budget clause exactly when the tool derived a
  positive remaining budget) that
  `/uf.unleash` emits verbatim, never reconstructed (PTB-FR-004).
  Every per-task result
  carries machine-parseable `timeout_provenance` (derivation
  inputs, unclamped value, ceiling, clamp outcome) on success
  and failure alike. Constitution alignment verified against
  the implemented surface with all six principles PASS
  (proposal's Constitution Alignment assessment).
  Instruction-text delta: .opencode/commands/uf.unleash.md
  +51 lines / +620 tokens (the failure decision point stops at
  the executor-owned bounded retry; the phase checkpoint budget
  line is tool-derived and emitted verbatim). The
  IL-030/IL-031 instruction-budget overruns pre-date this
  change (20569 self / ~32057 loaded tokens at merge-base
  9c42f8f7). (Spec:
  openspec/changes/per-task-delegation-budgets/proposal.md)
  (Fixes: #1080, Docs: #424)
- extract-feedback-triage-artifact-tool: new
  `write_feedback_triage_artifact` tool in the `uf-workflow`
  plugin renders and writes the `/uf.address-feedback`
  feedback-triage 1.1.0 artifact in one call: it joins FILE items
  to their filed issues from the `post_feedback_replies` success
  data by comment identity (cross-checking decisions; a mismatch
  fails `invalid_input` with nothing written), derives the
  summary counts, scans the next round number (highest round plus
  one, not a file count), renders the envelope, validates the
  payload against a zod mirror of
  `schemas/feedback-triage/v1.1.0.schema.json` (pinned to the
  checked-in samples), writes it atomically to
  `.uf/artifacts/feedback-triage/pr-<N>-round-<M>.json` (0o600
  files under 0o700 directories, per-component symlink refusal from
  the repository root down, collision-resistant temp names), and
  clears the
  `uf.address-feedback` progress state (a clear failure is a
  warning — the artifact is already durable). Section 4.7 now
  instructs one tool call with the parameter mapping plus one
  rendered-output example instead of the hand-written envelope
  template, round scan, atomic-write prose, and terminal
  `clear_progress` (canonical and scaffold mirrors; Go contract
  tests re-pinned). Artifact bytes are unchanged for the same
  inputs. Instruction delta (DE-004): `uf.address-feedback.md`
  1451 → 1431 lines (16,738 → 16,841 tokens; load set 23,306 →
  23,409) per copy. (Spec:
  openspec/changes/extract-feedback-triage-artifact-tool/)
  (Fixes: #1022, Docs: #1143)
- compaction-storm-on-a-tight-context-mode: delegation
  now refuses tight-context models and aborts compaction
  storms. A selection headroom gate (DELEG-FR-001) skips
  matrix candidates whose usable window cannot hold the
  estimated prompt footprint plus a working margin
  (`selection.footprint_margin_tokens`, valid range
  1,000--256,000, default 24,000), recording every
  rejection in the `selection_fallback_reason` audit
  field before falling through to the host model. Every
  child run arms a compaction-storm detector (DELEG-FR-002):
  `delegation.storm_threshold` (valid range 2--10, default
  3) consecutive compactions with no substantive progress
  abort the child as a retryable `context_thrash` failure
  carrying the `storm` timeout kind and a durable resume
  envelope, and a final-text success guard (DELEG-FR-003)
  reclassifies compaction-summary final messages as the
  retryable `synthetic_final_text` code so a thrashed run
  is never reported as success. Compaction events no longer
  count as idle-probe progress (DT-FR-002), so a compaction
  loop cannot masquerade as activity against the idle
  timeout. Knobs, failure codes, and the resume envelope
  are documented in docs/configuration.md. (Spec:
  openspec/changes/compaction-storm-on-a-tight-context-mode/proposal.md)
  (Fixes: #1079, Docs: #1099)
- nightly-command-evals: end-to-end evals of uf commands under
  `.eval/`. Five `/uf.review-council` fixtures (three
  argument-rejection fixtures and two council fixtures with a
  purpose-built mini repo) drive the command through opencode
  with uf's plugins, DCP and auto-question at pinned commits
  (`.eval/lib/pins.sh`), and check deterministic assertions on
  the trajectory. `ci_eval.yml` runs every fixture nightly and on
  demand, one job per fixture, report-only; `make eval` and
  `make eval-fast` run them locally with `ENMAAS_KEY`; CI takes
  that key from the existing `OPENCODE_CONFIG_CONTENT` org secret
  and passes nothing else from it to opencode.
  (Spec: openspec/changes/nightly-command-evals/)
- checkout-pr-head: new `checkout_pr_head` tool in the
  `uf-workflow` plugin puts the working tree on a PR's head and
  resolves its push target through argument-array git/gh calls
  (identity keyed on HEAD equal to or descending from the frozen
  head SHA, dirty gate, `gh pr checkout`, re-verify, push-target
  config read for the actual branch, `refs/pull/` and
  `refs/heads/<head_ref>` checks, refname charset gate). Failure
  codes: `DIRTY_TREE`, `CHECKOUT_FAILED`, `UNRELATED_BRANCH`,
  `READ_ONLY_MERGE_REF`, `NO_PUSH_TARGET`, `UNSAFE_PUSH_TARGET`.
  `/uf.address-feedback` Section 1.2.1 now calls the tool
  (canonical and scaffold mirror); STOP behavior is unchanged.
  Instruction delta (DE-004): Section 1.2.1 108 → 50 lines
  (733 → 336 words) per copy. (Spec:
  openspec/changes/checkout-pr-head/) (Docs: #967)
- instruction-lint: a deterministic linter for the instruction
  prose that drives the agent ecosystem (agents, commands,
  skills, convention packs, AGENTS.md): frontmatter shape,
  slash-command / agent / skill / path references, pack rule
  markers and RFC 2119 force, vague qualifiers in normative
  sentences, file and load-set token budgets, and near-duplicate
  paragraphs (IL-001..IL-050), every finding carrying its
  Divisor review severity. Runs through the
  `.uf/scripts/instruction-lint` wrapper (dependency checks
  before node, exit 0/1/2 contract — 2 is could-not-run), the
  `make lint-instructions` target, an advisory
  `.uf/preflight.yaml` check, and the `divisor-linguist`
  persona (linter evidence first, then DE and IQ tables), whose
  bash allows only the wrapper, `git diff`, and `git status`
  behind terminal metacharacter denies. `yaml` is declared as
  an exact-pinned devDependency (previously a phantom
  transitive import). Linter: 983 lines; tests: 529 + 235
  lines. Instruction delta (DE-004): divisor-linguist.md +262
  lines (~4.2k self tokens, ~13.6k loaded); AGENTS.md +10/-5
  lines (lint-instructions command, `.uf/scripts/` structure
  entry, agent count, yaml devDependency note);
  baseline findings unchanged
  (1 error / 31 warnings / 23 info). (Spec:
  openspec/changes/instruction-lint/)
- divisor-determinism: new repo-local Divisor persona, The
  Determinist (`.opencode/agents/divisor-determinism.md`), which
  owns determinism pack rules DE-001 through DE-008 and is
  registered in this repository's `.uf/reviewer-capabilities.yaml`
  with scopes `documentation` and `standard`. `divisor-linguist`
  no longer runs a DE review: it defers DE findings and the
  IL-040 to IL-042 hints to the new persona, and keeps lint
  evidence and instruction clarity. New deterministic evidence
  for the persona: `instruction-lint` rule IL-042 flags
  `uf_delegate_command` and `replicator_forge_spawn_subtask` call
  blocks that omit `task_classification` or the skill contract
  (DE-008); `instruction-lint --base REF` reports per-file line,
  token and load-set deltas since merge-base(REF, HEAD) (DE-004);
  and the new `.opencode/lib/tool-inventory.ts` lists registered
  plugin tools and repo scripts (`--match WORDS` for owner lookup,
  pinned to the runtime registry by test) and, with
  `--seams --base REF`, maps added, modified or removed tools to
  their tests by seam layer (DE-007). Instruction size:
  divisor-determinism +246 lines (~3842 tokens); divisor-linguist
  236 -> 203 lines (-836 tokens, load set -3880 tokens). Round 2
  (PR #959 feedback): `instruction-lint --changed` (requires
  `--base`) scopes findings and deltas to the files changed since
  the merge base -- working-tree aware, matching the delta
  semantics -- and anchors IL-050 duplicate clusters at a scoped
  member so the finding survives scoping; `--json` output stamps
  producer provenance (tool, version, generatedAt); `--config`
  values are validated with zod; base-tree reads validate the
  git cat-file header. The Determinist and Linguist personas now
  derive their review scope from the linter's changed-file set
  (frontmatter git allowances dropped, lint commands run
  unconditionally), error-handling prose collapsed to tool-sourced
  scope, and divisor-guard defers DE-008 to The Determinist when
  a determinism persona is enrolled. Instruction size round 2:
  divisor-determinism 246 lines; divisor-linguist 202 lines.
  (Spec: openspec/changes/divisor-determinism-persona/)
- preflight-declared-output: `uf_preflight_declared_checks` now
  returns `rendered_output`, one tool-rendered block per declared
  check that ran with output, whatever its status, so advisory
  passes such as bash-impact `IMPACT` rows are kept. Each block is
  labelled with the check name, status and exit code, marked as
  untrusted tool output, and fenced one backtick longer than any
  backtick run in the output, so the output cannot close its
  block. Pre-flight Phase 5 gains a "Project-declared check output"
  section that holds this text verbatim (omitted when empty). The
  output therefore reaches divisors through `pre_flight_results`,
  not just the status rows (determinism pack DE-003). Skill size:
  589 -> 598 lines (+9). (Spec:
  openspec/changes/preflight-declared-output/)
- preflight-project-checks: projects can declare their own
  deterministic pre-flight checks in a new project-owned
  `.uf/preflight.yaml` (`name`, `run`, `args`, `requires`,
  `paths`, `gate: required|advisory`, `timeout_seconds`), seeded
  once by `uf init` and preserved on plain re-runs. The new
  `uf_preflight_declared_checks` tool (uf-workflow plugin,
  `lib/preflight-declared.ts`) runs the whole procedure as one
  call: zod validation (a single repo-relative executable, never
  a shell line), PATH and executable probes, diff-scope
  filtering with the Phase 2a fallbacks, argv execution without
  a shell, required/advisory mapping, and -- in `soft-gate` --
  merge-base worktree baseline classification, returning
  structured results plus the rendered Execution Results rows.
  The pre-flight skill's new Phase 2b is a single call to it
  (determinism pack DE-001/DE-003/DE-005), with registration,
  golden output-shape, and round-trip seam tests (DE-007).
  Skill size: 551 -> 589 lines (+38); the prose-only draft of
  Phase 2b was 652 lines (DE-004). Rendered rows carry the
  causality column only in `soft-gate`, and a check that floods
  past the 64 MiB output budget fails as an ordinary exit, not a
  timeout. (Spec: openspec/changes/preflight-project-checks/)
- bound-consolidate-dispatch-output: `consolidate_dispatch` gains a
  `detail` parameter (`summary` | `full`, default `full`). The summary
  retrieval is observability-first — `correlation_id`, `proposals`, and
  `warnings` precede `findings` and `advisories` — and bounded by
  construction: slim entry projections (15 findings, 15 advisories, 10
  proposals, 5 warnings) plus a post-assembly compact-serialization
  byte check that drops trailing entries until the result is strictly
  under 40 KiB (40,960 bytes), setting per-entry `truncated` markers
  and four top-level flags. The full-mode payload reorders the same
  observability fields ahead of `verdict` and the large arrays while
  keeping `runs` ahead of `plan`/`findings`/`advisories`. Finalization
  now returns a compact result (status, outcome, correlation id,
  artifact path, scalar review verdict, run counts, bounded
  proposals/warnings, calculated-assessment authority, errors) instead
  of echoing the artifact body; findings and advisories are read once
  from the persisted artifact, which now lists `findings` and
  `advisories` ahead of `plan` and `runs`. On a persistence failure the
  scalar `review_verdict` falls back to the calculated decision. As in
  PR #776, `proposals`, `warnings`, and the truncation flags are omitted
  when empty. `detail: "summary"` combined with `provenance` is
  rejected. The five consumer commands document the compact contract;
  review-council keeps the deterministic truncation-notice recovery
  (parse-first, strict notice shape, realpath confinement, schema
  validation), and the other four fail closed on an unparseable
  response. BREAKING: finalization responses no longer carry
  `review_dispatch` or an object `review_verdict` /
  `calculated_assessment.payload`; read the artifact at `artifact_path`
  for the full projection and treat `review_verdict` as the scalar
  council decision. `speckit.testreview` is updated to the compact
  result. Repos with scaffolded command copies must re-run `uf init`
  after upgrading, or their older command prose reads fields the tool
  no longer returns. (Spec:
  openspec/changes/bound-consolidate-dispatch-output/, Fixes: #922)
- init-override-stubs-gitignore-sync: `uf init` now seeds both
  per-developer override stubs (`.uf/model-matrix.override.yaml`
  and `.uf/review-matrix.override.yaml`) create-only-if-absent
  as comment-only templates -- comment-only content parses to
  YAML null, a valid no-op in both loaders, so no loader changes
  -- ending the fresh-scaffold state that left every developer
  on host-model defaults until they hand-created an override
  from the docs. This amends SC-FR-010's "never scaffolded
  beyond the gitignore entry" clause: `*-custom.md` packs stay
  preserved user-owned files, while each override is seeded once
  and never modified afterwards -- not even by `--force`, which
  resets tracked canonical files only. A new `uf init
  --overrides` mode creates exactly the two stubs plus the
  managed `.gitignore` block (skipping the asset walk,
  sub-tools, AGENTS.md sections, and migrations) and fails
  closed when combined with `--divisor`, `--force`, `--check`,
  or `--stealth`. The managed gitignore block syncs the six
  patterns that had drifted out of the scaffold
  (`.uf/config.yaml`, `.uf/dewey/config.yaml`,
  `.uf/sibling-clones/`, `.uf/sibling-cache/`, `.uf/feedback/`,
  `.uf/progress/`) and gains in-place upgrade semantics: a
  present marker with a differing managed region is rewritten
  in place (deterministic, trailing content preserved, malformed
  marker-without-terminator regions skipped with detail), with
  each run reporting created / upgraded / unchanged per file; a
  drift test pins the repo's own managed block to the scaffold
  constant byte-for-byte so the drift cannot recur silently.
  `.opencode/.gitignore` deploys as a new idempotent sub-tool
  independent of plugin activation, with merge semantics that
  seed the canonical `node_modules` / `bun.lock` / `.vitest/` /
  `coverage/` lines into an absent file and append only missing
  canonical lines to an existing one, covering the `node_modules/`
  tree `npm ci` creates during init. (Spec:
  openspec/changes/init-override-stubs-gitignore-sync/,
  Fixes: #903, Fixes: #902)
- model-matrix-scaffold-deployment: `uf init` now deploys the
  model-matrix configuration surface to hero repositories, so
  every repo gets the same content-agent model-selection
  capability the meta repo has and loads a valid matrix out of
  the box. A full-mode deploy writes the tracked
  `.uf/model-matrix.yaml` starter template (structure only --
  no model identities), the `.uf/schemas/model-matrix/` schema
  registry, the `meta-prompt` convention pack plus its
  `meta-prompt-custom.md` initial-deployment template, and the
  hidden `model-matrix-classifier` subagent behind the
  classifier cascade's agent engine; DivisorOnly deployments
  keep excluding the matrix and its registry (an absent matrix
  is a valid no-op) but gain the meta-prompt packs, which
  deploy with all convention packs in that mode. The deployed
  `meta-prompt.md` is load-bearing: it resolves the starter
  matrix's one previously-unmet `packs:` reference, and without
  it the matrix loads invalid and every `uf_delegate_command`
  invocation fails non-retryably with `MATRIX_INVALID` -- the
  slice-1 gap this change closes. A new scaffold guard test
  parses the embedded template and fails, naming the offending
  pack, when any `packs:` key has no embedded pack file, so the
  gap cannot silently recur. On re-init the deployed tracked
  matrix is reclassified as a team-owned extension point,
  following the `uf/review-matrix.yaml` init-survival
  precedent (#884/#886): team profiles, `packs:` mapping,
  `defaults:`, and `agents:` pins survive a plain re-run,
  `--force` remains the replace path, and fresh deploys keep
  seeding the template. The schema registry and canonical
  packs (including `meta-prompt.md`) stay tool-owned and
  refresh when content differs, while custom packs, the
  classifier agent, and the gitignored override stay
  user-owned and untouched. Repositories scaffolded during
  the slice-1 window carry an invalid matrix (the matrix
  names `meta-prompt` with no pack file); re-running `uf init`
  heals them by deploying the pack as a new file regardless
  of ownership. (Spec:
  openspec/changes/model-matrix-scaffold-deployment/,
  Fixes: #889)
- model-matrix-delegation: Capability-driven model selection for
  `uf_delegate_command` -- delegated content-agent work (the tool
  behind `/uf.unleash` and `/uf.run-pipeline-plan`) now runs on
  the model best suited to it instead of always replaying the
  parent session's model. New configuration pair mirroring the
  review matrix: tracked `.uf/model-matrix.yaml`
  (capability-named profiles, a `packs:` mapping from UF
  convention packs to capabilities, task-kind `defaults`,
  optional `agents:` pins, and `classifier:` structure -- model
  strings optional everywhere, host fallback) plus gitignored
  `.uf/model-matrix.override.yaml` carrying per-developer model
  identities through a fail-closed whitelist
  (`profiles.*.model`, `profiles.*.variant`, `classifier.llm.*`
  only; anything else fails validation naming the whitelist).
  `uf_delegate_command` gains `model`/`variant`, `profile`, and
  `pack` parameters resolved through a fixed precedence chain --
  explicit model, explicit profile, explicit pack (validated:
  pack file exists AND has a matrix entry), agents pin, static
  defaults by task kind, classifier cascade, host model -- and a
  resolved matrix model skips host introspection entirely
  (delegation no longer fails on `HOST_MODEL_UNAVAILABLE`;
  zero-config behavior with no matrix present is unchanged). For
  `implement` and unknown task kinds a two-engine classifier
  cascade derives the pack: a hidden `model-matrix-classifier`
  subagent (investigate-then-decide, JSON-only response, bounded
  by `agent_timeout_ms`, default 45 s) then an LLM engine
  (chat-completions POST, `temperature: 0`, JSON response format
  with one 400-retry without it, AbortSignal request bound
  default 10 s, apiKey interpolated from `{env:VAR}` with
  literal-key rejection, endpoint/model/apiKey configured only
  in the gitignored override), confidence-threshold gated
  (default 0.6), matrix-validity checked, first valid
  above-threshold result wins, results cached in-process by
  SHA-256 of feature dir + prompt + agent (bounded 128-entry
  per-instance cache), and every failure mode -- timeout,
  malformed or fences-wrapped JSON, oversized (above 50 MiB)
  response body, low confidence, unconfigured engines -- falls
  back to the static default; classifier failure never blocks
  delegation. The `pack` parameter does double duty: it selects
  the model AND renders a tool-generated pack directive (fixed
  template at the fixed prompt position after the skill
  directive, golden-shape tested -- never agent-reconstructed)
  instructing the child to load `.opencode/uf/packs/<pack>.md`
  before writing. Every delegation records its selection
  provenance -- `selection_source` (one of `explicit-model`,
  `explicit-profile`, `explicit-pack`, `agent-pin`,
  `default-kind`, `classifier-agent`, `classifier-llm`, `host`),
  the selected pack, resolved capability and model, and
  classifier confidence -- in the success envelope and checkpoint
  data. New meta-prompt convention pack
  `.opencode/uf/packs/meta-prompt.md` (MP-NNN rule ids, #888)
  codifies spec/plan/tasks/command authoring conventions and
  anchors the starter `packs:` mapping. The selection layer
  lives in a standalone `.opencode/lib/model-matrix.ts` (closed
  Zod schema, loader with injectable `readText`/`fileExists`
  seams, override merge, precedence resolution, classifier
  engines) mirrored byte-identical into
  `internal/scaffold/assets/opencode/lib/` alongside the synced
  uf-workflow plugin mirror; a JSON Schema registry lands at
  `schemas/model-matrix/` (v1.schema.json, README, sample
  fixtures cross-validated against the Zod surface with pinned
  per-family verdicts) with byte-identical
  `.uf/schemas/model-matrix/` and scaffold mirrors; the embedded
  template `internal/scaffold/assets/uf/model-matrix.yaml`
  deploys the starter matrix; `.uf/model-matrix.override.yaml`
  is appended to the root and scaffold-managed gitignore blocks;
  and `.opencode/commands/uf.unleash.md` (canonical plus mirror)
  recommends passing `pack` on implement delegation when the task
  clearly names one. Constitution alignment verified: standalone
  injectable lib module (II, IV); `selection_source` provenance
  on every delegation (I, III); credentials only in the
  gitignored override with `{env:VAR}` interpolation and a
  fail-closed whitelist (V); deterministic precedence with the
  classifier bounded, cached, and overridable and the pack
  directive tool-rendered (VI); every behavior testable without
  external services (IV). Documentation gates filed as in-repo
  issue #893 and website issue unbound-force/website#358.
  Plugin suite: 50 files / 1645 tests passing at 95.76 percent
  statements under the unchanged governance-controlled 94
  percent floor (model-matrix lib at 99.76 percent). (Spec:
  openspec/changes/model-matrix-delegation/, Fixes: #887,
  Fixes: #888, Fixes: #893)
- review-dispatch-diff-manifest: Large changesets now review via a
  diff manifest plus on-demand retrieval instead of inlining the full
  diff into every reviewer prompt. `build_review_prompts` selects the
  delivery mode from the diff's line count using the single shared
  `DIFF_THRESHOLD` (1500 lines) and counting function (`.opencode/lib/
  review-diff-manifest.ts`): inline delivery at or below the
  threshold — byte-for-byte identical to the previous assembly,
  including the 2 MiB inline diff cap — and manifest delivery strictly
  above it. In manifest mode no prompt inlines the diff; each carries a
  `## Diff Manifest` section (rendered entry table with paths, +/-
  counts, flags, chunk ids, and persona-relevance hints inside
  untrusted-content delimiters) plus retrieval instructions. The new
  `read_diff_chunk` tool serves chunks on demand, confined to
  manifest-declared byte coordinates from the path-validated diff,
  bounded to 256 KiB per response in untrusted-evidence delimiters,
  and fails closed on any validation or manifest-to-diff SHA-256
  integrity mismatch. The manifest-mode response contract adds a
  `**Files Reviewed**:` attestation field (one repo-relative path per
  line); `consolidate_dispatch` emits an advisory
  `empty_coverage_attestation` warning for successful runs whose
  attestation is missing or empty (quality signal only — no finding,
  no verdict change). Manifest-mode runs gain a fixed additive
  retrieval timeout allowance (default 300 s, recorded in timeout
  provenance) that `redispatch_failed_runs` also grants on the
  recovery path. Per the build-review-prompts FR-013 delta, an
  over-2 MiB over-threshold diff now proceeds through manifest
  delivery instead of failing `prompt_size_exceeded` (the 4 MiB
  prompt cap still applies to every assembled prompt in both modes);
  `fetch_pr_review_context`'s threshold warning now states that
  manifest delivery is engaged, preserving the pinned "Diff exceeds
  size advisory threshold" substring. Triage mode (no diff) is
  unaffected. Scaffold mirrors synced byte-identical
  (`review-diff-manifest.ts` registered across all four asset-surface
  enumerations; 79 embedded assets) with drift tests green; delivery-
  mode behavior documented in `uf.review-council.md`,
  `uf.unleash.md`, `uf.review-pr.md`, and `uf.address-feedback.md`
  (canonical plus mirrors). Plugin suite: 44 files / 1462 tests
  passing under the unchanged 94 percent statements coverage floor.
- sibling-evidence-agent-guidance: Pointed agents at declared,
  in-repo, permission-safe sibling-repo resources after a
  deployed /uf.unleash pipeline wedged 26 minutes on an
  out-of-workspace sibling read (parented child sessions
  cannot answer permission asks). Added MUST rule FA-005 to
  the content convention pack (consult `.uf/sibling-repos.yaml`,
  use `acquire_sibling_evidence` or the in-repo
  `.uf/sibling-clones/<name>/` / `.uf/sibling-cache/<name>/`
  copies, never read sibling repos from outside-workspace
  paths); added "Sibling repository references" research steps
  to `speckit.specify`, `speckit.plan`, `opsx-propose`, and
  `uf.run-pipeline-plan`; added a "Sibling Repositories"
  section to AGENTS.md plus a new `uf init` behavior
  (`ensureAGENTSmdSiblingSection`) that appends the same
  section to deployed repos' AGENTS.md when
  `.uf/sibling-repos.yaml` exists (stealth-gated,
  pattern-matched to the Convention Packs append, with nine
  new scaffold tests); and threaded `child_session_id` into
  `uf_delegate_command` DELEGATE_FAILED / DELEGATE_CANCELLED
  envelopes (declared on `ToolFailure`, omitted when no child
  session existed) so failed delegations name their child
  session for direct forensics. (Docs-issue exemption:
  jflowers recorded the human decision at the review-council
  curation gate on 2026-10-30 to defer the in-repo docs,
  website, and tutorial issues rather than file them.)
- extend-fetch-pr-review-context: Extended the review-dispatch
  plugin tool `fetch_pr_review_context` with five PR-repair
  output fields — `state`, `mergeable`, `merge_state_status`,
  `head_repository`, `base_repository` (the last derived from
  the PR `url`; `gh pr view --json` rejects `baseRepository`
  as an unknown field, verified 2026-10-28 and re-verified
  2026-10-29 against PR #868) — and made `pr_number` optional,
  resolving the current branch's open PR when omitted
  (`pr_not_found` when none exists); every existing caller
  passes `pr_number` explicitly and is unaffected;
  `.strict()` schema validation retained. Added two tools on
  the same intent-level path: `fetch_pr_checks` (`gh pr checks
  <N> --json name,state,bucket,link` with exit-code-tolerant
  parsing — stdout JSON is check-status data on any exit code;
  a zero-checks PR reports passing eligibility with an empty
  array, the verified gh shape being empty stdout plus the
  "no checks reported" stderr marker at exit 1 — and a derived
  `eligibility` classification `failing`/`pending`/`passing`,
  unknown buckets fail-closed to `pending` plus a warning) and
  `fetch_failed_run_logs` (`gh run view <run-id> [--repo
  owner/repo] --log-failed`, persisted to
  `$TMPDIR/opencode/run-<run_id>-failed-logs.txt` with `0o600`
  permissions and `O_EXCL` semantics under a `0o700` parent,
  returning `log_path` plus byte/line counts — never the log
  text inline; `run_not_found` for missing/expired runs;
  zero-line fetch succeeds with a warning). Re-routed
  `/uf.fix-ci` (canonical `.opencode/commands/uf.fix-ci.md`
  plus a byte-identical scaffold mirror) Phase 1.0/1.1/1.2 and
  Phase 2.1 fetch mechanics through the three tools with
  observable behavior preserved (STOP messages, gates,
  eligibility outcomes, never-merge rule unchanged); the
  uf-fix-ci change's raw-gh deviation records (design D1
  inventory entries, spec FR-001/FR-002/FR-003/FR-010) retired
  with closed-with-reference notes; and
  `TestCommandContracts_FixCiCommandStructure` re-pinned from
  raw-gh fetch assertions to tool-routed ones (the `gh run
  rerun --failed` pin kept — rerun stays prose). Measured
  instruction-text delta (design D8): across tasks 4.1-4.2 the
  re-route replaced 106 lines of raw-gh fetch prose with 100
  lines of tool-call instructions in `uf.fix-ci.md` (net -6;
  the command file measured 1262 → 1256 lines), collapsing
  the Phase 1.0 availability blocks, the Phase 1.1
  auto-detect invocation, the Phase 1.2 bash blocks with
  the non-zero-exit caveat and bucket-categorization
  table, and the Phase 2.1 `mktemp` + fetch block.
  Plugin suite extended: new suites `fetch-pr-checks.test.ts`,
  `fetch-failed-run-logs.test.ts`, and the shared
  `test/helpers/gh-spawn-mock.ts` Bun.spawn mock harness;
  review-dispatch tool lists pinned in `scratch-smoke.test.ts`
  and `plugin-integration.test.ts`; 1263 tests passing under
  the unchanged 94 percent statements / 85 percent branches
  coverage floors (no threshold edits per the gatekeeping
  rule). Originating issue #861.
  (Spec: openspec/changes/extend-fetch-pr-review-context/)
  (Docs: #873, unbound-force/website#342, unbound-force/website#310)
- uf-fix-ci: Added a new post-PR command `/uf.fix-ci
  [PR_NUMBER]` (canonical `.opencode/commands/uf.fix-ci.md`
  plus a byte-identical scaffold mirror under
  `internal/scaffold/assets/opencode/commands/`): diagnoses
  each failing CI check on an open PR from fetched log
  evidence (`gh run view --log-failed`), classifies the root
  cause as exactly one of code failure, stale branch,
  conflict, or flaky/infra, then carries the repair through.
  When the branch is conflicted or behind, the head branch
  is rebased onto the base branch -- rebase only, never
  merge; no option ever merges base into head, and pushes
  after a rebase use force-with-lease. Code fixes run
  through a gated loop: a MANDATORY GATE question-tool
  approval of the diagnosis and fix plan before any fix
  executes, conventional `fix:` commits scoped to the
  failing checks, and a `/uf.review-council` gate before any
  push, with a single durable iteration counter capped at 3
  (exhaustion never pushes). Flaky/infra failures offer
  `gh run rerun --failed` instead of a code change. Final
  verification polls CI until green (timeout-bounded) and
  reports the outcome. Guardrails: never merge, approve, or
  close the PR; never touch protected base branches; no fix
  without the human gate; no push without the council gate;
  untrusted log text never interpolated into shell
  arguments. PR-state/checks/log fetches remain command-prose
  deviations bound to companion issue #861
  (fetch_pr_review_context extension plus intent-level
  checks/log fetches -- not implemented here), with the
  supporting mechanical choreography enumerated in the
  change's design D1 deviation inventory. Complements
  `/uf.rebase-pr` (#851) in the post-PR
  command set; originating issue #858. The structural pin
  test `TestCommandContracts_FixCiCommandStructure` asserts
  the never-merge wording, gate markers, resume guard, gate
  wiring, terminal PR state, tool references, and the D1
  choreography pins on both command copies.
  (Spec: openspec/changes/uf-fix-ci/)
  (Docs: #862, unbound-force/website#342)
- port-uf-rebase-pr: Ported the verified personal global command
  `resolve-branch-conflict.md` into the UF command set as
  `.opencode/commands/uf.rebase-pr.md`, invoked as
  `/uf.rebase-pr <PR_NUMBER>`: rebases a conflicted PR's head
  branch onto its base branch, resolves conflicts, and
  force-pushes with lease so the PR can be merged with rebase
  once approved. The port follows `uf.review-pr.md` conventions
  (YAML frontmatter, `<protect>` block, session-resume guard,
  `^[1-9][0-9]*$` argument pre-validation) across six phases —
  prerequisites, PR fetch/gating, checkout and rebase, conflict
  resolution, push, verify — under nine guardrails: no
  merge/approve/close, never push the base branch, remotes
  resolved never assumed, `--force-with-lease` never `--force`,
  conflicts-only edits, no guessing, clean backout, gh
  verification before API calls, and determinism. Prefers the
  existing git plugin tools (`git_fetch`, `git_rebase`,
  `git_rebase_abort`, `git_push_force_with_lease`) per
  determinism pack DE-001, with fork-aware remote resolution
  that verifies the branch upstream is
  `<HEAD_REMOTE>/<HEAD_BRANCH>` before using the plugin push,
  falling back to `git push --force-with-lease <remote>
  <branch>`. The scaffold mirror
  `internal/scaffold/assets/opencode/commands/uf.rebase-pr.md`
  is byte-identical and registered in `expectedAssetPaths`
  (commands count 11 → 12) so scaffold drift detection stays
  green; `TestRunInit_FreshDir`'s count range shifts
  [70-74] → [71-75] for the 76th embedded asset.
  (Spec: openspec/changes/port-uf-rebase-pr/, Fixes: #851,
  Docs: #856, unbound-force/website#340)
- replicator-version-floor: Added a version-floor sub-check to
  `uf doctor`'s Replicator check group (Spec 024, FR-011): when
  the `replicator` binary is present, the sub-check runs
  `replicator --version` under a 5s timeout, parses the
  semantic-version major.minor.patch core (development and
  build suffixes ignored, so a dev build past the floor
  satisfies it), and emits a `replicator version` CheckResult.
  At or above v0.7.0 it Passes with the detected version;
  below the floor it Warns -- never Fails, since an outdated
  install is not treated more harshly than a missing one and
  Replicator is optional under Constitution Principle II --
  with a message like `v0.6.0 (requires >= v0.7.0)` and the
  upgrade hint `brew upgrade unbound-force/tap/replicator`
  (install URL: https://github.com/unbound-force/replicator).
  Version-command errors, timeouts, and unparseable output
  all fail open to a Warn "version could not be verified"
  while the remaining group sub-checks still run; an absent
  binary preserves the existing early return with no version
  result. The floor lives in a single named constant in the
  doctor package, and the new row serializes additively into
  `uf doctor --format json` (no breaking changes). Doctor
  tests cover the above-floor, below-floor, dev-suffix,
  unparseable, and version-command-failure paths.
  (Spec: openspec/changes/replicator-version-floor/)
  (Docs: #844, unbound-force/website#337)
- derive-per-run-timeout: Reviewer runs now derive their timeout
  windows from the work being dispatched instead of a fixed 600s
  default (issue #849). A pure derivation module
  (`.opencode/lib/run-timeout.ts`) computes each run's window from
  the review-matrix limit -- `limits.per_run_timeout_seconds` with
  optional `per_run_timeout_tiers` overrides (RD-FR-009; the three
  schema copies are synced) -- plus the dispatched work: prompt
  bytes above a 64 KiB free window, the plan entry's tier, and a
  contention multiplier when `max_parallel_runs` is greater than
  one, clamped to the configurable ceiling and the schema's
  1_800_000 ms bound. `dispatch_review_runs` and
  `redispatch_failed_runs` apply the derivation when
  `per_run_timeout_ms`/`timeout` is omitted (RD-FR-029); explicit
  values still win, and every run file records its timeout
  provenance (effective window, derivation inputs, source).
  Dispatch and redispatch invocations now persist operation-window
  records (`operation-*.json`: started/completed timestamps,
  status, run-count buckets) that `dispatch_status` reports as an
  `operations` array with `total_operations` and
  interrupted-operation detection (RD-FR-031). The DR-FR-002
  recovery path now re-runs cancelled reviewers -- a cancelled run
  is an infrastructure failure (parent tool-call window death), not
  a judgment call to discard -- and restores stranded superseded
  archives (a killed recovery invocation that archived a prior run
  but never persisted its replacement) to their active run-file
  paths before target resolution, most recent per plan entry,
  reporting `restored_runs`/`restored_agents` in the redispatch
  summary; prior cancelled records stay archived with their
  harvested submissions for audit, and consolidation excludes
  submissions from runs that fail or are cancelled again under
  RD-FR-025. Command prose in `/uf.review-council`,
  `/uf.review-pr`, `/uf.triage-issue`, `/uf.address-feedback`, and
  `/uf.unleash` now recommends omitting `per_run_timeout_ms` so
  derivation applies. DE-007 seam verification: the
  `per_run_timeout_ms` schema maximum aligns with the executor's
  TimeoutSchema 1_800_000 bound, the tool descriptions document
  the derived windows, operation reporting, and recovery
  semantics, and the new behaviors round-trip through real
  invocations (operation records written by dispatch/redispatch
  are read back through `dispatch_status`; run-file provenance is
  read through consolidation). Constitution alignment verified:
  the derivation is a pure standalone function (II, IV);
  provenance and window records are machine-parseable artifacts
  with no runtime coupling (I, III); input validation is tightened,
  not weakened (V); timeout selection is deterministic with no LLM
  judgment (VI); every new behavior is testable in isolation
  without external services (IV). Classified user-facing through
  the scaffold-shipped surfaces (the `per_run_timeout_ms` input
  contract, the `dispatch_status` and run-record output fields,
  the RD-FR-009 matrix config, the command-prose guidance, and
  the DR-FR-002 recovery semantics); documentation gates filed as
  in-repo issue #859 and website issue
  unbound-force/website#341. Vitest suites pin the derivation
  matrix, provenance persistence, operation windows, and recovery
  semantics (258 dispatch-suite tests; plugin coverage 95.41%
  statements / 88.41% branches against the 94/85 floors); scaffold
  mirrors under `internal/scaffold/assets/opencode/` updated
  byte-identically (drift-detection tests).
  (Spec: openspec/changes/derive-per-run-timeout/)
- unleash-interactive-clarify: Added an interactive clarify ask
  gate to `/uf.unleash` Step 1 (Clarify, Speckit tier): each
  question Dewey cannot answer -- and every question when
  Dewey is unavailable -- is now put to the human through a
  single question tool call before any exit, instead of
  ejecting the developer into manual spec editing and a full
  pipeline re-run. One question per call, no batching (the
  next ask only after the previous response), each carrying
  the question text and its surrounding spec context; the
  ask SHOULD present 2-5 mutually exclusive options drawn
  from the question's own enumerated alternatives, MUST
  list the spec's stated working default first labeled
  "(Recommended)" when the spec states one, MUST keep a
  custom free-form answer enabled, and MUST include a defer
  option in every ask. Questions Dewey answered never reach
  the gate (silent auto-resolution preserved); there is no
  question cap -- every unanswerable question is resolved or
  deferred before Step 1 completes. A chosen or custom
  answer resolves through the existing `resolve_clarification`
  tool with a new optional `resolved_by` enum ("dewey" |
  "human", default "dewey"): `source` is now conditionally
  required -- required for "dewey", rejected for "human"
  (the ask gate itself is the answer's provenance), enforced
  fail-closed at the schema level -- and the `## Clarifications`
  log entry now records who resolved each question:
  "(Dewey-resolved from ...)" as today versus
  "(human-answered during /uf.unleash clarify)" for ask-gate
  answers. Deferred questions -- and all unanswerable
  questions when the question tool is unavailable in the
  session -- flow to the existing clarify exit unchanged,
  the fallback for unattended runs. After processing, Step 1
  announces the counts of questions auto-resolved by Dewey,
  human-answered at the ask gate, and deferred, proceeding
  to Step 2 (Plan) when the unanswerable list is empty; the
  Guardrails section names the ask gate as a second
  legitimate mid-pipeline human interaction alongside the
  Step 4 per-finding spec review decision gate. Vitest cases
  in `.opencode/test/unleash-clarify.test.ts` pin the
  `resolved_by` schema, the conditional `source` requirement,
  and both provenance renderings (existing Dewey-path
  assertions unchanged under the default); scaffold mirrors
  under `internal/scaffold/assets/opencode/` updated
  byte-identically (drift-detection tests).
  (Spec: openspec/changes/unleash-interactive-clarify/)
- rebase-upstream-before-push: Added a step 4 "Sync with Base
  Branch" to `/uf.finale`, between commit and push, so PRs
  are no longer born stale when the base branch has advanced.
  Backed by a new `uf_finale_base_state` uf-finale plugin
  tool (8 → 9 registered tools): it resolves the target
  remote (`upstream` when present, else `origin`), resolves
  the base branch (the remote's HEAD via `git symbolic-ref`,
  `main` fallback), fetches it, and returns `{remote,
  baseBranch, baseRef, aheadBy, behindBy}` in the standard
  success/failure envelope. When the branch is behind, a
  session-resume-guarded MANDATORY GATE offers rebase onto
  `<remote>/<baseBranch>` (recommended), continue without
  rebase (PR will be behind), or abort; a confirmed rebase
  that conflicts aborts via `git_rebase_abort`, reports the
  conflicted files, and stops with the pre-rebase state
  preserved. The push step selects its mode from the sync
  outcome: `git_push_force_with_lease` after a rebase on a
  branch with an upstream, plain `git_push` (with
  `setUpstream`) for a first push. A base-state check failure
  (fetch or count, e.g. offline) is a soft gate -- a retryable
  `BASE_SYNC_FETCH` or `BASE_SYNC_COUNT` warning, then the
  finale proceeds exactly as before. Steps
  after the insertion renumber (Push 4→5, PR 5→6, CI 6→7
  with 6b→7b, Return to Main 7→8, Summary 8→9); the step-2
  no-changes path now lands on the sync step; all in-file
  cross-references update. Scaffold mirrors under
  `internal/scaffold/assets/opencode/` updated byte-identically
  (enforced by drift-detection tests). Unit tests in
  `.opencode/test/uf-finale.test.ts` cover upstream remote
  preference, origin-only fallback, symbolic-ref failure
  falling back to `main`, the offline `BASE_SYNC_FETCH`
  envelope, the `BASE_SYNC_COUNT` envelope when commit
  counting fails, and ahead/behind counts.
  (Spec: openspec/changes/rebase-upstream-before-push/)
- delegation-skill-enforcement: Closed the enforcement gap
  behind audit finding F6 / issue #787 -- the "mechanical
  tasks use repo tooling" prose rule in `uf.unleash.md`
  graduated to a fail-closed tool contract (Principle VI
  applied to its own enforcement gap).
  `uf_delegate_command`
  (`.opencode/plugins/uf-workflow/index.ts`) gained three
  parameters: `task_classification` (`deterministic` |
  `judgment`; required for prompt-only delegation, optional
  for command-path), `skill` (a repo skill name resolved
  against `.opencode/skills/` then `.opencode/skill/` with
  first-root precedence on collision, or a
  traversal-guarded repo-relative script path --
  existence-verified before the command-file read,
  host-model resolution, and child spawn), and
  `skill_absent_reason` (the recorded justification).
  Deterministic-classified calls supplying neither field
  fail non-retryably with `SKILL_REFERENCE_REQUIRED`;
  unresolvable references fail with `SKILL_NOT_FOUND`
  naming the searched locations; both envelopes carry
  remediation text. A resolved reference is injected into
  the composed prompt as a tool-rendered directive at a
  fixed position (after command text and feature-dir
  context, before the extra prompt), and the
  classification, resolved reference, and any recorded
  reason are written to the checkpoint data and success
  envelope -- the audit record, not prompt archaeology.
  The command template's "Mechanical tasks use repo
  tooling" prose block (with its other-project
  renumber-adr example) became a self-describing
  classification step plus the parameter contract on
  every prompt-only call shape -- quick-tier
  whole-change, per-task implement, and code-fix -- and
  Swarm parallel spawn prompts now carry the
  classification and verified reference in the subtask
  description. Governance layers: the determinism pack
  (repo-local) bumped 1.2.0 → 1.3.0 adding DE-008
  [MUST] (deterministic delegation carries a verified
  skill/script reference or a substantive recorded
  absence reason; delegation instruction uses the
  parameter contract, not prose-only skill
  instructions) and joined the MUST/CRITICAL severity
  mapping; the determinism-first skill gained matching
  delegation guidance and Related Enforcement entries;
  and divisor-guard's Code Review Mode checklist gained
  a Deterministic Delegation Discipline section
  (self-describing; cites no repo-local artifacts). All
  three scaffold-embedded sources (uf-workflow plugin,
  uf.unleash.md template, divisor-guard.md) updated
  with byte-identical mirrors, drift-detection tests
  green. Tests: `.opencode/test/unleash-delegate.test.ts`
  grew to 77 tests covering every spec scenario (skill
  resolution across both roots, first-root collision,
  script paths, traversal rejection, SKILL_* envelope
  remediation, golden-shape directive assertions,
  checkpoint round-trips, judgment pass-through,
  command-path exemption), with argument-contract pins
  added to `uf-workflow.test.ts` and
  `scratch-smoke.test.ts` (DE-007 layer 1). (Spec:
  openspec/changes/delegation-skill-enforcement/,
  Refs: #787)
- unleash-tier-routing: Added a tier-routing step to `/uf.unleash`
  for ON_MAIN/UNRECOGNIZED_BRANCH states: autonomous tier selection
  via the new tier-routing skill, a `uf_unleash_route_decision` tool
  that records the decision, mechanically enforces risk floors
  (rejecting `quick` when a floor signal is present), and creates
  `quick/<name>` branches; a `quick` workflow tier that runs
  implement, pre-flight checkpoint, review council, retrospective,
  and demo without spec artifacts; issue-reference resolution
  (`#NNN`/URLs via `gh issue view`, untrusted-content handling)
  threaded through delegation prompts and re-keyed checkpoint state
  so `/uf.finale` emits `Closes #<N>` for every tier; and
  `WORKFLOW_TIERS` gaining `quick` across gate, resume, templates,
  and finale.
- seam-verification: Added three test layers verifying the
  seams prose→tool migrations create, plus pack rule DE-007
  codifying the obligation. Layer 1 — registration
  surface: new suite `.opencode/test/registration-surface.test.ts`
  (20 tests) dynamically enumerates all 47 tools across
  the four plugins, asserting presence with description
  and execute, the pre-#732 `parameters:` mis-key guard
  (the load-bearing content of the biconditional
  schema-non-empty-iff-declared property — the SDK
  `tool()` helper is an identity pass-through over `args`
  alone), and execution of the `z.object(args)` conversion
  the host validates input through (it throws on non-zod
  shapes and rejects non-object payloads); the zod-shape
  fallback is covered structurally with a documented
  transition condition. Layer 2 — documented
  output shape: new suite `.opencode/test/golden-output-shape.test.ts`
  (41 tests over 43 documented-output-shape sites across
  uf-workflow/uf-finale/review-dispatch) executes each
  documented tool call in the suite's registry scope and
  asserts the documented fields are present in the
  returned envelope, with all 8 `format_unleash_exit`
  variants additionally pinned by tool==lib equivalence
  to the renderer goldens; the fixture inventory is
  grep-derived to prevent drift, and the four
  `dispatch_review_runs` sites are pinned in
  `dispatch-review-runs.test.ts` as golden tests across
  every documented input variant (triage — the #735
  contract — code-mode, and feedback-mode). Layer 3 — round-trips
  and command-contract pins: write→read round-trip
  assertions in `uf-finale.test.ts` pin all 8 writer
  parameters (including `review_verdicts` and
  `learnings_stored`); the dispatch-artifact resume-parser
  round-trip in `finalize-review-dispatch.test.ts`
  confirms every consumed field pinned; and Go-side
  command-contract pins expand `TestUnleashCommand_ToolRoutingContracts`
  (`internal/scaffold/scaffold_test.go`) from 10 → 32
  subtests — census-complete: every tool the `uf.unleash`
  command text invokes is pinned or excluded as a
  non-migration seam. Determinism pack
  `.opencode/uf/packs/determinism.md` bumped 1.1.0 →
  1.2.0, adding DE-007 [MUST] (seam verification: a
  prose→tool migration increment must verify the seams
  it creates in the same increment — registration
  surface, documented output shape, round-trips;
  tasks.md must include a seam-verification task naming
  the three layers; violations are CRITICAL), with the
  matching authoring-time hook in
  `.opencode/skills/determinism-first/SKILL.md`. Pack and
  skill remain repo-local; no scaffold-mirror changes.
  (Spec: openspec/changes/seam-verification/, Refs: #765)
- router-pattern-codification: Extended the determinism
  policy one level, from step-level extraction to
  sequence-level collapse (the Router Pattern: the agent
  outputs a single intent; deterministic tool code maps it
  to the required sequence of calls). Determinism pack
  `.opencode/uf/packs/determinism.md` bumped 1.0.0 → 1.1.0,
  adding a terminal "Intent-Level Orchestration" section
  with DE-005 [MUST] (a fixed sequence of tool calls with
  no judgment between steps — each next call and its
  arguments fully determined by the previous call's
  structured result — MUST collapse into a single
  intent-level tool; ordering, batching, retry, failure-stop,
  and branching on structured results belong to the tool)
  and DE-006 [SHOULD] (intent-level tools keep judgment at
  their boundary: judgment products arrive as validated
  parameters, routing decisions execute inside the tool as
  constants or pure functions). Severity mapping updated to
  (DE-001, DE-003, DE-005) / (DE-002, DE-004, DE-006);
  DE-001..DE-004 rule text byte-unchanged (append-only IDs).
  Determinism-first skill
  `.opencode/skills/determinism-first/SKILL.md` gained
  chain-collapse guidance: new "Chains Without Judgment
  Collapse Too" section plus five prose updates (frontmatter
  description second sentence, twice-test extension, two
  mechanical-procedure bullets, extraction step 4, "DE-001
  through DE-006"). Rules enter every Divisor review prompt
  via existing pack auto-discovery. Both files remain
  repo-local (no constitution, AGENTS.md, scaffold, or
  plugin changes).
  (Spec: openspec/changes/router-pattern-codification/, Refs: #758)
- gaze-ai-report: Added a push-to-main Gaze AI report job to Local CI
  (`ci_local.yml`) consuming the SHA-pinned unbound-force/gaze reusable
  workflow with thresholds 30/12/55; `build-and-test` now uploads
  `coverage.out` as the `coverage-out` artifact for the same-run handoff.
- unleash-deterministic-tools: Migrated `/uf.unleash`'s
  remaining deterministic procedures into 11 tested
  uf-workflow plugin tools (uf_unleash_branch_gate,
  uf_delegate_command, uf_unleash_detect_resume,
  scan_clarifications, resolve_clarification,
  format_unleash_exit, format_unleash_demo,
  write_unleash_summary, parse_tasks, mark_task_complete,
  scan_conflict_markers) plus shared
  lib/branch-classification.ts (consumed by the refactored
  uf_finale_startup; legacy output shape preserved) and
  lib/unleash-templates.ts. Step tools auto-record
  checkpoints (13 ceremony blockquotes removed; the two
  review-loop iteration checkpoints remain explicit);
  every exit and the demo render through formatter tools
  with verbatim emission (OUTPUT FIDELITY GUARD and
  re-read instructions deleted; guardrail amended).
  Resumability is artifact-authoritative:
  uf_unleash_detect_resume derives review completion from
  .uf/artifacts/dispatch/ verdicts (branch-scoped,
  per-mode freshness) over checkpoint state.
  write_unleash_summary persists the unleash summary
  (.uf/artifacts/unleash-summary/<branch>.json) in the
  exact shape /uf.finale reads, closing the
  finale-token-reduction contract
  (whatWasBuilt/howToVerify/testResults; implements #707).
  The legacy persist_unleash_summary name remains
  registered as a compatibility alias of
  write_unleash_summary, but it now carries the
  write_unleash_summary contract (change_name, tier,
  feature_dir, review_verdicts, learnings_stored, plus the
  three demo bodies) — callers of the sibling change's
  three-parameter contract (whatWasBuilt/howToVerify/
  testResults only) receive INVALID_INPUT; alias removal
  will be revisited once
  openspec/changes/persist-unleash-summary/ archives.
  Command markdown + Go/TS test updates only; scaffold
  mirrors byte-identical. The tool layer is fail-closed
  end to end: every tool validates input through shared
  glue (parseToolInput/resolveToolParam/failureFromError),
  rejects git pathspec magic in feature_dir, and converts
  unexpected runtime failures into *_ERROR envelopes,
  with each catch-all path carrying a regression test
  (scan/resolve/demo); delegation pins for Steps 2/3/5
  and staged lib-module lockstep (content, tool-ownership,
  Divisor staging) guard the scaffold side. Includes the
  maintainer-approved review-matrix per-run timeout bump
  600s → 1200s (mirrors synced). Increment 2 of the
  deterministic-instruction migration. (Spec:
  openspec/changes/unleash-deterministic-tools/, Refs:
  #716, #707)
- persist-unleash-summary: `/uf.unleash` Step 10 (Demo) now
  persists the presented demo output via a new
  `persist_unleash_summary` uf-workflow tool: the What Was
  Built, How to Verify, and Test Results section bodies
  (excluding `##` headers) are written as a flat JSON
  artifact at `.uf/artifacts/unleash-summary/<branch>.json`
  (validation-first, hardened write: 0o700 dir, 0o600 file,
  symlink refusal, detached-HEAD and git-error failures).
  `/uf.finale` reads the artifact in the PR body through
  `uf_finale_pr_context`, replacing grep-based working-tree
  recovery. Soft-fail in the pipeline: persist errors warn
  and continue. Plugin tool + tests (14), command update,
  scaffold mirrors.
  (Spec: openspec/changes/persist-unleash-summary/,
  Refs: #707)
- unleash-direct-review-dispatch: Rewrote `/uf.unleash`
  Steps 4 (Spec Review) and 6 (Code Review) to call
  review-dispatch tools directly (resolve_base_ref,
  plan_review_dispatch, dispatch_review_runs,
  consolidate_dispatch) instead of delegating to a
  cobalt-crush-dev driver session — one child session
  removed per review step and the 1,145-line council
  command payload no longer enters the dispatch path;
  council protocol sections are cited as normative
  reference instead. Added a parent-side spec auto-fix
  consent gate: on REQUEST CHANGES with only LOW/MEDIUM
  findings, the question tool MUST be presented (Apply
  auto-fixes / Review findings first / Skip auto-fixes)
  before any spec artifact is modified; consented fixes
  follow severity.md (HIGH/CRITICAL report-only), then
  every included reviewer re-runs (max 3 iterations).
  Step 6 now runs the pre-flight soft gate before
  dispatch (branch-caused failures stop with fail-closed
  finalization and zero child reviewers; pre-existing
  failures recorded non-blocking) and maps verdicts:
  approving verdicts proceed, REQUEST CHANGES enters the
  ≤3-iteration fix loop with cobalt-crush-dev applying
  code fixes, INCONCLUSIVE/UNAVAILABLE exits with
  reasons. The "NEVER pause between steps" guardrail now
  names the consent gate as the single legitimate
  mid-pipeline human interaction. Command markdown only;
  scaffold mirror byte-identical (791 → 1006 lines).
  Increment 1 of the deterministic-instruction migration.
  (Spec: openspec/changes/unleash-direct-review-dispatch/,
  Refs: #716)
- review-voice-pack: Added `review-voice` + `review-voice-custom`
  convention pack pair for per-project review-output prose style
  (sentence style, framing, tone). Always-deployed via scaffold
  registration (7→9); applied to GitHub-posted prose in
  `/uf.review-pr`, `/uf.review-council`, `/uf.triage-issue`,
  `/uf.address-feedback`. Style-only precedence: MUST NOT alter
  severities, verdicts, finding counts, footers, or structural format.
  Custom packs are exempt from embedded-asset drift comparison (FR-023).
  (Spec: openspec/changes/review-voice-pack/, Fixes: #657)
- determinism-codification: Repo-local codification of the
  Deterministic Execution principle across the governance stack.
  Constitution amended 1.3.1 → 1.4.0, adding Principle VI
  "Deterministic Execution" to `.specify/memory/constitution.md`.
  New governance convention pack `.opencode/uf/packs/determinism.md`
  with rules DE-001 [MUST], DE-002 [SHOULD], DE-003 [MUST],
  DE-004 [SHOULD], auto-discovered by review dispatch with no
  plugin changes. New skill `.opencode/skills/determinism-first/SKILL.md`
  with classify-before-writing guidance for coding agents. AGENTS.md
  gains a "Determinism gate" Behavioral Rule (CRITICAL severity)
  plus an exhaustive Convention Packs listing. Test-file
  registration: `knownNonEmbeddedFiles` entries in
  `internal/scaffold/scaffold_test.go` and a governance-pack
  skip-list entry in `internal/schemas/packvalidator_test.go`.
  Pack and skill are deliberately repo-local (no `uf init`
  propagation). Motivated by the token-reduction epic (#659) and
  the uf.unleash audit (#716).
  (Spec: openspec/changes/determinism-codification/)
- finale-token-reduction: Reduced `/uf.finale` command template from
  ~1,089 to ~300 lines (~70% token reduction). Extracted deterministic
  procedures into plugin tools: 10 shared git tools and
  `normalize_model_name` in uf-workflow plugin, 8 composite tools in
  new uf-finale plugin. Implements unleash-summary artifact consumption
  (#707). Uniform plugin probe validation across all 4 plugins.
  (Spec: openspec/changes/finale-token-reduction/, Closes: #659)
- uf-workflow-checkpoint: Extended uf-workflow plugin with three new tools
  (`checkpoint`, `get_progress`, `clear_progress`) for unified workflow
  progress tracking. Six command files updated to replace execution
  checklist checkbox editing with structured JSON state files in
  `.uf/progress/`. Includes symlink defense, path sanitization, and
  restrictive file permissions (0o600/0o700). (Spec:
  openspec/changes/uf-workflow-checkpoint/)
- build-from-source: Added "Build from Source" install
  instructions to README.md and QUICKSTART.md. Documents
  prerequisites (Go 1.25+, make), clone + install commands
  (`make install`), and verification (`uf version`).
  (Spec: openspec/changes/build-from-source/,
  Fixes: #536)

### Removed
- remove-workflow-config: the `workflow` section of
  `.uf/config.yaml` is gone. Its only reader was the `/workflow`
  orchestration removed in v0.20.0
  (remove-mutimind-mxf-orchestration), so the per-phase execution
  modes and the spec-review toggle had no effect. `uf config init`
  no longer writes the commented block and strips it, commented
  or not, from an existing file (backup in `.uf/config.yaml.bak`).
  An uncommented `workflow:` key is still ignored at load time, and
  `uf config validate` now prints a `WARN` line for it (a
  `warnings` array in `--format json`) without failing, so older
  configs keep validating.
- toolkit-gaze-2.5.0: uf no longer forks or pins
  `.opencode/commands/speckit.testreview.md`. Gaze created that command
  and `gaze init` owns and refreshes it, so the gaze 2.5.0 re-scaffold
  keeps gaze's version. The uf fork's review-dispatch contract and its
  Go contract tests (`TestCommandContracts_SpeckitTestReview` and the
  testreview entries in the shared-boundary and stale-language tests)
  are removed; a test still pins that uf never embeds the file.

- remove-mutimind-mxf-orchestration: Removed Muti-Mind product owner
  hero (cmd/mutimind, internal/backlog, internal/sync, schemas/hero-manifest,
  schemas/backlog-item, .opencode/agents/muti-mind-po.md, 12 muti-mind
  commands). Removed Mx F manager hero (cmd/mxf, internal/coaching,
  internal/dashboard, internal/impediment, internal/metrics, internal/sprint,
  schemas/acceptance-decision, schemas/metrics-snapshot, schemas/coaching-record,
  schemas/workflow-record, .opencode/agents/mx-f-coach.md, 5 workflow commands).
  Removed internal/orchestration swarm orchestration engine. Updated
  documentation, configuration, and constitution references. Constitution
  amended to v1.3.1 (PATCH: remove Muti-Mind and Mx F references).
  (Spec: openspec/changes/remove-mutimind-mxf-orchestration/, Fixes: #565, Fixes: #566)

### Changed
- sandbox-opencode-major-matching: `uf sandbox` now matches its
  container image to the host's opencode major. With no `--image`
  flag, `UF_SANDBOX_IMAGE` or `sandbox.image`, it runs
  `opencode --version`, maps major 1 to
  `quay.io/unbound-force/opencode-dev:v1` and major 2 to `:v2`
  (`:latest` when opencode is missing), pulls the tag, and
  creates the container from the pulled digest
  (`<repository>@sha256:<digest>`) — never from the movable tag —
  printing both to stderr. Explicit image values are validated
  (empty, over-length, whitespace, control characters or
  off-charset values fail naming the source) and used exactly as
  given. Before the client attaches, the host and container
  majors are compared (container major from the image labels —
  `io.unbound-force.opencode-major` authoritative,
  `org.opencontainers.image.version` the fallback — or the health
  endpoint); a mismatch, or a major that cannot be read, fails
  closed with an error naming both versions and the matching
  tag. The attach call follows the major: v1
  `opencode attach <url>`, v2 `opencode --server <url>`. Attaching
  to a v2 sandbox currently requires exporting `OPENCODE_PASSWORD`
  first: the v2 server generates a password that `uf sandbox` does
  not yet pass through. Password plumbing is tracked in #1908. A
  busy host port 4096 picks the next free port in 4096–4110 and
  reports it on stderr. `uf doctor` gains a `Sandbox` group
  whose `sandbox version` check reports the host major and
  mapped tag; it warns — never fails — when opencode is missing,
  unparseable or unmapped, and never changes the exit code by
  itself. (Issue #1180, docs #1909; Spec:
  openspec/changes/sandbox-opencode-major-matching)
- council-before-merge: the Review council rule in `AGENTS.md` now
  asks for a council approval before a PR merges, not before it
  opens. Code changes after an approval need a new one, and an
  approval from `/uf.review-pr`, including its light check, counts.
  The exemptions are unchanged. (Issue #1849)
- gaze-pr-gate: the `CRAP Gate` on code PRs now judges what the PR
  changed instead of whole-repo totals. It calls Gaze v2.11.0's
  `reusable_gaze_gate.yml`, which scores the PR and its base commit
  (a new `Base Coverage` job runs the same test command at the base
  in parallel with `Build and Test`) and fails on a function the PR
  added over CRAP or GazeCRAP 15 (`.gaze.yaml`) or made worse past
  it; contract coverage must stay at 55%. `CI OK` fails when the
  gate or its base coverage is anything but successful on a code PR,
  or anything but skipped on a push or chore PR. `make crap-gate`
  runs the same comparison against its merge base with
  `CRAP_GATE_BASE` (default `origin/main`). The push-time Gaze AI
  Report moves to v2.11.0 and keeps its whole-repo limits. (#1834)
- crap-gate-on-prs: the CRAPload (30), GazeCRAPload (12) and
  contract coverage (55%) limits now block code PRs instead of
  only failing after merge. A new `CRAP Gate` job in
  `ci_local.yml`, which `CI OK` needs, runs `make crap-gate`
  (`gaze report --format=json` over the coverage `Build and Test`
  made, no AI and no secrets); chore PRs skip it. The push-time
  Gaze AI Report stays for reading. Main was under the contract
  coverage limit (53.5%), so tests that asserted nothing or only
  one field now check the whole result, which brings it to 55.4%.
  (#1794)
- eval-council-timeout: council eval runs that loop through three or
  four review rounds no longer hit the 90-minute limit. Each
  `.eval/council/*/task.yaml` now sets `timeout_seconds: 9000`
  (150 minutes), and the `ci_eval_council.yml` run job's
  `timeout-minutes` rises from 120 to 180. Worst-case full-run wall
  time grows to about 7.5 hours, within SC-006's 12 hours. (Spec:
  openspec/changes/archive/2026-12-23-eval-council-timeout)
- uf-init-update-divisor-personas: shipped Divisor personas
  (`.opencode/agents/divisor-*.md`) are tool-owned: `uf init`
  rewrites an outdated persona and reports it under "updated"
  instead of hiding the staleness behind "skipped"; a current
  persona stays "skipped" and a repo's own agent files are
  never touched. The stale-model-pin advisory (`uf init` and
  `uf doctor`) no longer warns for shipped personas -- they
  refresh automatically -- and keeps covering user-owned
  agents. (Spec:
  openspec/changes/uf-init-update-divisor-personas/,
  Fixes: #1617)
- review-matrix-source-of-truth: the review matrix
  (`.uf/review-matrix.yaml`) is now the source of truth for
  which Divisor reviewers run per mode: a reviewer is
  scheduled only when the matrix lists it for that mode
  (`advisor[mode]` or `runs[mode]`), checked before
  `relevance()` so the gate applies in `--full` mode and to
  the baseline reviewers. Removing a reviewer from the
  matrix stops it in that mode while its persona file and
  manifest entry stay installed; `uf init` keeps installing
  every shipped persona regardless of the matrix. Extra
  `divisor-*` agents the matrix does not list are skipped
  as `not-in-matrix` without failing the plan. The tier-cap
  floor now counts matrix-scheduled baseline reviewers
  (`baseline_scheduled_count`) instead of `always-required`
  reason codes (modified `tier-agent-cap` FR-001). The
  stale-entry advisory no longer suggests removing manifest
  entries and stays silent for matrix-disabled reviewers.
  The scaffolded template documents that membership decides
  which reviewers run and that an `always` entry is inert
  for a mode the agent is not listed in, and the
  dispatch-advisor skill's contract statements match the
  gate. (Spec:
  openspec/changes/review-matrix-source-of-truth/,
  Fixes: #1616)
- ci-pr-scope-via-ship: the `changes` jobs in `ci_local.yml` and
  `ci_checks.yml` now call jflowers/ship's reusable
  `pr-scope.yml` (pinned by SHA) instead of
  `scripts/detect-learnings-only.sh`, which is removed with its
  test. Besides Dewey learnings PRs it also skips toolkit
  rollouts (`jflowers`, `chore/toolkit-*`, every file under
  `.opencode/`). `ci_crapload.yml` gains its own `scope` job and
  gates CRAP load analysis and its PR comment on it; security and
  dependency scans stay ungated, so they still see a toolkit
  rollout's `.opencode/package.json`. `CI OK` and `Standardized CI OK` now require
  the gated jobs to succeed for code PRs and to be skipped for
  chore PRs. Pushes to `main` still run everything.
- review-dispatch-a-reviewer-with-empty-ou: a reviewer run whose
  final response is incomplete (empty final text, or finish
  reason `length`) no longer counts as a successful approving
  vote. The shared executor fails empty final text as a
  retryable `child_empty_response` and carries the finish
  reason on success results; dispatch finalization re-derives
  the rule (defense-in-depth for executor-bypassing callers and
  truncated runs): with zero accepted submissions the run is
  reclassified `failed` (`child_empty_response`, retryable,
  `workflow_verdict: null`) -- counted in `run_counts.failed`,
  excluded from successful votes -- and with accepted
  submissions the run stays `success`, its verdict forced to
  the kind-native non-approving value (`REQUEST CHANGES` /
  `NEEDS-CLARIFICATION` / `AUTHOR-DECIDES`). A
  `child_empty_response` warning with finish-reason and token
  provenance surfaces in the dispatch artifact and council
  report. (Spec:
  openspec/changes/review-dispatch-a-reviewer-with-empty-ou/,
  Fixes: #1052)
- merge-plugin-runtime-deps-docs (#1012): the hero-repository
  remediation runbook in `docs/osv-transitive-scan.md` now says
  `uf init` merges `.opencode/package.json` (keeping user-added
  runtime and dev dependencies, resetting shipped pins, rewriting
  the tool-owned `overrides`) and that `manifest-install` compares
  only the pins uf ships.
- feedback-reply-tools-docs (#1003): `docs/usage.md` and
  `docs/architecture.md` now describe `/uf.address-feedback`
  asking both reply questions before posting, then filing
  issues, posting replies and resolving threads in one
  `post_feedback_replies` call that a re-run resumes, plus
  `file_feedback_issue`. `docs/architecture.md` notes the
  feedback-triage 1.1.0 `file`/`reply` decisions and the
  1.0.0 reader incompatibility.
- docs-catchup-955-993: user docs now describe what PRs #955,
  #957, #958, #959, and #993 shipped. `docs/usage.md` covers the
  `/uf.address-feedback` PR-head checkout (HEAD-keyed identity,
  stop conditions, push target, resume), the pre-flight hard
  gate's 3-attempt limit, and the repo-local Linguist and
  Determinist with their evidence commands (`make
  lint-instructions` with `--base`/`--changed`, exit codes,
  IL-042, `tool-inventory --match`/`--seams`, the advisory
  pre-flight check). Persona counts now say 9 delivered by
  `uf init` and 11 in this repository (usage, QUICKSTART);
  `docs/architecture.md` lists both repo-local personas and the
  exact `resolve_review_mode` light-check conditions;
  `docs/heroes.md` links the divisor-determinism and
  instruction-lint specs; `docs/osv-transitive-scan.md` documents
  the zod 4.6.6 / toml 5.0.1 pins, their advisories, the zod
  override, and the provenance record for hero-repo adopters.
  (Docs: #967, #970, #977, #980, #995, #996)
- feedback-reply-tools: `/uf.address-feedback` posts replies, files
  FILE items' issues, and resolves addressed threads in one call to
  the new `uf-workflow` tool `post_feedback_replies` (#966). The
  tool takes the confirmed reply text, decisions, and the author's
  resolve decision, maps review comments to thread node IDs through
  a paginated GraphQL `reviewThreads` lookup, stops posting at the
  first failed post, records each step per item in
  `.uf/feedback/pr-<N>/state.json` so a re-run resumes (including
  resolving threads an earlier run left open), records the
  `reply-comments` checkpoint only when nothing is left, and
  returns a rendered summary line. Both reply questions are now
  asked before posting, and `clear_progress` moves after the
  artifact. The new `file_feedback_issue` tool files one finding
  with one retry and a duplicate check against the feedback cache
  (#998). Both tools pass untrusted text to `gh` only through
  `0o600` temp files and argument arrays and fail with the
  fetch-tool error contract. New feedback-triage schema 1.1.0
  (#999): `file` and `reply` decisions, `filed_issue_number` and
  `filed_issue_url`, and `filed` and `replied` summary counts; 1.0.0
  stays for historical reads and is a strict subset. Instruction
  delta (DE-004): `uf.address-feedback.md` 1510 -> 1509 lines,
  +147 tokens (three shell blocks and the cache-flag bookkeeping
  removed; the parameter mapping and two output examples added).
  (Spec: openspec/changes/feedback-reply-tools/, Docs: #1003)
- feedback-loop-scope: `/uf.address-feedback` changes code only for
  CRITICAL and HIGH findings (unlabelled findings count as HIGH);
  MEDIUM and LOW findings are filed as issues or answered, and their
  threads resolved. It runs the pre-flight skill in hard-gate mode
  before pushing instead of `/uf.review-council`. `/uf.review-pr`
  gains a re-review evaluator, the `resolve_review_mode` plugin tool:
  a small, contained push after the current user's earlier review
  gets a light check that verifies the earlier CRITICAL and HIGH
  findings and can approve, and anything else gets the full council.
  Dewey learnings stay off feature and PR branches: `uf_finale_stage`
  no longer stages `.uf/dewey/learnings/`, and they reach `main`
  through a separate `chore/dewey-learnings-*` PR. The superseded
  `dewey-learning-pr-policy` and `finale-dewey-commit` changes move
  to the archive. (Spec: openspec/changes/feedback-loop-scope/)
- advisory-approval-event: `/uf.review-pr` posts an `APPROVE WITH
  ADVISORIES` verdict as `APPROVE` when no finding is CRITICAL or
  HIGH. A verdict with a CRITICAL or HIGH finding, or a finding of
  unknown severity, still posts as `COMMENT`, now with a note that
  those findings need human judgment before merge. The confirmation
  gate picks its options from the mapped event.
- stop-shipping-plugin-lock: `uf init` no longer ships or tracks
  `.opencode/package-lock.json`. opencode and users also install into
  `.opencode/`, so a tool-owned lock was overwritten on every
  `uf init` or broke `npm ci`. Plugin activation now runs
  `npm install --ignore-scripts --omit=dev --no-package-lock
  --no-audit --no-fund`, which neither reads nor writes a lock.
  `.opencode/.gitignore` gains `package-lock.json` through the
  existing merge-only writer. `uf doctor` replaces its manifest-lock
  check with `manifest-install`, which compares each `package.json`
  pin with the installed version. `package.json` keeps its exact
  direct pins and the `toml`/`uuid`/`zod` overrides; other
  transitive versions now resolve at install time. This repository
  also stops tracking the lock, and `make plugin-test` installs with
  `--no-package-lock` through an exact-pinned npm 11
  (`npx -y npm@11.6.2`), because node 22's bundled npm 10.9.9
  crashes in Arborist building the lockless vitest 5 peer graph.
  The scaffolded `package.json` ships no `devDependencies`, since a
  lockless install resolves them even under `--omit=dev` and the
  same crash would break activation on npm 10; `uf init` keeps any
  `devDependencies` a target already declares, and `uf doctor`
  checks only the runtime packages. `manifest-install` fails, rather
  than passes, when an installed `package.json` exists but cannot be
  read. OSV-Scanner and Dependabot lose lock-based transitive
  scanning; the Security Checks workflow compensates with a
  throwaway-lock scan (a pinned npm builds an ephemeral lock,
  osv-scanner reads it, and the lock is discarded) — repeated daily
  by the Scheduled Jobs workflow so newly-disclosed transitive
  advisories surface without a push — and the direct
  `package.json` pins remain scannable. The throwaway-lock scan
  already caught vulnerable pins (zod 4.1.8, toml 4.2.0); they now
  ship as zod 4.6.6 and toml 5.0.1, with a `zod` override forcing
  the nested copy `@opencode-ai/plugin` pins onto the fixed
  version. Rollout: existing hero
  repositories can drop their committed lock with
  `git rm --cached .opencode/package-lock.json`; review the
  scanner-loss posture first and copy the compensating
  throwaway-lock scan from `docs/osv-transitive-scan.md`.
  Repositories whose `.opencode/package.json` declares
  `devDependencies` MUST move to npm 11 before rerunning
  `uf init`: `uf init` keeps those `devDependencies`, and
  activation crashes on npm 10.9.9, the npm bundled with
  node 22 — run the install through `npx -y npm@11.6.2`
  (the same escape hatch the `uf init` and `uf doctor`
  remediations carry). `uf doctor` warns on that
  combination, and warns when the lock is still
  git-tracked, pointing at `git rm --cached` as the
  remediation. (Spec:
  openspec/changes/stop-shipping-plugin-lock/,
  Docs: #964, unbound-force/website#382)
- split-host-resolution-failure-classes: Host-resolution
  failures in the review-dispatch plugin's `executeDispatchRun`
  now split by cause instead of collapsing into one retryable
  class. Structural causes -- the parent session's current
  message is not an assistant message, carries no model
  identity, or carries an invalid variant -- surface the
  non-retryable `host_model_structural` error code with the
  shared failure's remediation string preserved in the message
  shape `<message>. Remediation: <remediation>; retrying will
  not fix this.`; transient lookup failures keep the
  retryable, sanitized `host_model_unavailable`. One shared
  `hostResolutionFailureResult()` helper classifies both the
  host-source branch (RD-FR-037) and the advisor fallback
  (#693), so the split is symmetric by construction, and an
  abort signal keeps `cancelled` precedence over
  classification. `retryable` on these pre-execution early
  exits means caller re-invocation only -- no run file exists,
  so `redispatch_failed_runs` (DR-FR-002) has nothing to
  target, and a dispatch session whose included plan entry
  early-exited consolidates fail-closed ("included plan entry
  has no run" -> `INCONCLUSIVE`).
  (Spec: openspec/changes/split-host-resolution-failure-classes/,
  Fixes: #914)
  (Docs: #919, unbound-force/website#370)
- reviewer-capabilities-init-survival: Reclassified
  `.uf/reviewer-capabilities.yaml` from tool-owned to
  project-owned in the scaffold's `isToolOwned` table,
  mirroring `.uf/review-matrix.yaml`: seeded once on first
  deploy, skipped on plain `uf init` re-runs, and reset only
  by `--force`, which remains a destructive reset for both
  review-config files. Custom Divisor agent registrations in
  a generated repository's `reviewers:` list now survive
  re-init byte-for-byte instead of being silently reverted
  to the embedded canonical list; canonical capability-list
  updates no longer auto-flow to generated repositories, so
  the seeded file stays as deployed until a project edits
  it, and a manifest missing a newly deployed agent fails
  closed at dispatch with the remediation message naming
  the missing agent and file. The ownership split is pinned
  by the flipped test-table entry and a re-run regression
  test; `docs/architecture.md` and `docs/configuration.md`
  state the symmetric seeding and survival semantics for
  both review-config files.
  (Spec: openspec/changes/reviewer-capabilities-init-survival/,
  Fixes: #884)
- question-tool-presentation-contract: Applied the question-tool
  presentation contract to all 22 human-facing decision gates in
  `/uf.triage-issue` (8), `/uf.address-feedback` (6), and
  `/uf.review-pr` (8): each gate prints its decision content as
  plain session text above the question tool (visibility
  directive — the same details and options), adds per-option
  reasoning (what each choice does and when it fits) and an
  advisory recommendation grounded in the command's own
  assessment data, and presents the recommended option first,
  labeled "(Recommended)". Option sets, MANDATORY GATE markers,
  session-resume guards, and CRITICAL RULEs are unchanged; the
  scaffold mirrors are synced byte-identical, and a new structural
  pin test (TestQuestionToolPresentationContractGates) enforces
  the shared contract fragments, the per-gate option inventories,
  and the per-command gate counts (8/6/8).
  (Spec: openspec/changes/question-tool-presentation-contract/)
  (Docs: #853, unbound-force/website#339)
- update-run-pipeline-plan: `/uf.run-pipeline-plan` now executes
  each work item through two `uf_delegate_command` delegations
  (`/uf.unleash`, then `/uf.finale`) instead of three `general`
  subagents running `/opsx-propose` -> `/uf.unleash` ->
  `/uf.finale` — the child `/uf.unleash` session resolves the
  issue, routes the tier, and runs the entry command itself.
  The orphaned Gate Relay Protocol (`GATE:<name>` structured
  values, `task_id` resumption, the "subagents MUST NOT invoke
  the question tool" rule — implemented by no command) is
  removed: human gates inside delegated commands surface
  as tool-rendered paused exits relayed verbatim
  (question-tool prompts inside a parented child do
  not surface; the delegation wedges at the gate until
  timeout, recovered by clearing the gate on the
  branch or an orchestrator re-anchor), and the
  orchestrator's `question` use is limited to Phase 0
  triage and pause-relay decisions. Paused exits are now
  modeled: any `/uf.unleash paused at:` heading (eleven known
  variants) is relayed verbatim, the todowrite entry is
  annotated `[BLOCKED: <variant>]`, and a pause-relay question
  offers re-run / skip / abort; hard delegation failures route
  through the same protocol. The disk handoff table now checks
  the feature branch before `/uf.finale` and the PR plus clean
  return to `main` after. The `/uf.finale` description
  refreshes to nine steps (including sync-with-base), the
  explicit-staging guardrail re-anchors to verification-only
  (staging happens inside the finale child via
  `uf_finale_stage`), the Closes linkage becomes a
  verification backstop (`gh pr view` / `gh pr edit`) threaded
  natively via `originating_issue`, and tracking requires
  `gh pr checks` green before `[x]` with a non-green-CI relay
  protocol. Scaffold mirror under
  `internal/scaffold/assets/opencode/commands/` synced
  byte-identically (enforced by drift-detection tests).
  (Spec: openspec/changes/update-run-pipeline-plan/)
  (Docs: #838, unbound-force/website#332)
- spawn-subtask-classification-params: The `/uf.unleash` Swarm
  parallel path's spawn call now carries the delegation
  classification contract as tool parameters. The implement
  step's parallel-execution spawn call block passes
  `task_classification` and, for deterministic tasks, the
  verified `skill` reference or `skill_absent_reason` to
  `replicator_forge_spawn_subtask` in a fenced call block
  mirroring the `uf_delegate_command` call blocks, forwards
  any returned `skill_directive` verbatim, and names the
  fail-closed behavior the tool enforces before the subtask
  spawns (input validation on a missing classification or on
  skill fields in a judgment-classified call,
  `SKILL_REFERENCE_REQUIRED`, `SKILL_NOT_FOUND`). The
  description-carrier prose and the "no classification
  parameters" sentence are deleted: both were false since
  unbound-force/replicator#143 shipped the parameter
  contract on the spawn tool, and the prose-only spawn calls
  failed the deployed tool's required `task_classification`
  input validation, breaking the Swarm parallel path; the
  parameterized template stays forward-compatible with older
  replicator binaries (Go's `json.Unmarshal` ignores unknown
  fields). Scaffold mirror
  `internal/scaffold/assets/opencode/commands/uf.unleash.md`
  synced byte-identically. Governance wording corrected to
  the same carrier: DE-008's Swarm-path clause in
  `.opencode/uf/packs/determinism.md` now binds Swarm-path
  `[P]` delegations to pass the classification and reference
  as spawn-tool parameters (pack bumped 1.3.0 -> 1.4.0; rule
  strengthened, MUST/CRITICAL mapping unchanged), the Guard
  reviewer's Deterministic Delegation Discipline checklist
  (`.opencode/agents/divisor-guard.md` + scaffold mirror)
  audits spawn call parameters instead of subtask prompt
  prose, and the determinism-first skill's Swarm-path
  guidance and Related Enforcement entries name both
  delegation tools' contracts. Pin tests in
  `internal/scaffold/scaffold_test.go` assert the parameters
  are present and the stale sentence absent in both the
  canonical command and its mirror. (Spec:
  openspec/changes/spawn-subtask-classification-params/,
  Fixes: #830, Refs: unbound-force/replicator#143)
- unleash-build-test-fix-loop: /uf.unleash no longer halts for a
  human when a blocking gate reports a failing check. The quick-tier
  pre-flight gate, the per-phase checkpoint, and Step 6's pre-flight
  soft gate (branch-caused or unknown failures) now classify every
  failure by causality at gate entry, then run a build/test
  fix loop for change-caused or unknown-origin failures: up to
  3 iterations (a durable budget recorded in the gate's checkpoint
  data, spanning sessions across resumes) of delegating the
  diagnosis and repair to cobalt-crush-dev via prompt-only
  uf_delegate_command (task_classification declared per call), then
  deterministically re-running the exact pre-flight commands in the
  calling gate's mode and re-classifying remaining failures.
  A phase checkpoint whose loop succeeds re-records its verdict as
  green (superseding the failed record); the quick gate records
  quick-pre-flight; Step 6 proceeds to its dispatch. Pre-existing
  and environmental failures never enter the loop; the gate treats
  them as green and records them in the checkpoint inventory. Each
  gate still exits through its unchanged format_unleash_exit
  variant once change-caused checks persist past the budget's
  3 total iterations, and the guardrails exit list now reads
  "build/test failures that persist after the fix loop's
  3 iterations". Scaffold pins cover the loop in both the command
  and its mirrored scaffold asset. (Spec:
  openspec/changes/unleash-build-test-fix-loop/, Docs: #819,
  unbound-force/website#322)
- spec-review-per-finding-gate: Replaced the bulk spec auto-fix
  consent gate and the HIGH/CRITICAL dead-stop in spec review
  with a per-finding decision gate. Each REQUEST CHANGES finding
  is presented one at a time in severity order (CRITICAL, HIGH,
  MEDIUM, LOW) as session text with per-option reasoning and a
  recommendation, followed by a question tool offering "Apply
  suggested fix" (any severity -- a human-directed consented
  edit), "Override & continue" (justification recorded in
  checkpoint data and the final report), "Show more context",
  "Pause & exit" (routes through the tool-rendered spec-review
  exit), and "Apply all remaining LOW/MEDIUM fixes" (bulk
  shortcut, LOW/MEDIUM only). The pipeline cannot proceed past a
  HIGH/CRITICAL finding without an explicit per-finding human
  choice; the autonomous auto-fix boundary stays LOW/MEDIUM-only
  (severity.md gains a clarifying note); the 3-iteration
  re-review cap, session-resume guard, and override recording
  are retained. The spec-review exit reason string now reads
  "Unresolved spec review findings (pause or iteration cap)".
  Applies to `/uf.unleash` Step 4 and `/uf.review-council` Spec
  Review Mode; scaffold mirrors and structural tests updated in
  lockstep.
  (Spec: openspec/changes/spec-review-per-finding-gate/, Fixes: #777)
- ts-plugin-coverage-gate: Raised the statements coverage
  floor for the `.opencode/` TypeScript plugin suite from 90
  to 94 percent in `.opencode/vitest.config.ts`; enforced by
  the existing `plugin-test` / `make check` / Local CI
  `plugin-tests` chain; resolves the coverage-gate deferral
  tracked by #780. (Spec:
  openspec/changes/ts-plugin-coverage-gate/, Closes: #780)
- unleash-pipeline-hardening: Hardened the `/uf.unleash`
  pipeline against the failure modes surfaced by the
  fullsend field audit. Delegation: `resolveHostModel` is
  variant-optional and throws the new
  `StructuralHostModelError`; `uf_delegate_command`
  classifies host-resolution failures as structural
  (non-retryable, with remediation) or transient
  (retryable) instead of failing opaquely. Review diffs:
  new shared core `.opencode/lib/review-diff.ts` plus a
  `capture_review_diff` tool (review-dispatch plugin)
  replaces prose diff-capture in the template's spec and
  code review steps — bounded, fail-closed, with
  uncommitted-local and divergence fallbacks — verified
  per DE-007 (registration surface, golden output shape,
  real-repo round-trip). Tier routing: route decisions
  validate tier entry-command existence
  (`ROUTE_TIER_TOOLING`, `TIER_ENTRY_COMMANDS`) and stop
  through the new `tier-routing-dirty-tree` and
  `tier-routing-missing-tooling` exit variants; review
  planning stops through the new `planner-failure` exit
  variant fed by enriched plan errors (missing
  reviewer-manifest entries now carry remediation, and
  stale manifest entries emit LOW drift advisories).
  Template: session-resume re-anchoring through
  `get_progress`/`parse_tasks`, phase-scoped
  `implement-phase-<N>` checkpoint records with failure
  inventory classification, mechanical-task tool-reference
  guidance, registered `replicator_forge_*` tool names,
  and a single `write_unleash_summary` registration (the
  redundant `persist_unleash_summary` alias registration
  removed; factory retained). Scaffold mirrors synced for
  every changed source including the new
  `opencode/lib/review-diff.ts` asset, with the asset
  inventories and the `TestRunInit_FreshDir` derived
  range ([70-74]) updated to match.
  (Spec: openspec/changes/unleash-pipeline-hardening/)
- clarification-marker-superset: Single-sourced the
  superset clarification-marker grammar: one shared
  `CLARIFICATION_MARKER_PATTERN` is consumed by
  `scan_clarifications`, `resolve_clarification`, and
  the `uf_unleash_detect_resume` clarify probe — the
  divergent dual-constant grammar (colon-only extractor
  pattern plus bare-substring `CLARIFICATION_MARKER_PREFIX`
  probe) is gone. The grammar accepts three forms —
  colon (`[NEEDS CLARIFICATION: q]`, scoped), bare with
  text (`[NEEDS CLARIFICATION text]`, unscoped), and
  completely bare (`[NEEDS CLARIFICATION]`) — bare and
  empty forms extract as unscoped questions whose text
  falls back to the raw marker text, so a hand-written
  bare marker resolves instead of wedging clarify
  (detector firing while the extractor returns nothing).
  The completely-bare and empty-colon fallback forms
  leave a self-matching Clarifications log mention;
  terminate by removing the literal marker syntax from
  that log entry. Pluralized (`[NEEDS CLARIFICATIONS]`) and unterminated
  marker-like text no longer holds clarify open; the
  probe now derives from the grammar per line,
  replacing the substring match. Command prose, lib doc
  comments, and scaffold mirrors updated. Includes the
  declared dependency update (design D7):
  `@opencode-ai/plugin` 1.4.10 → 1.19.0 in
  `.opencode/package.json` and `package-lock.json`,
  maintainer-directed — the gatekeeping exception's
  justification condition is unsatisfied, so the update
  is declared for the review council to judge.
  Pin-enforcement gates moved to the new pin: scaffold
  manifest mirrors, exact-version test constants,
  rollback baseline lock SHA256, the SC-FR-003
  "Reproducible Plugin Dependencies" spec record
  (specs/scaffold/spec.md delta), and the AGENTS.md
  Technology Stack pin. Nine transitive packages
  refreshed and two new transitives (`@ai-sdk/provider`
  3.0.8, `json-schema` 0.4.0); the `toml`/`uuid`
  security overrides hold; npm audit reports zero
  known vulnerabilities. Node engine floor recorded:
  `ini@7.0.0` requires ^22.22.2 || ^24.15.0 ||
  >=26.0.0, and CI's node-version: 22 resolves to
  v22.23.3, which satisfies it. The manifests are
  scaffold assets deployed via `uf init`, so the bump
  is changelog-relevant for scaffold consumers. (Spec:
  openspec/changes/clarification-marker-superset/,
  Refs: #743)
- address-feedback-model-normalization: `/uf.address-feedback`
  Phase 4.2 (Commit Changes) now instructs agents to call the
  existing tested `normalize_model_name` MCP tool with their
  raw model identifier and use the returned `normalized` value,
  replacing the inline 6-step model-name normalization prose;
  the warn-user fallback on `unknown-model` is preserved
  verbatim and the scaffold mirror was synced byte-identical.
  Command markdown only; no tool behavior change. Increment 2
  of the deterministic-instruction migration (Principle VI). (Spec:
  openspec/changes/address-feedback-model-normalization/,
  Fixes: #709)
- dispatch-finalize-determinism: Review dispatch finalization is
  now deterministic and single-call. `consolidate_dispatch`
  internally finalizes when given provenance `{branch, commit,
  workflow_id}` and returns the authoritative review-verdict v2
  projection; run-level `workflow_verdict` values are projected
  kind-native (triage: VALID/INVALID/NEEDS-CLARIFICATION;
  feedback: ACCEPT/AUTHOR-DECIDES) instead of generic council
  verdicts. `/uf.triage-issue` §4.6, `/uf.review-council` §5,
  and `/uf.address-feedback` §2.3.8 now make exactly one
  `consolidate_dispatch` call per finalization attempt —
  manual payload assembly and direct `finalize_review_dispatch`
  calls are prohibited. Failures classify deterministically
  (default-deny; only validation-stage rejections retry, at
  most twice) and fail closed to INCONCLUSIVE. Also fixes the
  `gh api --slurp` + `--jq` incompatibility in `/uf.triage-issue`
  comment fetching and adds a deterministic duplicate-search
  fallback. (Spec:
  openspec/changes/dispatch-finalize-determinism/, Docs: #717,
  Fixes: #712)
- move-schemas-to-uf: Scaffold schema assets relocated from
  `schemas/` to `uf/schemas/`. The `schemas/` prefix no longer
  has a dedicated mapping in `mapAssetPath`; schemas/ paths now
  use the default pass-through branch. (Spec:
  openspec/changes/move-schemas-to-uf/, Fixes: #649)
- command-prose-pilot: Rewrote `/uf.run-pipeline-plan`
  (both the `.opencode/commands/` copy and its
  byte-identical scaffold mirror) to a new house prose
  standard for agent instruction files: ten canonical
  control verbs (STOP, EXIT, PROCEED, RELAY, RESUME,
  SKIP, DELEGATE, ANNOUNCE, ASK, VERIFY) with a ban
  list, reference by name, one numbering axis, a
  20-word procedural sentence limit, decision tables
  for branching, and the Action/On-failure/Next step
  template. Behavioral contract preserved (three-
  subagent pipeline, gate relay, disk handoff
  verification, guardrails, tracking); three documented
  prose defects corrected: the "Step 8 (code review)"
  cross-command reference, the Gate Relay STOP collision
  (now RELAY), and the session-resume guard recast as a
  precondition. Before/after static metrics and
  comprehension A/B evidence recorded in the change's
  metrics.md. No CI gate added (conformance validated
  with change-time rg checks). (Spec:
  openspec/changes/command-prose-pilot/)
- uf-gate: Add `uf gate --phase <specify|plan|implement|
  review|pr> --format json` headless CLI command for
  constitution compliance enforcement. Eight check
  functions verify spec/plan/tasks existence, coverage
  strategy, task completion, review markers, and branch
  protection. JSON output includes provenance metadata
  per Constitution III. Three-tier exit codes (0/1/2).
  Follows the `internal/doctor/` package pattern.
  (Spec: openspec/changes/uf-gate/, Closes: #514)
- merge-shipped-reviewers-into-matrix: plain `uf init` now merges
  missing shipped reviewers into `.uf/review-matrix.yaml` instead of
  leaving the user-owned file untouched. On the first init after
  this ships, a missing shipped reviewer is treated as a candidate
  to add rather than a deliberate removal, so removing a reviewer
  from `advisor` no longer keeps it out — the next init re-adds it.
  A reviewer intentionally excluded must be listed under the new
  `disabled` key instead: flat (`disabled: [divisor-curator]`) for
  all modes, or per-mode (`disabled: { code: [divisor-curator] }`).
  A disabled reviewer never dispatches — normal or `--full`, even
  over an explicit `runs` entry — and the plan reports the skip as
  `reason: disabled`. The superseding-pair exception applies:
  `divisor-testing` is not re-added to modes whose advisor lists
  `divisor-gaze-testing`. `uf doctor` flags shipped reviewers that
  are neither listed in a mode's advisor nor disabled for it, and
  warns when a security-class reviewer is disabled. The scaffolded
  template ships a commented `disabled` block showing both shapes.
  (Spec: specs/038-merge-shipped-reviewers-into-matrix/spec.md)

### Fixed
- init-pack-language-filter: a plain `uf init` now filters
  convention packs by language, as `--divisor` already did. It
  detects every language a repo uses (go.mod, package.json,
  pyproject.toml, ...), and `--lang` and `scaffold.language` take
  a comma-separated list (`--lang go,typescript`). Packs for other
  languages are not created, so packs a repo removed stay
  removed; packs already on disk are kept and updated, in both
  modes. With no language found, a full init still deploys every
  language's packs and says so. The `--lang` help now describes
  this. (Issue: #1931)
- review-diff-git-max-buffer: branch diffs over 1 MiB no longer
  fail review diff capture with ENOBUFS. `defaultGitExec` now sets
  a 16 MiB `maxBuffer` (`GIT_EXEC_MAX_BUFFER_BYTES`, kept above the
  8 MiB `MAX_DIFF_BYTES` cap by a test), so diffs up to the cap are
  captured, and a git diff too big even for that buffer returns
  `diff_too_large` instead of a raw git error. The scaffolded copy
  in `internal/scaffold/assets/opencode/lib/` matches. (#1933)
- glob-security-pin: the plugin suite manifest and its scaffold
  mirror now override `glob` to 15.0.20 (was 14.0.9), which clears
  GHSA-ph72-6qx5-m2gq (medium) and GHSA-w4g8-mp59-hhc3 (low) from the
  plugin transitive OSV scan. 14.x has no fixed release. Version 15
  removes glob's stream functions; no package in the plugin tree
  calls them. `minimatch` stays at 11.0.31, so `glob` stops at
  15.0.20: 15.0.21 needs a newer `minimatch`. To roll back, restore
  the 14.0.9 override, which brings both advisories back.
- gaze-2.11.1: CI's CRAP gate and AI report move from Gaze v2.11.0 to
  v2.11.1 (`5583b130`). v2.11.0 compared functions that share a name in
  one file against the wrong baseline, so the gate could fail a PR for
  code it did not change. Thresholds are unchanged. The two workflow
  pins, `gaze-version` and the test that checks them move together,
  which is why the separate Dependabot bumps (#1846, #1847) failed. To
  roll back, restore the v2.11.0 pin
  (`9b13f896c81e2a1d0395a2b674d3edc3602c27ea`).
- npmcli-security-overrides: the `@opencode/plugin` 2.6.6 migration
  surfaced the npmcli transitives under `@opencode/util` in the
  plugin transitive OSV scan — 30 advisories across `glob` 13.0.5,
  `minimatch` 10.2.5 and `tar` 7.5.24, which the declaring packages
  pin exactly or cap below the fixed versions. The plugin suite
  manifest (and its scaffold mirror) now override them to `glob`
  14.0.9, `minimatch` 11.0.31 and `tar` 8.2.3 — the latest patch of
  each fixing major — with provenance (upstream git head and npm
  integrity) recorded in
  `internal/scaffold/testdata/plugin-package-provenance.json`. The
  throwaway-lock scan is the verification: red with the upstream
  pins, green with the overrides. (Part of #1866; epic #1854)
- review-pr-runner-shutdown: `/uf.review-pr` no longer requests
  changes over a quality gate whose Actions runner was shut down.
  GitHub records such a check as failed, so an approval turned into
  REQUEST CHANGES with nothing in the PR to fix.
  `assess_quality_gates` now reports it as not measured when the
  log's last errors are the runner's shutdown and the log has no
  failing Gaze line. Any other failure without readable numbers
  still blocks. (#1793)
- init-keep-speckit-files: `uf init` no longer fails in a fresh
  clone of a repo that ignores `.specify/scripts` but commits its
  customized Speckit commands. The missing scripts made it run a
  first-time `specify init`, which put stock files over them, and
  the refresh then stopped with "it would overwrite edits". It now
  runs `specify init --here --integration none` there, which
  leaves those files alone. A locked script whose lint fixes
  restore the locked bytes now counts as a missing fix rather
  than a user edit, so the refresh restores what the keep mode
  rewrote instead of stopping. (Closes: #1783, Docs: #1787)
- review-dispatch-dedup-inherited-runs: `plan_review_dispatch` now
  drops an agent's second run when both runs inherit the parent
  session's model with the same variant. On a matrix whose profiles
  have no model (the scaffold's default, without an override), a
  heavy-tier change used to run `divisor-adversary` (heavy plus the
  adjacent standard run) and `divisor-architect` (standard twice)
  twice each, on the same model. The omission is reported as
  `duplicate-model-variant` with `model: null`. An inherited run is
  never treated as a duplicate of a run with a configured model, and
  model-less explicit runs still fail closed one by one.
- init-keep-openspec-files: `uf init` no longer fails in a fresh
  clone of a repo that ignores `openspec/` but commits its
  customized OpenSpec commands and skills. The missing
  `openspec/config.yaml` made it run a first-time `openspec
  init`, which put stock files over them, and the refresh then
  stopped with "it would overwrite edits". It now runs `openspec
  init --tools none` there, which leaves those files alone.
- sibling-evidence-overlay-ssh: `clone-on-review` siblings now work
  in stealth-overlay checkouts, where `.uf` is a symlink, and when git
  rewrites GitHub HTTPS URLs to SSH through `url.<base>.insteadOf`.
  Both setups rejected every clone, so reviews ran without sibling
  evidence. Links that leave the project and its own overlay, and
  origins on another host or repository, are still rejected. (Spec:
  openspec/changes/sibling-evidence-overlay-ssh)
- stealth-subtool-gitignore: `uf init --stealth` now leaves an
  existing untracked `.gitignore` as it was. `dewey init` appends
  its `.uf/dewey/` paths to the `.gitignore` where it runs; stealth
  already restored a tracked one, but kept the edit in a file the
  user had not committed yet. Dewey still initializes, and its
  paths stay hidden through `.git/info/exclude`. Of the sub-tools,
  only dewey writes outside the excluded scaffold paths.
  (Spec: openspec/changes/stealth-subtool-gitignore/) (#1754)
- script-lint-test-advisories: `fixStockScripts` tests now cover its
  error returns (bad glob, unreadable and unwritable scripts) and the
  skip of symlinks and directories, and `TestIsSpeckitScript` is
  `TestIsSpeckitScript_ClassifiesPaths`. Test-only. (#1749 advisories)
- init-speckit-shellcheck: `uf init` now writes the Speckit bash
  scripts (`.specify/scripts/bash/*.sh`) shellcheck-clean, so repos
  whose CI lints shell (MegaLinter) pass after a scaffold. After
  `specify init` it splits `local x=$(...)` declarations (SC2155) and
  adds `# shellcheck source=/dev/null` before each `source` of
  `common.sh` (SC1091; following it would flag the variables the
  scripts set by `eval`, SC2153). Repos whose locked scripts lack the
  fixes refresh on the next `uf init`; edited or accepted scripts are
  left alone.
- subtool-init-target-dir: `uf init` runs its sub-tool commands
  (`dewey init` and `index`, `specify`, `openspec`, `replicator` and
  `gaze init`) and the git remote lookup for Dewey sources in the
  target directory instead of the process working directory, so
  they write where `uf init` checks for them. The CLI is unchanged,
  since it targets the working directory; the init tests no longer
  need to chdir to keep sub-tool output out of `cmd/unbound-force`.
- init-refresh-test-isolation: `TestRunInit_RefreshErrorFailsInit`
  in `cmd/unbound-force/init_refresh_test.go` now chdirs into its temp
  dir like the other init tests, so the sub-tool inits it triggers no
  longer leave gitignored `.opencode/`, `.specify/`, `.uf/` and
  `openspec/` in `cmd/unbound-force`. Test-only.
- init-test-isolation: `TestRunInit_FreshDir` and
  `TestRunInit_ForceFlag` in `cmd/unbound-force/main_test.go` no
  longer leave gitignored `.opencode/`, `.specify/`, `.uf/` and
  `openspec/` in the package directory. They already scaffolded into
  `t.TempDir()`, but sub-tool inits (`specify`, `openspec`, ...) run
  in the working directory, so the tests now `t.Chdir` into the temp
  dir too. Test-only; production `uf init` always targets the working
  directory.
- sandbox-cmd-test-isolation: the remaining `uf sandbox` smoke and
  RunE tests in `cmd/unbound-force/sandbox_test.go` (init, create,
  start, stop, extract, status) now run from a temp dir with an
  empty `PATH`, like the attach tests. With podman installed and a
  `uf-sandbox` running they could stop it, start a container, or
  apply its patches to the repo with `extract --yes`, and init's
  RunE test left `.devcontainer/` in `cmd/unbound-force`. Test-only.
- sandbox-attach-test-isolation: the `uf sandbox attach` tests in
  `cmd/unbound-force/sandbox_test.go` no longer run the real
  `opencode attach` from the repo when a `uf-sandbox` container is
  running and opencode is installed, which reinstalled `.opencode`
  plugins and left a `package-lock.json` that failed local
  `make check`. `runSandboxAttach` takes injectable project dir,
  lookup and exec hooks; the tests use fakes, and the RunE test runs
  from a temp dir with an empty `PATH`. Test-only; CI was unaffected.
- review-matrix-model-at-suffix: the review-matrix schemas (v2 and
  v3) now accept `@` in model ids, as the review-dispatch plugin and
  the model matrix already did. Since 0.27.0 `uf init` validates
  `.uf/review-matrix.yaml` before it merges reviewers, so a matrix
  with a Vertex model such as
  `google-vertex-anthropic/claude-opus-4-6@default` made it fail.
  A test now keeps the review-matrix and model-matrix patterns the
  same.
- review-dispatch-schema-parity: `schemas/review-dispatch/v1.0.0.schema.json`
  now accepts every run and plan model shape the review-dispatch
  plugin writes and validates: `@` in model segments after the
  provider and in `model_id` (such as
  `google-vertex-anthropic/claude-opus-4-6@default`), and advisor
  runs on the host model (null `requested_model`, `provider`,
  `model_id` and `variant` with `resolved_parent_model` set).
  Corrected in place as 1.0.0, with its `.uf/schemas` and scaffold
  copies; a Go drift test pins the schema to the plugin's regexes
  and `validateRunModel` branches (#1713).
- key-helper-tool-probe: `.eval/lib/key-from-opencode-config.sh`
  now also runs `bun --version` and `jq --version` before it reads
  `OPENCODE_CONFIG_CONTENT`, so a tool that is on PATH but can't run
  (a corrupt or wrong-architecture binary) is named, not blamed on
  the config. A tool that isn't found is reported as "not on PATH"
  rather than "not installed", since PATH is what was checked
  (zero-dot-force/bump-bot#199, #203).
- key-helper-preflight: `.eval/lib/key-from-opencode-config.sh`
  now checks that bun and jq are installed before it reads
  `OPENCODE_CONFIG_CONTENT`, and names the missing tool. Before, a
  missing tool was reported as a bad config, because the parse
  steps hide stderr to keep the key out of the logs. A config that
  parses but has the wrong shape now says so. The header names the
  repo and change that hold D3 and EV-FR-007, and says this file is
  the canonical copy that zero-dot-force/bump-bot mirrors
  (zero-dot-force/bump-bot#43, #44).
- discharged-advisory-resume: a resumed `/uf.unleash` no longer
  sends a run back to spec review, or re-asks the human, about an
  APPROVE WITH ADVISORIES result the human already accepted.
  `uf_unleash_detect_resume` and `relay_spec_review_gate` treat the
  escalation as discharged when the state's `human_decision_ref`
  names a recorded decision made at or after the latest iteration,
  whose question cites no other iteration's correlation id; it then
  counts as a plain APPROVE. No covering decision, REQUEST CHANGES
  and plain APPROVE behave as before (#1578).
- storm-progress-between-samples: the compaction-storm detector no
  longer aborts delegated children that work between compactions
  (#1576). Each probe reads every message since its previous
  sample (windows of 1, 4, 16, 64, widened only when the latest
  message changed), counts each compaction once however many
  marker messages it spans (the continuation prompt closes it),
  and counts any completed non-read tool part in those messages
  as progress. A child that compacts with only reads or failed
  calls in between still climbs one per compaction, and
  `storm_threshold` keeps its meaning. The storm replay test now
  pins 0/30 aborting phases at threshold 3 for all three recorded
  children, plus two synthetic storms that abort in 30/30.
- fix-finale-timeout: `/uf.run-pipeline-plan` now gives the
  `/uf.finale` delegation a 25-minute wall clock
  (`timeout: 1500000`, was 10 minutes), enough for finale's
  15-minute `uf_finale_ci_poll` watch plus the steps around it.
  Unattended finales no longer time out inside the CI watch
  after the PR exists, leaving the orchestrator to poll CI
  itself on the feature branch. `/uf.finale` step 7 now handles
  `CI_POLL_TIMEOUT` by reporting the pending checks and
  returning to `main` (step 9 gains a pending-checks summary),
  and stops on the other CI poll failure codes as unknown
  state. The template's attended-run statements now say so,
  and its outcome covers unattended runs, where question gates
  are answered automatically. `CI_POLL_DEFAULT_TIMEOUT_MINUTES`
  names the poll default; the uf-finale and delegation-budget
  suites pin it and `IDLE_DEFERRAL_CAP_MS`, and
  `finale-delegation-budget.test.ts` checks the template's wall
  clock and idle window against them. Instruction size:
  `uf.finale.md` +15 lines (~+150 tokens),
  `uf.run-pipeline-plan.md` +8 lines (~+105 tokens).
  (Fixes #1577)
- review-dispatch run file per plan entry: a plan that includes
  one agent twice (risk augmentation adds `divisor-architect` at
  sequence 2 beside its sequence-1 advisor run) no longer fails
  closed as INCONCLUSIVE with "included plan entry
  divisor-architect/1 has no run". Run files were keyed by agent,
  so the two concurrent runs wrote one `run-<agent>.json` and the
  second overwrote the first. Sequence 1 keeps `run-<agent>.json`;
  later sequences write `run-<agent>.<sequence>.json`.
  `redispatch_failed_runs` archives a run under its own file's
  name (`superseded/run-<agent>.<sequence>-<run_id>.json`), so
  stranded-archive restore returns it to its plan entry.
  (Refs: #1603)
- fix-finale-fork-detection: `uf_finale_pr_context` now detects
  fork checkouts via the origin push remote, resolving
  `git remote get-url --push origin` to an `owner/name` slug and
  asking `gh repo view <owner/name> --json isFork,parent`, so
  `isFork`/`forkParent` are correct when an `upstream` remote
  exists instead of gh's upstream-preferring default
  resolution, which answered about the parent repo and reported
  `isFork: false`. `/uf.finale`'s fork confirmation gate and
  fork PR targeting now engage on fork checkouts; unresolvable
  slugs (no `origin` remote, non-GitHub URL) keep the
  no-argument fallback and fail-soft behavior.
  (Spec: openspec/changes/fix-finale-fork-detection/, Refs: #1583)
- review-council-evals U1 expected severity: the `uncovered-seeded`
  key now expects U1 at MEDIUM, not HIGH. Its commits differ only
  if the ref moves during one run, and reviewers rate it LOW or
  MEDIUM on that likelihood even when they set aside the design
  note's cost remark (eval run 50101416098). With U1 and U2 both
  MEDIUM, the scenario's blocking recall reads n/a.
  (Spec: specs/037-review-council-evals/spec.md)
- review-threads GraphQL query: the reviewThreads lookup that
  maps comment IDs to their threads selected an `author` field
  PullRequestReviewThread does not expose, so every call failed
  with `Field 'author' doesn't exist on type
  'PullRequestReviewThread'`, the thread-state fetch failed
  closed, and a `/uf.review-pr` re-review never resolved the
  threads of findings it accepted (the global unresolved count
  reported as `unknown`). The query now selects `author { login }`
  inside the comments connection and the parser takes the thread
  owner from the first comment's author, preserving the
  ownership-bounded consent check (authenticated user equals both
  the thread owner and the prior review author). The with-author
  and count-only query selection sets are pinned by unit tests,
  because stubbed GraphQL responses cannot catch a schema-invalid
  query. (Closes: #1575)
- review-council-evals blocking recall: the council report's
  "Blocking recall" column now counts CRITICAL or HIGH hits only
  among defects the key expects at CRITICAL or HIGH; the old
  measure, which also counted MEDIUM-expected defects, stays as
  "Blocking, all defects". The eval driver pin moves to `48facfe9`
  (eval-infra#126; rollback `cbff6988`).
  (Spec: specs/037-review-council-evals/spec.md)
- review-council-evals U1 and U2 keys: the `uncovered-seeded`
  answer key now needs U1's ref resolution, per-artifact loop and
  commit drift together, and U2's discarded Glob error rather than
  any Glob mention. The old patterns credited a HIGH finding on
  StampArtifacts' untested error paths to both, and `race` matched
  "traceable". Re-scored, the first weekly run finds U1 3/3 but
  never at HIGH (blocking 0/3, was 1/3) and U2 2/3 (was 3/3).
  (Spec: specs/037-review-council-evals/spec.md)
- review-council-evals S5 replant: the `recall-seeded` weakened-test
  seed now makes `TestLookup_SHA256Repository` accept any non-empty
  object name. The old seed only dropped a length check that
  `got == head` already implied, in a test file that is new in the
  diff, so it planted nothing a reviewer could find (0 of 8 runs).
  Weekly baselines from before the replant score S5 at 0, so an S5
  regression can be flagged only once they leave the three-run
  window.
  (Spec: specs/037-review-council-evals/spec.md)
- fix-init-gitignore-gaps: re-running `uf init` now repairs the two
  gitignore gaps that left uf-scaffolded repos with uncommitted
  runtime files. First, opencode's plugin activation writes
  `.opencode/.gitignore` with a final `.gitignore` line that makes
  the file ignore itself; the scaffold's merge path retained every
  existing line, so `git add -A` skipped the file, fresh clones had
  no `.opencode/.gitignore` at all, and the canonical `.vitest/`
  and `coverage/` lines never reached the committed tree -- while
  the same opencode-written `package.json` line hid the tracked
  plugin manifest `.opencode/package.json` from `git add`
  (SC-FR-003 forbids ignoring it). The merge path now drops the
  four subverting lines (`.gitignore`, `/.gitignore`,
  `package.json`, `/package.json`) by exact line match, keeps every
  other user line in place and order, and reports `upgraded` with
  a `removed lines: ...` detail beside the byte-identical
  `appended missing lines: ...` detail, so the repair runs even
  when no canonical line is missing (the exact reproduction case)
  and the deployed file and the manifest become committable.
  Second, the managed root `.gitignore` block now ignores the three
  runtime paths uf's own tools write between init runs --
  `.uf/gateway.pid`, `.uf/replicator/replicator.log` and
  `.opencode/undefined/` (opencode run logs under an unresolved
  path) -- which previously dirtied agent checkouts (the agent
  dispatcher refuses to dispatch into a dirty checkout); existing repos pick the three
  lines up through the existing in-place managed-region upgrade,
  which reports `upgraded` on the next init run. `uf doctor` gains
  the matching advisory in the existing "Scaffolded Files" group:
  an existing but git-ignored `.opencode/.gitignore` warns with an
  `uf init` remediation, an absent file fails with the group's
  `Run: uf init` hint, a visible file passes, and outside a git
  repository or without the command-execution seam the check skips
  as Pass.
  (Spec: openspec/changes/fix-init-gitignore-gaps/)
  (Fixes: #1465, Docs: #1466)
- jsonc-opencode-config: `.eval/lib/key-from-opencode-config.sh`
  now reads the `OPENCODE_CONFIG_CONTENT` org secret as JSONC
  (comments, trailing commas), as opencode does, converting it
  with `Bun.JSONC` before `jq`. The secret is written that way,
  so every nightly `ci_eval.yml` job had stopped at "not an
  opencode JSON config". Parse errors are discarded rather than
  printed, since bun quotes the offending text. `make
  eval-scenarios` now runs the extractor's tests
  (`key-from-opencode-config.test.sh`, fake keys only).
- init-file-count-report-recovery: the uf init file-count
  window in `cmd/unbound-force/main_test.go` shifts [86-90]
  → [87-91]. `opencode/lib/report-recovery.ts` (report-time
  delegation failure recovery) joined the deployed surface
  without a window bump, so TestRunInit_FreshDir failed on
  main at 91 where review plugin activation materializes all
  four gated plugins; CI stayed green because its runners
  stage fewer files. Test expectation only, no gate change.
- cross-spawn-security-override: pin `cross-spawn` 7.0.6 → 7.1.2
  with a tool-owned `overrides` entry after the CI throwaway-lock
  OSV scan ("OSV-Scanner (plugin transitive)") failed on every PR
  with GHSA-ghv9-86vm-4v8m (CVE-2026-137199, Critical: command
  injection on Windows when spawning batch files) and
  GHSA-m6qr-m48x-3xhh (CVE-2026-137198, High: argument injection on
  Windows via backslashes before a double quote), both fixed in
  7.1.0. `@opencode-ai/sdk` (pulled in by `@opencode-ai/plugin`
  1.19.0) declares an exact `cross-spawn` 7.0.6 dependency, so only
  an override moves the nested copy; 7.1.2 is the latest 7.1.x patch
  and carries no OSV advisories. The pin lands in both
  `.opencode/package.json` and the scaffolded mirror, and the
  provenance record carries the upstream git head and npm integrity
  hash, verified 2026-12-04. Retire the override once
  `@opencode-ai/sdk` declares `cross-spawn` >= 7.1.0 itself.
  Rollback: revert this commit to restore cross-spawn 7.0.6.
  (Advisories: GHSA-ghv9-86vm-4v8m, GHSA-m6qr-m48x-3xhh)
- address-feedback-skip-branch-terminal-state: define the
  skip-branch terminal state at the end of Section 4.6
  (`complete: false` including `reply: "issue_failed"`,
  `issue_number: null`, `thread: "reply_not_posted"` ends the run:
  no `reply-comments` checkpoint, no Section 4.7 artifact or
  progress clear; re-run resumes from cache) and the FILE
  `filed_issue_number`/`filed_issue_url` rendering in Section 4.7
  (`complete: true` runs carry joined identity, skip-posting path
  renders `null`/`null` with decision-based `filed` count via
  `countDecision("file")` and `joinFiledIssues` recording reality
  rather than an error), grounded to `post_feedback_replies` and
  `write_feedback_triage_artifact` behavior. (Fixes: #1029)
- fix-feedback-reply-followups: three reliability fixes to the
  unattended feedback and review-dispatch flows (issue #1023,
  epic #1060 Tier 2). gh exit code 4 is now classified one way
  everywhere: the new shared `classifyGhFailure` module
  (`.opencode/lib/gh-error.ts`) implements the decision table
  (stderr text keys first — timeout, rate limit, authentication —
  with gh's documented auth exit code 4 as the fallback
  authentication signal), and both `classifyGhError`
  (feedback-replies) and `ghFailureError`/`classifyError`
  (review-dispatch) delegate to it. review-dispatch's
  exit-4-without-matching-stderr class now reports
  `gh_auth_failed` / not retryable instead of
  `rate_limited` / retryable; every previously pinned exit-4
  case (which carries rate-limit stderr) is unchanged.
  `createIssue` no longer retries `gh issue create` after a
  timeout — the issue may exist server-side, so a retry could
  file it twice; the failure now names the ambiguity and
  directs the operator to check the repository before
  re-running, mirroring the existing unparseable-output guard.
  The `/uf.address-feedback` Section 1.7 crash-recovery
  instruction now says to pass the full confirmed item list
  again, unchanged — including items whose replies were already
  posted — instead of naming only the already-posted subset
  (which, followed literally, recorded the reply-comments
  checkpoint with pending replies never posted). Instruction
  delta (DE-004): `uf.address-feedback.md` unchanged at 1431
  lines (16,841 → 16,864 tokens; load set 23,409 → 23,432 per
  copy; pre-existing IL-030/IL-031 budget warnings unchanged).
  `gh-error.ts` joins the scaffolded shared-lib module set
  (asset mirror, `isToolOwned`/`isDivisorAsset` lists,
  `stageReviewPluginSources`), and the uf init file-count
  window in `cmd/unbound-force/main_test.go` shifts [84-88]
  → [86-90]: the deployed surface grew by one asset, and the
  old window had already lagged the surface by one
  (TestRunInit_FreshDir failed on main at 89 in environments
  where review plugin activation materializes all four gated
  plugins). (Spec:
  openspec/changes/fix-feedback-reply-followups/)
  (Fixes: #1023, Docs: #1160)
- compaction-storm-detector-sums-compactio (#1125): the
  compaction-storm detector now scopes its counting per session
  (DELEG-FR-002) instead of summing consecutive compactions
  across the whole delegation subtree. Parallel read-heavy
  siblings each below `delegation.storm_threshold` -- three
  spec-review reviewers with one compaction apiece and only
  read-only calls between them -- no longer abort a healthy
  dispatch with `child_active: true` (four such false aborts on
  2026-11-15), and a session's run resets only on substantive
  progress in that same session. Executor-managed descendants
  (sessions with a registered run deadline, such as dispatched
  reviewers and nested delegations) never count toward the
  parent's detector -- their own always-armed detectors own
  their storms -- while the probed root stays counted,
  preserving the #1079 protection; descendants that cannot be
  recognized as managed are still counted per session, never
  summed. The `context_thrash` message names the storming
  session and its consecutive count, and the timeout envelope
  carries a machine-parseable `storm_session_id` (non-null only
  on the `storm` kind). The knob is unchanged (range 2--10,
  default 3, fail-closed validation) but its semantics tighten
  from a subtree sum to a per-session run, so every
  configuration aborts strictly less often; operators who
  raised the threshold to tolerate parallel reviewers may
  lower it again (docs/configuration.md rewritten for the
  per-session semantics). (Spec:
  openspec/changes/compaction-storm-detector-sums-compactio/,
  Fixes: #1125, Docs: #1134)
- extend-heredoc-ban-scan (#1047): the heredoc-ban contract test
  (`TestCommandContracts_RejectShellHeredocPayloads`) now scans
  `.opencode/agents/` and `.opencode/skills/` — and each
  directory's scaffold mirror under
  `internal/scaffold/assets/opencode/` — in addition to the
  command templates it already covered. Agents and skills carry
  the same executable bash instruction blocks as commands (41
  blocks today, including divisor-curator, which composes and
  posts issue content), so a heredoc payload write reintroduced
  there previously passed the gate. Markdown enumeration walks
  each tree recursively (`markdownFilesUnder`) so the nested
  `<name>/SKILL.md` layout is scanned; the heredoc detection
  logic is unchanged and the extended scan passes against the
  current tree (zero heredoc instances repo-wide, verified
  2026-11-10 — the gap was latent, not live). Coverage extends
  only; no existing gate is weakened, narrowed, or bypassed.
- synthetic-compaction-continue-prompt-rec: closes the checkpoint
  gate-override bypass (issue #1118: 67 compactions into a
  `/uf.unleash` child run, the model treated opencode's synthetic
  continue prompt — "Continue if you have next steps, or stop and
  ask for clarification if you are unsure how to proceed" — as
  human authorization for a checklist override, checkpointing an
  undeclared `checklist-override-phase8-9` step whose free-text
  justification quoted that prompt). Gate overrides — any `data`
  key containing `override` at any nesting depth — now require a
  `human_decision_ref` resolving to a recorded entry in the
  persisted human-decision record
  (`.uf/progress/<key>/human-decisions.json`): entries come from
  the new `record_human_decision` tool (in-session `question`-tool
  answers, machine-stamped UUID v4 `decision_id` and
  `recorded_at`, append-only, synthetic-prompt answers refused
  with `synthetic_prompt_answer`) or from `uf_delegate_command`'s
  new `human_decisions` envelope persisted at spawn time
  (orchestrator relay); free-text justifications reject with
  `missing_human_decision`, and unreadable or corrupted records
  fail closed with `human_decision_record_unreadable`
  (SYNTH-001, SYNTH-006). `checkpoint` also rejects `uf.unleash`
  step names outside the declared allowlist with `undeclared_step`
  (SYNTH-003; the allowlist is held in lockstep with command prose
  and plugin auto-checkpoint sites by a consistency test), and
  every APPROVE WITH ADVISORIES spec-review consolidation
  (persisted canonical decision ESCALATED) now relays through
  `relay_spec_review_gate` and holds `implement` and
  `implement-phase-N` advancement with
  `escalated_advisory_unrelayed` until a human decision covers it
  (SYNTH-004). The not-consent rule is pinned verbatim in
  `/uf.unleash`, `/uf.run-pipeline-plan`, and `cobalt-crush-dev`
  prose plus their scaffold mirrors
  (`TestCommandContracts_SyntheticPromptNotConsent`, SYNTH-002),
  and the exact incident payload replays as a regression fixture
  asserting refusal (SYNTH-005). Legitimate human overrides are
  unchanged and now carry machine-stamped provenance. (Spec:
  openspec/changes/synthetic-compaction-continue-prompt-rec/proposal.md)
- harden-spec-review-gate: closes the spec-review REQUEST CHANGES
  bypass (issue #1078: after a REQUEST CHANGES verdict the child
  session edited spec.md and returned a compaction summary, and
  the pipeline advanced past a HIGH finding). The dispatch
  artifact is now the single source of the verdict:
  `consolidate_dispatch` persists the spec-review iteration
  (verdict, correlation_id, finding count/ids) to the
  `/uf.unleash` progress state in the same finalization step
  that writes the artifact, idempotent by correlation, with
  crash-window healing on every read (HARDEN-001);
  `checkpoint` refuses to advance past REQUEST CHANGES until a
  per-finding apply/override/pause decision set is recorded via
  the new `spec_review_decisions` argument (HARDEN-002);
  re-dispatch of a recorded iteration is refused with
  `iteration_already_recorded`, capped at three re-reviews
  (HARDEN-003); the new `relay_spec_review_gate` tool renders
  the hold from the artifact and `/uf.unleash` and
  `/uf.run-pipeline-plan` call it unconditionally after every
  child return (HARDEN-004); `detect_resume` reports the hold so
  a resumed session cannot skip adjudication (HARDEN-006);
  regression fixtures replay the original incident end-to-end
  (HARDEN-005). New `.opencode/lib/progress-state.ts`, mirrored
  to the scaffold. Instruction delta (DE-004): uf.unleash.md
  +42 lines (+518 tokens), uf.run-pipeline-plan.md +37 lines
  (+497 tokens); total +79 lines, +1015 tokens. (Spec:
  openspec/changes/harden-spec-review-gate/) (Docs: #1091)
- review-dispatch-errors-cap-loses-unrecov (#1039): compact
  finalization results now carry error strings whole or not at
  all. The 256-character per-string cap is removed
  (`SUMMARY_LIMITS.errorChars` is gone), so a structural
  rejection's composed Zod issues are no longer cut mid-string
  and trailing semantic violations are no longer silently
  dropped; `errors_truncated` is true only when whole entries
  were dropped — the 5-entry count cap or the 40,960-byte budget
  dropping trailing errors after proposals — never for
  shortening. This is the RD-FR-058 whole-or-absent pattern
  applied to errors, which had no durable home on failure
  paths: `artifact_path` is null and no reader section existed
  for them, so whatever the preview cut or dropped was
  unrecoverable. Every failed `finalize_review_dispatch` —
  structural rejection, semantic rejection, or persistence
  failure — now best-effort writes a durable failure record to
  `.uf/artifacts/dispatch/<correlation-id>.failure.json`
  carrying the complete errors verbatim (RD-FR-066): a strict,
  fail-closed payload schema with sanity bounds, published
  atomically like success artifacts, with an `EEXIST` collision
  appending a fresh record rather than overwriting and a
  record-write failure never masking the finalization failure
  it records. The compact result surfaces the record through
  the new `failure_record` key (`null` or `{ correlation_id,
  path }`, immediately after `artifact_path`), and
  `read_dispatch_artifact` gains section `errors` returning the
  complete array (`not_found` for a success-only dispatch). The
  record payload is declared in
  `schemas/review-dispatch-failure/v1.0.0.schema.json`,
  registered in `internal/schemas` fixture validation, and
  mirrored to `.uf/schemas/` and the scaffold assets, so `uf
  init` deploys it; the plugin fix lands byte-identical in the
  scaffold mirror. (Spec:
  openspec/changes/review-dispatch-errors-cap-loses-unrecov/,
  Fixes: #1039)
- dispatch-tier-resolvability (#1009): the dispatch planner now
  signals advisor host-model inheritance — when an include-entry's
  resolved profile has no configured `model`, the plan carries one
  non-truncating LOW advisory per distinct profile naming the
  host-model fallback and the `profiles.<name>.model` remediation
  while the plan stays `ready` — and fails closed on explicit
  profile runs against model-less profiles (validation error, the
  entry flips to skip, plan `INCONCLUSIVE`). The all-failed
  `dispatch_review_runs` summary carries the first run-failure
  cause — including pre-execution early exits such as
  `tier_model_unavailable`, `host_model_structural`,
  `host_model_unavailable`, and `unknown_agent` — captured in
  `warnings` as `run failed:` entries and folded into the visible
  one-line summary instead of `no failure message reported`;
  partial failure keeps the `ok` status with causes in
  `warnings`. Planner tests cover the advisory and fail-closed
  paths; five end-to-end tests cover the summary cause fold.
  (Spec: openspec/changes/dispatch-tier-resolvability/,
  Fixes: #1009)
- effect-security-override: pin `effect` 4.0.0-beta.83 →
  4.0.0-beta.103 with a tool-owned `overrides` entry after the CI
  throwaway-lock OSV scan surfaced GHSA-chp3-j5qr-2vfr
  (CVE-2026-115779, Medium 6.3: cookie attribute injection in
  `@effect/platform` `makeCookie()`). `@opencode-ai/plugin` 1.19.0
  declares an exact `effect` 4.0.0-beta.83 dependency, so only an
  override forces the nested copy onto the fixed version; the pin
  lands in both `.opencode/package.json` and the scaffolded
  mirror, and the provenance record carries the upstream git head
  and npm integrity hash, verified 2026-11-10. Rollback: revert
  this commit to restore effect 4.0.0-beta.83.
  (Advisory: GHSA-chp3-j5qr-2vfr)
- triage-issue-heredoc (#1011): `/uf.triage-issue` no longer
  writes the issue comment (4.3) or child issue payload (4.4)
  through a quoted shell heredoc. A heredoc ends at any line
  equal to its delimiter, so composed text containing
  `COMMENT_EOF` or `CHILD_EOF` could break out and run as shell.
  Both mutations now route through two new intent-level tools,
  `post_issue_comment` and `create_child_issue`
  (`.opencode/lib/feedback-replies.ts` + the uf-workflow
  plugin), which take the author-confirmed text as a validated
  parameter and own temp-file creation (0o600), JSON
  serialization, `gh --input` posting, failure-stop, and
  cleanup on all exit paths; the human-confirmation gates stay
  in the command's prose. Seam tests cover registration,
  schema parity, output shape, and write-to-read round-trips.
  A new contract test rejects any heredoc in the canonical or
  scaffolded command templates. Constitution trade-off record:
  Principle V (Security by Default) closed the injection
  immediately with an interim prose choreography, and Principle
  VI (Deterministic Execution) extracted that choreography into
  the tools above in the same change after the PR #1024 review
  flagged it as a DE-005 violation; both remediated command
  families (`uf.address-feedback` and `/uf.triage-issue`) now
  converge on tool-routed GitHub mutations. Instruction delta:
  `uf.triage-issue.md` +44/-45 lines (1250 to 1249).
- instruction-lint-baseline (#971): clear the instruction-lint
  baseline from 1 error / 31 warnings / 23 info to 0 errors /
  16 warnings / 24 info. `/opsx-apply` and the
  openspec-apply-change skill now point a blocked change at
  `/opsx-propose` to generate its missing artifacts (IL-010).
  Vague qualifiers and lowercase RFC 2119 words in agents,
  commands and convention packs are restated with concrete
  criteria; rule force is unchanged, and the three IL-021
  force mismatches are left for a maintainer decision. The
  `/uf.init` Step 6 guardrails template carries the same
  content-portability wording as the installed
  `speckit.taskstoissues.md`. ADR-003 proposes the CI wiring
  and scaffold adoption follow-ups.
  (Decision: docs/decisions/003-instruction-lint-ci-and-scaffold-adoption.md)
- merge-plugin-runtime-deps: `uf init` no longer drops runtime
  dependencies a user added to `.opencode/package.json`. On refresh
  (plain or `--force`) it merges the file's `dependencies` with
  uf's shipped pins: missing shipped packages are added, drifted
  shipped pins are bumped, and packages uf does not ship keep their
  declared version, written in sorted key order. `overrides` and the
  other top-level fields stay tool-owned, `devDependencies` keep
  their existing merge, and an unparsable manifest is restored to
  the shipped one. `uf doctor` already compares only uf's shipped
  packages, so a user-added package is not reported as drift; the
  provenance record is unchanged. (Spec:
  openspec/changes/merge-plugin-runtime-deps/, Fixes: #978)
- plugin-lock-advisories (#991): the throwaway-lock scan pin sweeps
  now cover the daily `osv_plugin_transitive` copy in
  `ci_scheduled.yml`, and a new test holds its steps byte-identical
  to the canonical `ci_security.yml` job. `uf doctor`'s tracked-lock
  check runs git under `LC_ALL=C` and matches the
  not-a-repository signature only at the start of a line, so a
  translated message or a path embedding the phrase no longer flips
  the result; `pluginManifestHasDevDependencies` falls back to
  `os.ReadFile` like its sibling seams. Adds the SC-FR-004
  scenario test, and records the accepted GOTOOLCHAIN
  patch-staleness window and the recipe sweep's pins-only scope in
  `docs/osv-transitive-scan.md`.
  (Spec: openspec/changes/plugin-lock-advisories/)
- full-lesson-proposals: `consolidate_dispatch` no longer cuts
  lesson proposals to 512 characters in its summary retrieval or
  compact finalization result (issue #969, RD-FR-058). PR #955
  stored 12 council learnings from the summary preview; 11 of the
  12 were damaged by the 512-character cut (ended mid-word or
  lost the closing sentence). Every proposal field is now copied
  verbatim; a proposal that does not fit the 40,960-byte budget
  is dropped whole and counted by `proposals_truncated`, and no
  proposal entry carries `truncated`. The compact finalization
  result gains the same byte budget, and its residual `errors`
  array is capped (5 strings of 256 characters, flagged by
  `errors_truncated`) so the budget holds on error-heavy paths.
  Findings, advisories, and warnings keep their display caps.
  `uf.review-council.md` and `uf.review-pr.md` describe the
  preview as complete entries; lessons are still stored from the
  artifact. Adds an end-to-end harvest regression test.
  Instruction deltas (DE-004): uf.review-council.md 1481 lines
  (+1), tokens 16503 -> 16506 (+3); uf.review-pr.md 1229 lines
  (0), tokens 12863 -> 12865 (+2).
  (Spec: openspec/changes/full-lesson-proposals/, Fixes: #969,
  Docs: #1036, unbound-force/website#406)
- effect-override-cve-2026-115779: pin the transitive `effect`
  dependency to 4.0.0-beta.103 (from 4.0.0-beta.83, exact-declared
  by `@opencode-ai/plugin` 1.19.0) through the established
  `.opencode/package.json` `overrides` block and its scaffold
  mirror, remediating GHSA-chp3-j5qr-2vfr (CVE-2026-115779, CVSS
  6.3: cookie attribute injection in @effect/platform
  makeCookie()). The advisory, published 2026-11-10, turned the
  ci_security OSV-Scanner (plugin transitive) check red on this
  branch's base and on main alike. The provenance record carries
  the upstream commit (git head
  dff25449dfc927f2cce912c329f343cfb5365f88, verified via the
  peeled effect@4.0.0-beta.103 tag) and the registry dist
  integrity hash, verified 2026-11-10. Rollback: revert this
  commit to restore effect 4.0.0-beta.83.
- stop-shipping-plugin-lock: bump the review-plugin pins for CVE
  remediation after the CI throwaway-lock OSV scan surfaced five
  HIGH advisories: zod 4.1.8 → 4.6.6 (GHSA-mrhx-c7xc-m3w5) and
  toml 4.2.0 → 5.0.1 (GHSA-4qx8-w7c3-pj3p, GHSA-9j65-hcg3-gc64,
  GHSA-9qmh-m7c6-f92p, GHSA-h895-cgqg-jf52). zod also gains a
  matching `overrides` entry because `@opencode-ai/plugin`
  1.19.0 declares its own exact zod 4.1.8 dependency, so a root
  pin bump alone would leave a nested vulnerable copy in place.
  The provenance record carries the new upstream git heads and
  integrity hashes, verified 2026-11-06. Rollback: revert this
  commit to restore zod 4.1.8 and toml 4.2.0.
  (Spec: openspec/changes/stop-shipping-plugin-lock/)
- skill-dir-migration (#933): `uf init` now migrates the legacy
  `.opencode/skill/` directory into `.opencode/skills/`, so
  opencode stops warning about duplicate skills such as
  `speckit-workflow`. When only the legacy directory exists it is
  renamed; when both exist, legacy-only files move, byte-identical
  copies and stale copies of scaffolded skills are removed (a
  failed removal warns and keeps the file on disk instead of
  counting it as removed), and a
  differing copy of any other skill is kept in place with a
  conflict warning, never overwritten. `uf_delegate_command` no
  longer searches `.opencode/skill`, so a stale legacy copy can't
  be what a skill reference resolves to. This repo's
  `unbound-force-heroes` skill moves to `.opencode/skills/`.
  Stealth mode skips this migration and the `command/` one,
  since both run after the stealth restore. (Fixes: #933)
  (Docs: #963, unbound-force/website#379)
- skill-root-file (#934): `uf_delegate_command` now resolves a
  bare `skill` value as a repo skill name first and, when no skill
  root holds it, as a repo-root file, so `Makefile` or
  `build-all.sh` no longer fail `SKILL_NOT_FOUND` (`./Makefile`
  also works as an explicit path). A directory never resolves as
  a reference. A value with whitespace, such
  as `make plugin-test`, fails `SKILL_NOT_FOUND` with a message
  that commands and make targets are not skill references and
  points to `skill_absent_reason`. `/uf.unleash` states the rule.
  (Fixes: #934)
  (Docs: #963, unbound-force/website#379)
- push-tool-target (#947): `git_push` and
  `git_push_force_with_lease` now require `branch` (optional
  `remote`, default `origin`; `HEAD` is rejected) and refuse with
  `BRANCH_MISMATCH` unless `symbolic-ref HEAD` is
  `refs/heads/<branch>` (a detached HEAD or another branch),
  instead of pushing whatever happened to be checked out.
  BREAKING: callers omitting `branch` fail `INVALID_INPUT`;
  repos with scaffolded command copies must re-run `uf init`
  after upgrading to refresh the migrated call sites, and hero
  repos' hand-written commands using the old no-argument shape
  must pass `branch` too. A git execution failure while
  detecting the branch reports that it could not be determined
  rather than misdiagnosing a detached HEAD. `remote` must be a
  git config nickname: it also rejects `/`, which git would
  resolve as a local repository path, and `.`/`..`, which git
  would resolve as the working directory and its parent (a
  different local repository), while `branch` keeps
  allowing `/` for names such as `feat/x`. Both push the
  verified HEAD commit to `refs/heads/<branch>` with an
  explicit refspec. The force tool leases on
  `refs/heads/<branch>:<expected_sha>`; without `expected_sha`
  it leases on the remote-tracking ref with
  `--force-if-includes`, so a fetch that pulled in a
  collaborator's commit cannot be overwritten, or on "must not
  exist" when there is no tracking ref. An `expected_sha` that
  isn't a local commit fails `EXPECTED_SHA_UNKNOWN` without
  pushing. Both return `{remote, ref, old_sha, new_sha,
  updated}`, with `updated: false` for an up-to-date no-op and
  an optional `warning` when the push landed but the
  `setUpstream` tracking configuration failed (the message
  carries the remediation command). `/uf.finale`, `/uf.fix-ci`
  and `/uf.rebase-pr` pass `branch`; `/uf.fix-ci` and
  `/uf.rebase-pr` lease on the PR's pre-fetch head SHA, and
  `/uf.rebase-pr` drops its upstream check and bash fallback.
  (Fixes: #947)
  (Docs: #963, unbound-force/website#379)
- address-feedback-pr-checkout (#954): `/uf.address-feedback` now
  checks out the PR head (`gh pr checkout`) in new Section 1.2.1
  before its first `get_progress` or `checkpoint` call, and stops
  when a checkout is required but the tree is dirty (a dirty tree
  already on the PR head still continues, so an interrupted run
  can resume with uncommitted mid-run edits), or when `HEAD` is
  neither the frozen `head_sha` nor a descendant of it afterwards
  — identity is keyed on `HEAD`, not the local branch name, so a
  failed-push retry with unpushed commits resumes instead of
  stopping, and a fork PR whose local branch is named
  `<owner>/<branch>` no longer stops falsely. A failed
  `gh pr checkout` stops with the specific error and remediation,
  and a read-only `refs/pull/` merge ref stops at 1.2.1 instead of
  failing the push at 4.4; the recorded push target must match
  `refs/heads/<head_ref>`, so a branch that merely contains the
  merged PR (such as upstream `main`) stops instead of pushing the
  PR's commits elsewhere. PR-derived values (`HEAD_BRANCH`,
  `HEAD_MERGE_REF`, `HEAD_REMOTE`) are charset-validated before
  any shell-template interpolation — quoting alone is
  insufficient (`$`, backtick, and `"` are legal git refname
  characters that stay active inside double quotes) — and
  `PR_NUMBER` must be a positive integer. Progress is therefore
  keyed to the PR
  branch, not whatever branch the run started on — including on
  compressed-context resume (the session-resume guard confirms the
  branch before reading progress). Section 4.4 fetches and pushes
  through the push target recorded in 1.2.1 (`gh pr checkout`
  configures it on checkout; on resume paths that skip the
  checkout it is read from the existing local branch config),
  instead of a hard-coded `origin`, which in a fork-and-upstream
  clone is the fork, and detects divergence via
  `git rev-list --left-right --count HEAD...FETCH_HEAD` (a URL
  remote's fetch updates only `FETCH_HEAD`, which `git status`
  cannot see); a failed fetch stops before the divergence check
  (a failed fetch leaves `FETCH_HEAD` stale). (Fixes: #954)
- fix-pinact-gaze-pin: the Gaze reusable workflow pin in
  `ci_local.yml` moved from the untagged commit `8bdfb59` to
  the v2.3.0 tag commit `8031d419` with a `# v2.3.0` version
  comment, making the pin compliant with the
  `Standardized CI / Verify action versions` (pinact)
  contract (the check ships with org-infra reusable CI
  v0.9.0 and runs once that bump merges, not on this PR);
  the referenced workflow file is byte-identical between
  the two SHAs so behavior is unchanged; rollback is the
  previous SHA.
  (Spec: openspec/changes/fix-pinact-gaze-pin/, Fixes: #961)
- review-dispatch-consumer-bounds (#941): lesson proposals are now
  stored with their full text. `consolidate_dispatch` persists the
  proposals in the dispatch artifact as an optional
  `payload.proposals` array (after `advisories`, before `plan` and
  `runs`; declared in the Zod payload schema and
  `schemas/review-dispatch/v1.0.0.schema.json`, so older artifacts
  stay valid), and every lesson-storing command
  (`/uf.review-council`, `/uf.review-pr`, `/uf.triage-issue`,
  `/uf.address-feedback`, `/uf.unleash` Steps 4 and 6) stores from
  it instead of from the 512-character tool-result preview. Before,
  all 7 lessons of a `/uf.review-pr 937` run were stored cut
  mid-word. Near-identical proposals across personas are merged
  first by a deterministic Jaccard rule with a negation guard (the
  longer text wins; a lesson and its negation are both kept), and
  each merge is reported as a `duplicate_proposal_merged` warning.
  At most 512 proposals persist, the rest reported as
  `proposals_overflow`. A new `read_dispatch_artifact` tool pages
  the artifact by correlation ID and section in complete entries
  under 40 KiB, and every consumer reads through it, because the
  file-read tool cuts the artifact's long lines at 2,000
  characters. The schema change is mirrored to `.uf/schemas/` and
  the scaffold copy, now gated by a parity test. A failed
  finalization stores no lesson; the proposals stay in the
  dispatch store and are reported as stranded, as are previewed
  lessons when an older loaded plugin wrote no
  `payload.proposals`.
  (Spec: openspec/changes/review-dispatch-consumer-bounds/,
  Fixes: #941)
- review-dispatch-consumer-bounds (#945): `/uf.triage-issue` and
  `/uf.address-feedback` no longer make the unbounded
  no-provenance `detail: "full"` retrieval, which the host
  truncated at ordinary review sizes (4 of 7 retrievals of 42–51 KB
  in one `/uf.address-feedback` run) and which then failed the item
  closed. Both commands now finalize immediately after
  `dispatch_review_runs` and read `runs`, findings, advisories, and
  proposals once from the artifact at `artifact_path`. A failed
  finalization now fails the invocation or item closed before any
  GitHub mutation. (Spec:
  openspec/changes/review-dispatch-consumer-bounds/, Fixes: #945)
- review-dispatch-consumer-bounds (#943): the `build-review-prompts`
  (FR-009, FR-011) and `review-dispatch-diff-manifest`
  (`read_diff_chunk`) spec deltas now record the `diff_not_found`
  error code for a missing path inside an allowed directory. (Spec:
  openspec/changes/review-dispatch-consumer-bounds/, Fixes: #943)
- dispatch-error-summary (#946): a failed `dispatch_review_runs`
  call now ends its one-line summary with
  ` — error: <message> (retryable: <bool>)`, the failure message
  collapsed to one line and cut to at most 512 characters including
  the ellipsis. Before, the reason
  (for example `diff_path is required for non-triage modes`) lived
  only in tool metadata the calling agent cannot see, and one
  `/uf.address-feedback` run retried the identical call and then
  queried the opencode database six times to find it. The summary's
  documented prefix is unchanged. (Spec:
  openspec/changes/review-dispatch-consumer-bounds/, Fixes: #946)
- review-pr-self-authored (#942): `/uf.review-pr` now fetches the PR
  `author` in Step 2 and, when the viewer login equals it, maps
  APPROVE and REQUEST CHANGES to `COMMENT` with a verdict note
  before the first POST, instead of posting, getting HTTP 422 ("Can
  not request changes on your own pull request"), and rewriting the
  payload. The 403/404/422 `COMMENT` fallback stays for other
  causes. (Spec:
  openspec/changes/review-dispatch-consumer-bounds/, Fixes: #942)
- delegation-timeout-budgets: nested delegations no longer get
  aborted by their parent's 30-minute cap. The shared executor
  records each child session's deadline in a process-wide budget
  registry, and nested `uf_delegate_command`, `invoke_agent`, and
  `dispatch_review_runs` runs clamp their wall clock to the
  parent's remaining budget (60 s reserve). When less than 30 s
  remains, the run fails fast with `budget_exhausted`.
  `uf_delegate_command` gains `idle_timeout` (default 10 min): it
  probes the child's session subtree (depth-first, newest child
  first, counting a running tool's streamed metadata output) and
  aborts only when nothing has changed for that window.
  Command-path delegations accept `timeout` up to 4 h. Limit-ended `DELEGATE_FAILED` envelopes
  carry `timeout` (`kind`, `child_active`, `pending_question`)
  and, for command-path calls, `resume` (last checkpoint step).
  `/uf.run-pipeline-plan` now delegates `/uf.unleash` at
  `timeout: 14400000`, gives `/uf.finale` a 5-minute idle
  window so its commit-gate wedge surfaces as a pending
  question, and resumes instead of restarting. (Spec:
  openspec/changes/delegation-timeout-budgets/, Fixes: #930)
- fix-uf-finale-ci-poll-gh-schema: `uf_finale_ci_poll` now works
  against gh 2.91.0. The poll requests the verified
  `name,state,bucket,link` field list through an argument-array
  `Bun.spawn` runner that tolerates gh's exit codes (exit 8
  pending, exit 1 failing) and reads stdout JSON as data on any
  exit code; zero-checks and PR-not-found are detected from gh's
  stderr markers (the not-found marker is gh 2.91.0's verified
  "Could not resolve to a PullRequest" shape — unrelated
  not-found stderrs stay retryable `GH_CLI_ERROR` — and the
  matched stderr is echoed in the `PR_NOT_FOUND` envelope), and
  classification derives from `bucket`
  (unknown values fail closed with the check's state surfaced).
  The poll runs in the tool's registered working directory, so
  repository resolution matches the `gh pr view` pre-check. The
  `fetch_pr_review_context` advisory `ci_checks` sub-call
  moves to the same tolerant path and derives `ci_pending` from
  the bucket vocabulary, restoring CI signal to review contexts.
  Output contract unchanged. (Spec:
  openspec/changes/fix-uf-finale-ci-poll-gh-schema/,
  Fixes: #895, Docs: #925, unbound-force/website#372)
- finalize-run-read-only (#931): `finalize_review_dispatch` payload
  validation now strips the
  plugin-emitted `read_only` key from each run before the strict
  `DispatchRunSchema` check, instead of rejecting the payload with
  `Unrecognized key: "read_only"` (54 rejections across 39 sessions,
  because run files and invocation provenance carry the key and hosts
  copy it into runs). Any other unknown run key is still rejected,
  and persisted artifacts never contain `read_only` on runs.
  (Fixes: #931, Docs: #940)
- diff-path-not-found (#932): `read_diff_chunk` and
  `build_review_prompts` now report a missing `diff_path` inside an
  allowed directory as `diff_not_found`, quoting the received path
  and telling the reviewer to copy it rather than retype it,
  instead of `path_validation_failed` ("resolves outside allowed
  directories"). In session history, 22 of 24 such rejections were
  mistyped temp paths. A mistyped directory segment is still
  classified against the canonical roots (macOS `/var` vs.
  `/private/var`), and missing paths outside the allowed directories
  still fail `path_validation_failed`. (Fixes: #932, Docs: #940)
- skill-absent-reason-limit (#935): `/uf.unleash` now states the
  512-character limit on `skill_absent_reason` in the field
  definition and in every `uf_delegate_command` and Swarm-path
  `replicator_forge_spawn_subtask` call template, so thorough
  reasons no longer fail with `INVALID_INPUT` (5 rejections at
  517–699 characters). (Fixes: #935, Docs: #791,
  unbound-force/website#317)
- checkpoint-phase-validation (#936): the `checkpoint` tool now
  validates `phase` inside `execute` (the host does not enforce the
  args shape), so a bare `phase: 5` fails with `INVALID_INPUT`
  naming the expected shape instead of the misleading
  `requires step "implement-phase-undefined"` `CHECKPOINT_ERROR`.
  (Fixes: #936, Docs: #940)
- review-pr-consolidate-dispatch: `/uf.review-pr` now finalizes every
  dispatch through exactly one `consolidate_dispatch` call per
  finalization attempt, carrying the captured `correlation_id` plus
  provenance (`workflow_id` "uf.review-pr"; `branch`/`commit`
  resolved only from the Step 2 frozen PR input context
  `head_ref`/`head_sha`) — replacing the old §5/§5a/§5b manual
  `finalize_review_dispatch` payload assembly whose hand-rebuilt
  payloads caused repeated finalizer rejections (the #906 defect
  class). The command never assembles, restates, or recomputes the
  payload and never calls `finalize_review_dispatch` directly;
  bounded mechanical retry re-issues the identical call at most
  twice, classified from the structured response alone
  (default-deny), and exhausted retries or non-mechanical failures
  fail closed to `INCONCLUSIVE`. Lesson proposals and consolidation
  warnings now come from the same finalization result's top-level
  `proposals` and `warnings` arrays (no separate no-provenance
  retrieval call). Cross-persona root-cause grouping and compound
  severity are presentation-only: they govern the GitHub review
  comment and terminal report only and never alter findings,
  run ids, verdicts, run counts, or advisories in finalization
  data — the same tidy applied to the `/uf.review-council` §3
  deduplication prose. The scaffold mirror stays byte-identical;
  content-gate tests in `internal/scaffold/scaffold_test.go` pin
  the one-call contract and assert the absence of the
  manual-finalize prose; the golden-test documented-site inventory
  now attributes the finalization `consolidate_dispatch` site
  (`uf.review-pr.md:527`) instead of the removed
  `finalize_review_dispatch` site. (Spec:
  openspec/changes/review-pr-consolidate-dispatch/, Fixes: #906)
- fix-review-submission-validation: the review-dispatch submit tools
  now enforce their declared arg schemas at execution time.
  OpenCode 1.19.0 does not validate plugin tool arg schemas
  host-side, so `submit_review_findings` accepted findings missing
  required keys (e.g. `severity`) or carrying unrecognized ones and
  persisted them to run-*.json files; `finalize_review_dispatch`'s
  strict payload validation then rejected the consolidated payload
  ("invalid severity fields") only after the child session had
  ended, stranding /uf.unleash code-review dispatches at
  code-review-no-success with no recovery path. Both submit tools
  (`submit_review_findings`, `submit_lesson_proposal`) now
  `safeParse` their declared input schemas before storing and
  return a descriptive per-issue error (`<tool> validation failed:
  <path>: <message>`) the child reviewer can fix and resubmit
  in-session; nothing is stored on rejection. As defense-in-depth,
  `consolidate_dispatch` validates every harvested finding and
  proposal from successful runs against the same schemas, excludes
  invalid entries from the payload (per-run findings, top-level
  findings, verdict votes, and collected proposals), and reports
  them as `invalid_submissions_excluded` warnings (agent, run_id,
  invalid counts, per-entry validation errors bounded to the first
  20 lines with the total issue count) so the emitted payload is
  always finalize-shaped — by entry and by count: valid findings
  are also capped at the finalizer's declared cardinality bounds
  (512 per run, 512 consolidated after deduplication), with the
  overflow surfaced as `run_findings_overflow` and
  `consolidated_findings_overflow` warnings (agent, run_id, kept
  and overflow counts; kept and dropped counts). Schemas,
  thresholds, and limits are unchanged — the existing bounds are
  enforced earlier in the consolidate path, never modified. Plugin
  suite: rejection and defense-in-depth coverage added to
  submit-tools and consolidate-dispatch tests.
- forward-aggregate-correlation-id: all five review
  orchestration commands (`/uf.review-pr`,
  `/uf.review-council`, `/uf.triage-issue`,
  `/uf.address-feedback`, `/uf.unleash` at both dispatch
  sites) now capture the `correlation_id` reported by
  `dispatch_review_runs` and pass it as the explicit
  `correlation_id` on every subsequent
  `consolidate_dispatch` call (no-provenance retrieval,
  provenance finalization, retries), so cross-session
  consolidation (process restart mid-workflow, session
  handoff) succeeds instead of failing closed with
  `not_found`; the in-memory session map remains only
  as a same-session fallback. With the ID forwarded, a
  `not_found` for a dispatch that executed runs is
  reclassified as a permanent failure (design D5). The
  `dispatch_review_runs` tool description gained the
  forwarding guidance (RD-CF-002), and the behavior is
  locked by a cross-session consolidation test suite,
  a registration-surface schema lock, and Go command
  phrase contracts; scaffold mirrors synced
  byte-identical. (Spec:
  openspec/changes/forward-aggregate-correlation-id/,
  Fixes: #872, Docs: #879, unbound-force/website#348)
- fix-init-speckit-sentinel: `uf init` no longer silently skips
  the Speckit delegation on a fresh run. Since the
  starter-constitution asset landed (an embedded
  `.specify/memory/constitution.md`), the file-walk phase
  created `.specify/` before `initSubTools()` ran, which
  satisfied the bare `.specify` sentinel and suppressed
  `specify init` entirely -- every fresh non-`--force` `uf init`
  produced a constitution-only `.specify/` with none of the
  Speckit framework (scripts, templates, workflows, upstream
  speckit commands). The sentinel now detects a real install
  (`.specify/scripts`), the invocation runs
  `specify init --here --integration opencode --offline --force`
  (exactly one `--force`; specify 1.1.0 merges into non-empty
  targets and preserves user-owned files such as the starter
  constitution), and already-installed tooling renders a
  visible "already configured" line in the sub-tool summary
  instead of a silent skip. Users who want a constitution-only
  `.specify/` can set `setup.tools.specify.method: skip`.
  Regression coverage: `TestRun_SpecifyDelegationOnFreshInit`
  (full `scaffold.Run()`, the level where the original test gap
  hid the bug) and `TestSimpleToolsSentinelsNotScaffolded`
  (mechanical guard that no embedded asset ever maps under a
  sub-tool sentinel).
  (Spec: openspec/changes/fix-init-speckit-sentinel/,
  Docs: #827, unbound-force/website#325)
- fix-push-state-catch-to-zero: uf_finale_push_state no longer
  swallows rev-list count failures into zeroed ahead/behind
  counts (issue #821); counting failures and unparseable output
  now return a retryable PUSH_SYNC_COUNT envelope mirroring
  BASE_SYNC_COUNT, /uf.finale step 5 treats it as a soft gate
  with a safe push mode, and shared parsing moved to a tested
  parseRevCount helper. Scaffold mirrors updated byte-identically.
- fix-review-dispatch-correlation-release: `dispatch_review_runs`
  now mints a fresh correlation ID per invocation instead of
  binding one correlation ID per opencode conversation for the
  process lifetime, so consecutive review-dispatch workflows
  from the same conversation (spec review then code review in
  `/uf.unleash`, per-item dispatches in `/uf.address-feedback`,
  consecutive `/uf.triage-issue` or `/uf.review-pr` runs) no
  longer clobber each other's dispatch-session state: each
  invocation gets its own session directory, and prior
  sessions survive as audit trail instead of being
  overwritten. The tool's output now reports the invocation's
  `correlation_id` on every post-validation return path
  (success, all-skip, prompt-failure, budget-exhausted),
  making each dispatch session addressable by explicit ID.
  `consolidate_dispatch` and `dispatch_status` without an
  explicit `correlation_id` resolve the latest dispatch
  session; an explicit `correlation_id` retrieves an earlier
  session's payload. Direct `dispatch_agent_run` fan-out
  behavior is unchanged (one session per fan-out; a direct
  call after an aggregate dispatch joins the latest aggregate
  session). Fixes the root cause of #760 and #746. Regression
  tests cover the lifecycle in `dispatch-review-runs.test.ts`,
  `consolidate-dispatch.test.ts`, `dispatch-status.test.ts`,
  and `dispatch-agent-run.test.ts`, with shared fixtures in
  `.opencode/test/helpers/aggregate-dispatch-fixtures.ts`;
  scaffold mirror synced
  byte-identical. (Spec:
  openspec/changes/fix-review-dispatch-correlation-release/,
  Fixes: #794, Docs: #808, unbound-force/website#319)
- address-feedback-diff-path-input: `/uf.address-feedback` §2.3.4
  (`dispatch_review_runs` inputs) now documents the required
  `diff_path` input — path to the saved immutable diff file —
  and describes `changed_files` as a pre-formatted list of
  changed file paths, matching `/uf.review-council` §2 and the
  review-dispatch plugin schema (both are required strings for
  every non-triage mode, feedback included). The template
  previously omitted `diff_path` entirely and described
  `changed_files` as the signal's sorted affected-file objects,
  so an agent following it failed its first feedback-mode
  `dispatch_review_runs` call with an input-validation error
  and had to self-diagnose from plugin source; the golden
  feedback-variant comment in
  `.opencode/test/dispatch-review-runs.test.ts` now enumerates
  the corrected documented-input list. Command markdown only;
  no tool behavior change. The adjacent counts-only
  output-shape claim is corrected separately as PR #761
  feedback item 1 (issue #735) and is untouched here. Scaffold
  mirror
  `internal/scaffold/assets/opencode/commands/uf.address-feedback.md`
  synced byte-identical. (Fixes: #763)
- address-feedback-diff-path-producer: `/uf.address-feedback` §1.4
  "Fetch and Save the PR Diff" (new; former §1.4-§1.6 renumbered
  §1.5-§1.7) gives the §2.3.4 `diff_path` input (documented by
  address-feedback-diff-path-input) its producing step: one
  intent-level call to the existing registered
  `fetch_pr_review_context` tool (review-dispatch plugin) with the PR
  number; the returned `diff_path` is the immutable diff reused for
  every Tier 2 dispatch. Fetch failures report the tool's structured
  error envelope verbatim and STOP (`rate_limited` / `timeout` /
  `api_error`); oversized diffs surface at dispatch time as the
  structured `prompt_size_exceeded` error rather than a command-text
  size pre-check (determinism pack DE-001/DE-005). Hard-coded
  uf.address-feedback.md line-number site labels in
  `.opencode/test/golden-output-shape.test.ts` and
  `.opencode/test/dispatch-review-runs.test.ts` recomputed from the
  final template. Command markdown only, referencing an existing
  registered tool; no tool behavior change. Scaffold mirror
  `internal/scaffold/assets/opencode/commands/uf.address-feedback.md`
  synced byte-identical. (Refs: #811)
- fix-dispatch-verdict-derivation: `consolidate_dispatch` now
  derives `workflow_result.value` and `verdict` from
  `calculatedWorkflowValue` — the same vote-based derivation
  function the finalizer validates with — instead of the
  severity ladder over consolidated findings, so emission and
  validation share one derivation and cannot disagree. Fixes
  deterministic finalization rejection of feedback split
  panels (any successful zero-findings ACCEPT run plus
  findings-bearing runs), triage split-majority panels, and
  zero-successful-runs panels: those panel shapes previously
  could never finalize — rejected with identical value-mismatch
  errors that burned the bounded mechanical-retry budget and
  fail-closed INCONCLUSIVE with no persisted artifact (observed
  on PR #761). `verdict_reason` and advisories remain
  severity-derived; council and test-review outputs are
  unchanged (both derivations agree there). Four regression
  tests added in `.opencode/test/consolidate-dispatch.test.ts`;
  scaffold mirror
  `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`
  synced byte-identical. (Spec:
  openspec/changes/fix-dispatch-verdict-derivation/,
  Fixes: #764)
- fix-review-dispatch-recovery: Review-dispatch sessions can no
  longer be bricked by a failed child run's accepted submissions:
  `consolidate_dispatch` now scopes its finalization payload to
  successful runs, excluding orphaned findings and proposals with
  machine-readable `orphaned_submissions_excluded` warnings
  (agent, run id, counts), and a reviewer run that aborts
  mid-final-response after submitting (child message error) is
  reclassified as a success run with a `post_submission_abort`
  audit record so its submissions count. `consolidate_dispatch`
  and `dispatch_status` accept an optional explicit
  `correlation_id` (recovery from a fresh session after a
  restart) and `dispatch_status` reports per-run token usage; run
  prompts are persisted and session metadata refreshed on
  re-dispatch, enabling reliable fix-loop re-runs. Two new
  recovery tools in the review-dispatch plugin:
  `discard_orphaned_submissions(correlation_id, agents?)` empties
  orphaned submissions from failed runs with an audit block
  (refuses successful runs), and
  `redispatch_failed_runs(correlation_id, agents?, timeout?)`
  re-runs failed reviewers from their original prompts and plan
  entries, archiving prior run files under `superseded/` (a re-run
  that exits before execution restores the prior run file to its
  active path, keeping the session consolidatable).
  Fail-closed semantics preserved: zero-success dispatches still
  finalize INCONCLUSIVE; finalizer validation unchanged.
  consolidate_dispatch results now always carry top-level
  warnings/proposals observability fields on the no-provenance
  path; callers forwarding to the external
  finalize_review_dispatch tool must strip them (documented in
  the tool description). (Spec:
  openspec/changes/fix-review-dispatch-recovery/, Fixes: #751)
- fix-tool-args-schema-mismatch: uf-workflow (8) and uf-finale
  (3) tool factories now declare parameters via the
  SDK-recognized zod `args` contract instead of plain
  `parameters:` objects that @opencode-ai/plugin silently
  ignored, restoring model-visible schemas and runtime
  argument passing for 11 tools (checkpoint,
  get_progress, clear_progress, normalize_model_name,
  git_fetch, git_push, git_merge, git_rebase,
  uf_finale_commit_context, uf_finale_create_pr,
  uf_finale_ci_poll). Names, types, optionality, and
  descriptions preserved exactly; execute bodies, result
  envelopes, and runtime validation guards untouched
  (defense-in-depth). Adds 12 schema-exposure regression
  tests (sorted-args key equality, including
  persist_unleash_summary as a future-regression guard)
  and byte-identical scaffold mirrors. (Spec:
  openspec/changes/fix-tool-args-schema-mismatch/,
  Refs: #732, Docs: #740, unbound-force/website#310)
- fix-tui-git-output-leak: Removed all 50 console.log/console.error
  calls per tree (100 total across `.opencode/plugins/` and the
  embedded `internal/scaffold/assets/opencode/` mirrors) from
  uf-workflow and uf-finale plugin tool handlers. Tool output now
  flows exclusively through JSON result envelopes, fixing TUI
  alternate-screen corruption caused by plugin handlers writing
  to the shared terminal. `uf_finale_stage` success envelope
  enriched with `files: string[]` (staged file list, previously
  TUI-only); ci_poll 30-second progress messages removed. Adds
  spy-based zero-terminal-writes regression tests for every
  handler plus files-field unit tests. (Spec:
  openspec/changes/fix-tui-git-output-leak/, Docs: #710,
  unbound-force/website#306)
- fix-stale-base-ref: New `resolve_base_ref` tool in uf-workflow
  plugin with three-level fallback (`upstream/main` → `origin/main`
  → `main`) replaces hardcoded `main` ref in review-council local
  path. Prevents phantom files in diffs when local `main` is stale.
  Also removes token-wasting Key Files Changed block from
  uf.unleash demo output. (Spec:
  openspec/changes/fix-stale-base-ref/, Closes: #687)

### Added
- fetch-pr-review-context: New `fetch_pr_review_context` tool in
  the review-dispatch plugin. Fetches all PR metadata needed for
  review dispatch in one deterministic call: PR metadata, CI
  checks, diff (persisted to disk with 0o600 permissions), existing
  reviews, inline comments, and pre-computed derived fields. Uses
  Bun.spawn with argument arrays for shell injection resistance.
  (Spec: openspec/changes/fetch-pr-review-context/, Docs: #696)
- uf-workflow-scaffold: New `uf-workflow` plugin scaffold with
  `ToolSuccess<T>`, `ToolFailure`, `ToolResult<T>` result envelope
  types and `success()`/`failure()` helper functions. Includes plugin
  entry point, canonical scaffold copies, opencode.json registration,
  activation gating, and vitest test harness. (Spec:
  openspec/changes/uf-workflow-scaffold/, Closes: #682)
- tier-gated-agent-count: Review dispatch now enforces tier-based
  agent count caps. Lightweight diffs cap at 2 agents by default;
  standard and heavy remain uncapped. Always-required agents
  survive caps via floor enforcement. A HIGH severity advisory
  warns when a custom heavy cap is applied to security-sensitive
  diffs. The `--full` flag bypasses all caps. Caps are
  configurable via `limits.tier_caps` in the review matrix.
  (Spec: openspec/changes/tier-gated-agent-count/, Closes: #654)
- optional-profile-models: Review matrix profile `model` fields
  are now optional — profiles without a model fall back to host
  model resolution at invocation time. Added
  `.uf/review-matrix.override.yaml` for per-developer model and
  variant customization with a whitelist constraint (only
  `profiles.<tier>.[model, variant]` paths permitted). Bumped
  review-matrix schema to version 3. (Spec:
  openspec/changes/optional-profile-models/, Fixes: #636)
- issue-pr-traceability: OpenSpec changes now support an
  optional `originating_issue` field in `.openspec.yaml`.
  `/uf.finale` reads the field and emits `Closes #<N>`
  after `## Summary` in the PR body when present. Absence
  of the field is backward compatible (no `Closes` line
  emitted). (Spec: openspec/changes/issue-pr-traceability/,
  Closes: #554)
- uf-init-protect-block: `/uf.init` slash command and scaffold asset
  now wrap core instructions in `<protect>` blocks to prevent
  context-compaction-induced instruction loss. Updated insertion
  logic to respect existing `<protect>` blocks in target files.
  (Spec: openspec/changes/uf-init-protect-block/, Closes: #540)
- run-pipeline-plan: New `/uf.run-pipeline-plan` slash command
  that orchestrates a prioritized work plan through the full
  Unbound Force pipeline (`/opsx-propose` → `/uf.unleash` →
  `/uf.finale`) with fresh subagent isolation per phase,
  human gate relay, and per-item progress tracking. Supports
  plan file and GitHub issue-ref input modes. (Spec:
  openspec/changes/run-plan-command/)

### Fixed
- content-portability-guardrails: Add Content Portability
  rules (CP-001, CP-002, CP-003) to the default convention
  pack and targeted guardrails in four issue-generating
  components (triage child issues, tasks-to-issues command,
  uf.init taskstoissues template, divisor-curator agent).
  Prevents LLM-generated issue content from using
  org-config-specific terminology for non-org-config repos.
  (Spec: openspec/changes/content-portability-guardrails/,
  Fixes: #593)
- devcontainer-forward-ports: Podman sandbox commands
  (`uf sandbox create`, `uf sandbox start`) now automatically
  read `forwardPorts` from `.devcontainer/devcontainer.json`
  and publish them via `-p` flags. Supports numeric ports,
  `"host:container"` string mappings, and JSONC comments/
  trailing commas. `uf sandbox create` (persistent path)
  deduplicates against both `DefaultServerPort` and
  `--demo-ports`; `uf sandbox start` (ephemeral path)
  deduplicates against `DefaultServerPort`. (Fixes: #595)
- fix-sandbox-persistent-workdir: `buildPersistentRunArgs()`
  now sets `--workdir` and `WORKSPACE` env var for persistent
  Podman workspaces. OpenCode starts in the project directory
  instead of `/`. Mirrors the ephemeral-path fix from PR #123.
  Removed private function `buildPersistentRunArgs` from CRAP
  baseline (Gaze only analyzes exported functions).
  (Spec: openspec/changes/fix-sandbox-persistent-workdir/)
- fix-init-force-passthrough: `uf init --force` now
  correctly re-initializes Group B sub-tools (specify,
  replicator, openspec, gaze) and passes `--force`
  through to sub-tool CLIs. Previously, `initSimpleTool`
  silently skipped re-initialization regardless of the
  force flag.
  (Spec: openspec/changes/fix-init-force-passthrough/,
  Fixes: #479)

### Changed
- constitution-v1.3.0-gatekeeping: Aligned AGENTS.md
  gatekeeping rule with constitution v1.3.0 language
  (amended in prior PR #607). Gatekeeping Integrity now
  permits narrowly scoped dependency pin updates with
  immutable SHA verification, gate preservation, rollback
  documentation, and reproducible validation. Explicitly
  prohibits mutable tags and other name-addressed refs.
  (Fixes: #610)
- add-todowrite-to-pipelines: Pipeline commands
  (/uf.unleash, /uf.finale, /uf.review-council,
  /uf.address-feedback) now use TodoWrite for live
  session progress visibility alongside the existing
  Edit tool execution checklist.
  (Spec: openspec/changes/add-todowrite-to-pipelines/,
  Fixes: #504)
- reconcile-speckit-uf-refs: `uf init` Step 6 now injects
  Dewey (`dewey_semantic_search`) and
  `.specify/memory/constitution.md` references into the
  spec-phase, implement, and constitution speckit guardrail
  blocks, plus `/uf.review-council` into the implement block
  only. Step 6 idempotency checks were tightened so
  already-initialized repos re-running an upgraded binary
  re-inject the new references (self-healing on upgrade)
  instead of being skipped. Gated by
  `TestSpeckitTemplates_RequiredReferences`.
  (Spec: openspec/changes/reconcile-speckit-uf-refs/,
  Fixes: #549)
- scaffold-agents-md-stale-refs: `uf init` stale command
  reference detection now also scans the root `AGENTS.md`
  file (in addition to `.opencode/agents/*.md`), so
  references to pre-namespace command names in the
  project's own AGENTS.md are surfaced. Matching is now
  word-boundary anchored via `regexp`, so an
  already-migrated reference (e.g. `/uf.review-council`)
  is no longer falsely flagged as containing the stale
  form (`/review-council`). Detection remains warn-only;
  the user-owned `AGENTS.md` is never modified.
  (Spec: openspec/changes/scaffold-agents-md-stale-refs/,
  Fixes: #567)
- refine-bash-permissions: Refine `permission.bash`
  `gh api` rules in `opencode.json`. Read-only API
  calls (implicit or explicit GET) execute without
  prompting; mutating methods in all flag forms (`-X`,
  `-XPOST` glued, `--method`, `--method=`, each in
  uppercase and lowercase) and data-sending flags
  (`-f`, `-F`, `--field`, `--raw-field`, `--input`,
  including `=` variants) require approval. All
  original mutation guards for `gh issue`, `gh pr`,
  `git push`, `git commit`, and `rm` preserved.
  (Spec: openspec/changes/refine-bash-permissions/,
  Fixes: #531)
- pre-flight-file-scope-filter: Add Phase 2a file-scope
  filtering to skip tools that have zero in-scope files
  in the branch diff. Applies to all three execution
  modes (hard-gate, ci-aware, soft-gate). Conservative
  fallbacks ensure all tools run when diff computation
  fails, the repository is a shallow clone, or the diff
  is empty on a feature branch. Aggregate tools
  (make check, pre-commit) are always in scope. Tool
  config files are included in their respective tool
  scopes.
  (Spec: openspec/changes/pre-flight-file-scope-filter/,
  Fixes: #434)
- triage-mandatory-gate: Add `>>> MANDATORY GATE <<<` to
  `uf.triage-issue` Phase 4 entry. Agents now stop and
  require explicit human confirmation before executing
  mutations (labels, comments, child issues). Includes
  compressed-context resume guard and mutation safety
  reiteration.
  (Spec: openspec/changes/triage-mandatory-gate/,
  Fixes: #473)
- adopt-org-infra-release-workflows: Replace inline
  release preflight and GoReleaser jobs with org-infra
  reusable workflow callers (`reusable_release_preflight`
  + `reusable_release_goreleaser` @ v0.7.1). Adds smart
  re-run detection, spec-compliant semver comparator
  (replaces `sort -V`), configurable `ci_checks` input
  (build, lint, and security scan gates), skip inputs
  for debugging, and concurrency guard. Signing secrets
  check expanded to verify all 6 required secrets.
  GoReleaser config gains `release.extra_files` for
  Homebrew artifact upload. `sign-macos` stays inline.
  Updated `docs/RELEASE_PROCESS.md` to reflect the new
  pipeline, including org-infra upgrade path.
  (Spec: openspec/changes/adopt-org-infra-release-workflows/,
  Fixes: #428)

### Added
- review-council-multi-model-fanout: Replace single-host
  Divisor delegation with explicit-first multi-model fan-out
  via two OpenCode plugins registered in `opencode.json`
  (`.opencode/plugins/invoke-agent` and `review-dispatch`)
  driven by a closed reviewer manifest
  (`.uf/reviewer-capabilities.yaml`) and an explicit-first
  hybrid matrix (`.uf/review-matrix.yaml`). Adds bounded
  sibling-repository evidence (`.uf/sibling-repos.yaml`),
  source-grounded lesson-proposal provenance, staged
  reproducible plugin activation in `uf init`, `uf doctor`
  review-plugin checks, a new scope-based Go coverage gate
  (`internal/coveragegate`, `cmd/coverage-gate`,
  `coverage-gate.json`), and `make plugin-test` and
  `make coverage-gate` targets (both wired into `make check`
  and `ci_local.yml`). Emits a Hero Interface Contract
  review-dispatch envelope and versions the canonical
  review-verdict artifact to 2.0.0 with native
  `INCONCLUSIVE` and `UNAVAILABLE` decisions.
  (Spec: openspec/changes/review-council-multi-model-fanout/,
  Fixes: #635)
- uf-init-stealth-mode: `uf init` gains a `--stealth` flag for
  local-only scaffolding that leaves the working tree git-clean
  and tracked files (`.gitignore`, `AGENTS.md`) unmodified. Uses
  `.git/info/exclude` for exclusion, snapshots and restores all
  tracked files (bytes and mode/permission bits), and provides a
  `--check` flag for verifying git-cleanliness without writing.
  (Spec: openspec/changes/uf-init-stealth-mode/, Fixes: #638,
  Website issue: unbound-force/website#292)
- add-speckit-ref-assertion-test: Add red-first
  content-assertion test `TestSpeckitTemplates_RequiredReferences`
  (internal/scaffold) that verifies Step 6 of the embedded
  `uf.init.md` injects the required Unbound Force references —
  Dewey (`dewey_semantic_search`) and
  `.specify/memory/constitution.md` for all five in-scope
  speckit files, plus `/uf.review-council` for the implement
  file only (implement-only boundary enforced via
  `mustNotContain`). Regression gate anchored to ADR-002.
  (Spec: openspec/changes/add-speckit-ref-assertion-test/,
  Fixes: #548)
- adversary-concurrency-checklist: Add "Concurrency Correctness"
  section (5 items: goroutine leaks, deadlock/lock-ordering, unsafe
  concurrent access, `context.Context` propagation, `sync.WaitGroup`
  misuse) to `divisor-adversary.md`, scoped to production code. Adds
  an Adversary/SRE Out of Scope boundary row (concurrency
  correctness → The Adversary; concurrency efficiency → The SRE) and
  scopes test-code concurrency to The Tester. Synced to the embedded
  scaffold mirror.
  (Spec: openspec/changes/adversary-concurrency-checklist/,
  Fixes: #469)
- scaffold-dcp-config: `uf init` now creates `.opencode/dcp.jsonc`
  with `protectTags: true`, enabling `<protect>` tag preservation
  during DCP context compression. Without this config, `<protect>`
  tags scaffolded in slash commands were inert. Follows the
  idempotent `configureOpencodeJSON()` pattern: skips if already
  configured, adds `protectTags` if missing, respects `--dry-run`
  and `--force` flags.
  (Spec: openspec/changes/scaffold-dcp-config/, Fixes: #502)
- mandatory-gate-hardening: Add mandatory confirmation
  gates with session-resume guards to 4 command files
  (uf.address-feedback Phase 4 entry, uf.review-pr
  fix-branch commit, uf.review-council spec auto-fix,
  uf.finale commit and push). Prevents agents from
  executing mutations without human consent under
  compressed context.
  (Spec: openspec/changes/mandatory-gate-hardening/,
  Fixes: #474)
- granular-bash-permissions: Runtime-enforced bash permission
  rules in `opencode.json` gating 14 GitHub-mutating, git-write,
  and destructive commands (`gh issue create/edit/close/comment`,
  `gh pr create/merge/close/comment/edit/review`, `gh api`, `git push`,
  `git commit`, `rm`) behind `"ask"` approval prompts. Read-only
  commands remain auto-allowed via `"*": "allow"` catch-all.
  Hardened `divisor-curator.md` with granular frontmatter
  permissions (default deny) replacing prose-only restrictions.
  Structural fix for #465 triage runaway where prose-based
  confirmation gates were lost under context compression.
  (Spec: openspec/changes/granular-bash-permissions/,
  Fixes: #465)
- council-review-action: Reusable composite GitHub Action
  for multi-persona AI code review on PRs; discovers
  Divisor reviewer personas from the repo's
  `.opencode/agents/` directory, pre-fetches PR context,
  and outputs structured JSON for inline review comments;
  three-tier persona fallback (repo, bundled,
  single-agent); diff noise filtering and line annotation
  for accurate inline comment placement
  (Spec: openspec/changes/council-review-action/,
  Closes: #253)

### Fixed
- fix-ask-user-question-tool-name: Rename all `AskUserQuestion`
  tool references to `question` across 24 command, agent, skill,
  and scaffold files. The actual OpenCode tool is named `question`;
  the incorrect name could cause agents to silently skip
  interactive confirmation gates.
  (Spec: openspec/changes/fix-ask-user-question-tool-name/,
  Fixes: #475)
- fix-constitution-scaffold: `uf init` now scaffolds a working
  starter constitution at `.specify/memory/constitution.md`
  instead of delegating to `specify init` (which fails
  silently in non-interactive mode). The starter includes
  all five org principles with generic project language and
  no `[PLACEHOLDER]` tokens. Post-scaffold hints updated
  from "create" to "customize".
  (Spec: openspec/changes/fix-constitution-scaffold/,
  Fixes: #213)
- shield-constitution-from-force: `uf init --force` no
  longer overwrites `.specify/memory/constitution.md`,
  preserving user governance customizations. Adds an
  `isNeverOverwrite` guard that protects the constitution
  from force-overwrite while still allowing first-time
  creation from the embedded starter template.
  (Spec: openspec/changes/shield-constitution-from-force/,
  Fixes: #495)
- fix-doctor-hints: Replace five hardcoded OpenCode-specific
  `InstallHint` strings in `uf doctor` agent context checks
  with tool-agnostic plain-language remediation instructions.
  Adds regression guards for `/uf.` and `OpenCode` references
  in hints, and a drift-detection test for Tier 1 sections.
  (Spec: openspec/changes/fix-doctor-hints/, Fixes: #460)
- fix-unleash-autonomy: `/uf.unleash` no longer halts
  between pipeline steps to ask for human confirmation.
  Added an inter-step autonomy guardrail and explicit
  "proceed immediately" transition instructions at all
  10 step checkpoints (Steps 0-9). All existing
  STOP/EXIT conditions (HIGH/CRITICAL spec findings,
  build failures, merge conflicts, review iteration
  exhaustion) remain unchanged.
  (Spec: openspec/changes/fix-unleash-autonomy/,
  Fixes: #457)
- fix-specify-init-invocation: Fixed `uf init` failing
  to create `.specify/` directory due to upstream
  specify-cli interface changes. Updated specify
  invocation from bare `specify init` to
  `specify init --here --integration opencode --offline`
  to match the new CLI contract.
  (Spec: openspec/changes/fix-specify-init-invocation/,
  Fixes: #216)
- unleash-demo-output-fidelity: `/uf.unleash` Step 10
  Demo now includes a JIT re-read guard ensuring
  prescribed Next Steps output is reproduced verbatim
  from the template, not improvised after compression.
  Step 6 spec review exits now provide tier-aware
  recovery guidance, directing OpenSpec users to update
  change artifacts instead of running Speckit commands.
  Reconciles divergent Next Steps blocks into one
  canonical format. Adds anti-improvisation guardrail
  and Step 8 equivalence note (review council already
  runs in Step 8). Scaffolds `always-on-guidance` skill
  for org-wide propagation via `uf init`. Clarifies
  AGENTS.md review-council rule. Extends reverse-drift
  test to cover `.opencode/skills/`.
  (Spec: openspec/changes/unleash-demo-output-fidelity/)
- fix-rpm-version-skew: `uf setup` RPM install path now
  resolves each companion tool's latest release
  independently via `gh release view` instead of using
  the uf binary's own version. Fixes 404 errors on
  Fedora/RHEL when gaze or replicator versions diverge
  from uf. Adds `ResolveRelease` injectable dependency
  to `Options` for testability. Reorders `buildSteps()`
  so GitHub CLI is installed before Gaze.
  (Spec: openspec/changes/fix-rpm-version-skew/,
  Fixes: #455)
- fix-incorrect-guardrails: Step 6 of `/uf.init` now
  injects command-specific guardrails for
  `speckit.implement.md`, `speckit.constitution.md`,
  and `speckit.taskstoissues.md` instead of sharing
  the spec-phase guardrails that contradicted each
  command's operational model. Existing repos with
  incorrect guardrails are automatically corrected
  on next `/uf.init` run via replace-if-incorrect
  idempotency. Added guardrail content regression
  tests.
  (Spec: openspec/changes/fix-incorrect-guardrails/,
  Fixes: #256)
- uf-init-rename-migration: Hardened `uf init` command
  rename migration with warnings for stale agent
  references and removal failures. `cleanupRenamedCommands`
  now reports non-removable files; `warnStaleCommandRefs`
  scans agent files for old command paths.
  (Spec: openspec/changes/fix-uf-init-command-rename-migration/,
  Fixes: #419)
- fix-review-pr-step7-gate: Step 7 verdict-posting offer
  in `/uf.review-pr` was gated behind a HIGH+ findings
  condition, causing the `AskUserQuestion` to be skipped
  when a review had only MEDIUM/LOW findings or zero
  findings. Restructured Step 7 so the framing text is
  conditional on HIGH+ findings while the posting offer
  always executes.
  (Spec: openspec/changes/fix-review-pr-step7-gate/,
  Fixes: #441)
- fix-devpod-provider: Removed incorrect `LookPath("podman")`
  pre-flight check from `DevPodBackend.Create()`. The docker
  provider aliased as "podman" (configured by `uf setup`) does
  not require the podman binary in PATH. Added diagnostic hint
  ("run 'uf doctor' to diagnose or 'uf setup' to configure")
  to `devpod up` error paths in both `Create()` and `Start()`.
  (Spec: openspec/changes/fix-devpod-provider/,
  Fixes: #431)
- mutimind-acceptance-gate: Added AskUserQuestion
  confirmation gate before acceptance decision CLI
  (`go run cmd/mutimind/main.go decide`) in
  muti-mind-po.md agent. Prevents irreversible
  governance action from firing without user
  confirmation.
  (Spec: openspec/changes/mutimind-acceptance-gate/,
  Fixes: #351)

### Removed
- remove-bridge-file-scaffolding: Removed CLAUDE.md and
  .cursorrules bridge file scaffolding from `uf init` and
  bridge file checks from `uf doctor`. OpenCode is the only
  officially supported platform; bridge files for Claude Code
  and Cursor were experimental and are no longer maintained.
  Existing bridge files in user repos are not deleted.
  Updated `/uf.agent-brief` command to remove bridge file
  verification step and references. Cleaned up QUICKSTART.md
  and architecture docs.
  (Spec: openspec/changes/remove-bridge-file-scaffolding/,
  Fixes: #459)

### Changed
- council-review-sandbox: Runtime permission sandbox for
  council review action; enforces tool restrictions via
  `OPENCODE_CONFIG_CONTENT` permission config (denies
  bash, edit, webfetch, websearch, skill); `--pure` flag
  isolates external MCP plugins; explicit deny of
  ask-default permissions for headless CI; migrated 9
  Divisor agents from deprecated `tools:` to `permission:`
  frontmatter syntax
  (Spec: openspec/changes/council-review-sandbox/)
- All 10 uf-owned slash commands renamed to `uf.`
  dot-notation namespace prefix: `/address-feedback`
  → `/uf.address-feedback`, `/agent-brief` →
  `/uf.agent-brief`, `/cobalt-crush` →
  `/uf.cobalt-crush`, `/constitution-check` →
  `/uf.constitution-check`, `/finale` → `/uf.finale`,
  `/review-council` → `/uf.review-council`,
  `/review-pr` → `/uf.review-pr`, `/triage-issue` →
  `/uf.triage-issue`, `/uf-init` → `/uf.init`,
  `/unleash` → `/uf.unleash`. Scaffold engine gains
  migration map for automatic orphan cleanup on
  `uf init` re-run. See issue #302 for migration
  guide.
  (Spec: openspec/changes/uf-command-namespace-prefix/,
  Closes: #302)
- `/triage-issue` label gates: all label mutations (create
  and apply) now require explicit user confirmation via
  AskUserQuestion, not just the `duplicate` label. Duplicate
  label retains supplementary close-semantics confirmation.
  (Spec: openspec/changes/review-council-label-gates/,
  Fixes: #352)
- `/speckit.clarify`: added mandatory AskUserQuestion tool
  call gate to sequential questioning loop (step 4);
  prevents question batching and answer assumption under
  context compression
  (Spec: openspec/changes/speckit-clarify-askuser-gate/,
  Fixes: #364)
- `/review-council` Code Review Mode: added optional
  Step 7 (GitHub Review Posting) for posting consolidated
  multi-persona council findings as a GitHub PR review;
  PR detection via `gh pr view` or explicit PR number
  argument with input validation; review state awareness
  (duplicate detection, stale review warnings, CODEOWNER
  warnings); multi-persona finding aggregation with
  per-persona sections and severity-first round-robin
  inline comment allocation (capped at 15); verdict
  mapping (APPROVE, REQUEST_CHANGES, COMMENT); human
  confirmation required before posting; graceful
  degradation when `gh` unavailable or API errors;
  Protocol 2 (Issue Linking) conditionally enabled when
  explicit PR number provided; review body size cap at
  60,000 characters with truncation
  (Spec: openspec/changes/review-council-github-posting/,
  Fixes: #314)
- `/review-council` Code Review Mode: added Phase 1c
  (review-context skill) for spec artifact discovery,
  path classification, and walkthrough generation;
  restructured Step 2 context enrichment to pass review
  context and quality context to Divisor agents; added
  review context summary to Step 6 final report
  (Fixes: #296)
- `/finale` PR body generation: structured sections (Summary,
  How to Test, How to Demo, Key Files Changed) replacing
  minimal bullet-point summary; PR template detection and
  respect for `.github/PULL_REQUEST_TEMPLATE.md`; unresolved
  `/review-council` findings surfaced in Known Issues section;
  AI attribution footer on PR descriptions; AI attribution on
  commit messages (git trailer + human-readable footer); shell
  injection fix switching from inline `--body` to `--body-file`
  (Spec: openspec/changes/improve-finale-pr-description/,
  Closes: #142)
- Cross-command AI attribution standardization: unified
  `Assisted-by: <model>` trailer format across `/finale`,
  `/address-feedback`, and `/review-pr`; model name included
  in attribution (derived from agent system configuration);
  character-set validation prevents trailer injection;
  `unknown-model` fallback with user warning
  (Spec: openspec/changes/improve-finale-pr-description/)

### Fixed
- `gaze-test-generator` agent: replaced advisory compile
  verification prose ("ALWAYS verify generated code compiles")
  with a concrete pre-write compile gate protocol. The agent
  now MUST run `go build` before any Write or Edit tool call
  and halt if compilation fails. Resolves T3 weakness where
  the advisory check could be skipped under context compression.
  Also resolves existing drift between the active copy (242
  lines) and the canonical scaffold copy (278 lines).
  (Spec: openspec/changes/fix-gaze-test-generator-compile-gate/,
  Fixes: unbound-force/gaze#204)
- `speckit.specify`: Dirty-tree check before branch creation now
  uses an explicit `AskUserQuestion` tool call with structured
  options ("Stash changes and continue" / "Abort -- keep changes
  as-is") instead of prose-only instructions. Includes `git stash`
  failure handling and stash recovery notification. Hardens against
  context compression skipping the guard (T1+T3 weakness).
  (Spec: openspec/changes/fix-speckit-dirty-tree-check/,
  Fixes: #358)
- `uf init --force` no longer hangs on Dewey re-indexing.
  Dewey indexing now runs with `--no-embeddings` for a fast
  metadata-only pass. Run `dewey index` separately to
  generate embeddings for semantic search. (Fixes: #163)

### Added
- `ci-convention-pack`: Added CI convention pack (`ci.md`,
  `ci-custom.md`) with 12 rules across 5 sections (Action
  Pinning & Supply Chain, Workflow Structure, Permissions &
  Secrets, Reusable Workflow Design, Custom Rules). Fills
  the Divisor SRE `[PACK]` CI/CD guidance gap. CI-002 rule
  prevents SHA hallucination by requiring tag-first lookup
  at authoring time. Always-deployed (language-agnostic),
  following the `content.md`/`severity.md` pattern.
  Centralizes CI rules from `coding-standards.md` into the
  convention pack system. Related: complytime/org-infra#337
  (CI guardrail).
  (Spec: openspec/changes/ci-convention-pack/)
- `/triage-issue` slash command for multi-agent GitHub issue
  triage using the Divisor review panel. Classifies issues
  (bug, feature, enhancement, question, opinion, duplicate,
  needs-clarification), determines validity via majority
  consensus, checks for duplicates, recommends splitting
  compound issues, and posts tone-appropriate comments.
  (Spec: openspec/changes/triage-issue/)
- `issue-triage` JSON schema (v1.0.0) for capturing triage
  decisions as artifacts with per-agent assessment provenance
  (Spec: openspec/changes/triage-issue/)
- `python-convention-pack`: Added Python convention pack
  (`python.md`, `python-custom.md`) with 46 rules across 7
  sections (Coding Style, Architectural Patterns, Security
  Checks, Testing Conventions, Type Annotations, Documentation
  Requirements, Custom Rules). Expanded `detectLang()` with 5
  additional Python markers (`setup.py`, `setup.cfg`,
  `requirements.txt`, `tox.ini`, `Pipfile`). Added conditional
  "Python Tools" doctor check group with 9 tool categories
  and tool-agnostic alternative detection (ruff satisfies
  formatter, linter, import sorter, security scanner).
  (Spec: openspec/changes/python-convention-pack/)
- `/address-feedback` slash command for structured PR review
  feedback triage (Spec: openspec/changes/address-feedback/)
- `feedback-triage` JSON schema (v1.0.0) for capturing triage
  decisions as artifacts (Spec: openspec/changes/address-feedback/)
- Constitution Principle V (Security by Default) covering
  supply chain integrity, input validation, least privilege,
  and dependency necessity (version 1.1.0 → 1.2.0)
  (Spec: openspec/changes/review-finding-consolidation/)
- Compound Severity Escalation section in `severity.md` —
  instructs personas to assess combined severity when
  multiple findings share a root cause
  (Spec: openspec/changes/review-finding-consolidation/)
- Severity Calibration step (8g) in `/review-pr` — forces
  re-reading `severity.md` definitions to counter anchoring
  bias (Fixes #233)
- Adversarial Input Enumeration in `divisor-adversary.md`
  (new checklist item 5) and `/review-pr` Step 8b — per-input
  threat analysis for new parameters/secrets
  (Fixes #233)
- Issue Suggestion Gap Detection in `/review-pr` Step 8a —
  checks linked issues for unimplemented code suggestions
  (Fixes #233)
- CI Bot Annotation Cross-referencing (Step 8e) and Finding
  Consolidation (Step 8f) in `/review-pr` — ingests bot
  findings as corroborating evidence and merges related
  findings by root cause (Fixes #228)
- Cross-persona finding consolidation in `/review-council`
  Code Review Step 3 and Spec Review Step 2 (Fixes #228)
- Dependency necessity check and content-integrity
  verification guidance in `divisor-adversary.md` Audit
  Checklist item 2 (Fixes #228)

### Changed
- `uf init` sub-tool initializations (dewey, replicator,
  specify, openspec, gaze) now run concurrently, reducing
  wall-clock time from sequential sum to parallel max.
  Dewey indexing (30-60s) no longer blocks the other four
  tools. Individual tool failures remain non-fatal.
  (Spec: openspec/changes/parallel-subtool-init/)
- `uf init` now respects `setup.tools.<name>.method: skip`
  in `.uf/config.yaml` — skipped tools are excluded from
  initialization entirely, even when the binary is on PATH.
  (Spec: openspec/changes/parallel-subtool-init/)
- fix-triage-issue-dispatch-docs: Corrected the dispatch
  data-flow documentation across the four dispatch-driving
  commands. `/uf.triage-issue` §2.3/§2.4 (and the mirrored
  §4/§5 sections in `/uf.review-council`, §2.3.7/§2.3.8 in
  `/uf.address-feedback`, §5a in `/uf.review-pr`) now
  document the counts-only `dispatch_review_runs` output
  contract, the single sanctioned no-provenance
  `consolidate_dispatch` retrieval (side-effect-free; the
  exact same payload feeds proposal storage, verdict
  resolution, and finalization), the validated
  `{agent, information, tag, category}` proposal shape
  (there is no `reference` field), the dual-mode
  exactly-once scoping, and FR-001 transient/permanent/all-
  skip failure behavior. `/uf.triage-issue` §3.1 verdict
  resolution now names run-recorded `workflow_verdict` as
  the governing vote source and sources assessment fields
  (category, objectivity, reasoning, split recommendations)
  exclusively from the new additive `read_assessment_fields`
  review-dispatch plugin tool (+257 lines, +36 tests, bounds:
  128/64/4096 chars, 16x512 split entries; DE-001
  extraction), which reads persisted child text from the
  dispatch store with tool-owned untrusted-input validation.
  Adopted the maintainer-approved `@opencode-ai/plugin`
  1.4.10 -> 1.19.0 pin with its full lockstep set (manifests
  + scaffold mirrors, test expectations, provenance/
  rollback testdata, Node engine range (^22.22.2 ||
  ^24.15.0 || >=26.0.0) declared in `engines` fields,
  AGENTS.md/README documentation) as
  dedicated commit 02b593e2, separate from the command-doc
  and plugin-tool commits. `make check` green (924 plugin
  tests, coverage 94.62%/87.2%). Supersedes the repo-wide
  1.4.10 pin from review-council-multi-model-fanout.
  (Spec: openspec/changes/fix-triage-issue-dispatch-docs/,
  Fixes: #735)

### Fixed
- `uf setup` DevPod now falls back to binary download from GitHub
  Releases when Homebrew is absent, gated by `--yes` flag or
  interactive terminal (#268)
- `uf setup` auto mode now falls back to `dnf install`
  for Podman and curl installer for Ollama when Homebrew
  is absent on Fedora/RHEL (#268)
- Doctor hints now show `dnf install` commands on Fedora
  systems instead of `brew install`
- Fixed `genericInstallCmd("replicator")` returning
  `brew install` in the no-package-manager codepath
- `uf setup` auto mode now falls back to native package
  managers and `go install` when Homebrew is absent.
  Previously, 4 companion tools (Gaze, Replicator, Dewey,
  GitHub CLI) were skipped with download-link hints on
  Fedora/RHEL. Fallback chain: Homebrew -> dnf -> go install
  -> skip. Added `resolveMethod()` and `installViaGo()`
  helpers. `UF_PACKAGE_MANAGER=dnf` now forces the dnf
  install path. Fixes #214.
  (Spec: openspec/changes/setup-auto-native-fallback/)
- accept-variantless-parent-model: review-dispatch finalization
  (used by `/uf.review-pr`, `/uf.review-council`, and
  `/uf.unleash` code review) now accepts successful host and
  host-resolved advisor runs whose parent session model
  legitimately carries no variant (e.g.
  `enmaas/rits/zai-org/glm-5-3`); `validateRunModel` rejects
  such runs only when `resolved_parent_model` is null, matching
  the persistence layer's null-sanctioned
  `resolved_parent_variant`. Previously both fields were
  required, fail-closing real dispatches with "requires
  resolved parent model and variant" and an INCONCLUSIVE
  verdict (observed on unbound-force/dewey PR #135). Scaffold
  mirror synced byte-identical; finalize error-boundary tests
  cover null-model rejection and null-variant acceptance for
  both run sources. Documentation gate filed as in-repo
  issue #891 and unbound-force/website#360. (Spec:
  openspec/changes/accept-variantless-parent-model/)
- host-fallback-provenance: review-dispatch host-fallback runs --
  agents planned with `source: "host"` because they appear in
  neither `runs[<mode>]` nor `advisor[<mode>]` of
  `.uf/review-matrix.yaml` -- are finalizable again.
  `executeDispatchRun` gains a `source === "host"` model-resolution
  branch symmetric with the advisor host-model inheritance (#693):
  a host-source run without a direct model bypass resolves the
  parent session's active model via the shared `resolveHostModel()`,
  executes on it regardless of any configured profile model (the
  silent `tier ?? "standard"` default is unreachable for host
  entries), and persists the RD-FR-008 host-run provenance the
  finalizer already enforced -- `requested_model`, `provider`,
  `model_id`, and `variant` null, `resolved_parent_model` non-null.
  Previously the dispatcher recorded advisor-shaped provenance for
  host runs when a profile model was configured, or failed them
  early with non-retryable `tier_model_unavailable` when none was,
  so `consolidate_dispatch` with provenance rejected every such run
  with four validation defects and the orchestrating commands fail
  closed INCONCLUSIVE despite successful native verdicts (9 of 12
  bulk `/uf.triage-issue` dispatches in unbound-force/gaze,
  2026-11-01). Host resolution failure now fails the run with
  retryable, sanitized `host_model_unavailable` (abort signal ->
  `cancelled`); because the failure is a pre-execution early exit
  with no run file, `retryable` means caller re-invocation only --
  nothing for `redispatch_failed_runs` (DR-FR-002) to target. No
  finalizer, planner, or schema changes; the `advisor[<mode>]` list
  remains the sanctioned mechanism for pinning a persona to a
  profile model. Byte-identical scaffold mirror; host-source
  resolution coverage added to the dispatch-agent-run,
  dispatch-review-runs, consolidate-dispatch, and dispatch-recovery
  suites. Documentation gate filed as in-repo issue #913 and
  unbound-force/website#368; structural-vs-transient failure-class
  follow-up filed as #914. (Spec:
  openspec/changes/host-fallback-provenance/, Fixes: #901)
- finalize-review-dispatch-rejects-success: verified issue #1010's
  repro against main. The fix from PR #898 (commit e974e9e2) is an
  ancestor of the verified branch; validateRunModel rejects
  successful host and host-resolved advisor runs only when
  resolved_parent_model is null, never for a missing variant.
  Regression coverage pins the contract: null-variant acceptance
  for host and host-resolved advisor runs in the finalize
  error-boundary suite, and variant-less finalization in the
  consolidate-dispatch suite (all 171 tests green). Issue closed
  by this verification. (Spec:
  openspec/changes/accept-variantless-parent-model/, Fixes: #1010)

## Recent Changes

- 036-subtool-error-reporting: Show actual error output from sub-tool failures in `uf init` and `uf setup`. Captures `CombinedOutput()` at all `ExecCmd` call sites, adds `TruncateOutput` helper (20-line threshold) in `internal/textutil`, decomposes `printSummary`/`printStepResult` to fix CRAP regressions. 22 new tests. Fixes #215.
- opsx/setup-sandbox-tools: Added Podman and DevPod to `uf setup` (13→16 steps) and `uf doctor`. Setup installs Podman via Homebrew with macOS Podman machine initialization (best-effort, with timeout via gtimeout/timeout fallback), installs DevPod via Homebrew, and configures the DevPod Podman provider alias (`devpod provider add docker --name podman -o DOCKER_PATH=podman`). Corrected DevPod provider option from `DOCKER_COMMAND` to `DOCKER_PATH` across setup, doctor, and spec artifacts. Doctor adds conditional DevPod check group (only when DevPod is detected): binary presence, version >= 0.5.0, podman provider registration, and `.devcontainer/devcontainer.json` existence. Podman doctor checks: version >= 4.3, runtime health via `podman info` (platform-aware), and Docker-to-Podman shim detection. Refactored setup step dispatch from 16 repetitive if/else blocks to data-driven `stepDef` slice with `executeSteps()` loop (CRAP 32 → 2). Added `hasProvider()` helper with exact first-column name matching for provider detection. Added `podmanMachineInit()` with `initMachineWithTimeout()` helper for macOS post-install (tries gtimeout, timeout, then no-timeout fallback). 6 new doctor tests, 12 new setup tests. Modified files: `internal/setup/setup.go`, `internal/setup/setup_test.go`, `internal/doctor/checks.go`, `internal/doctor/doctor.go`, `internal/doctor/doctor_test.go`, `internal/doctor/environ.go`. Website issue: unbound-force/website#121.
- opsx/sandbox-ide-flag: Added `--ide` flag to `uf sandbox create` and `uf sandbox start` for DevPod IDE selection (none, vscode, openvscode, fleet, jupyternotebook, cursor). Default `"none"` preserves backward compatibility. IDE resolution chain: CLI flag > `UF_SANDBOX_IDE` env var > `.uf/config.yaml` `sandbox.ide` > default. Added `validateIDE()` with strict allowlist validation. Added `waitForHealth()` with exponential backoff (500ms-5s, 60s timeout) to DevPod Start for health check polling after resume. Added `postStartCommand` to devcontainer.json template for OpenCode server auto-start. Fixed `Attach()` to detect persistent workspaces via `isPersistentWorkspace()` before ephemeral fallback. Fixed `Destroy()` to handle ephemeral cleanup directly when no persistent workspace exists. Added IDE field to unified config (`merge()`, `Defaults()`, `IsEmpty()`, `applyEnvOverrides()`). Fixed DevPod tunnel error suppression via status-based detection (D12). Added SSH fallback to start OpenCode serve when postStartCommand didn't run (D13). Replaced fmt.Fscanln with bufio.Scanner for destroy confirmation (D14). Added HealthCheckTimeout to Options for DI-based test injection. OS-aware devcontainer generation (D15): macOS uses `--userns=keep-id:uid=1000,gid=1000` for Podman VM UID mapping, Linux uses plain `--userns=keep-id` to avoid subuid range conflicts on container restart. `.devcontainer/` gitignored — generated per-user by `uf sandbox init`, no longer deployed by `uf init`. `json.NewEncoder` with `SetEscapeHTML(false)` preserves shell characters (`>`, `&`) in `postStartCommand`. Deleted orphaned root `.devcontainer.json`. 25+ new tests (including OS-aware devcontainerRunArgs, shell char preservation). Website issue: unbound-force/website#120. Modified files: `internal/sandbox/sandbox.go`, `internal/sandbox/devpod.go`, `internal/sandbox/config.go`, `internal/sandbox/workspace.go`, `internal/sandbox/sandbox_test.go`, `internal/config/config.go`, `internal/config/template.go`, `internal/scaffold/assets/devcontainer/devcontainer.json`, `internal/scaffold/scaffold.go`, `internal/scaffold/scaffold_test.go`, `.gitignore`, `cmd/unbound-force/sandbox.go`, `cmd/unbound-force/sandbox_test.go`, `cmd/unbound-force/main_test.go`.
- opsx/documentation-overhaul: Comprehensive documentation reorganization and expansion. Moved `USAGE.md` to `docs/usage.md` (expanded from ~60% to ~95% command coverage, added 18 missing slash commands to quick reference). Moved `unbound-force.md` to `docs/heroes.md` (renamed, fixed typos, added per-hero implemented-vs-planned capability markers). Created `docs/architecture.md` (ecosystem overview with ASCII diagrams, component relationships, specification pipelines, knowledge layer, convention packs, artifact flow, configuration). Created `docs/cli-reference.md` (full `uf` and `mutimind` command trees with flags and examples). Created `docs/configuration.md` (`.uf/config.yaml` guide with all 7 sections, hierarchy, and common scenarios). Fixed README.md factual errors (spec count 16 → 35, colon syntax `/opsx:propose` → `/opsx-propose`, expanded Repository Contents). Fixed QUICKSTART.md incomplete `git add`, added scaffolding summary, gateway/config/sandbox mentions. Fixed AGENTS.md project structure (added 5 missing internal packages, fixed spec count 001-018 → 001-035, added docs/ entry). Updated 3 agent files and 1 command file (plus 4 scaffold asset copies) to reference `docs/heroes.md` instead of `unbound-force.md`. No Go source changes. 6 task groups and 16 tasks completed.
- opsx/finale-pr-approval: Added user confirmation step to `/finale` Step 5 for PR title and body before creation. The confirmation mirrors Step 3's existing commit message approval pattern: show proposed content, ask "Approve, edit, or provide your own?" Added guardrail "NEVER create a PR without user approval of the title and body." Synced scaffold asset. No Go code changes. Closes #156.
- fix/finale-fork-detection: Enhanced `/finale` with fork detection. When a fork is detected via `gh repo view --json isFork,parent`, the user is asked whether to target the upstream parent or their fork's main before creating a PR. Website issue: unbound-force/website#117.
- fix/remove-mxf-setup-doctor: Removed dead `mxf` binary references from `uf setup` and `uf doctor`. Removed `installMxF()` function and setup step (14→13 steps, renumbered). Removed `mxf` from `coreTools` in doctor checks. Removed dead `mxf` switch cases from `homebrewInstallCmd` and `genericInstallCmd`. Cleaned 2 test functions and `mxf` from LookPath stubs in 5 other tests. Mx F hero availability check (agent file detection) is unaffected. Closes #160. PR #170.
- opsx/release-automation: Redesigned release pipeline from 10 manual steps to one-click workflow_dispatch trigger. Added preflight validation (semver format, tag uniqueness, semver ordering, CI status verification, unreleased commit detection) and automated tag creation. Added SBOM generation (Syft) and Cosign keyless signing to `.goreleaser.yaml`. Added Fedora packaging via Packit (`.packit.yaml`) targeting rawhide, f44, f43 with COPR builds on PRs and automated dist-git proposals on release. Created `unbound-force.spec` following Fedora Packaging Guidelines with `rpmlint`-clean validation. Created `docs/RELEASE_PROCESS.md` with trigger instructions, automation description, cadence, supply chain verification, rollback procedures, and Fedora packaging overview. Added `.fmf/version` for Testing Farm metadata. Updated AGENTS.md project structure and CI workflow table. Cleaned up orphaned draft releases (v0.13.0, v0.4.1). No Go code changes. Modified files: `.github/workflows/release.yml`, `.goreleaser.yaml`, `AGENTS.md`. New files: `.packit.yaml`, `unbound-force.spec`, `.fmf/version`, `docs/RELEASE_PROCESS.md`. 6 task groups and 22 tasks completed.
- fix/scaffold-mcp-skip: Fixed `uf init` ignoring `setup.tools.*.method: skip` in `.uf/config.yaml`. Tools configured as "skip" no longer get MCP entries added to `opencode.json` even when the binary is in PATH. Added 3 new tests for skip behavior.
- docs/commit-scope-rule: Added commit scope behavioral rule to AGENTS.md requiring explicit file staging on feature branches. Tooling scaffolds and unrelated fixes MUST go on separate branches.
- fix/scaffold-bridge-file-drift: Fixed bridge file staleness in scaffold engine. When a managed block is present but its content is stale, `updateBridgeFile` now replaces the block instead of skipping it. Updated CRAP baseline for scaffold refactoring. PR #168.
- fix/skill-to-skills-path: Normalized `skill/` to `skills/` in scaffold assets to match the canonical OpenCode directory convention. PR #167.
- opsx/commands-dir-migration: Migrated `.opencode/command/` to `.opencode/commands/` to align with OpenCode's canonical directory naming. Fixed printf `%s` pattern in hero contract script (SC2059). Suppressed errcheck lint for intentionally-ignored `os.Remove` calls. PR #164.
- opsx/agent-brief-consolidation: Consolidated AGENTS.md ownership into `/agent-brief` command and compressed AGENTS.md from ~983 to ~227 lines (~77% reduction). Externalized Recent Changes to CHANGELOG.md. Removed Active Technologies and Constitution summary sections (redundant with go.mod and constitution.md). Compressed 6 multi-paragraph governance subsections into 8 one-line RFC-style rules in Behavioral Rules. Removed `/uf-init` Step 9 (AGENTS.md behavioral guidance injection) -- governance blocks now embedded as verbatim templates in `/agent-brief`. Restructured `/agent-brief` from 11-section Tier taxonomy to flat 10-section model with conditional governance templates. Redirected 6 Divisor agents (Guard, Curator, Scribe, Herald, Envoy, Architect) from AGENTS.md Recent Changes to CHANGELOG.md. Updated `update-agent-context.sh` to target CHANGELOG.md and removed Active Technologies logic. Updated agent-file-template.md. Synced 8 scaffold assets. Updated `TestUFInitAsset_GuidanceBlockPresence` to `TestAgentBriefAsset_GovernanceBlockPresence`. No new Go dependencies. 7 task groups and 22 tasks completed.
- 035-openspec-parallel-markers: Added `[P]` parallel marker support to OpenSpec task template and schema instructions. Updated `openspec/schemas/unbound-force/templates/tasks.md` with `[P]` marker examples (sequential + parallel tasks in same group) and an HTML comment explaining the convention. Updated `openspec/schemas/unbound-force/schema.yaml` tasks instruction to guide the LLM on when to add `[P]` (different files, no dependencies) and when not to (same file). Added "Parallel Task Markers" subsection to AGENTS.md documenting the alignment between Speckit and OpenSpec task formats. No Go code changes. Closes #153.
- opsx/sandbox-uid-mapping: Fixed rootless Podman UID mismatch that broke `uf sandbox` direct mode and git operations on both macOS and Linux. Added `--userns=keep-id:uid=1000,gid=1000` to all `podman run` invocations via shared `uidMappingArgs()` helper (both `buildRunArgs()` and `buildPersistentRunArgs()`). Added macOS Podman machine UID probe using `busybox:latest` with `--entrypoint stat` override — fails with actionable error when virtiofs doesn't map UIDs correctly. Added `--uidmap` CLI flag as escape hatch for macOS users whose Podman machine can't be reconfigured (explicit `--uidmap`/`--gidmap` mapping). Added `Platform *PlatformConfig` injection field for cross-platform testability. Added `parsePodmanVersion()` enforcing Podman >= 4.3 at runtime. Added `isRootlessPodman()` guard rejecting `--uidmap` under rootful Podman (privilege escalation prevention). Added post-copy `chown -R dev:dev /workspace` in `PodmanBackend.Create()`. New `UIDMap` field in `Options`, `SandboxConfig`, and CLI flags. Added 21 new test functions, fixed 8 existing tests. Modified files: `internal/sandbox/config.go`, `internal/sandbox/podman.go`, `internal/sandbox/detect.go`, `internal/sandbox/sandbox.go`, `internal/sandbox/sandbox_test.go`, `internal/config/config.go`, `internal/config/config_test.go`, `cmd/unbound-force/sandbox.go`, `cmd/unbound-force/sandbox_test.go`. No new dependencies. 9 task groups and 50 tasks completed.
- opsx/gateway-token-refresh-fix: Fixed silent token expiry failures in the gateway's Vertex AI and Bedrock providers. Added token/credential expiry tracking (`tokenExpiry time.Time` on `VertexProvider`, `credExpiry time.Time` on `BedrockProvider`) with 55-minute/50-minute safety margins. When a background refresh fails, the stored token/credentials are now cleared atomically under the write lock, causing `PrepareRequest` to return a clear "Re-authenticate" error instead of silently forwarding stale credentials that Vertex rejects with `ACCESS_TOKEN_TYPE_UNSUPPORTED`. Added proactive refresh in `PrepareRequest` — when a token is within 5 minutes of expiry, a synchronous refresh is attempted with `sync.Mutex.TryLock()` deduplication to prevent thundering herd. Detached gateway child process now redirects stdout/stderr to `.uf/gateway.log` (0600 permissions) instead of discarding logs. `uf gateway status` displays the log file path. Named constants extracted (`vertexTokenLifetime`, `proactiveRefreshWindow`, `bedrockCredLifetime`). Added 14 new test functions including regression test (`TestVertexPrepareRequest_StaleTokenRegression` per TC-006), concurrent deduplication test with `sync.WaitGroup` barrier and `atomic.Int32` counter, and foreground negative case. Updated 8 existing test call sites. Synced 18 pre-existing scaffold asset drifts. Modified files: `internal/gateway/provider.go`, `internal/gateway/gateway.go`, `internal/gateway/gateway_test.go`. No new dependencies. 7 task groups and 42 tasks completed.
- opsx/review-pr-reliability: Fixed 6 reliability issues in `/review-pr` command that caused 12 wasted tool calls and an incomplete review during PR #139. Added argument-first parsing gate (prevents auto-detection when PR number provided), execution mode check in Step 0 (stops early when local tools can't run in plan/read-only mode), mandatory CI coverage matrix in Step 4 (makes CI→local tool dedup decision visible and auditable), save-and-navigate diff handling in Step 5 (replaces nonexistent `gh pr diff -- <path>` file-filter syntax with concrete temp-file technique), GitHub API guidance for PR branch file access (replaces failing `git show`/`git fetch` with `gh api`), and PR-introduced spec detection in Step 6 (finds specs in the PR's changed file list when not on base branch). Fixed pre-existing step numbering issue in Step 10. Modified files: `.opencode/command/review-pr.md`, `internal/scaffold/assets/opencode/command/review-pr.md`, `AGENTS.md`. No Go code changes. 8 task groups and 28 tasks completed.
- opsx/review-pr-enhancements: Enhanced `/review-pr` command with 5 improvements. Added PR walkthrough section (file-by-file change summary with path-based focus classification in Walkthrough table). Added GitHub suggestion blocks for one-click fixable code suggestions (triple-backtick `suggestion` syntax, restricted to literal replacements, no security control removal). Added built-in path-based review focus heuristics (7 categories: test-quality, cli-ux, security, documentation, ci-cd, dependencies, standard) applied as additive context during AI review. Added issue linking that parses `Fixes/Closes/Resolves #N` from PR body, fetches issue details (max 5, same-repo only, 2000-char truncation), extracts acceptance criteria, and validates coverage during alignment check. Added verdict-aligned review posting as single GitHub API call with correct APPROVE/REQUEST_CHANGES/COMMENT event type, graceful fallback to COMMENT on permission failures, explicit "approve" text required for APPROVE verdicts, AI-generated label in review body, and `change-verdict` option in confirmation prompt. Modified files: `.opencode/command/review-pr.md`, `internal/scaffold/assets/opencode/command/review-pr.md` (scaffold sync), `AGENTS.md` (PR Review section + Recent Changes). No Go code changes. All tasks completed.
- opsx/review-pr-command: Added `/review-pr` scaffold command for post-PR GitHub review. Single-agent, token-lean command adapted from org-infra's `review_pr.md` with standardization deltas: kebab-case naming, optional PR number with auto-detection, generic constitution reference, convention pack awareness with graceful degradation, severity pack integration, shell injection mitigations (`--body-file`, JSON input files, branch-name sanitization). Fetches CI check results with causality analysis (PR-caused vs pre-existing), runs local deterministic tools, performs AI review (alignment, security, constitution compliance), offers fix branches for pre-existing CI failures (with dirty-tree guard, user confirmation, collision handling), and offers in-line PR comments (15-comment cap, human confirmation gate). Requires `gh` CLI. New files: `.opencode/command/review-pr.md`, `internal/scaffold/assets/opencode/command/review-pr.md`. Modified files: `internal/scaffold/scaffold_test.go` (expectedAssetPaths 7→8 commands), `cmd/unbound-force/main_test.go` (file count 34→35), `AGENTS.md` (project structure + PR Review section). No Go logic changes. All tasks completed.
- opsx/agent-brief-command: Added `/agent-brief` slash command for AGENTS.md lifecycle management (create, audit, improve). The command auto-detects mode: creates AGENTS.md from project analysis when none exists (hybrid template + LLM approach filling Tier 1 sections from go.mod/package.json, Makefile, CI config, README), or audits existing files against a context-sensitive section taxonomy with scoring (Excellent/Strong/Adequate/Weak/Missing). Context-sensitive Tier 1C sections (Constitution, Spec Framework) are generated or checked only when `.specify/memory/constitution.md`, `specs/`, or `openspec/` are detected. Cross-framework governance bridge check verifies the constitution is stated as governing both Speckit and OpenSpec when both frameworks exist. Bridge file handling ensures CLAUDE.md (`@AGENTS.md` import) and .cursorrules exist. New "Agent Context" doctor check group replaces the single AGENTS.md existence check with 12 deterministic structural checks: file existence, 5 Tier 1 section headers (Project Overview, Build Commands, Project Structure, Code Conventions, Technology Stack), build section code blocks, line count (warn >300), constitution reference (context-sensitive), spec framework description (context-sensitive), CLAUDE.md bridge, .cursorrules bridge. InstallHint changed from "Run: uf init" to "Run: /agent-brief in OpenCode". Scaffold asset distributed via `uf init`. New file: `.opencode/command/agent-brief.md`. Modified files: `internal/doctor/checks.go`, `internal/doctor/doctor.go`, `internal/doctor/doctor_test.go`, `internal/scaffold/scaffold_test.go`. Added 12 new doctor test functions and updated 3 existing tests. All 7 task groups and 51 tasks completed.
- opsx/unified-config: Created `internal/config/` package with unified `Config` struct covering 7 sections (setup, scaffold, embedding, sandbox, gateway, doctor, workflow) and layered `Load()` function (user `~/.config/uf/config.yaml` > repo `.uf/config.yaml` > env vars). Added `uf config` command group with 3 subcommands: `init` (creates/updates `.uf/config.yaml` with commented template), `show` (displays merged config as YAML), `validate` (schema validation with actionable error messages). Added `github.com/goccy/go-yaml` dependency (replacing archived `gopkg.in/yaml.v3` for new code). Setup integration: config-driven `package_manager`, `skip` list, per-tool install methods, embedding model from config. Scaffold integration: removed `workflowConfigContent` constant, config-based language selection via `scaffold.language` field. Gateway integration: config-driven `port` and `provider` defaults. Agent model cleanup: removed hardcoded `model` frontmatter from 24 agent files (12 live + 12 scaffold copies). Absorbs `.uf/sandbox.yaml` into unified config with backward-compatible fallback. Go 1.24+ (CLI), `github.com/goccy/go-yaml` (YAML parsing). All tasks completed.
- opsx/gateway-global-region-error: Replaced silent `"global"` → `"us-east5"` region fallback in `newVertexProvider()` with a clear, actionable error. When `VERTEX_LOCATION` or `CLOUD_ML_REGION` resolves to `"global"`, the gateway now returns an error at startup explaining that Vertex AI `rawPredict`/`streamRawPredict` requires a specific regional endpoint and recommending `ANTHROPIC_VERTEX_REGION` as the override. Changed `newVertexProvider()` signature from `*VertexProvider` to `(*VertexProvider, error)`, propagated through `DetectProvider()` and `NewProviderByName()`. Preserved `"us-east5"` default for the empty-region case. Added 6 new test functions. Updated 3 existing test call sites. Modified files: `internal/gateway/provider.go`, `internal/gateway/gateway_test.go`. No new dependencies. 16 tasks completed.
- 034-gateway-vertex-translation: Extended `uf gateway` Vertex provider with full request/response translation. Request body transformation: removes `model` field (Vertex uses URL path), injects `anthropic_version: "vertex-2023-10-16"` if absent, preserves existing `anthropic_version`, updates `Content-Length` after body modification. Streaming endpoint detection: selects `streamRawPredict` when `"stream": true`, `rawPredict` otherwise (`count_tokens` always uses `rawPredict`). Header stripping: removes `anthropic-beta` and `anthropic-version` HTTP headers before forwarding to Vertex. SSE response filtering: created `internal/gateway/sse.go` with `sseFilterReader` that drops `vertex_event` and `ping` SSE events from Vertex streaming responses. Synthetic model catalog at `/v1/models`. New file: `internal/gateway/sse.go`. Modified files: `internal/gateway/provider.go`, `internal/gateway/gateway.go`, `internal/gateway/gateway_test.go`. All stdlib. All 5 user stories and 65 tasks completed.
- opsx/quickstart-usage-docs: Created QUICKSTART.md and USAGE.md onboarding documentation. No Go code changes -- documentation only. 29 tasks completed.
- 033-gateway-command: Added `uf gateway` command with 3 subcommands (`start`, `stop`, `status`) for LLM reverse proxy gateway. Created new `internal/gateway/` package. Three provider implementations: AnthropicProvider, VertexProvider, BedrockProvider. All 5 user stories and 87 tasks completed.
- 031-unleash-openspec: Extended `/unleash` command to support OpenSpec (`opsx/*`) branches alongside existing Speckit (`NNN-*`) branches. No Go code changes. All 4 user stories and 17 tasks completed.
- 029-sandbox-cde-lifecycle: Extended `internal/sandbox/` with persistent workspace lifecycle and CDE backend. All 4 user stories and 111 tasks completed.
- opsx/workflow-phase-boundaries: Added workflow phase boundary enforcement. 27 tasks completed.
- 028-sandbox-command: Added `uf sandbox` command with 5 subcommands. All 4 user stories and 87 tasks completed.
- 027-externalize-tool-init: Externalized Speckit, OpenSpec, and Gaze initialization from embedded scaffold assets to CLI delegation. All 4 user stories and 41 tasks completed.
- 026-documentation-curation: Added The Curator Divisor agent. All 4 user stories and 38 tasks completed.
- opsx/gitignore-init: Added `ensureGitignore()` to scaffold engine. 9 tasks completed.
- 025-uf-directory-convention: Unified all tool workspace directories under `.uf/`. All 5 user stories and 79 tasks completed.
- opsx/gatekeeping-protection: Added gatekeeping value protection rules. 13 tasks completed.
- opsx/divisor-content-agents: Added 3 content-creation Divisor agents (Scribe, Herald, Envoy). 18 tasks completed.
- 024-replicator-migration: Replaced Node.js Swarm plugin with Replicator Go binary. All 4 user stories and 63 tasks completed.
- 023-doctor-setup-dewey: Updated `uf doctor` and `uf setup` for Dewey unified memory. All 3 user stories and 38 tasks completed.
- 022-hivemind-dewey-migration: Migrated all Hivemind tool references to Dewey equivalents. All 5 user stories and 29 tasks completed.
- 020-dewey-knowledge-retrieval: Added Dewey knowledge retrieval behavioral instructions across the agent ecosystem. All 5 user stories and 22 tasks completed.
- 019-divisor-council-refinement: Refined the Divisor Council review system. All 6 user stories and 56 tasks completed.
- 018-unleash-command: Created `/unleash` autonomous Speckit pipeline command. All 6 user stories and 31 tasks completed.
- 017-init-opencode-config: Moved `opencode.json` management from `uf setup` to `uf init`. All 4 user stories and 37 tasks completed.
- 016-autonomous-define: Enabled autonomous define stage. All 5 user stories and 28 tasks completed.
- setup-init-full-stack: Extended `uf setup` to install ALL ecosystem tools. 43 tasks completed.
- 015-dewey-integration: Integrated Dewey as the semantic knowledge layer. All 5 user stories and 40 tasks completed.
- 013-binary-rename: Renamed CLI binary from `unbound` to `unbound-force` with `uf` alias. All 5 user stories and 35 tasks completed.
- 012-swarm-delegation: Added swarm delegation workflow. All 4 user stories and 42 tasks completed.
- 011-doctor-setup: Implemented Doctor and Setup commands. All 5 user stories and 79 tasks completed.
- 009-shared-data-model: Implemented shared data model. All 5 user stories and 20 tasks completed.
- 008-swarm-orchestration: Implemented swarm orchestration engine. All 5 user stories and 31 tasks completed.
- 007-mx-f-architecture: Implemented Mx F Manager hero. All 6 user stories and 68 tasks completed.
- 006-cobalt-crush-architecture: Implemented Cobalt-Crush Developer persona.
- 005-the-divisor-architecture: Implemented The Divisor PR Reviewer Council. All 5 user stories and 44 tasks completed.
- graphthulhu-homebrew-distribution: Added graphthulhu as Homebrew cask dependency.
- 004-muti-mind-architecture: Implemented Muti-Mind backend CLI and OpenCode agent.
- 003-specification-framework: Implemented unified two-tier specification framework. All 8 user stories and 67 tasks completed.
- 010-knowledge-graph-integration: Implemented knowledge graph integration. All 5 user stories verified.
- 002-hero-interface-contract: Completed spec implementation. All FRs and SCs validated.
- 001-org-constitution: Completed spec implementation -- constitution ratified v1.0.0.
- 001-org-constitution: Ratified org constitution v1.0.0 with three principles.
- Specs 001-009: Added architectural design specs for all heroes and cross-cutting concerns.
