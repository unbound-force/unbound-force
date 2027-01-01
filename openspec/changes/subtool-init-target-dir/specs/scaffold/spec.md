## ADDED Requirements

### Requirement: Sub-Tool Initialization Runs in the Target Directory

`uf init` MUST run each sub-tool command it starts (Dewey init
and index, Speckit, OpenSpec, Replicator and Gaze init) and the
git remote lookup for Dewey sources in `Options.TargetDir`,
independent of the process working directory.

#### Scenario: Target directory differs from the working directory

- **GIVEN** `Options.TargetDir` is a folder other than the
  process working directory
- **AND** every sub-tool is on the path
- **WHEN** sub-tools are initialized
- **THEN** every sub-tool command runs in `TargetDir`
- **AND** no command runs in the working directory

#### Scenario: CLI run from the project folder

- **GIVEN** `uf init` is run from the project folder
- **WHEN** sub-tools are initialized
- **THEN** they run in that folder, as before
