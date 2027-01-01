# Design: remove-website-rule-from-constitution

## Context

The constitution template is carried in two related files
that both contained the bullet but are not byte-identical:

- `.specify/memory/constitution.md` — the org constitution
  (v1.4.0), the runtime source for this repo.
- `internal/scaffold/assets/specify/memory/constitution.md`
  — the `embed.FS` starter template (v1.3.1) that
  `internal/scaffold` deploys into target repos. The
  starter template is the source of truth for what `uf init`
  deploys; drift tests skip `specify/` assets (see
  `scaffold_test.go:TestEmbeddedAssets_MatchSource`), so no
  drift test compares the pair. The files diverged at
  dfb14133, which amended only the org file.

Both carry the same Cross-Repo Documentation bullet at
`.specify/memory/constitution.md` L290-L298 (mirror
L253-L259):

```
- **Cross-Repo Documentation**: When a change affects
  user-facing behavior, hero capabilities, CLI commands,
  or workflows, a GitHub issue MUST be created in the
  `unbound-force/website` repository …
```

`isNeverOverwrite` (`internal/scaffold/scaffold.go:810`)
returns true for `specify/memory/constitution.md`, so even
`uf init --force` preserves an existing constitution. The
mirror fix alone cannot heal already-scaffolded repos.

`internal/doctor/checks.go` already implements advisory
scaffold checks (e.g., `checkStaleAgentModelPins`,
`checkOpencodeGitignoreVisibility`). The doctor is the
established surface for sticky-template migration hints.

Prior removal of the same hard-coded target from
`divisor-curator` (cfd5b68c) and the open #825 Website gate
in `uf.agent-brief.md` confirm the pattern: org-specific
routing does not belong in cross-repo templates.

## Goals / Non-Goals

### Goals

- Remove the Cross-Repo Documentation bullet from both
  constitution template copies so fresh `uf init` deploys a
  clean constitution.
- Add a `uf doctor` advisory that detects the rule in an
  existing constitution, guiding owners to delete it.
- Preserve all other constitution text verbatim; no
  rewording or reformatting.
- Keep both files' remaining text unchanged except the
  bullet deletion (no byte-identity invariant exists).

### Non-Goals

- Automatically editing existing constitutions — doctor only
  warns; mutation would break `isNeverOverwrite` semantics
  and surprise owners.
- Changing the Development Workflow section's remaining
  bullets, governance text, or version header.
- Addressing #825 (`uf.agent-brief.md` Website gate) — that
  change tracks separately.
- Adding new constitution principles or changing the
  constitution version semantics.

## Decisions

### D1 — One bullet removed, nothing else

The fix deletes the entire Cross-Repo Documentation bullet
(the bold lead plus its three sentences) from
`.specify/memory/constitution.md` and the mirror. The
surrounding bullets (Phase Discipline above, Governance
below) retain their exact wording and blank-line spacing.
Rationale: minimal diff, no reinterpretation risk, and the
remaining bullets form a coherent Development Workflow
section without the removed item.

Alternative considered: replace the bullet with a generic
"track documentation updates in the project's own docs
repo." Rejected — a template cannot know the correct docs
destination for an arbitrary target repo; any replacement
would be equally presumptive.

### D2 — Both template files edited together

The runtime file and the `embed.FS` mirror are updated in
the same commit. No drift test compares the pair (`specify/`
assets are exempt in
`scaffold_test.go:TestEmbeddedAssets_MatchSource`); both
files are edited together and verification is the
`unbound-force/website` anchor absence in each file plus a
green scaffold suite. Constitution alignment
(§III Observable Quality): the embedded starter template is
the source of truth for what `uf init` deploys.

### D3 — Doctor advisory, not a gate

The new check lives in `internal/doctor/checks.go` alongside
the existing Scaffolded Files group (or a dedicated advisory
helper called from the doctor run). It:

- Reads `specify/memory/constitution.md` (and, when
  `TargetDir` differs from repo root, the target dir's copy)
  with a plain substring/regex scan for
  `unbound-force/website`.
- Returns `Severity: Warn` (never `Fail`) with message
  pointing to the file and hint to delete the bullet.
- Is advisory-only so CI stays green for repos that kept the
  rule intentionally.

Rationale: Warn matches `checkStaleAgentModelPins` precedent
for sticky-template advisories. Fail would block CI on a
legacy content issue that is not a functional regression.

Alternative considered: a `Fix` hint that auto-edits the file.
Rejected — `isNeverOverwrite` exists because constitutions are
user-owned after scaffold; auto-mutation would contradict it.

### D4 — Match robustness

The scan matches `unbound-force/website` case-insensitively
and tolerates surrounding markdown variations (bold, link,
plain text). A single canonical anchor is sufficient because
the removed bullet is the only place the template references
that repo. No regex over the whole constitution semantics is
needed.

### D5 — No version bump in this design

The constitution `**Version**:` header is unchanged by this
change. The template's version reflects org-constitution
semantics (governed by its own amendment process); a bullet
removal from the deployed template without an org-principle
change does not by itself trigger a MAJOR/MINOR bump. The
implementer MAY bump `Last Amended` if the project decides
the template change warrants it, but the design does not
require it.

Alternative considered: bump version. Rejected to avoid
implying a governance change when only a deployment bug is
fixed. The org constitution supersedes hero constitutions
regardless of version parity.

### D6 — Migration is owner action

Already-scaffolded repos migrate by deleting the bullet
from `.specify/memory/constitution.md` when `uf doctor`
warns. No `uf init --force` or migration script is needed.
Documentation (proposal §Impact) records this path.

## Risks / Trade-offs

| Risk | Mitigation |
|------|------------|
| One file missed in edit | Edit both files in same change; verify `unbound-force/website` absent in both files and scaffold suite green |
| Doctor false positive on repos that intentionally reference `unbound-force/website` | Warn only, message notes the rule is legacy and removable if unintended |
| Owners miss the advisory | `uf doctor` runs in `uf init` post-step output and in CI when configured; proposal notes the path |
| Re-intro of the bullet in a future edit | Review checklist notes the anchor string |

## Constitution Alignment Reference

Per proposal §Constitution Alignment: I PASS, II PASS,
III PASS, IV PASS, V N/A, VI N/A. The design preserves
those assessments: no new cross-repo coupling (D3 advisory
is local), composable template (D1), observable doctor
output (D3), testable scan (D4).
