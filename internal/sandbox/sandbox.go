package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Options configures sandbox operations. All external
// dependencies are injected as function fields for
// testability per Constitution Principle IV.
type Options struct {
	// ProjectDir is the project directory to mount into
	// the container. Defaults to current working directory.
	ProjectDir string

	// Mode is the mount mode: "isolated" (read-only with
	// overlay) or "direct" (read-write). Default: "isolated".
	Mode string

	// Detach skips auto-attach after container start.
	// When true, prints the server URL and exits.
	Detach bool

	// Yes skips confirmation prompts (for extract).
	Yes bool

	// NoParent disables parent directory mounting. When
	// false (default), the project's parent directory is
	// mounted at /workspace so sibling repos are
	// accessible via relative paths (e.g., ../dewey).
	// When true, only the project directory is mounted
	// (pre-Spec 034 behavior).
	NoParent bool

	// Image is the container image to use. Empty auto-selects
	// from the host opencode major (:v1 for major 1, :v2 for
	// major 2, SBX-FR-045); when opencode is missing the
	// fallback is DefaultImage (:latest). Precedence for an
	// explicit value: --image flag, UF_SANDBOX_IMAGE env, the
	// sandbox.image config key. Auto-selected images are
	// digest-pinned before any container is created
	// (SBX-FR-051).
	Image string

	// imageAutoSelected marks an image chosen by DefaultConfig's
	// host-major auto-selection (SBX-FR-045) rather than supplied
	// by the user. Auto-selected images are digest-pinned before
	// any container is created (SBX-FR-051): the selected tag is
	// pulled and the local image's content digest is read, so a
	// tag that later moves on the registry cannot change what the
	// sandbox uses. Explicit images never carry the flag and are
	// used as given.
	imageAutoSelected bool

	// Memory is the container memory limit (e.g., "8g").
	Memory string

	// CPUs is the container CPU limit (e.g., "4").
	CPUs string

	// Stdout is the writer for user-facing output.
	Stdout io.Writer

	// Stderr is the writer for progress/status messages.
	Stderr io.Writer

	// Stdin is the reader for user input (confirmation prompts).
	Stdin io.Reader

	// LookPath finds a binary in PATH.
	LookPath func(string) (string, error)

	// ExecCmd runs a command and returns combined output.
	ExecCmd func(name string, args ...string) ([]byte, error)

	// ExecInteractive runs a command with stdin/stdout/stderr
	// connected to the terminal. Used for the interactive
	// opencode client attach — `opencode attach <url>` on v1,
	// the global `opencode --server <url>` on v2 (SBX-FR-048)
	// — which requires interactive I/O.
	ExecInteractive func(name string, args ...string) error

	// Getenv reads an environment variable.
	Getenv func(string) string

	// ReadFile reads a file's contents.
	ReadFile func(string) ([]byte, error)

	// HTTPGet performs an HTTP GET request and returns the
	// status code. Used for health check polling.
	HTTPGet func(url string) (int, error)

	// HealthCheckTimeout is the maximum time to wait for
	// the OpenCode server health check. Default:
	// HealthTimeout (60s). Injected for testability so
	// tests can use short timeouts without mutating
	// package-level state.
	HealthCheckTimeout time.Duration

	// --- New fields for Spec 029 ---

	// IDE selects which IDE DevPod opens after workspace
	// provisioning. Supported values: none, vscode,
	// openvscode, fleet, jupyternotebook, cursor.
	// Default: none. Only applies to DevPod backend.
	IDE string

	// BackendName selects the backend: "auto" or "podman".
	// Default: "auto" (auto-detect).
	BackendName string

	// WorkspaceName overrides the auto-generated workspace
	// name. Default: "uf-sandbox-<project-name>".
	WorkspaceName string

	// DemoPorts lists additional ports to expose for demos
	// (Podman only). Merged with config file ports.
	DemoPorts []int

	// ConfigPath is the path to .uf/sandbox.yaml.
	// Default: "<ProjectDir>/.uf/sandbox.yaml".
	ConfigPath string

	// HTTPDo performs an HTTP request and returns the
	// response. Defaults to http.DefaultClient.Do.
	HTTPDo func(req *http.Request) (*http.Response, error)

	// GatewayPort is the port the LLM gateway is listening
	// on. Set by dispatch functions (Create, Start) after
	// autoStartGateway() returns. Zero when no gateway.
	GatewayPort int

	// GatewayActive is true when the LLM gateway proxy is
	// running and should be used for credential isolation.
	// Set by dispatch functions after autoStartGateway().
	GatewayActive bool

	// ServerPort is the host port the sandbox's OpenCode
	// server is published on (SBX-FR-049). Start sets it after
	// the ephemeral free-port scan resolves a usable port, and
	// the persistent Podman backend records its scanned or
	// discovered port; waitForHealth, the health-endpoint
	// major source, and the URL report sites then use it
	// instead of DefaultServerPort. Zero means
	// DefaultServerPort — the DevPod backend never sets it
	// because DevPod owns the host-side publish (task 4.3).
	ServerPort int

	// PortProbe reports whether a host port is free. Defaults
	// to probePort, the bounded dial-based SBX-FR-049
	// predicate. Inject a func for tests to pin the scan
	// deterministically.
	PortProbe func(port int) bool

	// IsPortBindError reports whether a failed `podman run`
	// error is a host-port bind race (SBX-FR-049). Defaults to
	// defaultIsPortBindError, which classifies by process exit
	// code — never stderr parsing. The Start retry loop
	// consults it. Inject a func for tests.
	IsPortBindError func(err error) bool

	// UIDMap enables explicit UID/GID mapping via
	// --uidmap/--gidmap flags instead of --userns=keep-id.
	// Use on macOS when the Podman machine's virtiofs does
	// not support keep-id UID mapping.
	UIDMap bool

	// Platform overrides the auto-detected PlatformConfig.
	// When non-nil, Start() uses this instead of calling
	// DetectPlatform(). Allows tests to inject macOS
	// platform properties on Linux CI.
	Platform *PlatformConfig

	// imageValidationError carries an explicit-image validation
	// failure from DefaultConfig, which cannot return an error, to
	// the first error-capable checkpoint (Create, Start, and the
	// backend entry points), which returns it before any container
	// launches. Unexported: only DefaultConfig records it, via
	// recordImageError (SBX-FR-046).
	imageValidationError error
}

// ContainerStatus represents the current state of the
// sandbox container, parsed from `podman inspect` output.
type ContainerStatus struct {
	// Running is true when the container is active.
	Running bool

	// Name is the container name (always "uf-sandbox").
	Name string

	// ID is the container ID (short form).
	ID string

	// Image is the container image used.
	Image string

	// Mode is the mount mode ("isolated" or "direct").
	// Determined by inspecting the volume mount flags.
	Mode string

	// ProjectDir is the mounted project directory.
	ProjectDir string

	// ServerURL is the OpenCode server URL.
	ServerURL string

	// StartedAt is the container start time.
	StartedAt string

	// ExitCode is set when the container has stopped.
	// -1 when the container is running.
	ExitCode int
}

// PatchSummary describes changes available for extraction
// from the sandbox container.
type PatchSummary struct {
	// CommitCount is the number of commits since the
	// mount point (origin/HEAD).
	CommitCount int

	// FilesChanged is the number of files modified.
	FilesChanged int

	// Insertions is the total lines added.
	Insertions int

	// Deletions is the total lines removed.
	Deletions int

	// Patch is the raw patch content (format-patch output).
	Patch string

	// StatOutput is the human-readable diffstat.
	StatOutput string
}

// defaults fills zero-value fields with production implementations.
func (o *Options) defaults() {
	if o.ProjectDir == "" {
		o.ProjectDir, _ = os.Getwd()
	}
	if o.Mode == "" {
		o.Mode = ModeIsolated
	}
	if o.Stdout == nil {
		o.Stdout = os.Stdout
	}
	if o.Stderr == nil {
		o.Stderr = os.Stderr
	}
	if o.Stdin == nil {
		o.Stdin = os.Stdin
	}
	if o.LookPath == nil {
		o.LookPath = exec.LookPath
	}
	if o.ExecCmd == nil {
		o.ExecCmd = defaultExecCmd
	}
	if o.ExecInteractive == nil {
		o.ExecInteractive = defaultExecInteractive
	}
	if o.Getenv == nil {
		o.Getenv = os.Getenv
	}
	if o.ReadFile == nil {
		o.ReadFile = os.ReadFile
	}
	if o.HTTPGet == nil {
		o.HTTPGet = defaultHTTPGet
	}
	if o.HealthCheckTimeout == 0 {
		o.HealthCheckTimeout = HealthTimeout
	}
	if o.HTTPDo == nil {
		o.HTTPDo = http.DefaultClient.Do
	}
	o.defaultPortSeams()
}

// defaultPortSeams fills the SBX-FR-049 port-resolution seams:
// the bounded dial-based free-port predicate and the exit-code
// bind-race classifier. A separate helper keeps defaults() at
// its main-branch shape — the CRAP gate holds changed
// pre-existing functions to the repo thresholds, and accreting
// seam defaults inline would push it over.
func (o *Options) defaultPortSeams() {
	if o.PortProbe == nil {
		o.PortProbe = probePort
	}
	if o.IsPortBindError == nil {
		o.IsPortBindError = defaultIsPortBindError
	}
}

// defaultExecCmd is the production implementation of ExecCmd.
func defaultExecCmd(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

// defaultExecInteractive runs a command with stdin/stdout/stderr
// connected to the terminal for interactive TUI commands.
func defaultExecInteractive(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// defaultHTTPGet performs an HTTP GET and returns the status code.
func defaultHTTPGet(url string) (int, error) {
	resp, err := http.Get(url) //nolint:gosec // URL is constructed internally, not user-supplied
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode, nil
}

// Podman exits 125 when a command cannot be executed — image
// setup failures, invalid flags, name conflicts — the class
// netavark/gvproxy host-port bind failures fall into on Linux
// rootless setups. SBX-FR-049 detects bind failures from the
// exit code, never by parsing stderr, so this coarse class is
// the production classifier input.
const podmanSetupErrorExitCode = 125

// Podman exits 126 when a helper command fails — the pasta
// port forwarder reports a lost host-port bind as exit code 1
// surfaced as 126 (verified on podman 5.8.11, rootless, pasta:
// "Error: pasta failed with exit code 1: Listen failed for
// HOST TCP port */4096: Address already in use").
const podmanPortHelperErrorExitCode = 126

// defaultIsPortBindError is the production IsPortBindError
// implementation: it reports whether a `podman run` failure is
// in the host-port-bind class by consulting the process exit
// code — the signal SBX-FR-049 requires, never stderr text.
// Exit codes cannot isolate a port failure from other setup
// failures, so it accepts the whole setup-failure class
// ({125, 126}); over-classification is safe because retries
// are bounded by the SBX-FR-049 scan range and every failure
// path surfaces podman's output in the returned error.
func defaultIsPortBindError(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	code := exitErr.ExitCode()
	return code == podmanSetupErrorExitCode ||
		code == podmanPortHelperErrorExitCode
}

// GatewayDefaultPort is the default port for the LLM gateway.
// Matches gateway.DefaultPort — duplicated here to avoid a
// circular import between sandbox and gateway packages.
const GatewayDefaultPort = 53147

// gatewayHealthCheck checks if a gateway is already running
// on the given port by probing its health endpoint. Returns
// true if the health endpoint responds with HTTP 200.
//
// The probed /health route is the uf LLM gateway's own — a
// different server from the OpenCode sandbox server — so it is
// major-independent and out of scope of the opencode major
// matching (SBX-FR-048): the path never varies with the
// container's opencode major.
func gatewayHealthCheck(httpGet func(string) (int, error), port int) bool {
	url := fmt.Sprintf("http://localhost:%d/health", port)
	code, err := httpGet(url)
	return err == nil && code == http.StatusOK
}

// autoStartGateway detects a cloud provider from environment
// variables and starts the gateway if one is found. Returns
// the port the gateway is listening on, whether the gateway
// is active, and any error.
//
// Detection priority (same as gateway.DetectProvider):
//  1. CLAUDE_CODE_USE_VERTEX=1 + ANTHROPIC_VERTEX_PROJECT_ID → Vertex
//  2. CLAUDE_CODE_USE_BEDROCK=1 → Bedrock
//  3. ANTHROPIC_API_KEY → Anthropic
//  4. None → no gateway (direct API key usage)
//
// If a gateway is already running (health check passes),
// it is reused without starting a new one (FR-010).
func autoStartGateway(opts Options) (int, bool, error) {
	port := GatewayDefaultPort

	// Detect provider from env vars.
	hasVertex := opts.Getenv("CLAUDE_CODE_USE_VERTEX") == "1" &&
		opts.Getenv("ANTHROPIC_VERTEX_PROJECT_ID") != ""
	hasBedrock := opts.Getenv("CLAUDE_CODE_USE_BEDROCK") == "1"
	hasAnthropic := opts.Getenv("ANTHROPIC_API_KEY") != ""

	if !hasVertex && !hasBedrock && !hasAnthropic {
		// No provider detected — direct API key usage.
		return 0, false, nil
	}

	// Check if a gateway is already running.
	if gatewayHealthCheck(opts.HTTPGet, port) {
		return port, true, nil
	}

	// Start the gateway in detached mode.
	_, err := opts.ExecCmd("uf", "gateway", "--detach",
		"--port", fmt.Sprintf("%d", port))
	if err != nil {
		return 0, false, fmt.Errorf("failed to start gateway: %w", err)
	}

	// Wait for the gateway health endpoint with exponential
	// backoff (same pattern as waitForHealth).
	deadline := time.Now().Add(10 * time.Second)
	interval := 200 * time.Millisecond
	maxInterval := 2 * time.Second

	for time.Now().Before(deadline) {
		if gatewayHealthCheck(opts.HTTPGet, port) {
			return port, true, nil
		}
		time.Sleep(interval)
		if interval < maxInterval {
			interval *= 2
			if interval > maxInterval {
				interval = maxInterval
			}
		}
	}

	return 0, false, fmt.Errorf(
		"gateway started but health check timed out on port %d", port)
}

// isContainerRunning checks if a container named uf-sandbox
// exists and is in the running state.
func isContainerRunning(opts Options) (bool, error) {
	out, err := opts.ExecCmd("podman", "inspect",
		"--format", "{{.State.Running}}", ContainerName)
	if err != nil {
		// Container does not exist — not an error, just not running.
		return false, nil
	}
	return strings.TrimSpace(string(out)) == "true", nil
}

// isContainerExists checks if a container named uf-sandbox
// exists (running or stopped).
func isContainerExists(opts Options) bool {
	_, err := opts.ExecCmd("podman", "inspect", ContainerName)
	return err == nil
}

// serverPort returns the host port the sandbox OpenCode server
// is reachable on. Start records the port it published through
// the SBX-FR-049 free-port scan, and the persistent Podman
// backend records its scanned or discovered port; the DevPod
// backend never records one — DevPod owns the host-side
// forwarding — so DevPod report sites resolve to
// DefaultServerPort.
func serverPort(opts Options) int {
	if opts.ServerPort != 0 {
		return opts.ServerPort
	}
	return DefaultServerPort
}

// waitForHealth polls the OpenCode server health endpoint
// with exponential backoff until it responds or the timeout
// expires. Initial interval: 500ms, doubling to 5s max.
// Total timeout per FR-005: 60 seconds.
//
// The probe is pinned by SBX-FR-048 (design.md D4): GET
// http://localhost:<port>/health, treating any 2xx status as
// healthy. Audited against the real v1.19.0 and v2.7.0
// binaries: both majors answer /health with 2xx HTML (the
// web-UI page — the probe checks the status only), so the path
// is identical under both majors and no per-major endpoint
// parameterization exists (the spec's "if v2 changed the path"
// conditional is settled false). The port is the server's
// published port (serverPort(opts)): Start records the port it
// won through the SBX-FR-049 free-port scan, the persistent
// Podman backend records its scanned or discovered port, and
// the DevPod backend leaves it at DefaultServerPort (DevPod
// owns the host-side forwarding).
func waitForHealth(opts Options, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	interval := 500 * time.Millisecond
	maxInterval := 5 * time.Second
	url := fmt.Sprintf("http://localhost:%d/health", serverPort(opts))

	for time.Now().Before(deadline) {
		code, err := opts.HTTPGet(url)
		if err == nil && code >= 200 && code <= 299 {
			return nil
		}
		time.Sleep(interval)
		if interval < maxInterval {
			interval *= 2
			if interval > maxInterval {
				interval = maxInterval
			}
		}
	}
	return fmt.Errorf(
		"health check timed out after %s. Check container logs: podman logs %s",
		timeout, ContainerName)
}

// opencodeMajorLabel is the authoritative sandbox image label naming
// the container's opencode major (set by
// unbound-force/containerfile#37). It carries a bare major digit
// string (e.g. "2"). SBX-FR-047: it wins over every other label.
const opencodeMajorLabel = "io.unbound-force.opencode-major"

// opencodeVersionLabel is the fallback sandbox image label,
// consulted only when opencodeMajorLabel yields no valid major. It
// carries a full version (e.g. "2.7.0"); the major is the component
// before the first dot. No other label key is read (SBX-FR-047).
const opencodeVersionLabel = "org.opencontainers.image.version"

// getServerMajor obtains the sandbox container's opencode major
// version for the pre-attach mismatch guard (SBX-FR-047, design.md
// D3). containerName names the podman container the caller is
// about to attach to — ContainerName on the ephemeral paths,
// containerNameForProject(opts.ProjectDir) on the persistent
// podman paths, and "" on the DevPod paths, which have no
// podman-inspectable container. Sources are tried in order and
// the first that yields a valid major wins:
//
//  1. The running container's image: `podman inspect --format
//     {{.ImageName}}` resolves the image the container actually
//     runs — which may be digest-pinned — and its labels are read
//     through the same ladder as source 2. This is the most
//     authoritative label source: standalone `uf sandbox attach`
//     never resolves an image reference into Options, and the
//     persistent resume path auto-selects a tag for the CURRENT
//     host, which is not necessarily the image the existing
//     container runs. Only the container's own image reflects
//     what the client will attach to. Verified live: the real
//     v1/v2 images carry no authoritative opencodeMajorLabel, but
//     their opencodeVersionLabel fallback ("1.19.6", "2.6.6")
//     yields the major.
//  2. The configured image's labels, read without the container
//     running via `podman image inspect --format` on opts.Image.
//     opencodeMajorLabel is authoritative; opencodeVersionLabel
//     is the fallback, and no other label key is read.
//  3. The health-endpoint response body at
//     http://localhost:<serverPort>/health through the
//     opts.HTTPDo seam. The version is the top-level `version`
//     string of the JSON body, accepted only in the exact
//     <major>.<minor>.<patch> form (ASCII digits joined by single
//     dots); the major is the component before the first dot.
//
// Each source read is bounded by opencodeVersionTimeout (3 s) and a
// 4096-byte cap (opencodeOutputCap, matching SBX-FR-045), and every
// extracted value is validated for shape and charset before it is
// used or logged: only a non-empty ASCII digit string is accepted,
// mirroring ParseOpencodeMajor strictness. Raw unvalidated bytes are
// never logged or interpolated into the returned error. A non-JSON
// health body — the real v1/v2 binaries answer /health with an HTML
// web-UI page — fails JSON parsing and yields nothing, so in practice
// the container's image label carries the guard; DevPod workspaces
// fall through to the health endpoint.
//
// When no source yields a valid major it fails closed with an
// error naming the sources that were tried and how to proceed
// (pass --image explicitly or update the image) — a silently skipped
// guard would resurface the obscure attach failure this change
// exists to eliminate.
func getServerMajor(opts Options, containerName string) (int, error) {
	if major, ok := serverMajorFromContainerImage(opts, containerName); ok {
		return major, nil
	}
	if major, ok := serverMajorFromImageLabels(opts); ok {
		return major, nil
	}
	if major, ok := serverMajorFromHealthEndpoint(opts); ok {
		return major, nil
	}
	return 0, fmt.Errorf("unable to determine container opencode major: " +
		"tried the running container's image, the image label, and the health endpoint, " +
		"none yielded a valid major; pass --image explicitly or update the image")
}

// serverMajorFromContainerImage derives the server major from the
// image the named running container actually runs (SBX-FR-047).
// The image reference is resolved with
// `podman inspect --format {{.ImageName}}` and run through the same
// label ladder as serverMajorFromImageLabels (via
// serverMajorFromImageRef), so opencodeMajorLabel stays
// authoritative and opencodeVersionLabel the only fallback. It
// yields nothing — and the caller falls through to the next
// source — when containerName is empty (the DevPod paths), the
// container does not exist (the pre-start guard case), the inspect
// fails, times out, or is oversized, or the resolved reference is
// not a single whitespace-free token, or no label yields a valid
// major. The reference never reaches an error or any output: it is
// only fed back into label reads.
func serverMajorFromContainerImage(opts Options, containerName string) (int, bool) {
	if containerName == "" {
		return 0, false
	}
	execCmd := opts.ExecCmd
	if execCmd == nil {
		execCmd = defaultExecCmd
	}
	out, err := runExecWithTimeout(execCmd, opencodeVersionTimeout, "podman inspect",
		"podman", "inspect", "--format", "{{.ImageName}}", containerName)
	if err != nil {
		return 0, false
	}
	if len(out) > opencodeOutputCap {
		return 0, false
	}
	image := strings.TrimSpace(string(out))
	if image == "" || strings.ContainsAny(image, " \t\n") {
		// An image reference is a single whitespace-free token
		// (podman renders "<no value>" or an error for an
		// unreadable field instead of a reference).
		return 0, false
	}
	return serverMajorFromImageRef(execCmd, image)
}

// serverMajorFromImageRef runs the SBX-FR-047 label ladder against
// an image reference: opencodeMajorLabel first (authoritative), then
// opencodeVersionLabel (the fallback; the major is the component
// before the first dot, the whole value when it has no dot). No
// other label key is read. Reads are bounded by
// opencodeVersionTimeout and the opencodeOutputCap byte cap, and
// every value is validated through parseServerMajor before it is
// used. It returns false when the reference is empty or no label
// yields a valid major — absent or invalid labels, podman failure,
// timeout, or oversized output. Both label-source callers
// (serverMajorFromContainerImage and serverMajorFromImageLabels)
// share this ladder so the authoritative/fallback order cannot
// drift between them.
func serverMajorFromImageRef(execCmd func(name string, args ...string) ([]byte, error), image string) (int, bool) {
	if image == "" {
		return 0, false
	}
	// Authoritative label: bare major digit string (e.g. "2").
	if major, ok := parseServerMajor(readImageLabel(execCmd, image, opencodeMajorLabel)); ok {
		return major, true
	}

	// Fallback label: full version (e.g. "2.7.0"); the major is the
	// component before the first dot (the whole value when it has
	// no dot).
	fallback := readImageLabel(execCmd, image, opencodeVersionLabel)
	if idx := strings.IndexByte(fallback, '.'); idx >= 0 {
		fallback = fallback[:idx]
	}
	if major, ok := parseServerMajor(fallback); ok {
		return major, true
	}
	return 0, false
}

// serverMajorFromImageLabels reads the configured image's
// opencode-major labels through the opts.ExecCmd seam and returns
// the server major when a label yields one. The ladder —
// opencodeMajorLabel authoritative, opencodeVersionLabel the only
// fallback — lives in serverMajorFromImageRef, shared with the
// container-image source so the order cannot drift. Reads are
// bounded by opencodeVersionTimeout and the opencodeOutputCap byte
// cap. It returns false when no label yields a valid major —
// absent or invalid label, podman failure (including the DevPod
// case where the image is not in the host's podman store),
// timeout, or oversized output — and the caller then falls
// through to the health endpoint.
func serverMajorFromImageLabels(opts Options) (int, bool) {
	execCmd := opts.ExecCmd
	if execCmd == nil {
		execCmd = defaultExecCmd
	}
	return serverMajorFromImageRef(execCmd, opts.Image)
}

// readImageLabel extracts one label value from the sandbox image via
// `podman inspect --format` and returns it trimmed (podman renders
// the template with a trailing newline). The template indexes
// exactly one label key, so no other label key is read
// (SBX-FR-047), and every argument is passed as a discrete
// exec.Command argv element — never through a shell. It returns ""
// when the read fails in any way: podman error (the image is not in
// the host's podman store — the DevPod case), timeout, or output
// exceeding the opencodeOutputCap byte cap. The returned value is
// raw and unvalidated: callers MUST pass it through parseServerMajor
// before using it, and MUST NOT log or interpolate it.
func readImageLabel(execCmd func(name string, args ...string) ([]byte, error), image, key string) string {
	format := fmt.Sprintf(`{{ index .Labels %q }}`, key)
	out, err := runExecWithTimeout(execCmd, opencodeVersionTimeout, "podman inspect",
		"podman", "inspect", "--format", format, image)
	if err != nil {
		return ""
	}
	if len(out) > opencodeOutputCap {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// serverMajorFromHealthEndpoint reads the OpenCode server's
// health-endpoint response body through the opts.HTTPDo seam and
// returns the server major when the body carries a valid version.
// The request is bounded by opencodeVersionTimeout via its context
// and the body read by the opencodeOutputCap byte cap. The version
// is the top-level `version` string of the JSON body, accepted only
// in the exact <major>.<minor>.<patch> form (ASCII digits joined by
// single dots, no surrounding whitespace); the major is the
// component before the first dot. It returns false whenever the
// source yields no valid major — connection failure, non-2xx status,
// oversized body, non-JSON body (the real v1/v2 binaries answer
// /health with an HTML web-UI page), a missing or malformed
// `version` field, or a shape outside <major>.<minor>.<patch> — the
// fail-closed path the spec requires: the source yields nothing
// rather than guessing.
func serverMajorFromHealthEndpoint(opts Options) (int, bool) {
	httpDo := opts.HTTPDo
	if httpDo == nil {
		httpDo = http.DefaultClient.Do
	}

	// Bound the request the same way the label read is bounded in
	// time. http.DefaultClient has no timeout of its own, so the
	// deadline travels on the request context.
	ctx, cancel := context.WithTimeout(context.Background(), opencodeVersionTimeout)
	defer cancel()

	url := fmt.Sprintf("http://localhost:%d/health", serverPort(opts))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, false
	}
	resp, err := httpDo(req)
	if err != nil {
		return 0, false
	}
	// A nil Body would panic in the deferred Close below, so the
	// guard runs before the defer is registered.
	if resp.Body == nil {
		return 0, false
	}
	defer func() { _ = resp.Body.Close() }()

	// Only a successful health response is a version source.
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return 0, false
	}

	// Read at most cap+1 bytes so an oversized body is rejected as
	// unobtainable rather than silently truncated mid-JSON.
	body, err := io.ReadAll(io.LimitReader(resp.Body, opencodeOutputCap+1))
	if err != nil {
		return 0, false
	}
	if len(body) > opencodeOutputCap {
		return 0, false
	}

	var payload struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		// Non-JSON body (e.g. the HTML web-UI page the real
		// binaries serve) — the source yields nothing.
		return 0, false
	}

	// Exact <major>.<minor>.<patch> shape: three components, each a
	// non-empty ASCII digit string. No trimming — a version string
	// with surrounding whitespace is not in the exact form.
	parts := strings.Split(payload.Version, ".")
	if len(parts) != 3 {
		return 0, false
	}
	for _, part := range parts {
		if !isDigitString(part) {
			return 0, false
		}
	}
	if major, ok := parseServerMajor(parts[0]); ok {
		return major, true
	}
	return 0, false
}

// parseServerMajor converts a candidate server-major value to an
// int. Only a non-empty ASCII digit string is accepted (no sign,
// whitespace, or other characters — the same strictness as the host
// parse, ParseOpencodeMajor); any other shape, including values
// that overflow int, is rejected as unobtainable (SBX-FR-047).
// Only values that pass this validation may be used or logged.
func parseServerMajor(s string) (int, bool) {
	if !isDigitString(s) {
		return 0, false
	}
	major, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return major, true
}

// isDigitString reports whether s is a non-empty ASCII digit string
// — the only charset accepted for a server major (SBX-FR-047). The
// byte scan rejects everything else: multi-byte runes, whitespace,
// sign characters, NUL, and shell metacharacters.
func isDigitString(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// checkVersionMatch verifies that the host's opencode major
// matches the sandbox container's (SBX-FR-047, design.md D3). It
// returns nil when the majors match; otherwise it returns an
// error naming both majors and how to resolve the mismatch. The
// suggested image follows the HOST major — the operator should
// run a container matching their host opencode — so host major 1
// suggests DefaultImageV1 and host major 2 suggests
// DefaultImageV2. A host major with no mapped tag (e.g. 3) never
// names a nonexistent image; the error directs the operator to
// install a matching opencode instead. Pure function: no I/O and
// no globals. Both inputs arrive pre-validated
// (ParseOpencodeMajor on the host side, getServerMajor on the
// container side), so only validated digit-derived ints are
// interpolated.
func checkVersionMatch(hostMajor, serverMajor int) error {
	if hostMajor == serverMajor {
		return nil
	}

	image, mapped := ImageForHostMajor(hostMajor)
	if !mapped {
		return fmt.Errorf("host opencode v%d != container v%d — "+
			"host major %d has no mapped sandbox image; "+
			"install a matching opencode",
			hostMajor, serverMajor, hostMajor)
	}
	return fmt.Errorf("host opencode v%d != container v%d — "+
		"use --image %s or install matching opencode",
		hostMajor, serverMajor, image)
}

// ImageForHostMajor maps a host opencode major to the sandbox image
// the operator should run: the container must match the host
// opencode, so the suggestion follows the host major
// (SBX-FR-047). It mirrors the resolveSandboxImage mapping
// (major 1 to DefaultImageV1, major 2 to DefaultImageV2) and
// returns false for any other major so the mismatch error never
// suggests a nonexistent image tag.
//
// Exported for internal/doctor's sandbox-version check
// (SBX-FR-050): doctor reports the mapping this function owns,
// so the reported tag can never drift from the image the
// sandbox would actually select.
func ImageForHostMajor(major int) (string, bool) {
	switch major {
	case 1:
		return DefaultImageV1, true
	case 2:
		return DefaultImageV2, true
	default:
		return "", false
	}
}

// ensureVersionMatch runs the pre-attach opencode major mismatch
// guard (SBX-FR-047, design.md D3): host and container opencode MUST
// share a major version, or the v2 client/server API break resurfaces
// as the opaque attach failure this change exists to eliminate. It
// reads the host major (getHostMajor) and the container major
// (getServerMajor, against the container the caller is about to
// attach to — see its doc for the containerName contract), then
// refuses to proceed on a mismatch or an unobtainable major on
// either side — each error surfaces to the caller unchanged (fail
// closed, never silently skipped). On success it returns the matched
// major (host and container are equal there) so every attach
// construction site selects the correct CLI form without re-reading
// `opencode --version` (SBX-FR-048): buildAttachArgs maps it to
// `opencode attach <url>` on v1 and the global
// `opencode --server <url>` on v2. Every attach invocation calls it
// immediately before ExecInteractive: the ephemeral Start and Attach
// paths and both persistent backends' Attach methods share this one
// helper so the guard cannot drift between sites (DRY).
func ensureVersionMatch(opts Options, containerName string) (int, error) {
	hostMajor, err := getHostMajor(opts)
	if err != nil {
		return 0, err
	}
	serverMajor, err := getServerMajor(opts, containerName)
	if err != nil {
		return 0, err
	}
	if err := checkVersionMatch(hostMajor, serverMajor); err != nil {
		return 0, err
	}
	return hostMajor, nil
}

// buildAttachArgs constructs the opencode client arguments that
// attach to the sandbox server for the given host major
// (SBX-FR-048, design.md D4). The two verified majors differ:
// v1 attaches with `opencode attach <url>`, while v2 removed the
// `attach` subcommand entirely (running it prints the root help)
// and documents the global `--server <url>` flag — "Connect to a
// server URL instead of the background service" — as its
// replacement. Verified against the real binaries: v1.19.0
// (`attach` with a required url positional, default
// http://localhost:4096) and npm-installed @opencode/cli@2.7.0
// (`--server <url>`; the sibling `--standalone` and `--auto`
// globals are not needed for attaching to an external server).
// Any major the audit did not verify keeps the pinned v1 form,
// preserving the pre-v2 behavior. Callers pass the major that
// ensureVersionMatch returned, so host and container majors are
// equal here by construction.
func buildAttachArgs(hostMajor int, serverURL string) []string {
	if hostMajor == 2 {
		return []string{"--server", serverURL}
	}
	return []string{"attach", serverURL}
}

// attachAfterStart runs the pre-attach version mismatch guard and
// attaches the TUI to the freshly started sandbox (SBX-FR-047,
// SBX-FR-048, design.md D3/D4). Split out of Start — which
// orchestrates the whole start sequence — so the attach phase
// stays independently testable and Start's complexity stays
// under the CRAP gate's made-worse limit (.gaze.yaml
// new_function_threshold: 15; Start sat at CRAP 36.8 on main).
// The invocation is per-major — v1 runs `opencode attach <url>`,
// v2 the global `opencode --server <url>` (v2 removed the
// `attach` subcommand; verified against v1.19.0 and
// @opencode/cli@2.7.0).
func attachAfterStart(opts Options, serverURL string) error {
	// Pre-attach version mismatch guard (SBX-FR-047, design.md D3).
	// Start resolved opts.Image from the host major in DefaultConfig,
	// so the guard usually passes trivially; it still fails closed
	// when an explicit --image override carries the wrong major, or
	// when either major is unobtainable. Like the opencode-presence
	// check in Start, it runs only when attach will run — detach
	// mode never starts the client, and a later
	// `uf sandbox attach` runs its own guard. The matched major it
	// returns selects the attach argv below (SBX-FR-048). The guard
	// reads the just-started ephemeral container's own image
	// (ContainerName), so it verifies what actually runs, not what
	// resolution intended.
	hostMajor, err := ensureVersionMatch(opts, ContainerName)
	if err != nil {
		return err
	}

	// FR-006: Attach TUI.
	attachArgs := buildAttachArgs(hostMajor, serverURL)
	fmt.Fprintf(opts.Stderr, "Attaching to sandbox...\n")
	if err := opts.ExecInteractive("opencode", attachArgs...); err != nil {
		return fmt.Errorf(
			"failed to attach: %v. Connect manually: opencode %s", err, strings.Join(attachArgs, " "))
	}
	return nil
}

// Create provisions a persistent sandbox workspace using the
// selected backend. Resolves the backend from flags, env, config,
// or auto-detection, then delegates to backend.Create().
// Attach/detach is handled by each backend's Create method
// internally (via attachOrDetach) — the dispatcher does not
// call Attach separately to avoid double-attach on exit.
func Create(opts Options) error {
	opts.defaults()
	opts = DefaultConfig(opts)

	// Surface a deferred explicit-image validation failure before
	// any side effects (SBX-FR-046). DefaultConfig returns only
	// Options, so it records the failure on Options for this
	// checkpoint.
	if err := opts.imageValidationError; err != nil {
		return err
	}

	// Auto-start gateway for cloud provider credential
	// isolation (D3: gateway wiring in dispatch functions).
	// Called before ResolveBackend so all backends inherit
	// gateway integration automatically.
	gwPort, gwActive, gwErr := autoStartGateway(opts)
	if gwErr != nil {
		fmt.Fprintf(opts.Stderr,
			"Gateway start failed (%v) — cloud provider LLM access unavailable\n", gwErr)
	}
	if gwActive {
		fmt.Fprintf(opts.Stderr,
			"Gateway active on port %d — credentials proxied\n", gwPort)
	}
	opts.GatewayPort = gwPort
	opts.GatewayActive = gwActive

	backend, err := ResolveBackend(opts)
	if err != nil {
		return err
	}

	return backend.Create(opts)
}

// Destroy permanently deletes the sandbox workspace and all
// associated state. For persistent workspaces, resolves the
// backend and delegates to backend.Destroy(). For ephemeral
// mode (no persistent workspace), performs Podman cleanup
// directly. Idempotent.
func Destroy(opts Options) error {
	opts.defaults()

	// Persistent workspace: delegate to backend.Destroy()
	// which handles DevPod and persistent Podman workspaces.
	if isPersistentWorkspace(opts) {
		backend, err := ResolveBackend(opts)
		if err != nil {
			return err
		}
		return backend.Destroy(opts)
	}

	// --- Ephemeral mode ---
	// Stop and remove the ephemeral container if it exists.
	// No named volume to destroy in ephemeral mode.
	if isContainerExists(opts) {
		_, _ = opts.ExecCmd("podman", "stop", ContainerName)
		_, _ = opts.ExecCmd("podman", "rm", "-f", ContainerName)
		fmt.Fprintf(opts.Stdout, "Sandbox destroyed.\n")
		return nil
	}

	fmt.Fprintf(opts.Stdout, "No sandbox to destroy.\n")
	return nil
}

// isPersistentWorkspace checks if a persistent workspace
// exists for the current project by looking for a Podman
// named volume or a DevPod workspace (D5a).
func isPersistentWorkspace(opts Options) bool {
	// Check Podman named volume first.
	volName := volumeNameForProject(opts.ProjectDir)
	if _, err := opts.ExecCmd("podman", "volume", "inspect", volName); err == nil {
		return true
	}

	// Check for DevPod workspace (guarded by LookPath).
	return isDevPodWorkspace(opts)
}

// startContainerWithPortRetry resolves a free host port, runs a
// container publishing the sandbox server on it, and retries with
// the next free port when the bind is lost to a race between probe
// and container start (SBX-FR-049, design.md D5). It returns the
// host port the container publishes.
//
// Three paths share it: the ephemeral Start (a fixed-name
// container via buildRunArgs), the persistent Podman Create, and
// the persistent Start's rebuild after a lost bind race (per-project
// container names via buildPersistentRunArgs). buildArgs assembles
// the `podman run` invocation for the given host port; ctrName
// names the container whose name a failed run holds.
//
// The probe scan is bounded to [DefaultServerPort, PortScanEnd]
// (4096–4110). Exhaustion — up front or after bind races
// consume the range — fails with an error naming the last port
// tried and carrying podman's own output, so the operator can
// distinguish a busy range from a genuine start failure. Bind
// failures are detected from the run's exit code via
// opts.IsPortBindError, never by parsing stderr (SBX-FR-049).
//
// A failed `podman run` still leaves a container in the
// Created state holding the name (verified on podman 5.8.11),
// so each retry removes it before re-running. The remove is
// deliberately best-effort: if it fails, the next run reports
// the conflict in its own output.
//
// Non-bind failures return immediately with podman's output so
// genuine start failures keep their original diagnosis.
func startContainerWithPortRetry(opts Options, ctrName string, buildArgs func(hostPort int) []string) (int, error) {
	hostPort, err := findFreePort(DefaultServerPort, opts.PortProbe)
	if err != nil {
		return 0, fmt.Errorf("resolve sandbox server port: %w", err)
	}
	fmt.Fprintf(opts.Stderr, "Sandbox server port: %d\n", hostPort)
	for {
		out, runErr := opts.ExecCmd("podman", buildArgs(hostPort)...)
		if runErr == nil {
			return hostPort, nil
		}
		if !opts.IsPortBindError(runErr) {
			return 0, fmt.Errorf("failed to start container: %s", strings.TrimSpace(string(out)))
		}
		// The failed run left a Created-state container holding
		// the name; without this remove, every retry would fail
		// with a name conflict instead of re-attempting the
		// bind on the next port.
		_, _ = opts.ExecCmd("podman", "rm", "-f", ctrName)
		if hostPort == PortScanEnd {
			return 0, fmt.Errorf(
				"no usable host port in range %d–%d (last port tried %d, podman: %s)",
				DefaultServerPort, PortScanEnd, hostPort,
				strings.TrimSpace(string(out)))
		}
		next, nextErr := findFreePort(hostPort+1, opts.PortProbe)
		if nextErr != nil {
			return 0, fmt.Errorf(
				"no usable host port in range %d–%d (last port tried %d, podman: %s): %w",
				DefaultServerPort, PortScanEnd, hostPort,
				strings.TrimSpace(string(out)), nextErr)
		}
		hostPort = next
		fmt.Fprintf(opts.Stderr, "Sandbox server port: %d\n", hostPort)
	}
}

// pinAutoSelectedImage rewrites an auto-selected image (chosen by
// DefaultConfig from the host's opencode major, SBX-FR-045) into
// its digest-pinned reference (SBX-FR-051): the tag is pulled and
// the local image's content digest is read, producing
// "<repository>@sha256:<digest>". Explicitly configured images
// pass through untouched — an explicitly configured image MUST be
// used as given — including invalid ones, whose recorded
// validation error the caller surfaces before this runs.
//
// On success opts.Image is the digest reference; on failure the
// error names the tag and the caller must abort before creating
// anything (no volume, no container).
func pinAutoSelectedImage(opts *Options) error {
	if !opts.imageAutoSelected {
		return nil
	}
	digestRef, err := resolveImageDigest(*opts, opts.Image)
	if err != nil {
		return err
	}
	opts.Image = digestRef
	return nil
}

// prepareStartImage readies the image reference the ephemeral
// Start path creates from:
//
//   - Auto-selected images are pinned to their digest
//     (SBX-FR-051): the tag is pulled unconditionally — replacing
//     the old pull-if-missing, because a cached tag may be stale —
//     and the container is created from
//     "<repository>@sha256:<digest>", never from the tag.
//   - Explicitly configured images keep the FR-003 behavior: pull
//     only when `podman image exists` reports the image missing
//     from the local store.
func prepareStartImage(opts *Options) error {
	if opts.imageAutoSelected {
		return pinAutoSelectedImage(opts)
	}
	if _, err := opts.ExecCmd("podman", "image", "exists", opts.Image); err != nil {
		fmt.Fprintf(opts.Stderr, "Pulling image %s...\n", opts.Image)
		if out, pullErr := opts.ExecCmd("podman", "pull", opts.Image); pullErr != nil {
			return fmt.Errorf("failed to pull image %s: %s", opts.Image, string(out))
		}
	}
	return nil
}

// Start launches a sandbox container with the project directory
// mounted. Checks prerequisites (Podman, OpenCode), detects
// platform, pulls the image if needed, starts the container,
// waits for the health check, and attaches the TUI (unless
// Detach is true).
//
// For persistent workspaces (created via `uf sandbox create`),
// Start resumes the existing workspace. For ephemeral mode
// (no prior create), Start uses the Spec 028 behavior.
func Start(opts Options) error {
	opts.defaults()
	opts = DefaultConfig(opts)

	// Deferred explicit-image validation failure (SBX-FR-046) —
	// see DefaultConfig. Fires before the persistent-workspace
	// probes and any container launch.
	if err := opts.imageValidationError; err != nil {
		return err
	}

	// Persistent workspace detection: if a named volume
	// or DevPod workspace exists for this project,
	// delegate to the backend's Start method to resume
	// the persistent workspace.
	if isPersistentWorkspace(opts) {
		// Auto-start gateway for persistent workspaces
		// (D3: gateway wiring in dispatch functions).
		gwPort, gwActive, gwErr := autoStartGateway(opts)
		if gwErr != nil {
			fmt.Fprintf(opts.Stderr,
				"Gateway start failed (%v) — cloud provider LLM access unavailable\n", gwErr)
		}
		if gwActive {
			fmt.Fprintf(opts.Stderr,
				"Gateway active on port %d — credentials proxied\n", gwPort)
		}
		opts.GatewayPort = gwPort
		opts.GatewayActive = gwActive

		backend, err := ResolveBackend(opts)
		if err != nil {
			return err
		}
		return backend.Start(opts)
	}

	// --- Ephemeral mode (Spec 028 backward compatibility) ---

	// FR-001: Verify podman is in PATH.
	if _, err := opts.LookPath("podman"); err != nil {
		return fmt.Errorf(
			"podman not found. Install: brew install podman or https://podman.io")
	}

	// Podman version check: --userns=keep-id:uid=N,gid=N
	// requires Podman >= 4.3.
	major, minor, verErr := parsePodmanVersion(opts)
	if verErr != nil {
		return fmt.Errorf("podman version check: %w", verErr)
	}
	if major < 4 || (major == 4 && minor < 3) {
		return fmt.Errorf(
			"podman >= 4.3 required for --userns=keep-id:uid=N,gid=N (current: %d.%d)",
			major, minor)
	}

	// Rootless check: --uidmap is only safe under rootless
	// Podman. Rootful Podman uses different UID semantics.
	if opts.UIDMap && !isRootlessPodman(opts) {
		return fmt.Errorf(
			"--uidmap is only safe under rootless Podman")
	}

	// Verify opencode is in PATH when attach is needed.
	if !opts.Detach {
		if _, err := opts.LookPath("opencode"); err != nil {
			return fmt.Errorf(
				"opencode not found. Install: brew install anomalyco/tap/opencode")
		}
	}

	// FR-016: Check for already-running container.
	running, err := isContainerRunning(opts)
	if err != nil {
		return fmt.Errorf("check container: %w", err)
	}
	if running {
		return fmt.Errorf(
			"sandbox already running, use `uf sandbox attach` or `uf sandbox stop` first")
	}

	// Clean up dead (stopped) container before starting a new one.
	if isContainerExists(opts) {
		fmt.Fprintf(opts.Stderr, "Removing stopped sandbox container...\n")
		_, _ = opts.ExecCmd("podman", "rm", ContainerName)
	}

	// SBX-FR-051: pin auto-selected images to their digest (and
	// FR-003: pull explicit images when not cached) before the
	// container is created, so everything after — label reads,
	// podman run, the attach guard — sees one stable reference.
	if err := prepareStartImage(&opts); err != nil {
		return err
	}

	// Ollama warning: when OLLAMA_HOST is empty and Ollama is
	// not detected, print a warning but continue.
	if opts.Getenv("OLLAMA_HOST") == "" {
		if _, err := opts.LookPath("ollama"); err != nil {
			fmt.Fprintf(opts.Stderr,
				"Warning: Ollama not detected. AI features requiring local models may not work.\n")
		}
	}

	// Auto-start gateway for cloud provider credential
	// isolation (FR-010, FR-012). The gateway runs on the
	// host and proxies LLM requests so the container does
	// not need credential files or API keys.
	gatewayPort, gatewayActive, gwErr := autoStartGateway(opts)
	if gwErr != nil {
		// Gateway start failed — cloud provider LLM access
		// will be unavailable inside the container.
		fmt.Fprintf(opts.Stderr,
			"Gateway start failed (%v) — cloud provider LLM access unavailable\n", gwErr)
	}
	if gatewayActive {
		fmt.Fprintf(opts.Stderr,
			"Gateway active on port %d — credentials proxied\n", gatewayPort)
	}

	// Detect platform for volume flags. Use injected
	// Platform when provided (for test overrides), otherwise
	// detect from the host environment.
	var platform PlatformConfig
	if opts.Platform != nil {
		platform = *opts.Platform
	} else {
		platform = DetectPlatform(opts)
	}

	// macOS UID mapping guard: if the Podman machine does
	// not support keep-id and the user has not opted into
	// explicit --uidmap, return an actionable error.
	if platform.OS == "darwin" && !platform.UIDMapSupported && !opts.UIDMap {
		return fmt.Errorf(
			"podman machine UID mapping not supported.\n\n" +
				"Your Podman machine's virtiofs does not support --userns=keep-id UID mapping.\n" +
				"Fix the Podman machine (recommended):\n" +
				"  podman machine stop\n" +
				"  podman machine rm\n" +
				"  podman machine init --rootful=false\n" +
				"  podman machine start\n\n" +
				"Or use the --uidmap flag as a workaround:\n" +
				"  uf sandbox start --uidmap")
	}

	// SBX-FR-049: resolve a free host port, run the container
	// publishing the server on it, and retry past bind races.
	// The resolved port is recorded on opts so the health check
	// and the health-endpoint major source below probe the
	// published port rather than the default.
	hostPort, err := startContainerWithPortRetry(opts, ContainerName, func(port int) []string {
		return buildRunArgs(opts, platform, gatewayActive, gatewayPort, port)
	})
	if err != nil {
		return err
	}
	opts.ServerPort = hostPort

	fmt.Fprintf(opts.Stderr, "Waiting for OpenCode server...\n")

	// FR-005: Wait for health check.
	if err := waitForHealth(opts, opts.HealthCheckTimeout); err != nil {
		return err
	}

	serverURL := fmt.Sprintf("http://localhost:%d", hostPort)

	// FR-007: Detach mode — print URL and return.
	if opts.Detach {
		fmt.Fprintf(opts.Stdout, "Sandbox started (detached).\nServer: %s\n", serverURL)
		return nil
	}

	// FR-006: Attach TUI — the pre-attach mismatch guard and the
	// per-major invocation live in attachAfterStart (SBX-FR-047,
	// SBX-FR-048).
	return attachAfterStart(opts, serverURL)
}

// Stop stops and removes the sandbox container.
// Returns nil if no container is running (idempotent).
//
// For persistent workspaces, stops the container but
// preserves the named volume. For ephemeral mode,
// stops and removes the container (Spec 028 behavior).
func Stop(opts Options) error {
	opts.defaults()

	// Persistent workspace: delegate to backend.Stop()
	// which preserves the named volume.
	if isPersistentWorkspace(opts) {
		backend, err := ResolveBackend(opts)
		if err != nil {
			return err
		}
		return backend.Stop(opts)
	}

	// --- Ephemeral mode (Spec 028 backward compatibility) ---

	// Check if container exists at all.
	if !isContainerExists(opts) {
		fmt.Fprintf(opts.Stdout, "No sandbox to stop.\n")
		return nil
	}

	// Stop the container (ignore error if already stopped).
	_, _ = opts.ExecCmd("podman", "stop", ContainerName)

	// Remove the container.
	if out, err := opts.ExecCmd("podman", "rm", ContainerName); err != nil {
		return fmt.Errorf("failed to remove container: %s", strings.TrimSpace(string(out)))
	}

	fmt.Fprintf(opts.Stdout, "Sandbox stopped.\n")
	return nil
}

// Attach connects the TUI to the running sandbox's OpenCode
// server through the host's opencode client. The invocation is
// per-major (SBX-FR-048): `opencode attach <url>` on v1, the
// global `opencode --server <url>` on v2 — v2 removed the
// `attach` subcommand (verified against v1.19.0 and
// @opencode/cli@2.7.0).
//
// For persistent workspaces (Podman named volume or DevPod),
// delegates to the backend's Attach method. For ephemeral
// mode, checks the ephemeral container directly, then runs the
// pre-attach version mismatch guard (SBX-FR-047): attach is
// refused unless the host and container opencode majors are
// both readable and equal (fail closed on a mismatch or an
// unobtainable major on either side).
func Attach(opts Options) error {
	opts.defaults()

	// Verify opencode is in PATH.
	if _, err := opts.LookPath("opencode"); err != nil {
		return fmt.Errorf(
			"opencode not found. Install: brew install anomalyco/tap/opencode")
	}

	// Persistent workspace: delegate to backend.Attach()
	// which handles DevPod and persistent Podman workspaces.
	if isPersistentWorkspace(opts) {
		backend, err := ResolveBackend(opts)
		if err != nil {
			return err
		}
		return backend.Attach(opts)
	}

	// --- Ephemeral mode ---

	// Verify container is running.
	running, err := isContainerRunning(opts)
	if err != nil {
		return fmt.Errorf("check container: %w", err)
	}
	if !running {
		return fmt.Errorf("no sandbox running, run `uf sandbox start`")
	}

	// SBX-FR-049: the running container may publish a non-default
	// host port — a previous start resolved one when 4096 was busy.
	// Ask Podman which port carries the server and record it so the
	// guard's health-endpoint major source below and the attach URL
	// use it. Discovery fails closed: attaching to a stale default
	// port is worse than an error.
	hostPort, err := discoverServerPort(opts, ContainerName)
	if err != nil {
		return err
	}
	opts.ServerPort = hostPort

	// Pre-attach version mismatch guard (SBX-FR-047, design.md D3):
	// attach is refused unless the host and container opencode majors
	// are both readable and equal — ensureVersionMatch fails closed on
	// a mismatch or an unobtainable major on either side. The
	// ephemeral Attach path never resolves opts.Image (no
	// DefaultConfig; `uf sandbox attach` takes no --image flag), so
	// the guard reads the running container's own image
	// (ContainerName) as its primary source — verified live against
	// the real :v1/:v2 images, whose version labels yield the major
	// while their HTML /health answers never do.
	hostMajor, err := ensureVersionMatch(opts, ContainerName)
	if err != nil {
		return err
	}

	serverURL := fmt.Sprintf("http://localhost:%d", serverPort(opts))
	// SBX-FR-048: per-major attach argv — v1 `attach <url>`,
	// v2 global `--server <url>`.
	return opts.ExecInteractive("opencode", buildAttachArgs(hostMajor, serverURL)...)
}

// Extract generates a patch from the container's git history,
// presents it for review, and applies it to the host repo on
// confirmation.
//
// For persistent workspaces with git push access, suggests
// using `git pull` instead of extract.
func Extract(opts Options) error {
	opts.defaults()

	// Direct mode: changes are already on the host filesystem.
	if opts.Mode == ModeDirect {
		fmt.Fprintf(opts.Stdout,
			"Sandbox is in direct mode — changes are already on the host filesystem.\n")
		return nil
	}

	// For persistent workspaces (Podman or DevPod), changes
	// are on the host filesystem or accessible via git push.
	if isPersistentWorkspace(opts) {
		fmt.Fprintf(opts.Stdout,
			"This is a persistent workspace — changes are on the host filesystem or use git push.\n")
		return nil
	}

	// Verify container is running.
	running, err := isContainerRunning(opts)
	if err != nil {
		return fmt.Errorf("check container: %w", err)
	}
	if !running {
		return fmt.Errorf("no sandbox running")
	}

	// Count commits since mount point.
	logOut, err := opts.ExecCmd("podman", "exec", ContainerName,
		"git", "-C", "/workspace", "log", "--oneline", "origin/HEAD..HEAD")
	if err != nil || strings.TrimSpace(string(logOut)) == "" {
		fmt.Fprintf(opts.Stdout, "No changes to extract.\n")
		return nil
	}

	commitLines := strings.Split(strings.TrimSpace(string(logOut)), "\n")
	commitCount := len(commitLines)

	// Generate patch.
	patchOut, err := opts.ExecCmd("podman", "exec", ContainerName,
		"git", "-C", "/workspace", "format-patch", "origin/HEAD..HEAD", "--stdout")
	if err != nil {
		return fmt.Errorf("failed to generate patch: %v", err)
	}
	patch := string(patchOut)

	// Display patch summary.
	fmt.Fprintf(opts.Stdout, "\nPatch Summary:\n")
	fmt.Fprintf(opts.Stdout, "  Commits: %d\n", commitCount)
	for _, line := range commitLines {
		fmt.Fprintf(opts.Stdout, "    %s\n", line)
	}
	fmt.Fprintf(opts.Stdout, "\n")

	// Confirmation prompt.
	if !opts.Yes {
		fmt.Fprintf(opts.Stdout, "Apply this patch to the host repository? [y/N] ")
		var response string
		if _, err := fmt.Fscanln(opts.Stdin, &response); err != nil || !isYes(response) {
			fmt.Fprintf(opts.Stdout, "Patch not applied.\n")
			return nil
		}
	}

	// Write patch to temp file and apply via git am.
	tmpFile, err := os.CreateTemp("", "uf-sandbox-*.patch")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	defer func() { _ = os.Remove(tmpFile.Name()) }()

	if _, err := tmpFile.WriteString(patch); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("write patch: %w", err)
	}
	_ = tmpFile.Close()

	if out, err := opts.ExecCmd("git", "am", tmpFile.Name()); err != nil {
		return fmt.Errorf(
			"patch conflict: %s\nrun `git am --abort` to undo",
			strings.TrimSpace(string(out)))
	}

	fmt.Fprintf(opts.Stdout, "Patch applied successfully (%d commits).\n", commitCount)
	return nil
}

// WorkspaceStatusCheck returns the workspace status for
// persistent workspaces. Returns a zero-value WorkspaceStatus
// if no persistent workspace exists.
func WorkspaceStatusCheck(opts Options) (WorkspaceStatus, error) {
	opts.defaults()

	if !isPersistentWorkspace(opts) {
		return WorkspaceStatus{}, nil
	}

	backend, err := ResolveBackend(opts)
	if err != nil {
		return WorkspaceStatus{}, err
	}

	return backend.Status(opts)
}

// Status returns the current state of the sandbox container.
// Returns a zero-value ContainerStatus with Running=false if
// no container exists.
func Status(opts Options) (ContainerStatus, error) {
	opts.defaults()

	out, err := opts.ExecCmd("podman", "inspect", ContainerName)
	if err != nil {
		// Container does not exist.
		return ContainerStatus{}, nil
	}

	// podman inspect returns a JSON array.
	var inspectData []podmanInspect
	if err := json.Unmarshal(out, &inspectData); err != nil {
		return ContainerStatus{}, fmt.Errorf("parse inspect output: %w", err)
	}
	if len(inspectData) == 0 {
		return ContainerStatus{}, nil
	}

	info := inspectData[0]

	// Determine mode and project directory from volume mounts.
	mode := ModeIsolated
	projectDir := ""
	for _, m := range info.Mounts {
		if m.Destination == "/workspace" {
			projectDir = m.Source
			if m.RW {
				mode = ModeDirect
			}
			break
		}
	}

	exitCode := -1
	if !info.State.Running {
		exitCode = info.State.ExitCode
	}

	// Truncate container ID to short form (12 chars).
	shortID := info.ID
	if len(shortID) > 12 {
		shortID = shortID[:12]
	}

	// SBX-FR-049: a running container may publish a non-default
	// host port; report the URL Podman actually maps. A stopped
	// container keeps the default URL — starting it re-resolves.
	// Discovery fails closed: a wrong URL is worse than an error.
	serverURL := fmt.Sprintf("http://localhost:%d", DefaultServerPort)
	if info.State.Running {
		hostPort, err := discoverServerPort(opts, ContainerName)
		if err != nil {
			return ContainerStatus{}, err
		}
		serverURL = fmt.Sprintf("http://localhost:%d", hostPort)
	}

	return ContainerStatus{
		Running:    info.State.Running,
		Name:       info.Name,
		ID:         shortID,
		Image:      info.ImageName,
		Mode:       mode,
		ProjectDir: projectDir,
		ServerURL:  serverURL,
		StartedAt:  info.State.StartedAt,
		ExitCode:   exitCode,
	}, nil
}

// FormatStatus writes a human-readable status report to the writer.
func FormatStatus(w io.Writer, s ContainerStatus) {
	if !s.Running {
		fmt.Fprintf(w, "No sandbox running.\n")
		return
	}
	fmt.Fprintf(w, "Sandbox Status\n")
	fmt.Fprintf(w, "  Container:  %s (%s)\n", s.Name, s.ID)
	fmt.Fprintf(w, "  Image:      %s\n", s.Image)
	fmt.Fprintf(w, "  Mode:       %s\n", s.Mode)
	fmt.Fprintf(w, "  Project:    %s\n", s.ProjectDir)
	fmt.Fprintf(w, "  Server:     %s\n", s.ServerURL)
	if s.StartedAt != "" {
		fmt.Fprintf(w, "  Started:    %s\n", s.StartedAt)
	}
}

// InitDevcontainerOptions configures a devcontainer scaffolding
// operation. This is a separate options struct from Options
// because init is a project-setup concern (scaffolding) that is
// distinct from runtime sandbox operations.
type InitDevcontainerOptions struct {
	// ProjectDir is the project root where .devcontainer/
	// will be created.
	ProjectDir string

	// Image overrides the default container image in the
	// template. Empty auto-selects the tag from the host's
	// opencode major and pins it to its digest (SBX-FR-051).
	Image string

	// Stderr is the writer for image-resolution progress and
	// warnings. Defaults to os.Stderr.
	Stderr io.Writer

	// ExecCmd runs a command and returns its combined output.
	// Defaults to the production exec wrapper. The template
	// image's tag detection and digest read run through this
	// seam (SBX-FR-051), keeping init testable without network.
	ExecCmd func(string, ...string) ([]byte, error)

	// DemoPorts are additional ports to include in the
	// forwardPorts array (merged with the default 4096).
	DemoPorts []int

	// Force overwrites an existing devcontainer.json.
	Force bool

	// Stdout is the writer for user-facing output.
	Stdout io.Writer

	// TemplateContent provides the raw devcontainer.json
	// template bytes. Injected for testability — production
	// callers pass scaffold.DevcontainerContent().
	TemplateContent []byte

	// GOOS overrides runtime.GOOS for testability. When
	// empty, defaults to runtime.GOOS. On macOS ("darwin"),
	// runArgs uses --userns=keep-id:uid=1000,gid=1000 to
	// map the host user to the container's dev user (UID
	// 1000) through the Podman VM. On Linux, plain
	// --userns=keep-id avoids UID mapping conflicts on
	// container restart under rootless Podman.
	GOOS string
}

// InitDevcontainer creates .devcontainer/devcontainer.json from
// the embedded template. Substitutes image, demo ports, and
// OS-specific runArgs when overrides are provided. Idempotent:
// skips if the file exists unless Force is set.
//
// On macOS ("darwin"), runArgs is set to
// --userns=keep-id:uid=1000,gid=1000 to map the host user
// through the Podman VM to the container's dev user (UID 1000).
// On Linux, plain --userns=keep-id is used to avoid UID mapping
// conflicts on container restart under rootless Podman where
// subuid-mapped UIDs can fall outside the explicit range.
func InitDevcontainer(opts InitDevcontainerOptions) error {
	opts, err := initDevcontainerDefaults(opts)
	if err != nil {
		return err
	}

	outPath := filepath.Join(opts.ProjectDir,
		".devcontainer", "devcontainer.json")

	// Idempotency: skip if file exists unless --force.
	if _, err := os.Stat(outPath); err == nil && !opts.Force {
		fmt.Fprintf(opts.Stdout,
			".devcontainer/devcontainer.json already exists (use --force to overwrite)\n")
		return nil
	}

	// Parse the template JSON.
	var tmpl map[string]interface{}
	if err := json.Unmarshal(opts.TemplateContent, &tmpl); err != nil {
		return fmt.Errorf("parse devcontainer template: %w", err)
	}

	// Substitute image: an explicit image is used as given
	// (SBX-FR-051); an unset image is auto-selected from the
	// host's opencode major and pinned to its digest so the
	// written template never floats on a moving tag.
	image := opts.Image
	if image == "" {
		var err error
		image, err = initTemplateImage(opts)
		if err != nil {
			return err
		}
	}
	tmpl["image"] = image

	// Merge demo ports into forwardPorts.
	if len(opts.DemoPorts) > 0 {
		existing, _ := tmpl["forwardPorts"].([]interface{})
		for _, p := range opts.DemoPorts {
			existing = append(existing, p)
		}
		tmpl["forwardPorts"] = existing
	}

	// OS-specific runArgs: macOS needs explicit UID mapping
	// through the Podman VM; Linux uses plain keep-id.
	tmpl["runArgs"] = devcontainerRunArgs(opts.GOOS)

	// Marshal with 2-space indent for readability.
	// Use an encoder with SetEscapeHTML(false) to preserve
	// shell characters like > and & in postStartCommand.
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(tmpl); err != nil {
		return fmt.Errorf("marshal devcontainer.json: %w", err)
	}
	output := buf.Bytes()

	// Create .devcontainer/ directory.
	dir := filepath.Dir(outPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create .devcontainer/: %w", err)
	}

	// Write the file.
	if err := os.WriteFile(outPath, output, 0o644); err != nil {
		return fmt.Errorf("write devcontainer.json: %w", err)
	}

	action := "Created"
	if opts.Force {
		action = "Overwritten"
	}
	fmt.Fprintf(opts.Stdout, "%s .devcontainer/devcontainer.json (%s)\n", action, opts.GOOS)
	return nil
}

// initDevcontainerDefaults normalizes InitDevcontainerOptions: an
// empty ProjectDir resolves to the working directory, nil writers
// fall back to the process streams, and an empty GOOS falls back
// to the runtime's, so the template substitutions and the
// OS-specific runArgs always act on complete options.
func initDevcontainerDefaults(opts InitDevcontainerOptions) (InitDevcontainerOptions, error) {
	if opts.ProjectDir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return opts, fmt.Errorf("get working directory: %w", err)
		}
		opts.ProjectDir = cwd
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	if opts.GOOS == "" {
		opts.GOOS = runtime.GOOS
	}
	return opts, nil
}

// initTemplateImage resolves the devcontainer.json template image
// when the caller did not set one explicitly (SBX-FR-051). The tag
// is auto-selected from the host's opencode major exactly as
// DefaultConfig does for the runtime sandbox, then pinned to the
// local image's content digest after a pull, so the template
// references "<repository>@sha256:<digest>" instead of a tag that
// can move on the registry. A missing opencode binary falls back
// to DefaultImage (graceful degrade, Principle II); every other
// failure fails the init — a template that cannot be pinned must
// not be written with an unpinned tag. Resolution runs entirely
// through the caller's ExecCmd and Stderr seams, so tests inject
// fakes instead of reaching the network.
func initTemplateImage(opts InitDevcontainerOptions) (string, error) {
	sbOpts := Options{ExecCmd: opts.ExecCmd, Stderr: opts.Stderr}
	sbOpts.defaults()
	image, err := resolveSandboxImage(sbOpts)
	if err != nil {
		return "", fmt.Errorf("select devcontainer image: %w", err)
	}
	digestRef, err := resolveImageDigest(sbOpts, image)
	if err != nil {
		return "", fmt.Errorf("pin devcontainer image: %w", err)
	}
	return digestRef, nil
}

// devcontainerRunArgs returns the OS-appropriate runArgs for
// the devcontainer.json template. macOS requires explicit
// uid/gid mapping through the Podman VM; Linux uses plain
// keep-id to avoid subuid range conflicts on restart.
func devcontainerRunArgs(goos string) []interface{} {
	switch goos {
	case "darwin":
		return []interface{}{"--userns=keep-id:uid=1000,gid=1000"}
	default:
		return []interface{}{"--userns=keep-id"}
	}
}

// isYes returns true if the response is a yes confirmation.
func isYes(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	return s == "y" || s == "yes"
}

// podmanInspect is the subset of podman inspect JSON output
// that we parse. Only the fields we need are included.
type podmanInspect struct {
	ID        string `json:"Id"`
	Name      string `json:"Name"`
	ImageName string `json:"ImageName"`
	State     struct {
		Running   bool   `json:"Running"`
		StartedAt string `json:"StartedAt"`
		ExitCode  int    `json:"ExitCode"`
	} `json:"State"`
	Mounts []struct {
		Source      string `json:"Source"`
		Destination string `json:"Destination"`
		RW          bool   `json:"RW"`
	} `json:"Mounts"`
}
