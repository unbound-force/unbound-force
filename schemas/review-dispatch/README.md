# Review Dispatch Schema

The `review-dispatch` payload records model-level execution and
provenance for one Divisor workflow. It supports audit and diagnosis;
it does not replace the canonical downstream review decision.

## Producer and Consumers

| Role | Hero | Relationship |
| --- | --- | --- |
| Producer | The Divisor | Emits dispatch provenance |
| Consumer | The Divisor | Diagnoses and reruns dispatches |
| Consumer | Mx F | Observes coverage, cost, and failures |
| Consumer | uf-workflow | Parses envelopes for `uf_unleash_detect_resume` freshness rules |

The Divisor emits this artifact in addition to `review-verdict` 2.0.0.
Mx F, Cobalt-Crush, and Muti-Mind continue to consume
`review-verdict` as the canonical decision artifact. Consumers MUST
NOT infer approval from `review-dispatch` alone.

## Contract

The payload schema is draft 2020-12 and closed at every object level.
It defines command and mode identity, immutable input context, the
version 1 plan, run provenance, findings, advisories, lesson proposals,
coverage, native workflow result, generic verdict, and seven terminal
run counts.

JSON Schema owns structure, types, enums, bounds, and nullability.
The schema's model grammar and run provenance branches (host,
host-resolved advisor, requested model) mirror the plugin's
runtime validation; `TestReviewDispatchSchema_ModelPatternsMatchPlugin`
and `TestReviewDispatchSchema_RunProvenanceMatchesPlugin` pin them.
`finalize_review_dispatch` owns cross-field semantics, including run
count arithmetic, final-only states, timestamp ordering, model identity
agreement, native-result projection, and persistence.

## Finding Verdicts (1.1.0)

Version 1.1.0 adds three optional fields to run and consolidated
findings: `action` (`act-now`, `defer` or `dont-act`), `value_reason`
(one line, at most 200 characters) and `effort` (`S`, `M` or `L`).
`.opencode/uf/packs/action.md` defines them. The schema enforces the
severity floors: a CRITICAL finding's action is `act-now`, and a HIGH
finding's is not `dont-act`. The plugin writes 1.1.0; 1.0.0 stays for
historical reads, and every 1.0.0 artifact is valid under 1.1.0.

## OpenCode Version (1.2.0)

Version 1.2.0 adds one optional payload field, `opencode_version`: the
OpenCode host version the dispatch ran under, such as `2.6.6` or
`1.19.0`. A leading integer names the major. The plugin's persistence
helper is the field's only writer: it resolves the version at plugin
entry — the v2 context exposes it directly, the v1 entry reads the
plugin runtime package, which the host versions in lockstep — and
stamps it into every artifact it persists; a caller-supplied value is
overridden, and an unresolved or malformed version leaves the field
absent. The field is optional on read: every 1.1.0 and 1.0.0 artifact
is valid under 1.2.0, and consumers ignore the field.

## Samples

- `samples/sample-review-dispatch.json` is a successful PR review.
- `samples/valid-local-review-dispatch.json` is a local no-success run.
- `samples/valid-issue-review-dispatch.json` is issue triage.
- `samples/valid-at-model-review-dispatch.json` is a run on a model
  whose id contains `@`.
- `samples/valid-advisor-host-model-review-dispatch.json` is an
  advisor run whose tier model resolved to the host model.
- `../samples/sample-review-dispatch-envelope.json` is the complete
  Hero Interface Contract envelope.

- `samples/v1.1.0/` holds 1.1.0 samples with finding verdicts.
- `samples/v1.2.0/` holds 1.2.0 samples with `opencode_version`.

Files beginning with `invalid-` exercise rejected structure, enums,
nullability, bounds, discriminators, and unknown properties.

## Version History

| Version | Date | Changes |
| --- | --- | --- |
| 1.0.0 | 2026-10-01 | Initial observability contract |
| 1.0.0 | 2026-12-23 | Correction: accept `@` in model segments and `model_id`, and host-resolved advisor runs, as the plugin already wrote and validated (#1713) |
| 1.1.0 | 2026-12-28 | Optional `action`, `value_reason` and `effort` on findings, with severity floors (finding-action-verdict) |
| 1.2.0 | 2026-12-30 | Optional `opencode_version` payload field carrying the running OpenCode version (port-review-dispatch-v1-v2) |
