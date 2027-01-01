## MODIFIED Requirements

### Requirement: Customized refresh

When a refresh is needed and an installed Speckit or OpenSpec version
differs from the supported one, `uf init` MUST print the installed
and supported versions, generate the stock files in a staging
directory, run `/uf.init` there through OpenCode, check the result,
copy it into the repo and write `.uf/init.lock.json` with `source`
set to `model`. The model MUST NOT have access to the repo. On the
supported versions the `shipped-spec-files` capability applies
instead.

Previously: every refresh ran the model.

#### Scenario: Old files are refreshed

- **GIVEN** a repo with old files and a Speckit version that is not
  the supported one
- **WHEN** `uf init` runs and the model's output passes the checks
- **THEN** the output names both versions, the files match the
  model's output, and the lock records their hashes, the tool
  versions, the instructions hash and `source: model`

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

- **GIVEN** unsupported versions, a repo that needs a refresh and no
  `opencode` binary
- **WHEN** `uf init` runs
- **THEN** it says the customizations are pending and exits non-zero

#### Scenario: Installed tool is older

- **GIVEN** a lock written with a newer Speckit than the installed one
- **WHEN** `uf init` runs
- **THEN** the files are not downgraded
