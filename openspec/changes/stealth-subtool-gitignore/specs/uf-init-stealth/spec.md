## ADDED Requirements

### Requirement: Sub-tool edits to the ignore file are reverted

Stealth mode MUST leave the target's root `.gitignore` as it was
before the run when a sub-tool edits it, whether the file is
tracked or untracked. Stealth mode MUST still run the sub-tools.

#### Scenario: Dewey appends to a tracked .gitignore

- **GIVEN** a repository with a tracked `.gitignore`
- **AND** `dewey` is installed and appends its paths to the
  `.gitignore` where it runs
- **WHEN** `uf init --stealth` runs
- **THEN** `dewey init` runs in the target
- **AND** `.gitignore` is byte-identical to its pre-init content

#### Scenario: Dewey appends to an untracked .gitignore

- **GIVEN** a repository with an untracked `.gitignore`
- **AND** `dewey` is installed and appends its paths to it
- **WHEN** `uf init --stealth` runs
- **THEN** `.gitignore` is byte-identical to its pre-init content

#### Scenario: Normal init keeps dewey's entries

- **GIVEN** the same repository
- **WHEN** `uf init` runs without `--stealth`
- **THEN** dewey's entries stay in `.gitignore`
