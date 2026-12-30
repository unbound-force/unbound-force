<!-- capability: uf-workflow
     change: port-uf-workflow-v1-v2
     originating_issue: 1852
     Port uf-workflow to one package on v1+v2 with
     dual entry, shared cores, checkpoint compat,
     todos diagnostic, scaffold mirror, and v2
     test+load coverage.
     -->

Requirement numbering: this change allocates
UF-FR-007 through UF-FR-012 for the uf-workflow
v2 port. No prior `uf-workflow` capability exists
at `openspec/specs/`, so all requirements are
ADDED. The uf-finale port (UF-FR-001..006)
owns the sibling sequence; future uf-workflow
ports MUST continue from UF-FR-013 and MUST NOT
reuse these ids. Sibling capabilities (ci CI-
FR-*, graphthulhu, review-council) live in their
own deltas.

## ADDED Requirements

### Requirement: Dual Entry From One Package

**ID: UF-FR-007**

The ported `.opencode/plugins/uf-workflow/
index.ts` MUST export
`{ ...Plugin.define({ id: "uf-workflow", setup:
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
- **THEN** all 42 `uf-workflow` tools MUST be
  registered with their v1 `tool()` descriptors

#### Scenario: v2 loads define+setup entry

- **GIVEN** OpenCode v2 (pinned per FR-012, 2.6.6
  at this change's landing)
- **WHEN** the plugin is loaded via
  `Plugin.define`+`setup`
- **THEN** all 42 tools MUST be registered with
  their v2 descriptors and no `server()` call
  MUST be required

#### Scenario: Single package builds on both majors

- **GIVEN** the single source file
- **WHEN** `npm install` runs under either major
- **THEN** `tsc --noEmit` or `vitest` MUST pass
  without branching the file per major

### Requirement: Shared Cores With Thin Adapters

**ID: UF-FR-008**

Each of the 42 tools MUST share one zod 4 schema
(with `describe()`) and one core function that
returns the discriminated `ToolResult` envelope
(`status: "ok" | "error"`). The v1 adapter MUST
be `tool({ description, args: ZodSchema, execute })`
returning `{ output: JSON.stringify(envelope) }`.
The v2 adapter MUST be `ctx.tool.transform` (or
`ctx.tools` per pinned types) with
`input: z.toJSONSchema(ZodSchema)` returning
`{ content: JSON.stringify(envelope) }`. Tool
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
  object per tool; JSON Schema MUST be derived
  via `z.toJSONSchema()`, not hand-authored

#### Scenario: Tool count preserved

- **GIVEN** the ported plugin on either major
- **WHEN** the tool list is enumerated
- **THEN** 42 tools MUST be present with
  unchanged ids

### Requirement: Checkpoint Files Cross-Major

Readable

**ID: UF-FR-009**

Checkpoint and progress files
(`.uf/progress/<key>/state.json`,
`.uf/progress/<key>/human-decisions.json`,
dispatch artifacts under
`.uf/artifacts/dispatch/`, spec-review gate
records) MUST remain readable by both versions.
The file format, on-disk path layout, and field
schemas MUST be unchanged — the port touches
only the plugin registration layer, not the
persistence helpers. A workflow started on v1
MUST be resumable on v2 and vice versa.

#### Scenario: Cross-major resume

- **GIVEN** a workflow checkpoint written through
  the v1 adapter (or the prior unported file)
- **WHEN** the next step reads it through the v2
  adapter
- **THEN** the parsed state MUST be equivalent
  and the workflow MUST continue without a
  migration or reformatting step

#### Scenario: Reverse resume

- **GIVEN** a checkpoint written on v2
- **WHEN** resumed on v1
- **THEN** the same equivalence MUST hold

#### Scenario: Human-decision round-trip

- **GIVEN** a human-decision entry recorded on
  either major
- **WHEN** the gate-override or escalated-
  advisory check reads it on the other major
- **THEN** the resolved provenance MUST match

### Requirement: Todos Dependency Surfaced

**ID: UF-FR-010**

`/uf.unleash` depends on todos, which v2 hides
behind `experimental.todo`. When the todo tool
is absent (workspace config lacks
`experimental: { todo: true }`), the plugin or
`uf doctor` MUST emit a clear diagnostic naming
the missing tool, stating that the workflow needs
the todo tool, and pointing to the config fix
(`experimental.todo: true`). The diagnostic MUST
NOT be a silent skip or a thrown load failure
that hides the other 41 tools.

#### Scenario: Todos present works normally

- **GIVEN** a workspace with `experimental.todo`
  enabled on v2
- **WHEN** `/uf.unleash` runs
- **THEN** todowrite tracking MUST work as on v1
  and no diagnostic MUST be emitted

#### Scenario: Todos absent is diagnosed

- **GIVEN** a workspace on v2 without
  `experimental.todo`
- **WHEN** a todo-dependent workflow step runs
- **THEN** the diagnostic MUST name the missing
  tool and the config fix, and the remaining
  tools MUST stay loadable

#### Scenario: Doctor or plugin covers the gap

- **GIVEN** the v2 binary on a checkout lacking
  the flag
- **WHEN** `uf doctor` runs or the plugin's
  advisory path is exercised
- **THEN** the same prescribed message MUST be
  surfaced (one canonical text, not two
  divergent messages)

### Requirement: Scaffold Mirror Parity

**ID: UF-FR-011**

`internal/scaffold/assets/opencode/plugins/
uf-workflow/index.ts` MUST be overwritten in the
same commit as `.opencode/plugins/uf-workflow/
index.ts` and MUST stay byte-identical. The
scaffold manifest `internal/scaffold/assets/
opencode/package.json` MUST carry the same
`@opencode/plugin` 2.6.6 exact pin as
`.opencode/package.json`. Drift tests MUST fail
if the pair diverges.

#### Scenario: Mirror overwritten together

- **GIVEN** a commit touching the live plugin
- **WHEN** the diff is inspected
- **THEN** the scaffold mirror MUST appear in
  the same commit with identical content

#### Scenario: Package pins mirrored

- **GIVEN** `.opencode/package.json` pins
  `@opencode/plugin@2.6.6`
- **WHEN** the scaffold package is read
- **THEN** it MUST pin the same exact version

#### Scenario: Drift test catches divergence

- **GIVEN** the mirror is stale by one line
- **WHEN** `make check` runs scaffold drift
- **THEN** it MUST fail

### Requirement: Tests On Both Majors And Load

Check

**ID: UF-FR-012**

Existing v1 tests MUST pass unchanged. New or
extended v2-path tests MUST drive each tool group
via a fake `V2 Context`
(`location.directory`, `signal`, `sessionID`,
`messageID`) through the `ctx.tool.transform`
adapter and assert the same envelope shapes
(`content` wrapper). Injected seams
(`GitExec`, `GhRunner`, `FileExists`, progress-
state I/O, `input.client`) MUST be faked;
filesystem via `vi.mock("node:fs")` or the
existing `t.TempDir()` pattern. The suite MUST
run with no real OpenCode binary (FR-010) and
MUST keep the 94% statements coverage floor.
Additionally, the pinned v2 binary MUST load the
plugin and report all 42 tools without model
calls (CI leg CI-FR-006, `plugin-tests-v2`).

#### Scenario: v1 suite unchanged

- **GIVEN** the ported code
- **WHEN** `make plugin-test` runs on v1
- **THEN** every existing `uf-workflow` test
  MUST pass

#### Scenario: v2 unit tests without binary

- **GIVEN** the v2 adapter with a fake ctx
- **WHEN** a tool is invoked
- **THEN** the output envelope MUST match the v1
  envelope semantics and the test MUST NOT spawn
  a real `gh`, `git`, or OpenCode process

#### Scenario: Cross-major checkpoint round-trip

- **GIVEN** a checkpoint written on one major
- **WHEN** read on the other
- **THEN** the state MUST be equivalent

#### Scenario: v2 load check in CI

- **GIVEN** the pinned v2 binary in CI
- **WHEN** the load check loads `uf-workflow`
- **THEN** it MUST list all 42 tools as present
  and fail if any is absent

#### Scenario: Coverage floor holds

- **GIVEN** the new v2 branches
- **WHEN** coverage is measured
- **THEN** statements MUST stay >= 94% (85%
  branches, 55 contract) and `make check` MUST
  pass

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
