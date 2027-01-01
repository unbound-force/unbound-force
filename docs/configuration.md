# Configuration

## Overview

Unbound Force uses a unified configuration system based on the
file `.uf/config.yaml`. This file is **optional** -- when it is
absent, compiled defaults are used with no error. Configuration
is layered: multiple sources are merged together, with
higher-priority sources overriding lower-priority ones.

## Configuration Hierarchy

Values are resolved in the following order, from highest to
lowest priority:

```
CLI flags (highest priority)
  > Environment variables
    > .uf/config.yaml (repo-level)
      > ~/.config/uf/config.yaml (user-level)
        > Compiled defaults (lowest priority)
```

Each layer only needs to specify the values it wants to
override. Unspecified fields fall through to the next layer.
Scalar fields are replaced by higher-priority layers. Slice
fields (like `skip` lists) are replaced entirely, not appended.
Map fields (like `tools`) are merged key-by-key.

## Getting Started

Three subcommands manage the configuration file:

```bash
# Create .uf/config.yaml with a commented-out template
uf config init

# Display the effective merged config (all layers resolved)
uf config show

# Validate config file values against known constraints
uf config validate
```

`uf config init` is idempotent. If a config file already exists,
it detects added and removed sections, updates the file, and
saves a backup to `.uf/config.yaml.bak`. If the file is already
current, no changes are made.

`uf config show` accepts a `--format` flag (`text` or `json`)
to control output format. The default is `text` (YAML).

`uf config validate` checks the file for invalid field values
(unknown enum values, out-of-range ports). A missing file is
considered valid because compiled defaults are used.

The `workflow` section (per-phase execution modes and the
spec-review toggle) is retired: nothing has read it since the `/workflow` commands
were removed in v0.20.0. An uncommented `workflow:` key is
ignored, and `uf config validate` prints a `WARN` line for it
without failing. `uf config init` removes the section,
commented or not, from an existing file.

## Configuration Sections

The config file has six top-level sections. Each section is
independent and can be included or omitted as needed.

---

### scaffold

Controls what `uf init` deploys when scaffolding a new project.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `language` | string | `auto` | Target language for scaffold templates. Auto-detected from the project if omitted. |
| `probe_timeout_seconds` | string | `5` | Seconds before `uf init`'s opencode version probe expires (1-60); an expired, failed, or unknown-major probe fails the emission closed. |

Valid values for `language`: `auto`, `go`, `typescript`,
`python`, `rust`.

```yaml
scaffold:
  language: go
```

---

### doctor

Controls `uf doctor` check behavior. When no fields are set,
all checks run with their built-in severity levels.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `skip` | list of strings | `[]` | Check names to skip entirely. |
| `tools` | map of string to string | `{}` | Override the severity of individual tool checks. |

Valid values for tool severity: `required`, `recommended`,
`optional`.

```yaml
doctor:
  skip:
    - ollama
  tools:
    gaze: optional
    dewey: recommended
```

---

### setup

Controls how `uf setup` installs tools.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `package_manager` | string | `auto` | System package manager to use. |
| `npm_timeout_seconds` | string | `120` | Seconds per npm network step for `--opencode v2` installs (1-900). |
| `skip` | list of strings | `[]` | Tool names to skip during installation. |
| `tools` | map of string to `ToolConfig` | `{}` | Per-tool install method overrides. |

**ToolConfig fields:**

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `method` | string | (none) | Install method for this tool. |
| `version` | string | (none) | Target version when installing. |

Valid values for `package_manager`: `auto`, `homebrew`, `dnf`,
`apt`, `manual`.

Valid values for `method`: `auto`, `homebrew`, `dnf`, `rpm`,
`apt`, `curl`, `skip`, `nvm`, `fnm`, `mise`.

**Environment variable override:**
`UF_PACKAGE_MANAGER` overrides `setup.package_manager`.

```yaml
setup:
  package_manager: dnf
  skip:
    - ollama
    - dewey
  tools:
    opencode:
      method: curl
    node:
      method: fnm
      version: "22"
    gaze:
      method: homebrew
```

---

### sandbox

Controls `uf sandbox` behavior for containerized development
sessions.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `runtime` | string | `auto` | Container runtime. |
| `backend` | string | `auto` | Sandbox backend. |
| `image` | string | *(unset)* | Container image. Unset by default: auto-selected from the host's opencode major (`:v1`/`:v2`; `:latest` when opencode is missing). |
| `resources.memory` | string | `8g` | Memory limit for the container. |
| `resources.cpus` | string | `4` | CPU limit for the container. |
| `mode` | string | `isolated` | Sandbox isolation mode. |
| `demo_ports` | list of ints | `[]` | Ports to expose from the container. |
| `uid_map` | bool | `false` | Enable UID mapping for rootless containers. |
| `ide` | string | `none` | IDE for DevPod to open after workspace creation. |

> **Note:** The Podman backend also reads `forwardPorts` from
> `.devcontainer/devcontainer.json` and publishes those ports
> automatically. Ports already listed in `demo_ports` or the
> default server port (4096) are deduplicated.

Valid values for `runtime`: `auto`, `podman`, `docker`.

Valid values for `backend`: `auto`, `podman`, `devpod`.

Valid values for `mode`: `isolated`, `direct`.

Valid values for `ide`: `none`, `vscode`, `openvscode`,
`fleet`, `jupyternotebook`, `cursor`.

**Environment variable overrides:**

| Environment Variable | Config Field |
|---------------------|--------------|
| `UF_SANDBOX_IMAGE` | `sandbox.image` |
| `UF_SANDBOX_BACKEND` | `sandbox.backend` |
| `UF_SANDBOX_RUNTIME` | `sandbox.runtime` |
| `UF_SANDBOX_UIDMAP` | `sandbox.uid_map` (set to `1` or `true`) |
| `UF_SANDBOX_IDE` | `sandbox.ide` |

**Image precedence and validation:** `uf sandbox` resolves its
image in this order: the `--image` flag, then `UF_SANDBOX_IMAGE`,
then `sandbox.image`, then auto-selection from the host's
opencode major (`:v1` for major 1, `:v2` for major 2; `:latest`
when opencode is missing). An explicit value is used exactly as
given and is validated before the container runtime runs: empty
values, values over 512 characters, whitespace or control
characters, and references outside the conservative
`registry/repo:tag` or `registry/repo@digest` shape fail with an
error naming the offending source. Auto-selected images are
pulled and the container is created from the pulled digest
(`<repository>@sha256:<digest>`), never from the movable tag.

```yaml
sandbox:
  runtime: podman
  backend: podman
  # image is optional; unset, the sandbox auto-selects :v1/:v2
  # from the host's opencode major:
  image: quay.io/unbound-force/opencode-dev:v2
  resources:
    memory: 16g
    cpus: "8"
  mode: isolated
  ide: none
  demo_ports:
    - 8080
    - 3000
  uid_map: true
```

---

### gateway

Controls `uf gateway` behavior for the LLM reverse proxy.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `port` | int | `53147` | Port the gateway listens on. Must be 0--65535. |
| `provider` | string | `auto` | LLM provider backend. |

Valid values for `provider`: `auto`, `anthropic`, `vertex`,
`bedrock`.

**Environment variable overrides:**

| Environment Variable | Config Field |
|---------------------|--------------|
| `UF_GATEWAY_PORT` | `gateway.port` |
| `UF_GATEWAY_PROVIDER` | `gateway.provider` |

```yaml
gateway:
  port: 53147
  provider: vertex
```

---

### embedding

Controls the embedding model used by Dewey for semantic search.

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `model` | string | `granite-embedding:30m` | Ollama model name for embeddings. |
| `dimensions` | int | `256` | Embedding vector dimensions. Must be non-negative. |
| `provider` | string | `ollama` | Embedding provider. |
| `host` | string | `http://localhost:11434` | Ollama server URL. |

Valid values for `provider`: `ollama`.

**Environment variable overrides:**

| Environment Variable | Config Field |
|---------------------|--------------|
| `OLLAMA_MODEL` | `embedding.model` |
| `OLLAMA_EMBED_DIM` | `embedding.dimensions` |
| `OLLAMA_HOST` | `embedding.host` |

```yaml
embedding:
  model: granite-embedding:30m
  dimensions: 256
  provider: ollama
  host: http://localhost:11434
```

## Review Council Configuration

The review council is configured through four separate `.uf/` files,
not through `.uf/config.yaml`. Each is a closed, schema-validated
contract and is optional -- absent files fall back to compiled
defaults.

| File | Purpose |
|------|---------|
| `.uf/review-matrix.yaml` | Named model profiles and ordered per-mode, per-agent run arrays, plus `limits` (persona/run/timeout/cost) and the optional `disabled` opt-out (a flat agent list or a per-mode mapping). Project-owned: seeded once on first deploy, merged on plain `uf init` re-runs (missing shipped reviewers appended, everything else preserved), reset to canonical only by `--force`. |
| `.uf/review-matrix.override.yaml` | Per-developer model/variant overrides for specific profile tiers. Only `profiles.<tier>.[model, variant]` paths are permitted (whitelist). Gitignored — each developer maintains their own; seeded once as a comment-only stub on first `uf init` (or `uf init --overrides`), never modified afterwards, not even by `--force`. |
| `.uf/reviewer-capabilities.yaml` | Classifies each Divisor persona as review or content and declares its ordered review scopes. Project-owned: seeded once on first deploy, survives plain `uf init` re-runs, reset to canonical only by `--force`. |
| `.uf/sibling-repos.yaml` | Declares the sibling repositories eligible for bounded evidence acquisition. |
| `.uf/preflight.yaml` | Project-declared pre-flight checks (`name`, `run`, `args`, `requires`, `paths`, `gate: required\|advisory`, `timeout_seconds`) run by the `uf_preflight_declared_checks` tool (pre-flight Phase 2b) alongside the tools detected from config files. Each check runs with the repository root as its working directory — a merge-base worktree during `soft-gate` baseline re-runs — with `UF_PREFLIGHT_PROJECT_ROOT` always set to the primary checkout root for config discovery. Never mapped to a CI check, so every mode runs them; in `soft-gate` the tool classifies required failures against a merge-base worktree. Project-owned: seeded once as an empty template, survives plain `uf init` re-runs, reset only by `--force`. |

`.uf/review-matrix.yaml` and `.uf/reviewer-capabilities.yaml` are the
review-config files: each is a project-owned extension point, seeded
once on first deploy from the embedded canonical asset and reset to
the canonical asset only by `uf init --force` -- a destructive reset
for both files that discards local entries. Their plain `uf init`
re-run behavior differs. `.uf/reviewer-capabilities.yaml` is skipped
entirely (locally added `reviewers:` entries survive byte-for-byte),
while `.uf/review-matrix.yaml` receives a non-destructive merge:
every shipped review-capable persona missing from a mode's `advisor`
list is appended, with profiles, defaults, `always`, `runs`,
`limits`, custom agents, and inline comments preserved, and the file
reported under `updated` naming each reviewer added. The merge never
re-adds a reviewer listed under `disabled` -- a flat agent list
applying to all modes, or a per-mode mapping such as
`disabled: { code: [divisor-curator] }` -- and dispatch skips a
disabled reviewer in normal and full mode, taking precedence over
explicit `runs` targets. `uf doctor` warns when a shipped reviewer
is neither listed nor disabled in a mode, and always warns when a
security-class reviewer is disabled. `.uf/review-matrix.override.yaml`
is deliberately different: it is gitignored, per-developer, seeded
once as a comment-only stub on first `uf init` (or `uf init
--overrides`), and never modified afterwards -- not even by
`--force`.

Each file has a corresponding JSON Schema under `schemas/` (and a
scaffold mirror under `internal/scaffold/assets/uf/schemas/`), so invalid
values fail closed at load time rather than silently misrouting review
fan-out.

### Host-fallback model resolution

An agent that appears in neither `runs[<mode>]` nor `advisor[<mode>]`
for the active mode is planned as a host-fallback run
(`source: "host"`). Host-fallback runs never consult the matrix
profiles -- neither the tracked matrix's `standard` profile nor a
per-developer `profiles.standard` override applies to them. Without a
direct model bypass they resolve and execute on the parent session's
active model, and the persisted run carries host-run provenance
(null `requested_model`, non-null `resolved_parent_model`) so panels
containing host-fallback entries finalize with their native verdicts.
To pin such a persona to a profile model, list it in the mode's
`advisor[<mode>]` array -- the advisor list is the sanctioned pinning
mechanism. If host resolution fails, the run fails before
execution with one of two failure classes (RD-FR-038):
`host_model_structural` is non-retryable and
remediation-carrying -- structural causes are the parent
session's current message not being an assistant message,
carrying no model identity, or carrying an invalid variant,
and the error message preserves the remediation string in the
shape `<message>. Remediation: <remediation>; retrying will
not fix this.` -- while transient lookup failures keep the
retryable, sanitized `host_model_unavailable`. `retryable` on
these pre-execution early exits means the caller may re-invoke
the dispatch only -- no run file exists, so
`redispatch_failed_runs` (DR-FR-002) has nothing to target,
and a dispatch session whose included plan entry early-exited
consolidates fail-closed ("included plan entry has no run" ->
`INCONCLUSIVE`).

---

## Delegation Model Matrix

Content-agent delegation -- the `uf_delegate_command` tool behind
`/uf.unleash` and `/uf.run-pipeline-plan` -- selects each child
session's model through a capability-driven matrix. The pattern
mirrors the review council: a tracked file carries structure only,
and a gitignored per-developer override carries model identities.

| File | Purpose |
|------|---------|
| `.uf/model-matrix.yaml` | Capability-named profiles, the `packs` mapping (UF convention pack to capability), task-kind `defaults`, per-agent `agents` pins, and `classifier` structure. Model strings are optional everywhere -- a profile without a model falls back to the host model. |
| `.uf/model-matrix.override.yaml` | Per-developer model identities and classifier LLM-engine values. Only `profiles.*.model`, `profiles.*.variant`, and `classifier.llm.*` paths are permitted (fail-closed whitelist). Gitignored -- each developer maintains their own. |

Both files are optional. With no matrix present, delegation behaves
exactly as before: the child session runs on the host model with no
errors. A JSON Schema lives at `schemas/model-matrix/v1.schema.json`
(with mirrors under `.uf/schemas/model-matrix/` and the scaffold
assets), so invalid values fail closed at load time rather than
silently misrouting delegation.

### Tracked matrix

```yaml
version: 1
profiles:            # capability-named model slots; model optional
  spec-authoring: {} #   -- host fallback until the override fills it
  code-writing: {}
  content-writing: {}
  mechanical: {}     # explicit-profile-only in the starter set
packs:               # convention pack name -> capability
  meta-prompt: spec-authoring
  go: code-writing
  typescript: code-writing
  python: code-writing
  content: content-writing
defaults:            # closed task-kind key set
  plan: spec-authoring
  tasks: spec-authoring
  implement: code-writing
agents: {}           # optional per-agent capability pins
classifier: {}       # structure only -- LLM values live in the override
```

Rules enforced at load time:

- `profiles` may declare 1--32 capabilities; each entry MAY carry
  `model` (a `provider/model` identity) and `variant`.
- Every `packs` key MUST match a pack file under
  `.opencode/uf/packs/` (pack-existence check).
- Every `packs`, `defaults`, and `agents` value MUST name a declared
  capability (cross-reference check).
- `agents` pins reject `divisor-*` names -- reviewer-agent selection
  is governed by the review matrix, not this one.
- The tracked file MUST NOT populate `classifier.llm` values
  (endpoint, model, apiKey, request timeout); populated values fail
  the load with the override file named as the remediation.

### Selection precedence

`uf_delegate_command` accepts optional `model` (+`variant`),
`profile`, and `pack` parameters. The child model resolves through
a fixed chain, first match wins:

1. explicit `model` parameter
2. explicit `profile` (capability) parameter
3. explicit `pack` parameter (validated: the pack file exists AND
   has a matrix entry; the pack also renders a tool-generated
   directive instructing the child to load the pack before writing)
4. `agents:` pin for the delegated agent
5. static `defaults:` by task kind (`plan`/`tasks` map to
   spec-authoring)
6. classifier cascade for `implement` and unknown task kinds
   (agent engine, then LLM engine, then the static default)
7. host model (the resolved profile carries no model, or no matrix
   is configured)

An unknown explicit profile, an invalid explicit pack, or an
explicit profile/pack with no matrix configured fails closed with a
non-retryable error naming the remediation. When any matrix profile
model resolves, host-model introspection is skipped entirely --
delegation no longer depends on `HOST_MODEL_UNAVAILABLE`.

### Context-headroom gate

Before a matrix profile model is accepted, the selection chain
checks context headroom: the candidate's usable window --
declared `limit.context` minus `limit.output` -- must hold the
delegation's estimated prompt footprint plus a working margin.
A candidate whose usable window falls short is skipped and its
rejection is appended to `selection_fallback_reason` as a chain
entry naming the model, its usable window, and the required
footprint plus margin. When every gated candidate is tight, the
chain falls through to the host model with the full chain
recorded -- a tight-context model can no longer accept a
delegation it cannot hold. The gate never applies to an
explicit `model` parameter (step 1 bypass); candidates without
declared limits pass unchanged, and a limits-lookup failure
fails open (empty map) so the gate can never block delegation
on an unavailable provider config.

The footprint is estimated before selection: a cached-prefix
constant (56,000 tokens -- the shared delegation prompt
scaffold) plus measured command-body or prompt-material tokens
at 4 bytes per token. A command path that escapes the
repository root (lexical traversal or symlink), or a command
body that cannot be read, resolves to a conservative
command-body allowance derived from the 1 MiB command-file
bound (262,144 tokens) -- the estimate can never understate the
delegation's prompt material (fail-closed).

The working margin is configurable in the tracked matrix:

```yaml
selection:
  footprint_margin_tokens: 24000
```

Integer, valid range 1,000--256,000, default 24,000. An absent
value resolves to the default; an invalid value is replaced
with the default plus a substitution warning
(`selection_margin_warning`) naming the key, the invalid value,
and the default applied.

### Compaction-storm threshold

Every child run arms a compaction-storm detector: when a single
session accrues the configured number of consecutive
context-compaction events with no intervening substantive
progress (a successful non-read tool completion), the child is
aborted with the retryable error code `context_thrash` and a
resume envelope. Read-only tool calls and failed non-read calls
never count as progress, and compaction events are excluded from
the idle-probe progress fingerprint -- a compaction loop can no
longer masquerade as activity against the idle timeout.

The count is scoped per session. Consecutive compactions accrue
against the session in which they occur, and a session's run
resets only on substantive progress in that same session.
Compactions observed in different sessions are never summed:
parallel sibling sessions each below the threshold -- for
example three reviewers with one compaction apiece and only
read-only calls in between -- do not abort the delegation.
Executor-managed descendants -- sessions another executor
created and registered a run deadline for, such as dispatched
reviewers and nested delegations -- never count toward the
parent's detector, because each carries its own always-armed
storm detector: a genuinely storming reviewer ends its own run
through its own detector while the parent delegation continues.
The probed root -- the delegation's direct child -- is always
counted, even though its own executor registered its deadline.
A descendant that cannot be recognized as executor-managed (for
example a session created in another host process, where the
deadline registry is not shared) is still counted per session,
never summed, so the exclusion fails toward detection rather
than silence.

When the detector fires, the `context_thrash` error message
names the storming session and its consecutive count, and the
timeout envelope carries the machine-parseable
`storm_session_id` (see `### Timeout result envelope` under
`## Delegation Timeout Budgets`).

```yaml
delegation:
  storm_threshold: 3
```

Integer, valid range 2--10, default 3. Both matrix knobs follow
the same validation pattern: closed key sets, documented
ranges, and invalid values replaced with the default plus a
substitution warning naming the key, the invalid value, and the
default applied -- a misconfigured knob can neither disable
the headroom gate nor the storm detector. The effective
threshold (`storm_threshold`) and substitution warning
(`storm_threshold_warning`) surface in the success envelope,
and in the checkpoint data when the knob is configured.

The threshold's meaning tightened from a subtree-wide sum to a
per-session run: the highest per-session count never exceeds
the old subtree total, so every configuration aborts strictly
less often and no migration is needed. Operators who raised
the threshold to tolerate parallel reviewers may lower it
again -- the default of 3 no longer fires on healthy parallel
read-heavy dispatches.

### Classifier

For `implement` and unknown task kinds, selection runs a two-engine
cascade:

- **Agent engine** -- the hidden `model-matrix-classifier` subagent
  investigates the feature directory's spec/plan/tasks and relevant
  code, then responds with only a JSON object:
  `{"pack": "<name>", "confidence": <0.0-1.0>}`. Bounded by
  `classifier.agent_timeout_ms` (default 45,000).
- **LLM engine** -- a chat-completions POST (`temperature: 0`, JSON
  response format) against an endpoint configured only in the
  gitignored override. The API key is interpolated from `{env:VAR}`
  -- never a literal key. Bounded by
  `classifier.llm.request_timeout_ms` (default 10,000).

The first valid result whose confidence meets the threshold
(`classifier.confidence_threshold`, default 0.6) and whose pack is
matrix-valid wins. Below-threshold results, timeouts, malformed
responses, and unconfigured engines all fall back to the static
default. Classifier failure never blocks delegation. Results are
cached in-process, keyed by the SHA-256 of the feature directory,
prompt, and agent.

### Override file

Per-developer identities arrive via
`.uf/model-matrix.override.yaml` (gitignored; `uf init` scaffolds
the gitignore entry):

```yaml
profiles:
  spec-authoring:
    model: provider/model-id
  code-writing:
    model: provider/other-model-id
    variant: fast
classifier:
  llm:
    endpoint: https://llm.example.com/v1/chat/completions
    model: classifier-model-id
    apiKey: "{env:MY_API_KEY}"
```

The whitelist is fail-closed: any key outside `profiles.*.model`,
`profiles.*.variant`, and `classifier.llm.*` -- including structural
keys such as `packs`, `defaults`, `agents`, or `classifier.enabled`
-- fails validation with an error naming the whitelist. The
override merges into the tracked matrix by nested path: absent keys
fall through, only already-declared capabilities may be overridden,
and the merged result re-validates against the identical schema.

### Audit trail

Every delegation records `selection_source` (one of
`explicit-model`, `explicit-profile`, `explicit-pack`, `agent-pin`,
`default-kind`, `classifier-agent`, `classifier-llm`, `host`), the
selected pack, the resolved capability and model, and classifier
confidence when applicable -- in the success envelope and the
checkpoint data, so model selection is auditable after the fact.
The same surfaces carry the headroom provenance --
`selection_footprint` (estimated prompt tokens),
`selection_footprint_fallback` (why the estimator fell back to
the conservative allowance), `selection_margin_tokens`, and
`selection_margin_warning` -- and the storm provenance
(`storm_threshold`, `storm_threshold_warning`), so context-fit
decisions are auditable after the fact too.

### Scaffold deployment

`uf init` deploys the model-matrix surface along with the rest
of the scaffold, so a hero repository -- one generated to run
the Unbound Force agent personas -- loads a valid matrix out of
the box. A full-mode deploy writes:

- `.uf/model-matrix.yaml` -- the tracked starter matrix: the
  capability-named profiles, `packs` mapping, task-kind
  `defaults`, `agents` pins, and `classifier` structure shown
  under `### Tracked matrix`, carrying structure only -- no
  model identities.
- `.uf/schemas/model-matrix/` -- the schema registry, mirroring
  `schemas/model-matrix/v1.schema.json` so invalid values fail
  closed at load time.
- `.opencode/uf/packs/meta-prompt.md` -- the meta-prompt
  convention pack, deployed regardless of the detected project
  language.
- `.opencode/uf/packs/meta-prompt-custom.md` -- its custom
  companion, seeded as an initial-deployment template for
  project-specific rules.
- `.opencode/agents/model-matrix-classifier.md` -- the hidden
  subagent behind the classifier cascade's agent engine (see
  `### Classifier`).

The deployed surface is load-bearing, not cosmetic. The
load-time rules under `### Tracked matrix` enforce pack
existence -- every `packs` key MUST match a pack file under
`.opencode/uf/packs/` -- and the starter matrix names
`meta-prompt`, so the deployed `meta-prompt.md` is what makes
the seeded matrix valid out of the box.
`.uf/model-matrix.override.yaml` is seeded once as a comment-only
stub on first `uf init` (or `uf init --overrides`) and never
modified afterwards -- not even by `--force` (see
`### Override file`); each developer edits the stub to add their
overrides.

On re-init, each file follows the scaffold's per-file ownership
classification -- the same contract the review council files
use (see `## Review Council Configuration`):

| File | Ownership | Re-init behavior |
|------|-----------|------------------|
| `.uf/model-matrix.yaml` | Team-owned extension point | Preserved once deployed: team edits survive plain re-runs; `--force` replaces it; fresh deploys seed the template |
| `.uf/schemas/model-matrix/` registry | Tool-owned | Refreshed when content differs |
| Canonical packs (incl. `meta-prompt.md`) | Tool-owned | Refreshed when content differs |
| `*-custom.md` packs (incl. `meta-prompt-custom.md`) | User-owned | Seeded once on first deploy, never overwritten |
| Agent files (incl. `model-matrix-classifier.md`) | User-owned after first deploy | Skipped |
| `.uf/model-matrix.override.yaml` | Per-developer (gitignored) | Seeded once as a comment-only stub if absent; never modified afterwards, not even by `--force` |

The tracked matrix is team-owned because it is the only home
for team-shared structure: the override whitelist admits only
model identities (`profiles.*.model`, `profiles.*.variant`,
`classifier.llm.*`), so a team's profiles, `packs` mapping,
`defaults`, and `agents` pins live solely in the tracked file.
This is the `.uf/review-matrix.yaml` init-survival precedent
(issues #884/#886); `--force` is the deliberate reset path.

`uf init --divisor` (DivisorOnly mode, which deploys only the
Divisor review agents and convention packs) excludes the matrix
and its schema registry: the matrix drives content-agent
delegation, which DivisorOnly repositories do not run, and an
absent matrix is a valid no-op. The meta-prompt pack and its
custom template do deploy in DivisorOnly mode, because
DivisorOnly deploys all convention packs.

The scaffold deployed the tracked matrix template before it
deployed the meta-prompt pack. Repositories scaffolded in that
window carry a matrix that names `meta-prompt` with no pack
file, so their matrix is invalid and every `uf_delegate_command`
fails non-retryably with `MATRIX_INVALID`. Re-running `uf init`
heals them: the pack deploys as a new file (new files are
created regardless of ownership), and the existing matrix
becomes valid.

---

## Delegation Timeout Budgets

`uf_delegate_command` -- the delegation tool behind `/uf.unleash`
and `/uf.run-pipeline-plan` -- enforces hierarchical timeout
budgets so a nested delegation cannot outlive its parent's
remaining time.

### Hierarchical budgets

Each child run records its absolute deadline in a process-wide
registry for the duration of the run. Before creating a child,
the executor resolves the inherited deadline of its parent
session (registry entry, else the first registered ancestor up
to 8 `parentID` levels). With an inherited deadline, the
effective wall-clock timeout is the lesser of the requested
timeout and the remaining budget minus a 60-second reserve. When
less than 30 seconds remain after the reserve, the delegation
fails before the child session is created, with the
non-retryable error code `budget_exhausted`. A top-level run
(no registered ancestor) uses its requested timeout unchanged.

### `timeout` and `idle_timeout`

| Parameter | Command-path delegation | Prompt-only delegation |
|-----------|------------------------|------------------------|
| `timeout` | positive integer, 14,400,000 ms max | positive integer, 1,800,000 ms max |
| `idle_timeout` | 60,000 -- 1,800,000 ms (default 600,000) | 60,000 -- 1,800,000 ms (default 600,000) |

When an `idle_timeout` is configured, the executor polls the
child's session subtree for activity and aborts the child with
the retryable error code `idle_timeout` only after no activity
change has been observed for the idle window and at least one
probe has succeeded since the last observed change. A failed
probe neither resets nor advances the idle clock. Activity in
any descendant session counts, including growth of a running
tool's streamed output (`state.metadata`).

### Timeout result envelope

When a run ends by a limit, the `DELEGATE_FAILED` envelope
carries a `timeout` object:

| Field | Meaning |
|-------|---------|
| `kind` | `wall_clock`, `idle`, `budget`, or `storm` |
| `effective_ms` | Wall-clock timeout actually applied (post-clamp) |
| `requested_ms` | Timeout the caller requested |
| `budget_clamped` | `true` when an inherited budget reduced `effective_ms` |
| `idle_timeout_ms` | Configured idle timeout, `null` when none |
| `elapsed_ms` | Time from run start to termination |
| `last_progress_ms_ago` | Time since the last observed subtree activity (after the first successful probe; else `null`) |
| `child_active` | Whether the subtree showed activity within the last 120 seconds (`null` before the first successful probe) |
| `pending_question` | `true` when the child's latest part is a running `question` tool call |
| `storm_session_id` | The counted session holding the highest per-session run of consecutive compactions -- present only on the `storm` kind, `null` for every other kind |
| `timeout_provenance` | Per-task derivation provenance riding the delegation result beside `timeout`: every derivation input, the unclamped derived value, the ceiling, and the clamp outcome. Present on every per-task delegation result -- success or failure; absent for every non-per-task caller |
| `remaining_ms` | Remaining budgeted-ancestor budget in milliseconds at result time, floored at zero. Carried by per-task results under a budgeted ancestor -- success, failure, or `budget_exhausted` alike; omitted when unbudgeted |
| `retry` | Executor-owned bounded-retry provenance (per-task delegations): `first_attempt_kind` and `resume_relayed`. Present when the per-task executor re-issued a retryable timeout termination once with the resume context tool-rendered into the retry prompt -- on the success that retry produced and on the returned failure alike; absent for first-attempt results, never-retried failures, and non-per-task callers |

Command-path delegations additionally carry `resume` -- the
state `command`, `key`, `last_checkpoint_step`, and
`completed_steps` read from the progress state store after the
child stops -- so an orchestrator can re-delegate the same
command from its last checkpoint. Prompt-only per-task
delegations (`checkpoint_step: "implement"` plus `phase`) carry
a lighter `timeout.resume` hint: `files_modified` and
`tasks_completed`, the files the child touched and the tasks.md
checkboxes it completed since the delegation started. The hint
is advisory input to the executor-owned bounded retry (the
retry prompt re-anchors without merging edits), carries
paths and task ids only -- never message content -- and is
assembled by diffing delegation-start state at abort time. An
unreadable state on either path yields `resume: null`. On a
retryable wall-clock or idle termination, the per-task executor
re-issues the delegation exactly once with the resume context
-- the relayed hint, or the tasks.md checkbox state when the
hint is null -- tool-rendered into the retry prompt, and marks
the result with `retry` provenance (`first_attempt_kind`,
`resume_relayed`); a failure carrying it consumed the bound,
and non-retryable terminations (`budget_exhausted`) are never
retried.

The recovery protocol that `/uf.run-pipeline-plan` applies to
this envelope (gate-timeout recovery on `pending_question`, a
single resume re-delegation on an idle timeout, blocked-item
handling on wall-clock and budget timeouts) is specified in the
`run-plan-command` capability (requirement RPC-FR-001, change
`delegation-timeout-budgets`).

### Compaction-storm and final-text failures

Two additional failure classes end or reclassify a run through
the same `DELEGATE_FAILED` envelope:

- `context_thrash` (retryable) -- the compaction-storm detector
  aborted the child after a single counted session reached the
  configured threshold of consecutive compaction events with no
  substantive progress (see `### Compaction-storm threshold`
  under `## Delegation Model Matrix`), or the final-text guard
  reclassified a compaction-summary result when one counted
  session's consecutive count reached the threshold. The error
  message names the storming session and its consecutive count;
  the envelope carries the `storm` timeout kind with
  `storm_session_id` and, on the command path, the durable
  resume state.
- `synthetic_final_text` (retryable) -- the child's final
  message was a compaction summary or the synthetic
  continuation prompt rather than authored output, so the run
  is never reported as success. The error message preserves the
  offending text with secrets redacted and length truncated to
  a documented maximum of 2,048 characters. No limit ended the
  run, so the envelope carries neither `timeout` nor `resume`.

---

## Common Scenarios

### Using Vertex AI as LLM provider

Configure the gateway to use Google Vertex AI as the backend
provider:

```yaml
gateway:
  provider: vertex
```

Set the required environment variables for Vertex AI
authentication:

```bash
export VERTEX_LOCATION="us-central1"
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"
```

Alternatively, set the provider via environment variable:

```bash
export UF_GATEWAY_PROVIDER=vertex
```

### Skipping tools during setup

To skip installing specific tools (for example, if you manage
them separately or do not need them):

```yaml
setup:
  skip:
    - ollama
    - dewey
    - replicator
```

Individual tools can also be skipped via the `tools` map by
setting their method to `skip`:

```yaml
setup:
  tools:
    ollama:
      method: skip
    dewey:
      method: skip
```

### Custom sandbox resources

Allocate more memory and CPUs to the containerized sandbox
for resource-intensive workloads:

```yaml
sandbox:
  resources:
    memory: 16g
    cpus: "8"
```

### Custom embedding model

Replace the default `granite-embedding:30m` model with a
different Ollama-compatible embedding model:

```yaml
embedding:
  model: mxbai-embed-large
  dimensions: 1024
```

Or override via environment variables without modifying the
config file:

```bash
export OLLAMA_MODEL=mxbai-embed-large
export OLLAMA_EMBED_DIM=1024
```

### Using DevPod as sandbox backend

DevPod provides persistent cloud development environments
with `.devcontainer/devcontainer.json` support.

```yaml
sandbox:
  backend: devpod
  ide: vscode  # optional: none, vscode, openvscode, fleet, jupyternotebook, cursor
```

Initialize a DevPod workspace definition:

```bash
# Scaffold .devcontainer/devcontainer.json (OS-specific)
uf sandbox init

# Create and enter the workspace
uf sandbox create --backend devpod

# Create with VS Code IDE
uf sandbox create --backend devpod --ide vscode
```

`.devcontainer/` is gitignored because the generated config
is OS-specific (macOS and Linux use different Podman user
namespace flags). Each developer runs `uf sandbox init` to
generate their platform-appropriate config.

Auto-detection prefers DevPod when both the `devpod`
binary and `.devcontainer/devcontainer.json` exist in
the project. Falls back to Podman otherwise.

### User-level defaults

Place shared defaults in the user-level config file so they
apply to all projects. Repo-level settings override these:

```bash
mkdir -p ~/.config/uf
cat > ~/.config/uf/config.yaml << 'EOF'
setup:
  package_manager: dnf
sandbox:
  runtime: podman
EOF
```

Individual projects can then override specific fields in their
`.uf/config.yaml` without repeating the shared defaults.
