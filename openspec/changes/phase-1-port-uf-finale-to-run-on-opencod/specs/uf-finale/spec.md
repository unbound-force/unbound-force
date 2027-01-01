<!-- capability: uf-finale
     change: phase-1-port-uf-finale-to-run-on-opencod
     originating_issue: 1851
     Port uf-finale to one package on v1+v2 with dual
     entry, shared cores, verified Bun.spawn,
     scaffold mirror, and v2 test+load coverage.
     -->

Requirement numbering: this change allocates
UF-FR-001 through UF-FR-006 for the uf-finale
v2 port. No prior `uf-finale` capability exists
at `openspec/specs/`, so all requirements are
ADDED. Future uf-finale ports MUST continue the
sequence and MUST NOT reuse these ids. Sibling
capabilities (ci CI-FR-*, graphthulhu, etc.)
live in their own deltas.

## ADDED Requirements

### Requirement: Dual Entry From One Package

**ID: UF-FR-001**

The ported `.opencode/plugins/uf-finale/index.ts`
MUST export `{ ...Plugin.define({ id:
"uf-finale", setup: setupV2 }), server() }` from
a single package. `Plugin.define` MUST come from
`@opencode/plugin` 2.6.6 and `server()` from
`@opencode-ai/plugin` 1.19.0. v1 (>= 1.18.29)
MUST read `server()`; v2 MUST read
`define`+`setup`. The module MUST compile and load
on both majors without conditional file selection.

#### Scenario: v1 loads server entry

- **GIVEN** OpenCode v1 (pinned 1.19.0)
- **WHEN** the plugin is loaded via `server()`
- **THEN** all nine `uf_finale_*` tools MUST be
  registered with their v1 `tool()` descriptors

#### Scenario: v2 loads define+setup entry

- **GIVEN** OpenCode v2 (pinned per FR-012,
  2.6.6 at this change's landing)
- **WHEN** the plugin is loaded via
  `Plugin.define`+`setup`
- **THEN** all nine tools MUST be registered with
  their v2 descriptors and no `server()` call
  MUST be required

#### Scenario: Single package builds on both majors

- **GIVEN** the single source file
- **WHEN** `npm install` runs under either major
- **THEN** `tsc --noEmit` or `vitest` MUST pass
  without branching the file per major

### Requirement: Shared Cores With Thin Adapters

**ID: UF-FR-002**

Each of the nine tools MUST share one zod 4 schema
(with `describe()`) and one core function. The v1
adapter MUST be `tool({ description, args:
ZodSchema, execute })` returning
`{ output: JSON.stringify(envelope) }`. The v2
adapter MUST be `ctx.tool` (or `ctx.tools` per
pinned types) via `transform`/`register` with
`input: z.toJSONSchema(ZodSchema)` returning
`{ content: JSON.stringify(envelope) }`. The
envelope MUST remain the discriminated
`ToolResult` (`status: "ok" | "error"`). Tool
names, descriptions, and envelope shapes MUST be
identical on both majors.

#### Scenario: v1 and v2 return same envelope

- **GIVEN** the same tool inputs
- **WHEN** executed via the v1 adapter and via
  the v2 adapter (with `directory` captured at
  `setup`)
- **THEN** the JSON envelope (`status`, `data`,
  error message) MUST be byte-equivalent aside
  from the `output` vs `content` wrapper key

#### Scenario: Zod schema is single source

- **GIVEN** a tool's args definition
- **WHEN** the file is inspected
- **THEN** there MUST be exactly one zod schema
  object; JSON Schema MUST be derived via
  `z.toJSONSchema()`, not hand-authored

#### Scenario: Tool count preserved

- **GIVEN** the ported plugin on either major
- **WHEN** the tool list is enumerated
- **THEN** nine tools MUST be present with
  unchanged ids

### Requirement: Bun.spawn Portability

**ID: UF-FR-003**

The two `Bun.spawn` call sites (gh subprocesses)
MUST be verified or shimmed. At implementation
start the assignee MUST run a minimal v2 probe on
the pinned binary (`typeof Bun`, `Bun.spawn`) and
record the version and stdout in the PR. If the
probe succeeds (as on 2.7.0 R7), direct calls MAY
remain. If it fails, the code MUST use a shared
helper (e.g. `.opencode/lib/gh-spawn.ts`) that
tries `Bun.spawn` first and falls back to
`node:child_process.spawn` with identical
`(stdout,stderr,exitCode)` contract and
`AbortSignal.timeout(GH_CLI_TIMEOUT_MS)` binding.
A third consumer beyond the two finale sites MUST
trigger shared extraction.

#### Scenario: Probe succeeds keeps direct calls

- **GIVEN** `Bun.spawn(["echo","ok"])`
  succeeds inside v2 `setup()` on pinned 2.6.6
- **WHEN** the finale PR is reviewed
- **THEN** the file MAY keep `Bun.spawn` directly
  and the PR MUST cite the probe output

#### Scenario: Probe fails uses shim

- **GIVEN** `Bun.spawn` is absent on pinned v2
- **WHEN** `uf_finale` tools spawn `gh pr checks`
- **THEN** the shim MUST execute the same command
  via `node:child_process.spawn` and return the
  same `(stdout,stderr,exitCode)` shape

#### Scenario: No shell interpolation

- **GIVEN** any `gh` command construction
- **WHEN** inspected
- **THEN** it MUST use argument arrays, never
  shell strings, on both paths

### Requirement: Scaffold Mirror Parity

**ID: UF-FR-004**

`internal/scaffold/assets/opencode/plugins/uf-
finale/index.ts` MUST be overwritten in the same
commit as `.opencode/plugins/uf-finale/index.ts`
and MUST stay byte-identical (aside from path
comments if any). The scaffold manifest
`internal/scaffold/assets/opencode/package.json`
MUST gain the same `@opencode/plugin` 2.6.6 exact
pin as `.opencode/package.json`. Drift tests
MUST fail if the pair diverges.

#### Scenario: Mirror overwritten together

- **GIVEN** a commit touching the live plugin
- **WHEN** the diff is inspected
- **THEN** the scaffold mirror MUST appear in the
  same commit with identical content

#### Scenario: Package pins mirrored

- **GIVEN** `.opencode/package.json` pins
  `@opencode/plugin@2.6.6`
- **WHEN** the scaffold package is read
- **THEN** it MUST pin the same exact version

#### Scenario: Drift test catches divergence

- **GIVEN** the mirror is stale by one line
- **WHEN** `make check` runs scaffold drift
- **THEN** it MUST fail

### Requirement: Tests On Both Majors And Load Check

**ID: UF-FR-005**

Existing v1 tests MUST pass unchanged. New or
extended v2-path tests MUST drive each tool via a
fake `V2 Context` (`location.directory`,
`signal`, `sessionID`, `messageID`) through the
`ctx.tool.transform` adapter and assert the same
envelope shapes (`content` wrapper). `gh`
subprocesses MUST be faked via the `gh-spawn-mock`
helper; filesystem via `vi.mock("node:fs")`. The
suite MUST run with no real OpenCode binary
(FR-010) and MUST keep the 94% statements
coverage floor. Additionally, the pinned v2 binary
MUST load the plugin and report all nine tools
without model calls (CI leg CI-FR-006).

#### Scenario: v1 suite unchanged

- **GIVEN** the ported code
- **WHEN** `make plugin-test` runs on v1
- **THEN** every existing `uf-finale` test MUST
  pass

#### Scenario: v2 unit tests without binary

- **GIVEN** the v2 adapter with a fake ctx
- **WHEN** a tool is invoked
- **THEN** the output envelope MUST match the v1
  envelope semantics and the test MUST NOT spawn
  a real `gh` or OpenCode process

#### Scenario: v2 load check in CI

- **GIVEN** the pinned v2 binary in CI
- **WHEN** the load check loads `uf-finale`
- **THEN** it MUST list all nine tools as present
  and fail if any is absent

#### Scenario: Coverage floor holds

- **GIVEN** the new v2 branches
- **WHEN** coverage is measured
- **THEN** statements MUST stay >= 94% (85%
  branches, 55 contract) and `make check` MUST
  pass

### Requirement: Done Criteria For This Port

**ID: UF-FR-006**

The change MUST be considered done only when:
(a) existing v1 tests pass unchanged and matching
v2 tests exist; (b) the plugin loads in the pinned
v2 binary with its full tool list; (c) the 94%
statements floor holds; (d) `make check` passes;
(e) the v2 CI leg (`plugin-tests-v2`) passes.
The PR MUST name the pinned v2 version, record
provenance (`dist.integrity`, `dist.shasum`,
publish commit), document rollback as revert, and
note the FR-013 re-check list.

#### Scenario: All done criteria met

- **GIVEN** criteria (a) through (e) are green
- **WHEN** the PR is reviewed for merge
- **THEN** it MUST be eligible for `CI OK`

#### Scenario: Missing v2 tests blocks done

- **GIVEN** v1 tests pass but no v2 tests exist
- **WHEN** done is assessed
- **THEN** the change MUST NOT be considered done

#### Scenario: Provenance missing blocks merge

- **GIVEN** the PR lacks pin provenance or rollback
  note
- **WHEN** reviewed
- **THEN** it MUST fail Gatekeeping

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
