# CLI Reference

Unbound Force ships the `uf` CLI (the framework toolkit). This
document covers every command, flag, and subcommand.

---

## uf

`uf` (alias for `unbound-force`) is the CLI tool that scaffolds,
configures, and operates the Unbound Force specification framework.

### uf init

Scaffold the Unbound Force specification framework into the
current directory. Creates Speckit templates, scripts, OpenCode
commands and agents, Divisor review personas, convention packs,
and OpenSpec schema files.

Files fall into three ownership classes. Scaffold-managed files
(speckit commands, OpenSpec schema, convention packs) are updated
when their content has changed. Project-owned files (templates,
scripts, agents, config) are skipped if they already exist and are
replaced only by `--force`. Per-developer files
(`.uf/model-matrix.override.yaml` and
`.uf/review-matrix.override.yaml`) are seeded once as comment-only
stubs, never modified afterwards, and never reset by `--force`.

On plain re-runs, one project-owned file is merged rather than
skipped: `.uf/review-matrix.yaml` receives a non-destructive merge
that appends each shipped review-capable persona missing from a
mode's `advisor` list while preserving every existing profile,
default, `always`/`runs` entry, limit, custom agent, and comment.
The file is reported under `updated` with the merge detail:
`added <agent> → [<modes>]`, `skipped superseded: <agent> -> [<modes>]`,
and `skipped disabled: <agent> -> [<modes>]` clauses. A reviewer
listed under `disabled` (a flat agent list or a per-mode mapping)
is never re-added by the merge and is skipped by dispatch in
normal and full mode.

The OpenCode project files are emitted version-gated, branching
on a probe of the detected runtime -- the shared
`internal/runtimeversion` decision point that `uf doctor` and
`uf setup` also delegate to. A v1 runtime receives the v1-shaped
`opencode.json` and package assets; a v2 runtime receives
v2-native shapes: `plugins` object form, `mcp.servers` nesting,
a `permissions` array, `agents`/`system` entries,
`experimental.todo: true`, and the `external_directory` ask rule
that preserves v1's deny-by-default posture under v2's
allow-by-default. Existing v1 individual-file plugin entries
migrate to v2 directory form without duplicate registration, and
re-runs stay idempotent. When the runtime version cannot be
determined -- probe error, expiry (5 s default, configurable via
`scaffold.probe_timeout_seconds`), or a major other than v1 or
v2 -- `uf init` fails closed with a prominent error: no silent
shape fallback, no partial configuration.

#### Speckit and OpenSpec files

The Speckit and OpenSpec commands and skills come from the `specify`
and `openspec` CLIs, and `/uf.init` adds our branch checks, Dewey
steps and guardrails to them. `uf init` ends by bringing them up to
date when:

- `.uf/init.lock.json` does not exist yet,
- a newer `specify` or `openspec` is installed than the lock records,
- the `/uf.init` instructions changed,
- a file lacks a required rule or has one that belongs elsewhere, or
- the supported tool versions are installed, and the files came from
  a model run or from an older `uf` release.

Each `uf` release supports one Speckit and one OpenSpec version and
ships the finished files for that pair. What happens depends on the
installed versions:

| Installed | `uf init` | `uf init --strict` |
|---|---|---|
| Both supported versions | Copies the shipped files | Copies the shipped files |
| Another version of either | Runs a model | Exits 1 before changing any file |
| Either is missing | Skips these files | Exits 1 before changing any file |

Copying takes seconds, needs no OpenCode, and gives every repo the
same files. A model run generates fresh files in a temporary
directory, runs `/uf.init` there through OpenCode with your configured
model, and checks the result before copying it into the repo. That
takes several minutes. `uf init` prints the installed and the
supported versions first. `uf setup` installs the supported versions
when the tools are missing, and `uf doctor` shows them.

When nothing changed, nothing is refreshed. Review a refresh with
`git diff` and commit it together with the lock file. A repo whose
files come from a newer `uf` is left alone; upgrade `uf` to match.

If a model run or a check fails, or it needs OpenCode and that is
missing, these files stay as they were and `uf init` exits 1. The refresh is skipped, with exit
code 0, when `specify` or `openspec` is not installed, with
`--divisor`, `--overrides` and `--stealth`, and when
`setup.tools.<name>.method` is `skip` for `specify`, `openspec` or
`opencode` in `.uf/config.yaml`.

A refresh does not overwrite a file you edited since the last one. It
stops and names the file. Then either keep the edit with
`uf init --accept <path>`, which every later refresh respects, or
discard it with `--force`. To stop keeping an accepted file, remove
its `"accepted": true` from the lock. On the first refresh there is
nothing to compare with, so committed changes to these files are
replaced; check `git diff`.

```
uf init [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--force` | bool | `false` | Overwrite existing scaffold-managed files; per-developer override files are never modified, and edited Speckit and OpenSpec files are regenerated with our customizations unless accepted |
| `--accept` | strings | none | Keep the edited Speckit or OpenSpec file at this path (repeatable); records it in `.uf/init.lock.json` and does nothing else |
| `--strict` | bool | `false` | Exit 1 before changing any file unless the supported Speckit and OpenSpec versions are installed, and never run a model; cannot be combined with `--accept`, `--divisor`, `--overrides`, `--stealth` or `--check` |
| `--divisor` | bool | `false` | Deploy only Divisor review agents and convention packs |
| `--overrides` | bool | `false` | Create only the per-developer override stubs and the managed .gitignore block; mutually exclusive with --divisor, --force, --check, and --stealth |
| `--lang` | string | `""` | Project languages for convention packs, comma-separated (e.g. `go,typescript`); auto-detected from go.mod, package.json, pyproject.toml, etc. if omitted. Packs for other languages are not created; packs already on disk are kept and updated. With no language found, a full init deploys every language's packs and `--divisor` only the language-agnostic ones |
| `--stealth` | bool | `false` | Scaffold locally without modifying tracked files or dirtying git (local-only; hidden files are not preserved on re-clone, re-run `uf init --stealth` to restore) |
| `--check` | bool | `false` | Verify git-cleanliness without writing (requires `--stealth`) |

> **Note:** Dewey indexing during init uses `--no-embeddings` for
> fast metadata-only indexing. Run `dewey index` separately to
> generate embeddings for semantic search. To skip Dewey entirely,
> set `setup.tools.dewey.method: skip` in `.uf/config.yaml`.

**Example**

```bash
# Scaffold into the current project (auto-detect language)
uf init

# Deploy only The Divisor review agents
uf init --divisor

# Force-overwrite all files for a Go project
uf init --force --lang go

# In automation: fail fast instead of running a model
uf init --strict

# Seed only the per-developer override stubs plus the managed
# .gitignore block (skips the asset walk, sub-tools, AGENTS.md
# sections, and migrations)
uf init --overrides
```

`uf init --overrides` reports only the managed-block and stub
dispositions, then exits (context-aware next-step hints follow):

```
uf init: 0 files processed

Sub-tool initialization:
  ✓ .gitignore created
  ✓ .uf/model-matrix.override.yaml created
  ✓ .uf/review-matrix.override.yaml created
```

### uf version

Print the unbound-force version, commit hash, and build date.

```
uf version
```

No flags. Output format:

```
unbound-force v0.9.0 (commit abc1234, built 2026-05-01T12:00:00Z)
```

### uf doctor

Diagnose the Unbound Force development environment. Checks for
required tools, version managers, scaffolded files, hero
availability, Replicator status, MCP server configuration,
agent/skill integrity, and review-matrix enrollment.

When the `replicator` binary is present, its version is checked
against a v0.7.0 floor: at or above the floor the check Passes
with the detected version, while a below-floor install Warns
(never Fails) with a `brew upgrade unbound-force/tap/replicator`
upgrade hint. Version-command failures fail open to a "version
could not be verified" warning.

The opencode check reports the installed major and exact
version alongside presence: the text output reads
`installed — v2 (2.6.6)`, and `--format json` carries the named
fields `installed_major` and `installed_version` on the
opencode check. A major that cannot be verified is a warning
naming the probe error, never a guessed default. The `Review
Plugins` group compares the installed packages under
`.opencode/` against the pinned runtime set --
`@opencode-ai/plugin` 1.19.0, `@opencode/plugin` 2.6.6 and
`zod` -- and fails when an installed version differs from its
pin (a broken 9.9.9 lock, for example), with a repair hint
naming the npm 11 runner.

The `Review Matrix` group evaluates the deployed
`.uf/review-matrix.yaml` against the shipped reviewer enrollment.
A shipped review-capable persona that is neither listed in a
mode's `advisor` array nor covered by the `disabled` or
superseding opt-outs warns with a suggestion to re-run `uf init`
or add it to `disabled[<mode>]`. Disabling a security-class
reviewer (`divisor-adversary`, `divisor-sre`) always warns, so
security review coverage is never silently off. An invalid
`disabled` entry fails the check with the offending entry named;
missing-reviewer advisories resume once the matrix validates.

The `Customizations` group compares the Speckit and OpenSpec files
with `.uf/init.lock.json`, without a model or network. It reports
edited files, tool versions, changed instructions, unsupported tool
versions, outdated shipped files and broken rules as separate results. Drift warns; a file with a rule that belongs
elsewhere, or that lacks one after a refresh, fails. For example,
`speckit.implement.md` fails if it says never to modify source code.

The `Sandbox` group reports the host's opencode major and the
sandbox image tag it maps to (`:v1` for major 1, `:v2` for major
2), e.g. `host opencode v2 → sandbox image :v2
(quay.io/unbound-force/opencode-dev:v2)`. It warns — never fails
— when opencode is missing, its version output cannot be parsed,
or the major has no mapped tag, so a degraded host never changes
the exit code by itself.

Exit code 0 when all checks pass or only warnings exist.
Exit code 1 when any check fails.

```
uf doctor [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--format` | string | `"text"` | Output format: `text` or `json` |
| `--dir` | string | `"."` | Target directory to check |

**Example**

```bash
# Terminal-friendly colored report
uf doctor

# JSON output for CI pipelines
uf doctor --format json

# Check a specific project directory
uf doctor --dir /path/to/project
```

### uf gate

Run phase-specific constitution compliance checks. Designed
for headless use in CI pipelines, validation loops, and
pre-PR hooks.

Exit code 0 when all checks pass. Exit code 1 when a check
fails or an argument is invalid. Exit code 2 on internal
error.

```
uf gate --phase <specify|plan|implement|review|pr> [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--phase` | string | `""` | Workflow phase to check (required) |
| `--format` | string | `"text"` | Output format: `text` or `json` |
| `--dir` | string | `"."` | Project root directory to check |

**Example**

```bash
# Pre-PR hook check (code review passed, not on main)
uf gate --phase pr

# JSON output for CI pipelines
uf gate --phase implement --format json
```

**Artifact resolution**

When the current branch names a change (`opsx/<name>` or
`NNN-<name>`), checks resolve artifacts from that change only
(`openspec/changes/<name>/` or `specs/<name>/`) — an unrelated
change cannot mask a missing artifact. `quick/<name>` branches
carry no spec artifacts, so their checks always fail by design.
On a detached HEAD (the default CI checkout state), the branch
is recovered from `GITHUB_HEAD_REF` or `GITHUB_REF_NAME` before
the fallback applies. On branches without a change mapping,
checks resolve the first alphabetical change directory across
both layouts with layout priority — `openspec/changes/` first,
then `specs/` only when that layout holds no change directory —
one change for the whole run; artifacts of
different changes are never combined.

**Coverage strategy detection** (`--phase implement`)

Plan/tasks artifacts are scanned (case-insensitive) for: a
heading containing "coverage"; body text containing
"coverage target", "unit test", "integration test", or
"e2e test"; or a line matching `coverage.*%`. Signals that
deny the strategy do not count — negated headings ("No
coverage strategy"), negated body text ("No unit tests are
planned"), and measured zero-percent lines ("current
coverage: 0%") — and signals inside fenced code blocks are
documentation, not strategy.

**Review marker trust boundary**

The `review` and `pr` phases verify review completion by
searching the active change's `tasks.md` for the literal
markers `<!-- spec-review: passed -->` and
`<!-- code-review: passed -->`. This is presence-of-text
evidence: anyone with write access to `tasks.md` can type
the marker without running a review. CI consumers of
`uf gate --phase pr` should not assume a stronger guarantee
than "the marker is present" (design R5).

### uf setup

Install and configure the Unbound Force development tool chain.
Detects existing version and package managers, installs missing
tools, and scaffolds project files. Idempotent -- safe to run
multiple times.

OpenCode version-manager pins are honored absolutely: when
opencode is managed by a version manager (`mise`, `asdf`) or an
explicit version is configured, `uf setup` leaves it alone
instead of installing a second unpinned copy through brew or
dnf. The skip is reported with the detected manager name, a
detection failure is treated as pinned, and no flag overrides a
detected pin -- an operator who wants a different major changes
their own version-manager config.

`--opencode v2` is the opt-in v2 install path until v2 becomes
the default: it installs the pinned `@opencode/cli@2.6.6` from
npm -- never Homebrew -- verifying the download fail-closed
against the recorded sha512 `dist.integrity`, with each npm
network step bounded (120 s default, configurable via
`setup.npm_timeout_seconds`). The flag accepts exactly `v1` or
`v2`, case-sensitive; any other value aborts before any install
or detection step, naming the received value and the accepted
set. The completion summary names the installed major and exact
version, for example `OpenCode installed: v2 (2.6.6)`.

```
uf setup [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--dry-run` | bool | `false` | Print actions without executing |
| `--yes` | bool | `false` | Skip confirmation prompts |
| `--dir` | string | `"."` | Target directory for setup |
| `--opencode` | string | `""` | OpenCode major to install: `v1` or `v2` (v2 is opt-in; absent means the default v1 path) |

**Example**

```bash
# Interactive setup
uf setup

# Preview what would be installed
uf setup --dry-run

# Non-interactive setup (CI-friendly)
uf setup --yes

# Opt in to the pinned OpenCode v2 runtime (npm, integrity-verified)
uf setup --opencode v2
```

### uf sandbox

Manage containerized OpenCode development sessions. Supports
Podman (local) and DevPod backends.

```
uf sandbox <subcommand> [flags]
```

#### uf sandbox init

Scaffold a `.devcontainer/devcontainer.json` configuration for use
with DevPod or other devcontainer-compatible tools. The template
includes the OpenCode dev image, gateway proxy environment
variables, and port forwarding for the OpenCode server.

The generated config is **OS-specific**: macOS uses
`--userns=keep-id:uid=1000,gid=1000` for Podman VM UID mapping,
Linux uses plain `--userns=keep-id` to avoid subuid range
conflicts on container restart. `.devcontainer/` is gitignored
because each developer must generate their platform-appropriate
config by running `uf sandbox init`.

```
uf sandbox init [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--image` | string | `""` | Container image (default: auto-selected from the host's opencode major, `:v1` or `:v2`; `:latest` when opencode is missing) |
| `--demo-ports` | int slice | `nil` | Additional ports to forward (comma-separated, e.g., `3000,8080`) |
| `--force` | bool | `false` | Overwrite existing `.devcontainer/devcontainer.json` |

**Example**

```bash
# Scaffold devcontainer with defaults
uf sandbox init

# Override image and expose demo ports
uf sandbox init --image myregistry/dev:latest --demo-ports 3000,8080

# Force-overwrite existing devcontainer.json
uf sandbox init --force
```

#### uf sandbox create

Provision a persistent sandbox workspace for the current project.
Uses DevPod when configured, Podman with named volumes otherwise.
The workspace persists across stop/start cycles.

```
uf sandbox create [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--backend` | string | `"auto"` | Backend: `auto`, `podman`, or `devpod` |
| `--image` | string | `""` | Container image (Podman only; default from `UF_SANDBOX_IMAGE` env, `sandbox.image` config, or auto-selected from the host's opencode major, `:v1`/`:v2`) |
| `--memory` | string | `""` | Memory limit (default `"8g"`) |
| `--cpus` | string | `""` | CPU limit (default `"4"`) |
| `--name` | string | `""` | Workspace name override (default `"uf-sandbox-<project-name>"`) |
| `--detach` | bool | `false` | Start without attaching TUI |
| `--uidmap` | bool | `false` | Use explicit UID/GID mapping (for macOS when Podman machine virtiofs does not support `--userns=keep-id`) |
| `--demo-ports` | int slice | `nil` | Additional ports to expose for demos (comma-separated, e.g., `3000,8080`) |
| `--ide` | string | `"none"` | IDE for DevPod to open: `none`, `vscode`, `openvscode`, `fleet`, `jupyternotebook`, `cursor` |

> **Automatic port forwarding:** When using the Podman backend,
> `uf sandbox create` and `uf sandbox start` automatically read
> `forwardPorts` from `.devcontainer/devcontainer.json` and
> publish those ports via `-p` flags. Ports already covered by
> `DefaultServerPort` (4096) or `--demo-ports` are deduplicated.
> Both numeric (`8080`) and string (`"8080:3000"`) entries are
> supported, and JSONC comments in the file are tolerated.

**Example**

```bash
# Create with defaults (auto-detect backend)
uf sandbox create

# Create with custom resources and detached
uf sandbox create --memory 16g --cpus 8 --detach

# Create with demo ports exposed
uf sandbox create --demo-ports 3000,8080
```

#### uf sandbox destroy

Permanently delete the sandbox workspace and all associated
state (named volumes, DevPod workspace).

```
uf sandbox destroy [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--yes` | bool | `false` | Skip confirmation prompt |
| `--force` | bool | `false` | Force destroy even if workspace is running |

**Example**

```bash
# Destroy with confirmation prompt
uf sandbox destroy

# Non-interactive destroy
uf sandbox destroy --yes
```

#### uf sandbox start

Start a containerized OpenCode session. If a persistent workspace
exists (from `uf sandbox create`), resumes it. Otherwise, starts
an ephemeral container with the current project directory mounted.

```
uf sandbox start [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--mode` | string | `"isolated"` | Mount mode: `isolated` (read-only) or `direct` (read-write) |
| `--detach` | bool | `false` | Start container without attaching TUI |
| `--image` | string | `""` | Container image (default from `UF_SANDBOX_IMAGE` env, `sandbox.image` config, or auto-selected from the host's opencode major, `:v1`/`:v2`) |
| `--memory` | string | `""` | Container memory limit (default `"8g"`) |
| `--cpus` | string | `""` | Container CPU limit (default `"4"`) |
| `--backend` | string | `"auto"` | Backend: `auto`, `podman`, or `devpod` |
| `--no-parent` | bool | `false` | Mount only the project directory (disable parent directory mount) |
| `--uidmap` | bool | `false` | Use explicit UID/GID mapping (for macOS when Podman machine virtiofs does not support `--userns=keep-id`) |
| `--ide` | string | `"none"` | IDE for DevPod to open: `none`, `vscode`, `openvscode`, `fleet`, `jupyternotebook`, `cursor` |

> **Note:** Ports listed in `forwardPorts` in
> `.devcontainer/devcontainer.json` are also published
> automatically. See [Automatic port forwarding](#uf-sandbox-create)
> above for details.

> **Version matching:** With no explicit image, `uf sandbox`
> reads the host's `opencode --version`, maps the major to the
> matching tag (`:v1` for 1, `:v2` for 2), pulls it, and creates
> the container from the pulled image's digest
> (`<repository>@sha256:<digest>`) — never from the movable tag —
> printing the tag and digest to stderr. An explicit `--image`
> (or `UF_SANDBOX_IMAGE` / `sandbox.image`) value is used exactly
> as given. Before the TUI attaches, the host and container
> majors are compared; a mismatch (or a container major that
> cannot be read) fails with an error naming both versions
> instead of an opaque attach error.

> **Port selection:** The sandbox server defaults to host port
> 4096. When that port is busy, the next free port in 4096–4110
> is chosen and reported on stderr (`Sandbox server port: <n>`);
> the attach URL and the detached-mode server URL always carry
> the chosen port.

**Example**

```bash
# Start (or resume) in isolated mode
uf sandbox start

# Start with direct read-write mount
uf sandbox start --mode direct

# Start detached with custom backend
uf sandbox start --detach --backend podman
```

#### uf sandbox stop

Stop the running sandbox. For persistent workspaces (created via
`uf sandbox create`), the workspace state is preserved. For
ephemeral containers, the container is removed.

```
uf sandbox stop
```

No flags.

#### uf sandbox attach

Attach the terminal to the running sandbox's OpenCode server.
Requires the sandbox to be running and OpenCode to be installed.
Before attaching, the host's opencode major is compared with the
container's (read from the image label or the server's health
endpoint): a mismatch fails with an error naming both versions
and suggesting the matching image tag, and attach is refused when
the container's major cannot be determined. The client call
follows the host major — v1 runs `opencode attach <url>`, v2
runs `opencode --server <url>`.

> **Current limitation:** On a v2 sandbox, the server requires
> a password. Export `OPENCODE_PASSWORD` before attaching;
> `uf sandbox` does not yet pass the generated password
> through (tracked in #1908).

```
uf sandbox attach
```

No flags.

#### uf sandbox extract

Generate a patch from the container's git history, present it for
review, and apply it to the host repo on confirmation. Uses
`git format-patch` / `git am` for commit-preserving round-trip
extraction.

```
uf sandbox extract [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--yes` | bool | `false` | Skip confirmation prompt |

**Example**

```bash
# Extract with review prompt
uf sandbox extract

# Extract without confirmation
uf sandbox extract --yes
```

#### uf sandbox status

Display the current state of the sandbox workspace including
workspace name, backend, image, state, project directory, server
URL, demo endpoints, and uptime.

```
uf sandbox status
```

No flags.

### uf gateway

Start and manage a local LLM reverse proxy that serves the
Anthropic Messages API. The gateway auto-detects the cloud
provider from environment variables and injects host-side
credentials into upstream requests.

Supported providers:
- Anthropic (`ANTHROPIC_API_KEY`)
- Vertex AI (`CLAUDE_CODE_USE_VERTEX=1` + `ANTHROPIC_VERTEX_PROJECT_ID`)
- AWS Bedrock (`CLAUDE_CODE_USE_BEDROCK=1`)

#### uf gateway (start)

Start the gateway. When run without a subcommand, `uf gateway`
starts the proxy.

```
uf gateway [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--port` | int | `53147` | Port to listen on |
| `--provider` | string | `""` | Provider override: `anthropic`, `vertex`, or `bedrock` (auto-detected if omitted) |
| `--detach` | bool | `false` | Run gateway in the background |

**Example**

```bash
# Start with auto-detected provider
uf gateway

# Start on a custom port, detached
uf gateway --port 8080 --detach

# Force a specific provider
uf gateway --provider vertex
```

#### uf gateway stop

Terminate a running background gateway and remove its PID file.
Prints "No gateway running." if no gateway is found.

```
uf gateway stop
```

No flags.

#### uf gateway status

Display the running gateway's provider, port, PID, and uptime.
Prints "No gateway running." if no gateway is found.

```
uf gateway status
```

No flags.

### uf config

Manage the unified `.uf/config.yaml` configuration file.

```
uf config <subcommand> [flags]
```

#### uf config init

Create or update the `.uf/config.yaml` file. All values are
commented out by default -- uncomment what you want to change.
If the file already exists, new sections are added and deprecated
sections are removed (a backup is saved to `.uf/config.yaml.bak`).

```
uf config init [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--dir` | string | `"."` | Target directory |

**Example**

```bash
# Create config in the current project
uf config init
```

#### uf config show

Display the effective configuration after all layers merge
(compiled defaults, config file overrides, environment variables).

```
uf config show [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--dir` | string | `"."` | Target directory |
| `--format` | string | `"text"` | Output format: `text` (YAML) or `json` |

**Example**

```bash
# Show effective config as YAML
uf config show

# Show effective config as JSON
uf config show --format json
```

#### uf config validate

Validate the `.uf/config.yaml` file against known field values.
If no config file exists, reports that compiled defaults are used
(which is valid).

```
uf config validate [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--dir` | string | `"."` | Target directory |
| `--format` | string | `"text"` | Output format: `text` or `json` |

**Example**

```bash
# Validate config
uf config validate

# Validate with JSON output (CI-friendly)
uf config validate --format json
```
