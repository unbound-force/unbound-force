---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - artifact-provenance-20261102T052137-jay-flowers
  - documentation-20261102T212349-jay-flowers
  - schema-contracts-20261102T051817-jay-flowers
  - schema-drift-20261102T051814-jay-flowers
  - schema-evolution-20261102T043559-jay-flowers
  - spec-authoring-20261028T142728-jay-flowers
  - spec-authoring-20261101T011203-jay-flowers
  - spec-authoring-20261101T011206-jay-flowers
  - spec-authoring-20261102T013529-jay-flowers
  - spec-authoring-20261102T013537-jay-flowers
  - test-quality-20261031T231021-jay-flowers
  - zod-validation-20261027T011436-jay-flowers
topic: spec-authoring
---

## artifact-provenance-20261102T052137-jay-flowers

Provenance metadata fields can pass schema validation while carrying meaningless constant data. In unbound-force issue #556, the artifact envelope's `version` field was stamped from a hardcoded `const Version = "1.0.0"` in internal/artifacts/artifacts.go even though the envelope schema defines the field as "Hero version (semver)", the public website docs promise "Version string of the producing hero", and .goreleaser.yaml already injects the real release version via `-X main.version={{.Version}}`. When auditing provenance metadata (producer identity, version, timestamp, artifact type), verify each field is derived from live build/runtime context rather than a constant — presence plus schema conformance satisfies the letter of a metadata requirement, not its intent. Format-version constants belong in a dedicated `schema_version` field; the envelope schema's separation of `version` (hero) from `schema_version` (format) is the pattern to copy.

## documentation-20261102T212349-jay-flowers

Extension-point changes must ship the execution contract in the authoring surface, not only in spec/design artifacts and the tracked website issue. Triage pattern for documentation review: enumerate the new capability's spec-mandated contract elements (environment variables, cwd semantics per run mode, exit codes) and grep for each in the user-facing authoring docs — the seeded template and the configuration-reference row — because those are the only documents every extension consumer reads. Mode-dependent details are the gap magnets. Verified on preflight-project-checks (unbound-force, opsx branch, council iteration 2): PF-FR-009's UF_PREFLIGHT_PROJECT_ROOT reached the spec delta, design.md D5, a lib code comment, a unit test, and website issue #373, yet was absent from the .uf/preflight.yaml template whose comment block teaches the rest of the schema — leaving stealth-install check authors with no in-repo way to learn the only correct config-discovery mechanism (cwd is the merge-base worktree during soft-gate baseline re-runs, where git-excluded .uf/ trees do not exist). The recommended fix must edit the canonical file and its byte-identical scaffold mirror together, or the drift test fails.

## schema-contracts-20261102T051817-jay-flowers

Schema-contract drift pattern (unbound-force issue #557): the artifact envelope contract was defined twice — the writer struct internal/artifacts.Envelope (Context tagged `json:"context,omitempty"`, with WriteArtifact forwarding nil) and the schema-generator struct internal/schemas.EnvelopeSchema (non-pointer ContextSchema field, emitted as required in schemas/envelope/v1.0.0.schema.json). The conformance suite validated only hand-crafted sample envelopes (which included a context object), never envelopes produced by the real writer, so WriteArtifact(nil) output omitted the `context` key and violated the schema with every test green. Two generalizable rules: (1) a versioned contract should have a single source of truth for field required-ness — parallel struct definitions drift silently; (2) schema conformance tests should round-trip actual producer output through the validator, not curated fixtures.

## schema-drift-20261102T051814-jay-flowers

Schema-writer drift pattern: in schema-first Go projects, a runtime struct field tagged `json:"field,omitempty"` combined with a JSON Schema (generated from a separate mirror struct without omitempty) that lists the field in `required` produces artifacts that silently fail the project's own schema validation. Sample-based schema tests do not catch this because samples are hand-authored with the field present. The detecting test is a round-trip: write an artifact through the production writer function, then validate the written file against the canonical schema. Observed in unbound-force/unbound-force#557 (envelope `context` field: `internal/artifacts/artifacts.go` omits it via omitempty + nil-context convenience wrapper, while `schemas/envelope/v1.0.0.schema.json` requires it and `internal/schemas/types.go` EnvelopeSchema mirror declares it required).

## schema-evolution-20261102T043559-jay-flowers

Issue #571 (unbound-force) surfaced the pattern that prompt-instructed metadata is not audit-grade until the artifact schema enforces it structurally: Divisor personas were prompt-instructed to cite convention-pack rule IDs (CS-003 etc.) in finding prose, but the review-verdict findings schema captured only severity/category/description/file/line, so rule traceability required natural-language parsing. Remediation pattern: add an optional, regex-constrained field (backward compatible, no required-list change). Operational checks before implementing such an addition: (1) verify which schema version is canonical in the live pipeline — the registry held both review-verdict v1.0.0 (cited by the issue) and v2.0.0 (canonical for the dispatch tooling), so the change must target the version the pipeline actually emits; (2) finding objects use additionalProperties: false, so validators pinned to the pre-change schema will reject new artifacts carrying the new field — the versioned-directory registry is the upgrade-path mechanism for that skew; (3) update the full producer chain (submission tool validators, agent prompt output contracts, consolidation logic), not just the published JSON Schema, or the field stays empty in practice.

## spec-authoring-20261028T142728-jay-flowers

The review matrix has a canonical JSON Schema registry at schemas/review-matrix/ (v2/v3 schemas, boundary samples in samples/, README version-history table) alongside the plugin's zod LimitsSchema in .opencode/plugins/review-dispatch/index.ts. Any change that adds or alters review-matrix fields must update BOTH surfaces - plus a review-matrix capability delta in the OpenSpec change (RD-FR-009..018 are reserved for future review-matrix changes per optional-profile-models) - or the two schema representations drift apart.

## spec-authoring-20261101T011203-jay-flowers

Closed-surface spec requirements need a bidirectional traceability audit at authoring time: every MUST clause needs a scenario and a task verification row, and every bound the schema or implementation enforces needs an FR home. Found on the model-matrix-delegation spec review (iteration 4): MM-FR-001's `agents` MUST clauses carried no scenarios while the Zod schema enforced undocumented bounds (agent-pin count 1-32, agent_timeout_ms cap 1_800_000, classifier.llm.request_timeout_ms cap 180_000) — the spec surface and the enforced surface diverged in both directions despite MM-FR-008's 'runtime validation MUST enforce the same surface as the schema' parity clause, and even though the spec had stated the analogous profile-count and cache bounds. Detection signal: task test rows enumerating bounds that appear in no requirement text. Fix pattern: when an FR declares a closed surface, diff the schema's constraint list against the FR text in both directions before writing the task list, and point every task bound row at the FR clause it verifies.

## spec-authoring-20261101T011206-jay-flowers

When a validation schema enforces numeric bounds (entry counts, timeout caps, length limits), anchor each bound in the requirement text before the task that enumerates boundary test rows is authored — otherwise the requirement, the schema, and the test enumeration diverge silently. Demonstrated on model-matrix-delegation (iteration 4): MM-FR-001 stated no agents count bound, the landed Zod schema enforced an upper bound only (<= 32, so `agents: {}` parsed), task 2.5's enumeration said "0 and 33 pins rejected, 32 accepted" (a 1-32 bound), and the tracked starter matrix required empty `agents` to load — making the task row unimplementable without breaking the starter matrix. The same change left agent_timeout_ms (1_800_000) and request_timeout_ms (180_000) caps in the schema and test rows but out of MM-FR-005/006, while sibling bounds (profiles 1-32, cache 128, 50 MiB response cap) were properly spec-anchored. Symptom: a boundary-test task whose enumerated row fails against the landed schema, or a closed contract that rejects documents the requirement text accepts. Fix pattern: when a bound is enforced in code, record it in the FR (MP-006) in the same edit, and diff the task's enumerated boundary rows against both the requirement and the schema before executing the task.

## spec-authoring-20261102T013529-jay-flowers

When a spec enumerates an exhaustive disposition vocabulary for a rewrite of existing error-handling code, diff the enumeration against the current function's full return-path set before approving the contract. Spec-driven rewrites can silently drop I/O-failure handling: the disposition list in the spec came from the happy-path state matrix and renamed "already configured" to "unchanged" while omitting the existing "failed" disposition for read/write errors, and the task's test list covered only the four success paths — so an implementer following the spec verbatim would have regressed error handling with no test to catch it. Concrete case: ensureGitignore in internal/scaffold/scaffold.go returns action "failed" with detail on read errors (1436-1443) and write errors (1467-1473), but the spec's replacement contract for it listed only created/upgraded/unchanged/skipped. The check is mechanical: for every rewritten function, list its current return paths (including error returns) and require each to map to a disposition in the new contract, or to an explicit decision to drop it.

## spec-authoring-20261102T013537-jay-flowers

When authoring spec/design supersession or governance records, verify every verbatim quote byte-exact against its source and resolve every cited path from the repo root before writing it. Two failure modes observed in init-override-stubs-gitignore-sync iteration 2: (1) hand-transcribed quotes normalize Unicode punctuation — the proposal rendered the scaffold marker's em-dash (gitignoreMarker, scaffold.go:1426) as an ASCII double hyphen, making the quoted form un-greppable against the code; (2) citation paths are written from memory of the repo layout — design cited specs/gitignore.md, but the file lives at openspec/changes/archive/2026-04-28-gitignore-init/specs/gitignore.md after archival. Both are caught by a single grep/read of the cited source before publishing the record.

## test-quality-20261031T231021-jay-flowers

Schema-registry sample fixtures classified 'invalid' must be invalid at the layer the validation harness asserts. Loader-enforced rules — filesystem pack-existence checks, role-aware credential-population guards — are invisible to JSON Schema validation, so fixtures exercising them pass schema validation and silently satisfy an agreement-only harness. Cross-validation harnesses must assert per-fixture expected verdicts (filename or metadata convention), not merely identical verdicts between two validators; otherwise shared drift to accept an invalid shape goes undetected. On the model-matrix-delegation review (2026-10-31), task 2.5's harness asserted only v1.schema.json/Zod agreement while two of six task-4.2 invalid fixtures were loader-level invalid only, leaving MM-FR-008's 'invalid samples fail' scenario with no implementable test.

## zod-validation-20261027T011436-jay-flowers

zod 4 keeps .shape accessible after .superRefine(): refinements attach checks to the schema and return the same object type instead of wrapping in ZodEffects as zod 3 did (the plugin runtime pins zod 4.1.8). The unleash-interactive-clarify change relies on this in .opencode/plugins/uf-workflow/index.ts: ResolveClarificationInputSchema chains .object({...}).strict().superRefine(...) for the fail-closed conditional source-vs-resolved_by validation, and the resolve_clarification tool registration still reads ResolveClarificationInputSchema.shape.resolved_by.describe(...) alongside the pre-existing .shape.feature_dir/.question/.answer/.source reads. Under zod 3 that .shape access on a refined schema would be a runtime TypeError at tool-factory time. When adding cross-field refinements to tool input schemas in .opencode/plugins/, arg descriptions can keep sourcing .shape from the refined schema, but any zod major-version change must re-verify this property before the schema chain is considered portable.

