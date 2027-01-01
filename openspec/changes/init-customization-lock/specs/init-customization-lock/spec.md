## ADDED Requirements

### Requirement: Customized refresh

When a refresh is needed, `uf init` MUST generate the stock Speckit
and OpenSpec files in a staging directory, run `/uf.init` there
through OpenCode, check the result, copy it into the repo and write
`.uf/init.lock.json`. The model MUST NOT have access to the repo.

#### Scenario: Old files are refreshed

- **GIVEN** a repo with old Speckit and OpenSpec files
- **WHEN** `uf init` runs and the model's output passes the checks
- **THEN** the files match that output and the lock records their
  hashes, the tool versions and the instructions hash

#### Scenario: Nothing changed

- **GIVEN** a repo whose lock still matches
- **WHEN** `uf init` runs, with or without `--force`
- **THEN** no model runs and these files do not change

#### Scenario: Failed run or check

- **GIVEN** a refresh whose model run or check fails
- **WHEN** `uf init` ends
- **THEN** the previous files and lock are unchanged and the exit
  code is non-zero

#### Scenario: OpenCode is missing

- **GIVEN** a repo that needs a refresh and no `opencode` binary
- **WHEN** `uf init` runs
- **THEN** it says the customizations are pending and exits non-zero

#### Scenario: Installed tool is older

- **GIVEN** a lock written with a newer Speckit than the installed one
- **WHEN** `uf init` runs
- **THEN** the files are not downgraded

### Requirement: Result checks

`uf init` MUST reject a result that lacks a rule, has an exclusive
rule in the wrong file, loses or changes stock text or frontmatter,
or changes any other file.

#### Scenario: Wrong guardrails

- **GIVEN** model output with the spec-phase guardrails in
  `speckit.implement.md`
- **WHEN** the result is checked
- **THEN** it is rejected and the message names the file and rule

### Requirement: Deliberate edits

A refresh MUST NOT overwrite an edited file unless `--force` is
given, and MUST NOT overwrite an accepted file at all.
`uf init --accept <path>` MUST record an edited file as accepted, and
MUST refuse one that fails the rule checks.

#### Scenario: Edited file blocks a refresh

- **GIVEN** a locked file that was edited, and a newer Speckit
- **WHEN** `uf init` runs without `--force`
- **THEN** it exits non-zero, names the file and changes nothing

#### Scenario: Accepted file survives

- **GIVEN** an accepted file and a newer Speckit
- **WHEN** `uf init --force` runs
- **THEN** the other files are refreshed and that one is not

### Requirement: Drift report

`uf doctor` MUST report edited files, outdated versions, changed
instructions and rule failures as separate results, without a model
or network access.

#### Scenario: Wrong rule behind a matching hash

- **GIVEN** a `speckit.implement.md` with the spec-phase guardrails
  whose hash matches the lock
- **WHEN** `uf doctor` runs
- **THEN** it reports a failure for that file
