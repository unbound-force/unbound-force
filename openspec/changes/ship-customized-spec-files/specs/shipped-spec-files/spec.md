## ADDED Requirements

### Requirement: Supported version pair

Each `uf` release MUST declare exactly one supported Speckit version
and one supported OpenSpec version in a manifest, and MUST ship the
customized files for that pair. Setup, init and doctor MUST read the
pair from the manifest.

#### Scenario: Shipped files do not match the manifest

- **GIVEN** a shipped file whose content differs from its hash, or an
  instructions hash that differs from the embedded `/uf.init`
- **WHEN** the tests run
- **THEN** they fail and name the file or the instructions

#### Scenario: Stock text was changed

- **GIVEN** a shipped file that lost a line of the supported
  version's stock text
- **WHEN** the shipped-files CI job runs
- **THEN** it fails and names the file

### Requirement: Install shipped files

When both installed versions equal the supported pair and a refresh
is needed, `uf init` MUST install the shipped files and record them
in `.uf/init.lock.json` with `source` set to `shipped` and the
revision. It MUST NOT run a model, and MUST NOT need OpenCode.

#### Scenario: Supported versions

- **GIVEN** a repo with old files and the supported tool versions
- **WHEN** `uf init` runs without an `opencode` binary
- **THEN** the repo has the shipped files, the lock names their
  source and revision, and the exit code is zero

#### Scenario: Two repos

- **GIVEN** two repos without accepted edits and the supported
  versions
- **WHEN** the same `uf` release runs `uf init` in each
- **THEN** their locked files are identical

#### Scenario: Files came from a model run

- **GIVEN** a lock without `source: shipped` and the supported
  versions
- **WHEN** `uf init` runs
- **THEN** the shipped files replace them

#### Scenario: Older uf

- **GIVEN** a lock that otherwise matches, with a higher revision and
  another instructions hash than the running `uf`
- **WHEN** `uf init` runs
- **THEN** the files do not change and the output says that a newer
  `uf` wrote them

#### Scenario: Edited file

- **GIVEN** a locked file with an edit that was not accepted, and a
  newer shipped revision
- **WHEN** `uf init` runs without `--force`
- **THEN** it exits non-zero, names the file and changes no locked
  file

#### Scenario: Accepted file

- **GIVEN** an accepted file and a newer shipped revision
- **WHEN** `uf init` runs, with or without `--force`
- **THEN** that file is kept and the others are updated

### Requirement: Strict versions

`uf init --strict` MUST exit non-zero before changing any file when
an installed Speckit or OpenSpec version differs from the supported
one, or when either tool is missing. The message MUST name the tool,
the version found and the version supported. A repo that opts out of
these files MUST NOT fail.

#### Scenario: Version differs

- **GIVEN** an installed Speckit that is not the supported version
- **WHEN** `uf init --strict` runs
- **THEN** it exits non-zero, no file changes and no model runs

#### Scenario: Versions match

- **GIVEN** the supported versions
- **WHEN** `uf init --strict` runs
- **THEN** it behaves like `uf init`

#### Scenario: Repo opted out

- **GIVEN** a repo that sets `method: skip` for `specify`
- **WHEN** `uf init --strict` runs with another Speckit version
- **THEN** these files are skipped and the exit code is zero

### Requirement: Setup installs the supported versions

`uf setup` MUST install the supported Speckit and OpenSpec versions
when the tools are missing. It MUST report an installed version that
differs and MUST NOT replace it.

#### Scenario: Tool is missing

- **GIVEN** a machine without `openspec`
- **WHEN** `uf setup` runs
- **THEN** it installs exactly the supported version

#### Scenario: Another version is installed

- **GIVEN** a machine with an older `specify`
- **WHEN** `uf setup` runs
- **THEN** it reports both versions and leaves the tool alone

### Requirement: Report version and revision drift

`uf doctor` MUST warn when an installed version differs from the
supported one, when the lock's revision is lower than the shipped
one, and when files came from a model although the versions match.

#### Scenario: Unsupported version

- **GIVEN** an installed Speckit that is not the supported version
- **WHEN** `uf doctor --format json` runs
- **THEN** the `Customizations` group has a warning with both
  versions
