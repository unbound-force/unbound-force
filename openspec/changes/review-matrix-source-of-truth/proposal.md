## Why

Issue #1616. The review matrix
(`.uf/review-matrix.yaml`) does not yet serve
as the source of truth for which Divisor
reviewers run in each mode.

Today the dispatch planner in
`.opencode/plugins/review-dispatch/index.ts`
decides which reviewers to include through
`relevance()` (L1613-L1642): hard-coded
`always-required` for `divisor-adversary` and
`divisor-guard`, scope/capability matching for
others, and the `full` flag that includes every
review-capable persona. The matrix field
`advisor[mode]` only influences which profile
or tier a run uses (`sourceFor` L1603-L1611
and `baseRuns` L1739-L1748), not whether the
reviewer runs at all. As a result:

1. **Removing a reviewer from the matrix does
   not stop it.** Deleting an entry from
   `advisor[code]` has no effect on scheduling
   — the relevance check still includes the
   reviewer. There is no supported way to
   disable a shipped reviewer without touching
   plugin code or the reviewer manifest.

2. **Extra discovered agents fail the plan.**
   Any `divisor-*` agent discovered on disk
   that lacks a manifest entry appends a plan
   error (Pass 1, L2133-L2148 /
   `MANIFEST_PATH`). Operators cannot
   experiment with local reviewer agents without
   breaking dispatch.

3. **Stale-entry advisory points the wrong
   way.** When the manifest lists a reviewer
   not among discovered agents, the advisory
   (L2251-L2262) tells the operator to remove
   the manifest entry — the opposite of what
   should happen when a reviewer is
   intentionally disabled via the matrix (the
   manifest entry stays, the agent file stays
   installed).

4. **Template and README wording is stale.**
   The scaffolded template comment at
   `internal/scaffold/assets/uf/review-matrix.yaml`
   L24-L27 and the schema README at
   `.uf/schemas/review-matrix/README.md` L5
   describe membership as permitting generated
   runs while still deferring to capability
   matching. Under the new semantics,
   membership decides.

5. **`always` semantics are undocumented for the
   new model.** `always[agent]` currently
   overrides the profile only inside the
   `advisor` branch of `baseRuns`. Its
   behavior when the agent is absent from
   `advisor[mode]` — inert, warned, or
   rejected — needs a decision and template
   documentation.

Without a single policy knob, every
enable/disable requires coordinated edits
across the matrix, manifest, and agent files,
and drift between them produces confusing
errors and advisories.

## What Changes

Make matrix membership the gate that decides
whether a reviewer runs, checked before
`relevance()`:

- A reviewer runs in a mode only when the
  matrix lists it for that mode — either in
  `advisor[mode]` or with a `runs[mode]`
  entry for that agent. The check applies in
  normal and `full` mode and to the baseline
  reviewers (`divisor-adversary`,
  `divisor-guard`), which lose their
  hard-coded `always-required` exemption.
  Baselines therefore become ordinary
  scope-matched reviewers within the
  matrix-listed set: a change whose category
  set intersects neither baseline's canonical
  scopes (e.g., a workflows-only diff yields
  `categories: ["ci-cd"]`) runs neither
  baseline, and the tier-cap floor drops to
  zero with the matrix untouched. Operators
  who need baselines on a narrow category
  set can add explicit `runs[mode]` entries
  or extend the reviewer's canonical scopes
  in a separate change.

- A discovered agent absent from the matrix
  is ignored: the planner emits a plan entry
  with `decision: "skip"`,
  `reason_code: "not-in-matrix"`, no error,
  and no advisory — even when no manifest
  entry exists for that agent. Extra
  `divisor-*` agents no longer fail the plan.

- To stop using a shipped reviewer, the
  operator removes its matrix entries —
  every `advisor[mode]` listing and every
  `runs[mode]` entry (removing only the
  advisor listing leaves a `runs[mode]`
  entry still scheduling the agent). The
  agent file stays installed and
  uf-owned, and the manifest entry stays.
  The `missing known reviewer entry`
  rejection (`.opencode/lib/reviewer-manifest.ts`
  L149-L153) and the stale-entry advisory
  (`.opencode/plugins/review-dispatch/index.ts`
  L2251-L2262) are reconciled: the advisory
  no longer suggests removing the manifest
  entry, and the known-reviewer check no
  longer forces manifest entries for
  matrix-disabled reviewers to be treated as
  missing.

- `uf init` keeps installing every shipped
  persona regardless of the matrix.

- The scaffolded template comment and the
  schema README are reworded to state that
  membership decides which reviewers run.

- `always` semantics for an agent absent from
  `advisor` are decided and documented in the
  template: the entry is inert and produces
  no warning — it only applies when the
  advisor path generates the run.

Fixes #1616.

## Capabilities

### New Capabilities

- `review-matrix-source-of-truth`: The
  review matrix is the single policy knob
  for reviewer enablement per mode. The
  planner checks membership before relevance,
  emits `not-in-matrix` skips for
  absent agents, and reconciles the
  known-reviewer and stale-entry
  mechanisms with the new semantics.

### Modified Capabilities

- `review-dispatch`: Planner gains the
  membership gate; `relevance()` loses the
  hard-coded baseline exemption; the gate
  is inserted at the top of Pass 1 ahead
  of `relevance()` so membership is
  checked first, and `fullPanelRuns` needs
  no change (full mode enumerates through
  the gated Pass 1 loop); stale-entry
  advisory is reworded.
- `tier-agent-cap`: FR-001's floor
  formula and priority order are
  re-derived — the floor equals
  `baseline_scheduled_count` and the top
  priority bucket keys off the baseline
  set (`specs/tier-agent-cap/spec.md`).
  Archive ordering: the
  `tier-gated-agent-count` change (which
  creates this capability) must first have
  its delta moved from the flat file
  `openspec/changes/tier-gated-agent-count/specs/tier-agent-cap.md`
  that the archive tool ignores to
  `specs/tier-agent-cap/spec.md` in the
  same directory, and be archived; this
  change archives after it.
- `reviewer-manifest`: Known-reviewer
  enforcement stays a manifest-integrity
  guard (the `missing known reviewer
  entry` throw is unchanged); the doc
  comment states the manifest is the
  registry, the matrix is the scheduling
  policy.
- `scaffold`: Asset sync for the review
  matrix template now carries the
  membership-decides wording and the
  `always` documentation.

### Removed Capabilities

- None.

## Impact

- **Live plugin**:
  `.opencode/plugins/review-dispatch/index.ts`
  — new `isListedInMatrix()` predicate,
  Pass 1 reordered (membership gate before
  `relevance()` and before the
  missing-manifest-entry error path),
  `relevance()` baseline exemption removed,
  tier-cap floor re-derived as
  `baseline_scheduled_count` and
  `TIER_CAP_PRIORITY` top bucket renamed
  `baseline` (modified `tier-agent-cap`
  FR-001, `specs/tier-agent-cap/spec.md`),
  stale-entry advisory reworded —
  `fullPanelRuns` needs no change (full
  mode enumerates through the gated Pass 1
  loop; design D3, task 1.3).
  `.opencode/lib/reviewer-manifest.ts` —
  doc comment states registry vs.
  scheduling policy; the
  `missing known reviewer entry` throw
  stays intact.
- **Skill contract**:
  `.opencode/skills/dispatch-advisor/SKILL.md`
  — Plan Contract, Full Panel, Fail
  Closed, and baseline-reviewer statements
  updated to the matrix-gate contract and
  synced to the scaffold mirror (new task
  1.7); `make lint-instructions` stays
  green. Expected delta (design D9): four
  statement replacements within existing
  sections, no new sections, approximately
  token-neutral; task 1.7 records the actual
  line/token delta in the PR body.
- **Scaffold assets**:
  `internal/scaffold/assets/uf/review-matrix.yaml`
  — template comment reworded and `always`
  semantics documented.
  `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`,
  `internal/scaffold/assets/opencode/lib/reviewer-manifest.ts`,
  and
  `internal/scaffold/assets/opencode/skills/dispatch-advisor/SKILL.md`
  — byte-identical mirrors (drift gate
  `TestEmbeddedAssets_MatchSource`).
- **Schema docs**:
  `.uf/schemas/review-matrix/README.md` —
  reworded to state membership decides.
  The README is repository-local: the
  embedded schema asset directory ships
  only the JSON schemas (v2, v3) and has
  no README mirror.
- **Policy mirror**:
  `.uf/review-matrix.yaml` — project-owned
  mirror intentionally diverges from the
  embedded asset; `projectOwnedPolicyMirrors`
  in `internal/scaffold/scaffold_test.go`
  exempts it from byte-identity and
  `TestReviewMatrixSchema_RepositoryPolicyValidates`
  pins it to v3 schema validity. Only its
  comment blocks adopt the new wording;
  its policy content stays the project's
  own.
- **Scaffold behavior**:
  `internal/scaffold/scaffold.go`
  persona re-creation (L304-L311) — no
  change; `uf init` still installs every
  shipped persona. Verified by test.
- **Tests**:
  `.opencode/test/review-dispatch.test.ts`
  — planner matrix-gate cases;
  `.opencode/test/reviewer-manifest.test.ts`
  — adjusted known-reviewer cases.
- **Behavior change**: Removing a reviewer
  from `advisor[code]` now stops it in
  `code` reviews (normal and `--full`);
  extra `divisor-*` agents no longer
  fail the plan; the stale-entry advisory
  no longer suggests manifest removal.
- **No external API changes**: Plan entry
  schema, `plan_version`, dispatch output
  schema, and run-file shape are
  unchanged; `not-in-matrix` is a new
  `reason_code` value within the existing
  entry.
- **CI replication**: `make plugin-test`
  (vitest, 94 percent statements floor),
  `go test -race -count=1 ./internal/scaffold/...`
  (drift gate), and
  `go test -race -count=1 ./internal/schemas/...`
  (repository-policy and canonical-policy
  schema pins, including
  `TestReviewMatrixSchema_RepositoryPolicyValidates`).
- **Documentation impact**: CHANGELOG.md
  entry. User-facing (operators act on
  the matrix to enable/disable reviewers),
  so the documentation gate applies: an
  in-repo docs issue and a
  `unbound-force/website` docs issue are
  filed before merge (precedent:
  #891 / website#360).

## Constitution Alignment

Assessed against the Unbound Force org
constitution (v1.4.0 — six active
principles).

### I. Autonomous Collaboration

**Assessment**: PASS

The matrix becomes the single self-describing
artifact for reviewer enablement. The
planner's `not-in-matrix` skip and the
reworded advisory both travel in the
authoritative plan bytes, so callers learn
the outcome without consulting another hero
or re-deriving policy from manifest state.
No synchronous coupling is introduced.

### II. Composability First

**Assessment**: PASS

The change reuses existing channels — the
matrix, plan entries, and advisories — and
adds no new dependency or mandatory
interface. Each hero repo stays
independently installable; the plugin
remains usable standalone. `uf init` still
installs every shipped persona, preserving
standalone value; the matrix controls only
dispatch-time scheduling.

### III. Observable Quality

**Assessment**: PASS

Machine-parseable signals replace the
previous silent or error-path behavior:
`not-in-matrix` is a structured plan-entry
reason code, and the stale-entry advisory
carries the corrected remediation. Plan
entries retain provenance (agent, mode,
reason code), and the output format stays
stable (`plan_version` unchanged).

### IV. Testability

**Assessment**: PASS

Every new behavior is testable in isolation
through existing vitest doubles: fixture
matrices with a reviewer removed from
`advisor[code]` assert `not-in-matrix`
skips in normal and `full` mode;
discovered extra agents assert no plan
error; manifest and advisory assertions
cover the reconciled paths. No external
services or network.

### V. Security by Default

**Assessment**: PASS

No new inputs or external surface. The
membership check is a strict string
equality against matrix-declared entries;
absent, null, empty, and wrong-type
values (`advisor[mode]` not an array,
`runs[mode]` not an object) evaluate as
not listed without throwing — the
predicate fails closed, and schema
validation remains the primary rejection
path (RD-FR-067). Case variations fall
through to `not-in-matrix`. Plan errors
and advisories contain only agent names
and matrix keys — already-sanitized
repository configuration. No new privilege
escalation paths.

### VI. Deterministic Execution

**Assessment**: PASS

The change is runtime dispatch logic —
predicate insertion, floor re-derivation,
advisory rewording, and known-reviewer
reconciliation — byte-identical between
the live plugin and the scaffold asset,
pinned by the vitest suite and the Go
drift gate. The only prose the change
touches is `.opencode/skills/dispatch-advisor/SKILL.md`,
whose Plan Contract, Full Panel, Fail
Closed, and baseline-reviewer statements
would contradict the gate if left
describing host-model fallback and
unconditional baselines; it is updated to
match the implemented contract and synced
to its scaffold mirror (new task 1.7),
keeping `make lint-instructions` green.
No command or other agent/skill prose is
added or altered; the prescribed
plan-entry and advisory shapes are
unchanged.
