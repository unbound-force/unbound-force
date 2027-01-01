# Proposal: remove-website-rule-from-constitution

## Why

The constitution template deployed by `uf init` contains a
Cross-Repo Documentation rule (`.specify/memory/constitution.md`
L290-L298, mirrored at
`internal/scaffold/assets/specify/memory/constitution.md`
L253-L259):

> When a change affects user-facing behavior, hero
> capabilities, CLI commands, or workflows, a GitHub
> issue MUST be created in the `unbound-force/website`
> repository.

This rule is hard-coded to the Unbound Force website repo and
does not belong in a template deployed to every repo. Repos
outside the Unbound Force organization that run `uf init`
inherit a MUST requirement to file issues on
`unbound-force/website`, and agents checking constitution
compliance enforce it. One non-UF repo filed 26 docs issues
on the website repo before the rule was discovered; others
still carry it.

The template copy is sticky: `isNeverOverwrite` in
`internal/scaffold/scaffold.go` (L809-L810) protects
`specify/memory/constitution.md` from overwrite even with
`--force` (see #585), so every already-scaffolded repo
retains the rule after any template fix.

Prior work removed the same hard-coded target from
`divisor-curator` (cfd5b68c) and flagged the stale Website
gate in `uf.agent-brief.md` (#825). The constitution template
is the remaining hard-coded occurrence.

Fixes #1618.

## What Changes

- Remove the Cross-Repo Documentation bullet from the
  constitution template, in both the runtime source
  (`.specify/memory/constitution.md`) and its embedded
  scaffold mirror
  (`internal/scaffold/assets/specify/memory/constitution.md`).
  No other constitution text is changed; the remaining
  Development Workflow bullets (Branching, Code Review,
  Continuous Integration, Releases, Commit Messages,
  Spec-Driven Development, Gatekeeping Integrity, Phase
  Discipline) stay verbatim.

- Add a `uf doctor` advisory check that flags an existing
  constitution still containing the rule, so owners of
  already-scaffolded repos learn to delete it. The check
  MUST be advisory (Warn, never Fail), MUST match the
  `unbound-force/website` reference robustly, and MUST NOT
  block CI.

- Because existing constitutions are never overwritten, the
  advisory is the only migration path for already-scaffolded
  repos. Fresh `uf init` deploys a constitution without the
  rule.

## Capabilities

### Modified Capabilities
- `scaffold-constitution`: the scaffolded constitution
  template no longer carries the Cross-Repo Documentation
  rule.
- `doctor`: `uf doctor` gains an advisory check for
  constitutions still containing the rule.

### Removed Capabilities
- None as a capability — one constitution bullet is removed
  (captured as a REMOVED requirement in the scaffold delta).

## Impact

- **Constitution template**: one bullet removed from two
  related files — org constitution (v1.4.0,
  `.specify/memory/constitution.md`) and starter template
  (v1.3.1,
  `internal/scaffold/assets/specify/memory/constitution.md`);
  files diverged at dfb14133 which amended only the org
  file. No drift test compares the pair (`specify/` assets
  are exempt); the starter template is the source of truth
  for `uf init`.
- **Doctor**: one new advisory check group result (Warn
  severity). No new dependencies, no new config.
- **Already-scaffolded repos**: advisory only; no automatic
  file mutation. Owners delete the bullet by hand.
- **Fresh scaffolds**: no `unbound-force/website` reference
  in the deployed constitution.
- **No breaking change**: downstream repos that kept the
  rule intentionally can keep it; doctor only warns.

## Constitution Alignment

Assessed against the Unbound Force org constitution
(`.specify/memory/constitution.md`).

### I. Autonomous Collaboration

**Assessment**: PASS

The change removes cross-repo coupling in the template. The
template no longer directs repos outside the organization to
file issues on a specific external repo, which aligns with
heroes collaborating through well-defined artifacts, not
runtime or issue-tracker coupling. The doctor advisory
communicates through the local diagnostic output, not a
cross-repo side effect.

### II. Composability First

**Assessment**: PASS

The scaffolded constitution becomes composable: a repo
scaffolded outside Unbound Force no longer inherits a
MUST requirement tied to an external website repo. The
template is independently usable without carrying
organization-specific documentation routing. No new mandatory
dependencies are introduced.

### III. Observable Quality

**Assessment**: PASS

The doctor advisory extends observable quality: `uf doctor`
produces machine-parseable diagnostic output with provenance
that surfaces stale template content. The fix also improves
the quality signal by removing a false MUST that previously
produced spurious compliance failures in non-UF repos.

### IV. Testability

**Assessment**: PASS

Both code paths are testable in isolation: template content
is verified by anchor-substring checks in both files
(SC-FR-001) and the scaffold suite — no drift test compares
the pair (`specify/` assets are exempt) — and the doctor
check is a pure file-content scan with no external service
dependency.

### V. Security by Default

**Assessment**: N/A

No secrets, credentials, or trust boundaries are affected.

### VI. Deterministic Execution

**Assessment**: N/A

No agent prose or tool-chain changes; the doctor check is a
deterministic file-content scan.

## Originating Issue

Closes #1618.
