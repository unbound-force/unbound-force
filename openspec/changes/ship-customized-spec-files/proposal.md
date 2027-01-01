## Why

Since v0.29.0, `uf init` refreshes a repo's Speckit and OpenSpec
files by running `/uf.init` through a model. In the first rollout
this took about 7 minutes per repo, one repo after another.

Nearly all of that work is repeated. Every repo starts from the same
stock files and the same instructions. The results still differ: in
the first two repos, 16 of 29 locked files had different content,
because the model words its edits differently each time. Each repo
then needs its own review of what should be one change.

## What Changes

- Each `uf` release supports one Speckit and one OpenSpec version,
  and ships the customized files for that pair.
- When both installed versions match, `uf init` copies the shipped
  files. No model, OpenCode or network is needed.
- When either version differs, `uf init` says so and falls back to
  the `/uf.init` model run that v0.29.0 introduced.
- `uf init --strict` exits non-zero on a version mismatch, before it
  changes anything. Automation uses it to rule out model runs.
- `uf setup` installs the supported versions instead of the latest,
  and reports an installed version that differs.
- `uf doctor` reports a version mismatch and outdated shipped files.
- `make ship-spec-files` regenerates the shipped files. CI rejects
  them when they do not match their versions, the instructions or the
  customization rules.

## Capabilities

### New Capabilities
- `shipped-spec-files`: ship, check, install and report customized
  files for one supported version pair.

### Modified Capabilities
- `init-customization-lock`: the model run becomes the fallback for
  unsupported versions.

### Removed Capabilities
- None

## Impact

| Area | Changes |
|------|---------|
| `internal/scaffold/` | Embedded files and manifest, install path, new lock fields |
| `internal/setup/` | Pinned Speckit and OpenSpec installs |
| `internal/doctor/` | New results in the `Customizations` group |
| `cmd/unbound-force/` | `--strict` flag |
| `Makefile`, `.github/workflows/ci_local.yml` | Generate and check targets, one new CI job |
| `docs/`, `CHANGELOG.md`, `AGENTS.md` | Usage and upgrade steps |

Machines that pin these tools need to follow the versions `uf`
declares. That is a separate change in the repo that holds the pins:
pin Speckit as well as OpenSpec, and update both together with `uf`.

Related: #713 (OpenSpec upgrade, unpinned install in `uf setup`).
No existing gate, threshold or dependency pin is weakened.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS. The supported versions and file hashes are in a
committed manifest that other repos and tools can read without
running `uf`.

### II. Composability First

**Assessment**: PASS. Other tool versions keep working through the
fallback. Repos that opt out, or lack the tools, are skipped as
before. `--strict` is opt-in.

### III. Observable Quality

**Assessment**: PASS. The lock records whether files were shipped or
came from a model run, and which revision was installed.
`uf doctor --format json` reports mismatches.

### IV. Testability

**Assessment**: PASS. The install path needs no external service. The
fallback keeps its fake OpenCode runner.

### V. Security by Default

**Assessment**: PASS. On supported versions no model output enters a
repo unreviewed: it is reviewed once, in this repo. Writes still go
through `os.Root`.

### VI. Deterministic Execution

**Assessment**: PASS. On supported versions the same `uf` release
installs the same bytes in every repo. The model is used only when
the shipped files are generated, and in the fallback.
