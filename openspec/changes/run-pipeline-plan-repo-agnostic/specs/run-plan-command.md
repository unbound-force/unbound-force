## MODIFIED Requirements

### Requirement: Guardrails

The command MUST enforce the following guardrails in every
project:

- **Explicit staging**: The orchestrator MUST NOT stage or commit
  anything itself — staging happens inside the delegated commands
  under their own contracts. Should the orchestrator ever stage
  files, it MUST stage explicitly; `git add -A` and `git add .`
  are forbidden at the orchestrator level
- **No force-push**: `git push --force` is forbidden. Only
  `git push --force-with-lease` is allowed
- **PR targeting**: The PR target MUST come from `/uf.finale`'s
  fork detection (`uf_finale_pr_context` → `isFork`,
  `forkParent`), never from a hardcoded repository or owner. When
  `origin` is a fork, the PR targets the fork parent with head
  `<fork-owner>:<branch>`; otherwise it targets `origin`
- **Closes linkage backstop**: `/uf.finale` threads `Closes #N`
  into the PR body from `originating_issue`; the orchestrator
  MUST verify the created PR body contains `Closes #N` for each
  issue in the work item (via `gh pr view <N> --json body`) and,
  when a line is missing, append it via `gh pr edit <N>`
- **No auto-merge**: The PR MUST NOT be merged automatically; it
  stays open for human review

The command MUST enforce the following guardrails only when the
project root contains `internal/scaffold/assets/` (the uf
repository and its forks), and MUST skip them otherwise:

- **Scaffold drift sync**: Any canonical `.opencode/` or
  `openspec/` change MUST sync its
  `internal/scaffold/assets/...` copy byte-identically, else
  `TestEmbeddedAssets_MatchSource` fails
- **Stray file removal**: Any untracked
  `internal/scaffold/AGENTS.md` MUST be removed before staging
  (never commit it)

Previously: PR targeting required the parent
`unbound-force/unbound-force` repo with head `jflowers:<branch>`,
and scaffold drift sync and stray file removal applied in every
project.

#### Scenario: PR targeting on a fork

- **GIVEN** `origin` is a fork and `uf_finale_pr_context` reports
  `isFork: true` with `forkParent`
- **WHEN** the `/uf.finale` delegation creates the PR
- **THEN** the PR MUST target `forkParent` with head
  `<fork-owner>:<branch>`

#### Scenario: PR targeting without a fork

- **GIVEN** `origin` is not a fork
- **WHEN** the `/uf.finale` delegation creates the PR
- **THEN** the PR MUST target `origin`
- **AND** the command MUST NOT name any fixed repository or owner

#### Scenario: uf-only rules skipped outside uf

- **GIVEN** the project root has no `internal/scaffold/assets/`
- **WHEN** the orchestrator applies its guardrails
- **THEN** it MUST NOT apply scaffold drift sync or stray file
  removal
- **AND** the disk-handoff check before `/uf.finale` MUST verify
  only that the tree is on the item's feature branch
