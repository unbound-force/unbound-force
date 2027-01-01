// SPDX-License-Identifier: Apache-2.0

package config

// Template returns the full commented-out YAML template for the
// current config version. All 6 sections are present with inline
// comments documenting valid values and defaults.
func Template() string {
	return `# .uf/config.yaml
# Unbound Force project configuration.
# All values shown are defaults — only uncomment what you want to change.
# CLI flags and environment variables override these settings.
# Env var overrides: UF_PACKAGE_MANAGER, OLLAMA_MODEL, OLLAMA_HOST,
#   UF_SANDBOX_IMAGE, UF_SANDBOX_BACKEND, UF_SANDBOX_RUNTIME,
#   UF_GATEWAY_PORT, UF_GATEWAY_PROVIDER

# ─── Setup Preferences ───────────────────────────────────────
# Controls how ` + "`uf setup`" + ` installs tools.
# setup:
#   package_manager: auto        # auto | homebrew | dnf | apt | manual
#   npm_timeout_seconds: "120"   # seconds per npm network step for --opencode v2 (1-900)
#   skip: []                     # tool names to skip: [ollama, dewey, ...]
#   tools:                       # per-tool install overrides
#     opencode:
#       method: auto             # auto | homebrew | curl | skip
#     gaze:
#       method: auto             # auto | homebrew | rpm | skip
#     node:
#       method: auto             # auto | nvm | fnm | mise | homebrew | skip
#       version: "22"            # target version when installing
#     gh:
#       method: auto             # auto | homebrew | skip
#     ollama:
#       method: auto             # auto | homebrew | skip
#     dewey:
#       method: auto             # auto | homebrew | skip
#     replicator:
#       method: auto             # auto | homebrew | skip

# ─── Scaffold Preferences ────────────────────────────────────
# Controls what ` + "`uf init`" + ` deploys.
# scaffold:
#   language: auto               # auto | go | typescript | python | rust

# ─── Embedding ────────────────────────────────────────────────
# Controls the embedding model used by Dewey.
# embedding:
#   model: granite-embedding:30m
#   dimensions: 256
#   provider: ollama             # ollama (only supported today)
#   host: http://localhost:11434

# ─── Sandbox ──────────────────────────────────────────────────
# Controls ` + "`uf sandbox`" + ` behavior.
# sandbox:
#   runtime: auto                # auto | podman | docker
#   backend: auto                # auto | podman
#   image: quay.io/unbound-force/opencode-dev:v1   # unset by default: auto-selected from your opencode major (:v1/:v2)
#   ide: none                    # none | vscode | openvscode | fleet | jupyternotebook | cursor
#   resources:
#     memory: 8g
#     cpus: "4"
#   mode: isolated               # isolated | direct
#   demo_ports: []

# ─── Gateway ──────────────────────────────────────────────────
# Controls ` + "`uf gateway`" + ` behavior.
# gateway:
#   port: 53147
#   provider: auto               # auto | anthropic | vertex | bedrock

# ─── Doctor ───────────────────────────────────────────────────
# Controls ` + "`uf doctor`" + ` check behavior.
# doctor:
#   skip: []                     # check names to skip
#   tools:                       # override tool severity
#     gaze: recommended          # required | recommended | optional
`
}

// knownSections lists the top-level section names in the current
// config template. Used by InitFile to detect added/removed
// sections.
var knownSections = []string{
	"setup",
	"scaffold",
	"embedding",
	"sandbox",
	"gateway",
	"doctor",
}

// retiredSections lists top-level section names that earlier
// config versions wrote but nothing reads any more. They are
// not in the template: InitFile detects them so it can strip
// them from an existing file, and RetiredSections reports them
// so `uf config validate` can warn that they are ignored.
//
//   - workflow: read only by the /workflow orchestration
//     removed in v0.20.0 (remove-mutimind-mxf-orchestration).
var retiredSections = []string{
	"workflow",
}
