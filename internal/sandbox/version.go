package sandbox

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

const (
	// opencodeVersionTimeout is the maximum time to wait for
	// `opencode --version` before treating the output as
	// unparseable (SBX-FR-045 bounded execution).
	opencodeVersionTimeout = 3 * time.Second

	// opencodeOutputCap is the maximum number of bytes read
	// from `opencode --version` stdout (SBX-FR-045 4 KiB cap).
	opencodeOutputCap = 4 * 1024
)

// opencodeMajorPattern matches the host `opencode --version`
// output and captures the major version. Per D1 (design.md)
// the host version is read via `opencode --version`; the
// permissive core is wrapped with anchors so trailing junk is
// rejected (SBX-FR-045 fail-clearly). Verified against the real
// binaries: v1.19.0 prints the bare semver "1.19.0";
// @opencode/cli 2.6.6 and 2.7.0 (and the opencode-dev:v2 image)
// print an "opencode v<semver>" form — "opencode v2.6.6" — so an
// optional lowercase `v` prefix precedes the version in the
// accepted grammar; rejecting it would fail every real v2 host
// at image resolution. The spec's documented forms
// ("opencode 1.8.3", "opencode 2.0.1") remain accepted.
var opencodeMajorPattern = regexp.MustCompile(`^(?:opencode\s+)?v?(\d+)\.\d+\.\d+`)
var opencodeMajorStrict = regexp.MustCompile(`^(?:opencode\s+)?v?\d+\.\d+\.\d+\s*$`)

// ParseOpencodeMajor parses `opencode --version` output and
// returns the major version.
//
// Accepted forms, verified against the real binaries: the
// spec-documented "opencode 1.8.3" / "opencode 2.0.1", the bare
// "1.19.0" the v1 binary prints, and the v-prefixed
// "opencode v2.6.6" the v2 binary prints (@opencode/cli 2.6.6
// and 2.7.0). Rejects empty input, missing major, trailing
// junk that prevents a clean major extraction, and non-UTF-8
// bytes represented as invalid strings. Mirrors the strictness
// required by SBX-FR-047 for server-major validation.
//
// Exported for internal/doctor's sandbox-version check
// (SBX-FR-050): doctor reports the same host major this
// package's resolution path computes, so the two surfaces
// cannot drift apart.
func ParseOpencodeMajor(versionOutput string) (int, error) {
	if !utf8.ValidString(versionOutput) {
		return 0, fmt.Errorf("invalid opencode version output: contains invalid UTF-8")
	}
	trimmed := strings.TrimSpace(versionOutput)
	if trimmed == "" {
		return 0, fmt.Errorf("invalid opencode version output: empty")
	}

	// Strict validation: the trimmed output must be exactly
	// `opencode <semver>` with no trailing content beyond
	// optional whitespace. This rejects trailing junk (e.g.,
	// shell metacharacters appended after the version) while
	// still accepting the canonical `opencode 1.8.3` shape.
	if !opencodeMajorStrict.MatchString(trimmed) {
		// Provide a clear error quoting the raw output (truncated
		// to 200 characters) per SBX-FR-045 Scenario:
		// "Unparseable version output fails clearly".
		return 0, fmt.Errorf("invalid opencode version output: %q", truncateForError(trimmed, 200))
	}
	m := opencodeMajorPattern.FindStringSubmatch(trimmed)
	if m == nil {
		return 0, fmt.Errorf("invalid opencode version output: %q", truncateForError(trimmed, 200))
	}

	majorStr := m[1]
	major, err := strconv.Atoi(majorStr)
	if err != nil {
		return 0, fmt.Errorf("invalid opencode version output: %q", truncateForError(trimmed, 200))
	}
	return major, nil
}

// hostVersionProbeDesc names the host opencode version probe in
// bounded-execution timeout errors. It describes the probe without
// embedding the command itself: the command is owned by
// internal/runtimeversion (SC-FR-025, design D1).
const hostVersionProbeDesc = "the host opencode version probe"

// readHostVersionOutput runs the bounded host opencode version probe
// (SBX-FR-045: opencodeVersionTimeout) through the given exec seam.
// The probe command is sourced from runtimeversion.ProbeCommand —
// the single version decision point (SC-FR-025, design D1) — so this
// package never constructs a second detector; the spec-mandated
// grammar, output cap, and error phrasing stay with the callers that
// pin them.
func readHostVersionOutput(execCmd func(name string, args ...string) ([]byte, error)) ([]byte, error) {
	binary, args := runtimeversion.ProbeCommand()
	return runExecWithTimeout(execCmd, opencodeVersionTimeout, hostVersionProbeDesc, binary, args...)
}

// resolveSandboxImage selects the container image for the
// sandbox based on the host's opencode major version.
//
// Precedence:
//  1. When opts.Image is already set (explicit --image /
//     UF_SANDBOX_IMAGE / config sandbox.image) returns it
//     unchanged and does not invoke opencode.
//  2. Otherwise runs the host opencode version probe (command
//     sourced from internal/runtimeversion, SC-FR-025) via
//     opts.ExecCmd with a timeout and a 4 KiB output cap. Timeout or
//     oversized output takes the unparseable fail-clearly
//     path (SBX-FR-045).
//  3. Parses the major via ParseOpencodeMajor, maps 1 to
//     :v1 and 2 to :v2. An unmapped major (e.g., 3) fails
//     clearly naming the major.
//  4. When opencode is absent (ExecCmd returns an error
//     indicating the binary is not found) falls back to the
//     current DefaultImage and does not fail (graceful
//     degraded path per Principle II).
func resolveSandboxImage(opts Options) (string, error) {
	if opts.Image != "" {
		return opts.Image, nil
	}

	execCmd := opts.ExecCmd
	if execCmd == nil {
		execCmd = defaultExecCmd
	}

	out, err := readHostVersionOutput(execCmd)
	if err != nil {
		// Distinguish "binary not found" (fallback) from
		// timeout / execution failures (fail clearly).
		// The production defaultExecCmd returns an exec
		// error containing "executable file not found" when
		// the binary is absent; the injected test seam can
		// return any error — treat errors that look like a
		// missing binary as the fallback path, and all other
		// errors (including timeouts synthesized by the helper)
		// as unparseable.
		if isBinaryNotFound(err) {
			return DefaultImage, nil
		}
		// Timeout or other execution failure — fail clearly
		// with context. The output is unavailable, so quote
		// the error instead of raw output.
		return "", fmt.Errorf("failed to detect opencode version: %w", err)
	}

	if len(out) > opencodeOutputCap {
		return "", fmt.Errorf("invalid opencode version output: exceeds %d bytes (truncated: %q)", opencodeOutputCap, truncateForError(string(out), 200))
	}

	major, err := ParseOpencodeMajor(string(out))
	if err != nil {
		return "", err
	}

	switch major {
	case 1:
		return DefaultImageV1, nil
	case 2:
		return DefaultImageV2, nil
	default:
		return "", fmt.Errorf("opencode major %d has no mapped sandbox image (available: :v1 for major 1, :v2 for major 2)", major)
	}
}

// imageDigestPattern matches a container image content digest as
// reported by `podman image inspect --format {{.Digest}}`:
// "sha256:" followed by exactly 64 lowercase hexadecimal
// characters (SBX-FR-051). Uppercase hex, other algorithms, and
// trailing content are rejected so a digest is only used or
// printed after its shape is verified.
var imageDigestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// readLocalImageDigest reads the content digest of the local
// image named by tag through the execCmd seam via
// `podman image inspect --format {{.Digest}}`, with the same
// bounded-execution guarantees as resolveSandboxImage
// (opencodeVersionTimeout, opencodeOutputCap).
//
// It returns the digest and true only when the trimmed output
// matches imageDigestPattern. Any failure — command error,
// timeout, oversized output, or a malformed digest — returns
// "", false; the caller decides how to fail (SBX-FR-051
// fail-closed: no digest, no container).
func readLocalImageDigest(execCmd func(string, ...string) ([]byte, error), image string) (string, bool) {
	out, err := runExecWithTimeout(execCmd, opencodeVersionTimeout,
		"podman image inspect", "podman", "image", "inspect",
		"--format", "{{.Digest}}", image)
	if err != nil {
		return "", false
	}
	if len(out) > opencodeOutputCap {
		return "", false
	}
	digest := strings.TrimSpace(string(out))
	if !imageDigestPattern.MatchString(digest) {
		return "", false
	}
	return digest, true
}

// resolveImageDigest pins an auto-selected image tag to its
// content digest (SBX-FR-051, design.md D7). It pulls the tag,
// reads the digest of the resulting local image, and returns
// "<repository>@sha256:<digest>" — never the tag — so a registry
// tag that later moves cannot change what the sandbox creates
// from. The pull runs unbounded (a real pull can take minutes);
// the digest read is bounded by opencodeVersionTimeout.
//
// When the pull fails but a local image with that tag exists
// (offline degraded path), the local copy's digest is used and a
// warning is printed. When no usable digest can be read, the
// returned error names the tag and the caller must fail: falling
// back to the tag would silently drop the digest guarantee.
//
// Callers pass Options that have been through defaults() (Stderr
// non-nil); the belt-and-braces ExecCmd normalization mirrors
// resolveSandboxImage for direct callers.
func resolveImageDigest(opts Options, tag string) (string, error) {
	execCmd := opts.ExecCmd
	if execCmd == nil {
		execCmd = defaultExecCmd
	}

	fmt.Fprintf(opts.Stderr, "Pulling image %s...\n", tag)
	pullOut, pullErr := execCmd("podman", "pull", tag)
	digest, ok := readLocalImageDigest(execCmd, tag)
	if !ok {
		if pullErr != nil {
			return "", fmt.Errorf(
				"no usable digest for image %s: pull failed (%v) and no local image with a valid digest (pull output: %s)",
				tag, pullErr, truncateForError(strings.TrimSpace(string(pullOut)), 200))
		}
		return "", fmt.Errorf(
			"no usable digest for image %s: `podman image inspect` did not report a sha256 digest of 64 lowercase hex characters",
			tag)
	}

	// Split the repository from the tag. LastIndexByte handles
	// registry hosts with ports (registry.example:8443/repo:tag);
	// the auto-selected constants always carry a tag, so the
	// no-colon fallback simply keeps the helper total.
	repo := tag
	if idx := strings.LastIndexByte(tag, ':'); idx >= 0 {
		repo = tag[:idx]
	}
	digestRef := repo + "@" + digest

	if pullErr != nil {
		fmt.Fprintf(opts.Stderr,
			"Warning: could not check for a newer image (pull failed: %v) — using the local copy of %s by digest %s\n",
			pullErr, tag, digestRef)
	}
	fmt.Fprintf(opts.Stderr, "Sandbox image: %s (by digest %s)\n", tag, digestRef)
	return digestRef, nil
}

// getHostMajor obtains the host's opencode major version for the
// pre-attach mismatch guard (SBX-FR-047, design.md D1/D3). It runs
// the host opencode version probe (command sourced from
// internal/runtimeversion, SC-FR-025) through the opts.ExecCmd seam
// with the same bounded-execution machinery as resolveSandboxImage
// (opencodeVersionTimeout, opencodeOutputCap) and parses the major
// with ParseOpencodeMajor.
//
// Unlike resolveSandboxImage it never falls back to a default image:
// the guard cannot verify a match without a host major, so every
// failure — absent binary (a race; callers gate on LookPath first),
// timeout, oversized output, or unparseable output — returns an
// error and the caller fails closed. The error names the host side
// so an attach refusal reads symmetrically with getServerMajor's
// container-side error.
func getHostMajor(opts Options) (int, error) {
	execCmd := opts.ExecCmd
	if execCmd == nil {
		execCmd = defaultExecCmd
	}

	out, err := readHostVersionOutput(execCmd)
	if err != nil {
		return 0, fmt.Errorf("unable to determine host opencode major: %w", err)
	}

	if len(out) > opencodeOutputCap {
		return 0, fmt.Errorf("unable to determine host opencode major: version output exceeds %d bytes (truncated: %q)",
			opencodeOutputCap, truncateForError(string(out), 200))
	}

	major, err := ParseOpencodeMajor(string(out))
	if err != nil {
		return 0, fmt.Errorf("unable to determine host opencode major: %w", err)
	}
	return major, nil
}

// runExecWithTimeout runs execCmd with a timeout. When the timeout
// fires before the command completes, it returns a timeout error
// naming desc. The caller is responsible for interpreting the
// error as a fail-clearly path (not the missing-binary
// fallback).
func runExecWithTimeout(execCmd func(string, ...string) ([]byte, error), timeout time.Duration, desc, name string, args ...string) ([]byte, error) {
	type result struct {
		out []byte
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := execCmd(name, args...)
		ch <- result{out: out, err: err}
	}()

	select {
	case r := <-ch:
		return r.out, r.err
	case <-time.After(timeout):
		return nil, fmt.Errorf("%s timed out after %s", desc, timeout)
	}
}

// isBinaryNotFound reports whether err indicates the binary
// is not installed (exec.ErrNotFound path). It matches the
// substrings produced by exec.LookPath / exec.Command when
// the executable is absent, and the conventional phrasing
// used by the injected test seams (e.g., "not found",
// "no such file").
func isBinaryNotFound(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "executable file not found") ||
		strings.Contains(msg, "not found") ||
		strings.Contains(msg, "no such file") ||
		strings.Contains(msg, "not installed")
}

// truncateForError returns s truncated to at most n runes for
// inclusion in error messages (SBX-FR-045 requires quoting
// raw output truncated to 200 characters).
func truncateForError(s string, n int) string {
	if len(s) <= n {
		return s
	}
	// Truncate on rune boundary to avoid splitting UTF-8.
	runes := []rune(s)
	if len(runes) <= n {
		return string(runes)
	}
	return string(runes[:n]) + "…"
}
