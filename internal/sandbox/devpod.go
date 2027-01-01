package sandbox

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// validIDEs lists the IDE values supported by DevPod.
// Used by validateIDE to reject unknown values before
// invoking devpod up.
var validIDEs = []string{
	"none", "vscode", "openvscode",
	"fleet", "jupyternotebook", "cursor",
}

// safeWSNameRe validates that a workspace name contains only
// characters safe for shell command interpolation. This is
// the enforcement boundary for Principle V (Security by Default):
// even though projectName() sanitizes upstream, this guard
// ensures the invariant holds regardless of how wsName is
// derived in the future.
var safeWSNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$`)

// validateIDE checks that the IDE value is in the set of
// DevPod-supported IDEs. Returns an error listing all valid
// values when the input is not recognized.
func validateIDE(ide string) error {
	for _, v := range validIDEs {
		if ide == v {
			return nil
		}
	}
	return fmt.Errorf(
		"unknown IDE: %s, use one of: %s",
		ide, strings.Join(validIDEs, ", "))
}

// DevPodBackend implements Backend for DevPod workspaces
// using devcontainer.json configuration. DevPod is invoked
// as a subprocess via the ExecCmd injection pattern (D1:
// subprocess only, no Go library imports).
//
// Port contract (SBX-FR-049, task 4.3): DevPod owns the
// host-side publish. It forwards the workspace's
// devcontainer.json forwardPorts — both sides
// DefaultServerPort in the template `uf sandbox init`
// writes — and `devpod up` accepts no port argument, so
// this backend never scans for a free host port and never
// retries a bind race; the task 4.1/4.2 scan-and-retry
// machinery applies only where the backend controls the
// publish (recorded decision: "DevPod manages its own port
// forwarding", openspec/changes/fix-devcontainer-forward-ports
// Non-Goals). The port report sites below (attachOrDetach,
// Status, Attach) resolve through serverPort: no DevPod
// path records Options.ServerPort, so the reported port is
// DefaultServerPort, coherent with the waitForHealth and
// health-endpoint major probes on the same helper.
type DevPodBackend struct{}

// Name returns the backend identifier.
func (b *DevPodBackend) Name() string { return BackendDevPod }

// devpodWorkspaceName returns the DevPod workspace name
// for a project: "uf-sandbox-<project-name>". Matches the
// DevPod workspace naming convention (D5).
func devpodWorkspaceName(opts Options) string {
	return "uf-sandbox-" + projectName(opts.ProjectDir)
}

// Create provisions a DevPod workspace with the project's
// devcontainer configuration.
//
// Pre-flight checks:
//  1. DevPod >= 0.5.0 (D5b: minimum version)
//  2. .devcontainer/devcontainer.json exists
//
// Then calls: devpod up <project-dir> --provider podman
// --id <workspace-name> --ide none [--workspace-env ...]
//
// The --provider podman flag references the docker provider
// registered under the name "podman" by uf setup
// (devpod provider add docker --name podman -o DOCKER_PATH=podman).
// It does not require podman to be in PATH.
func (b *DevPodBackend) Create(opts Options) error {
	opts.defaults()
	opts = DefaultConfig(opts)

	// Deferred explicit-image validation failure (SBX-FR-046) —
	// see DefaultConfig.
	if err := opts.imageValidationError; err != nil {
		return err
	}

	// Pre-flight: verify DevPod >= 0.5.0 (D5b).
	if err := checkDevPodVersion(opts); err != nil {
		return err
	}

	// Pre-flight: devcontainer.json must exist.
	dcPath := filepath.Join(opts.ProjectDir,
		".devcontainer", "devcontainer.json")
	if _, err := opts.ReadFile(dcPath); err != nil {
		return fmt.Errorf(
			".devcontainer/devcontainer.json not found — " +
				"run `uf sandbox init` to create it")
	}

	// Validate IDE before building args — fail early with
	// a clear error listing valid values (D3).
	if err := validateIDE(opts.IDE); err != nil {
		return err
	}

	wsName := devpodWorkspaceName(opts)

	// Build devpod up arguments.
	args := []string{
		"up", opts.ProjectDir,
		"--provider", "podman",
		"--id", wsName,
		"--ide", opts.IDE,
	}

	// Gateway env var injection via --workspace-env (D4).
	if opts.GatewayActive {
		args = append(args,
			"--workspace-env",
			fmt.Sprintf("ANTHROPIC_BASE_URL=http://host.containers.internal:%d",
				opts.GatewayPort),
			"--workspace-env",
			"ANTHROPIC_API_KEY=gateway",
		)
	}

	fmt.Fprintf(opts.Stderr, "Creating DevPod workspace %s...\n", wsName)

	out, err := opts.ExecCmd("devpod", args...)
	if err != nil {
		// D12: Check workspace status before reporting error.
		// DevPod v0.6.x has a Bun tunnel bug that causes
		// non-zero exit even after successful workspace
		// creation. Use workspace status as source of truth.
		if b.isWorkspaceRunning(opts, wsName) {
			fmt.Fprintf(opts.Stderr,
				"DevPod workspace created: %s "+
					"(IDE tunnel had a non-fatal error)\n", wsName)
		} else {
			return fmt.Errorf("devpod up failed: %w: %s — "+
				"run 'uf doctor' to diagnose or 'uf setup' to configure",
				err, strings.TrimSpace(string(out)))
		}
	} else {
		fmt.Fprintf(opts.Stderr, "DevPod workspace created: %s\n", wsName)
	}

	// D11: Wait for OpenCode server health check after
	// creation, matching the pattern in Start().
	fmt.Fprintf(opts.Stderr, "Waiting for OpenCode server...\n")
	if err := waitForHealth(opts, opts.HealthCheckTimeout); err != nil {
		// D13: SSH fallback — start server manually for
		// workspaces where postStartCommand didn't run.
		if sshErr := b.startServerViaSSH(opts, wsName); sshErr == nil {
			// Server started via SSH, wait again with
			// shorter timeout.
			if err2 := waitForHealth(opts, 15*time.Second); err2 == nil {
				return b.attachOrDetach(opts)
			}
		}
		// Health check failed and SSH fallback didn't help.
		// Report the workspace as created but without the
		// server — don't attempt attach.
		fmt.Fprintf(opts.Stderr,
			"Warning: OpenCode server not responding.\n"+
				"Workspace created. Try: uf sandbox attach\n")
		return nil
	}

	return b.attachOrDetach(opts)
}

// Start resumes a stopped DevPod workspace by calling
// devpod up --id <name> (idempotent — starts or resumes).
func (b *DevPodBackend) Start(opts Options) error {
	opts.defaults()
	opts = DefaultConfig(opts)

	// Deferred explicit-image validation failure (SBX-FR-046) —
	// see DefaultConfig.
	if err := opts.imageValidationError; err != nil {
		return err
	}

	// Validate IDE before building args — fail early with
	// a clear error listing valid values (D3).
	if err := validateIDE(opts.IDE); err != nil {
		return err
	}

	wsName := devpodWorkspaceName(opts)

	args := []string{"up", "--id", wsName, "--ide", opts.IDE}

	fmt.Fprintf(opts.Stderr, "Resuming DevPod workspace %s...\n", wsName)

	out, err := opts.ExecCmd("devpod", args...)
	if err != nil {
		// D12: Check workspace status before reporting error.
		if b.isWorkspaceRunning(opts, wsName) {
			fmt.Fprintf(opts.Stderr,
				"DevPod workspace resumed: %s "+
					"(IDE tunnel had a non-fatal error)\n", wsName)
		} else {
			return fmt.Errorf("devpod up failed: %w: %s — "+
				"run 'uf doctor' to diagnose or 'uf setup' to configure",
				err, strings.TrimSpace(string(out)))
		}
	}

	// Wait for the OpenCode server health check before
	// attaching. DevPod containers may take a moment to
	// start the server via postStartCommand.
	//
	// D3/D8: Health timeout is non-fatal for DevPod
	// because VS Code connects independently via its
	// own tunnel. The user can still attach manually
	// via "uf sandbox attach".
	fmt.Fprintf(opts.Stderr, "Waiting for OpenCode server...\n")
	if err := waitForHealth(opts, opts.HealthCheckTimeout); err != nil {
		// D13: SSH fallback — start server manually for
		// workspaces where postStartCommand didn't run.
		if sshErr := b.startServerViaSSH(opts, wsName); sshErr == nil {
			if err2 := waitForHealth(opts, 15*time.Second); err2 == nil {
				return b.attachOrDetach(opts)
			}
		}
		fmt.Fprintf(opts.Stderr,
			"Warning: OpenCode server not responding.\n"+
				"VS Code may still be connected. Try: uf sandbox attach\n")
		return nil
	}

	return b.attachOrDetach(opts)
}

// Stop stops a running DevPod workspace.
func (b *DevPodBackend) Stop(opts Options) error {
	opts.defaults()

	wsName := devpodWorkspaceName(opts)

	out, err := opts.ExecCmd("devpod", "stop", wsName)
	if err != nil {
		return fmt.Errorf("devpod stop failed: %w: %s", err,
			strings.TrimSpace(string(out)))
	}

	fmt.Fprintf(opts.Stdout, "Sandbox stopped (state preserved).\n")
	return nil
}

// Destroy permanently deletes the DevPod workspace.
func (b *DevPodBackend) Destroy(opts Options) error {
	opts.defaults()

	wsName := devpodWorkspaceName(opts)

	out, err := opts.ExecCmd("devpod", "delete", wsName, "--force")
	if err != nil {
		return fmt.Errorf("devpod delete failed: %w: %s", err,
			strings.TrimSpace(string(out)))
	}

	fmt.Fprintf(opts.Stdout, "Sandbox destroyed.\n")
	return nil
}

// isWorkspaceRunning checks if a DevPod workspace is in the
// Running state by calling devpod status. Used by Create()
// and Start() to determine if a non-zero exit from devpod
// up was a tunnel error (workspace is fine) or a real
// failure (D12).
func (b *DevPodBackend) isWorkspaceRunning(opts Options, wsName string) bool {
	out, err := opts.ExecCmd("devpod", "status", wsName,
		"--output", "json")
	if err != nil {
		return false
	}
	var status devpodStatusOutput
	if err := json.Unmarshal(out, &status); err != nil {
		return false
	}
	return strings.EqualFold(status.State, "Running")
}

// startServerViaSSH starts the OpenCode server inside a
// DevPod workspace via SSH. This is a fallback for
// workspaces created before the postStartCommand was added
// to the devcontainer template, or when postStartCommand
// failed to execute (D13).
//
// Uses --start-services=false to disable port forwarding
// (which would hang if DevPod already has a tunnel open on
// port 4096) and --command for clean command execution.
//
// Injection safety: wsName is derived from opts.ProjectDir
// via projectName(), which sanitizes to [a-z0-9-]. The guard
// below enforces this invariant at the shell-execution boundary
// so that future changes to wsName derivation cannot silently
// reintroduce an injection vector (Principle V).
func (b *DevPodBackend) startServerViaSSH(opts Options, wsName string) error {
	if !safeWSNameRe.MatchString(wsName) {
		return fmt.Errorf("unsafe workspace name %q: "+
			"must match [a-z0-9][a-z0-9-]*[a-z0-9]", wsName)
	}
	// The serve command below is major-agnostic (SBX-FR-048,
	// verified against v1.19.0 and npm-installed
	// @opencode/cli@2.7.0): it passes only `--port`, which both
	// majors accept. v2 dropped `--pure` and `--mdns`/
	// `--mdns-domain` from `opencode serve`, but this command
	// never passed them, so no flag changes are needed for v2.
	// SBX-FR-049 (task 4.3): the serve port below is the
	// container-side bind, which stays DefaultServerPort —
	// DevPod forwards host DefaultServerPort to container
	// DefaultServerPort from the workspace's devcontainer.json
	// forwardPorts, so serving on any other port would strand
	// the server behind the forwarding. The host side of that
	// mapping is DevPod's to bind (the backend does not
	// control the publish), so no free-port scan or bind-race
	// retry runs on this path. The rendered command is pinned
	// by TestDevPodStartServerViaSSH_ServeFlagsCompatibleWithV2.
	_, err := opts.ExecCmd("devpod", "ssh", wsName,
		"--start-services=false",
		"--workdir", "/",
		"--command",
		fmt.Sprintf("cd /workspaces/%s"+
			" && nohup opencode serve --port %d"+
			" > /tmp/opencode-server.log 2>&1 &",
			wsName, DefaultServerPort))
	return err
}

// attachOrDetach handles the detach/attach decision after
// a successful workspace create or start. If --detach is
// set, prints the server URL and returns. Otherwise,
// attaches the TUI.
func (b *DevPodBackend) attachOrDetach(opts Options) error {
	// SBX-FR-049 (task 4.3): DevPod owns the host-side
	// forwarding, so no DevPod path records a resolved port
	// and serverPort stays DefaultServerPort here. Threaded
	// through the shared helper to stay coherent with the
	// waitForHealth probe Create/Start just ran on the same
	// port.
	serverURL := fmt.Sprintf("http://localhost:%d", serverPort(opts))
	if opts.Detach {
		fmt.Fprintf(opts.Stdout,
			"Sandbox ready (detached).\nServer: %s\n", serverURL)
		return nil
	}
	fmt.Fprintf(opts.Stderr, "Attaching to sandbox...\n")
	return b.Attach(opts)
}

// devpodStatusOutput is the subset of devpod status JSON
// output that we parse. DevPod returns a JSON object with
// workspace state information.
type devpodStatusOutput struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	Provider string `json:"provider"`
	IDE      string `json:"ide"`
}

// Status returns the current state of the DevPod workspace.
func (b *DevPodBackend) Status(opts Options) (WorkspaceStatus, error) {
	opts.defaults()

	wsName := devpodWorkspaceName(opts)

	out, err := opts.ExecCmd("devpod", "status", wsName,
		"--output", "json")
	if err != nil {
		// Workspace does not exist.
		return WorkspaceStatus{}, nil
	}

	var status devpodStatusOutput
	if err := json.Unmarshal(out, &status); err != nil {
		return WorkspaceStatus{}, fmt.Errorf(
			"parse devpod status: %w", err)
	}

	ws := WorkspaceStatus{
		Exists:     true,
		Running:    strings.EqualFold(status.State, "Running"),
		Backend:    BackendDevPod,
		Name:       wsName,
		ID:         status.ID,
		Persistent: true,
		Mode:       opts.Mode,
		ProjectDir: opts.ProjectDir,
		// SBX-FR-049 (task 4.3): serverPort keeps the reported
		// URL coherent with the health probe; DevPod never
		// records a resolved port, so this is DefaultServerPort.
		ServerURL: fmt.Sprintf("http://localhost:%d", serverPort(opts)),
	}

	return ws, nil
}

// Attach connects the TUI to the running DevPod workspace's
// OpenCode server through the host's opencode client. The
// invocation is per-major (SBX-FR-048): `opencode attach <url>`
// on v1, the global `opencode --server <url>` on v2 — v2 removed
// the `attach` subcommand (verified against v1.19.0 and
// @opencode/cli@2.7.0).
func (b *DevPodBackend) Attach(opts Options) error {
	opts.defaults()

	if _, err := opts.LookPath("opencode"); err != nil {
		return fmt.Errorf(
			"opencode not found. Install: brew install anomalyco/tap/opencode")
	}

	// Pre-attach version mismatch guard (SBX-FR-047, design.md D3):
	// attach is refused unless the host and container opencode majors
	// are both readable and equal — ensureVersionMatch fails closed on
	// a mismatch or an unobtainable major on either side. DevPod
	// workspaces have no podman-inspectable container on ssh
	// providers, so the container-image source is skipped (empty
	// container name) and the image-label source yields nothing by
	// design; the guard degrades to the health endpoint, failing
	// closed when that yields nothing too (design.md D3: no bypass
	// for this path). The matched major it returns selects the
	// per-major attach argv below (SBX-FR-048).
	hostMajor, err := ensureVersionMatch(opts, "")
	if err != nil {
		return err
	}

	// SBX-FR-049 (task 4.3): the URL reports the same port the
	// mismatch guard's health-endpoint source just probed
	// (serverMajorFromHealthEndpoint resolves through serverPort
	// too), so the attach client can never target a port the
	// guard did not vouch for. DevPod owns the host-side
	// forwarding and never records a resolved port, so this
	// stays DefaultServerPort on every real DevPod run.
	serverURL := fmt.Sprintf("http://localhost:%d", serverPort(opts))
	// SBX-FR-048: per-major attach argv — v1 `attach <url>`,
	// v2 global `--server <url>`.
	return opts.ExecInteractive("opencode", buildAttachArgs(hostMajor, serverURL)...)
}

// parseDevPodVersion runs `devpod version` and parses the
// semver output. Returns major, minor, patch as integers.
// Follows the parsePodmanVersion() pattern (D5b).
func parseDevPodVersion(opts Options) (int, int, int, error) {
	out, err := opts.ExecCmd("devpod", "version")
	if err != nil {
		return 0, 0, 0, fmt.Errorf(
			"failed to get devpod version: %w", err)
	}

	// DevPod version output is typically just "v0.5.18" or
	// "0.5.18". Strip leading 'v' if present.
	version := strings.TrimSpace(string(out))
	version = strings.TrimPrefix(version, "v")

	segments := strings.SplitN(version, ".", 3)
	if len(segments) < 2 {
		return 0, 0, 0, fmt.Errorf(
			"cannot parse devpod version: %s", version)
	}

	major, err := strconv.Atoi(segments[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf(
			"cannot parse major version: %w", err)
	}
	minor, err := strconv.Atoi(segments[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf(
			"cannot parse minor version: %w", err)
	}

	patch := 0
	if len(segments) >= 3 {
		// Patch may contain pre-release suffix (e.g., "18-beta").
		patchStr := segments[2]
		if dashIdx := strings.IndexByte(patchStr, '-'); dashIdx >= 0 {
			patchStr = patchStr[:dashIdx]
		}
		patch, _ = strconv.Atoi(patchStr)
	}

	return major, minor, patch, nil
}

// checkDevPodVersion verifies DevPod >= 0.5.0 is installed.
func checkDevPodVersion(opts Options) error {
	major, minor, _, err := parseDevPodVersion(opts)
	if err != nil {
		return err
	}

	// Minimum version: 0.5.0 (D5b).
	if major == 0 && minor < 5 {
		return fmt.Errorf(
			"devpod >= 0.5.0 required (current: %d.%d). "+
				"Update: https://devpod.sh/docs/getting-started/install",
			major, minor)
	}

	return nil
}

// isDevPodWorkspace checks if a DevPod workspace exists
// for the current project by calling devpod status. Returns
// true if the workspace exists (any state). Guarded by
// LookPath("devpod") — returns false if DevPod is not
// installed (D5a).
func isDevPodWorkspace(opts Options) bool {
	if _, err := opts.LookPath("devpod"); err != nil {
		return false
	}

	wsName := devpodWorkspaceName(opts)
	_, err := opts.ExecCmd("devpod", "status", wsName,
		"--output", "json")
	return err == nil
}
