# Research: Merge Shipped Reviewers into Review Matrix

**Branch**: `038-merge-shipped-reviewers-into-matrix` | **Date**: 2026-04-18 | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)

## Shipped Reviewer Source of Truth

**Decision**: Canonical shipped set is derived from embedded persona registry at `internal/scaffold/assets/opencode/agents/divisor-*.md` — the same assets `uf init` deploys — filtered to review-capable personas (agents with `review` capability). The runtime helper is `.opencode/lib/reviewer-manifest.ts` / scaffold's reviewer-capabilities projection (`internal/scaffold/assets/uf/reviewer-capabilities.yaml`). `uf init` merge must call the Go-side helper that enumerates shipped review-capable identities; it MUST NOT consult `.uf/review-matrix.yaml` itself or `advisor` contents as candidate source (FR-010).

**Alternatives**: Deriving from `advisor` union of canonical template — rejected because template is deployment artifact, not registry; deriving from live filesystem `.uf/` — rejected due to stale/missing state per P1 story.

## Disabled Field Shape & Validation

**Decision**: `disabled` is optional and closed at both levels. Accept exactly one of:
1. **Flat list**: `disabled: [agentName, ...]` where `agentName` matches `^divisor-[a-z0-9-]{1,63}$` and each entry is known shipped review-capable identity; applies to all modes. Rendering uses Go `agentArray` semantics (uniqueItems, max 32).
2. **Per-mode map**: `disabled: { code: [agentName...], spec: [...], triage: [...], feedback: [...] }` where keys are exactly the four mode names, each value is an `agentArray`. No other keys permitted. Empty array ≡ no suppression for that mode.

Reject: non-array type, mixed shape (array elements that are
maps), unknown mode keys, unknown agent names, pattern
violations (including wrong-case names and names longer
than 63 characters), `null` entries, empty string,
duplicate entries (uniqueItems), lists longer than 32
entries (maxItems). Schema enforces shape via `oneOf` +
`additionalProperties:false`; the Go validator adds the
shipped-enrollment check (membership) after the schema
pass, surfacing `unknown shipped reviewer` before
merge/dispatch (FR-002 acceptance scenario 4). The
validation error names the offending entry and leaves the
matrix file unmodified.

**Alternatives**: Allow arbitrary string lists — rejected violates FR-002; allow partial shipped + custom suppression — rejected scope creep, `disabled` is reviewer-persona only.

## YAML Comment Preservation

**Decision**: Reuse the same YAML library path that existing scaffold preserving operations already use for `uf/review-matrix.yaml`. Prior artifacts state inline comments are preserved best-effort where library permits and MUST NOT be silently dropped by rewrite-only path (Assumption). Implementation must read with comment-retaining parser (`gopkg.in/yaml.v3` Node decode or `goccy/go-yaml` comment-aware round-trip already present in `scaffold.go` paths) and only append missing advisor entries, leaving all other nodes, ordering, spacing, and comments byte-identical except inserted lines (FR-006 + SC-006). Add test that matrix with inline comments + custom `always`/`runs`/`limits`/`profiles` survives merge unchanged except added advisor lines.

**Alternatives**: Full remarshal via `yaml.Marshal` — rejected drops comments and reorders keys, violating FR-006.

## Dispatch Precedence

**Decision**: Planner applies `disabled` check first per mode, before `always` profile overrides, advisor membership, and `runs` explicit overrides. In `full` mode, which otherwise includes every matrix-listed reviewer, `disabled` still suppresses (FR-003). `runs[mode][agent]` is skipped with `reason: disabled` when `disabled` covers that agent+mode (FR-004). This is implemented in `opencode/plugins/review-dispatch/index.ts` call path (`plan_review_dispatch`) and mirrored in Go doctor helper for consistency.

## Merge & Reporting (precedent)

**Decision**: Follow `internal/scaffold/plugin_activation.go`
precedent (`preservePluginRuntimeDependencies` reporting):
`uf init` plain run reports the matrix file under the
"updated" group and names reviewers added per mode. When file
unchanged (already complete or fully disabled), no spurious
update (P1 acceptance 2). Implementation hooks into
`scaffold.Run` result aggregation — `Result.Updated` includes
`uf/review-matrix.yaml` only when at least one advisor
insertion occurred, with detail string listing `added:
divisor-testing → [code, spec, triage, feedback]`. The merge
writes atomically (temporary file plus rename in the target
directory); on any I/O failure the on-disk matrix stays
byte-identical to its pre-merge state, the error names the
file, and init exits non-zero (FR-018).

## Superseding Pairs

**Decision**: One shared, named list of superseding pairs — currently exactly `divisor-testing` superseded by `divisor-gaze-testing` (#1637: same test-quality ground; running both duplicates findings) — is consulted by the init merge (FR-005/FR-008) and the doctor missing-reviewer check (FR-011). When the superseding reviewer is present in `advisor[mode]`, the superseded reviewer is not added there by init and not flagged missing there by doctor; in modes without the superseder it stays a normal candidate/subject. The list is data (pairs), never a hardcoded per-reviewer `if`, and is defined once (scaffold), consumed by both the scaffold merge and `internal/doctor` (which already imports scaffold). Dispatch is unaffected: scheduling stays membership-driven, so a matrix that explicitly lists both reviewers of a pair runs both. This is what keeps this repository's own post-#1637 matrix (gaze-testing listed, testing dropped) stable across plain init runs. The list is validated by a fail-closed test (FR-020): both members match the agentName pattern, superseded members are shipped review-capable, no self-pairs or duplicate superseded entries, and no security-class reviewer (FR-017) is ever a superseded member — so a future pair can never silently disable the security review layer. Superseding suppression is observable like `disabled` suppression: init names skipped-superseded reviewers per mode in the matrix "updated" report.

**Alternatives**: Hardcoded per-agent conditionals in merge and doctor — rejected: scattered, unauditable, and exactly what the issue forbids. A `superseded_by` field in `reviewer-capabilities.yaml` — rejected: the superseder (`divisor-gaze-testing`) is repo-locally enrolled and not part of the canonical shipped enrollment that file describes; release substitution policy is not capability data. A user-facing matrix key — rejected: the pair list is release policy, not user configuration; user suppression already has `disabled`.

## Doctor Advisory

**Decision**: `internal/doctor` gains a check that loads both shipped enrollment and parsed `review-matrix.yaml` (with schema-validated `disabled`). For each mode+shipped reviewer, if reviewer absent from `advisor[mode]` AND not under `disabled` (flat or per-mode branch) for that mode AND not superseded there (FR-020), emit advisory naming reviewer+mode with suggestion `re-run uf init` or `explicitly disable`. When reviewer present in `disabled` for that mode, no advisory (P2 acceptance 2); when a superseding reviewer is listed there, no advisory either (P2 acceptance 4). Doctor runs unconditionally; not gated on `uf init` version.

## Suppression Observability

**Decision**: Disabling a reviewer is a privilege decision
and MUST leave an audit trail (Constitution Principle V).
Three surfaces: (1) the dispatch plan output carries every
disabled skip as an entry with `reason: disabled` plus a
summary count, in normal and full mode (FR-015); (2) `uf
init` names reviewers skipped because they are disabled in
the matrix file's "updated" report line (FR-016); (3) `uf
doctor` emits a distinct warning when a security-class
  reviewer (any persona whose `scopes` list in
  `reviewer-capabilities.yaml` includes `security`) is
  disabled for any mode — the
missing-not-disabled advisory stays suppressed, but the
disabled-state warning does not (FR-017). No suppression is
silent.

## Template & Comment Corrections

**Decision**: 
- Canonical `internal/scaffold/assets/uf/review-matrix.yaml` header for `advisor` now directs users to `disabled` for opt-out, not removal from advisor (FR-012). Include commented empty `disabled` block showing both shapes as discoverable control (FR-014): e.g. commented `# disabled: []` and per-mode example `# disabled: { code: [] }`.
- `internal/scaffold/scaffold.go` comment above `if relPath == "uf/review-matrix.yaml"` line 790 now reads `// The matrix is a project-owned extension point: plain init preserves user configuration and merges shipped reviewers subject to disabled` — stating only user-ownership, not force protection (FR-013).
- `schemas/review-matrix/README.md` and
  `.uf/schemas/review-matrix/README.md` (kept identical)
  document `disabled` shapes and membership-gated dispatch.

## Migration Note

No distinction between prior deliberate removal vs never-added on first post-ship init (Assumption + FR-008), subject to the superseding-pair exception (FR-020): `divisor-testing` is not re-added to modes that list `divisor-gaze-testing`. CHANGELOG under Unreleased must state `reviewer kept out intentionally MUST be listed under disabled` and note the pair exception.
