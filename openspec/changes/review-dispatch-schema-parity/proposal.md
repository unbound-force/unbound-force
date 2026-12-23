## Why

`schemas/review-dispatch/v1.0.0.schema.json` rejects dispatch
artifacts that the review-dispatch plugin writes and that the
plugin's own runtime validation (`DispatchRunSchema` and
`validateRunModel` in `.opencode/plugins/review-dispatch/index.ts`)
accepts (#1713). On one machine's fleet checkouts 388 PR council
dispatch artifacts fail the schema, every failure in a run's or
plan entry's model fields:

1. **`@` in model names.** The plugin's `ModelSchema`, the model
   matrix schema (`schemas/model-matrix/v1.schema.json`) and
   `.opencode/lib/model-matrix.ts` allow `@` in model segments
   after the provider. The dispatch schema's `$defs/model` and
   `runs[].model_id` patterns leave it out, so a valid Vertex id
   such as `google-vertex-anthropic/claude-opus-4-6@default`
   fails (about 100 runs).
2. **Advisor runs on the host model.** When an advisor run's tier
   model resolves to null, the dispatcher records null
   `requested_model`, `provider`, `model_id` and `variant` with
   the host model in `resolved_parent_model` (#693,
   `advisor-host-model-fallback`). The schema allows null model
   fields only for `source: host`, so these runs fail (283 runs).

Consumers that validate dispatch artifacts against the published
schema (such as `council-field-outcomes`) lose or have to special
case these artifacts.

## What Changes

- Correct `schemas/review-dispatch/v1.0.0.schema.json` in place
  (design D1): `$defs/model` and `runs[].model_id` accept `@` in
  the positions the plugin accepts it, and the run `allOf` adds a
  host-resolved advisor branch (`source: advisor` with
  `requested_model: null` requires null `provider`, `model_id`
  and `variant`, and permits resolved parent provenance).
- Sync the two byte-identical copies:
  `.uf/schemas/review-dispatch/v1.0.0.schema.json` and the
  scaffold asset
  `internal/scaffold/assets/uf/schemas/review-dispatch/v1.0.0.schema.json`.
- Add valid samples for both shapes under
  `schemas/review-dispatch/samples/`, plus an invalid sample for
  a host-resolved advisor run that keeps a provider.
- Add a Go drift test that pins the schema's model patterns to
  the plugin's runtime regexes and checks the host and advisor
  null rules against the schema.
- Record the correction in the schema README version history and
  CHANGELOG.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `review-dispatch`: the published payload schema accepts every
  run and plan model shape the plugin's runtime validation
  accepts.

### Removed Capabilities
- None.

## Impact

- `schemas/review-dispatch/v1.0.0.schema.json` and its two
  copies, `schemas/review-dispatch/samples/`,
  `schemas/review-dispatch/README.md`
- `internal/schemas/review_dispatch_test.go` (drift test)
- `CHANGELOG.md`
- No plugin code change: the plugin already writes and accepts
  these shapes. No artifact producer changes `schema_version`.
- The schema only accepts more documents; every document valid
  before stays valid.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

The published schema is the artifact contract between The
Divisor and its consumers; this change makes the contract match
what the producer emits, so consumers can rely on it alone.

### II. Composability First

**Assessment**: PASS

The model name grammar becomes one grammar across the model
matrix, the plugin, and the dispatch schema. No new dependencies.

### III. Observable Quality

**Assessment**: PASS

Dispatch artifacts that were silently unvalidatable become
machine-checkable again, and a drift test keeps schema and
runtime validation in step.

### IV. Testability

**Assessment**: PASS

Each scenario maps to a sample validated by the existing sample
suite or to the new drift test.

### V. Security by Default

**Assessment**: PASS

The relaxation is bounded to exactly what the runtime already
accepts. Host-resolved advisor runs still require null request
provenance, and explicit runs still require full provenance.

### VI. Deterministic Execution

**Assessment**: PASS

Schema and Go tests only; no procedural prose is added.
