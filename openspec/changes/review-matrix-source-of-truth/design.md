## Context

Issue #1616. All line references are at
this change's base.

**Current dispatch.** The review-dispatch
plugin (`.opencode/plugins/review-dispatch/index.ts`)
builds its plan in two passes. Pass 1
(L2133-L2165) iterates `discovered_agents`
(sorted), looks each up in the reviewer
manifest (`byAgent`), and calls `relevance()`
(L1613-L1642) to decide include/skip.
`relevance()` hard-codes `divisor-adversary`
and `divisor-guard` as `always-required`
(L1630-L1631), and the `full` flag
short-circuits to `full-panel` (L1627-L1629).
If no manifest entry exists, Pass 1 pushes a
plan error. `sourceFor()` (L1603-L1611) and
`baseRuns()` (L1734-L1764) only influence
which profile/tier and model a run uses —
`advisor[mode]` and `runs[mode][agent]` never
gate whether the agent runs. `fullPanelRuns()`
(L1838-L1850) returns a single
standard-profile run shape invoked per
surviving agent (L2179); the `full` flag's
persona enumeration is Pass 1's
discovered-agents loop via the `relevance()`
short-circuit, so nothing in full mode
consults the matrix today.

**Current manifest.** The reviewer manifest
(`.opencode/lib/reviewer-manifest.ts`) enforces
that every key in `KNOWN_REVIEWERS` has an
entry (L149-L153 `missing known reviewer entry`
rejection). The stale-entry advisory in
`buildPlan()` (L2251-L2262) fires for every
manifest entry absent from discovered agents
and tells the operator to remove the manifest
entry.

**Current template.** The scaffolded template
at `internal/scaffold/assets/uf/review-matrix.yaml`
L24-L27 says membership permits generated runs
while still deferring to capability matching.
The schema README at
`.uf/schemas/review-matrix/README.md` L5
echoes that framing. `always[agent]` (L20-L22)
is consumed only inside `baseRuns()`'s advisor
branch (`matrix.always?.[agent] ?? matrix.defaults[mode]`
L1740); if the agent is not in `advisor[mode]`
the `always` entry is inert, but the template
does not say so.

Constitution alignment carries over from the
proposal (all six active principles of the
org constitution v1.4.0): the change makes the
matrix the single self-describing policy
artifact (I), reuses existing channels with no
new dependency (II), replaces silence/errors
with machine-parseable plan entries and a
reworded advisory (III), is testable through
existing vitest doubles (IV), adds no new
attack surface (V), and is deterministic
runtime dispatch code whose only prose change
is the dispatch-advisor skill contract update
(D9, task 1.7) — no command or other
agent/skill prose is altered (VI).

## Goals / Non-Goals

### Goals

- Matrix membership gates scheduling: an
  agent runs in a mode only when the matrix
  lists it for that mode (`advisor[mode]`
  or `runs[mode][agent]`). The check sits
  before `relevance()` and applies in normal
  and `full` mode and to the baseline
  reviewers.
- Extra discovered `divisor-*` agents absent
  from the matrix are ignored: `skip` with
  `not-in-matrix`, no plan error, no
  advisory, even when no manifest entry
  exists.
- Disabling a shipped reviewer is one edit
  surface: remove its matrix entries —
  every `advisor[mode]` listing and every
  `runs[mode]` entry (removing only the
  advisor listing leaves a `runs[mode]`
  entry still scheduling the agent).
  Agent file
  and manifest entry stay; the known-reviewer
  rejection and stale-entry advisory are
  reconciled so neither suggests manifest
  removal.
- `uf init` still installs every shipped
  persona regardless of the matrix.
- Template comment, schema README, and
  advisory wording all match the new
  semantics. `always` semantics for an
  agent absent from `advisor` are decided
  and documented.

### Non-Goals

- No new matrix fields or schema version:
  the existing `advisor`, `runs`, `always`,
  and `profiles` structure already supports
  the policy; `always` semantics are
  clarified in prose, not schema.
- No `plan_version` bump: `not-in-matrix`
  is a new `reason_code` within the existing
  strict entry shape.
- No change to the manifest's canonical
  reviewer list: `KNOWN_REVIEWERS` still
  enumerates the shipped set; only the
  enforcement timing shifts.
- No scaffold behavior change for
  `internal/scaffold/scaffold.go` persona
  re-creation — `uf init` already installs
  all shipped personas.
- No instruction or command prose changes
  beyond `.opencode/skills/dispatch-advisor/SKILL.md`:
  the skill's Plan Contract, Full Panel,
  Fail Closed, and baseline-reviewer
  statements currently describe host-model
  fallback and unconditional baselines and
  would contradict the gate after this
  change, so they are updated (new task
  1.7) and synced to the scaffold mirror.
  No other agent, command, or skill prose
  is touched.

## Decisions

### D1. Membership predicate

Add a pure predicate
`isListedInMatrix(matrix, mode, agent)`:

```
matrix.advisor[mode] contains agent
  OR matrix.runs[mode][agent] is defined
```

Both branches are checked. `advisor` is the
common case; `runs` covers the explicit-run
path where an agent may have no `advisor`
entry but is still scheduled via
`runs.<mode>.<agent>`. The predicate is
mode-specific — removal from `advisor[code]`
stops the agent in `code` reviews but leaves
`spec`/`triage`/`feedback` untouched.

Rejected: checking only `advisor`. Explicit
runs are a first-class scheduling path
(`explicitRuns` L1666-L1723); an agent with
only a `runs` entry would be incorrectly
skipped.

### D2. Gate placement in Pass 1

Insert the membership gate at the top of
Pass 1, before the manifest lookup and
before `relevance()`:

```
for agent in sorted(discovered_agents):
  if !isListedInMatrix(matrix, mode, agent):
    push skip entry {
      reason_code: "not-in-matrix",
      reason: "<agent> is not listed for
               <mode> in the review matrix",
      source: "host",
      decision: "skip"
    }
    continue
  // existing manifest lookup →
  // existing relevance() → ...
```

Key consequence: the
`missing-manifest-entry` error (L2137-L2144)
moves after the gate. An extra `divisor-*`
agent not in the matrix and not in the
manifest never reaches that branch — it is
already skipped. The stale-entry advisory
(L2251-L2262) is similarly reworded to no
longer fire for matrix-skipped agents
(design D4).

`full` mode: the gate applies before the
`if (full) return include` short-circuit in
`relevance()`. A reviewer removed from
`advisor[code]` is skipped even with
`--full` when the dispatched mode is `code`,
because `full` enumerates within the
matrix-defined set rather than the
manifest-defined set. This is the intended
operator control: `--full` means full
within policy.

Rejected: gating after `relevance()`. That
would preserve the `always-required`
exemption for adversary/guard and would
still emit plan errors for extra agents
before the skip.

### D3. Remove hard-coded baseline

Delete the `always-required` branch in
`relevance()` (L1630-L1631):

```
if (reviewer.agent === "divisor-adversary"
 || reviewer.agent === "divisor-guard")
  return { include: true, always-required }
```

After D2, those agents are listed in
`advisor[mode]` for every mode in the
shipped matrix, so they pass the membership
gate — but inclusion now also depends on
`relevance()` scope matching, which is
conditional. Their canonical scopes
(`divisor-adversary`:
security/dependencies/standard;
`divisor-guard`: standard/cli-ux/documentation,
reviewer-manifest.ts L58-L70) do not cover
every category set `profileDiff` can emit:
`standard` is added only when the category
set is otherwise empty (index.ts L1417-L1420),
so a workflows-only diff yields
`categories: ["ci-cd"]` and BOTH baselines
scope-miss with the matrix untouched. An
operator who removes one from the matrix gets
the D2 skip — the desired behavior; a
category set that scope-misses them gets the
same result through `relevance()` — the
honest consequence of removing the exemption
(baselines become ordinary scope-matched
reviewers within the matrix-listed set).

Two consumers of the removed reason code
must be re-derived, not just re-commented
(verified at `applyTierCap()` L2046+ and
`TIER_CAP_PRIORITY` L2038):

1. **Floor.** The floor stops counting
   `always-required` reason codes (whose
   only emitter this decision deletes) and
   equals `baseline_scheduled_count` — the
   number of included agents in the
   baseline set
   (`divisor-adversary`, `divisor-guard`)
   that passed the membership gate and
   `relevance()` for the dispatched mode.
   A module constant (e.g.
   `BASELINE_REVIEWERS`) holds the set.
   The floor is zero whenever no baseline
   passed gate-plus-relevance — the
   operator removed both from the matrix
   for that mode, or the change's category
   set scope-missed them (see above);
   matrix-listing alone does not guarantee
   a nonzero floor.
2. **Priority order.** The top entry of
   `TIER_CAP_PRIORITY` renames
   `always-required` → `baseline` and keys
   off baseline-set membership (not reason
   code), so a matrix-scheduled baseline
   reviewer is retained ahead of
   alphabetical scope-matches. Scope-match
   and curator-relevant keep their
   positions.

This modifies FR-001 of the
`tier-agent-cap` capability (Previously
and Modified paragraphs, priority order,
and floor formula restated in
`specs/tier-agent-cap/spec.md` in this
change).

`full` mode needs no `fullPanelRuns()` change:
`fullPanelRuns(matrix)` (L1838-L1850) returns
a single standard-profile run shape invoked
per surviving agent (L2179); the `full` flag's
persona enumeration is Pass 1's
discovered-agents loop via the `relevance()`
short-circuit (L1627-L1628), which the D2
gate already filters — a non-matrix-listed
agent never reaches Pass 2, so `full`
enumerates only matrix-listed reviewers
through the gate alone.

Rejected: leaving the floor keyed to the
`always-required` reason code. With the
branch deleted, the count would silently
become zero and the cap could suppress
matrix-scheduled baselines — a regression
of FR-001's guarantee under the new
scheduling rules.

### D4. Stale-entry advisory rewording

Current advisory (L2256-L2259):

```
manifest reviewer <agent> was not among
the discovered agents (stale manifest entry);
it will not be scheduled. Remove the entry
or restore its agent file.
```

New advisory:

```
manifest reviewer <agent> was not among
the discovered agents and is listed in
the review matrix for at least one mode;
it will not be scheduled. Restore its
agent file or remove its matrix entries.
```

Two changes: (a) the condition gains a
matrix-listed check — a manifest entry
whose agent is not listed in any
`advisor[mode]` or `runs[mode]` is not
stale, it is intentionally disabled, so
no advisory fires; (b) the remediation no
longer suggests removing the manifest
entry, it suggests removing the agent's
matrix entries — its `advisor[mode]`
listings and `runs[mode]` entries (or
restoring the file).

Rejected: suppressing the advisory entirely
whenever the manifest entry's agent is
absent from the matrix but still in
`KNOWN_REVIEWERS` — the operator should
still be told when a matrix-listed
reviewer has no file.

### D5. Known-reviewer reconciliation

`parseReviewerManifest()` L149-L153 throws
`missing known reviewer entry for <agent>`
for every `KNOWN_REVIEWERS` key absent from
the parsed manifest. Under the new model,
a disabled-by-matrix reviewer still has a
manifest entry — the operator does not
remove it — so the check is not directly
triggered by a matrix edit. However, the
two mechanisms must be coherent: the
manifest stays the registry of shipped
reviewers, the matrix is the scheduling
policy. No code change to the manifest
parser is required to achieve the stated
done criteria, but the design records the
reconciliation: the `missing known reviewer`
check remains as a manifest-integrity
guard (it fires only when the manifest
file itself is edited to drop a reviewer),
while the dispatch-time skip is governed
solely by the matrix. Tests must assert
that a shipped manifest entry whose agent
is absent from the matrix does not produce
a plan error and does not trigger the
stale advisory.

If during implementation the check is
found to interfere with legitimate
operator workflows (for example, a fork
that trims the manifest), the fallback is
to narrow the check to a warning rather
than a throw — but that is not the
default path and must be justified in the
PR if taken.

### D6. Always semantics

`always[agent]` maps an agent to a profile
override consumed only inside `baseRuns()`'s
advisor branch:

```
selectedProfile = matrix.always[agent]
  ?? matrix.defaults[mode]
```

If `agent` is not in `advisor[mode]`, that
branch is never taken, so the `always`
entry has no effect. Decision: the entry is
inert — no warning, no error. Rationale:
the matrix is already noisy enough; an inert
`always` entry is harmless (it will apply
if the agent is later re-added to
`advisor`), and warning on it would penalize
the common case where an operator trims
`advisor` but leaves `always` untouched.
The template comment documents this:

```
# always: profile overrides consumed only
# when the advisor path generates a run.
# If an agent is not listed in `advisor`
# for a mode, its `always` entry is inert
# for that mode: no warning, no error.
```

`defaults[mode]` retains its current meaning:
the profile used when an advisor-listed
agent has no `always` override. It is not
affected by the membership gate.

### D7. Scaffold and template wording

`internal/scaffold/assets/uf/review-matrix.yaml`
L24-L27 changes from:

```
# Membership permits generated runs;
# reviewer capabilities still determine
# whether an agent is relevant to a
# particular review.
```

to:

```
# Membership decides which reviewers run:
# an agent runs in a mode only when the
# matrix lists it for that mode (in
# `advisor[mode]` or with a `runs[mode]`
# entry). Reviewer capabilities still
# determine relevance within that set,
# and `full` includes every matrix-listed
# reviewer for the mode.
```

`.uf/schemas/review-matrix/README.md` L5
changes from the current framing to:

```
explicit-first Divisor review dispatch.
Membership in the review matrix decides
which reviewers run in each mode; reviewer
capabilities determine relevance within
that set.
```

Both rewordings preserve the existing
comment about `always` (expanded per D6)
and do not alter any schema or default
values.

### D8. uf init preservation

`internal/scaffold/scaffold.go` persona
re-creation (L304-L311) is unchanged.
`uf init` installs every shipped persona
file regardless of the matrix. The matrix
controls only dispatch-time scheduling.
This is by design: the file on disk is
not the policy, the matrix is. Tests
assert that a reviewer removed from the
matrix still has its agent file after
`uf init`.

### D9. Dispatch-advisor skill contract update

The dispatch-advisor skill
(`.opencode/skills/dispatch-advisor/SKILL.md`)
describes the planner contract that D2/D3
change, so four statements are updated to
match the implemented behavior and synced
to the scaffold mirror (task 1.7):

1. **Plan Contract** — "Agents absent from
   both explicit and advisor configuration
   receive one host-model run" becomes
   matrix-membership semantics: an agent
   not listed for the dispatched mode plans
   as a `not-in-matrix` skip entry; no
   host-model fallback run exists.
2. **Full Panel** — "includes each
   discovered review-capable persona"
   becomes "includes every matrix-listed
   reviewer for the mode" (the D2 gate
   covers full mode; `fullPanelRuns` needs
   no change, see D3).
3. **Fail Closed** — "unknown discovered
   agent" in the INCONCLUSIVE trigger list
   is REPLACED, not deleted: extra
   discovered agents now plan as clean
   `not-in-matrix` skips, but a
   matrix-listed discovered agent missing
   from the reviewer manifest still appends
   a plan error and returns INCONCLUSIVE
   (RD-FR-068 scenario 3; task 3.1 (g)).
   The replacement names that surviving
   path.
4. **Baseline reviewers** — "Adversary and
   Guard remain baseline reviewers" becomes
   matrix-conditional: baselines are
   included only when matrix-listed and
   scope-matched; the tier-cap floor is
   `baseline_scheduled_count` (D3).

Expected delta: four statement
replacements within existing sections; no
new sections; approximately token-neutral.
The mirror at
`internal/scaffold/assets/opencode/skills/dispatch-advisor/SKILL.md`
is synced in task 4.1, and
`make lint-instructions` MUST stay green.

## Risks / Trade-offs

- **Matrix becomes a hard gate.** Operators
  who previously relied on the baseline
  exemption to keep adversary/guard running
  even when absent from `advisor` will see
  those reviewers stop if they edit the
  matrix to remove them. Accepted — that is
  the intended control, and the shipped
  matrix still lists both in every mode.

- **Extra agents silently skipped.** An
  operator who adds a local `divisor-*`
  agent file expecting it to run will see
  a `not-in-matrix` skip instead of a
  plan error. Accepted — the skip is
  machine-parseable and visible in the
  plan, and the error it replaces was
  never actionable without a matrix edit
  anyway. A follow-up could add an
  informational advisory for skipped
  discovered agents, but that is out of
  scope for this change.

- **Tier-cap floor shift.** Removing the
  hard-coded `always-required` count means
  the floor now equals
  `baseline_scheduled_count` (gate plus
  relevance). Two paths take it to zero:
  the operator removes both adversary and
  guard from the matrix for the mode, or
  the change's category set scope-misses
  them (a workflows-only diff yields
  `categories: ["ci-cd"]`, which intersects
  neither baseline's canonical scopes) with
  the matrix untouched. In both cases the
  tier cap can suppress remaining reviewers
  down to its configured value. Accepted —
  the operator path is an explicit opt-in,
  and the scope-miss path is the honest
  consequence of baselines becoming ordinary
  scope-matched reviewers; an operator who
  needs baselines on a narrow category set
  can add explicit `runs[mode]` entries or
  extend the reviewer's canonical scopes in
  a separate change.

- **Compensating pins.** The project
  mirror `.uf/review-matrix.yaml` is
  exempt from byte-identity
  (`projectOwnedPolicyMirrors` in
  `internal/scaffold/scaffold_test.go`);
  its replacement check is v3 schema
  validity
  (`TestReviewMatrixSchema_RepositoryPolicyValidates`),
  which comment rewording cannot affect.
  No Go test edit is expected for the
  rewording; if a pin does fail, fix the
  mirror content, not the pin.

- **Host-model fallback becomes
  unreachable.** With the gate ahead of
  scheduling, an included agent always has
  an `advisor[mode]` entry or a
  `runs[mode]` run, so `baseRuns()`'s
  host-model fallback branch is dead code
  for gated modes. Reviewers that
  previously ran via host-fallback — in
  this repository `divisor-determinism`,
  `divisor-linguist`, and
  `divisor-testing` — stop running until
  the operator lists them. The
  implementation-time operator decisions,
  recorded in the human-decision record,
  explicitly list all three personas in
  this repository's matrix advisor sets
  for all four modes:
  `divisor-determinism` and
  `divisor-linguist` preserve current
  coverage; `divisor-testing`, which
  previously reached panels via
  host-fallback on test-quality diffs and
  which `speckit-testreview` restricts
  selection to via matrix mode `code`,
  restores the test-architecture audit;
  the mechanism is mode-uniform either
  way.

- **Mirror drift window.** The live plugin
  and scaffold asset must stay
  byte-identical; the drift gate
  `TestEmbeddedAssets_MatchSource` is
  intentionally red from the first
  live-plugin edit until the sync task.
  Phase checkpoints gate the vitest suite
  only until then.

## Testing Strategy

- **Planner — matrix gate (D1/D2/D3):**
  drive `planReviewDispatch` with fixture
  matrices. Remove one reviewer from
  `advisor[code]` and assert the plan
  emits a `skip` with
  `reason_code: "not-in-matrix"` for that
  agent in a `code` review (normal mode).
  Repeat with `full: true` for the same
  `code` mode — still `not-in-matrix`.
  Assert other modes (`spec`, `triage`)
  still include the reviewer when it
  remains in their `advisor` lists. Assert
  the baseline reviewers (`divisor-adversary`,
  `divisor-guard`) are skipped when
  absent from the matrix — no
  `always-required` exemption.

- **Planner — explicit runs path:** a
  reviewer with no `advisor[code]` entry
  but with `runs.code[agent]` is included
  via the `runs` branch of the predicate.

- **Planner — extra agents (D2):** discover
  an extra `divisor-*` agent absent from
  the matrix and from the manifest; assert
  `not-in-matrix` skip, no plan error,
  no advisory. Variant: extra agent absent
  from matrix but present in manifest —
  same skip, still no error.

- **Advisory rewording (D4):** assert the
  stale-entry advisory no longer suggests
  removing the manifest entry; assert it
  does not fire for a manifest entry
  whose agent is absent from every
  `advisor[mode]` and `runs[mode]`.
  Assert it still fires for a matrix-listed
  agent whose file is missing.

- **Known-reviewer reconciliation (D5):**
  assert a shipped manifest entry whose
  agent is absent from the matrix does not
  produce a plan error and does not
  trigger the stale advisory.

- **Planner — tier-cap floor (D3):**
  matrix-listed baseline reviewers are
  retained over alphabetically earlier
  scope-matches; the floor drops to zero
  on both zero-floor paths — baselines
  unlisted for the mode, or baselines
  matrix-listed but scope-missed by the
  change's category set — matching task
  3.1(k) and the modified
  `tier-agent-cap` FR-001.

- **Planner — fail-closed:** a matrix
  with empty `advisor[code]` and no
  `runs.code` skips every discovered
  agent as `not-in-matrix` and still
  errors no-runnable-assessment.

- **Scaffold preservation (D8):** assert
  `uf init` still creates every shipped
  persona file regardless of the matrix.

- **Template/README assertion:** snapshot
  the new comment lines in the scaffold
  template and the README wording.

- **Suite sweep:** update any existing
  assertion that pinned the old advisory
  text or the old `always-required` reason
  code for baseline reviewers.

- **Gates:** `make plugin-test` (94 percent
  statements floor; gatekeeping: report
  and stop on failure, never adjust
  `.opencode/vitest.config.ts`) and
  `go test -race -count=1 ./internal/scaffold/...`
  after the mirror sync.
