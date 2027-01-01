## Context

The review-dispatch plugin validates a dispatch payload twice:
structurally with `DispatchRunSchema` (zod) and semantically with
`validateRunModel`. The published JSON Schema was written beside
the first version of that code and drifted as the plugin grew:
`@` model segments arrived with the model matrix, and the
host-resolved advisor shape arrived with #693. Nothing compared
the schema to the plugin, so the drift went unnoticed until a
consumer validated real artifacts (#1713).

## Goals / Non-Goals

### Goals

- The schema accepts every model shape the plugin's runtime
  validation accepts, for runs and plan entries.
- A test fails when the schema's model grammar or host/advisor
  null rules drift from the plugin again.

### Non-Goals

- Moving cross-field semantics into the schema. The README
  already assigns those to `finalize_review_dispatch`; the
  schema still does not check that `requested_model` equals
  `provider/model_id` or that a successful host run has a
  resolved parent model.
- Changing the plugin, the model matrix, or `schema_version`.

## Decisions

### D1: Correct v1.0.0 in place instead of publishing 1.1.0

The plugin has written these shapes under `schema_version:
"1.0.0"` since October 2026, and its own validation of a 1.0.0
payload accepts them. The defect is the schema failing to state
the 1.0.0 contract, not a new contract. A 1.1.0 file would leave
every existing artifact, which declares 1.0.0, failing, and
would require the plugin, the envelope sample and consumers to
move for no behavioral change. The correction only widens what
validates; no document valid before becomes invalid. The README
version history records it as a 1.0.0 correction dated
2026-12-23.

### D2: Mirror the runtime regexes exactly

`$defs/model` takes the plugin `ModelSchema` pattern: the
provider segment stays `[A-Za-z0-9._-]`, the following segments
add `@`. `runs[].model_id` takes the plugin pattern
`^[A-Za-z0-9][A-Za-z0-9._@/-]*$`. `provider` is unchanged (it
already matches). Plan `model` and `reported_model` reuse
`$defs/model` and follow automatically.

### D3: Three-way run provenance branch

The run `allOf` provenance rule becomes a nested if/then/else
matching `validateRunModel`'s branches:

- `source: host`: null `requested_model`, `provider`,
  `model_id`, `variant` (unchanged).
- `source: advisor` and `requested_model: null` (host-resolved
  advisor): null `provider`, `model_id`, `variant`; resolved
  parent fields stay model-or-null and variant-or-null.
- otherwise: non-null `requested_model`, string `provider` and
  `model_id`, null resolved parent fields (unchanged).

The advisor `if` uses `required: ["source", "requested_model"]`
so a document missing the field is not silently routed to the
advisor branch.

### D4: Drift test reads the plugin source

The Go test extracts the `ModelSchema` regex and the
`DispatchRunSchema` `model_id` regex from
`.opencode/plugins/review-dispatch/index.ts` and compares them,
after normalizing JS escapes, to the schema patterns. It then
validates mutated payloads for each `validateRunModel` branch
against the schema. Reading the source keeps the test in the Go
suite without a Node step; a refactor that moves the regexes
fails the test loudly with a message naming what it looked for.

## Risks / Trade-offs

- An in-place correction means a consumer that cached the old
  1.0.0 schema keeps rejecting these artifacts until it refreshes;
  the old schema was already wrong for them.
- The source-reading drift test couples to the plugin's constant
  names; that coupling is the point, and the failure message says
  how to update it.
