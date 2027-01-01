## ADDED Requirements

### Requirement: Keep-mode stock scripts are fixes, not edits

A locked Speckit script whose content differs from its lock
hash but whose lint-fixed form (`fixScriptLint`) hashes to the
lock value MUST classify as a missing shellcheck fix, not a user
edit: it is the stock script `uf init`'s own keep-mode `specify
init --integration none` writes over the fixed one in a fresh
clone of a repo that ignores `.specify/scripts`. A refresh MUST
restore the fixed script instead of stopping with "it would
overwrite edits". The classification MUST NOT fire for accepted
files, for paths that are not Speckit scripts, or when the
fixed form does not match the lock — content that is genuinely
edited, including stock scripts from a specify version other
than the one the lock records, stays a blocking edit.

#### Scenario: Stock script over a fixed, locked one

- **GIVEN** a repo whose lock records the lint-fixed hash of a
  `.specify/scripts/bash/*.sh` file
- **AND** the file on disk holds the stock, unfixed form
- **WHEN** `uf init` inspects customizations
- **THEN** the file MUST be reported as missing its shellcheck
  fixes
- **AND** it MUST NOT be reported as edited

#### Scenario: A real edit still blocks

- **GIVEN** the same repo with one command file edited by a
  user
- **AND** a refresh needed for another reason
- **WHEN** `uf init` runs that refresh
- **THEN** it MUST stop, naming only the edited file
- **AND** the edit MUST survive

#### Scenario: Accepted edits are never reclassified

- **GIVEN** a Speckit script accepted with `uf init --accept`
- **WHEN** `uf init` inspects customizations
- **THEN** the file MUST NOT be reported as missing shellcheck
  fixes

## MODIFIED Requirements

None.
