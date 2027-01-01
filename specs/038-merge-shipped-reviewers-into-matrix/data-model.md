# Data Model: Merge Shipped Reviewers into Review Matrix

**Branch**: `038-merge-shipped-reviewers-into-matrix` | **Date**: 2026-04-18

## Entities

### Review Matrix (`uf/review-matrix.yaml`)

Policy document declaring dispatch membership. Fields (v3 extended):

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `version` | const `3` | Yes | Schema version |
| `profiles` | map `profileName → {model?, variant?}` | Yes | Must include `lightweight`, `standard`, `heavy`; 1–32 entries |
| `defaults` | `{code,spec,triage,feedback}: profileName` | Yes | Mode → profile mapping |
| `always` | `agentName → profileName` | No | Profile override when advisor generates a run; inert if agent not in `advisor[mode]` |
| `advisor` | `advisorModes` | No | `mode → agentName[]` (unique, ≤32 each). Membership gate: agent runs only when listed for mode via advisor or `runs` |
| `runs` | `runModes` | No | Explicit `mode → agentName → run[]` authoritative replacements |
| `disabled` | `disabledSpec` ← NEW | No | Suppression list; flat `agentName[]` (all modes) OR `mode → agentName[]` per-mode; optional, closed |
| `risk_augmentation` | `{enabled: bool, agents: agentName[]}` | No | Adds one adjacent-tier run when qualifying change |
| `limits` | limits | No | `max_personas` etc. preserved verbatim |

`profileName` `^[a-z][a-z0-9-]{0,31}$`, `agentName` `^divisor-[a-z0-9-]{1,63}$` (review-persona subset), `model`/`variant` as per schema.

**Invariants**:
- `disabled` MUST NOT coexist in both shapes at once (array vs object enforced by `oneOf`).
- Per-mode `disabled` keys MUST be subset of `{code,spec,triage,feedback}`, no extras.
- Every `disabled` entry MUST be known shipped review-capable identity (enum check in Go validator, not just pattern).
- No `additionalProperties` at root or nested closed objects.

### Shipped Reviewer

Subset of divisor personas that are review-capable in current `uf` release.

- **Source**: embedded assets `opencode/agents/divisor-*.md` + `reviewer-capabilities.yaml` projection.
- **Attributes**: `agentName`, `capability ∈ {review}` (others excluded from merge candidates).
- **Lifecycle**: Only currently shipped + review-capable count (FR-010); retired or custom agents never candidates.

### Disabled Entry

Single suppressed reviewer+mode pair derived from `disabledSpec`.

- **Flat form**: `disabled: [A, B]` ⇒ generates pairs `(A, code)`, `(A, spec)`, `(A, triage)`, `(A, feedback)` and similarly for `B`.
- **Per-mode form**: `disabled: { code: [A], triage: [B] }` ⇒ pairs `(A, code)`, `(B, triage)` only.
- **Empty**: `[]` or `{mode: []}` or missing key ⇒ zero pairs.
- **Precedence**: Disabled pair suppresses advisor membership and `runs` scheduling for that mode (FR-004).

### Superseding Pair

Named `(superseded, superseding)` reviewer pair consulted by the init merge and doctor.

- **List**: exactly one pair currently — `divisor-testing` superseded by `divisor-gaze-testing` (#1637: same test-quality ground, duplicate findings).
- **Source**: one shared named definition in `internal/scaffold`, consumed by the init merge and `internal/doctor` (which already imports scaffold); never a per-reviewer conditional, never duplicated (FR-020).
- **Effect**: superseder present in `advisor[mode]` ⇒ no merge add of the superseded reviewer for that mode (FR-005) and no doctor missing-reviewer advisory for it there (FR-011).
- **No dispatch effect**: scheduling stays membership-driven; a matrix that lists both reviewers of a pair runs both.
- **Direction**: the superseder (`divisor-gaze-testing`) is repo-locally enrolled, not part of the canonical shipped merge-candidate set, so a pair only ever suppresses; init never adds the superseder.
- **Well-formedness**: both members match the agentName pattern; superseded members are shipped review-capable; no self-pairs, no duplicate superseded entries, and no security-class superseded member (FR-017 definition) — validated by a fail-closed test on the shared definition that names the offending entry (FR-020).
- **Audit trail**: an init that skips a superseded reviewer for a mode names the reviewer and mode in the matrix "updated" report, mirroring FR-016's skipped-disabled line; no superseding suppression is silent.

### Dispatch Plan Entry

Output of `plan_review_dispatch` for agent×mode.

- **Fields**: `agent`, `mode`, `decision ∈ {run, skip}`, `reason ∈ {disabled, not-in-matrix, always, advisor, run, limit, risk} `, `source ∈ {advisor, explicit, risk}`, `profile`
- **New behavior**: When `(agent, mode)` is disabled pair, `decision=skip, reason=disabled` regardless of `full` flag or explicit `runs[mode][agent]` presence.
- **Audit trail**: skip entries with reason `disabled` MUST
  remain visible in the plan output, and the dispatch summary
  MUST count them (FR-015); `uf init` names skipped-disabled
  reviewers in its "updated" report (FR-016).

### Doctor Advisory

Diagnostic emitted by `internal/doctor` when `(shippedReviewer, mode)` state is `missing = advisor[mode] ∌ agent && disabled ∌ (agent,mode) && superseding pair does not cover (agent,mode)`.

- **Payload**: `reviewer`, `mode`, `message: "shipped reviewer '{agent}' missing from '{mode}' advisor and not disabled — re-run 'uf init' or add to disabled[{mode}]"`
- **Suppressed** when a disabled pair exists for that mode, or when a superseding reviewer for the agent is listed in that mode (FR-020),
  except that a disabled security-class reviewer (any
  persona whose `scopes` in `reviewer-capabilities.yaml`
  includes `security`) emits a distinct warning advisory
  (FR-017).

## Relationships

```
Review Matrix (1) ──contains──▶ Disabled Entry (0..N)
    │                          ▶ Advisor Entry (0..N per mode)
    └─derives──▶ Dispatch Plan Entry (0..N) ──filtered by──▶ Disabled Entry
Shipped Reviewer (1) ──evaluated against──▶ (Advisor Entry ∪ Disabled Entry ∪ Superseding Pair) ──produces──▶ Doctor Advisory
```

## Validation & State Transitions

1. **Load**: Parse YAML → JSON Schema validate (`v3.schema.json` with `disabled`) → Go shipped-enrollment validate.
2. **Merge (uf init plain)**: For each shipped reviewer ×
   mode where `advisor[mode] ∌ agent && disabled pair ∌
   (agent,mode) && no superseding reviewer of agent ∈
   advisor[mode]` (FR-005/FR-020) → append agent to
   `advisor[mode]`
   preserving order + comments → report `Updated:
   uf/review-matrix.yaml (added divisor-X → [modes])`
   (FR-005/007). No change ⇒ not reported (US1 acceptance
   scenario 2; SC-006).
3. **Dispatch**: Filter before run generation; `disabled` wins over `runs` (FR-004). Full mode still filtered.
