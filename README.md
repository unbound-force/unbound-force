# Unbound Force

The meta/organizational repository for the [Unbound Force](https://github.com/unbound-force) organization -- a superhero-themed AI agent swarm for software engineering.

## What is Unbound Force?

Unbound Force is an organization of AI agent personas (heroes) that collaborate as a software development swarm. Each hero is a separate repository with a distinct role:

| Hero | Role | Status |
|------|------|--------|
| **Gaze** | Tester (Quality Sentinel) | Implemented |
| **Cobalt-Crush** | Developer (Engineering Core) | Implemented (embedded in `unbound-force`) |
| **The Divisor** | PR Reviewer (Council) | Implemented (embedded in `unbound-force`) |

## Constitution

This organization is governed by a [constitution](.specify/memory/constitution.md) that defines six core principles:

1. **Autonomous Collaboration** -- Heroes communicate through well-defined artifacts, not runtime coupling. Every hero completes its primary function independently.
2. **Composability First** -- Every hero is independently installable and usable alone. Combining heroes produces additive value without mandatory dependencies.
3. **Observable Quality** -- Every hero produces machine-parseable output (JSON minimum) with provenance metadata. Quality claims are backed by automated evidence.
4. **Testability** -- Every component MUST be testable in isolation without requiring external services or shared mutable state.
5. **Security by Default** -- Security is a structural property, not a review-time afterthought: supply chain integrity, input validation, and least privilege enforced by design.
6. **Deterministic Execution** -- Agent context is a scarce shared resource: deterministic procedures run in tested tools; judgment lives in instruction prose.

All hero repositories must maintain constitutions that align with (and never contradict) these org-level principles.

## Getting Started

### macOS (Homebrew)

```bash
brew install unbound-force/tap/unbound-force
```

### Fedora / RHEL (dnf)

```bash
sudo dnf install -y "$(
  curl -fsSL \
    https://api.github.com/repos/unbound-force/unbound-force/releases/latest |
  grep -o 'https://[^"]*linux_amd64\.rpm'
)"
```

### Build from Source

```bash
git clone https://github.com/unbound-force/unbound-force.git
cd unbound-force
make install
```

Requires Go 1.25+ and `make`. Installs `unbound-force` and creates a `uf` symlink in `$GOPATH/bin`. Ensure `$GOPATH/bin` is on your `$PATH`, then verify with `uf version`.

See **[QUICKSTART.md](QUICKSTART.md)** for full installation instructions (macOS and Fedora/RHEL), first-use walkthrough, and platform-specific guidance. See **[Usage Guide](docs/usage.md)** for common workflows and command reference.

## Specification Framework

The framework provides:

- **Speckit** (strategic): Full 9-phase pipeline for architectural work (`/speckit.specify` through `/speckit.implement`)
- **OpenSpec** (tactical): Lightweight workflow for bug fixes and small changes (`/opsx-propose` through `/opsx-archive`)
- **Quick** (trivial): Spec-less pipeline for trivial fixes, chores, and docs (`/uf.unleash` creates the `quick/<name>` branch; full quality gates)
- **Constitution governance bridge**: Every proposal includes alignment assessment against the six org principles

`uf init` scaffolds 65+ files into your repository: templates, scripts, commands, agents, Divisor review personas, convention packs, and the custom `unbound-force` OpenSpec schema. Use `uf init --divisor` to deploy only the PR review agents and convention packs. Convention packs are limited to the languages the repo uses; use `--lang` (comma-separated) to override language auto-detection. User-owned files are skipped on re-run; tool-owned files are auto-updated when content changes. The emitted OpenCode files are version-gated on the detected runtime: a v1 runtime receives the v1-shaped `opencode.json` and package assets, while a v2 runtime receives v2-native shapes (object-form `plugins`, nested `mcp.servers`, a `permissions` array, and the `external_directory` ask rule preserving v1's deny-by-default posture); when the runtime version cannot be determined, `uf init` fails closed rather than guessing.

The Divisor review council now fans out across multiple models (`/uf.review-council`, `/uf.triage-issue`, `/uf.address-feedback`), configured via `.uf/review-matrix.yaml` and `.uf/reviewer-capabilities.yaml`. `make plugin-test` runs the TypeScript plugin suite and `make coverage-gate` enforces scope-based Go coverage; both are part of `make check`. The TypeScript plugin toolchain requires a Node version matching the transitive `ini@7.0.0` engine range (^22.22.2 || ^24.15.0 || >=26.0.0, declared in `.opencode/package.json`); `uf init` consumers inherit it via the scaffolded package manifests.

See [AGENTS.md](AGENTS.md) for full workflow documentation and boundary guidelines. See [docs/architecture.md](docs/architecture.md) for how all components connect, [docs/cli-reference.md](docs/cli-reference.md) for CLI reference, and [docs/configuration.md](docs/configuration.md) for configuration guide.

## Repository Contents

This repo contains architectural design specs for all heroes and shared standards:

- **`specs/`** -- 35 architectural specifications covering constitution, hero architectures, swarm orchestration, tooling, and workflows
- **`cmd/unbound-force/`** -- Go CLI binary for framework distribution
- **`internal/`** -- Business logic packages (scaffold, sandbox, gateway, config, doctor, gate, setup, schemas, artifacts, coveragegate, textutil, homebrew)
- **`.specify/memory/constitution.md`** -- The org constitution (highest authority)
- **`openspec/`** -- OpenSpec tactical workflow configuration and schema
- **`schemas/`** -- JSON Schema registry
- **`.opencode/`** -- 18 agents, ~40 commands, skills, convention packs
- **`docs/`** -- [Architecture](docs/architecture.md), [usage guide](docs/usage.md), [CLI reference](docs/cli-reference.md), [configuration](docs/configuration.md), [hero descriptions](docs/heroes.md)
- **`opencode.json`** -- MCP server configuration (Dewey, Replicator)
- **`AGENTS.md`** -- Development conventions and workflow guide

## Knowledge Layer

Project knowledge is indexed and queryable via [Dewey](https://github.com/unbound-force/dewey), a semantic knowledge layer that combines graph traversal with vector-based semantic search. Hero agents can search specs, find similar documents, traverse cross-references, and query document metadata via MCP tools without loading entire files into their context windows. See `specs/014-dewey-architecture/` for the design and `specs/015-dewey-integration/` for agent integration details.

See [AGENTS.md](AGENTS.md) for full project structure, spec organization, and development workflow.

## License

[Apache 2.0](LICENSE)
