## Context

See `proposal.md` for the motivation and the constitution alignment.
This builds on the `init-customization-lock` change, whose staging,
checks, rules, install and rollback code is reused.

Versions are not kept in step today. `uf setup` installs the latest
OpenSpec and Speckit. On 2026-12-25 two machines that serve the same
repos had Speckit 1.5.1 and 1.4.8.

## Goals / Non-Goals

### Goals
- On supported versions, refresh in seconds without a model.
- Identical files in every repo on the same `uf` release.
- One place that states the supported versions.
- A way for automation to refuse the slow path.

### Non-Goals
- Supporting several version pairs in one release.
- Changing pins on machines, which happens in another repo.
- Upgrading or downgrading tools that are already installed.
- Refreshing this repo's own files (a `chore/uf.init-sync` change).

## Decisions

### D1: The manifest is the source of truth

Shipped files live in `internal/scaffold/shipped/`, outside `assets/`
because the scaffold deploys what it finds there. They keep their
repo paths and are embedded with an `all:` pattern, which includes
dotfiles.

`internal/scaffold/shipped/manifest.json` holds:

| Field | Purpose |
|---|---|
| `schema_version` | Format of this file |
| `revision` | Integer, one higher with every content change |
| `speckit_version`, `openspec_version` | The supported pair |
| `instructions_sha256` | The `/uf.init` text used |
| `files` | Path, SHA-256 and mode of each file |

Embedding drops file modes, so the manifest carries them. Setup,
doctor and init read the pair from here; no Go constant repeats it.
Repos that hold machine pins can compare against this file at a tag.

The loader checks the whole manifest before anything is written:
known `schema_version`, positive `revision`, plain versions, valid
hashes, and paths that are local to the repo. It also compares every
embedded file with its hash. Any problem is an error, and the repo
stays as it was. Writes go through `os.Root`, which also stops a
symlink in the repo from leading outside it.

### D2: Choosing the path

| Installed tools | Default | `--strict` |
|---|---|---|
| Both match the pair | Shipped files | Shipped files |
| Either differs | Model run, if a refresh is needed | Exit non-zero |
| Either is missing | Skipped, as today | Exit non-zero |
| Opted out with `method: skip` | Skipped, as today | Skipped |

Versions must be equal, not merely compatible: stock text can change
in a patch release. If only one tool differs, the whole set takes the
fallback. Mixing sources would need two sets of checks and lock
entries for a case that pins should prevent.

Versions come from the tools' `--version` output through
`ParseToolVersion`. Only the matched version is compared and printed,
so whitespace, color codes or other text in the output have no
effect. No match is an error, not a mismatch. Today the function
drops a pre-release suffix, which would make `1.5.1-beta` equal to
`1.5.1`; it has to keep the suffix for this comparison. Deciding
which version is newer still uses the three numbers only.

Before a fallback run, `uf init` prints the installed and supported
versions and that a model run of several minutes follows.

The path is chosen before any model code is reached, so the shipped
path does not look for OpenCode.

### D3: When shipped files are installed

The refresh triggers of `init-customization-lock` still apply, and so
does its rule that files are never downgraded to an older tool
version. On the shipped path there are two more triggers:

- the lock has no `source: shipped`, so the files came from a model;
- the lock's revision is lower than the embedded one.

The first moves repos refreshed by v0.29.0 onto identical files. A
copy costs seconds, so the extra refresh is cheap.

When the lock's revision is higher, an older `uf` is running. On
either path, it does not treat a different instructions hash as a
reason to refresh, and it says that a newer `uf` wrote the files.
Otherwise two `uf` versions would undo each other's work. The `uf`
version cannot decide this, because binaries built with `go install`
record it as `dev`.

Otherwise the triggers on the fallback path do not change.

### D4: What is installed

The rules in D2 of `init-customization-lock` stay: commands, skills
and scripts are locked, templates are added only when absent, and
`.specify/memory/` and `openspec/` are never touched.

`speckit.taskstoissues.md` ships too. In the model run it is the one
file that starts from the repo's own copy. Shipping it makes the
result independent of the repo. A repo that wants its own version
keeps it with `--accept`.

Generated metadata under `.specify/integrations/` carries an
`installed_at` time. Shipped files keep the time of generation, so
reruns and repos do not differ.

Edited and accepted files are protected in the same way on both
paths: an unaccepted edit stops the refresh unless `--force` is
given, and an accepted file is never overwritten.

### D5: Lock fields

The lock gains `source` (`shipped` or `model`) and `revision` (only
for `shipped`). Both are optional, so `schema_version` stays 1 and
v0.29.0 can read the file. A missing `source` means `model`.

### D6: `--strict`

`--strict` compares versions before scaffolding and exits non-zero
without changing any file. The message names each tool, the version
found and the version supported. Matching versions never reach the
model, so `--strict` also guarantees that no model runs.

It is a flag, not a config key: the same repo is used by people, who
may want the fallback, and by automation, which does not. It cannot
be combined with `--accept`, `--divisor`, `--overrides`, `--stealth`
or `--check`, which do not refresh these files.

### D7: Generating the shipped files

`make ship-spec-files` runs the existing staging and checks with the
installed tools and writes the result, the hashes, both versions and
the next revision. It needs a model and is run by a person. If the
output is unchanged, the revision stays.

An upgrade is one PR: install the new tool versions, run the target,
review the diff, merge. Model output is reviewed there once.

### D8: CI checks

Offline, in the Go tests:

1. The manifest lists exactly the embedded files, and hashes match.
2. `instructions_sha256` matches the embedded `/uf.init`.
3. Every customization rule passes.

With network, in a new `ci_local.yml` job (`make check-shipped`):

4. Install the pair, regenerate the stock files, and confirm that
   customized files keep all stock text and frontmatter, and that
   other files are identical apart from recorded times and JSON order.

No check runs a model. The job uses the existing scope gate and is
added to the `needs` of `CI OK`.

### D9: Setup

`uf setup` installs `@fission-ai/openspec@<version>` with npm and
`specify-cli==<version>` with uv. Both packages publish exact
versions. An installed tool of another version is reported with the
supported version, but not replaced: it may be managed by Homebrew,
mise or the user.

This trusts the npm and PyPI registries, and npm and uv, to deliver
the published package for a version. `uf` does not check a hash of
its own. Today's unpinned installs trust the same parties with any
version, so pinning narrows that trust.

### D10: Doctor

| Finding | Severity |
|---|---|
| Installed version differs from the supported one | Warn |
| Lock revision is lower than the shipped one | Warn |
| Files came from a model although versions match | Warn |

Existing results and their severities do not change.

## Coverage Strategy

Unit tests cover the path choice, the revision rules, `--strict`, the
installs and the doctor results with injected commands. Tests on the
shipped path fail if OpenCode is called. `internal/scaffold`,
`internal/setup`, `internal/doctor` and `cmd/unbound-force` stay
above their existing coverage gates.

## Rollout Order

1. Merge and release `uf`.
2. In one change, move the machine pins to that `uf` release and its
   supported pair.
3. Run `uf init --strict` in each repo.

Moving the tool pins first sends every repo to the fallback until
`uf` follows, or fails with `--strict`.

## Risks / Trade-offs

- New Speckit and OpenSpec releases reach repos only after a `uf`
  release supports them. In return they are reviewed first.
- Any edit to `/uf.init` now needs `make ship-spec-files` in the same
  PR, and so a model. CI fails otherwise.
- The fallback runs rarely, so it can break unnoticed. Its unit tests
  stay, and each `make ship-spec-files` run uses the same code.
- Repos refreshed by v0.29.0 get one more diff when they move to the
  shipped files.
- The binary grows by the size of about 40 text files.
