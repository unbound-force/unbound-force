# Review Matrix Schema

The review matrix is the canonical policy input for explicit-first
Divisor review dispatch. Membership in the review matrix decides
which reviewers run in each mode; reviewer capabilities determine
relevance within that set. Version 3 defines model profiles (with
optional `model` fields), mode defaults, advisor allowlists, ordered
explicit runs, risk augmentation, execution limits, and a `disabled`
opt-out list.

The schema validates structural contracts only. The dispatch planner
applies the matrix membership gate first: an agent not listed for
the dispatched mode plans as a `not-in-matrix` skip rather than a
host-model fallback run. A reviewer under `disabled` for the
dispatched mode plans as a skip entry carrying `reason: disabled`
instead — the suppression outranks advisor membership, an explicit
`runs` entry, and `--full` mode. Reviewer capabilities determine
relevance within the matrix-listed set. The planner resolves profile
references, applies variant overrides, and enforces cross-field
planning rules.

## Disabled

The optional `disabled` key suppresses reviewers from dispatch. It
accepts one of two mutually exclusive shapes: a flat agent list
applying to all modes (`disabled: [divisor-curator]`), or a per-mode
map scoping the suppression (`disabled: { code: [divisor-curator] }`).
An absent or empty key suppresses nothing.

Entries must name shipped review-capable personas (validated against
the reviewer-capabilities manifest); validation rejects unknown
names, wrong types, names that violate the agent-name pattern
(including wrong case and names over 63 characters), duplicate
entries, empty or null entries, and lists over 32 entries — always
naming the offending entry, before any merge or dispatch proceeds.

Every suppression is observable:

- Dispatch: a disabled reviewer never runs, even when the mode lists
  it in `advisor`, schedules it in `runs`, or the dispatch is
  `--full`; the plan output carries the skip with reason `disabled`.
- `uf init`: a plain run merges missing shipped reviewers into every
  mode's advisor list, unless the reviewer is disabled for that mode
  or superseded there (a mode listing `divisor-gaze-testing` does
  not gain `divisor-testing`); the update report names added and
  skipped reviewers per mode (`skipped disabled`, `skipped
  superseded`).
- `uf doctor`: warns when a shipped reviewer is neither listed in a
  mode's advisor nor disabled for it, and warns when a security-class
  reviewer is disabled for any mode.

## Files

- `v3.schema.json` defines the current version 3 policy contract.
  Profile `model` fields are optional — omit to use host model
  resolution. All other structural rules are unchanged from v2.
- `v2.schema.json` defines the closed version 2 policy contract
  (model required). Preserved for legacy validation.
- `samples/sample-review-matrix.json` covers ordered runs, a
  run-level variant override, and optional per-run timeout
  derivation limits.
- `samples/valid-disabled-flat.json` and
  `samples/valid-disabled-per-mode.json` cover both `disabled`
  shapes; `valid-disabled-flat-empty.json` and
  `valid-disabled-per-mode-empty.json` pin that an empty value
  suppresses nothing.
- `samples/valid-host-fallback-absence.json` proves that advisor and
  run entries are optional at the schema level.
- `samples/valid-model-at-suffix.json` covers a model id with an `@`
  suffix, as Vertex model ids carry (`claude-opus-4-6@default`).
- `samples/invalid-*.json` exercise rejection boundaries.

## Override File

Per-developer model and variant customization is supported via
`.uf/review-matrix.override.yaml`. This file is gitignored and
allows individual developers to override `model` and `variant`
fields for specific profile tiers without modifying the shared
base matrix.

**Constraints (whitelist):**
- Only `profiles.<tier>.[model, variant]` paths are permitted.
- Any other key (e.g., `defaults`, `always`, `runs`) causes a
  validation failure, preventing silent governance weakening.
- The override is merged via nested-path merge — absent keys
  fall through to the base matrix.

## Version History

| Version | Date | Changes |
|---------|------|---------|
| 3 (rev 4), 2 (rev 1) | 2026-12-24 | Model ids accept `@` after the provider segment, matching the review-dispatch plugin and the model matrix (additive, backward compatible). |
| 3 (rev 3) | 2026-12-20 | Optional `disabled` key: a flat agent list or per-mode map of reviewers suppressed from dispatch in every mode, with reason `disabled` (additive, backward compatible). |
| 3 (rev 2) | 2026-10-28 | Optional per-run timeout derivation limits: `per_run_timeout_ceiling_seconds` and `per_run_timeout_tiers` (additive, backward compatible). |
| 3 (rev 1) | 2026-10-04 | Profile `model` field made optional; host model fallback when omitted. `.uf/review-matrix.override.yaml` support for per-developer model/variant customization. |
| 2 | 2026-10-01 | Initial explicit-first policy contract |
