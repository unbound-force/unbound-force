<!-- capability: review-dispatch
     change: port-review-dispatch-v1-v2
     originating_issue: 1853
     Port review-dispatch to one package on
     v1+v2 with dual entry, shared cores, v2
     executor + watchdog wiring, Bun gh/gh-spawn
     verification, temperature carriage, additive
     dispatch-artifact schema bump (OpenCode
     version), scaffold mirror, and v2 test+load
     coverage.
     -->

Requirement numbering: this change allocates
UF-FR-013 through UF-FR-020 for the
review-dispatch v2 port. No prior
`review-dispatch` capability exists at
`openspec/specs/`, so all requirements are ADDED.
The uf-finale port (UF-FR-001..006) and
uf-workflow port (UF-FR-007..012) own the sibling
sequence; future review-dispatch ports MUST
continue from UF-FR-021 and MUST NOT reuse these
ids. Sibling capabilities (ci CI-FR-*, graphthulhu,
review-council, etc.) live in their own deltas.

Prerequisites consumed from strategic spec 039 (not
delivered by this change), per FR-008 and FR-015:

- 039 FR-008 (port order): the ports run one at a
  time; invoke-agent (PR #1702), uf-finale (#1851),
  and uf-workflow (#1852) have landed, and the CI v2
  leg (#800) landed before uf-finale. The full
  council run on v2 (#1858) deliberately waits for
  this port and is out of scope.
- 039 FR-015 (tooling isolation): every local v2
  verification this change performs (tasks 1.3, 3.2,
  3.3) runs in the isolated-prefix environment with
  dedicated XDG dirs — the `plugin-tests-v2` pattern
  — never as `opencode` on PATH or in a v1 user's
  default XDG directories.

## ADDED Requirements

### Requirement: Dual Entry From One Package

**ID: UF-FR-013**

The ported `.opencode/plugins/review-dispatch/
index.ts` MUST export
`{ ...Plugin.define({ id: "review-dispatch", setup:
setupV2 }), server() }` from a single package.
`Plugin.define` MUST come from `@opencode/plugin`
2.6.6 and `server()` from `@opencode-ai/plugin`
1.19.0. v1 (>= 1.18.29) MUST read `server()`; v2
MUST read `define`+`setup`. The module MUST
compile and load on both majors without
conditional file selection.

#### Scenario: v1 loads server entry

- **GIVEN** OpenCode v1 (pinned 1.19.0)
- **WHEN** the plugin is loaded via `server()`
- **THEN** all 20 `review-dispatch` tools MUST be
  registered with their v1 `tool()` descriptors

#### Scenario: v2 loads define+setup entry

- **GIVEN** OpenCode v2 (pinned per FR-012, 2.6.6
  at this change's landing)
- **WHEN** the plugin is loaded via
  `Plugin.define`+`setup`
- **THEN** all 20 tools MUST be registered with
  their v2 descriptors and no `server()` call MUST
  be required

#### Scenario: Single package builds on both majors

- **GIVEN** the single source file
- **WHEN** `npm install` runs under either major
- **THEN** `tsc --noEmit` or `vitest` MUST pass
  without branching the file per major

### Requirement: Shared Cores With Thin Adapters

**ID: UF-FR-014**

Each of the 20 tools MUST share one zod 4 schema
(with `describe()`) and one core function that
returns the discriminated `ToolResult` envelope
(`status: "ok" | "error"`). The v1 adapter MUST be
`tool({ description, args: ZodSchema, execute })`
returning `{ output: JSON.stringify(envelope) }`.
The v2 adapter MUST be `ctx.tool.transform` (or
`ctx.tools` per pinned v2 types) with
`input: z.toJSONSchema(ZodSchema)` returning
`{ content: JSON.stringify(envelope) }`. Tool
names, descriptions, and envelope shapes MUST be
identical on both majors.

#### Scenario: v1 and v2 return same envelope

- **GIVEN** the same tool inputs
- **WHEN** executed via the v1 adapter and via the
  v2 adapter (with `directory` captured at `setup`)
- **THEN** the JSON envelope (`status`, `data`,
  error message) MUST be byte-equivalent aside
  from the `output` vs `content` wrapper key

#### Scenario: Zod schema is single source

- **GIVEN** a tool's args definition
- **WHEN** the file is inspected
- **THEN** there MUST be exactly one zod schema
  object per tool; JSON Schema MUST be derived via
  `z.toJSONSchema()`, not hand-authored

#### Scenario: Tool count preserved

- **GIVEN** the ported plugin on either major
- **WHEN** the tool list is enumerated
- **THEN** 20 tools MUST be present with unchanged
  ids

### Requirement: Runtime-Agnostic Lib Refactor For Review-Dispatch Surface

**ID: UF-FR-015**

Where the review-dispatch port needs more than
what prior ports already genericized in
`.opencode/lib/`, the change MUST extract that
surface into shared, runtime-agnostic modules with
runtime-agnostic contracts (pure parsing,
validation, consolidation scoring, envelope
rendering, timeout budgeting). Prior ports already
landed `agent-executor-v2`,
`executor-watchdog.ts`, `run-timeout.ts`,
delegation-budget, review-diff manifest/probe, and
`review-dispatch-artifact.ts`. This requirement
covers only the remaining review-dispatch-specific
surface — 20-tool cores, gh-CLI call seams, model-
matrix temperature integration, and any probe/gh-
spawn helpers needed for this plugin — that would
otherwise duplicate logic between the v1 and v2
adapters.

#### Scenario: No duplication between adapters

- **GIVEN** a review-dispatch tool's business logic
- **WHEN** the ported file is inspected
- **THEN** the logic MUST live in one shared core
  function called by both adapters; no behavioral
  copy MUST exist outside the thin wrapper

#### Scenario: Suites run with no real runtime

- **GIVEN** `make plugin-test` with fakes for
  `gh`/`Bun.spawn`, filesystem, and model-matrix
- **WHEN** the lib modules are exercised
- **THEN** they MUST pass without a real OpenCode
  binary present on either path

#### Scenario: Existing v1 tests unchanged

- **GIVEN** the pre-port v1 test suite
- **WHEN** the lib refactor lands
- **THEN** all v1 tests MUST still pass with no
  assertion changes beyond mechanical import-path
  moves

### Requirement: V2 Executor and Watchdog Wiring For Review-Dispatch

**ID: UF-FR-016**

Review-dispatch's `agent-executor` dispatch path
(fan-out via `dispatch_agent_run`, per-agent
`agent-executor` runs, `wait`+`context` reads,
consolidation, lesson proposals, and model-matrix
provider/model resolution with timeout/idle/compaction
guards) MUST be wired to the already-present v2
executor plumbing (`agent-executor-v2`, shared
`executor-watchdog.ts`, `run-timeout.ts`,
delegation-budget). The port MUST NOT re-derive the
generic executor file (already landed); it MUST
make review-dispatch's call site v2-aware: v2's
`session.prompt` is non-blocking (read answer with
`wait` then `context`), an interrupted child ends
with `finish: "error"` / `error.type: "aborted"`
and `wait` does not throw so the executor MUST
check (`spike R7`), usage/cost come from the
assistant message (`cost`, `tokens`,
`model: { id, providerID, variant? }`), abort is
`session.interrupt({ sessionID, resume: false })`,
and the synthetic parent message a finished child
produces MUST NOT be read as a second answer.

#### Scenario: Dispatched agent completes on v2

- **GIVEN** a review-dispatch fan-out on the v2
  path
- **WHEN** each agent run completes
- **THEN** `consolidate_dispatch` MUST see the same
  findings/verdict/provenance/usage as on v1

#### Scenario: Interrupted child surfaces as error

- **GIVEN** a child session interrupted on v2
- **WHEN** `wait` resolves
- **THEN** the executor MUST surface an error with
  `finish: "error"` and report no cost/tokens
  (matching spike R7 semantics)

#### Scenario: Synthetic parent message not double-read

- **GIVEN** a finished child on v2
- **WHEN** the parent's transcript is read
- **THEN** the synthetic completion message MUST NOT
  be treated as a second answer

### Requirement: Dispatch Artifact Schema Additive Bump

**ID: UF-FR-017**

The dispatch artifact (payload persisted under
`.uf/artifacts/dispatch/` with
`schemas/review-dispatch/v*.schema.json` as its
contract, consumed by `read_dispatch_artifact`,
`consolidate_dispatch`, `cmd/field-outcomes`, and
the feedback-triage `dispatch_correlation_id` join)
MUST gain one additive payload field,
`opencode_version`: a string carrying the running
OpenCode version that produced the run (e.g.
"1.19.0", "2.6.6"; the leading integer identifies
the major), bumped by minor version 1.1.0 -> 1.2.0
as a new `schemas/review-dispatch/v1.2.0.schema.json`
beside the untouched `v1.1.0.schema.json`. The new
field MUST be optional on read so old readers ignore
it and old artifacts validate without it, and present
on write so outcomes can be split by version. The
schema, samples (`schemas/review-dispatch/samples/
v1.2.0/`), the schema README's version table, and the
scaffold mirror MUST ship alongside the ported plugin
in the same PR. The artifact MUST stay readable by
every existing consumer after the bump.

#### Scenario: Old consumer reads new artifact

- **GIVEN** a dispatch artifact written on the v2
  path with the version field
- **WHEN** an existing Go consumer
  (`read_dispatch_artifact`, field-outcomes) or the
  feedback-triage join reads it
- **THEN** parsing MUST succeed and the new field
  MUST be ignored

#### Scenario: Old artifact validates against new schema

- **GIVEN** a dispatch artifact written before this
  change
- **WHEN** validated against the new `v1.2.0`
  schema
- **THEN** validation MUST pass (new field not
  required)

#### Scenario: Cross-major round-trip preserves version

- **GIVEN** an artifact written on v2 with the
  version field present
- **WHEN** read on v1 (or vice versa)
- **THEN** re-serialization MUST preserve the
  version value

### Requirement: Bun/gh-CLI Surface Verification On Pinned V2

**ID: UF-FR-018**

Review-dispatch's subprocess surface — `Bun.spawn(
["gh", ...args])` argument-array calls (13 sites)
and the shared `Bun.YAML` parser
(`createBunYamlParser` in
`.opencode/lib/reviewer-manifest.ts`) — MUST keep
their existing shell-free argument-array form. Per
spike R7 / 039 FR-011, the v2 plugin runtime is Bun,
so `Bun.spawn` and `Bun.YAML` remain present and
MUST be verified (not replaced) on the pinned v2
binary. The PR description MUST record the probe run
(capturing version, stdout, and exit code) — the
same isolated-prefix probe uf-finale already proved
— against the v2 pin resolved at work start (039
FR-013 re-check). This is the Bun/shared-YAML
portion of that re-check; the temperature portion
lives in UF-FR-020 below.

#### Scenario: Gh CLI call works on v2

- **GIVEN** the pinned v2 binary and the ported
  plugin
- **WHEN** a tool that calls `gh` via `Bun.spawn`
  runs on v2
- **THEN** the gh subprocess MUST be spawned with
  the same argument array as on v1 and its stdout
  parsed identically

#### Scenario: Reviewer manifest parses on v2

- **GIVEN** a reviewer manifest YAML string
- **WHEN** parsed via `createBunYamlParser()` on v2
- **THEN** the parse result MUST match the v1 result

#### Scenario: Argument arrays are shell-free

- **GIVEN** the ported file
- **WHEN** all `Bun.spawn` call sites are inspected
- **THEN** each MUST pass an explicit argument array
  (no shell, no template literals, no `BunShell`)

### Requirement: Temperature Carriage On V2

**ID: UF-FR-019**

On v2, agent `temperature` MUST be carried to the
dispatched model request through either the `context`
session hook (threading temperature via per-session
options) or a model variant (e.g. `variant` mapped to
temperature by the host). The port MUST choose one
mechanism and MUST assert that the dispatched request
carries the expected temperature value. Existing agent
`temperature` frontmatter MUST keep working unchanged
on both majors — only the transport differs — and the
mechanism MUST be recorded alongside the per-tool
reachability proof (direct vs Code-Mode mediation per
039 FR-011).

#### Scenario: Temperature reaches dispatched request

- **GIVEN** an agent definition with `temperature: 0.7`
- **WHEN** review-dispatch fans out on v2
- **THEN** the underlying provider request MUST carry
  `temperature: 0.7` via the chosen mechanism (context
  hook or variant)

#### Scenario: Frontmatter unchanged

- **GIVEN** an agent frontmatter file with a
  `temperature` value
- **WHEN** loaded on v1 and on v2
- **THEN** the parsed temperature MUST be identical
  on both majors

#### Scenario: Temperature mechanism recorded

- **GIVEN** the pinned v2 and the ported plugin
- **WHEN** the reachability check runs
- **THEN** the PR description MUST record which
  mechanism (context hook or variant) carries
  temperature and that the request was observed to
  contain it

### Requirement: Scaffold Mirror And V2 Load Coverage

**ID: UF-FR-020**

In the same commit that touches
`.opencode/plugins/review-dispatch/index.ts`, the
change MUST overwrite
`internal/scaffold/assets/opencode/plugins/
review-dispatch/index.ts` byte-identical to the live
file and keep
`internal/scaffold/assets/opencode/package.json` with
the same `@opencode/plugin` 2.6.6 exact pin as
`.opencode/package.json` (re-verified at work start
per 039 FR-012 and named in the PR, with `npm view`
integrity and rollback-as-revert recorded per
Gatekeeping). Drift tests
(`internal/scaffold/*_test.go`) MUST fail on
divergence. After this port, the CI v2 leg
(`plugin-tests-v2`) MUST classify this plugin as
PORTED and assert every declared 20-tool name appears
in the v2 registration list; a missing tool MUST fail
the job. The v1 path MUST keep working unchanged:
`make plugin-test` and `make check` MUST pass, and the
94% statements coverage floor MUST hold on both majors.
All local v2 verification this change performs MUST
run in the isolated-prefix environment with dedicated
XDG dirs per 039 FR-015 (the `plugin-tests-v2`
pattern), never as `opencode` on PATH or in a v1
user's default XDG directories.
A full `/uf.review-council` run on the pinned v2
MUST succeed with provenance, usage, and model-mismatch
reporting intact (manual validation is enough here per
#1853; #1858 adds the CI council run).

#### Scenario: Live and scaffold files are byte-identical

- **GIVEN** the port's commit
- **WHEN** `internal/scaffold/assets/opencode/plugins/
  review-dispatch/index.ts` is compared to the live
  plugin file
- **THEN** the two MUST be byte-identical

#### Scenario: CI v2 leg classifies review-dispatch as ported

- **GIVEN** the ported plugin in the repo
- **WHEN** the CI v2 load probe runs
- **THEN** the probe MUST report `review-dispatch` as
  PORTED and list all 20 tool names

#### Scenario: Coverage floor still holds

- **GIVEN** the ported change
- **WHEN** `make plugin-test` runs under either major
- **THEN** the 94% statements / 85% branches floor
  MUST hold

#### Scenario: Council council on v2 with intact provenance

- **GIVEN** the pinned v2 binary and the ported plugin
- **WHEN** `/uf.review-council` runs end-to-end on v2
- **THEN** the run MUST finalize with provenance,
  usage, and model-mismatch reporting identical to v1

## MODIFIED Requirements

None. No prior `review-dispatch` capability exists
at `openspec/specs/`, so this change only ADDS.

Previously: N/A

## REMOVED Requirements

None. This change removes no capability.
