package runtimeversion

import (
	"context"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Probe bounds: `opencode --version` must complete within DefaultTimeout
// unless an operator configures another value, which is accepted only
// inside the inclusive [MinTimeout, MaxTimeout] range (SC-FR-025).
const (
	// DefaultTimeout bounds the probe when no timeout is configured.
	DefaultTimeout = 5 * time.Second
	// MinTimeout is the smallest accepted operator-configured bound.
	MinTimeout = 1 * time.Second
	// MaxTimeout is the largest accepted operator-configured bound.
	MaxTimeout = 60 * time.Second
)

// probeBinary is the runtime the probe sniffs; probeArgs is the command
// shape the probe executes.
const (
	probeBinary = "opencode"
	probeArgs   = "--version"
)

// ProbeCommand returns the opencode version probe command — the
// binary name and arguments Probe executes. It is the single
// definition of the probe command (SC-FR-025, design D1): consumers
// that must run the probe through their own injected seams (sandbox
// image resolution, SBX-FR-045) source the command here instead of
// growing a second inline detector, while Probe remains the
// canonical bounded execution and classification for consumers of a
// Result. The returned slice is freshly allocated; callers may
// spread it without mutating package state.
func ProbeCommand() (binary string, args []string) {
	return probeBinary, []string{probeArgs}
}

// Major is the opencode runtime's major version line: the single
// decision the scaffold emission gate, doctor, and installer branch on.
// Only the constants below are supported; Probe fails closed on any
// other well-formed major.
type Major uint32

const (
	// MajorV1 is opencode major version 1: the v1 plugin and config
	// surface (`plugin` array, `mcp` top-level nesting).
	MajorV1 Major = 1
	// MajorV2 is opencode major version 2: the v2-native config surface
	// (`plugins` object form, `mcp.servers` nesting, `permissions`
	// array, `experimental.todo`).
	MajorV2 Major = 2
)

// String returns the major in "v<N>" form, for example "v1" or "v2",
// for operator-facing doctor and installer reporting (SC-FR-030,
// SETUP-FR-002).
func (m Major) String() string {
	return fmt.Sprintf("v%d", uint32(m))
}

// Result reports a successful probe: the runtime's supported major
// version line and the exact parsed version `opencode --version`
// printed. It is the helper's documented output shape; downstream
// reporting consumes these fields instead of re-detecting.
type Result struct {
	// Major is the runtime's major version line: MajorV1 or MajorV2.
	Major Major
	// Version is the exact parsed version the runtime reported.
	Version Version
}

// Options configures Probe. The zero value is valid: opencode is
// resolved from PATH, the probe runs under DefaultTimeout, and the
// production command boundary (exec.CommandContext) executes the
// probe. Both function fields are injected so tests never need a real
// binary (Constitution Principle IV).
type Options struct {
	// LookPath resolves the opencode executable (default:
	// exec.LookPath). A resolution failure is a probe failure.
	LookPath func(name string) (string, error)
	// Exec runs a command and returns its combined output (default:
	// exec.CommandContext). Exec MUST honor ctx cancellation so the
	// probe bound holds; expiry is classified from ctx and counts as a
	// probe failure.
	Exec func(ctx context.Context, name string, args ...string) ([]byte, error)
	// Timeout bounds the probe run. Zero means DefaultTimeout. Any other
	// value outside [MinTimeout, MaxTimeout] fails fast before any
	// command runs.
	Timeout time.Duration
}

// Probe reports the opencode runtime's major version line by running
// `opencode --version` bounded by opts.Timeout. It fails closed: a
// missing binary, exec error, expired bound, malformed version output,
// or a well-formed major other than 1 or 2 all return an error and
// never a default major. Probe is the sole version decision point
// (SC-FR-025): callers gate, report, and install on its result instead
// of growing their own detectors.
func Probe(opts Options) (Result, error) {
	timeout, err := resolveTimeout(opts.Timeout)
	if err != nil {
		return Result{}, err
	}
	lookPath := opts.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	execCmd := opts.Exec
	if execCmd == nil {
		execCmd = execCommand
	}
	opencodePath, err := lookPath(probeBinary)
	if err != nil {
		return Result{}, fmt.Errorf("resolve %s on PATH: %w", probeBinary, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	output, err := execCmd(ctx, opencodePath, probeArgs)
	if ctx.Err() != nil {
		return Result{}, fmt.Errorf("%s %s exceeded the %s probe bound", probeBinary, probeArgs, timeout)
	}
	if err != nil {
		return Result{}, fmt.Errorf("%s %s: %w: %s", probeBinary, probeArgs, err, strings.TrimSpace(string(output)))
	}
	version, err := Parse(output, true)
	if err != nil {
		return Result{}, fmt.Errorf("malformed %s %s output %q: %w", probeBinary, probeArgs, string(output), err)
	}
	major, err := classifyMajor(version)
	if err != nil {
		return Result{}, err
	}
	return Result{Major: major, Version: version}, nil
}

// ParseTimeout validates an operator-configured probe timeout
// expressed in seconds. An empty or all-space value means nothing was
// configured and yields DefaultTimeout. A value that is non-numeric,
// NaN, infinite, non-positive, or outside the accepted 1-to-60-second
// range fails fast with an error naming the accepted bounds; callers
// MUST surface that error instead of clamping or hanging. The returned
// duration can be assigned directly to Options.Timeout, which
// re-validates it.
func ParseTimeout(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultTimeout, nil
	}
	seconds, err := strconv.ParseFloat(trimmed, 64)
	// NaN and infinities parse successfully, so they are rejected
	// alongside parse failures: neither names a usable bound.
	if err != nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0, invalidTimeoutError(trimmed)
	}
	// Validate on the float before converting: an out-of-range float to
	// time.Duration conversion is implementation-defined, and the range
	// check below keeps the conversion exact.
	if seconds < float64(MinTimeout)/float64(time.Second) || seconds > float64(MaxTimeout)/float64(time.Second) {
		return 0, invalidTimeoutError(trimmed)
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

// classifyMajor maps a parsed opencode version to its supported Major.
// A well-formed major other than 1 or 2 is probe failure exactly like
// unparseable output: fail closed rather than guess a shape (SC-FR-025,
// "Unknown major fails closed").
func classifyMajor(version Version) (Major, error) {
	switch version.Major {
	case uint32(MajorV1):
		return MajorV1, nil
	case uint32(MajorV2):
		return MajorV2, nil
	default:
		return 0, fmt.Errorf("unsupported opencode version %s: supported majors are 1 and 2", version)
	}
}

// resolveTimeout validates a resolved probe timeout. Zero means
// DefaultTimeout (nothing configured); any other value outside the
// inclusive [MinTimeout, MaxTimeout] range fails fast with an error
// naming the accepted bounds.
func resolveTimeout(timeout time.Duration) (time.Duration, error) {
	if timeout == 0 {
		return DefaultTimeout, nil
	}
	if timeout < MinTimeout || timeout > MaxTimeout {
		return 0, invalidTimeoutError(timeout.String())
	}
	return timeout, nil
}

// invalidTimeoutError renders the fail-fast error for a rejected probe
// timeout, naming both the received value and the accepted bounds.
func invalidTimeoutError(value string) error {
	return fmt.Errorf("invalid opencode version probe timeout %q: accepted bounds are 1 to 60 seconds inclusive", value)
}

// execCommand is the production Exec: it builds the command bound to
// ctx and returns its combined output. Building the command before
// running it keeps this boundary distinct from the context-free
// exec.Command one-liners other packages use for their own seams: the
// ctx deadline both kills a hung process and, through Probe's ctx.Err()
// check, classifies expiry.
func execCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, name, args...)
	return command.CombinedOutput()
}
