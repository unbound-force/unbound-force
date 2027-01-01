package sandbox

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// PodmanBackend implements Backend for local Podman
// containers with named volumes for persistent state.
type PodmanBackend struct{}

// Name returns the backend identifier.
func (b *PodmanBackend) Name() string { return BackendPodman }

// Create provisions a persistent Podman workspace with
// named volumes. Seeds the workspace with the project's
// source code.
//
// Steps:
//  1. Check podman is in PATH
//  2. Verify no workspace exists (named volume check)
//  3. Create named volume: uf-sandbox-<project-name>
//  4. Start container with named volume mount
//  5. Copy project source into workspace
//  6. Wait for health check
//
// Returns error if workspace already exists.
func (b *PodmanBackend) Create(opts Options) error {
	opts.defaults()
	opts = DefaultConfig(opts)

	// Deferred explicit-image validation failure (SBX-FR-046) —
	// see DefaultConfig.
	if err := opts.imageValidationError; err != nil {
		return err
	}

	// Verify podman is in PATH.
	if _, err := opts.LookPath("podman"); err != nil {
		return fmt.Errorf(
			"podman not found. Install: brew install podman")
	}

	volName := volumeNameForProject(opts.ProjectDir)
	ctrName := containerNameForProject(opts.ProjectDir)

	// Check if workspace already exists.
	if _, err := opts.ExecCmd("podman", "volume", "inspect", volName); err == nil {
		proj := projectName(opts.ProjectDir)
		return fmt.Errorf(
			"sandbox already exists for %s, use `uf sandbox start` or `uf sandbox destroy` first",
			proj)
	}

	// SBX-FR-051: pin an auto-selected image to its digest before
	// creating anything, so a failed resolution leaves no volume
	// or container behind. Explicit images pass through — podman
	// run auto-pulls them, preserving the historical Create
	// behavior for user-specified references.
	if err := pinAutoSelectedImage(&opts); err != nil {
		return err
	}

	// Create named volume.
	if out, err := opts.ExecCmd("podman", "volume", "create", volName); err != nil {
		return fmt.Errorf("failed to create volume: %s", strings.TrimSpace(string(out)))
	}

	// SBX-FR-049: resolve a free host port, publish the server on
	// it, and retry past bind races (the chosen port is reported on
	// stderr by the retry helper). The resolved port is recorded on
	// opts so the health check, the guard's health-endpoint source,
	// and the attach URL below all use it instead of the default.
	platform := DetectPlatform(opts)
	hostPort, err := startContainerWithPortRetry(opts, ctrName, func(port int) []string {
		return buildPersistentRunArgs(opts, platform, ctrName, volName, port)
	})
	if err != nil {
		// Partial failure cleanup: remove volume. The retry
		// helper already removed a failed Created-state container.
		_, _ = opts.ExecCmd("podman", "rm", "-f", ctrName)
		_, _ = opts.ExecCmd("podman", "volume", "rm", volName)
		return err
	}
	opts.ServerPort = hostPort

	// Copy project source into the named volume.
	src := filepath.Join(opts.ProjectDir, ".")
	dst := ctrName + ":/workspace/"
	if out, err := opts.ExecCmd("podman", "cp", src, dst); err != nil {
		// Partial failure cleanup.
		_, _ = opts.ExecCmd("podman", "rm", "-f", ctrName)
		_, _ = opts.ExecCmd("podman", "volume", "rm", volName)
		return fmt.Errorf("failed to copy source: %s",
			strings.TrimSpace(string(out)))
	}

	// Fix workspace permissions after copy. The podman cp
	// command preserves host ownership which may not match
	// the container's dev user (UID 1000).
	fmt.Fprintf(opts.Stderr, "Fixing workspace permissions...\n")
	if out, err := opts.ExecCmd("podman", "exec", ctrName,
		"chown", "-R", "dev:dev", "/workspace"); err != nil {
		// Partial failure cleanup.
		_, _ = opts.ExecCmd("podman", "rm", "-f", ctrName)
		_, _ = opts.ExecCmd("podman", "volume", "rm", volName)
		return fmt.Errorf("failed to fix permissions: %s",
			strings.TrimSpace(string(out)))
	}

	fmt.Fprintf(opts.Stderr, "Waiting for OpenCode server...\n")

	// Wait for health check.
	if err := waitForHealth(opts, HealthTimeout); err != nil {
		// Partial failure cleanup.
		_, _ = opts.ExecCmd("podman", "rm", "-f", ctrName)
		_, _ = opts.ExecCmd("podman", "volume", "rm", volName)
		return err
	}

	// Set up git sync (best-effort).
	_ = setupGitSync(opts)

	fmt.Fprintf(opts.Stderr, "Sandbox created: %s\n", ctrName)

	serverURL := fmt.Sprintf("http://localhost:%d", serverPort(opts))

	if opts.Detach {
		fmt.Fprintf(opts.Stdout,
			"Sandbox created (detached).\nServer: %s\n", serverURL)
		return nil
	}

	fmt.Fprintf(opts.Stderr, "Attaching to sandbox...\n")
	return b.Attach(opts)
}

// Start resumes a stopped persistent workspace.
// If no persistent workspace exists, falls back to
// ephemeral mode (Spec 028 behavior via the top-level
// Start function).
func (b *PodmanBackend) Start(opts Options) error {
	opts.defaults()
	opts = DefaultConfig(opts)

	// Deferred explicit-image validation failure (SBX-FR-046) —
	// see DefaultConfig.
	if err := opts.imageValidationError; err != nil {
		return err
	}

	ctrName := containerNameForProject(opts.ProjectDir)
	volName := volumeNameForProject(opts.ProjectDir)

	// The named volume is the persistent workspace; without it
	// there is nothing to resume. (The top-level Start gates on
	// isPersistentWorkspace, but a DevPod workspace can coexist
	// with a missing podman volume when the backend is forced,
	// so this stays defensive.)
	if _, err := opts.ExecCmd("podman", "volume", "inspect", volName); err != nil {
		return fmt.Errorf("no persistent workspace found for %s",
			projectName(opts.ProjectDir))
	}

	// SBX-FR-049: resume the stopped container — or rebuild it on
	// a freshly scanned port when the start loses a bind race or
	// the container is gone. Either path yields the host port the
	// server is actually published on, recorded on opts so the
	// health check and the attach URL below use it.
	hostPort, err := resumeOrRebuildPersistent(opts, ctrName, volName)
	if err != nil {
		return err
	}
	opts.ServerPort = hostPort

	fmt.Fprintf(opts.Stderr, "Waiting for OpenCode server...\n")

	if err := waitForHealth(opts, HealthTimeout); err != nil {
		return err
	}

	serverURL := fmt.Sprintf("http://localhost:%d", serverPort(opts))

	if opts.Detach {
		fmt.Fprintf(opts.Stdout, "Sandbox resumed (detached).\nServer: %s\n", serverURL)
		return nil
	}

	fmt.Fprintf(opts.Stderr, "Attaching to sandbox...\n")
	return b.Attach(opts)
}

// resumeOrRebuildPersistent brings a persistent workspace's
// container up and returns the host port its OpenCode server is
// published on (SBX-FR-049).
//
// The existing stopped container is started in place — but the
// host port its publish records may have been taken while it was
// stopped, and `podman start` then fails with the same bind-class
// exit code as `podman run` (verified on podman 5.8.11). A
// bind-class start failure removes the stopped container and
// rebuilds it on a freshly scanned port; the named volume carries
// the workspace state, so the rebuild needs no seed copy. A
// missing container (the volume survives a manual `podman rm`)
// takes the same rebuild path. A resumed container publishes
// whatever port Create chose, so the port is discovered from
// Podman rather than assumed — and a discovery failure fails
// closed, because the health check would otherwise probe a
// wrong port until timeout.
//
// A rebuild is a create, so SBX-FR-051 applies to it: the
// container is created from a digest-pinned reference, never
// from a bare auto-selected tag. When the old container still
// exists (bind-race path), its own image reference — read
// before the removal — is the record (design.md D7): the
// rebuild recreates the image the sandbox actually ran, even if
// the auto-selected tag has since moved. Without a record
// (missing container, or an unreadable one) the auto-selected
// tag is pinned exactly like Create does.
func resumeOrRebuildPersistent(opts Options, ctrName, volName string) (int, error) {
	rebuildImage := ""
	if _, err := opts.ExecCmd("podman", "inspect", ctrName); err == nil {
		out, startErr := opts.ExecCmd("podman", "start", ctrName)
		if startErr == nil {
			hostPort, derr := discoverServerPort(opts, ctrName)
			if derr != nil {
				return 0, derr
			}
			fmt.Fprintf(opts.Stderr, "Sandbox server port: %d\n", hostPort)
			return hostPort, nil
		}
		if !opts.IsPortBindError(startErr) {
			return 0, fmt.Errorf("failed to start workspace: %s",
				strings.TrimSpace(string(out)))
		}
		// The recorded port is taken; drop the stopped container
		// and rebuild on a fresh port. The volume keeps the state.
		// Read the container's image reference before the removal:
		// after `podman rm` the record is gone and only the
		// (possibly moved) tag remains.
		rebuildImage = containerImageRef(opts, ctrName)
		_, _ = opts.ExecCmd("podman", "rm", "-f", ctrName)
	}
	// Rebuild: the container is missing, or was removed above
	// after a bind-race loss.
	if rebuildImage != "" {
		// The recorded reference is exactly what the sandbox was
		// created from (a digest for auto-selected images, the
		// explicit reference otherwise), so it is used as-is for
		// this rebuild only and is not re-pinned. Clearing the
		// auto-selected marker prevents a later pin from mangling
		// the @digest form.
		opts.Image = rebuildImage
		opts.imageAutoSelected = false
	} else if err := pinAutoSelectedImage(&opts); err != nil {
		// Without a record the rebuild must still be created from
		// the digest-pinned tag (SBX-FR-051); a resolution failure
		// aborts before anything is created.
		return 0, err
	}
	platform := DetectPlatform(opts)
	return startContainerWithPortRetry(opts, ctrName, func(port int) []string {
		return buildPersistentRunArgs(opts, platform, ctrName, volName, port)
	})
}

// containerImageRef reads the image reference a container was
// created from — `podman inspect --format {{.ImageName}}` — so a
// rebuild can recreate the exact image the sandbox ran (D7: the
// container's own image reference is the record). The read must
// happen while the container still exists.
//
// It returns "" when the read fails or the value does not pass
// validateImageRef (podman diagnostics, or a stub's JSON object).
// Callers treat "" as "no record" and fall back to digest-pinning
// the auto-selected tag, which keeps SBX-FR-051 intact: a rebuild
// is never created from a bare auto-selected tag.
func containerImageRef(opts Options, ctrName string) string {
	out, err := opts.ExecCmd("podman", "inspect", "--format", "{{.ImageName}}", ctrName)
	if err != nil {
		return ""
	}
	ref := strings.TrimSpace(string(out))
	if validateImageRef(ref) != nil {
		return ""
	}
	return ref
}

// Stop stops a running persistent workspace. The container
// is stopped but the named volume is preserved.
func (b *PodmanBackend) Stop(opts Options) error {
	opts.defaults()

	ctrName := containerNameForProject(opts.ProjectDir)

	// Check if container exists.
	if _, err := opts.ExecCmd("podman", "inspect", ctrName); err != nil {
		fmt.Fprintf(opts.Stdout, "No sandbox to stop.\n")
		return nil
	}

	// Stop the container (preserve volume).
	_, _ = opts.ExecCmd("podman", "stop", ctrName)

	fmt.Fprintf(opts.Stdout, "Sandbox stopped (state preserved).\n")
	return nil
}

// Destroy permanently deletes the workspace, container,
// and named volume. Idempotent.
func (b *PodmanBackend) Destroy(opts Options) error {
	opts.defaults()

	ctrName := containerNameForProject(opts.ProjectDir)
	volName := volumeNameForProject(opts.ProjectDir)

	// Stop and remove container (ignore errors if not exists).
	_, _ = opts.ExecCmd("podman", "stop", ctrName)
	_, _ = opts.ExecCmd("podman", "rm", "-f", ctrName)

	// Remove named volume.
	_, _ = opts.ExecCmd("podman", "volume", "rm", volName)

	fmt.Fprintf(opts.Stdout, "Sandbox destroyed.\n")
	return nil
}

// Status returns the current state of the persistent
// workspace. Returns a zero-value WorkspaceStatus if no
// workspace exists.
func (b *PodmanBackend) Status(opts Options) (WorkspaceStatus, error) {
	opts.defaults()

	ctrName := containerNameForProject(opts.ProjectDir)
	volName := volumeNameForProject(opts.ProjectDir)

	// Check if volume exists.
	if _, err := opts.ExecCmd("podman", "volume", "inspect", volName); err != nil {
		return WorkspaceStatus{}, nil
	}

	ws := WorkspaceStatus{
		Exists:     true,
		Backend:    BackendPodman,
		Name:       ctrName,
		Persistent: true,
		Mode:       opts.Mode,
		ProjectDir: opts.ProjectDir,
		ServerURL:  fmt.Sprintf("http://localhost:%d", DefaultServerPort),
	}

	// Try to get container details.
	out, err := opts.ExecCmd("podman", "inspect", ctrName)
	if err == nil {
		var inspectData []podmanInspect
		if err := json.Unmarshal(out, &inspectData); err == nil && len(inspectData) > 0 {
			info := inspectData[0]
			ws.Running = info.State.Running
			ws.Image = info.ImageName
			ws.StartedAt = info.State.StartedAt
			shortID := info.ID
			if len(shortID) > 12 {
				shortID = shortID[:12]
			}
			ws.ID = shortID
			ws.ExitCode = -1
			if !info.State.Running {
				ws.ExitCode = info.State.ExitCode
			}
		}
	}

	// SBX-FR-049: a running workspace publishes whatever host port
	// Create/Start resolved; report that URL instead of assuming the
	// default. Discovery fails closed — a wrong URL is worse than an
	// error. A stopped workspace keeps the default URL (starting it
	// re-resolves).
	if ws.Running {
		hostPort, err := discoverServerPort(opts, ctrName)
		if err != nil {
			return WorkspaceStatus{}, err
		}
		ws.ServerURL = fmt.Sprintf("http://localhost:%d", hostPort)
	}

	// Populate demo endpoints from config and DemoPorts.
	cfg, _ := LoadConfig(opts)
	allPorts := mergeDemoPorts(opts.DemoPorts, cfg.DemoPorts)
	for _, port := range allPorts {
		ws.DemoEndpoints = append(ws.DemoEndpoints, DemoEndpoint{
			Name:     fmt.Sprintf("port-%d", port),
			Port:     port,
			URL:      fmt.Sprintf("http://localhost:%d", port),
			Protocol: "http",
		})
	}

	return ws, nil
}

// Attach connects the TUI to the running workspace's OpenCode
// server through the host's opencode client. The invocation is
// per-major (SBX-FR-048): `opencode attach <url>` on v1, the
// global `opencode --server <url>` on v2 — v2 removed the
// `attach` subcommand (verified against v1.19.0 and
// @opencode/cli@2.7.0).
func (b *PodmanBackend) Attach(opts Options) error {
	opts.defaults()

	if _, err := opts.LookPath("opencode"); err != nil {
		return fmt.Errorf(
			"opencode not found. Install: brew install anomalyco/tap/opencode")
	}

	// SBX-FR-049: the workspace's container publishes whatever host
	// port Create or Start resolved. Ask Podman which port carries
	// the server and record it so the guard's health-endpoint major
	// source below and the attach URL use it. Discovery fails
	// closed — attaching to a stale default port is worse than an
	// error (an empty mapping usually means the workspace is
	// stopped; `uf sandbox start` re-resolves).
	ctrName := containerNameForProject(opts.ProjectDir)
	hostPort, err := discoverServerPort(opts, ctrName)
	if err != nil {
		return err
	}
	opts.ServerPort = hostPort

	// Pre-attach version mismatch guard (SBX-FR-047, design.md D3):
	// attach is refused unless the host and container opencode majors
	// are both readable and equal — ensureVersionMatch fails closed on
	// a mismatch or an unobtainable major on either side. The guard
	// reads the running container's own image (ctrName) as its
	// primary source, which is what makes the resume path honest:
	// the auto-selected tag matches the CURRENT host by
	// construction, so reading it instead of the container's image
	// would rubber-stamp a workspace created under a different
	// major and attach a mismatched client to it. Callers that
	// resolved opts.Image through DefaultConfig (Create/Start)
	// exercise the image-label source as a fallback; the top-level
	// Attach dispatcher passes unresolved Options, so the container
	// image carries the guard there. The matched major it returns
	// selects the per-major attach argv below (SBX-FR-048).
	hostMajor, err := ensureVersionMatch(opts, ctrName)
	if err != nil {
		return err
	}

	serverURL := fmt.Sprintf("http://localhost:%d", serverPort(opts))
	// SBX-FR-048: per-major attach argv — v1 `attach <url>`,
	// v2 global `--server <url>`.
	return opts.ExecInteractive("opencode", buildAttachArgs(hostMajor, serverURL)...)
}

// buildPersistentRunArgs assembles the podman run argument
// list for a persistent workspace with a named volume. hostPort
// is the resolved host port the sandbox server publishes on
// (SBX-FR-049); the container side stays DefaultServerPort, which
// the image entrypoint serves on.
func buildPersistentRunArgs(opts Options, platform PlatformConfig, ctrName, volName string, hostPort int) []string {
	args := []string{
		"run", "-d",
		"--name", ctrName,
		"--hostname", ctrName,
		"-p", fmt.Sprintf("%d:%d", hostPort, DefaultServerPort),
	}

	// Named volume mount (replaces bind mount).
	volMount := fmt.Sprintf("%s:/workspace", volName)
	args = append(args, "-v", volMount)

	// Demo port mappings.
	cfg, _ := LoadConfig(opts)
	allPorts := mergeDemoPorts(opts.DemoPorts, cfg.DemoPorts)
	for _, port := range allPorts {
		args = append(args, "-p", fmt.Sprintf("%d:%d", port, port))
	}

	// Devcontainer forwardPorts: read from
	// .devcontainer/devcontainer.json and publish any ports
	// not already covered by the server publish, demo ports,
	// or the chosen host port (mirrors buildRunArgs).
	excludedPorts := map[int]bool{DefaultServerPort: true, hostPort: true}
	for _, port := range allPorts {
		excludedPorts[port] = true
	}
	for _, pm := range parseDevcontainerPorts(opts, excludedPorts) {
		args = append(args, "-p", fmt.Sprintf("%d:%d", pm.host, pm.container))
	}

	// Environment variables (gateway-aware per D3).
	args = append(args, forwardedEnvVars(opts, opts.GatewayActive)...)

	// Gateway env vars for persistent workspaces. The
	// container reaches the host gateway via
	// host.containers.internal (same as ephemeral mode).
	if opts.GatewayActive {
		args = append(args, gatewayEnvVars(opts.GatewayPort)...)
	}

	// Resource limits.
	args = append(args, "--memory", opts.Memory)
	args = append(args, "--cpus", opts.CPUs)

	// UID/GID mapping (before image argument).
	args = append(args, uidMappingArgs(opts)...)

	// Working directory: podman cp copies the project
	// directory (not its contents) into /workspace/,
	// creating /workspace/<basename>/. Set --workdir and
	// WORKSPACE so the entrypoint's cd "$WORKSPACE" lands
	// in the project directory (D1, mirrors PR #123 fix
	// for the ephemeral path in buildRunArgs).
	projectSubdir := fmt.Sprintf("/workspace/%s",
		filepath.Base(opts.ProjectDir))
	args = append(args, "--workdir", projectSubdir)
	args = append(args, "-e",
		fmt.Sprintf("WORKSPACE=%s", projectSubdir))

	// Image name (last argument).
	args = append(args, opts.Image)

	return args
}

// mergeDemoPorts combines CLI flag ports and config file
// ports, deduplicating.
func mergeDemoPorts(flagPorts, configPorts []int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, p := range flagPorts {
		if !seen[p] {
			seen[p] = true
			result = append(result, p)
		}
	}
	for _, p := range configPorts {
		if !seen[p] {
			seen[p] = true
			result = append(result, p)
		}
	}
	return result
}
