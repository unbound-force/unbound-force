## ADDED Requirements

### Requirement: Specify keep mode leaves installed commands alone

When the `.specify/scripts` sentinel does not exist but a file
matching `.opencode/commands/speckit.*.md` does, `uf init` MUST
run the specify delegation as `specify init --here
--integration none --offline --force` instead of the first-time
invocation. That invocation creates `.specify/scripts` and the
shared `.specify/` scaffolding, writes no agent files, and
preserves an existing `.specify/memory/constitution.md`, so the
customized commands already in the repo stay as they are and
the customizations refresh owns them.

#### Scenario: Fresh clone of a repo that ignores .specify/scripts

- **GIVEN** a repo with customized speckit command files and a
  `.uf/init.lock.json` that records them
- **AND** no `.specify/scripts` directory
- **WHEN** `uf init` runs the specify delegation
- **THEN** the command executed MUST be `specify init --here
  --integration none --offline --force`
- **AND** the speckit command files MUST keep their content
- **AND** the result MUST include a subToolResult with name
  `.specify/` and action `initialized`

#### Scenario: No speckit commands yet

- **GIVEN** a target directory with no `.specify/scripts` and
  no `.opencode/commands/speckit.*.md`
- **WHEN** `uf init` runs the specify delegation
- **THEN** the command executed MUST be `specify init --here
  --integration opencode --offline --force`

#### Scenario: Keep mode still preserves user-owned memory

- **GIVEN** a repo with a `.specify/memory/constitution.md`
  the user owns
- **WHEN** keep mode runs `specify init` with `--force`
- **THEN** the constitution MUST keep its content

## MODIFIED Requirements

None.
