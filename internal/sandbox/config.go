// Package sandbox implements containerized OpenCode session
// management via Podman. It provides Start, Stop, Attach,
// Extract, and Status operations for isolated development
// environments. All external dependencies are injected for
// testability per Constitution Principle IV.
package sandbox

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Container and resource defaults.
const (
	// ContainerName is the fixed name for the sandbox
	// container. Only one sandbox is supported at a time.
	ContainerName = "uf-sandbox"

	// DefaultImage is the default container image and the
	// fallback for the missing-binary path: resolveSandboxImage
	// returns it when `opencode --version` cannot run because
	// the binary is absent (SBX-FR-045 graceful degrade).
	DefaultImage = "quay.io/unbound-force/opencode-dev:latest"

	// DefaultImageV1 is the sandbox image for opencode major 1
	// (SBX-FR-045).
	DefaultImageV1 = "quay.io/unbound-force/opencode-dev:v1"

	// DefaultImageV2 is the sandbox image for opencode major 2
	// (SBX-FR-045).
	DefaultImageV2 = "quay.io/unbound-force/opencode-dev:v2"

	// DefaultMemory is the default memory limit.
	DefaultMemory = "8g"

	// DefaultCPUs is the default CPU limit.
	DefaultCPUs = "4"

	// DefaultServerPort is the OpenCode server port.
	DefaultServerPort = 4096

	// ModeIsolated mounts the project directory read-only.
	ModeIsolated = "isolated"

	// ModeDirect mounts the project directory read-write.
	ModeDirect = "direct"

	// DefaultIDE is the default IDE value for DevPod
	// workspaces. "none" means no IDE is opened.
	DefaultIDE = "none"

	// HealthTimeout is the maximum time to wait for the
	// OpenCode server health check (FR-005).
	HealthTimeout = 60 * time.Second
)

// forwardedAPIKeys lists environment variable names that are
// forwarded from the host to the container using Podman's
// -e VAR syntax (value read from host environment at runtime).
var forwardedAPIKeys = []string{
	"ANTHROPIC_API_KEY",
	"OPENAI_API_KEY",
	"GEMINI_API_KEY",
	"OPENROUTER_API_KEY",
	// Google Vertex AI (FR-020).
	"GOOGLE_CLOUD_PROJECT",
	"VERTEX_LOCATION",
	// Anthropic via Vertex (Claude models on GCP).
	"ANTHROPIC_VERTEX_PROJECT_ID",
	"CLAUDE_CODE_USE_VERTEX",
}

// gatewaySkippedKeys lists environment variable names that
// are NOT forwarded to the container when the gateway is
// active. The gateway handles authentication for these
// providers, so their credentials must not leak into the
// container (FR-011).
var gatewaySkippedKeys = map[string]bool{
	"ANTHROPIC_API_KEY":           true,
	"ANTHROPIC_VERTEX_PROJECT_ID": true,
	"CLAUDE_CODE_USE_VERTEX":      true,
	"GOOGLE_CLOUD_PROJECT":        true,
	"VERTEX_LOCATION":             true,
}

// gatewayEnvVars returns -e flag pairs for the gateway's
// container-internal URL and auth token. The container uses
// host.containers.internal to reach the host's gateway
// process (FR-011).
func gatewayEnvVars(port int) []string {
	return []string{
		"-e", fmt.Sprintf("ANTHROPIC_BASE_URL=http://host.containers.internal:%d", port),
		"-e", "ANTHROPIC_API_KEY=gateway",
	}
}

// maxImageRefLen is the maximum length of an explicitly configured
// image reference. Longer values are rejected before they reach the
// container runtime (SBX-FR-046).
const maxImageRefLen = 512

// Labels naming the source an explicit sandbox image value came
// from. SBX-FR-046 requires a rejected value to fail with an error
// naming the offending source, so validation errors carry one of
// these labels.
const (
	// ImageSourceFlag labels a value supplied via the --image flag.
	ImageSourceFlag = "--image flag"

	// ImageSourceEnv labels a value supplied via the UF_SANDBOX_IMAGE
	// environment variable.
	ImageSourceEnv = "UF_SANDBOX_IMAGE environment variable"

	// ImageSourceConfig labels a value supplied via the sandbox.image
	// key in .uf/config.yaml.
	ImageSourceConfig = "sandbox.image config key"
)

// imageSourcePreset labels a pre-set Options.Image value whose
// original source is no longer distinguishable inside the sandbox
// package: the command layer applies the --image flag and the
// sandbox.image config key to the same field before Start or Create
// runs, so the recorded error names both candidates.
const imageSourcePreset = ImageSourceFlag + " or " + ImageSourceConfig

// ValidateExplicitImage validates an explicitly configured sandbox
// image value and returns an error naming source when the value
// violates the conservative image-reference charset (SBX-FR-046).
// source MUST be one of ImageSourceFlag, ImageSourceEnv, or
// ImageSourceConfig so the error names the offending source. The
// command layer calls it where each source is still distinguishable;
// DefaultConfig calls it for the sources it resolves itself. It
// returns nil for any valid value.
func ValidateExplicitImage(image, source string) error {
	if err := validateImageRef(image); err != nil {
		return fmt.Errorf("invalid sandbox image from %s: %w", source, err)
	}
	return nil
}

// validateImageRef validates an explicitly configured image
// reference against the conservative subset of the OCI reference
// grammar required by SBX-FR-046:
//
//   - non-empty, and at most maxImageRefLen characters;
//   - only ASCII letters, digits, single dots, dashes, underscores,
//     and forward slashes, plus the one separator the reference
//     shape requires — any other byte (whitespace, control
//     characters, NUL, shell metacharacters, non-ASCII) is rejected;
//   - tag form registry/repo:tag (exactly one colon, no @) or
//     digest form registry/repo@algorithm:digest (exactly one @ and
//     exactly one colon after it), with non-empty name, tag,
//     algorithm, and digest parts.
//
// The auto-selected DefaultImage, DefaultImageV1, and DefaultImageV2
// constants bypass this check: they are tool-owned constants, not
// user input, so validation runs only where an explicit value enters
// the resolution path (SBX-FR-046).
func validateImageRef(ref string) error {
	if ref == "" {
		return fmt.Errorf("must not be empty")
	}
	if len(ref) > maxImageRefLen {
		return fmt.Errorf("exceeds the %d-character limit (%d characters): %q",
			maxImageRefLen, len(ref), truncateForError(ref, 64))
	}

	colons, ats, err := scanImageRefCharset(ref)
	if err != nil {
		return err
	}

	// Single dots: consecutive dots are path-traversal-shaped and
	// absent from every legitimate reference, so the conservative
	// charset rejects them.
	if strings.Contains(ref, "..") {
		return fmt.Errorf("contains consecutive dots (only single dots are allowed): %q", ref)
	}

	// Separator shape (SBX-FR-046): exactly one colon-separated tag
	// or one @-separated digest.
	if ats == 0 {
		return validateTagImageRef(ref, colons)
	}
	return validateDigestImageRef(ref, colons, ats)
}

// scanImageRefCharset scans every byte of an image reference
// against the conservative charset SBX-FR-046 allows — ASCII
// letters, digits, single dots, dashes, underscores, forward
// slashes, plus the ':' and '@' separator bytes — and counts the
// separators for the shape rules. Every other byte, including
// whitespace, control characters, NUL, and shell metacharacters,
// is rejected here.
func scanImageRefCharset(ref string) (colons, ats int, err error) {
	for i := 0; i < len(ref); i++ {
		c := ref[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '.' || c == '-' || c == '_' || c == '/':
		case c == ':':
			colons++
		case c == '@':
			ats++
		case c <= 0x20 || c == 0x7f:
			return 0, 0, fmt.Errorf("contains whitespace or control character %q", c)
		default:
			return 0, 0, fmt.Errorf("contains disallowed character %q", c)
		}
	}
	return colons, ats, nil
}

// validateTagImageRef enforces the tag-form shape (SBX-FR-046):
// exactly one colon separating a non-empty repository from a
// non-empty tag. The caller guarantees the reference contains no
// '@' and only charset-legal bytes.
func validateTagImageRef(ref string, colons int) error {
	if colons == 0 {
		return fmt.Errorf("missing :tag or @digest separator: %q", ref)
	}
	if colons > 1 {
		return fmt.Errorf("the reference shape allows exactly one colon-separated tag (found %d): %q",
			colons, ref)
	}
	tagIdx := strings.IndexByte(ref, ':')
	if tagIdx == 0 {
		return fmt.Errorf("empty repository name before the ':' separator: %q", ref)
	}
	if tagIdx == len(ref)-1 {
		return fmt.Errorf("empty tag after the ':' separator: %q", ref)
	}
	return nil
}

// validateDigestImageRef enforces the digest-form shape
// (SBX-FR-046): exactly one '@' separating a non-empty repository
// from an <algorithm>:<digest> pair with exactly one colon and
// non-empty parts. The caller guarantees only charset-legal
// bytes. A registry host with its own :port carries a second
// colon and is rejected — the conservative grammar the FR
// specifies.
func validateDigestImageRef(ref string, colons, ats int) error {
	if ats > 1 {
		return fmt.Errorf("the reference shape allows exactly one @-separated digest (found %d): %q",
			ats, ref)
	}
	atIdx := strings.IndexByte(ref, '@')
	colonIdx := strings.IndexByte(ref, ':')
	if colonIdx == -1 {
		return fmt.Errorf("invalid @digest: expected the <algorithm>:<digest> shape: %q", ref)
	}
	if colonIdx < atIdx {
		return fmt.Errorf("mixes :tag and @digest separators; use exactly one: %q", ref)
	}
	if colons > 1 {
		return fmt.Errorf("invalid @digest: expected a single <algorithm>:<digest> colon (found %d): %q",
			colons, ref)
	}
	if atIdx == 0 {
		return fmt.Errorf("empty repository name before the '@' separator: %q", ref)
	}
	if colonIdx == atIdx+1 {
		return fmt.Errorf("empty digest algorithm before the ':' in the digest: %q", ref)
	}
	if colonIdx == len(ref)-1 {
		return fmt.Errorf("empty digest after the ':' in the digest: %q", ref)
	}
	return nil
}

// recordImageError records an explicit-image validation failure on
// Options. DefaultConfig cannot return an error (its signature is
// Options in, Options out), so it defers failures here; the first
// error wins so re-running DefaultConfig on already-validated
// Options cannot replace a precise source name with a broader one.
// The recorded error is returned by Create, Start, and the backend
// entry points before any container launches (SBX-FR-046).
func (o *Options) recordImageError(err error) {
	if err != nil && o.imageValidationError == nil {
		o.imageValidationError = err
	}
}

// DefaultConfig resolves image, memory, and CPU settings from
// flag values → environment variables → host-major
// auto-selection → constant defaults (SBX-FR-045). Flag values
// (already set on opts) take highest precedence.
//
// Explicit image values are validated against the conservative
// OCI-reference charset (SBX-FR-046). DefaultConfig returns only
// Options, so a validation failure is recorded on the returned
// Options via recordImageError and surfaced by the first
// error-capable checkpoint — Create, Start, and the backend entry
// points — before any container launches. An invalid explicit value
// is never silently replaced: the user explicitly asked for that
// image, so falling back to a default here would mask the error and
// could launch a different image than requested (fail-closed per
// design.md, SBX-FR-046). The auto-selected DefaultImage,
// DefaultImageV1, and DefaultImageV2 constants bypass validation:
// they are tool-owned constants, not user input.
//
// Auto-selection also sets imageAutoSelected so the create paths
// can pin the chosen tag to its content digest (SBX-FR-051).
func DefaultConfig(opts Options) Options {
	if opts.Image == "" {
		if envImg := opts.Getenv("UF_SANDBOX_IMAGE"); envImg != "" {
			// Explicit environment value (SBX-FR-046): validate it and
			// keep it even when invalid — no silent fallback.
			opts.Image = envImg
			opts.recordImageError(ValidateExplicitImage(envImg, ImageSourceEnv))
		} else {
			// No explicit image: auto-select the tag from the
			// host's opencode major (SBX-FR-045).
			// resolveSandboxImage maps major 1 → :v1, major 2 →
			// :v2, and a missing opencode binary → DefaultImage
			// (graceful degrade per Constitution Principle II).
			img, err := resolveSandboxImage(opts)
			if err != nil {
				// Fail-clearly errors (timeout, oversized or
				// unparseable output, unmapped major) cannot
				// propagate: DefaultConfig returns only
				// Options. Falling back to DefaultImage cannot
				// silently produce a major-mismatched sandbox,
				// because the pre-attach mismatch guard
				// (SBX-FR-047) fails closed when the host major
				// is unobtainable — the same conditions that
				// fail resolution here — and refuses on any
				// mismatch between host and container majors.
				// The failure therefore resurfaces as a clear
				// attach-time error instead of being swallowed
				// (Constitution Principle III, Observable
				// Quality).
				img = DefaultImage
			}
			opts.Image = img
			// SBX-FR-051: this image was chosen by the tool, not
			// the user, so the create paths digest-pin it before
			// any container is created. The flag covers the
			// graceful-degrade DefaultImage fallback too — an
			// image uf picked itself is pinned wherever the
			// auto-select branch landed.
			opts.imageAutoSelected = true
		}
	} else {
		// Explicit pre-set value (SBX-FR-046): the command layer
		// applied the --image flag or the sandbox.image config key;
		// direct callers set Options.Image themselves. The source is
		// no longer distinguishable here, so a recorded error names
		// both candidates. Validating an already-valid value is a
		// no-op; the command layer's own check fails first for CLI
		// users, with the precise source name.
		opts.recordImageError(ValidateExplicitImage(opts.Image, imageSourcePreset))
	}
	if opts.Memory == "" {
		opts.Memory = DefaultMemory
	}
	if opts.CPUs == "" {
		opts.CPUs = DefaultCPUs
	}
	if opts.Mode == "" {
		opts.Mode = ModeIsolated
	}
	if opts.IDE == "" {
		if envIDE := opts.Getenv("UF_SANDBOX_IDE"); envIDE != "" {
			opts.IDE = envIDE
		} else {
			opts.IDE = DefaultIDE
		}
	}
	return opts
}

// forwardedEnvVars returns -e flag pairs for API keys and
// the Ollama host override. API keys use -e VAR syntax so
// Podman reads the value from the host environment. Ollama
// host is set explicitly to the container-internal hostname
// that resolves to the host machine (per research.md R7).
//
// When gatewayActive is true, provider-specific keys
// (ANTHROPIC_API_KEY, ANTHROPIC_VERTEX_PROJECT_ID,
// CLAUDE_CODE_USE_VERTEX, etc.) are skipped because the
// gateway handles authentication (FR-011). Non-proxied keys
// (OPENAI_API_KEY, GEMINI_API_KEY, OPENROUTER_API_KEY) are
// always forwarded.
func forwardedEnvVars(opts Options, gatewayActive bool) []string {
	var args []string
	for _, key := range forwardedAPIKeys {
		if gatewayActive && gatewaySkippedKeys[key] {
			continue
		}
		if v := opts.Getenv(key); v != "" {
			args = append(args, "-e", key)
		}
	}
	// Always set OLLAMA_HOST to the container-internal
	// hostname so containerized tools can reach the host's
	// Ollama instance.
	args = append(args, "-e", "OLLAMA_HOST=host.containers.internal:11434")
	return args
}

// useParentMount returns true if the parent directory
// should be mounted instead of the project directory.
// Falls back to project-only mount when NoParent is set
// or when the parent is the filesystem root (FR-042).
func useParentMount(opts Options) bool {
	if opts.NoParent {
		return false
	}
	parent := filepath.Dir(opts.ProjectDir)
	return parent != "/" && parent != opts.ProjectDir
}

// buildVolumeMounts constructs -v flags for the workspace
// mount. By default, mounts the project's parent directory
// at /workspace so sibling repos are accessible via
// relative paths (e.g., ../dewey). The container's workdir
// is set to /workspace/<project-basename> by buildRunArgs.
// When NoParent is true or the project is at the filesystem
// root, mounts only the project directory (FR-040, FR-041,
// FR-042). Isolated mode uses :ro, SELinux uses :Z (FR-043).
func buildVolumeMounts(opts Options, platform PlatformConfig) []string {
	mountSource := opts.ProjectDir
	if useParentMount(opts) {
		mountSource = filepath.Dir(opts.ProjectDir)
	}
	mount := fmt.Sprintf("%s:/workspace", mountSource)
	if opts.Mode == ModeIsolated {
		mount += ":ro"
	}
	if platform.SELinux {
		mount += ",Z"
	}
	return []string{"-v", mount}
}

// uidMappingArgs returns the Podman user namespace flags for
// UID/GID mapping inside the container. By default, uses
// --userns=keep-id:uid=1000,gid=1000 which maps the host
// user to UID 1000 (the "dev" user) inside the container.
//
// When opts.UIDMap is true, returns explicit --uidmap/--gidmap
// flags instead. This is the fallback for macOS Podman machines
// where virtiofs does not support keep-id UID mapping.
func uidMappingArgs(opts Options) []string {
	if opts.UIDMap {
		return []string{
			"--uidmap", "1000:0:1",
			"--uidmap", "0:1:1000",
			"--uidmap", "1001:1001:64536",
			"--gidmap", "1000:0:1",
			"--gidmap", "0:1:1000",
			"--gidmap", "1001:1001:64536",
		}
	}
	return []string{"--userns=keep-id:uid=1000,gid=1000"}
}

// portMapping represents a host:container port pair parsed
// from a devcontainer.json forwardPorts entry.
type portMapping struct {
	host      int
	container int
}

// advanceStringLiteral copies a JSON string literal (opening
// quote already detected at src[i]) into out, including the
// opening and closing quotes, handling backslash escapes. It
// returns the index of the first character after the closing
// quote. Both stripJSONComments and stripTrailingCommas use
// this to skip string contents without misinterpreting their
// characters as comment markers or trailing commas.
func advanceStringLiteral(src string, out *strings.Builder, i int) int {
	out.WriteByte(src[i]) // opening quote
	i++
	for i < len(src) {
		out.WriteByte(src[i])
		if src[i] == '\\' {
			i++
			if i < len(src) {
				out.WriteByte(src[i])
			}
		} else if src[i] == '"' {
			break
		}
		i++
	}
	return i + 1 // past closing quote
}

// stripJSONComments removes single-line (//) and block (/* */)
// comments from JSONC input, preserving string contents. The
// devcontainer spec uses JSONC (JSON with Comments) as the
// canonical format for devcontainer.json.
func stripJSONComments(data []byte) []byte {
	src := string(data)
	var out strings.Builder
	out.Grow(len(src))
	i := 0
	for i < len(src) {
		// String literal — copy verbatim.
		if src[i] == '"' {
			i = advanceStringLiteral(src, &out, i)
			continue
		}
		// Line comment.
		if i+1 < len(src) && src[i] == '/' && src[i+1] == '/' {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		// Block comment.
		if i+1 < len(src) && src[i] == '/' && src[i+1] == '*' {
			i += 2
			for i+1 < len(src) && (src[i] != '*' || src[i+1] != '/') {
				i++
			}
			if i+1 < len(src) {
				i += 2
			} else {
				i = len(src)
			}
			continue
		}
		out.WriteByte(src[i])
		i++
	}
	return []byte(out.String())
}

// stripTrailingCommas removes trailing commas before ] or }
// in JSON input, preserving string contents. This handles
// the JSONC convention of allowing trailing commas.
func stripTrailingCommas(data []byte) []byte {
	src := string(data)
	var out strings.Builder
	out.Grow(len(src))
	i := 0
	for i < len(src) {
		// String literal — copy verbatim.
		if src[i] == '"' {
			i = advanceStringLiteral(src, &out, i)
			continue
		}
		// Trailing comma — skip if next non-whitespace is ] or }.
		if src[i] == ',' {
			j := i + 1
			for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\n' || src[j] == '\r') {
				j++
			}
			if j < len(src) && (src[j] == ']' || src[j] == '}') {
				i++
				continue
			}
		}
		out.WriteByte(src[i])
		i++
	}
	return []byte(out.String())
}

// parsePortEntry extracts the host and container ports from a
// single forwardPorts entry. Handles JSON numbers (8080) and
// strings ("8080" or "8080:3000"). For plain numbers and plain
// strings, host and container are the same. For "host:container"
// strings, returns distinct values. Fractional numbers (8080.5),
// exponent-notation overflow (1e18), Inf, and NaN are rejected.
// Returns false on failure.
func parsePortEntry(raw json.RawMessage) (portMapping, bool) {
	// Try as number first.
	var n float64
	if err := json.Unmarshal(raw, &n); err == nil {
		// Reject fractional, Inf, and NaN values — ports
		// must be exact integers. math.Trunc strips the
		// fractional part; NaN fails because NaN != NaN.
		if n != math.Trunc(n) || math.IsInf(n, 0) {
			return portMapping{}, false
		}
		// Reject values that overflow int on conversion.
		p := int(n)
		if float64(p) != n {
			return portMapping{}, false
		}
		return portMapping{host: p, container: p}, true
	}

	// Try as string.
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return portMapping{}, false
	}

	// "host:container" format.
	if idx := strings.IndexByte(s, ':'); idx >= 0 {
		host, err1 := strconv.Atoi(s[:idx])
		container, err2 := strconv.Atoi(s[idx+1:])
		if err1 != nil || err2 != nil {
			return portMapping{}, false
		}
		return portMapping{host: host, container: container}, true
	}
	port, err := strconv.Atoi(s)
	if err != nil {
		return portMapping{}, false
	}
	return portMapping{host: port, container: port}, true
}

// parseDevcontainerPorts reads .devcontainer/devcontainer.json
// from the project directory via opts.ReadFile and returns the
// forwardPorts array as port mappings. Returns nil with no
// error when the file is absent or contains no forwardPorts.
// Ports whose host port is already published (DefaultServerPort
// and demo ports) are excluded from the result to avoid
// duplicates.
//
// The devcontainer spec defines forwardPorts as
// Array<number | string>, where string values represent
// host:container port mappings (e.g., "8080:3000"). This
// function handles both forms and strips JSONC comments and
// trailing commas before parsing.
func parseDevcontainerPorts(opts Options, excludedPorts map[int]bool) []portMapping {
	dcPath := filepath.Join(opts.ProjectDir,
		".devcontainer", "devcontainer.json")
	data, err := opts.ReadFile(dcPath)
	if err != nil {
		return nil
	}

	// Strip JSONC comments and trailing commas before
	// unmarshaling.
	data = stripTrailingCommas(stripJSONComments(data))

	var dc struct {
		ForwardPorts []json.RawMessage `json:"forwardPorts"`
	}
	if err := json.Unmarshal(data, &dc); err != nil {
		return nil
	}

	seen := make(map[int]bool)
	var ports []portMapping
	for _, raw := range dc.ForwardPorts {
		pm, ok := parsePortEntry(raw)
		if !ok {
			continue
		}
		if pm.host < 1 || pm.host > 65535 {
			continue
		}
		if pm.container < 1 || pm.container > 65535 {
			continue
		}
		if excludedPorts[pm.host] || seen[pm.host] {
			continue
		}
		seen[pm.host] = true
		ports = append(ports, pm)
	}
	return ports
}

// buildRunArgs assembles the complete podman run argument list
// from Options and PlatformConfig. All values are passed as
// discrete exec.Command arguments — never shell-interpolated —
// preventing command injection (per contracts/sandbox-api.md).
//
// hostPort is the host side of the server publish (SBX-FR-049):
// the container side stays DefaultServerPort because the image
// entrypoint serves on it; only the host side is remapped by the
// ephemeral free-port scan. hostPort is also added to the
// forwardPorts exclusion set so a devcontainer mapping cannot
// collide with the published server port.
//
// When gatewayActive is true, gateway env vars are added
// (ANTHROPIC_BASE_URL, ANTHROPIC_API_KEY=gateway) and credential
// mounts and provider API key forwarding are skipped (FR-011).
func buildRunArgs(opts Options, platform PlatformConfig, gatewayActive bool, gatewayPort, hostPort int) []string {
	args := []string{
		"run", "-d",
		"--name", ContainerName,
		"--hostname", ContainerName,
		"-p", fmt.Sprintf("%d:%d", hostPort, DefaultServerPort),
	}

	// Devcontainer forwardPorts: read from
	// .devcontainer/devcontainer.json and publish any ports
	// not already covered by the server publish
	// (DefaultServerPort container side, hostPort host side).
	excludedPorts := map[int]bool{DefaultServerPort: true, hostPort: true}
	for _, pm := range parseDevcontainerPorts(opts, excludedPorts) {
		args = append(args, "-p", fmt.Sprintf("%d:%d", pm.host, pm.container))
	}

	// UID/GID mapping (before volume mounts).
	args = append(args, uidMappingArgs(opts)...)

	// Volume mounts.
	args = append(args, buildVolumeMounts(opts, platform)...)

	// Environment variables (gateway-aware).
	args = append(args, forwardedEnvVars(opts, gatewayActive)...)

	// Gateway env vars (container reaches host gateway via
	// host.containers.internal). Credential mounts removed
	// in favor of gateway-based credential isolation.
	if gatewayActive {
		args = append(args, gatewayEnvVars(gatewayPort)...)
	}

	// Resource limits.
	args = append(args, "--memory", opts.Memory)
	args = append(args, "--cpus", opts.CPUs)

	// Working directory: when parent mount is active,
	// set workdir to the project subdirectory within
	// the parent mount (FR-040). Also set WORKSPACE
	// env var so the entrypoint's cd "$WORKSPACE" goes
	// to the project, not the parent (FR-044).
	if useParentMount(opts) {
		projectSubdir := fmt.Sprintf("/workspace/%s",
			filepath.Base(opts.ProjectDir))
		args = append(args, "--workdir", projectSubdir)
		args = append(args, "-e",
			fmt.Sprintf("WORKSPACE=%s", projectSubdir))
	}

	// Image name (last argument).
	args = append(args, opts.Image)

	return args
}
