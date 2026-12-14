## Why

`uf init` installs `.opencode/commands/uf.run-pipeline-plan.md`
into every project, from the byte-identical copy under
`internal/scaffold/assets/`. Its guardrails were written for the
uf repository itself:

- **PR targeting** hardcodes the parent
  `unbound-force/unbound-force` repo with head `jflowers:<branch>`,
  and the `/uf.finale` delegation prompt repeats that target.
- **Scaffold drift sync** names `internal/scaffold/assets/...` and
  `TestEmbeddedAssets_MatchSource`, which exist only in uf.
- **Stray file removal** (guardrail and disk-handoff row) targets
  `internal/scaffold/AGENTS.md`, also uf-only.

In any other project these rules point the orchestrator at a
repository and fork that are not its own, and at files that do
not exist. The unbound-force website's page for the command now
notes the limitation (unbound-force/website#692).

## What Changes

- PR targeting follows `/uf.finale`'s fork detection
  (`uf_finale_pr_context` → `isFork`, `forkParent`): the fork
  parent with head `<fork-owner>:<branch>` when `origin` is a
  fork, else `origin`. The delegation 2 prompt carries that rule
  instead of a fixed repository. In the uf repo this resolves to
  the same target as before.
- Scaffold drift sync and stray file removal move under a
  **uf repository only** condition: they apply only when the
  project root contains `internal/scaffold/assets/`.
- The disk-handoff row checks the stray file only in the uf
  repository.

The canonical and embedded copies stay byte-identical, so
`TestEmbeddedAssets_MatchSource` needs no exception.

## Capabilities

### New Capabilities
- None

### Modified Capabilities
- `run-plan-command`: Guardrails and the `/uf.finale` delegation
  prompt are repository-agnostic; uf-only rules are conditional.

### Removed Capabilities
- None

## Impact

- **Files affected**: `.opencode/commands/uf.run-pipeline-plan.md`
  and `internal/scaffold/assets/opencode/commands/uf.run-pipeline-plan.md`
- **Behavioral change**: Projects scaffolded by `uf init` stop
  receiving PR-target and file rules for the uf repository. In
  the uf repository, behavior is unchanged.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

The orchestrator reads the PR target from `/uf.finale`'s own
artifact (`uf_finale_pr_context`) instead of a hardcoded value.

### II. Composability First

**Assessment**: PASS

The scaffolded command now works standalone in any project, with
no dependency on the uf repository's layout or owner.

### III. Observable Quality

**Assessment**: N/A

No change to machine-parseable output.

### IV. Testability

**Assessment**: PASS

Both copies stay byte-identical, so the existing drift and
command-contract tests keep covering the file.

### V. Security by Default

**Assessment**: PASS

Removing a hardcoded fork owner means a scaffolded project can no
longer be pointed at a third party's fork as the PR head.
