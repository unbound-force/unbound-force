// opencode_v2.go implements the explicit opt-in v2 install path of
// SETUP-FR-002 (change scaffold-v2-dual-emission, design D6): `uf
// setup --opencode v2` installs the pinned opencode v2 runtime from
// npm — `@opencode/cli` at the exact version 2.6.6, never Homebrew
// — with every network step bounded and the fetched package verified
// fail-closed against the recorded sha512 dist.integrity digest
// before anything is installed. The flag accepts exactly `v1` or
// `v2`, case-sensitively; any other received value aborts before any
// install or detection step, naming the received value and the
// accepted set, with no default fallback and no partial state. The
// path stays opt-in until cutover (strategic spec 039, FR-019) and
// never overrides a version-manager pin (SETUP-FR-001): pin
// detection runs first in installOpenCode and is absolute.

package setup

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// The pinned v2 runtime record (SETUP-FR-002): the exact npm package
// and version the v2 install path installs, with the npm registry's
// sha512 dist.integrity for that exact version recorded here as this
// repository's pinned provenance data — the transport companion of
// the scaffold's ask_rule_excerpt captured from the same pin
// (change data.md). Re-verified on every pin bump via the FR-013 /
// Gatekeeping re-check list: capture with
//
//	npm view @opencode/cli@<version> dist.integrity
//
// and cross-check by hashing the packed tarball — the sha512 of the
// tarball equals dist.integrity (verified for 2.6.6):
//
//	npm pack --ignore-scripts @opencode/cli@<version> --pack-destination <dir>
//	openssl dgst -sha512 -binary <dir>/*.tgz | openssl base64 -A
const (
	opencodeV2Package   = "@opencode/cli"
	opencodeV2Version   = "2.6.6"
	opencodeV2Integrity = "sha512-G+Wo5gYbI4NDi8pYgwHONLvk9mAjy15QH4rOjP55wNcjMEJrOx+oqC6hJN5Zvui9ZVZ9tVxE3QqIa9/4SQ3AtQ=="
)

// npm step bounds (SETUP-FR-002): each npm network step of the v2
// install path — the pack fetch and the global install — runs under
// the operator-configurable bound below. The default is 120 seconds;
// a configured value is accepted only inside the inclusive
// 1-to-900-second range and fails fast when the v2 install path
// starts, before any network step, rather than hanging or silently
// clamping.
const (
	npmStepDefaultTimeout = 120 * time.Second
	npmStepMinTimeout     = 1 * time.Second
	npmStepMaxTimeout     = 900 * time.Second
)

// opencodeMajorPattern is the accepted --opencode value set, exactly
// `v1` or `v2`, case-sensitive (SETUP-FR-002). Anchored, so nothing
// else matches — not an empty string, a differently-cased spelling,
// an unknown token, an overlong value, or an injection payload.
var opencodeMajorPattern = regexp.MustCompile(`^v[12]$`)

// resolveRequestedMajor validates the raw --opencode flag value.
// given=false means the flag was absent and the installer takes the
// default v1 path — v2 stays opt-in until cutover (FR-019). When
// given, exactly `v1` or `v2` is accepted, case-sensitively; any
// other received value fails closed with an error naming the
// received value and the accepted set. Only the parsed Major flows
// downstream — the raw value never reaches a command, config write,
// or environment variable.
func resolveRequestedMajor(given bool, raw string) (runtimeversion.Major, error) {
	if !given {
		return runtimeversion.MajorV1, nil
	}
	switch {
	case opencodeMajorPattern.MatchString(raw):
		if raw == "v1" {
			return runtimeversion.MajorV1, nil
		}
		return runtimeversion.MajorV2, nil
	default:
		return 0, fmt.Errorf("invalid --opencode value %q: accepted values are exactly \"v1\" or \"v2\" (case-sensitive); aborting before any install or detection step, no default fallback, no partial state", raw)
	}
}

// npmStepTimeout resolves the configured npm step bound from its raw
// string form. Empty or all-space means nothing was configured and
// yields the 120-second default. A value that is non-numeric, NaN,
// infinite, non-positive, or outside the accepted 1-to-900-second
// range fails fast with an error naming the accepted bounds (the raw
// string keeps non-numeric values nameable instead of dying in YAML
// decode).
func npmStepTimeout(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return npmStepDefaultTimeout, nil
	}
	seconds, err := strconv.ParseFloat(trimmed, 64)
	// NaN and infinities parse successfully, so they are rejected
	// alongside parse failures: neither names a usable bound.
	if err != nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0, invalidNpmTimeoutError(trimmed)
	}
	// Validate on the float before converting: an out-of-range float
	// to time.Duration conversion is implementation-defined, and the
	// range check below keeps the conversion exact.
	if seconds < float64(npmStepMinTimeout)/float64(time.Second) || seconds > float64(npmStepMaxTimeout)/float64(time.Second) {
		return 0, invalidNpmTimeoutError(trimmed)
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

// invalidNpmTimeoutError renders the fail-fast error for a rejected
// npm step bound, naming both the received value and the accepted
// bounds.
func invalidNpmTimeoutError(value string) error {
	return fmt.Errorf("invalid npm step timeout %q: accepted bounds are 1 to 900 seconds inclusive", value)
}

// npmPinnedPackage names one pinned npm package record: the exact
// package, its exact version, and the recorded registry sha512
// dist.integrity for that version.
type npmPinnedPackage struct {
	pkg       string
	version   string
	integrity string
}

// installOpenCodeV2 installs the pinned opencode v2 runtime from npm
// per SETUP-FR-002. Callers reach it only through the explicit
// --opencode v2 request and only after pin detection found no
// version-manager pin (pin-honoring is absolute, SETUP-FR-001).
func installOpenCodeV2(opts *Options) stepResult {
	return installPinnedNPMPackage(opts, npmPinnedPackage{
		pkg:       opencodeV2Package,
		version:   opencodeV2Version,
		integrity: opencodeV2Integrity,
	})
}

// installPinnedNPMPackage installs one pinned npm package record.
//
// Design: npm pack fetches the registry tarball with --ignore-scripts
// so no package code executes before the bytes are verified; the
// tarball's sha512 is then compared fail-closed against the recorded
// dist.integrity (mismatch aborts naming expected and observed
// digests, before anything is installed); and only the verified
// tarball is handed to npm install -g. The staging directory is
// removed on every exit path, so failures leave no partial state.
func installPinnedNPMPackage(opts *Options, pin npmPinnedPackage) stepResult {
	// Fail fast on an invalid configured bound, before any network
	// step (SETUP-FR-002).
	bound, err := npmStepTimeout(opts.NpmTimeoutSeconds)
	if err != nil {
		return stepResult{name: "OpenCode", action: "failed", detail: "invalid configured npm step bound", err: err}
	}

	pkg := pin.pkg + "@" + pin.version

	if opts.DryRun {
		return stepResult{
			name:   "OpenCode",
			action: "dry-run",
			detail: "Would install: npm pack --ignore-scripts " + pkg + " (verify " + pin.integrity + "), then npm install -g <verified tarball>",
		}
	}

	// npm is the sole v2 transport (SETUP-FR-002; never Homebrew).
	if _, err := opts.LookPath("npm"); err != nil {
		return stepResult{
			name:   "OpenCode",
			action: "failed",
			detail: "npm not available — the v2 install path installs " + pkg + " via npm; install Node.js/npm first",
			err:    fmt.Errorf("resolve npm on PATH for the v2 install path: %w", err),
		}
	}

	// Stage the fetch in a throwaway directory so any failure leaves
	// no partial state.
	tmpDir, err := os.MkdirTemp("", "uf-opencode-v2-*")
	if err != nil {
		return stepResult{
			name:   "OpenCode",
			action: "failed",
			detail: "create staging directory",
			err:    fmt.Errorf("create opencode v2 staging directory: %w", err),
		}
	}
	// Cleanup is best-effort: a failed RemoveAll only strands a
	// stale temp directory, never install state, so it is reported
	// to the operator and swallowed.
	defer func() {
		if err := os.RemoveAll(tmpDir); err != nil {
			fmt.Fprintf(opts.Stderr, "warning: could not remove opencode v2 staging directory %s: %v\n", tmpDir, err)
		}
	}()

	// Fetch the pinned tarball without executing any package code.
	fetchOut, err := runBoundedNpm(opts, "npm pack "+pkg, bound,
		"pack", "--ignore-scripts", pkg, "--pack-destination", tmpDir)
	if err != nil {
		return stepResult{name: "OpenCode", action: "failed", detail: "npm pack failed", err: err, output: fetchOut}
	}

	tarball, err := singleTarball(tmpDir)
	if err != nil {
		return stepResult{name: "OpenCode", action: "failed", detail: "locate fetched tarball", err: err}
	}

	// Verify the fetched bytes fail-closed against the recorded
	// digest, before anything is installed.
	data, err := opts.ReadFile(tarball)
	if err != nil {
		return stepResult{
			name:   "OpenCode",
			action: "failed",
			detail: "read fetched tarball",
			err:    fmt.Errorf("read fetched %s tarball: %w", pkg, err),
		}
	}
	if observed := sriSHA512(data); observed != pin.integrity {
		return stepResult{
			name:   "OpenCode",
			action: "failed",
			detail: "integrity mismatch — install aborted, nothing installed",
			err:    fmt.Errorf("integrity mismatch for %s: expected %s, observed %s", pkg, pin.integrity, observed),
		}
	}

	// Install the verified tarball; npm resolves the package's own
	// dependencies with its registry integrity checks, as for any
	// global install.
	installOut, err := runBoundedNpm(opts, "npm install -g "+tarball, bound, "install", "-g", tarball)
	if err != nil {
		return stepResult{name: "OpenCode", action: "failed", detail: "npm install failed", err: err, output: installOut}
	}
	return stepResult{name: "OpenCode", action: "installed", detail: "via npm (" + pkg + ", integrity verified)"}
}

// runBoundedNpm runs one npm network step under the resolved bound.
// Expiry is classified from ctx so a hung step aborts fail-closed
// with a contextual wrapped error naming the expired step
// (SETUP-FR-002), never an unbounded hang.
func runBoundedNpm(opts *Options, step string, bound time.Duration, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), bound)
	defer cancel()
	out, err := opts.ExecBounded(ctx, "npm", args...)
	if ctx.Err() != nil {
		return out, fmt.Errorf("%s exceeded the %s npm step bound: %w", step, bound, err)
	}
	if err != nil {
		return out, fmt.Errorf("%s: %w: %s", step, err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

// singleTarball returns the one tarball npm pack wrote into dir, so
// the verified bytes are exactly the fetched package. An empty or
// ambiguous staging directory aborts rather than guessing.
func singleTarball(dir string) (string, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.tgz"))
	if err != nil {
		return "", fmt.Errorf("scan %s for the fetched tarball: %w", dir, err)
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return "", fmt.Errorf("npm pack wrote no tarball into %s", dir)
	default:
		return "", fmt.Errorf("npm pack wrote %d tarballs into %s; refusing to guess which to install", len(matches), dir)
	}
}

// sriSHA512 renders data's sha512 digest in the npm SRI form
// ("sha512-" + base64), the shape of the registry's dist.integrity
// the recorded digest is compared against.
func sriSHA512(data []byte) string {
	sum := sha512.Sum512(data)
	return "sha512-" + base64.StdEncoding.EncodeToString(sum[:])
}
