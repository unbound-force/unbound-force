package sandbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// --- Helper: mock Options builder ---

// testOpts returns an Options struct with all dependencies
// injected as no-op/success mocks. Tests override specific
// fields to exercise error paths.
//
// Key defaults for backward compatibility:
//   - LookPath finds podman and opencode but NOT devpod
//     (prevents auto-detection of DevPod backend)
//   - ExecCmd returns error for "podman volume inspect"
//     (prevents persistent workspace detection)
//   - PortProbe reports every port free so Start's SBX-FR-049
//     scan deterministically resolves DefaultServerPort without
//     touching the network; IsPortBindError is left nil so
//     defaults() installs the production exit-code classifier
//     (stub ExecCmd errors are plain fmt.Errorf values, which
//     classify as non-bind and keep failure-path tests green)
func testOpts() Options {
	return Options{
		ProjectDir: "/tmp/test-project",
		Mode:       ModeIsolated,
		Stdout:     &bytes.Buffer{},
		Stderr:     &bytes.Buffer{},
		Stdin:      strings.NewReader(""),
		LookPath: func(name string) (string, error) {
			// Don't find devpod by default — prevents auto-detect.
			if name == "devpod" {
				return "", fmt.Errorf("not found")
			}
			return "/usr/bin/" + name, nil
		},
		ExecCmd: func(name string, args ...string) ([]byte, error) {
			// Volume inspect fails by default — prevents persistent
			// workspace detection in ephemeral-mode tests.
			if name == "podman" && len(args) > 0 && args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			// Podman version check: return valid version so
			// Start() passes the >= 4.3 gate.
			if name == "podman" && len(args) > 0 && args[0] == "--version" {
				return []byte("podman version 5.0.0\n"), nil
			}
			// Rootless check: return "true" by default so
			// --uidmap tests pass the rootless gate.
			if name == "podman" && len(args) > 0 && args[0] == "info" {
				return []byte("true\n"), nil
			}
			return []byte(""), nil
		},
		ExecInteractive: func(name string, args ...string) error { return nil },
		Getenv:          func(key string) string { return "" },
		ReadFile:        func(path string) ([]byte, error) { return nil, fmt.Errorf("not found") },
		HTTPGet:         func(url string) (int, error) { return 200, nil },
		PortProbe:       func(port int) bool { return true },
	}
}

// stdout returns the captured stdout content from test Options.
func stdout(opts Options) string {
	return opts.Stdout.(*bytes.Buffer).String()
}

// testImageDigestHex is a fake 64-lowercase-hex content digest
// (SBX-FR-051) that digestExec-wrapped stubs report for every
// `podman image inspect --format {{.Digest}}` read.
const testImageDigestHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// testImageDigest is the digest in the shape podman reports it.
const testImageDigest = "sha256:" + testImageDigestHex

// testImageDigestRef is the digest-pinned reference the
// auto-selected tags (:latest, :v1, :v2) resolve to under
// digestExec-wrapped stubs: same repository, digest instead of
// tag.
const testImageDigestRef = "quay.io/unbound-force/opencode-dev@" + testImageDigest

// digestExec wraps an ExecCmd seam so the SBX-FR-051 digest read
// (`podman image inspect --format {{.Digest}} <image>`) returns
// testImageDigest; every other command defers to the wrapped
// seam. Auto-selected images pull unconditionally before the
// digest read, so the wrapped stub must still succeed for
// `podman pull` (the testOpts default and most stubs already do,
// via fall-through success cases).
func digestExec(next func(string, ...string) ([]byte, error)) func(string, ...string) ([]byte, error) {
	return func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) == 5 &&
			args[0] == "image" && args[1] == "inspect" &&
			args[2] == "--format" && args[3] == "{{.Digest}}" {
			return []byte(testImageDigest + "\n"), nil
		}
		return next(name, args...)
	}
}

// --- DetectPlatform tests ---

func TestDetectPlatform_MacOSArm64(t *testing.T) {
	opts := testOpts()
	// On macOS, probeUIDMapping calls ExecCmd with podman run.
	// On Linux, getenforce may be called. Allow both.
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		// Allow the UID mapping probe (podman run --rm ...).
		if name == "podman" && len(args) > 0 && args[0] == "run" {
			return []byte("1000\n"), nil
		}
		// Allow getenforce on Linux.
		if name == "getenforce" {
			return []byte("Disabled\n"), nil
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}

	p := DetectPlatform(opts)

	// On macOS (where tests run), SELinux is always false.
	if p.SELinux {
		t.Error("expected SELinux=false on macOS")
	}
	if p.OS == "" {
		t.Error("expected OS to be set")
	}
	if p.Arch == "" {
		t.Error("expected Arch to be set")
	}
}

func TestDetectPlatform_FedoraSELinux(t *testing.T) {
	// This test can only verify the logic path on Linux.
	// On macOS, DetectPlatform returns early before checking
	// SELinux. We test the SELinux detection logic directly.
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if path == "/etc/selinux/config" {
			return []byte("SELINUX=enforcing\nSELINUXTYPE=targeted\n"), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "getenforce" {
			return []byte("Enforcing\n"), nil
		}
		return nil, fmt.Errorf("unknown command")
	}

	p := DetectPlatform(opts)

	// On macOS test host, the function returns early before
	// checking SELinux. We verify the function doesn't crash.
	// The SELinux path is tested via the config builder tests.
	if p.OS == "linux" && !p.SELinux {
		t.Error("expected SELinux=true on Linux with enforcing config")
	}
}

func TestDetectPlatform_FedoraNoSELinux(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if path == "/etc/selinux/config" {
			return []byte("SELINUX=disabled\nSELINUXTYPE=targeted\n"), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "getenforce" {
			return []byte("Disabled\n"), nil
		}
		return nil, fmt.Errorf("unknown command")
	}

	p := DetectPlatform(opts)

	if p.SELinux {
		t.Error("expected SELinux=false when disabled")
	}
}

// --- config.go tests ---

func TestBuildRunArgs_Isolated(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)

	joined := strings.Join(args, " ")

	// Verify key flags are present.
	if !strings.Contains(joined, "--name uf-sandbox") {
		t.Errorf("expected --name uf-sandbox, got: %s", joined)
	}
	if !strings.Contains(joined, "-p 4096:4096") {
		t.Errorf("expected -p 4096:4096, got: %s", joined)
	}
	if !strings.Contains(joined, "--memory 8g") {
		t.Errorf("expected --memory 8g, got: %s", joined)
	}
	if !strings.Contains(joined, "--cpus 4") {
		t.Errorf("expected --cpus 4, got: %s", joined)
	}
	// Verify parent directory mounted with :ro for isolated mode.
	if !strings.Contains(joined, "/tmp:/workspace:ro") {
		t.Errorf("expected parent mount /tmp:/workspace:ro, got: %s", joined)
	}
	// Verify workdir set to project subdirectory.
	if !strings.Contains(joined, "--workdir /workspace/test-project") {
		t.Errorf("expected --workdir /workspace/test-project, got: %s", joined)
	}
	// Verify WORKSPACE env var set for entrypoint (FR-044).
	if !strings.Contains(joined, "WORKSPACE=/workspace/test-project") {
		t.Errorf("expected WORKSPACE=/workspace/test-project, got: %s", joined)
	}
	// Verify image is last argument.
	if args[len(args)-1] != DefaultImage {
		t.Errorf("expected image as last arg, got: %s", args[len(args)-1])
	}
}

func TestBuildRunArgs_Direct(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeDirect
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)

	joined := strings.Join(args, " ")

	// Verify parent directory mounted read-write (no :ro) for direct mode.
	if !strings.Contains(joined, "/tmp:/workspace") {
		t.Errorf("expected parent mount /tmp:/workspace, got: %s", joined)
	}
	if strings.Contains(joined, "/tmp:/workspace:ro") {
		t.Errorf("expected no :ro on parent mount for direct mode, got: %s", joined)
	}
	// Verify workdir set to project subdirectory.
	if !strings.Contains(joined, "--workdir /workspace/test-project") {
		t.Errorf("expected --workdir /workspace/test-project, got: %s", joined)
	}
	// Verify WORKSPACE env var set for entrypoint (FR-044).
	if !strings.Contains(joined, "WORKSPACE=/workspace/test-project") {
		t.Errorf("expected WORKSPACE=/workspace/test-project, got: %s", joined)
	}
}

func TestBuildVolumeMounts_NoParentFlag(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeDirect
	opts.NoParent = true

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	mounts := buildVolumeMounts(opts, platform)
	joined := strings.Join(mounts, " ")

	// With --no-parent, project dir mounted directly.
	if !strings.Contains(joined, "/tmp/test-project:/workspace") {
		t.Errorf("expected project-only mount, got: %s", joined)
	}
	// No parent mount.
	if strings.Contains(joined, "/tmp:/workspace") {
		t.Errorf("expected no parent mount with --no-parent, got: %s", joined)
	}
}

func TestBuildRunArgs_NoParentNoWorkdir(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeDirect
	opts.NoParent = true
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	// No --workdir when --no-parent is set.
	if strings.Contains(joined, "--workdir") {
		t.Errorf("expected no --workdir with --no-parent, got: %s", joined)
	}
	// No WORKSPACE env var when --no-parent is set (FR-044).
	if strings.Contains(joined, "WORKSPACE=") {
		t.Errorf("expected no WORKSPACE with --no-parent, got: %s", joined)
	}
}

func TestBuildVolumeMounts_RootFallback(t *testing.T) {
	opts := testOpts()
	opts.ProjectDir = "/myproject"
	opts.Mode = ModeDirect

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	mounts := buildVolumeMounts(opts, platform)
	joined := strings.Join(mounts, " ")

	// Parent of /myproject is /, should fall back to
	// project-only mount.
	if !strings.Contains(joined, "/myproject:/workspace") {
		t.Errorf("expected project-only mount for root parent, got: %s", joined)
	}
}

func TestBuildRunArgs_RootFallbackNoWorkdir(t *testing.T) {
	opts := testOpts()
	opts.ProjectDir = "/myproject"
	opts.Mode = ModeDirect
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	// No --workdir when parent is root (fallback).
	if strings.Contains(joined, "--workdir") {
		t.Errorf("expected no --workdir for root parent fallback, got: %s", joined)
	}
	// No WORKSPACE when parent is root (FR-044).
	if strings.Contains(joined, "WORKSPACE=") {
		t.Errorf("expected no WORKSPACE for root parent fallback, got: %s", joined)
	}
}

func TestBuildVolumeMounts_ParentMountSELinux(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated // SELinux + isolated = :ro,Z

	platform := PlatformConfig{OS: "linux", Arch: "amd64", SELinux: true}
	mounts := buildVolumeMounts(opts, platform)
	joined := strings.Join(mounts, " ")

	// Parent mount with isolated mode + SELinux: :ro,Z.
	if !strings.Contains(joined, "/tmp:/workspace:ro,Z") {
		t.Errorf("expected :ro,Z on parent mount with SELinux, got: %s", joined)
	}
}

func TestBuildRunArgs_SELinux(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "linux", Arch: "amd64", SELinux: true}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)

	joined := strings.Join(args, " ")

	// Verify :Z suffix on volume mount when SELinux is enforcing.
	if !strings.Contains(joined, ",Z") {
		t.Errorf("expected ,Z suffix for SELinux, got: %s", joined)
	}
}

func TestBuildRunArgs_CustomImage(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = "my-registry.io/custom-image:v2"
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)

	// Verify custom image is used.
	if args[len(args)-1] != "my-registry.io/custom-image:v2" {
		t.Errorf("expected custom image, got: %s", args[len(args)-1])
	}
}

func TestDefaultConfig_ImagePrecedence(t *testing.T) {
	// Test 1: Flag value takes precedence.
	opts := testOpts()
	opts.Image = "flag-image:latest"
	opts.Getenv = func(key string) string {
		if key == "UF_SANDBOX_IMAGE" {
			return "env-image:latest"
		}
		return ""
	}

	result := DefaultConfig(opts)
	if result.Image != "flag-image:latest" {
		t.Errorf("expected flag image, got: %s", result.Image)
	}

	// Test 2: Env var when no flag.
	opts.Image = ""
	result = DefaultConfig(opts)
	if result.Image != "env-image:latest" {
		t.Errorf("expected env image, got: %s", result.Image)
	}

	// Test 3: Default constant when neither flag nor env.
	opts.Getenv = func(key string) string { return "" }
	opts.Image = ""
	result = DefaultConfig(opts)
	if result.Image != DefaultImage {
		t.Errorf("expected default image, got: %s", result.Image)
	}
}

func TestDefaultConfig_MemoryAndCPUsPrecedence(t *testing.T) {
	// Flag values override defaults.
	opts := testOpts()
	opts.Memory = "16g"
	opts.CPUs = "8"

	result := DefaultConfig(opts)
	if result.Memory != "16g" {
		t.Errorf("expected 16g, got: %s", result.Memory)
	}
	if result.CPUs != "8" {
		t.Errorf("expected 8, got: %s", result.CPUs)
	}

	// Defaults when no flag.
	opts.Memory = ""
	opts.CPUs = ""
	result = DefaultConfig(opts)
	if result.Memory != DefaultMemory {
		t.Errorf("expected default memory, got: %s", result.Memory)
	}
	if result.CPUs != DefaultCPUs {
		t.Errorf("expected default cpus, got: %s", result.CPUs)
	}
}

func TestForwardedEnvVars(t *testing.T) {
	opts := testOpts()
	opts.Getenv = func(key string) string {
		switch key {
		case "ANTHROPIC_API_KEY":
			return "sk-ant-xxx"
		case "OPENAI_API_KEY":
			return "sk-xxx"
		case "ANTHROPIC_VERTEX_PROJECT_ID":
			return "my-gcp-project"
		case "CLAUDE_CODE_USE_VERTEX":
			return "1"
		default:
			return ""
		}
	}

	args := forwardedEnvVars(opts, false)
	joined := strings.Join(args, " ")

	// Verify present API keys are forwarded.
	if !strings.Contains(joined, "-e ANTHROPIC_API_KEY") {
		t.Errorf("expected ANTHROPIC_API_KEY, got: %s", joined)
	}
	if !strings.Contains(joined, "-e OPENAI_API_KEY") {
		t.Errorf("expected OPENAI_API_KEY, got: %s", joined)
	}
	// Verify Vertex-specific vars are forwarded.
	if !strings.Contains(joined, "-e ANTHROPIC_VERTEX_PROJECT_ID") {
		t.Errorf("expected ANTHROPIC_VERTEX_PROJECT_ID, got: %s", joined)
	}
	if !strings.Contains(joined, "-e CLAUDE_CODE_USE_VERTEX") {
		t.Errorf("expected CLAUDE_CODE_USE_VERTEX, got: %s", joined)
	}
	// Verify absent keys are NOT forwarded.
	if strings.Contains(joined, "GEMINI_API_KEY") {
		t.Errorf("expected no GEMINI_API_KEY (not set), got: %s", joined)
	}
	// Verify OLLAMA_HOST is always set.
	if !strings.Contains(joined, "OLLAMA_HOST=host.containers.internal:11434") {
		t.Errorf("expected OLLAMA_HOST override, got: %s", joined)
	}
}

// --- Start() tests ---

func TestStart_PodmanMissing(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		if name == "podman" || name == "devpod" {
			return "", fmt.Errorf("not found")
		}
		return "/usr/bin/" + name, nil
	}

	err := Start(opts)
	if err == nil {
		t.Fatal("expected error when podman is missing")
	}
	if !strings.Contains(err.Error(), "podman not found") {
		t.Errorf("expected podman install hint, got: %s", err.Error())
	}
}

func TestStart_AlreadyRunning(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "--version" {
				return []byte("podman version 5.0.0\n"), nil
			}
			if args[0] == "inspect" {
				return []byte("true"), nil
			}
		}
		return []byte(""), nil
	}

	err := Start(opts)
	if err == nil {
		t.Fatal("expected error when sandbox is already running")
	}
	if !strings.Contains(err.Error(), "already running") {
		t.Errorf("expected already running message, got: %s", err.Error())
	}
}

func TestStart_DetachMode(t *testing.T) {
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	interactiveCalled := false

	// podman volume inspect returns error (no persistent workspace).
	// podman inspect returns error (no container).
	// podman image exists returns error (need pull).
	// podman pull succeeds.
	// podman run succeeds.
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return nil, fmt.Errorf("image not found")
			case "pull":
				return []byte("pulled"), nil
			case "run":
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)
	opts.ExecInteractive = func(name string, args ...string) error {
		interactiveCalled = true
		return nil
	}

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if interactiveCalled {
		t.Error("ExecInteractive should NOT be called in detach mode")
	}
	out := stdout(opts)
	if !strings.Contains(out, "Sandbox started (detached)") {
		t.Errorf("expected detach message, got: %s", out)
	}
	if !strings.Contains(out, "http://localhost:4096") {
		t.Errorf("expected server URL, got: %s", out)
	}
}

func TestStart_IsolatedMount(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	if !strings.Contains(joined, ":ro") {
		t.Errorf("expected :ro for isolated mode, got: %s", joined)
	}
}

func TestStart_DirectMount(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeDirect
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	// Check project mount is read-write (no :ro on project path).
	if strings.Contains(joined, "/tmp/test-project:/workspace:ro") {
		t.Errorf("expected no :ro on project mount for direct mode, got: %s", joined)
	}
}

func TestStart_HealthTimeout(t *testing.T) {
	opts := testOpts()
	opts.Detach = true
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return []byte(""), nil // image exists
			case "run":
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// HTTPGet always fails — simulates timeout.
	opts.HTTPGet = func(url string) (int, error) {
		return 0, fmt.Errorf("connection refused")
	}

	// Use a very short timeout to avoid slow tests.
	// We test waitForHealth directly with a short timeout.
	err := waitForHealth(opts, 100*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected timeout message, got: %s", err.Error())
	}
}

func TestStart_DeadContainerCleanup(t *testing.T) {
	rmCalled := false
	runCalled := false

	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				if len(args) > 1 && args[1] == "--format" {
					// isContainerRunning: container exists but not running.
					return []byte("false"), nil
				}
				// isContainerExists: container exists.
				return []byte("{}"), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			case "image":
				return []byte(""), nil // image exists
			case "run":
				runCalled = true
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rmCalled {
		t.Error("expected podman rm to be called for dead container cleanup")
	}
	if !runCalled {
		t.Error("expected podman run to be called after cleanup")
	}
}

func TestStart_HappyPathWithAttach(t *testing.T) {
	attachCalled := false
	attachArgs := []string{}

	opts := testOpts()
	opts.Detach = false
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return []byte(""), nil // image exists
			case "run":
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	opts.ExecInteractive = func(name string, args ...string) error {
		attachCalled = true
		attachArgs = append(attachArgs, name)
		attachArgs = append(attachArgs, args...)
		return nil
	}

	// Pre-attach mismatch guard seams (task 3.4): the host reports
	// opencode 2.0.1 and the health endpoint reports the same major,
	// so the guard passes and the attach runs. A v2 host constructs
	// the v2 client form — the global `--server <url>` flag — because
	// v2 removed the `attach` subcommand (SBX-FR-048, task 6.6 case).
	opts.ExecCmd = hostVersionExec("opencode 2.0.1\n", opts.ExecCmd)
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, `{"version":"2.0.1"}`)

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !attachCalled {
		t.Error("expected ExecInteractive to be called for TUI attach")
	}
	if len(attachArgs) < 3 {
		t.Fatalf("expected at least 3 attach args, got: %v", attachArgs)
	}
	if attachArgs[0] != "opencode" {
		t.Errorf("expected opencode command, got: %s", attachArgs[0])
	}
	if attachArgs[1] != "--server" {
		t.Errorf("expected v2 --server flag, got: %s", attachArgs[1])
	}
	if attachArgs[2] != "http://localhost:4096" {
		t.Errorf("expected server URL, got: %s", attachArgs[2])
	}
}

// --- Stop() tests ---

func TestStop_RunningContainer(t *testing.T) {
	stopCalled := false
	rmCalled := false

	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "inspect":
				return []byte("{}"), nil // container exists
			case "stop":
				stopCalled = true
				return []byte(""), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}

	err := Stop(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stopCalled {
		t.Error("expected podman stop to be called")
	}
	if !rmCalled {
		t.Error("expected podman rm to be called")
	}
	if !strings.Contains(stdout(opts), "Sandbox stopped") {
		t.Errorf("expected stopped message, got: %s", stdout(opts))
	}
}

func TestStop_NoContainer(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "inspect" {
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	err := Stop(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout(opts), "No sandbox to stop") {
		t.Errorf("expected no sandbox message, got: %s", stdout(opts))
	}
}

// --- Attach() tests ---

func TestAttach_NoContainer(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "inspect" {
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	err := Attach(opts)
	if err == nil {
		t.Fatal("expected error when no container running")
	}
	if !strings.Contains(err.Error(), "no sandbox running") {
		t.Errorf("expected no sandbox message, got: %s", err.Error())
	}
}

func TestAttach_OpenCodeMissing(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		if name == "opencode" {
			return "", fmt.Errorf("not found")
		}
		return "/usr/bin/" + name, nil
	}

	err := Attach(opts)
	if err == nil {
		t.Fatal("expected error when opencode is missing")
	}
	if !strings.Contains(err.Error(), "opencode not found") {
		t.Errorf("expected opencode install hint, got: %s", err.Error())
	}
}

// --- Extract() tests ---

func TestExtract_NoChanges(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "inspect":
				if len(args) > 1 && args[1] == "--format" {
					return []byte("true"), nil // container running
				}
				return []byte("{}"), nil
			case "exec":
				// git log returns empty (no commits).
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}

	err := Extract(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout(opts), "No changes to extract") {
		t.Errorf("expected no changes message, got: %s", stdout(opts))
	}
}

func TestExtract_UserDeclines(t *testing.T) {
	opts := testOpts()
	opts.Stdin = strings.NewReader("n\n")
	gitAmCalled := false

	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "inspect":
				if len(args) > 1 && args[1] == "--format" {
					return []byte("true"), nil
				}
				return []byte("{}"), nil
			case "exec":
				// Check if this is the log command or format-patch.
				for _, a := range args {
					if a == "log" {
						return []byte("abc1234 First commit\ndef5678 Second commit\n"), nil
					}
					if a == "format-patch" {
						return []byte("From abc1234...\n---\npatch content\n"), nil
					}
				}
				return []byte(""), nil
			}
		}
		if name == "git" && len(args) > 0 && args[0] == "am" {
			gitAmCalled = true
			return []byte(""), nil
		}
		return []byte(""), nil
	}

	err := Extract(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gitAmCalled {
		t.Error("git am should NOT be called when user declines")
	}
	if !strings.Contains(stdout(opts), "Patch not applied") {
		t.Errorf("expected decline message, got: %s", stdout(opts))
	}
}

func TestExtract_DirectModeWarning(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeDirect

	err := Extract(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout(opts), "direct mode") {
		t.Errorf("expected direct mode message, got: %s", stdout(opts))
	}
}

func TestExtract_NoContainer(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "inspect" {
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	err := Extract(opts)
	if err == nil {
		t.Fatal("expected error when no container running")
	}
	if !strings.Contains(err.Error(), "no sandbox running") {
		t.Errorf("expected no sandbox message, got: %s", err.Error())
	}
}

func TestExtract_HappyPathWithYes(t *testing.T) {
	gitAmCalled := false
	gitAmFile := ""

	opts := testOpts()
	opts.Yes = true
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "inspect":
				if len(args) > 1 && args[1] == "--format" {
					return []byte("true"), nil
				}
				return []byte("{}"), nil
			case "exec":
				for _, a := range args {
					if a == "log" {
						return []byte("abc1234 First commit\n"), nil
					}
					if a == "format-patch" {
						return []byte("From abc1234...\n---\npatch content\n"), nil
					}
				}
				return []byte(""), nil
			}
		}
		if name == "git" && len(args) > 0 && args[0] == "am" {
			gitAmCalled = true
			if len(args) > 1 {
				gitAmFile = args[1]
			}
			return []byte("Applying: First commit\n"), nil
		}
		return []byte(""), nil
	}

	err := Extract(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !gitAmCalled {
		t.Error("expected git am to be called")
	}
	if gitAmFile == "" {
		t.Error("expected git am to receive a patch file path")
	}
	out := stdout(opts)
	if !strings.Contains(out, "Patch applied successfully") {
		t.Errorf("expected success message, got: %s", out)
	}
	if !strings.Contains(out, "1 commits") {
		t.Errorf("expected commit count, got: %s", out)
	}
}

// --- Status() tests ---

func TestStatus_Running(t *testing.T) {
	inspectJSON := []podmanInspect{{
		ID:        "abc123def456789012345678",
		Name:      "uf-sandbox",
		ImageName: "quay.io/unbound-force/opencode-dev:latest",
		State: struct {
			Running   bool   `json:"Running"`
			StartedAt string `json:"StartedAt"`
			ExitCode  int    `json:"ExitCode"`
		}{
			Running:   true,
			StartedAt: "2026-04-12T10:00:00Z",
			ExitCode:  0,
		},
		Mounts: []struct {
			Source      string `json:"Source"`
			Destination string `json:"Destination"`
			RW          bool   `json:"RW"`
		}{
			{Source: "/home/dev/project", Destination: "/workspace", RW: false},
		},
	}}
	data, _ := json.Marshal(inspectJSON)

	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "inspect" {
			return data, nil
		}
		// SBX-FR-049: Status discovers the published host port of
		// a running container; a non-default mapping must reach the
		// reported URL.
		if name == "podman" && len(args) > 0 && args[0] == "port" {
			return []byte("0.0.0.0:4097\n"), nil
		}
		return []byte(""), nil
	}

	status, err := Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !status.Running {
		t.Error("expected Running=true")
	}
	if status.Name != "uf-sandbox" {
		t.Errorf("expected name uf-sandbox, got: %s", status.Name)
	}
	if status.ID != "abc123def456" {
		t.Errorf("expected short ID abc123def456, got: %s", status.ID)
	}
	if status.Image != "quay.io/unbound-force/opencode-dev:latest" {
		t.Errorf("expected default image, got: %s", status.Image)
	}
	if status.Mode != ModeIsolated {
		t.Errorf("expected isolated mode (RW=false), got: %s", status.Mode)
	}
	if status.ProjectDir != "/home/dev/project" {
		t.Errorf("expected project dir, got: %s", status.ProjectDir)
	}
	if status.ExitCode != -1 {
		t.Errorf("expected ExitCode=-1 for running, got: %d", status.ExitCode)
	}
	if status.ServerURL != "http://localhost:4097" {
		t.Errorf("expected the discovered port in the server URL, got: %s", status.ServerURL)
	}
}

func TestStatus_Stopped(t *testing.T) {
	inspectJSON := []podmanInspect{{
		ID:        "abc123def456789012345678",
		Name:      "uf-sandbox",
		ImageName: "quay.io/unbound-force/opencode-dev:latest",
		State: struct {
			Running   bool   `json:"Running"`
			StartedAt string `json:"StartedAt"`
			ExitCode  int    `json:"ExitCode"`
		}{
			Running:  false,
			ExitCode: 137,
		},
		Mounts: []struct {
			Source      string `json:"Source"`
			Destination string `json:"Destination"`
			RW          bool   `json:"RW"`
		}{
			{Source: "/home/dev/project", Destination: "/workspace", RW: true},
		},
	}}
	data, _ := json.Marshal(inspectJSON)

	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "inspect" {
			return data, nil
		}
		return []byte(""), nil
	}

	status, err := Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.Running {
		t.Error("expected Running=false")
	}
	if status.ExitCode != 137 {
		t.Errorf("expected ExitCode=137, got: %d", status.ExitCode)
	}
	if status.Mode != ModeDirect {
		t.Errorf("expected direct mode (RW=true), got: %s", status.Mode)
	}
}

func TestStatus_NoContainer(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "inspect" {
			return nil, fmt.Errorf("no such container")
		}
		return []byte(""), nil
	}

	status, err := Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.Running {
		t.Error("expected Running=false when no container")
	}
}

// --- Health check tests ---

func TestWaitForHealth_ImmediateSuccess(t *testing.T) {
	opts := testOpts()
	opts.HTTPGet = func(url string) (int, error) {
		return 200, nil
	}

	err := waitForHealth(opts, 5*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWaitForHealth_DelayedSuccess(t *testing.T) {
	callCount := 0
	opts := testOpts()
	opts.HTTPGet = func(url string) (int, error) {
		callCount++
		if callCount < 3 {
			return 0, fmt.Errorf("connection refused")
		}
		return 200, nil
	}

	err := waitForHealth(opts, 30*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if callCount < 3 {
		t.Errorf("expected at least 3 calls, got: %d", callCount)
	}
}

func TestWaitForHealth_Timeout(t *testing.T) {
	opts := testOpts()
	opts.HTTPGet = func(url string) (int, error) {
		return 0, fmt.Errorf("connection refused")
	}

	err := waitForHealth(opts, 100*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected timeout message, got: %s", err.Error())
	}
}

// --- isContainerRunning tests ---

func TestIsContainerRunning_Running(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("true\n"), nil
	}

	running, err := isContainerRunning(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !running {
		t.Error("expected running=true")
	}
}

func TestIsContainerRunning_NotRunning(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("false\n"), nil
	}

	running, err := isContainerRunning(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if running {
		t.Error("expected running=false")
	}
}

func TestIsContainerRunning_NoContainer(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return nil, fmt.Errorf("no such container")
	}

	running, err := isContainerRunning(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if running {
		t.Error("expected running=false when no container")
	}
}

// --- FormatStatus tests ---

func TestFormatStatus_Running(t *testing.T) {
	var buf bytes.Buffer
	FormatStatus(&buf, ContainerStatus{
		Running:    true,
		Name:       "uf-sandbox",
		ID:         "abc123def456",
		Image:      DefaultImage,
		Mode:       ModeIsolated,
		ProjectDir: "/home/dev/project",
		ServerURL:  "http://localhost:4096",
		StartedAt:  "2026-04-12T10:00:00Z",
	})

	out := buf.String()
	if !strings.Contains(out, "Sandbox Status") {
		t.Errorf("expected status header, got: %s", out)
	}
	if !strings.Contains(out, "uf-sandbox") {
		t.Errorf("expected container name, got: %s", out)
	}
	if !strings.Contains(out, "isolated") {
		t.Errorf("expected mode, got: %s", out)
	}
}

func TestFormatStatus_NotRunning(t *testing.T) {
	var buf bytes.Buffer
	FormatStatus(&buf, ContainerStatus{Running: false})

	out := buf.String()
	if !strings.Contains(out, "No sandbox running") {
		t.Errorf("expected no sandbox message, got: %s", out)
	}
}

// --- isYes tests ---

func TestIsYes(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"y", true},
		{"Y", true},
		{"yes", true},
		{"YES", true},
		{"Yes", true},
		{"n", false},
		{"no", false},
		{"", false},
		{"maybe", false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := isYes(tt.input); got != tt.want {
				t.Errorf("isYes(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

// ============================================================
// Spec 029: Backend Interface + Persistent Workspace Tests
// ============================================================

// --- projectName tests ---

func TestProjectName_Simple(t *testing.T) {
	got := projectName("/home/dev/my-project")
	if got != "my-project" {
		t.Errorf("expected my-project, got: %s", got)
	}
}

func TestProjectName_SpecialChars(t *testing.T) {
	got := projectName("/home/dev/My Project (v2)")
	want := "my-project--v2-"
	// Sanitize: lowercase, special chars → hyphens, trim trailing hyphens.
	if got != "my-project--v2" {
		t.Errorf("expected sanitized name without trailing hyphens, got: %s (want prefix of %s)", got, want)
	}
}

func TestProjectName_Empty(t *testing.T) {
	got := projectName("/")
	if got != "default" {
		t.Errorf("expected default, got: %s", got)
	}
}

// --- LoadConfig tests ---

func TestLoadConfig_HappyPath(t *testing.T) {
	yamlContent := `
backend: podman
ollama:
  host: http://ollama.internal:11434
demo_ports:
  - 3000
  - 8080
`
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		return []byte(yamlContent), nil
	}

	cfg, err := LoadConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Backend != "podman" {
		t.Errorf("expected backend podman, got: %s", cfg.Backend)
	}
	if cfg.Ollama.Host != "http://ollama.internal:11434" {
		t.Errorf("expected ollama host, got: %s", cfg.Ollama.Host)
	}
	if len(cfg.DemoPorts) != 2 || cfg.DemoPorts[0] != 3000 || cfg.DemoPorts[1] != 8080 {
		t.Errorf("expected demo ports [3000, 8080], got: %v", cfg.DemoPorts)
	}
}

func TestLoadConfig_Missing(t *testing.T) {
	opts := testOpts()
	// ReadFile returns error by default (file not found).

	cfg, err := LoadConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should return zero-value defaults.
	if cfg.Backend != "" {
		t.Errorf("expected empty backend, got: %s", cfg.Backend)
	}
}

func TestLoadConfig_EnvOverride(t *testing.T) {
	yamlContent := `
backend: podman
`
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		return []byte(yamlContent), nil
	}
	opts.Getenv = func(key string) string {
		switch key {
		case "UF_SANDBOX_BACKEND":
			return "podman"
		case "UF_OLLAMA_HOST":
			return "http://custom-ollama:11434"
		}
		return ""
	}

	cfg, err := LoadConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Env var should override config file.
	if cfg.Backend != "podman" {
		t.Errorf("expected env backend override, got: %s", cfg.Backend)
	}
	if cfg.Ollama.Host != "http://custom-ollama:11434" {
		t.Errorf("expected env ollama host override, got: %s", cfg.Ollama.Host)
	}
}

// --- ResolveBackend tests ---

func TestResolveBackend_AutoPodman(t *testing.T) {
	opts := testOpts()
	// Default testOpts: auto-detect returns Podman.

	backend, err := ResolveBackend(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backend.Name() != BackendPodman {
		t.Errorf("expected podman backend, got: %s", backend.Name())
	}
}

func TestResolveBackend_ExplicitPodman(t *testing.T) {
	opts := testOpts()
	opts.BackendName = BackendPodman

	backend, err := ResolveBackend(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backend.Name() != BackendPodman {
		t.Errorf("expected podman backend, got: %s", backend.Name())
	}
}

func TestResolveBackend_CheMigrationError(t *testing.T) {
	opts := testOpts()
	opts.BackendName = "che"

	_, err := ResolveBackend(opts)
	if err == nil {
		t.Fatal("expected error for che backend")
	}
	if !strings.Contains(err.Error(), "che backend removed") {
		t.Errorf("expected migration error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "devpod") {
		t.Errorf("expected devpod suggestion, got: %s", err.Error())
	}
}

func TestResolveBackend_UnknownBackend(t *testing.T) {
	opts := testOpts()
	opts.BackendName = "docker"

	_, err := ResolveBackend(opts)
	if err == nil {
		t.Fatal("expected error for unknown backend")
	}
	if !strings.Contains(err.Error(), "unknown backend") {
		t.Errorf("expected unknown backend message, got: %s", err.Error())
	}
}

// --- PodmanBackend tests ---

func TestPodmanCreate_HappyPath(t *testing.T) {
	var commands []string
	opts := testOpts()
	opts.Detach = true
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		cmd := name + " " + strings.Join(args, " ")
		commands = append(commands, cmd)
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				return []byte("volume-created"), nil
			case "run":
				return []byte("container-id"), nil
			case "cp":
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the sequence: volume create, run, cp.
	hasVolumeCreate := false
	hasRun := false
	hasCp := false
	for _, cmd := range commands {
		if strings.Contains(cmd, "volume create") {
			hasVolumeCreate = true
		}
		if strings.Contains(cmd, "podman run") {
			hasRun = true
		}
		if strings.Contains(cmd, "podman cp") {
			hasCp = true
		}
	}
	if !hasVolumeCreate {
		t.Error("expected podman volume create")
	}
	if !hasRun {
		t.Error("expected podman run")
	}
	if !hasCp {
		t.Error("expected podman cp")
	}
}

func TestPodmanCreate_AlreadyExists(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "volume" && args[1] == "inspect" {
			return []byte("{}"), nil // volume exists
		}
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when workspace already exists")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("expected already exists message, got: %s", err.Error())
	}
}

func TestPodmanCreate_VolumeCreateFails(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			if args[1] == "inspect" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[1] == "create" {
				return []byte("permission denied"), fmt.Errorf("exit 1")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when volume create fails")
	}
	if !strings.Contains(err.Error(), "failed to create volume") {
		t.Errorf("expected volume create error, got: %s", err.Error())
	}
}

func TestPodmanCreate_WithDemoPorts(t *testing.T) {
	var runArgs string
	opts := testOpts()
	opts.DemoPorts = []int{3000, 8080}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				return []byte(""), nil
			case "run":
				runArgs = strings.Join(args, " ")
				return []byte("container-id"), nil
			case "port":
				// SBX-FR-049: the non-detach Create attaches, and
				// Attach discovers the published port.
				return []byte("0.0.0.0:4096\n"), nil
			case "cp":
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	// Pre-attach mismatch guard seams (task 3.4): Create attaches
	// after provisioning, so the wrapped seam answers the host
	// `opencode --version` read and the health stub the server
	// major — matching majors let the attach run.
	opts.ExecCmd = hostVersionExec("opencode 2.0.1\n", opts.ExecCmd)
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, `{"version":"2.0.1"}`)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(runArgs, "-p 3000:3000") {
		t.Errorf("expected -p 3000:3000, got: %s", runArgs)
	}
	if !strings.Contains(runArgs, "-p 8080:8080") {
		t.Errorf("expected -p 8080:8080, got: %s", runArgs)
	}
}

func TestPodmanStart_PersistentResume(t *testing.T) {
	startCalled := false
	opts := testOpts()
	opts.Detach = true
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return []byte("{}"), nil // volume exists
			case "inspect":
				return []byte("{}"), nil // container exists
			case "start":
				startCalled = true
				return []byte(""), nil
			case "port":
				// SBX-FR-049: Start discovers the resumed
				// container's published port before the health
				// check.
				return []byte("0.0.0.0:4096\n"), nil
			}
		}
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	err := b.Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !startCalled {
		t.Error("expected podman start to be called")
	}
}

func TestPodmanStart_EphemeralFallback(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "inspect" {
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	err := b.Start(opts)
	if err == nil {
		t.Fatal("expected error when no persistent workspace")
	}
	if !strings.Contains(err.Error(), "no persistent workspace") {
		t.Errorf("expected no persistent workspace message, got: %s", err.Error())
	}
}

func TestPodmanStop_PersistentPreservesVolume(t *testing.T) {
	stopCalled := false
	rmCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return []byte("{}"), nil // volume exists
			case "inspect":
				return []byte("{}"), nil // container exists
			case "stop":
				stopCalled = true
				return []byte(""), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	err := b.Stop(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stopCalled {
		t.Error("expected podman stop to be called")
	}
	if rmCalled {
		t.Error("expected podman rm NOT to be called (persistent mode)")
	}
	if !strings.Contains(stdout(opts), "state preserved") {
		t.Errorf("expected state preserved message, got: %s", stdout(opts))
	}
}

func TestPodmanStop_EphemeralRemoves(t *testing.T) {
	// This tests the top-level Stop() in ephemeral mode.
	stopCalled := false
	rmCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "inspect":
				return []byte("{}"), nil // container exists
			case "stop":
				stopCalled = true
				return []byte(""), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}

	err := Stop(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stopCalled {
		t.Error("expected podman stop to be called")
	}
	if !rmCalled {
		t.Error("expected podman rm to be called (ephemeral mode)")
	}
}

func TestPodmanDestroy_HappyPath(t *testing.T) {
	var commands []string
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		cmd := name + " " + strings.Join(args, " ")
		commands = append(commands, cmd)
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	err := b.Destroy(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hasRm := false
	hasVolumeRm := false
	for _, cmd := range commands {
		if strings.Contains(cmd, "podman rm") {
			hasRm = true
		}
		if strings.Contains(cmd, "volume rm") {
			hasVolumeRm = true
		}
	}
	if !hasRm {
		t.Error("expected podman rm")
	}
	if !hasVolumeRm {
		t.Error("expected podman volume rm")
	}
	if !strings.Contains(stdout(opts), "Sandbox destroyed") {
		t.Errorf("expected destroyed message, got: %s", stdout(opts))
	}
}

func TestPodmanDestroy_NoWorkspace(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		// All commands return error (nothing exists).
		return nil, fmt.Errorf("not found")
	}

	b := &PodmanBackend{}
	err := b.Destroy(opts)
	// Destroy is idempotent — no error even when nothing exists.
	if err != nil {
		t.Fatalf("expected no error (idempotent), got: %v", err)
	}
}

func TestPodmanDestroy_RunningWorkspace(t *testing.T) {
	stopCalled := false
	rmCalled := false
	volumeRmCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "stop":
				stopCalled = true
				return []byte(""), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			case "volume":
				if args[1] == "rm" {
					volumeRmCalled = true
				}
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	err := b.Destroy(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stopCalled {
		t.Error("expected podman stop before destroy")
	}
	if !rmCalled {
		t.Error("expected podman rm")
	}
	if !volumeRmCalled {
		t.Error("expected podman volume rm")
	}
}

func TestPodmanStatus_PersistentRunning(t *testing.T) {
	inspectJSON := []podmanInspect{{
		ID:        "abc123def456789012345678",
		Name:      "uf-sandbox-test-project",
		ImageName: DefaultImage,
		State: struct {
			Running   bool   `json:"Running"`
			StartedAt string `json:"StartedAt"`
			ExitCode  int    `json:"ExitCode"`
		}{
			Running:   true,
			StartedAt: "2026-04-13T10:00:00Z",
		},
		Mounts: nil,
	}}
	data, _ := json.Marshal(inspectJSON)

	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" && args[1] == "inspect" {
				return []byte("{}"), nil // volume exists
			}
			if args[0] == "inspect" {
				return data, nil
			}
			if args[0] == "port" {
				// SBX-FR-049: Status reports the discovered port
				// of a running workspace, not the default.
				return []byte("0.0.0.0:4097\n"), nil
			}
		}
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	ws, err := b.Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ws.Exists {
		t.Error("expected Exists=true")
	}
	if !ws.Running {
		t.Error("expected Running=true")
	}
	if !ws.Persistent {
		t.Error("expected Persistent=true")
	}
	if ws.Backend != BackendPodman {
		t.Errorf("expected podman backend, got: %s", ws.Backend)
	}
	if ws.ID != "abc123def456" {
		t.Errorf("expected short ID, got: %s", ws.ID)
	}
	if ws.ServerURL != "http://localhost:4097" {
		t.Errorf("expected the discovered port in the server URL, got: %s", ws.ServerURL)
	}
}

func TestPodmanStatus_PersistentStopped(t *testing.T) {
	inspectJSON := []podmanInspect{{
		ID:        "abc123def456789012345678",
		Name:      "uf-sandbox-test-project",
		ImageName: DefaultImage,
		State: struct {
			Running   bool   `json:"Running"`
			StartedAt string `json:"StartedAt"`
			ExitCode  int    `json:"ExitCode"`
		}{
			Running:  false,
			ExitCode: 0,
		},
		Mounts: nil,
	}}
	data, _ := json.Marshal(inspectJSON)

	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" && args[1] == "inspect" {
				return []byte("{}"), nil
			}
			if args[0] == "inspect" {
				return data, nil
			}
		}
		return []byte(""), nil
	}

	b := &PodmanBackend{}
	ws, err := b.Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ws.Exists {
		t.Error("expected Exists=true")
	}
	if ws.Running {
		t.Error("expected Running=false")
	}
	if ws.ExitCode != 0 {
		t.Errorf("expected ExitCode=0, got: %d", ws.ExitCode)
	}
}

// --- FormatWorkspaceStatus tests ---

func TestFormatWorkspaceStatus_Podman(t *testing.T) {
	var buf bytes.Buffer
	FormatWorkspaceStatus(&buf, WorkspaceStatus{
		Exists:     true,
		Running:    true,
		Backend:    BackendPodman,
		Name:       "uf-sandbox-myproject",
		Image:      DefaultImage,
		Mode:       ModeIsolated,
		ProjectDir: "/home/dev/myproject",
		ServerURL:  "http://localhost:4096",
		StartedAt:  "2026-04-13T10:00:00Z",
		Persistent: true,
	})

	out := buf.String()
	if !strings.Contains(out, "Sandbox Status") {
		t.Errorf("expected status header, got: %s", out)
	}
	if !strings.Contains(out, "uf-sandbox-myproject") {
		t.Errorf("expected workspace name, got: %s", out)
	}
	if !strings.Contains(out, "persistent") {
		t.Errorf("expected persistent label, got: %s", out)
	}
	if !strings.Contains(out, "running") {
		t.Errorf("expected running state, got: %s", out)
	}
}

func TestFormatWorkspaceStatus_WithDemoEndpoints(t *testing.T) {
	var buf bytes.Buffer
	FormatWorkspaceStatus(&buf, WorkspaceStatus{
		Exists:  true,
		Running: true,
		Name:    "uf-sandbox-myproject",
		Mode:    ModeIsolated,
		DemoEndpoints: []DemoEndpoint{
			{Name: "demo-web", Port: 3000, URL: "http://localhost:3000", Protocol: "http"},
			{Name: "demo-api", Port: 8080, URL: "http://localhost:8080", Protocol: "http"},
		},
		Persistent: true,
	})

	out := buf.String()
	if !strings.Contains(out, "demo-web") {
		t.Errorf("expected demo-web endpoint, got: %s", out)
	}
	if !strings.Contains(out, "demo-api") {
		t.Errorf("expected demo-api endpoint, got: %s", out)
	}
	if !strings.Contains(out, "http://localhost:3000") {
		t.Errorf("expected port 3000 URL, got: %s", out)
	}
}

func TestFormatWorkspaceStatus_NoWorkspace(t *testing.T) {
	var buf bytes.Buffer
	FormatWorkspaceStatus(&buf, WorkspaceStatus{Exists: false})

	out := buf.String()
	if !strings.Contains(out, "No sandbox workspace found") {
		t.Errorf("expected no workspace message, got: %s", out)
	}
}

// --- Backward compatibility tests ---

func TestStart_EphemeralMode(t *testing.T) {
	// Verify that `uf sandbox start` without prior `create`
	// uses ephemeral mode (Spec 028 behavior).
	runCalled := false
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return []byte(""), nil
			case "run":
				runCalled = true
				// Verify ephemeral container name.
				for _, a := range args {
					if a == ContainerName {
						return []byte("container-id"), nil
					}
				}
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !runCalled {
		t.Error("expected podman run for ephemeral mode")
	}
}

func TestStop_EphemeralMode(t *testing.T) {
	// Verify that `uf sandbox stop` in ephemeral mode
	// removes the container (Spec 028 behavior).
	rmCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "inspect":
				return []byte("{}"), nil
			case "stop":
				return []byte(""), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}

	err := Stop(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rmCalled {
		t.Error("expected podman rm in ephemeral mode")
	}
}

func TestAttach_Unchanged(t *testing.T) {
	// Verify attach works with both persistent and ephemeral.
	attachCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "inspect" {
			return []byte("true"), nil // container running
		}
		if name == "podman" && len(args) > 0 && args[0] == "port" {
			// SBX-FR-049: Attach discovers the published port.
			return []byte("0.0.0.0:4096\n"), nil
		}
		return []byte(""), nil
	}
	opts.ExecInteractive = func(name string, args ...string) error {
		attachCalled = true
		return nil
	}

	// Pre-attach mismatch guard seams (task 3.4): the host reports
	// opencode 2.0.1 and the health endpoint reports the same
	// major, so the guard passes and the attach runs.
	opts.ExecCmd = hostVersionExec("opencode 2.0.1\n", opts.ExecCmd)
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, `{"version":"2.0.1"}`)

	err := Attach(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !attachCalled {
		t.Error("expected attach to be called")
	}
}

func TestExtract_Unchanged(t *testing.T) {
	// Verify extract works in ephemeral mode.
	opts := testOpts()
	opts.Mode = ModeDirect
	err := Extract(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout(opts), "direct mode") {
		t.Errorf("expected direct mode message, got: %s", stdout(opts))
	}
}

func TestStatus_EphemeralFallback(t *testing.T) {
	// Verify status shows Spec 028 format for ephemeral.
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "inspect" {
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	status, err := Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.Running {
		t.Error("expected Running=false for no container")
	}
}

// --- Git sync tests ---

func TestSetupGitSync_PodmanBackend(t *testing.T) {
	var commands []string
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		cmd := name + " " + strings.Join(args, " ")
		commands = append(commands, cmd)
		if name == "git" {
			for _, a := range args {
				if a == "rev-parse" {
					return []byte("main\n"), nil
				}
				if a == "get-url" {
					return []byte("https://github.com/org/repo.git\n"), nil
				}
			}
		}
		return []byte(""), nil
	}

	err := setupGitSync(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hasSetURL := false
	hasCheckout := false
	for _, cmd := range commands {
		if strings.Contains(cmd, "set-url") {
			hasSetURL = true
		}
		if strings.Contains(cmd, "checkout") {
			hasCheckout = true
		}
	}
	if !hasSetURL {
		t.Error("expected git remote set-url")
	}
	if !hasCheckout {
		t.Error("expected git checkout")
	}
}

func TestCheckGitSync_Clean(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "exec" {
			for _, a := range args {
				if a == "status" {
					return []byte(""), nil // clean
				}
				if a == "pull" {
					return []byte("Already up to date.\n"), nil
				}
			}
		}
		return []byte(""), nil
	}

	err := checkGitSync(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckGitSync_Diverged(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "exec" {
			for _, a := range args {
				if a == "status" {
					return []byte(""), nil // clean
				}
				if a == "pull" {
					return nil, fmt.Errorf("fatal: Not possible to fast-forward")
				}
			}
		}
		return []byte(""), nil
	}

	err := checkGitSync(opts)
	if err == nil {
		t.Fatal("expected error when diverged")
	}
	if !strings.Contains(err.Error(), "diverged") {
		t.Errorf("expected diverged message, got: %s", err.Error())
	}
}

func TestExtract_PersistentWorkspaceEarlyReturn(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			return []byte("{}"), nil // volume exists → persistent
		}
		return []byte(""), nil
	}

	err := Extract(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := stdout(opts)
	if !strings.Contains(out, "persistent workspace") {
		t.Errorf("expected persistent workspace message, got: %s", out)
	}
	if !strings.Contains(out, "git push") {
		t.Errorf("expected git push suggestion, got: %s", out)
	}
}

// --- Create/Destroy dispatch tests ---

func TestCreate_DispatchPodman(t *testing.T) {
	opts := testOpts()
	opts.Detach = true
	opts.BackendName = BackendPodman
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				return []byte(""), nil
			case "run":
				return []byte("container-id"), nil
			case "cp":
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := stdout(opts)
	if !strings.Contains(out, "Sandbox created (detached)") {
		t.Errorf("expected detached message, got: %s", out)
	}
}

func TestDestroy_DispatchPodman(t *testing.T) {
	opts := testOpts()
	opts.BackendName = BackendPodman
	err := Destroy(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout(opts), "Sandbox destroyed") {
		t.Errorf("expected destroyed message, got: %s", stdout(opts))
	}
}

func TestWorkspaceStatusCheck_NoPersistent(t *testing.T) {
	opts := testOpts()
	// Default testOpts has no persistent workspace.
	ws, err := WorkspaceStatusCheck(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ws.Exists {
		t.Error("expected Exists=false when no persistent workspace")
	}
}

func TestWorkspaceStatusCheck_Persistent(t *testing.T) {
	inspectJSON := []podmanInspect{{
		ID:        "abc123def456789012345678",
		Name:      "uf-sandbox-test-project",
		ImageName: DefaultImage,
		State: struct {
			Running   bool   `json:"Running"`
			StartedAt string `json:"StartedAt"`
			ExitCode  int    `json:"ExitCode"`
		}{Running: true},
		Mounts: nil,
	}}
	data, _ := json.Marshal(inspectJSON)

	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return []byte("{}"), nil // volume exists
			}
			if args[0] == "inspect" {
				return data, nil
			}
			if args[0] == "port" {
				// SBX-FR-049: the running workspace's published
				// port is discovered from Podman.
				return []byte("0.0.0.0:4096\n"), nil
			}
		}
		return []byte(""), nil
	}

	ws, err := WorkspaceStatusCheck(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ws.Exists {
		t.Error("expected Exists=true")
	}
	if !ws.Running {
		t.Error("expected Running=true")
	}
}

// --- mergeDemoPorts tests ---

func TestMergeDemoPorts_Dedup(t *testing.T) {
	result := mergeDemoPorts([]int{3000, 8080}, []int{8080, 9090})
	if len(result) != 3 {
		t.Errorf("expected 3 ports, got: %d (%v)", len(result), result)
	}
}

// ============================================================
// Spec 033: Gateway Integration Tests (T070-T081)
// ============================================================

// --- gatewayHealthCheck tests (T070) ---

func TestGatewayHealthCheck_Success(t *testing.T) {
	httpGet := func(url string) (int, error) {
		return 200, nil
	}

	if !gatewayHealthCheck(httpGet, 53147) {
		t.Error("expected true when health returns 200")
	}
}

func TestGatewayHealthCheck_Failure(t *testing.T) {
	httpGet := func(url string) (int, error) {
		return 0, fmt.Errorf("connection refused")
	}

	if gatewayHealthCheck(httpGet, 53147) {
		t.Error("expected false when health check fails")
	}
}

func TestGatewayHealthCheck_NonOKStatus(t *testing.T) {
	httpGet := func(url string) (int, error) {
		return 500, nil
	}

	if gatewayHealthCheck(httpGet, 53147) {
		t.Error("expected false when health returns non-200")
	}
}

func TestGatewayHealthCheck_URL(t *testing.T) {
	var capturedURL string
	httpGet := func(url string) (int, error) {
		capturedURL = url
		return 200, nil
	}

	gatewayHealthCheck(httpGet, 9000)
	if capturedURL != "http://localhost:9000/health" {
		t.Errorf("expected http://localhost:9000/health, got: %s", capturedURL)
	}
}

// --- autoStartGateway tests (T071-T073) ---

func TestAutoStartGateway_ProviderDetected(t *testing.T) {
	execCmdCalled := false
	opts := testOpts()
	opts.Getenv = func(key string) string {
		if key == "ANTHROPIC_API_KEY" {
			return "sk-ant-test"
		}
		return ""
	}
	// Health check fails first (no gateway running), then
	// succeeds after ExecCmd starts the gateway.
	healthCallCount := 0
	opts.HTTPGet = func(url string) (int, error) {
		healthCallCount++
		if healthCallCount == 1 {
			// First call: gateway not running yet.
			return 0, fmt.Errorf("connection refused")
		}
		// Subsequent calls: gateway is running.
		return 200, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "uf" && len(args) > 0 && args[0] == "gateway" {
			execCmdCalled = true
			return []byte(""), nil
		}
		// Volume inspect fails (no persistent workspace).
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			return nil, fmt.Errorf("no such volume")
		}
		return []byte(""), nil
	}

	port, active, err := autoStartGateway(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !active {
		t.Error("expected gateway to be active")
	}
	if port != GatewayDefaultPort {
		t.Errorf("expected port %d, got: %d", GatewayDefaultPort, port)
	}
	if !execCmdCalled {
		t.Error("expected uf gateway --detach to be called")
	}
}

func TestAutoStartGateway_NoProvider(t *testing.T) {
	opts := testOpts()
	// No provider env vars set (default testOpts).

	port, active, err := autoStartGateway(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if active {
		t.Error("expected gateway to be inactive when no provider")
	}
	if port != 0 {
		t.Errorf("expected port 0, got: %d", port)
	}
}

func TestAutoStartGateway_ExistingGateway(t *testing.T) {
	execCmdCalled := false
	opts := testOpts()
	opts.Getenv = func(key string) string {
		if key == "ANTHROPIC_API_KEY" {
			return "sk-ant-test"
		}
		return ""
	}
	// Health check succeeds immediately (gateway already running).
	opts.HTTPGet = func(url string) (int, error) {
		return 200, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "uf" {
			execCmdCalled = true
		}
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			return nil, fmt.Errorf("no such volume")
		}
		return []byte(""), nil
	}

	port, active, err := autoStartGateway(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !active {
		t.Error("expected gateway to be active (reused)")
	}
	if port != GatewayDefaultPort {
		t.Errorf("expected port %d, got: %d", GatewayDefaultPort, port)
	}
	if execCmdCalled {
		t.Error("expected ExecCmd NOT called (reuse existing gateway)")
	}
}

func TestAutoStartGateway_VertexDetected(t *testing.T) {
	opts := testOpts()
	opts.Getenv = func(key string) string {
		switch key {
		case "CLAUDE_CODE_USE_VERTEX":
			return "1"
		case "ANTHROPIC_VERTEX_PROJECT_ID":
			return "my-project"
		}
		return ""
	}
	opts.HTTPGet = func(url string) (int, error) {
		return 200, nil // Gateway already running.
	}

	_, active, err := autoStartGateway(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !active {
		t.Error("expected gateway to be active for Vertex")
	}
}

func TestAutoStartGateway_BedrockDetected(t *testing.T) {
	opts := testOpts()
	opts.Getenv = func(key string) string {
		if key == "CLAUDE_CODE_USE_BEDROCK" {
			return "1"
		}
		return ""
	}
	opts.HTTPGet = func(url string) (int, error) {
		return 200, nil
	}

	_, active, err := autoStartGateway(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !active {
		t.Error("expected gateway to be active for Bedrock")
	}
}

// --- gatewayEnvVars tests (T074) ---

func TestGatewayEnvVars(t *testing.T) {
	args := gatewayEnvVars(53147)
	joined := strings.Join(args, " ")

	if !strings.Contains(joined, "ANTHROPIC_BASE_URL=http://host.containers.internal:53147") {
		t.Errorf("expected ANTHROPIC_BASE_URL, got: %s", joined)
	}
	if !strings.Contains(joined, "ANTHROPIC_API_KEY=gateway") {
		t.Errorf("expected ANTHROPIC_API_KEY=gateway, got: %s", joined)
	}
}

func TestGatewayEnvVars_CustomPort(t *testing.T) {
	args := gatewayEnvVars(9000)
	joined := strings.Join(args, " ")

	if !strings.Contains(joined, "ANTHROPIC_BASE_URL=http://host.containers.internal:9000") {
		t.Errorf("expected port 9000 in URL, got: %s", joined)
	}
}

// --- forwardedEnvVars with gateway tests (T075-T076) ---

func TestForwardedEnvVars_GatewayActive(t *testing.T) {
	opts := testOpts()
	opts.Getenv = func(key string) string {
		switch key {
		case "ANTHROPIC_API_KEY":
			return "sk-ant-xxx"
		case "OPENAI_API_KEY":
			return "sk-xxx"
		case "GEMINI_API_KEY":
			return "gemini-xxx"
		case "ANTHROPIC_VERTEX_PROJECT_ID":
			return "my-project"
		case "CLAUDE_CODE_USE_VERTEX":
			return "1"
		case "GOOGLE_CLOUD_PROJECT":
			return "gcp-project"
		case "VERTEX_LOCATION":
			return "us-central1"
		}
		return ""
	}

	args := forwardedEnvVars(opts, true)
	joined := strings.Join(args, " ")

	// Skipped keys when gateway is active.
	if strings.Contains(joined, "-e ANTHROPIC_API_KEY") {
		t.Errorf("ANTHROPIC_API_KEY should be skipped with gateway, got: %s", joined)
	}
	if strings.Contains(joined, "-e ANTHROPIC_VERTEX_PROJECT_ID") {
		t.Errorf("ANTHROPIC_VERTEX_PROJECT_ID should be skipped with gateway, got: %s", joined)
	}
	if strings.Contains(joined, "-e CLAUDE_CODE_USE_VERTEX") {
		t.Errorf("CLAUDE_CODE_USE_VERTEX should be skipped with gateway, got: %s", joined)
	}
	if strings.Contains(joined, "-e GOOGLE_CLOUD_PROJECT") {
		t.Errorf("GOOGLE_CLOUD_PROJECT should be skipped with gateway, got: %s", joined)
	}
	if strings.Contains(joined, "-e VERTEX_LOCATION") {
		t.Errorf("VERTEX_LOCATION should be skipped with gateway, got: %s", joined)
	}

	// Non-proxied keys should still be forwarded.
	if !strings.Contains(joined, "-e OPENAI_API_KEY") {
		t.Errorf("OPENAI_API_KEY should be forwarded, got: %s", joined)
	}
	if !strings.Contains(joined, "-e GEMINI_API_KEY") {
		t.Errorf("GEMINI_API_KEY should be forwarded, got: %s", joined)
	}
	// OLLAMA_HOST always present.
	if !strings.Contains(joined, "OLLAMA_HOST=host.containers.internal:11434") {
		t.Errorf("OLLAMA_HOST should always be present, got: %s", joined)
	}
}

func TestForwardedEnvVars_GatewayInactive(t *testing.T) {
	opts := testOpts()
	opts.Getenv = func(key string) string {
		switch key {
		case "ANTHROPIC_API_KEY":
			return "sk-ant-xxx"
		case "OPENAI_API_KEY":
			return "sk-xxx"
		case "ANTHROPIC_VERTEX_PROJECT_ID":
			return "my-project"
		case "CLAUDE_CODE_USE_VERTEX":
			return "1"
		}
		return ""
	}

	args := forwardedEnvVars(opts, false)
	joined := strings.Join(args, " ")

	// All keys should be forwarded when gateway is inactive.
	if !strings.Contains(joined, "-e ANTHROPIC_API_KEY") {
		t.Errorf("ANTHROPIC_API_KEY should be forwarded, got: %s", joined)
	}
	if !strings.Contains(joined, "-e OPENAI_API_KEY") {
		t.Errorf("OPENAI_API_KEY should be forwarded, got: %s", joined)
	}
	if !strings.Contains(joined, "-e ANTHROPIC_VERTEX_PROJECT_ID") {
		t.Errorf("ANTHROPIC_VERTEX_PROJECT_ID should be forwarded, got: %s", joined)
	}
	if !strings.Contains(joined, "-e CLAUDE_CODE_USE_VERTEX") {
		t.Errorf("CLAUDE_CODE_USE_VERTEX should be forwarded, got: %s", joined)
	}
}

// --- buildRunArgs with gateway tests (T079-T080) ---

func TestBuildRunArgs_GatewayActive(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.Getenv = func(key string) string {
		switch key {
		case "ANTHROPIC_API_KEY":
			return "sk-ant-xxx"
		case "OPENAI_API_KEY":
			return "sk-xxx"
		}
		return ""
	}

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, true, 53147, DefaultServerPort)
	joined := strings.Join(args, " ")

	// Verify gateway env vars present.
	if !strings.Contains(joined, "ANTHROPIC_BASE_URL=http://host.containers.internal:53147") {
		t.Errorf("expected ANTHROPIC_BASE_URL, got: %s", joined)
	}
	if !strings.Contains(joined, "ANTHROPIC_API_KEY=gateway") {
		t.Errorf("expected ANTHROPIC_API_KEY, got: %s", joined)
	}

	// Verify host's real ANTHROPIC_API_KEY is not forwarded.
	// The gateway placeholder (ANTHROPIC_API_KEY=gateway) IS
	// present, but the bare "-e ANTHROPIC_API_KEY" (which
	// reads from host env) should NOT be. Count occurrences:
	// exactly 1 (the gateway placeholder).
	count := strings.Count(joined, "ANTHROPIC_API_KEY")
	if count != 1 {
		t.Errorf("expected exactly 1 ANTHROPIC_API_KEY (gateway), got %d in: %s", count, joined)
	}

	// Verify OPENAI_API_KEY IS forwarded (not proxied by gateway).
	if !strings.Contains(joined, "-e OPENAI_API_KEY") {
		t.Errorf("OPENAI_API_KEY should be forwarded, got: %s", joined)
	}
}

func TestBuildRunArgs_GatewayInactive(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.Getenv = func(key string) string {
		if key == "ANTHROPIC_API_KEY" {
			return "sk-ant-xxx"
		}
		return ""
	}

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	// Verify no gateway env vars.
	if strings.Contains(joined, "ANTHROPIC_BASE_URL") {
		t.Errorf("expected no ANTHROPIC_BASE_URL without gateway, got: %s", joined)
	}
	if strings.Contains(joined, "ANTHROPIC_API_KEY=gateway") {
		t.Errorf("expected no ANTHROPIC_API_KEY=gateway without gateway, got: %s", joined)
	}

	// Verify ANTHROPIC_API_KEY IS forwarded from host.
	if !strings.Contains(joined, "-e ANTHROPIC_API_KEY") {
		t.Errorf("ANTHROPIC_API_KEY should be forwarded without gateway, got: %s", joined)
	}
}

// --- Start() auto-starts gateway test (T081) ---

func TestStart_AutoStartsGateway(t *testing.T) {
	gatewayStarted := false
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.Getenv = func(key string) string {
		if key == "ANTHROPIC_API_KEY" {
			return "sk-ant-test"
		}
		return ""
	}

	healthCallCount := 0
	opts.HTTPGet = func(url string) (int, error) {
		healthCallCount++
		// Gateway health check: first call fails, then succeeds.
		if strings.Contains(url, "53147") {
			if healthCallCount == 1 {
				return 0, fmt.Errorf("connection refused")
			}
			return 200, nil
		}
		// OpenCode server health check: always succeeds.
		return 200, nil
	}

	var runArgs string
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "uf" && len(args) > 0 && args[0] == "gateway" {
			gatewayStarted = true
			return []byte(""), nil
		}
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return []byte(""), nil
			case "run":
				runArgs = strings.Join(args, " ")
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !gatewayStarted {
		t.Error("expected gateway to be auto-started")
	}

	// Verify container received gateway env vars.
	if !strings.Contains(runArgs, "ANTHROPIC_BASE_URL") {
		t.Errorf("expected ANTHROPIC_BASE_URL in container args, got: %s", runArgs)
	}
	if !strings.Contains(runArgs, "ANTHROPIC_API_KEY=gateway") {
		t.Errorf("expected ANTHROPIC_API_KEY=gateway in container args, got: %s", runArgs)
	}

	// Verify host's real ANTHROPIC_API_KEY is not forwarded.
	// Only the gateway placeholder (ANTHROPIC_API_KEY=gateway)
	// should be present, not the bare forwarded form.
	count := strings.Count(runArgs, "ANTHROPIC_API_KEY")
	if count != 1 {
		t.Errorf("expected exactly 1 ANTHROPIC_API_KEY (gateway), got %d in: %s", count, runArgs)
	}

	// Verify stderr contains gateway active message.
	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderrOut, "Gateway active") {
		t.Errorf("expected gateway active message in stderr, got: %s", stderrOut)
	}
}

func TestStart_NoGatewayFallback(t *testing.T) {
	// When no provider env vars are set, Start() should
	// fall back to credential mount behavior (backward
	// compatible, identical to pre-gateway behavior).
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	// No provider env vars set (default testOpts).

	var runArgs string
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return []byte(""), nil
			case "run":
				runArgs = strings.Join(args, " ")
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify no gateway env vars in container args.
	if strings.Contains(runArgs, "ANTHROPIC_BASE_URL") {
		t.Errorf("expected no ANTHROPIC_BASE_URL without gateway, got: %s", runArgs)
	}
	if strings.Contains(runArgs, "ANTHROPIC_API_KEY") {
		t.Errorf("expected no ANTHROPIC_API_KEY without gateway, got: %s", runArgs)
	}
}

// ============================================================
// UID Mapping Tests (sandbox-uid-mapping change, Task Group 8)
// ============================================================

// --- uidMappingArgs tests (8.1, 8.2) ---

func TestUIDMappingArgs_Default(t *testing.T) {
	result := uidMappingArgs(Options{})
	if len(result) != 1 {
		t.Fatalf("expected 1 element, got %d: %v", len(result), result)
	}
	if result[0] != "--userns=keep-id:uid=1000,gid=1000" {
		t.Errorf("expected --userns=keep-id:uid=1000,gid=1000, got: %s", result[0])
	}
}

func TestUIDMappingArgs_UIDMap(t *testing.T) {
	result := uidMappingArgs(Options{UIDMap: true})
	if len(result) != 12 {
		t.Fatalf("expected 12 elements, got %d: %v", len(result), result)
	}
	joined := strings.Join(result, " ")
	if !strings.Contains(joined, "--uidmap") {
		t.Errorf("expected --uidmap in result, got: %s", joined)
	}
	if !strings.Contains(joined, "--gidmap") {
		t.Errorf("expected --gidmap in result, got: %s", joined)
	}
	if strings.Contains(joined, "--userns") {
		t.Errorf("expected no --userns when UIDMap=true, got: %s", joined)
	}
}

// --- buildRunArgs integration tests (8.3, 8.4) ---

func TestBuildRunArgs_IncludesUserNS(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "linux", Arch: "amd64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	if !strings.Contains(joined, "--userns=keep-id:uid=1000,gid=1000") {
		t.Errorf("expected --userns=keep-id:uid=1000,gid=1000, got: %s", joined)
	}
	// Verify it appears before the image argument.
	usrIdx := -1
	imgIdx := -1
	for i, a := range args {
		if a == "--userns=keep-id:uid=1000,gid=1000" {
			usrIdx = i
		}
		if a == DefaultImage {
			imgIdx = i
		}
	}
	if usrIdx < 0 {
		t.Fatal("--userns not found in args")
	}
	if imgIdx < 0 {
		t.Fatal("image not found in args")
	}
	if usrIdx >= imgIdx {
		t.Errorf("--userns (idx %d) should appear before image (idx %d)", usrIdx, imgIdx)
	}
}

func TestBuildRunArgs_UIDMapOverride(t *testing.T) {
	opts := testOpts()
	opts.UIDMap = true
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "linux", Arch: "amd64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	if !strings.Contains(joined, "--uidmap") {
		t.Errorf("expected --uidmap in args, got: %s", joined)
	}
	if !strings.Contains(joined, "--gidmap") {
		t.Errorf("expected --gidmap in args, got: %s", joined)
	}
	if strings.Contains(joined, "--userns") {
		t.Errorf("expected no --userns when UIDMap=true, got: %s", joined)
	}
}

// --- buildPersistentRunArgs integration tests (8.5, 8.6) ---

func TestBuildPersistentRunArgs_IncludesUserNS(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "linux", Arch: "amd64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-vol-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	if !strings.Contains(joined, "--userns=keep-id:uid=1000,gid=1000") {
		t.Errorf("expected --userns=keep-id:uid=1000,gid=1000, got: %s", joined)
	}
	// Verify it appears before the image argument.
	usrIdx := -1
	imgIdx := -1
	for i, a := range args {
		if a == "--userns=keep-id:uid=1000,gid=1000" {
			usrIdx = i
		}
		if a == DefaultImage {
			imgIdx = i
		}
	}
	if usrIdx < 0 {
		t.Fatal("--userns not found in args")
	}
	if imgIdx < 0 {
		t.Fatal("image not found in args")
	}
	if usrIdx >= imgIdx {
		t.Errorf("--userns (idx %d) should appear before image (idx %d)", usrIdx, imgIdx)
	}
}

func TestBuildPersistentRunArgs_SetsWorkdir(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "linux", Arch: "amd64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-vol-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	// Verify --workdir is set to /workspace/<project-basename>.
	expectedWorkdir := "/workspace/test-project"
	if !strings.Contains(joined, "--workdir "+expectedWorkdir) {
		t.Errorf("expected --workdir %s in args, got: %s", expectedWorkdir, joined)
	}

	// Verify WORKSPACE env var is set.
	expectedEnv := "WORKSPACE=/workspace/test-project"
	if !strings.Contains(joined, expectedEnv) {
		t.Errorf("expected %s in args, got: %s", expectedEnv, joined)
	}

	// Verify --workdir appears before the image argument.
	wdIdx := -1
	imgIdx := -1
	for i, a := range args {
		if a == "--workdir" {
			wdIdx = i
		}
		if a == DefaultImage {
			imgIdx = i
		}
	}
	if wdIdx < 0 {
		t.Fatal("--workdir not found in args")
	}
	if imgIdx < 0 {
		t.Fatal("image not found in args")
	}
	if wdIdx >= imgIdx {
		t.Errorf("--workdir (idx %d) should appear before image (idx %d)", wdIdx, imgIdx)
	}
}

// --- buildPersistentRunArgs gateway tests (Task Group 3) ---

func TestBuildPersistentRunArgs_GatewayActive(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.GatewayActive = true
	opts.GatewayPort = GatewayDefaultPort
	opts.Getenv = func(key string) string {
		switch key {
		case "ANTHROPIC_API_KEY":
			return "sk-ant-xxx"
		case "OPENAI_API_KEY":
			return "sk-xxx"
		}
		return ""
	}

	platform := PlatformConfig{OS: "linux", Arch: "amd64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-vol-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	// Verify gateway env vars present.
	if !strings.Contains(joined, "ANTHROPIC_BASE_URL=http://host.containers.internal:53147") {
		t.Errorf("expected ANTHROPIC_BASE_URL, got: %s", joined)
	}
	if !strings.Contains(joined, "ANTHROPIC_API_KEY=gateway") {
		t.Errorf("expected ANTHROPIC_API_KEY=gateway, got: %s", joined)
	}

	// Verify host's real ANTHROPIC_API_KEY is NOT forwarded
	// (skipped by gatewaySkippedKeys).
	count := strings.Count(joined, "ANTHROPIC_API_KEY")
	if count != 1 {
		t.Errorf("expected exactly 1 ANTHROPIC_API_KEY (gateway), got %d in: %s", count, joined)
	}

	// Verify non-proxied keys are still forwarded.
	if !strings.Contains(joined, "-e OPENAI_API_KEY") {
		t.Errorf("OPENAI_API_KEY should be forwarded, got: %s", joined)
	}
}

func TestBuildPersistentRunArgs_GatewayInactive(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.GatewayActive = false
	opts.GatewayPort = 0
	opts.Getenv = func(key string) string {
		if key == "ANTHROPIC_API_KEY" {
			return "sk-ant-xxx"
		}
		return ""
	}

	platform := PlatformConfig{OS: "linux", Arch: "amd64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-vol-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	// Verify no gateway env vars.
	if strings.Contains(joined, "ANTHROPIC_BASE_URL") {
		t.Errorf("expected no ANTHROPIC_BASE_URL without gateway, got: %s", joined)
	}
	if strings.Contains(joined, "ANTHROPIC_API_KEY=gateway") {
		t.Errorf("expected no ANTHROPIC_API_KEY=gateway without gateway, got: %s", joined)
	}

	// Verify ANTHROPIC_API_KEY IS forwarded from host.
	if !strings.Contains(joined, "-e ANTHROPIC_API_KEY") {
		t.Errorf("ANTHROPIC_API_KEY should be forwarded without gateway, got: %s", joined)
	}
}

func TestBuildPersistentRunArgs_UIDMapOverride(t *testing.T) {
	opts := testOpts()
	opts.UIDMap = true
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs

	platform := PlatformConfig{OS: "linux", Arch: "amd64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-vol-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	if !strings.Contains(joined, "--uidmap") {
		t.Errorf("expected --uidmap in args, got: %s", joined)
	}
	if !strings.Contains(joined, "--gidmap") {
		t.Errorf("expected --gidmap in args, got: %s", joined)
	}
	if strings.Contains(joined, "--userns") {
		t.Errorf("expected no --userns when UIDMap=true, got: %s", joined)
	}
}

// --- probeUIDMapping tests (8.7-8.11) ---

func TestProbeUIDMapping_Success(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("1000\n"), nil
	}

	if !probeUIDMapping(opts) {
		t.Error("expected probeUIDMapping to return true when output is 1000")
	}
}

func TestProbeUIDMapping_Failure(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("0\n"), nil
	}

	if probeUIDMapping(opts) {
		t.Error("expected probeUIDMapping to return false when output is 0")
	}
}

func TestProbeUIDMapping_Error(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return nil, fmt.Errorf("podman not available")
	}

	if probeUIDMapping(opts) {
		t.Error("expected probeUIDMapping to return false on error (fail-safe)")
	}
}

func TestProbeUIDMapping_UnexpectedOutput(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("nobody\n"), nil
	}

	if probeUIDMapping(opts) {
		t.Error("expected probeUIDMapping to return false for non-numeric output")
	}
}

func TestProbeUIDMapping_EmptyOutput(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte(""), nil
	}

	if probeUIDMapping(opts) {
		t.Error("expected probeUIDMapping to return false for empty output")
	}
}

// --- DetectPlatform test (8.12) ---

func TestDetectPlatform_LinuxAlwaysSupported(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("test only runs on Linux")
	}
	opts := testOpts()
	p := DetectPlatform(opts)
	want := PlatformConfig{OS: "linux", Arch: runtime.GOARCH, UIDMapSupported: true}
	if p != want {
		t.Errorf("DetectPlatform() = %+v, want %+v (UID mapping is always supported on Linux)", p, want)
	}
}

func TestDetectPlatform_ReturnsPlatformFields(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		// Allow the macOS UID mapping probe.
		if name == "podman" && len(args) > 0 && args[0] == "run" {
			return []byte("1000\n"), nil
		}
		// Allow getenforce on Linux.
		if name == "getenforce" {
			return []byte("Disabled\n"), nil
		}
		return []byte(""), nil
	}

	p := DetectPlatform(opts)

	// Must always set OS and Arch from runtime.
	if p.OS != runtime.GOOS {
		t.Errorf("expected OS=%q, got %q", runtime.GOOS, p.OS)
	}
	if p.Arch != runtime.GOARCH {
		t.Errorf("expected Arch=%q, got %q", runtime.GOARCH, p.Arch)
	}
}

func TestDetectPlatform_SELinuxReadFileError(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("SELinux path only runs on Linux")
	}
	opts := testOpts()
	// ReadFile returns error for selinux config — SELinux
	// should be false (default).
	opts.ReadFile = func(path string) ([]byte, error) {
		return nil, fmt.Errorf("permission denied")
	}

	p := DetectPlatform(opts)
	want := PlatformConfig{OS: "linux", Arch: runtime.GOARCH, UIDMapSupported: true}
	if p != want {
		t.Errorf("DetectPlatform() = %+v, want %+v (SELinux off when its config is unreadable)", p, want)
	}
}

func TestDetectPlatform_SELinuxGetenforceError(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("SELinux path only runs on Linux")
	}
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if path == "/etc/selinux/config" {
			return []byte("SELINUX=enforcing\n"), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "getenforce" {
			return nil, fmt.Errorf("command not found")
		}
		return []byte(""), nil
	}

	p := DetectPlatform(opts)
	// Config says enforcing, but getenforce fails — should
	// be false (fail-safe).
	want := PlatformConfig{OS: "linux", Arch: runtime.GOARCH, UIDMapSupported: true}
	if p != want {
		t.Errorf("DetectPlatform() = %+v, want %+v (SELinux off when getenforce fails)", p, want)
	}
}

func TestDetectPlatform_SELinuxPermissive(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("SELinux path only runs on Linux")
	}
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if path == "/etc/selinux/config" {
			return []byte("SELINUX=enforcing\n"), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "getenforce" {
			return []byte("Permissive\n"), nil
		}
		return []byte(""), nil
	}

	p := DetectPlatform(opts)
	// Config says enforcing, but runtime is Permissive — should
	// be false.
	want := PlatformConfig{OS: "linux", Arch: runtime.GOARCH, UIDMapSupported: true}
	if p != want {
		t.Errorf("DetectPlatform() = %+v, want %+v (SELinux off when runtime is Permissive)", p, want)
	}
}

// --- Start() integration with Platform injection (8.13, 8.14) ---

func TestStart_DarwinUIDMapNotSupported(t *testing.T) {
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{
		OS:              "darwin",
		Arch:            "arm64",
		UIDMapSupported: false,
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "--version" {
				return []byte("podman version 5.0.0\n"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Start(opts)
	if err == nil {
		t.Fatal("expected error when macOS UID mapping not supported")
	}
	if !strings.Contains(err.Error(), "podman machine UID mapping") {
		t.Errorf("expected 'podman machine UID mapping' in error, got: %s", err.Error())
	}
}

func TestStart_DarwinUIDMapOverride(t *testing.T) {
	opts := testOpts()
	opts.Detach = true
	opts.UIDMap = true
	opts.Platform = &PlatformConfig{
		OS:              "darwin",
		Arch:            "arm64",
		UIDMapSupported: false,
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "info":
				return []byte("true\n"), nil // rootless
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return []byte(""), nil
			case "run":
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Start(opts)
	// The UID mapping error should NOT be returned because
	// --uidmap overrides the detection. It may fail later
	// for other reasons — just verify the UID mapping error
	// is NOT the one returned.
	if err != nil && strings.Contains(err.Error(), "podman machine UID mapping") {
		t.Errorf("expected --uidmap to bypass probe error, got: %s", err.Error())
	}
}

// --- parsePodmanVersion tests (8.15, 8.16) ---

func TestParsePodmanVersion_Valid(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("podman version 4.9.3\n"), nil
	}

	major, minor, err := parsePodmanVersion(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if major != 4 {
		t.Errorf("expected major=4, got: %d", major)
	}
	if minor != 9 {
		t.Errorf("expected minor=9, got: %d", minor)
	}
}

func TestParsePodmanVersion_TooOld(t *testing.T) {
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "--version" {
				return []byte("podman version 4.2.1\n"), nil
			}
		}
		return []byte(""), nil
	}

	err := Start(opts)
	if err == nil {
		t.Fatal("expected error for old Podman version")
	}
	if !strings.Contains(err.Error(), "podman >= 4.3 required") {
		t.Errorf("expected 'podman >= 4.3 required' in error, got: %s", err.Error())
	}
}

// --- isRootlessPodman tests (8.17, 8.18, 8.19) ---

func TestIsRootlessPodman_True(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("true\n"), nil
	}

	if !isRootlessPodman(opts) {
		t.Error("expected isRootlessPodman to return true")
	}
}

func TestIsRootlessPodman_False(t *testing.T) {
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		return []byte("false\n"), nil
	}

	if isRootlessPodman(opts) {
		t.Error("expected isRootlessPodman to return false")
	}
}

func TestStart_UIDMapRejectedUnderRootful(t *testing.T) {
	opts := testOpts()
	opts.Detach = true
	opts.UIDMap = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "info":
				return []byte("false\n"), nil // rootful
			}
		}
		return []byte(""), nil
	}

	err := Start(opts)
	if err == nil {
		t.Fatal("expected error when --uidmap under rootful Podman")
	}
	if !strings.Contains(err.Error(), "only safe under rootless") {
		t.Errorf("expected 'only safe under rootless' in error, got: %s", err.Error())
	}
}

// --- PodmanBackend.Create chown tests (8.23, 8.24) ---

func TestPodmanCreate_ChownAfterCopy(t *testing.T) {
	var commands []string
	opts := testOpts()
	opts.Detach = true
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		cmd := name + " " + strings.Join(args, " ")
		commands = append(commands, cmd)
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				return []byte("volume-created"), nil
			case "run":
				// UID mapping probe (busybox) or container start.
				for _, a := range args {
					if a == probeImage {
						return []byte("1000\n"), nil
					}
				}
				return []byte("container-id"), nil
			case "cp":
				return []byte(""), nil
			case "exec":
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify chown is called after cp.
	cpIdx := -1
	chownIdx := -1
	for i, cmd := range commands {
		if strings.Contains(cmd, "podman cp") {
			cpIdx = i
		}
		if strings.Contains(cmd, "chown -R dev:dev /workspace") {
			chownIdx = i
		}
	}
	if cpIdx < 0 {
		t.Fatal("expected podman cp in commands")
	}
	if chownIdx < 0 {
		t.Fatal("expected chown command in commands")
	}
	if chownIdx <= cpIdx {
		t.Errorf("chown (idx %d) should come after cp (idx %d)", chownIdx, cpIdx)
	}

	// Verify stderr contains the progress message.
	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderrOut, "Fixing workspace permissions...") {
		t.Errorf("expected 'Fixing workspace permissions...' in stderr, got: %s", stderrOut)
	}
}

func TestPodmanCreate_ChownFailure(t *testing.T) {
	rmCalled := false
	volumeRmCalled := false
	opts := testOpts()
	opts.Detach = true
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				if len(args) > 1 && args[1] == "rm" {
					volumeRmCalled = true
					return []byte(""), nil
				}
				return []byte("volume-created"), nil
			case "run":
				// UID mapping probe (busybox) or container start.
				for _, a := range args {
					if a == probeImage {
						return []byte("1000\n"), nil
					}
				}
				return []byte("container-id"), nil
			case "cp":
				return []byte(""), nil
			case "exec":
				// chown fails.
				return []byte("permission denied"), fmt.Errorf("exit 1")
			case "rm":
				rmCalled = true
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when chown fails")
	}
	if !strings.Contains(err.Error(), "failed to fix permissions") {
		t.Errorf("expected 'failed to fix permissions' in error, got: %s", err.Error())
	}
	if !rmCalled {
		t.Error("expected podman rm -f for partial cleanup")
	}
	if !volumeRmCalled {
		t.Error("expected podman volume rm for partial cleanup")
	}
}

// ============================================================
// Gateway Wiring in Dispatch Functions (Task Group 2)
// ============================================================

func TestCreate_AutoStartsGateway(t *testing.T) {
	gatewayStarted := false
	opts := testOpts()
	opts.Detach = true
	opts.BackendName = BackendPodman
	opts.Getenv = func(key string) string {
		if key == "ANTHROPIC_API_KEY" {
			return "sk-ant-test"
		}
		return ""
	}

	healthCallCount := 0
	opts.HTTPGet = func(url string) (int, error) {
		healthCallCount++
		// Gateway health: first call fails, then succeeds.
		if strings.Contains(url, "53147") {
			if healthCallCount == 1 {
				return 0, fmt.Errorf("connection refused")
			}
			return 200, nil
		}
		// OpenCode server health: always succeeds.
		return 200, nil
	}

	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "uf" && len(args) > 0 && args[0] == "gateway" {
			gatewayStarted = true
			return []byte(""), nil
		}
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				return []byte(""), nil
			case "run":
				return []byte("container-id"), nil
			case "cp":
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !gatewayStarted {
		t.Error("expected gateway to be auto-started in Create()")
	}

	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderrOut, "Gateway active") {
		t.Errorf("expected 'Gateway active' in stderr, got: %s", stderrOut)
	}
}

func TestStart_PersistentAutoStartsGateway(t *testing.T) {
	gatewayStarted := false
	opts := testOpts()
	opts.Detach = true
	opts.Getenv = func(key string) string {
		if key == "ANTHROPIC_API_KEY" {
			return "sk-ant-test"
		}
		return ""
	}

	healthCallCount := 0
	opts.HTTPGet = func(url string) (int, error) {
		healthCallCount++
		if strings.Contains(url, "53147") {
			if healthCallCount == 1 {
				return 0, fmt.Errorf("connection refused")
			}
			return 200, nil
		}
		return 200, nil
	}

	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "uf" && len(args) > 0 && args[0] == "gateway" {
			gatewayStarted = true
			return []byte(""), nil
		}
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					// Volume exists → persistent workspace.
					return []byte("{}"), nil
				}
				return []byte(""), nil
			case "inspect":
				return []byte("{}"), nil // container exists
			case "start":
				return []byte(""), nil
			case "port":
				// SBX-FR-049: Start discovers the resumed container's
				// published port before the health check.
				return []byte("0.0.0.0:4096\n"), nil
			}
		}
		return []byte(""), nil
	}

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !gatewayStarted {
		t.Error("expected gateway to be auto-started for persistent Start()")
	}

	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderrOut, "Gateway active") {
		t.Errorf("expected 'Gateway active' in stderr, got: %s", stderrOut)
	}
}

// ============================================================
// DevPod Backend Tests (Task Group 4)
// ============================================================

func TestDevPodCreate_Success(t *testing.T) {
	var capturedArgs []string
	opts := testOpts()
	opts.Detach = true
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" {
			if len(args) > 0 && args[0] == "version" {
				return []byte("v0.5.18\n"), nil
			}
			if len(args) > 0 && args[0] == "up" {
				capturedArgs = args
				return []byte("workspace created"), nil
			}
		}
		return []byte(""), nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "--provider podman") {
		t.Errorf("expected --provider podman, got: %s", joined)
	}
	if !strings.Contains(joined, "--id uf-sandbox-test-project") {
		t.Errorf("expected --id uf-sandbox-test-project, got: %s", joined)
	}
	if !strings.Contains(joined, "--ide none") {
		t.Errorf("expected --ide none, got: %s", joined)
	}
}

func TestDevPodCreate_NoPodmanInPath(t *testing.T) {
	// Regression test: Create() must succeed when podman is absent
	// from PATH. The docker provider (aliased as "podman" by uf
	// setup) does not require the podman binary in PATH.
	var capturedArgs []string
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		if name == "podman" {
			return "", fmt.Errorf("not found")
		}
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" {
			if len(args) > 0 && args[0] == "version" {
				return []byte("v0.5.18\n"), nil
			}
			if len(args) > 0 && args[0] == "up" {
				capturedArgs = args
				return []byte("workspace created"), nil
			}
		}
		return []byte(""), nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	// Pre-attach mismatch guard seams (task 3.4): Create attaches
	// after provisioning, so the wrapped seam answers the host
	// `opencode --version` read and the health stub the server
	// major — matching majors let the attach run.
	opts.ExecCmd = hostVersionExec("opencode 2.0.1\n", opts.ExecCmd)
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, `{"version":"2.0.1"}`)

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("expected success when podman absent from PATH, got: %v", err)
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "--provider podman") {
		t.Errorf("expected --provider podman, got: %s", joined)
	}
}

func TestDevPodStop_Success(t *testing.T) {
	stopCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "stop" {
			stopCalled = true
			if args[1] != "uf-sandbox-test-project" {
				t.Errorf("expected workspace name uf-sandbox-test-project, got: %s", args[1])
			}
			return []byte(""), nil
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Stop(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stopCalled {
		t.Error("expected devpod stop to be called")
	}
	if !strings.Contains(stdout(opts), "state preserved") {
		t.Errorf("expected state preserved message, got: %s", stdout(opts))
	}
}

func TestDevPodDestroy_Success(t *testing.T) {
	var capturedArgs []string
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "delete" {
			capturedArgs = args
			return []byte(""), nil
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Destroy(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout(opts), "Sandbox destroyed") {
		t.Errorf("expected destroyed message, got: %s", stdout(opts))
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "uf-sandbox-test-project") {
		t.Errorf("expected workspace name, got: %s", joined)
	}
	if !strings.Contains(joined, "--force") {
		t.Errorf("expected --force flag, got: %s", joined)
	}
}

func TestDevPodStatus_Running(t *testing.T) {
	statusJSON := `{"id":"abc123","state":"Running","provider":"podman","ide":"none"}`
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "status" {
			return []byte(statusJSON), nil
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	ws, err := b.Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ws.Exists {
		t.Error("expected Exists=true")
	}
	if !ws.Running {
		t.Error("expected Running=true")
	}
	if ws.Backend != BackendDevPod {
		t.Errorf("expected devpod backend, got: %s", ws.Backend)
	}
	if ws.Name != "uf-sandbox-test-project" {
		t.Errorf("expected uf-sandbox-test-project, got: %s", ws.Name)
	}
	if ws.ID != "abc123" {
		t.Errorf("expected abc123, got: %s", ws.ID)
	}
	if !ws.Persistent {
		t.Error("expected Persistent=true")
	}
}

func TestDevPodStatus_Stopped(t *testing.T) {
	statusJSON := `{"id":"abc123","state":"Stopped","provider":"podman","ide":"none"}`
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "status" {
			return []byte(statusJSON), nil
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	ws, err := b.Status(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ws.Exists {
		t.Error("expected Exists=true")
	}
	if ws.Running {
		t.Error("expected Running=false for stopped workspace")
	}
}

func TestDevPodCreate_GatewayEnvInjection(t *testing.T) {
	var capturedArgs []string
	opts := testOpts()
	opts.Detach = true
	opts.GatewayActive = true
	opts.GatewayPort = GatewayDefaultPort
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" {
			if len(args) > 0 && args[0] == "version" {
				return []byte("v0.5.18\n"), nil
			}
			if len(args) > 0 && args[0] == "up" {
				capturedArgs = args
				return []byte("workspace created"), nil
			}
		}
		return []byte(""), nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "--workspace-env ANTHROPIC_BASE_URL=http://host.containers.internal:53147") {
		t.Errorf("expected ANTHROPIC_BASE_URL via --workspace-env, got: %s", joined)
	}
	if !strings.Contains(joined, "--workspace-env ANTHROPIC_API_KEY=gateway") {
		t.Errorf("expected ANTHROPIC_API_KEY=gateway via --workspace-env, got: %s", joined)
	}
}

func TestResolveBackend_DevPod(t *testing.T) {
	opts := testOpts()
	opts.BackendName = BackendDevPod
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}

	backend, err := ResolveBackend(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backend.Name() != BackendDevPod {
		t.Errorf("expected devpod backend, got: %s", backend.Name())
	}
}

func TestAutoDetect_PrefersDevPod(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	backend, err := autoDetectBackend(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backend.Name() != BackendDevPod {
		t.Errorf("expected devpod backend, got: %s", backend.Name())
	}
}

func TestAutoDetect_FallsBackToPodman(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	// ReadFile returns error for devcontainer.json (not found).
	opts.ReadFile = func(path string) ([]byte, error) {
		return nil, fmt.Errorf("not found")
	}

	backend, err := autoDetectBackend(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if backend.Name() != BackendPodman {
		t.Errorf("expected podman backend (fallback), got: %s", backend.Name())
	}
}

func TestDevPodCreate_MissingDevcontainer(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "version" {
			return []byte("v0.5.18\n"), nil
		}
		return []byte(""), nil
	}
	// ReadFile returns error (no devcontainer.json).
	opts.ReadFile = func(path string) ([]byte, error) {
		return nil, fmt.Errorf("not found")
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when devcontainer.json missing")
	}
	if !strings.Contains(err.Error(), "devcontainer.json not found") {
		t.Errorf("expected devcontainer.json error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "uf sandbox init") {
		t.Errorf("expected uf sandbox init hint, got: %s", err.Error())
	}
}

func TestDevPodCreate_DevPodUpFails(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" {
			if len(args) > 0 && args[0] == "version" {
				return []byte("v0.5.18\n"), nil
			}
			if len(args) > 0 && args[0] == "up" {
				return []byte("provider error: podman crashed"), fmt.Errorf("exit 1")
			}
		}
		return []byte(""), nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when devpod up fails")
	}
	if !strings.Contains(err.Error(), "devpod up failed") {
		t.Errorf("expected devpod up failed error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "provider error") {
		t.Errorf("expected devpod output in error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "uf doctor") {
		t.Errorf("expected diagnostic hint 'uf doctor', got: %s", err.Error())
	}
}

func TestDevPodCreate_VersionTooOld(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "version" {
			return []byte("v0.4.9\n"), nil
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when DevPod version too old")
	}
	if !strings.Contains(err.Error(), "devpod >= 0.5.0 required") {
		t.Errorf("expected version requirement error, got: %s", err.Error())
	}
}

func TestDevPodAttach_Success(t *testing.T) {
	var attachArgs []string
	opts := testOpts()
	opts.ExecInteractive = func(name string, args ...string) error {
		attachArgs = append([]string{name}, args...)
		return nil
	}

	// Pre-attach mismatch guard seams (task 3.4): the host reports
	// opencode 2.0.1 and the health endpoint reports the same
	// major, so the guard passes and the attach runs. A v2 host
	// constructs the v2 client form — the global `--server <url>`
	// flag — because v2 removed the `attach` subcommand
	// (SBX-FR-048, task 6.6 case).
	opts.ExecCmd = hostVersionExec("opencode 2.0.1\n", opts.ExecCmd)
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, `{"version":"2.0.1"}`)

	b := &DevPodBackend{}
	err := b.Attach(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(attachArgs) < 3 {
		t.Fatalf("expected at least 3 args, got: %v", attachArgs)
	}
	if attachArgs[0] != "opencode" {
		t.Errorf("expected opencode, got: %s", attachArgs[0])
	}
	if attachArgs[1] != "--server" {
		t.Errorf("expected v2 --server flag, got: %s", attachArgs[1])
	}
	if attachArgs[2] != "http://localhost:4096" {
		t.Errorf("expected http://localhost:4096, got: %s", attachArgs[2])
	}
}

func TestIsPersistentWorkspace_DevPod(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		// Podman volume inspect fails (no Podman workspace).
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			return nil, fmt.Errorf("no such volume")
		}
		// DevPod status succeeds (workspace exists).
		if name == "devpod" && len(args) > 0 && args[0] == "status" {
			return []byte(`{"id":"abc","state":"Running"}`), nil
		}
		return []byte(""), nil
	}

	if !isPersistentWorkspace(opts) {
		t.Error("expected isPersistentWorkspace=true for DevPod workspace")
	}
}

func TestExtract_PersistentWorkspace(t *testing.T) {
	// Test with Podman persistent workspace.
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			return []byte("{}"), nil // volume exists → persistent
		}
		return []byte(""), nil
	}

	err := Extract(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := stdout(opts)
	if !strings.Contains(out, "persistent workspace") {
		t.Errorf("expected persistent workspace message, got: %s", out)
	}

	// Test with DevPod persistent workspace.
	opts2 := testOpts()
	opts2.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts2.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			return nil, fmt.Errorf("no such volume")
		}
		if name == "devpod" && len(args) > 0 && args[0] == "status" {
			return []byte(`{"id":"abc","state":"Running"}`), nil
		}
		return []byte(""), nil
	}

	err = Extract(opts2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out2 := stdout(opts2)
	if !strings.Contains(out2, "persistent workspace") {
		t.Errorf("expected persistent workspace message for DevPod, got: %s", out2)
	}
}

func TestCreate_NoCloudProvider_SkipsGateway(t *testing.T) {
	gatewayStarted := false
	opts := testOpts()
	opts.Detach = true
	opts.BackendName = BackendPodman
	// No provider env vars set (default testOpts).

	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "uf" && len(args) > 0 && args[0] == "gateway" {
			gatewayStarted = true
			return []byte(""), nil
		}
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				return []byte(""), nil
			case "run":
				return []byte("container-id"), nil
			case "cp":
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gatewayStarted {
		t.Error("expected gateway NOT to be started when no cloud provider")
	}

	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if strings.Contains(stderrOut, "Gateway active") {
		t.Errorf("expected no 'Gateway active' in stderr, got: %s", stderrOut)
	}
}

// --- devcontainerRunArgs tests ---

func TestDevcontainerRunArgs_Linux(t *testing.T) {
	args := devcontainerRunArgs("linux")
	if len(args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(args))
	}
	if args[0] != "--userns=keep-id" {
		t.Errorf("Linux: got %v, want --userns=keep-id", args[0])
	}
}

func TestDevcontainerRunArgs_Darwin(t *testing.T) {
	args := devcontainerRunArgs("darwin")
	if len(args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(args))
	}
	if args[0] != "--userns=keep-id:uid=1000,gid=1000" {
		t.Errorf("darwin: got %v, want --userns=keep-id:uid=1000,gid=1000", args[0])
	}
}

func TestDevcontainerRunArgs_UnknownOS(t *testing.T) {
	// Unknown OS falls back to Linux behavior (plain keep-id).
	args := devcontainerRunArgs("windows")
	if len(args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(args))
	}
	if args[0] != "--userns=keep-id" {
		t.Errorf("windows: got %v, want --userns=keep-id (default)", args[0])
	}
}

// --- InitDevcontainer tests ---

// testDevcontainerTemplate returns a minimal devcontainer.json
// template for testing. Uses --userns=keep-id (Linux default);
// InitDevcontainer applies OS-specific runArgs at init time.
func testDevcontainerTemplate() []byte {
	return []byte(`{
  "_comment": "ANTHROPIC_API_KEY=gateway is a sentinel value.",
  "image": "quay.io/unbound-force/opencode-dev:latest",
  "runArgs": ["--userns=keep-id"],
  "forwardPorts": [4096],
  "containerEnv": {
    "ANTHROPIC_BASE_URL": "http://host.containers.internal:53147",
    "ANTHROPIC_API_KEY": "gateway"
  },
  "postStartCommand": "nohup opencode serve --port 4096 > /tmp/opencode-server.log 2>&1 &",
  "remoteUser": "dev"
}
`)
}

// initImageExec answers the SBX-FR-051 resolution conversation a
// devcontainer template init performs through the ExecCmd seam:
// `opencode --version` reports a v2 host (selecting :v2) and the
// digest read reports testImageDigest (via digestExec). Everything
// else — including the podman pull — falls through as a no-op, so
// init tests never reach the network or the host binary.
func initImageExec() func(string, ...string) ([]byte, error) {
	return digestExec(func(name string, args ...string) ([]byte, error) {
		if name == "opencode" {
			return []byte("opencode 2.0.1\n"), nil
		}
		return []byte(""), nil
	})
}

func TestRunSandboxInit_Creates(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	var stderrBuf bytes.Buffer

	err := InitDevcontainer(InitDevcontainerOptions{
		ProjectDir:      dir,
		Stdout:          &buf,
		Stderr:          &stderrBuf,
		GOOS:            "linux",
		TemplateContent: testDevcontainerTemplate(),
		ExecCmd:         initImageExec(),
	})
	if err != nil {
		t.Fatalf("InitDevcontainer error: %v", err)
	}

	// Verify file was created.
	outPath := filepath.Join(dir, ".devcontainer", "devcontainer.json")
	data, readErr := os.ReadFile(outPath)
	if readErr != nil {
		t.Fatalf("read devcontainer.json: %v", readErr)
	}

	// Parse and verify fields.
	var parsed map[string]interface{}
	if jsonErr := json.Unmarshal(data, &parsed); jsonErr != nil {
		t.Fatalf("parse devcontainer.json: %v", jsonErr)
	}

	// SBX-FR-051: the auto-selected :v2 tag is pinned to the
	// digest the seam reports, never written as a bare tag.
	if img, ok := parsed["image"].(string); !ok || img != testImageDigestRef {
		t.Errorf("image = %v, want digest-pinned %s", parsed["image"], testImageDigestRef)
	}

	// SBX-FR-051: stderr names the selected tag and the digest it
	// resolved to.
	if out := stderrBuf.String(); !strings.Contains(out, "Sandbox image: "+DefaultImageV2) ||
		!strings.Contains(out, "by digest "+testImageDigestRef) {
		t.Errorf("expected tag and digest report on stderr, got: %s", out)
	}

	ports, ok := parsed["forwardPorts"].([]interface{})
	if !ok || len(ports) != 1 {
		t.Errorf("forwardPorts = %v, want [4096]", parsed["forwardPorts"])
	} else if ports[0].(float64) != 4096 {
		t.Errorf("forwardPorts[0] = %v, want 4096", ports[0])
	}

	env, ok := parsed["containerEnv"].(map[string]interface{})
	if !ok {
		t.Fatal("containerEnv not a map")
	}
	if env["ANTHROPIC_API_KEY"] != "gateway" {
		t.Errorf("ANTHROPIC_API_KEY = %v, want gateway", env["ANTHROPIC_API_KEY"])
	}
	if env["ANTHROPIC_BASE_URL"] != "http://host.containers.internal:53147" {
		t.Errorf("ANTHROPIC_BASE_URL = %v, want gateway URL", env["ANTHROPIC_BASE_URL"])
	}

	if parsed["remoteUser"] != "dev" {
		t.Errorf("remoteUser = %v, want dev", parsed["remoteUser"])
	}

	// Verify runArgs contains UID mapping (D10).
	runArgs, ok := parsed["runArgs"].([]interface{})
	if !ok || len(runArgs) == 0 {
		t.Error("expected runArgs in devcontainer.json")
	} else if ra, ok := runArgs[0].(string); !ok || ra != "--userns=keep-id" {
		t.Errorf("runArgs[0] = %v, want --userns=keep-id", runArgs[0])
	}

	// Verify postStartCommand is present (opencode serve).
	if psc, ok := parsed["postStartCommand"].(string); !ok || psc == "" {
		t.Error("expected postStartCommand in devcontainer.json")
	} else if !strings.Contains(psc, "opencode serve") {
		t.Errorf("postStartCommand missing 'opencode serve', got: %s", psc)
	}

	// Verify postStartCommand preserves shell characters (not
	// escaped to \u003e / \u0026 by json.MarshalIndent).
	raw := string(data)
	if !strings.Contains(raw, "> /tmp/opencode-server.log 2>&1 &") {
		t.Error("postStartCommand shell chars escaped; expected literal > and &")
	}

	// Verify _comment key is present (sentinel explanation).
	if _, hasComment := parsed["_comment"]; !hasComment {
		t.Error("expected _comment key explaining sentinel value")
	}

	// Verify output message includes OS.
	if !strings.Contains(buf.String(), "Created") {
		t.Errorf("expected 'Created' in output, got: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "linux") {
		t.Errorf("expected 'linux' in output, got: %s", buf.String())
	}
}

func TestRunSandboxInit_LinuxRunArgs(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer

	err := InitDevcontainer(InitDevcontainerOptions{
		ProjectDir:      dir,
		Stdout:          &buf,
		Stderr:          &bytes.Buffer{},
		GOOS:            "linux",
		TemplateContent: testDevcontainerTemplate(),
		ExecCmd:         initImageExec(),
	})
	if err != nil {
		t.Fatalf("InitDevcontainer error: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".devcontainer", "devcontainer.json"))
	var parsed map[string]interface{}
	if jsonErr := json.Unmarshal(data, &parsed); jsonErr != nil {
		t.Fatalf("parse devcontainer.json: %v", jsonErr)
	}

	runArgs, ok := parsed["runArgs"].([]interface{})
	if !ok || len(runArgs) == 0 {
		t.Fatal("expected runArgs in devcontainer.json")
	}
	ra := runArgs[0].(string)
	if ra != "--userns=keep-id" {
		t.Errorf("Linux runArgs[0] = %q, want --userns=keep-id (no uid/gid suffix)", ra)
	}
}

func TestRunSandboxInit_DarwinRunArgs(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer

	err := InitDevcontainer(InitDevcontainerOptions{
		ProjectDir:      dir,
		Stdout:          &buf,
		Stderr:          &bytes.Buffer{},
		GOOS:            "darwin",
		TemplateContent: testDevcontainerTemplate(),
		ExecCmd:         initImageExec(),
	})
	if err != nil {
		t.Fatalf("InitDevcontainer error: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, ".devcontainer", "devcontainer.json"))
	var parsed map[string]interface{}
	if jsonErr := json.Unmarshal(data, &parsed); jsonErr != nil {
		t.Fatalf("parse devcontainer.json: %v", jsonErr)
	}

	runArgs, ok := parsed["runArgs"].([]interface{})
	if !ok || len(runArgs) == 0 {
		t.Fatal("expected runArgs in devcontainer.json")
	}
	ra := runArgs[0].(string)
	if ra != "--userns=keep-id:uid=1000,gid=1000" {
		t.Errorf("macOS runArgs[0] = %q, want --userns=keep-id:uid=1000,gid=1000", ra)
	}

	// Verify output includes darwin.
	if !strings.Contains(buf.String(), "darwin") {
		t.Errorf("expected 'darwin' in output, got: %s", buf.String())
	}
}

func TestRunSandboxInit_ExistingSkips(t *testing.T) {
	dir := t.TempDir()

	// Create existing devcontainer.json.
	dcDir := filepath.Join(dir, ".devcontainer")
	if err := os.MkdirAll(dcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	existing := []byte(`{"image":"custom"}`)
	if err := os.WriteFile(filepath.Join(dcDir, "devcontainer.json"), existing, 0o644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	err := InitDevcontainer(InitDevcontainerOptions{
		ProjectDir:      dir,
		Stdout:          &buf,
		TemplateContent: testDevcontainerTemplate(),
	})
	if err != nil {
		t.Fatalf("InitDevcontainer error: %v", err)
	}

	// Verify file was NOT overwritten.
	data, _ := os.ReadFile(filepath.Join(dcDir, "devcontainer.json"))
	if string(data) != string(existing) {
		t.Error("existing devcontainer.json should not be overwritten without --force")
	}

	// Verify skip message.
	if !strings.Contains(buf.String(), "already exists") {
		t.Errorf("expected 'already exists' in output, got: %s", buf.String())
	}
}

func TestRunSandboxInit_ForceOverwrites(t *testing.T) {
	dir := t.TempDir()

	// Create existing devcontainer.json.
	dcDir := filepath.Join(dir, ".devcontainer")
	if err := os.MkdirAll(dcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dcDir, "devcontainer.json"), []byte(`{"image":"old"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	err := InitDevcontainer(InitDevcontainerOptions{
		ProjectDir:      dir,
		Force:           true,
		Stdout:          &buf,
		Stderr:          &bytes.Buffer{},
		TemplateContent: testDevcontainerTemplate(),
		ExecCmd:         initImageExec(),
	})
	if err != nil {
		t.Fatalf("InitDevcontainer error: %v", err)
	}

	// Verify file was overwritten with template content.
	data, _ := os.ReadFile(filepath.Join(dcDir, "devcontainer.json"))
	var parsed map[string]interface{}
	if jsonErr := json.Unmarshal(data, &parsed); jsonErr != nil {
		t.Fatalf("parse overwritten devcontainer.json: %v", jsonErr)
	}
	// SBX-FR-051: the overwrite pins the digest too, not the tag.
	if parsed["image"] != testImageDigestRef {
		t.Errorf("image = %v, want digest-pinned %s", parsed["image"], testImageDigestRef)
	}

	// Verify overwrite message.
	if !strings.Contains(buf.String(), "Overwritten") {
		t.Errorf("expected 'Overwritten' in output, got: %s", buf.String())
	}
}

func TestRunSandboxInit_CustomDemoPorts(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer

	err := InitDevcontainer(InitDevcontainerOptions{
		ProjectDir:      dir,
		DemoPorts:       []int{3000, 8080},
		Stdout:          &buf,
		Stderr:          &bytes.Buffer{},
		TemplateContent: testDevcontainerTemplate(),
		ExecCmd:         initImageExec(),
	})
	if err != nil {
		t.Fatalf("InitDevcontainer error: %v", err)
	}

	// Verify forwardPorts includes default 4096 + custom ports.
	data, _ := os.ReadFile(filepath.Join(dir, ".devcontainer", "devcontainer.json"))
	var parsed map[string]interface{}
	if jsonErr := json.Unmarshal(data, &parsed); jsonErr != nil {
		t.Fatalf("parse devcontainer.json: %v", jsonErr)
	}

	ports, ok := parsed["forwardPorts"].([]interface{})
	if !ok {
		t.Fatal("forwardPorts not an array")
	}
	if len(ports) != 3 {
		t.Fatalf("expected 3 ports (4096 + 3000 + 8080), got %d: %v", len(ports), ports)
	}

	// Verify all ports are present.
	portSet := make(map[float64]bool)
	for _, p := range ports {
		portSet[p.(float64)] = true
	}
	for _, expected := range []float64{4096, 3000, 8080} {
		if !portSet[expected] {
			t.Errorf("expected port %v in forwardPorts, got: %v", expected, ports)
		}
	}
}

// --- Options.defaults tests ---

func TestOptionsDefaults_FillsZeroFields(t *testing.T) {
	opts := &Options{}
	opts.defaults()

	if opts.ProjectDir == "" {
		t.Error("defaults() should set ProjectDir to cwd")
	}
	if opts.Mode != ModeIsolated {
		t.Errorf("Mode = %q, want %q", opts.Mode, ModeIsolated)
	}
	if opts.Stdout == nil {
		t.Error("defaults() should set Stdout")
	}
	if opts.Stderr == nil {
		t.Error("defaults() should set Stderr")
	}
	if opts.Stdin == nil {
		t.Error("defaults() should set Stdin")
	}
	if opts.LookPath == nil {
		t.Error("defaults() should set LookPath")
	}
	if opts.ExecCmd == nil {
		t.Error("defaults() should set ExecCmd")
	}
	if opts.ExecInteractive == nil {
		t.Error("defaults() should set ExecInteractive")
	}
	if opts.Getenv == nil {
		t.Error("defaults() should set Getenv")
	}
	if opts.ReadFile == nil {
		t.Error("defaults() should set ReadFile")
	}
	if opts.HTTPGet == nil {
		t.Error("defaults() should set HTTPGet")
	}
	if opts.HTTPDo == nil {
		t.Error("defaults() should set HTTPDo")
	}
	if opts.PortProbe == nil {
		t.Error("defaults() should set PortProbe")
	}
	if opts.IsPortBindError == nil {
		t.Error("defaults() should set IsPortBindError")
	}
}

func TestOptionsDefaults_PreservesExistingValues(t *testing.T) {
	customDir := t.TempDir()
	var stdout, stderr bytes.Buffer
	stdin := strings.NewReader("")
	customLookPath := func(string) (string, error) { return "", nil }
	customGetenv := func(string) string { return "custom" }
	portProbeCalled := false
	customPortProbe := func(int) bool {
		portProbeCalled = true
		return true
	}
	bindClassified := false
	customIsPortBindError := func(error) bool {
		bindClassified = true
		return false
	}

	opts := &Options{
		ProjectDir:      customDir,
		Mode:            "direct",
		Stdout:          &stdout,
		Stderr:          &stderr,
		Stdin:           stdin,
		LookPath:        customLookPath,
		Getenv:          customGetenv,
		PortProbe:       customPortProbe,
		IsPortBindError: customIsPortBindError,
	}
	opts.defaults()

	if opts.ProjectDir != customDir {
		t.Errorf("ProjectDir = %q, want %q (should preserve)", opts.ProjectDir, customDir)
	}
	if opts.Mode != "direct" {
		t.Errorf("Mode = %q, want %q (should preserve)", opts.Mode, "direct")
	}
	if opts.Stdout != &stdout {
		t.Error("Stdout should be preserved when already set")
	}
	if opts.Stderr != &stderr {
		t.Error("Stderr should be preserved when already set")
	}
	if opts.Getenv == nil {
		t.Error("Getenv should be preserved when already set")
	}
	if got := opts.Getenv("any"); got != "custom" {
		t.Errorf("Getenv(any) = %q, want %q (custom func should be preserved)", got, "custom")
	}

	// The SBX-FR-049 seams survive defaults() too: invoking them
	// after defaults() must reach the custom funcs, which set their
	// flags — the production defaults never ran.
	opts.PortProbe(0)
	if !portProbeCalled {
		t.Error("PortProbe should remain the custom func (defaults must not overwrite it)")
	}
	opts.IsPortBindError(nil)
	if !bindClassified {
		t.Error("IsPortBindError should remain the custom func (defaults must not overwrite it)")
	}

	// Verify fields that were NOT set got filled.
	if opts.ExecCmd == nil {
		t.Error("ExecCmd should be set by defaults()")
	}
	if opts.ReadFile == nil {
		t.Error("ReadFile should be set by defaults()")
	}
	if opts.HTTPGet == nil {
		t.Error("HTTPGet should be set by defaults()")
	}
	if opts.HTTPDo == nil {
		t.Error("HTTPDo should be set by defaults()")
	}
}

// ============================================================
// IDE Flag Tests (sandbox-ide-flag change)
// ============================================================

// --- validateIDE tests (Task 4.1) ---

func TestValidateIDE_AllValidValues(t *testing.T) {
	valid := []string{
		"none", "vscode", "openvscode",
		"fleet", "jupyternotebook", "cursor",
	}
	for _, ide := range valid {
		t.Run(ide, func(t *testing.T) {
			if err := validateIDE(ide); err != nil {
				t.Errorf("validateIDE(%q) = %v, want nil", ide, err)
			}
		})
	}
}

func TestValidateIDE_InvalidValue(t *testing.T) {
	err := validateIDE("sublime")
	if err == nil {
		t.Fatal("expected error for invalid IDE value")
	}
	errMsg := err.Error()
	if !strings.Contains(errMsg, "unknown IDE: sublime") {
		t.Errorf("expected 'unknown IDE: sublime' in error, got: %s", errMsg)
	}
	// Verify all valid values are listed in the error message.
	for _, v := range []string{"none", "vscode", "openvscode", "fleet", "jupyternotebook", "cursor"} {
		if !strings.Contains(errMsg, v) {
			t.Errorf("expected %q in error message, got: %s", v, errMsg)
		}
	}
}

// --- DevPod Create IDE passthrough tests (Task 4.2) ---

func TestDevPodCreate_IDEPassthrough(t *testing.T) {
	var capturedArgs []string
	opts := testOpts()
	opts.Detach = true
	opts.IDE = "vscode"
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" {
			if len(args) > 0 && args[0] == "version" {
				return []byte("v0.5.18\n"), nil
			}
			if len(args) > 0 && args[0] == "up" {
				capturedArgs = args
				return []byte("workspace created"), nil
			}
		}
		return []byte(""), nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "--ide vscode") {
		t.Errorf("expected --ide vscode, got: %s", joined)
	}
}

func TestDevPodCreate_IDEDefaultNone(t *testing.T) {
	var capturedArgs []string
	opts := testOpts()
	opts.Detach = true
	// IDE defaults to "none" via DefaultConfig.
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" {
			if len(args) > 0 && args[0] == "version" {
				return []byte("v0.5.18\n"), nil
			}
			if len(args) > 0 && args[0] == "up" {
				capturedArgs = args
				return []byte("workspace created"), nil
			}
		}
		return []byte(""), nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "--ide none") {
		t.Errorf("expected --ide none, got: %s", joined)
	}
}

func TestDevPodCreate_InvalidIDEReturnsError(t *testing.T) {
	opts := testOpts()
	opts.IDE = "sublime"
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "version" {
			return []byte("v0.5.18\n"), nil
		}
		return []byte(""), nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image":"test"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error for invalid IDE value")
	}
	if !strings.Contains(err.Error(), "unknown IDE: sublime") {
		t.Errorf("expected 'unknown IDE: sublime' in error, got: %s", err.Error())
	}
}

// --- DevPod Start IDE passthrough tests (Task 4.3) ---

func TestDevPodStart_IDEPassthrough(t *testing.T) {
	var capturedArgs []string
	opts := testOpts()
	opts.Detach = true
	opts.IDE = "vscode"
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "up" {
			capturedArgs = args
			return []byte("workspace resumed"), nil
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "--id uf-sandbox-test-project") {
		t.Errorf("expected --id uf-sandbox-test-project, got: %s", joined)
	}
	if !strings.Contains(joined, "--ide vscode") {
		t.Errorf("expected --ide vscode, got: %s", joined)
	}
}

func TestDevPodStart_IDEDefaultNone(t *testing.T) {
	var capturedArgs []string
	opts := testOpts()
	opts.Detach = true
	// IDE defaults to "none" via DefaultConfig.
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "up" {
			capturedArgs = args
			return []byte("workspace resumed"), nil
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	joined := strings.Join(capturedArgs, " ")
	if !strings.Contains(joined, "--ide none") {
		t.Errorf("expected --ide none on resume, got: %s", joined)
	}
}

func TestDevPodStart_InvalidIDEReturnsError(t *testing.T) {
	opts := testOpts()
	opts.IDE = "emacs"
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		// DefaultConfig probes the host opencode version for
		// image auto-selection before IDE validation runs
		// (SBX-FR-045), so that one probe is expected. Any other
		// command execution must not happen for an invalid IDE.
		if name == "opencode" {
			return []byte("opencode 1.19.0\n"), nil
		}
		t.Fatal("ExecCmd should not be called for invalid IDE")
		return nil, nil
	}

	b := &DevPodBackend{}
	err := b.Start(opts)
	if err == nil {
		t.Fatal("expected error for invalid IDE value")
	}
	if !strings.Contains(err.Error(), "unknown IDE: emacs") {
		t.Errorf("expected 'unknown IDE: emacs' in error, got: %s", err.Error())
	}
}

// --- DefaultConfig IDE resolution tests (Task 4.4) ---

func TestDefaultConfig_IDEPrecedence(t *testing.T) {
	// Test 1: Flag value takes precedence over env var.
	opts := testOpts()
	opts.IDE = "vscode"
	opts.Getenv = func(key string) string {
		if key == "UF_SANDBOX_IDE" {
			return "fleet"
		}
		return ""
	}

	result := DefaultConfig(opts)
	if result.IDE != "vscode" {
		t.Errorf("expected flag IDE 'vscode', got: %s", result.IDE)
	}

	// Test 2: Env var used when no flag.
	opts.IDE = ""
	result = DefaultConfig(opts)
	if result.IDE != "fleet" {
		t.Errorf("expected env IDE 'fleet', got: %s", result.IDE)
	}

	// Test 3: Default "none" when neither flag nor env.
	opts.Getenv = func(key string) string { return "" }
	opts.IDE = ""
	result = DefaultConfig(opts)
	if result.IDE != DefaultIDE {
		t.Errorf("expected default IDE %q, got: %s", DefaultIDE, result.IDE)
	}
}

// --- Ephemeral Podman mode ignores IDE (Task 4.5) ---

// --- Attach persistent workspace detection tests ---

func TestAttach_DetectsPersistentDevPodWorkspace(t *testing.T) {
	attachCalled := false
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		if name == "opencode" || name == "podman" || name == "devpod" {
			return "/usr/bin/" + name, nil
		}
		return "", fmt.Errorf("not found")
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{}`), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 && args[0] == "volume" {
			return nil, fmt.Errorf("no such volume")
		}
		// DevPod workspace exists.
		if name == "devpod" && len(args) > 0 && args[0] == "status" {
			return []byte(`{"id":"ws","state":"Running"}`), nil
		}
		return []byte(""), nil
	}
	opts.ExecInteractive = func(name string, args ...string) error {
		if name == "opencode" {
			attachCalled = true
		}
		return nil
	}

	// Pre-attach mismatch guard seams (task 3.4): the host reports
	// opencode 2.0.1 and the health endpoint reports the same
	// major, so the guard passes and the attach runs.
	opts.ExecCmd = hostVersionExec("opencode 2.0.1\n", opts.ExecCmd)
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, `{"version":"2.0.1"}`)

	err := Attach(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !attachCalled {
		t.Error("expected opencode attach to be called for DevPod workspace")
	}
}

func TestAttach_FallsBackToEphemeral(t *testing.T) {
	opts := testOpts()
	// Default testOpts has no persistent workspace and no
	// running container, so Attach should report error.
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "inspect" {
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	err := Attach(opts)
	if err == nil {
		t.Fatal("expected error when no sandbox running")
	}
	if !strings.Contains(err.Error(), "no sandbox running") {
		t.Errorf("expected no sandbox message, got: %s", err.Error())
	}
}

// --- Destroy ephemeral mode tests ---

func TestDestroy_EphemeralNoContainer(t *testing.T) {
	opts := testOpts()
	// No persistent workspace, no ephemeral container.
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			if args[0] == "volume" {
				return nil, fmt.Errorf("no such volume")
			}
			if args[0] == "inspect" {
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}

	err := Destroy(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout(opts), "No sandbox to destroy") {
		t.Errorf("expected 'no sandbox' message, got: %s", stdout(opts))
	}
}

func TestDestroy_EphemeralCleansUpContainer(t *testing.T) {
	stopCalled := false
	rmCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "inspect":
				// Container exists (ephemeral).
				return []byte(`[{"State":{"Running":true}}]`), nil
			case "stop":
				stopCalled = true
				return []byte(""), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}

	err := Destroy(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !stopCalled {
		t.Error("expected podman stop to be called")
	}
	if !rmCalled {
		t.Error("expected podman rm to be called")
	}
	if !strings.Contains(stdout(opts), "Sandbox destroyed") {
		t.Errorf("expected 'destroyed' message, got: %s", stdout(opts))
	}
}

func TestStart_EphemeralIgnoresIDE(t *testing.T) {
	var runArgs string
	opts := testOpts()
	opts.Detach = true
	opts.IDE = "vscode"
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return []byte(""), nil
			case "run":
				runArgs = strings.Join(args, " ")
				return []byte("container-id"), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	err := Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify --ide is NOT passed to podman run.
	if strings.Contains(runArgs, "--ide") {
		t.Errorf("expected no --ide in podman run args, got: %s", runArgs)
	}
}

// --- DevPod Create health check tests (Task 6.1) ---

func TestDevPodCreate_WaitsForHealth(t *testing.T) {
	healthCalled := false
	opts := testOpts()
	opts.IDE = "none"
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{}`), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.Detach = true
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 {
			if args[0] == "up" {
				return []byte("ok"), nil
			}
			if args[0] == "version" {
				return []byte("v0.6.0\n"), nil
			}
		}
		return []byte(""), nil
	}
	opts.HTTPGet = func(url string) (int, error) {
		healthCalled = true
		return 200, nil
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !healthCalled {
		t.Error("expected waitForHealth to be called after Create")
	}
}

// --- DevPod Create stderr suppression tests (Task 6.2) ---

func TestDevPodCreate_TunnelErrorSuppressed(t *testing.T) {
	opts := testOpts()
	opts.IDE = "none"
	opts.Detach = true
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{}`), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 {
			if args[0] == "up" {
				// Simulate Bun tunnel error.
				return []byte("fetch() error"), fmt.Errorf("exit 1")
			}
			if args[0] == "status" {
				// Workspace is Running despite the error.
				return []byte(`{"id":"test","state":"Running","provider":"podman"}`), nil
			}
			if args[0] == "version" {
				return []byte("v0.6.0\n"), nil
			}
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err != nil {
		t.Fatalf("expected no error (tunnel error suppressed), got: %v", err)
	}
	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderrOut, "non-fatal error") {
		t.Errorf("expected 'non-fatal error' in stderr, got: %s", stderrOut)
	}
}

func TestDevPodCreate_RealFailure(t *testing.T) {
	opts := testOpts()
	opts.IDE = "none"
	opts.Detach = true
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{}`), nil
		}
		return nil, fmt.Errorf("not found")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 {
			if args[0] == "up" {
				return []byte("provider not found"), fmt.Errorf("exit 1")
			}
			if args[0] == "status" {
				// Workspace does not exist.
				return nil, fmt.Errorf("workspace not found")
			}
			if args[0] == "version" {
				return []byte("v0.6.0\n"), nil
			}
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error for real failure, got nil")
	}
	if !strings.Contains(err.Error(), "devpod up failed") {
		t.Errorf("expected 'devpod up failed' in error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "uf doctor") {
		t.Errorf("expected diagnostic hint 'uf doctor', got: %s", err.Error())
	}
}

// --- DevPod Start/Create SSH fallback tests (Task 6.3) ---

func TestDevPodStart_SSHFallbackSuccess(t *testing.T) {
	sshCalled := false
	opts := testOpts()
	opts.IDE = "none"
	opts.Detach = true
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 {
			if args[0] == "up" {
				return []byte("ok"), nil
			}
			if args[0] == "ssh" {
				sshCalled = true
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}
	// Health check fails until SSH starts the server.
	// Use sshCalled as the gate — once SSH runs, the
	// server is "up" and health checks pass.
	opts.HTTPGet = func(url string) (int, error) {
		if sshCalled {
			return 200, nil
		}
		return 0, fmt.Errorf("connection refused")
	}

	// Inject short timeout for test speed — avoids
	// mutating package-level HealthTimeout (TC-004).
	opts.HealthCheckTimeout = 100 * time.Millisecond

	b := &DevPodBackend{}
	err := b.Start(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !sshCalled {
		t.Error("expected SSH fallback to be called")
	}
}

func TestDevPodStart_SSHFallbackFails(t *testing.T) {
	opts := testOpts()
	opts.IDE = "none"
	opts.Detach = true
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 {
			if args[0] == "up" {
				return []byte("ok"), nil
			}
			if args[0] == "ssh" {
				return nil, fmt.Errorf("opencode: command not found")
			}
		}
		return []byte(""), nil
	}
	opts.HTTPGet = func(url string) (int, error) {
		return 0, fmt.Errorf("connection refused")
	}

	// Inject short timeout for test speed — avoids
	// mutating package-level HealthTimeout (TC-004).
	opts.HealthCheckTimeout = 100 * time.Millisecond

	b := &DevPodBackend{}
	err := b.Start(opts)
	// Should return nil (non-fatal warning).
	if err != nil {
		t.Fatalf("expected nil (warning), got error: %v", err)
	}
	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderrOut, "not responding") {
		t.Errorf("expected warning in stderr, got: %s", stderrOut)
	}
}

func TestDevPodStartServerViaSSH_UnsafeName(t *testing.T) {
	b := &DevPodBackend{}
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		t.Fatal("ExecCmd must not be called with an unsafe workspace name")
		return nil, nil
	}

	tests := []struct {
		name   string
		wsName string
	}{
		{"semicolon", "uf-sandbox-proj;evil"},
		{"ampersand", "uf-sandbox-proj&&evil"},
		{"backtick", "uf-sandbox-proj`id`"},
		{"dollar_paren", "uf-sandbox-proj$(whoami)"},
		{"pipe", "uf-sandbox-proj|cat"},
		{"space", "uf-sandbox-proj evil"},
		{"uppercase", "uf-sandbox-Proj"},
		{"leading_hyphen", "-uf-sandbox-proj"},
		{"trailing_hyphen", "uf-sandbox-proj-"},
		{"empty", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := b.startServerViaSSH(opts, tt.wsName)
			if err == nil {
				t.Fatalf("expected error for wsName %q, got nil", tt.wsName)
			}
			if !strings.Contains(err.Error(), "unsafe workspace name") {
				t.Errorf("expected 'unsafe workspace name' error, got: %v", err)
			}
		})
	}
}

func TestDevPodStartServerViaSSH_SafeName(t *testing.T) {
	b := &DevPodBackend{}
	opts := testOpts()
	sshCalled := false
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		sshCalled = true
		return []byte(""), nil
	}

	err := b.startServerViaSSH(opts, "uf-sandbox-my-project-123")
	if err != nil {
		t.Fatalf("unexpected error for safe wsName: %v", err)
	}
	if !sshCalled {
		t.Error("expected ExecCmd to be called for a safe workspace name")
	}
}

// --- DevPod Start stderr suppression (Task 6.2) ---

// ============================================================
// PodmanBackend.Create coverage gap tests
// ============================================================

func TestPodmanCreate_PodmanNotFound(t *testing.T) {
	opts := testOpts()
	opts.LookPath = func(name string) (string, error) {
		if name == "podman" {
			return "", fmt.Errorf("not found")
		}
		return "/usr/bin/" + name, nil
	}

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when podman is not in PATH")
	}
	if !strings.Contains(err.Error(), "podman not found") {
		t.Errorf("expected 'podman not found' in error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "brew install podman") {
		t.Errorf("expected install hint in error, got: %s", err.Error())
	}
}

func TestPodmanCreate_RunFails(t *testing.T) {
	rmCalled := false
	volumeRmCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				if len(args) > 1 && args[1] == "create" {
					return []byte("volume-created"), nil
				}
				if len(args) > 1 && args[1] == "rm" {
					volumeRmCalled = true
					return []byte(""), nil
				}
				return []byte(""), nil
			case "run":
				return []byte("image pull error"), fmt.Errorf("exit 125")
			case "rm":
				rmCalled = true
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when podman run fails")
	}
	if !strings.Contains(err.Error(), "failed to start container") {
		t.Errorf("expected 'failed to start container' in error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "image pull error") {
		t.Errorf("expected podman output in error, got: %s", err.Error())
	}
	if !rmCalled {
		t.Error("expected podman rm -f for partial cleanup after run failure")
	}
	if !volumeRmCalled {
		t.Error("expected podman volume rm for partial cleanup after run failure")
	}
}

func TestPodmanCreate_CopyFails(t *testing.T) {
	rmCalled := false
	volumeRmCalled := false
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				if len(args) > 1 && args[1] == "create" {
					return []byte("volume-created"), nil
				}
				if len(args) > 1 && args[1] == "rm" {
					volumeRmCalled = true
					return []byte(""), nil
				}
				return []byte(""), nil
			case "run":
				return []byte("container-id"), nil
			case "cp":
				return []byte("no such file or directory"), fmt.Errorf("exit 125")
			case "rm":
				rmCalled = true
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when podman cp fails")
	}
	if !strings.Contains(err.Error(), "failed to copy source") {
		t.Errorf("expected 'failed to copy source' in error, got: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "no such file or directory") {
		t.Errorf("expected podman output in error, got: %s", err.Error())
	}
	if !rmCalled {
		t.Error("expected podman rm -f for partial cleanup after cp failure")
	}
	if !volumeRmCalled {
		t.Error("expected podman volume rm for partial cleanup after cp failure")
	}
}

func TestPodmanCreate_HealthCheckFails(t *testing.T) {
	if testing.Short() {
		t.Skip("PodmanBackend.Create uses hardcoded HealthTimeout (60s)")
	}

	rmCalled := false
	volumeRmCalled := false
	opts := testOpts()
	opts.HTTPGet = func(url string) (int, error) {
		return 0, fmt.Errorf("connection refused")
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				if len(args) > 1 && args[1] == "create" {
					return []byte("volume-created"), nil
				}
				if len(args) > 1 && args[1] == "rm" {
					volumeRmCalled = true
					return []byte(""), nil
				}
				return []byte(""), nil
			case "run":
				return []byte("container-id"), nil
			case "cp":
				return []byte(""), nil
			case "exec":
				// chown succeeds.
				return []byte(""), nil
			case "rm":
				rmCalled = true
				return []byte(""), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference.
	opts.ExecCmd = digestExec(opts.ExecCmd)

	b := &PodmanBackend{}
	err := b.Create(opts)
	if err == nil {
		t.Fatal("expected error when health check times out")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected 'timed out' in error, got: %s", err.Error())
	}
	if !rmCalled {
		t.Error("expected podman rm -f for partial cleanup after health timeout")
	}
	if !volumeRmCalled {
		t.Error("expected podman volume rm for partial cleanup after health timeout")
	}
}

func TestDevPodStart_TunnelErrorSuppressed(t *testing.T) {
	opts := testOpts()
	opts.IDE = "none"
	opts.Detach = true
	opts.LookPath = func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 {
			if args[0] == "up" {
				return []byte("fetch() error"), fmt.Errorf("exit 1")
			}
			if args[0] == "status" {
				return []byte(`{"id":"test","state":"Running","provider":"podman"}`), nil
			}
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	err := b.Start(opts)
	if err != nil {
		t.Fatalf("expected no error (tunnel error suppressed), got: %v", err)
	}
	stderrOut := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderrOut, "non-fatal error") {
		t.Errorf("expected 'non-fatal error' in stderr, got: %s", stderrOut)
	}
}

func TestProjectNameFromDir(t *testing.T) {
	tcs := []struct {
		name string
		dir  string
		want string
	}{
		{
			name: "simple directory name",
			dir:  "/home/user/my-project",
			want: "my-project",
		},
		{
			name: "uppercase converted to lowercase",
			dir:  "/home/user/MyProject",
			want: "myproject",
		},
		{
			name: "special characters replaced with hyphens",
			dir:  "/home/user/my_project.v2",
			want: "my-project-v2",
		},
		{
			name: "trailing slash stripped",
			dir:  "/home/user/project/",
			want: "project",
		},
		{
			name: "root path falls back to default",
			dir:  "/",
			want: "default",
		},
		{
			name: "dot directory",
			dir:  ".",
			want: filepath.Base("."),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			got := ProjectNameFromDir(tc.dir)
			// For the dot case, compute expected dynamically.
			want := tc.want
			if tc.dir == "." {
				// filepath.Base(".") returns the cwd basename;
				// projectName will lowercase and sanitize it.
				// Just verify non-empty and no panic.
				if got == "" {
					t.Error("ProjectNameFromDir(\".\") returned empty string")
				}
				return
			}
			if got != want {
				t.Errorf("ProjectNameFromDir(%q) = %q, want %q", tc.dir, got, want)
			}
		})
	}
}

func TestFormatWorkspaceStatus_RunningWorkspace(t *testing.T) {
	var buf bytes.Buffer
	ws := WorkspaceStatus{
		Exists:     true,
		Running:    true,
		Name:       "test-project",
		Mode:       "podman",
		Persistent: true,
		Image:      "ghcr.io/test:latest",
		ProjectDir: "/home/user/test-project",
		ServerURL:  "http://localhost:8080",
	}
	FormatWorkspaceStatus(&buf, ws)
	got := buf.String()

	checks := []string{
		"test-project",
		"podman (persistent)",
		"running",
		"ghcr.io/test:latest",
		"/home/user/test-project",
		"http://localhost:8080",
	}
	for _, want := range checks {
		if !strings.Contains(got, want) {
			t.Errorf("FormatWorkspaceStatus output missing %q, got:\n%s", want, got)
		}
	}
}

func TestFormatWorkspaceStatus_StoppedWorkspace(t *testing.T) {
	var buf bytes.Buffer
	ws := WorkspaceStatus{
		Exists:  true,
		Running: false,
		Name:    "test-stopped",
		Mode:    "isolated",
	}
	FormatWorkspaceStatus(&buf, ws)
	got := buf.String()

	if !strings.Contains(got, "stopped") {
		t.Errorf("FormatWorkspaceStatus(stopped) missing 'stopped', got:\n%s", got)
	}
	if strings.Contains(got, "running") {
		t.Errorf("FormatWorkspaceStatus(stopped) should not contain 'running', got:\n%s", got)
	}
}

// --- parseDevcontainerPorts tests ---

func TestParseDevcontainerPorts_HappyPath(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"image": "test:latest",
				"forwardPorts": [4096, 8080, 3000]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	// 4096 is DefaultServerPort and should be excluded.
	for _, pm := range ports {
		if pm.host == DefaultServerPort {
			t.Errorf("DefaultServerPort (%d) should be excluded",
				DefaultServerPort)
		}
	}
	// 8080 and 3000 should be present with matching host/container.
	found8080 := false
	found3000 := false
	for _, pm := range ports {
		if pm.host == 8080 && pm.container == 8080 {
			found8080 = true
		}
		if pm.host == 3000 && pm.container == 3000 {
			found3000 = true
		}
	}
	if !found8080 {
		t.Errorf("expected port 8080 in result, got: %v", ports)
	}
	if !found3000 {
		t.Errorf("expected port 3000 in result, got: %v", ports)
	}
}

func TestParseDevcontainerPorts_NoFile(t *testing.T) {
	opts := testOpts()
	// Default ReadFile returns error.

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	if len(ports) != 0 {
		t.Errorf("expected no ports when file missing, got: %v", ports)
	}
}

func TestParseDevcontainerPorts_NoForwardPorts(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"image": "test:latest"}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	if len(ports) != 0 {
		t.Errorf("expected no ports when forwardPorts absent, got: %v", ports)
	}
}

func TestParseDevcontainerPorts_StringPorts(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"forwardPorts": [8080, "3000", "9090:3001"]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	// 8080 (number), 3000 (plain string), 9090 (host from
	// host:container string) should all be present.
	if len(ports) != 3 {
		t.Fatalf("expected 3 ports, got %d: %v", len(ports), ports)
	}
	expectedHosts := map[int]bool{8080: true, 3000: true, 9090: true}
	gotHosts := make(map[int]bool)
	for _, pm := range ports {
		gotHosts[pm.host] = true
	}
	for p := range expectedHosts {
		if !gotHosts[p] {
			t.Errorf("expected host port %d in result, got: %v",
				p, ports)
		}
	}
	// Verify the "9090:3001" entry has distinct host/container.
	for _, pm := range ports {
		if pm.host == 9090 && pm.container != 3001 {
			t.Errorf("expected container port 3001 for host 9090, "+
				"got: %d", pm.container)
		}
	}
}

func TestParseDevcontainerPorts_JSONC(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				// This is a line comment.
				"image": "test:latest",
				/* Block comment */
				"forwardPorts": [8080, 3000]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	if len(ports) != 2 {
		t.Errorf("expected 2 ports from JSONC input, got: %v", ports)
	}
	found8080 := false
	found3000 := false
	for _, pm := range ports {
		if pm.host == 8080 {
			found8080 = true
		}
		if pm.host == 3000 {
			found3000 = true
		}
	}
	if !found8080 {
		t.Errorf("expected port 8080 in result, got: %v", ports)
	}
	if !found3000 {
		t.Errorf("expected port 3000 in result, got: %v", ports)
	}
}

func TestParseDevcontainerPorts_UnterminatedBlockComment(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			// The block comment is never closed. The
			// parser must discard the entire tail —
			// including the last character — so nothing
			// from the comment body leaks into the output.
			return []byte(`{
				"forwardPorts": [8080]
			} /* unterminated`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	// 8080 appears before the unterminated comment and
	// must still parse correctly.
	if len(ports) != 1 {
		t.Fatalf("expected 1 port, got %d: %v",
			len(ports), ports)
	}
	if ports[0].host != 8080 {
		t.Errorf("expected host port 8080, got: %d",
			ports[0].host)
	}
}

func TestStripJSONComments_UnterminatedBlockNoLeak(t *testing.T) {
	// Verify that stripJSONComments does not leak the
	// final character of an unterminated block comment
	// into the output.
	input := []byte(`{"a":1} /* leaked`)
	got := string(stripJSONComments(input))
	want := `{"a":1} `
	if got != want {
		t.Errorf("stripJSONComments unterminated block:\n"+
			"  got:  %q\n  want: %q", got, want)
	}
}

func TestParseDevcontainerPorts_InvalidRange(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"forwardPorts": [0, 8080, 70000, -1]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	// Only 8080 is valid (1-65535).
	if len(ports) != 1 || ports[0].host != 8080 {
		t.Errorf("expected [{8080 8080}], got: %v", ports)
	}
}

func TestParseDevcontainerPorts_AllExcluded(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{"forwardPorts": [4096]}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	if len(ports) != 0 {
		t.Errorf("expected no ports when all excluded, got: %v", ports)
	}
}

func TestParseDevcontainerPorts_TrailingComma(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"forwardPorts": [8080, 3000,],
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	if len(ports) != 2 {
		t.Fatalf("expected 2 ports from trailing-comma input, "+
			"got: %v", ports)
	}
	found8080 := false
	found3000 := false
	for _, pm := range ports {
		if pm.host == 8080 {
			found8080 = true
		}
		if pm.host == 3000 {
			found3000 = true
		}
	}
	if !found8080 {
		t.Errorf("expected port 8080 in result, got: %v", ports)
	}
	if !found3000 {
		t.Errorf("expected port 3000 in result, got: %v", ports)
	}
}

func TestBuildPersistentRunArgs_DevcontainerPorts(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"forwardPorts": [4096, 8080, 3000]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-sandbox-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	// DefaultServerPort (4096) should appear exactly once.
	if !strings.Contains(joined, "-p 4096:4096") {
		t.Errorf("expected -p 4096:4096, got: %s", joined)
	}
	// Count occurrences of -p 4096:4096 — should be 1.
	count := strings.Count(joined, "4096:4096")
	if count != 1 {
		t.Errorf("expected 4096:4096 once, found %d times in: %s",
			count, joined)
	}
	// Devcontainer ports 8080 and 3000 should be published.
	if !strings.Contains(joined, "-p 8080:8080") {
		t.Errorf("expected -p 8080:8080, got: %s", joined)
	}
	if !strings.Contains(joined, "-p 3000:3000") {
		t.Errorf("expected -p 3000:3000, got: %s", joined)
	}
}

func TestBuildPersistentRunArgs_DevcontainerPortsAbsentFile(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	// Default ReadFile returns error (no devcontainer.json).

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-sandbox-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	// DefaultServerPort should still be present.
	if !strings.Contains(joined, "-p 4096:4096") {
		t.Errorf("expected -p 4096:4096, got: %s", joined)
	}
}

func TestBuildRunArgs_DevcontainerPorts(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"forwardPorts": [4096, 8080, 3000]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	// DefaultServerPort should appear exactly once.
	count := strings.Count(joined, "4096:4096")
	if count != 1 {
		t.Errorf("expected 4096:4096 once, found %d times in: %s",
			count, joined)
	}
	// Devcontainer ports should be published.
	if !strings.Contains(joined, "-p 8080:8080") {
		t.Errorf("expected -p 8080:8080, got: %s", joined)
	}
	if !strings.Contains(joined, "-p 3000:3000") {
		t.Errorf("expected -p 3000:3000, got: %s", joined)
	}
}

func TestBuildRunArgs_DevcontainerHostContainerMapping(t *testing.T) {
	opts := testOpts()
	opts.Mode = ModeIsolated
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"forwardPorts": [8080, "9090:3001"]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildRunArgs(opts, platform, false, 0, DefaultServerPort)
	joined := strings.Join(args, " ")

	// Plain numeric port: -p 8080:8080.
	if !strings.Contains(joined, "-p 8080:8080") {
		t.Errorf("expected -p 8080:8080, got: %s", joined)
	}
	// Host:container mapping: -p 9090:3001 (not -p 9090:9090).
	if !strings.Contains(joined, "-p 9090:3001") {
		t.Errorf("expected -p 9090:3001, got: %s", joined)
	}
	if strings.Contains(joined, "-p 9090:9090") {
		t.Errorf("should not produce -p 9090:9090, got: %s", joined)
	}
}

func TestBuildPersistentRunArgs_DevcontainerHostContainerMapping(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			return []byte(`{
				"forwardPorts": [8080, "9090:3001"]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildPersistentRunArgs(opts, platform,
		"uf-sandbox-test", "uf-sandbox-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	// Plain numeric port: -p 8080:8080.
	if !strings.Contains(joined, "-p 8080:8080") {
		t.Errorf("expected -p 8080:8080, got: %s", joined)
	}
	// Host:container mapping: -p 9090:3001 (not -p 9090:9090).
	if !strings.Contains(joined, "-p 9090:3001") {
		t.Errorf("expected -p 9090:3001, got: %s", joined)
	}
	if strings.Contains(joined, "-p 9090:9090") {
		t.Errorf("should not produce -p 9090:9090, got: %s", joined)
	}
}

func TestBuildPersistentRunArgs_DevcontainerDemoDedup(t *testing.T) {
	opts := testOpts()
	opts.Image = DefaultImage
	opts.Memory = DefaultMemory
	opts.CPUs = DefaultCPUs
	opts.DemoPorts = []int{8080}
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			// forwardPorts includes 8080 which is also a demo port.
			return []byte(`{
				"forwardPorts": [4096, 8080, 3000]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	platform := PlatformConfig{OS: "darwin", Arch: "arm64"}
	args := buildPersistentRunArgs(opts, platform, "uf-sandbox-test", "uf-sandbox-test", DefaultServerPort)
	joined := strings.Join(args, " ")

	// 8080 should appear exactly once (from demo ports, not
	// duplicated by devcontainer ports).
	count := strings.Count(joined, "8080:8080")
	if count != 1 {
		t.Errorf("expected 8080:8080 once, found %d times in: %s",
			count, joined)
	}
	// 3000 should be added from devcontainer.
	if !strings.Contains(joined, "-p 3000:3000") {
		t.Errorf("expected -p 3000:3000, got: %s", joined)
	}
}

func TestParseDevcontainerPorts_DuplicateHostPorts(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			// Duplicate host port: 8080 appears as a number and
			// as the host side of a host:container mapping.
			return []byte(`{
				"forwardPorts": [8080, 8080, "8080:3000"]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	// Host port 8080 should appear exactly once — the first
	// entry wins and subsequent duplicates are skipped.
	if len(ports) != 1 {
		t.Fatalf("expected 1 port after dedup, got %d: %v",
			len(ports), ports)
	}
	if ports[0].host != 8080 {
		t.Errorf("expected host port 8080, got: %d", ports[0].host)
	}
	// First entry is the numeric 8080, so container is also 8080.
	if ports[0].container != 8080 {
		t.Errorf("expected container port 8080, got: %d",
			ports[0].container)
	}
}

func TestParseDevcontainerPorts_FractionalPort(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			// 8080.5 is fractional and must be rejected,
			// not silently truncated to 8080.
			return []byte(`{
				"forwardPorts": [8080.5, 3000]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	// Only 3000 is valid; 8080.5 must be rejected.
	if len(ports) != 1 {
		t.Fatalf("expected 1 port, got %d: %v",
			len(ports), ports)
	}
	if ports[0].host != 3000 {
		t.Errorf("expected host port 3000, got: %d",
			ports[0].host)
	}
	// Verify 8080 was NOT silently accepted via truncation.
	for _, pm := range ports {
		if pm.host == 8080 {
			t.Errorf("fractional port 8080.5 should not "+
				"truncate to 8080, got: %v", ports)
		}
	}
}

func TestParseDevcontainerPorts_ExponentOverflow(t *testing.T) {
	opts := testOpts()
	opts.ReadFile = func(path string) ([]byte, error) {
		if strings.Contains(path, "devcontainer.json") {
			// 1e18 overflows the valid port range and must
			// be rejected. 8080 is valid and should survive.
			return []byte(`{
				"forwardPorts": [1e18, 8080]
			}`), nil
		}
		return nil, fmt.Errorf("not found")
	}

	exclude := map[int]bool{DefaultServerPort: true}
	ports := parseDevcontainerPorts(opts, exclude)

	// Only 8080 is valid; 1e18 must be rejected.
	if len(ports) != 1 {
		t.Fatalf("expected 1 port, got %d: %v",
			len(ports), ports)
	}
	if ports[0].host != 8080 {
		t.Errorf("expected host port 8080, got: %d",
			ports[0].host)
	}
}

// ============================================================
// Port probe tests (SBX-FR-049, tasks 1.3 + 4.1)
//
// findFreePort's first production consumer is the ephemeral
// Start (task 4.1): startContainerWithPortRetry resolves a
// free host port, publishes the server on it, and retries
// past bind races detected from podman's exit code (never
// stderr). These tests cover the helpers and carry task 6.5's
// Start-level cases: default port free uses 4096, default busy
// picks the next free port, a lost bind race retries on the
// next port, an exhausted range fails naming the last port
// tried, two sequential sandboxes publish distinct ports, and
// two concurrent majors — a v1 sandbox holding 4096 while a v2
// sandbox starts — publish distinct ports and attach
// independently. The Create/backend-level cases arrived with
// the task 4.2 (Podman) and 4.3 (DevPod) wiring.
// ============================================================

// loopbackListener binds a TCP listener on 127.0.0.1:0 and
// returns it with its kernel-assigned port, so port probe
// tests never depend on a specific port being free.
func loopbackListener(t *testing.T) (net.Listener, int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to open loopback listener: %v", err)
	}
	return ln, ln.Addr().(*net.TCPAddr).Port
}

// --- findFreePort tests ---

func TestFindFreePort_FirstPortFree(t *testing.T) {
	// SBX-FR-049: the default port is tried first, so when
	// it is free the scan returns it after a single probe.
	probes := 0
	checkPort := func(port int) bool {
		probes++
		if port != DefaultServerPort {
			t.Errorf("first probe must be the start port %d, got %d",
				DefaultServerPort, port)
		}
		return true
	}

	port, err := findFreePort(DefaultServerPort, checkPort)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if port != DefaultServerPort {
		t.Errorf("expected port %d when the default is free, got %d",
			DefaultServerPort, port)
	}
	if probes != 1 {
		t.Errorf("expected a single probe, got %d", probes)
	}
}

func TestFindFreePort_SkipsBusyPorts(t *testing.T) {
	// Ports 4096–4098 report busy; the scan must return the
	// first free port after probing each busy port in order.
	freePort := DefaultServerPort + 3
	probes := 0
	checkPort := func(port int) bool {
		probes++
		return port >= freePort
	}

	port, err := findFreePort(DefaultServerPort, checkPort)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if port != freePort {
		t.Errorf("expected first free port %d, got %d", freePort, port)
	}
	wantProbes := freePort - DefaultServerPort + 1
	if probes != wantProbes {
		t.Errorf("expected %d probes before the free port, got %d",
			wantProbes, probes)
	}
}

func TestFindFreePort_RangeExhausted(t *testing.T) {
	// Every port in the 4096–4110 range reports busy; the
	// scan must fail with an error naming the range and
	// probe every port in it exactly once.
	probes := 0
	checkPort := func(port int) bool {
		probes++
		if port < DefaultServerPort || port > PortScanEnd {
			t.Errorf("probe %d outside scan range %d–%d",
				port, DefaultServerPort, PortScanEnd)
		}
		return false
	}

	port, err := findFreePort(DefaultServerPort, checkPort)
	if err == nil {
		t.Fatalf("expected error when the range is exhausted, got port %d", port)
	}
	if port != 0 {
		t.Errorf("expected port 0 on error, got %d", port)
	}
	want := fmt.Sprintf("no free port in range %d–%d", DefaultServerPort, PortScanEnd)
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not name the scan range %q", err.Error(), want)
	}
	wantProbes := PortScanEnd - DefaultServerPort + 1
	if probes != wantProbes {
		t.Errorf("expected %d probes across the range, got %d",
			wantProbes, probes)
	}
}

func TestFindFreePort_NilCheckPort(t *testing.T) {
	port, err := findFreePort(DefaultServerPort, nil)
	if err == nil {
		t.Fatalf("expected error for nil checkPort, got port %d", port)
	}
	if port != 0 {
		t.Errorf("expected port 0 on error, got %d", port)
	}
	if !strings.Contains(err.Error(), "checkPort must not be nil") {
		t.Errorf("error %q does not name the nil checkPort", err.Error())
	}
}

func TestFindFreePort_InvalidStartPort(t *testing.T) {
	alwaysFree := func(int) bool { return true }
	tests := []struct {
		name      string
		startPort int
		wantErr   string
	}{
		{"start port zero", 0, "invalid start port 0"},
		{"start port negative", -1, "invalid start port -1"},
		{"start port above 65535", 65536, "invalid start port 65536"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port, err := findFreePort(tt.startPort, alwaysFree)
			if err == nil {
				t.Fatalf("expected error, got port %d", port)
			}
			if port != 0 {
				t.Errorf("expected port 0 on error, got %d", port)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %q does not contain %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestFindFreePort_StartPortBeyondScanWindow(t *testing.T) {
	// A start port within 1–65535 but above PortScanEnd
	// exhausts the range immediately; the error must say so.
	startPort := PortScanEnd + 1
	port, err := findFreePort(startPort, func(int) bool { return true })
	if err == nil {
		t.Fatalf("expected error, got port %d", port)
	}
	if port != 0 {
		t.Errorf("expected port 0 on error, got %d", port)
	}
	if !strings.Contains(err.Error(), "beyond scan window") {
		t.Errorf("error %q does not mention the scan window", err.Error())
	}
}

// --- isPortFree tests ---

func TestIsPortFree_ReleasedPort(t *testing.T) {
	ln, port := loopbackListener(t)
	if err := ln.Close(); err != nil {
		t.Fatalf("failed to close listener: %v", err)
	}
	if !isPortFree(port) {
		t.Errorf("expected isPortFree(%d) = true after the listener closed", port)
	}
}

func TestIsPortFree_BoundPort(t *testing.T) {
	ln, port := loopbackListener(t)
	defer func() {
		if err := ln.Close(); err != nil {
			t.Errorf("failed to close listener: %v", err)
		}
	}()
	// A wildcard bind on :port conflicts with the held
	// loopback bind, so the listen probe must report busy.
	if isPortFree(port) {
		t.Errorf("expected isPortFree(%d) = false while the port is bound", port)
	}
}

// --- probePort tests ---

func TestProbePort_BoundPort(t *testing.T) {
	// A bound listener completes the TCP handshake from the
	// kernel's accept backlog, so the dial probe succeeds
	// and reports the port as busy.
	ln, port := loopbackListener(t)
	defer func() {
		if err := ln.Close(); err != nil {
			t.Errorf("failed to close listener: %v", err)
		}
	}()
	if probePort(port) {
		t.Errorf("expected probePort(%d) = false while the port is bound", port)
	}
}

func TestProbePort_UnboundPort(t *testing.T) {
	ln, port := loopbackListener(t)
	if err := ln.Close(); err != nil {
		t.Fatalf("failed to close listener: %v", err)
	}
	if !probePort(port) {
		t.Errorf("expected probePort(%d) = true for an unbound port", port)
	}
}

// --- Start port-resolution tests (task 4.1 wiring) ---

// exitCodeError returns the error a failed command carrying the
// given exit code produces — a real *exec.ExitError, exactly what
// opts.ExecCmd's production implementation surfaces. The bind
// classifier reads ExitCode(), which a hand-built error cannot
// carry, so these tests spawn a real `sh -c "exit N"`.
func exitCodeError(t *testing.T, code int) error {
	t.Helper()
	//nolint:gosec // G204: the command is a static "exit N"; code comes from test tables
	cmd := exec.Command("sh", "-c", fmt.Sprintf("exit %d", code))
	_, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected sh to exit %d, got success", code)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected *exec.ExitError from sh, got %T: %v", err, err)
	}
	if exitErr.ExitCode() != code {
		t.Fatalf("expected exit code %d, got %d", code, exitErr.ExitCode())
	}
	return err
}

// startPortRecorder captures the podman conversation a
// port-resolving start path performs so the SBX-FR-049 tests
// can assert on it: every run's argument list, every rm -f,
// and every health poll URL. The ephemeral Start tests
// (startPortOpts) and the persistent Create/Start tests
// (createPortOpts, resumePortOpts) share it.
type startPortRecorder struct {
	runs    [][]string // one entry per podman run, in call order
	rmForce int        // podman rm -f count
	health  []string   // waitForHealth poll URLs, in order
}

// publishValue returns the -p value ("host:container") of the
// given recorded run.
func (r *startPortRecorder) publishValue(t *testing.T, run int) string {
	t.Helper()
	if run < 0 || run >= len(r.runs) {
		t.Fatalf("run %d not recorded (have %d runs)", run, len(r.runs))
	}
	args := r.runs[run]
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-p" {
			return args[i+1]
		}
	}
	t.Fatalf("no -p publish in run args %v", args)
	return ""
}

// published returns the host side of the -p publish of the given
// recorded run.
func (r *startPortRecorder) published(t *testing.T, run int) int {
	t.Helper()
	value := r.publishValue(t, run)
	host, _, found := strings.Cut(value, ":")
	if !found {
		t.Fatalf("publish value %q is not host:container", value)
	}
	port, err := strconv.Atoi(host)
	if err != nil {
		t.Fatalf("publish host %q is not numeric: %v", host, err)
	}
	return port
}

// startPortOpts builds Start-ready Options answering the whole
// ephemeral-Start podman conversation through stubs while the
// returned recorder captures it: volume -> error (ephemeral mode),
// --version -> 5.0.0, inspect -> error (no container, no image
// labels), image -> error (pull needed), pull -> ok, run ->
// scripted per call (runResults[call]; nil scripts success, and
// runs past the script succeed), rm -f -> ok. Health polls
// succeed immediately. The host opencode --version probe falls
// through with empty output, so DefaultConfig auto-selects
// DefaultImage — the same shape the existing Start tests use.
// opts.PortProbe keeps the testOpts always-free stub unless a
// test overrides it.
func startPortOpts(t *testing.T, runResults []error) (*startPortRecorder, Options) {
	t.Helper()
	rec := &startPortRecorder{}
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return nil, fmt.Errorf("no such volume")
			case "--version":
				return []byte("podman version 5.0.0\n"), nil
			case "inspect":
				return nil, fmt.Errorf("no such container")
			case "image":
				return nil, fmt.Errorf("image not found")
			case "pull":
				return []byte("pulled"), nil
			case "run":
				rec.runs = append(rec.runs, args)
				call := len(rec.runs) - 1
				if call < len(runResults) && runResults[call] != nil {
					return []byte("podman run output"), runResults[call]
				}
				return []byte("container-id"), nil
			case "rm":
				if len(args) > 1 && args[1] == "-f" {
					rec.rmForce++
				}
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference
	// before the run is recorded, so the digest read never lands
	// in the recorder's run list.
	opts.ExecCmd = digestExec(opts.ExecCmd)
	opts.HTTPGet = func(url string) (int, error) {
		rec.health = append(rec.health, url)
		return http.StatusOK, nil
	}
	return rec, opts
}

func TestStart_ServerPort_DefaultFree(t *testing.T) {
	// SBX-FR-049 scenario "default port free" (task 6.5 case,
	// front-loaded with the task 4.1 wiring): the scan tries
	// DefaultServerPort first, publishes 4096:4096, reports the
	// chosen port on stderr, and the health check polls the same
	// port.
	rec, opts := startPortOpts(t, nil)
	probes := 0
	opts.PortProbe = func(port int) bool {
		probes++
		if port != DefaultServerPort {
			t.Errorf("first probe must be the default port %d, got %d", DefaultServerPort, port)
		}
		return true
	}

	if err := Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if probes != 1 {
		t.Errorf("expected a single probe when the default port is free, got %d", probes)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("expected exactly 1 podman run, got %d", len(rec.runs))
	}
	wantPublish := fmt.Sprintf("%d:%d", DefaultServerPort, DefaultServerPort)
	if got := rec.publishValue(t, 0); got != wantPublish {
		t.Errorf("publish value = %q, want %q", got, wantPublish)
	}
	if rec.rmForce != 0 {
		t.Errorf("expected no rm -f on a clean start, got %d", rec.rmForce)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort)
	if len(rec.health) != 1 || rec.health[0] != wantHealth {
		t.Errorf("health polls = %v, want exactly [%q]", rec.health, wantHealth)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", DefaultServerPort)) {
		t.Errorf("expected chosen-port report on stderr, got: %s", stderr)
	}
	wantURL := fmt.Sprintf("http://localhost:%d", DefaultServerPort)
	if out := stdout(opts); !strings.Contains(out, wantURL) {
		t.Errorf("expected server URL %q in detach output, got: %s", wantURL, out)
	}
}

func TestStart_ServerPort_DefaultBusyPicksNext(t *testing.T) {
	// SBX-FR-049 scenario "default port busy" (task 6.5 case): a
	// busy 4096 is skipped, the next free port is published (the
	// container side stays DefaultServerPort — the image
	// entrypoint serves on it), and every downstream consumer —
	// stderr report, health polls, detach output — follows the
	// chosen port.
	rec, opts := startPortOpts(t, nil)
	nextPort := DefaultServerPort + 1
	opts.PortProbe = func(port int) bool { return port == nextPort }

	if err := Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("expected exactly 1 podman run, got %d", len(rec.runs))
	}
	wantPublish := fmt.Sprintf("%d:%d", nextPort, DefaultServerPort)
	if got := rec.publishValue(t, 0); got != wantPublish {
		t.Errorf("publish value = %q, want %q", got, wantPublish)
	}
	if got := rec.published(t, 0); got != nextPort {
		t.Errorf("expected host port %d, got %d", nextPort, got)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", nextPort)
	if len(rec.health) != 1 || rec.health[0] != wantHealth {
		t.Errorf("health polls = %v, want exactly [%q]", rec.health, wantHealth)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", nextPort)) {
		t.Errorf("expected chosen-port report on stderr, got: %s", stderr)
	}
	wantURL := fmt.Sprintf("http://localhost:%d", nextPort)
	if out := stdout(opts); !strings.Contains(out, wantURL) {
		t.Errorf("expected server URL %q in detach output, got: %s", wantURL, out)
	}
}

func TestStart_ServerPort_BindRaceRetries(t *testing.T) {
	// SBX-FR-049 scenario "bind race lost": a clean probe on 4096
	// precedes a run that loses the bind. The failure — a real
	// *exec.ExitError carrying podman's port-helper exit code —
	// must be classified as a bind race from the exit code, the
	// Created-state container left behind removed, and the retry
	// published on the next free port and succeeded.
	rec, opts := startPortOpts(t, []error{exitCodeError(t, podmanPortHelperErrorExitCode)})

	if err := Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.runs) != 2 {
		t.Fatalf("expected 2 runs (bind race on %d, retry on %d), got %d",
			DefaultServerPort, DefaultServerPort+1, len(rec.runs))
	}
	if got := rec.published(t, 0); got != DefaultServerPort {
		t.Errorf("first attempt must publish %d, got %d", DefaultServerPort, got)
	}
	if got := rec.published(t, 1); got != DefaultServerPort+1 {
		t.Errorf("retry must publish %d, got %d", DefaultServerPort+1, got)
	}
	if rec.rmForce != 1 {
		t.Errorf("expected exactly 1 rm -f between attempts, got %d", rec.rmForce)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort+1)
	if len(rec.health) != 1 || rec.health[0] != wantHealth {
		t.Errorf("health polls = %v, want exactly [%q]", rec.health, wantHealth)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", DefaultServerPort)) {
		t.Errorf("expected the lost attempt's port on stderr, got: %s", stderr)
	}
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", DefaultServerPort+1)) {
		t.Errorf("expected the winning port on stderr, got: %s", stderr)
	}
}

func TestStart_ServerPort_ScanExhausted(t *testing.T) {
	// SBX-FR-049 scenario "scan exhausted": every path that
	// exhausts the 4096–4110 range fails with an error naming
	// the range, the last port tried, and podman's own output —
	// never a silent fallback to an arbitrary port.
	t.Run("probe reports every port busy", func(t *testing.T) {
		rec, opts := startPortOpts(t, nil)
		opts.PortProbe = func(int) bool { return false }

		err := Start(opts)
		if err == nil {
			t.Fatal("expected error when the scan range is busy")
		}
		if !strings.Contains(err.Error(), "resolve sandbox server port") {
			t.Errorf("error %q does not name the port resolution step", err.Error())
		}
		wantRange := fmt.Sprintf("no free port in range %d–%d", DefaultServerPort, PortScanEnd)
		if !strings.Contains(err.Error(), wantRange) {
			t.Errorf("error %q does not name the scan range %q", err.Error(), wantRange)
		}
		if len(rec.runs) != 0 {
			t.Errorf("no run must happen when the scan exhausts up front, got %d", len(rec.runs))
		}
	})

	t.Run("bind race at the scan end", func(t *testing.T) {
		rec, opts := startPortOpts(t, []error{exitCodeError(t, podmanSetupErrorExitCode)})
		opts.PortProbe = func(port int) bool { return port == PortScanEnd }

		err := Start(opts)
		if err == nil {
			t.Fatal("expected error when the bind race lands on the last port")
		}
		wantRange := fmt.Sprintf("no usable host port in range %d–%d", DefaultServerPort, PortScanEnd)
		if !strings.Contains(err.Error(), wantRange) {
			t.Errorf("error %q does not name the scan range %q", err.Error(), wantRange)
		}
		wantLast := fmt.Sprintf("last port tried %d", PortScanEnd)
		if !strings.Contains(err.Error(), wantLast) {
			t.Errorf("error %q does not name the last port tried %q", err.Error(), wantLast)
		}
		if !strings.Contains(err.Error(), "podman run output") {
			t.Errorf("error %q does not carry podman's own output", err.Error())
		}
		if rec.rmForce != 1 {
			t.Errorf("expected the failed attempt's container removed once, got %d rm -f calls", rec.rmForce)
		}
	})

	t.Run("bind race with the rest of the range busy", func(t *testing.T) {
		rec, opts := startPortOpts(t, []error{exitCodeError(t, podmanPortHelperErrorExitCode)})
		midPort := DefaultServerPort + 4
		opts.PortProbe = func(port int) bool { return port == midPort }

		err := Start(opts)
		if err == nil {
			t.Fatal("expected error when the retry scan finds nothing free")
		}
		wantLast := fmt.Sprintf("last port tried %d", midPort)
		if !strings.Contains(err.Error(), wantLast) {
			t.Errorf("error %q does not name the last port tried %q", err.Error(), wantLast)
		}
		wantRetry := fmt.Sprintf("no free port in range %d–%d", midPort+1, PortScanEnd)
		if !strings.Contains(err.Error(), wantRetry) {
			t.Errorf("error %q does not wrap the retry scan error %q", err.Error(), wantRetry)
		}
		if !strings.Contains(err.Error(), "podman run output") {
			t.Errorf("error %q does not carry podman's own output", err.Error())
		}
		if rec.rmForce != 1 {
			t.Errorf("expected the failed attempt's container removed once, got %d rm -f calls", rec.rmForce)
		}
	})
}

func TestStart_ServerPort_TwoStartsDistinctPorts(t *testing.T) {
	// The port-sharing half of SBX-FR-049's "Two majors
	// concurrent" scenario (task 6.5 case), front-loaded as
	// sequential Starts sharing a busy map: the first
	// container's published host port is held, so the second
	// Start's scan skips it and publishes the next free port —
	// each health check polls its own port. The majors half is
	// TestStart_ServerPort_TwoMajorsConcurrentDistinctPorts.
	rec, opts := startPortOpts(t, nil)
	occupied := map[int]bool{}
	opts.PortProbe = func(port int) bool { return !occupied[port] }
	baseExec := opts.ExecCmd
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		out, err := baseExec(name, args...)
		// A successful run leaves a container holding the
		// published host port, exactly what a real second
		// sandbox would observe.
		if err == nil && name == "podman" && len(args) > 0 && args[0] == "run" {
			for i := 0; i+1 < len(args); i++ {
				if args[i] == "-p" {
					if host, _, ok := strings.Cut(args[i+1], ":"); ok {
						if n, convErr := strconv.Atoi(host); convErr == nil {
							occupied[n] = true
						}
					}
				}
			}
		}
		return out, err
	}

	if err := Start(opts); err != nil {
		t.Fatalf("first start: %v", err)
	}
	if err := Start(opts); err != nil {
		t.Fatalf("second start: %v", err)
	}
	if len(rec.runs) != 2 {
		t.Fatalf("expected 2 runs across the two starts, got %d", len(rec.runs))
	}
	wantFirstPublish := fmt.Sprintf("%d:%d", DefaultServerPort, DefaultServerPort)
	if got := rec.publishValue(t, 0); got != wantFirstPublish {
		t.Errorf("first start publish = %q, want %q", got, wantFirstPublish)
	}
	wantSecondPublish := fmt.Sprintf("%d:%d", DefaultServerPort+1, DefaultServerPort)
	if got := rec.publishValue(t, 1); got != wantSecondPublish {
		t.Errorf("second start publish = %q, want %q", got, wantSecondPublish)
	}
	wantFirst := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort)
	wantSecond := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort+1)
	if len(rec.health) != 2 || rec.health[0] != wantFirst || rec.health[1] != wantSecond {
		t.Errorf("health polls = %v, want [%q %q]", rec.health, wantFirst, wantSecond)
	}
}

func TestStart_ServerPort_TwoMajorsConcurrentDistinctPorts(t *testing.T) {
	// SBX-FR-049 scenario "Two majors concurrent" (task 6.5): a
	// v1 sandbox holds host port 4096 while a v2 sandbox starts
	// on the same host. Host majors are per-user on a shared
	// machine, so the two starts read different `opencode
	// --version` answers — the first auto-selects :v1, the
	// second :v2, each proven by its SBX-FR-051 pull — and the
	// first sandbox holds its published port, so the v2 start's
	// scan skips 4096 and publishes 4097 (the container side
	// stays DefaultServerPort — the image entrypoint serves on
	// it). Both sandboxes are independently attachable: each
	// start's health check and mismatch guard probe its own
	// published port, and each attach invocation targets its own
	// URL with its major's argv (SBX-FR-048: v1 `opencode
	// attach`, v2 `opencode --server`).
	rec, opts := startPortOpts(t, nil)
	// Attach (not detach) so each start runs its own guard and
	// attach — the scenario's "independently attachable" clause.
	opts.Detach = false

	// The shared machine's two users run different opencode
	// majors; the flip below switches the second start to v2.
	hostVersion := "opencode 1.8.3\n"
	// Auto-selected tag pulled by each start (SBX-FR-051).
	var pulledTags []string
	// Mismatch-guard health-endpoint polls (the HTTPDo seam;
	// waitForHealth polls HTTPGet into rec.health).
	var guardPolls []string
	// Each completed attach invocation's argv, in call order.
	var attaches [][]string

	occupied := map[int]bool{}
	opts.PortProbe = func(port int) bool { return !occupied[port] }
	baseExec := opts.ExecCmd
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "opencode" && len(args) == 1 && args[0] == "--version" {
			return []byte(hostVersion), nil
		}
		out, err := baseExec(name, args...)
		if err != nil {
			return out, err
		}
		switch {
		case name == "podman" && len(args) > 1 && args[0] == "pull":
			pulledTags = append(pulledTags, args[1])
		case name == "podman" && len(args) > 0 && args[0] == "run":
			// A successful run leaves a container holding the
			// published host port, exactly what a real second
			// sandbox would observe.
			for i := 0; i+1 < len(args); i++ {
				if args[i] != "-p" {
					continue
				}
				if host, _, ok := strings.Cut(args[i+1], ":"); ok {
					if n, convErr := strconv.Atoi(host); convErr == nil {
						occupied[n] = true
					}
				}
			}
		}
		return out, err
	}
	// Each sandbox's own container answers its published port
	// with its major's version: the v1 server on 4096, the v2
	// server on 4097.
	opts.HTTPDo = func(req *http.Request) (*http.Response, error) {
		guardPolls = append(guardPolls, req.URL.String())
		body := `{"version":"1.19.0"}`
		if req.URL.Port() != strconv.Itoa(DefaultServerPort) {
			body = `{"version":"2.0.1"}`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	}
	opts.ExecInteractive = func(name string, args ...string) error {
		attaches = append(attaches, append([]string{name}, args...))
		return nil
	}

	if err := Start(opts); err != nil {
		t.Fatalf("v1 start: %v", err)
	}
	// The second user's opencode is v2.
	hostVersion = "opencode 2.0.1\n"
	if err := Start(opts); err != nil {
		t.Fatalf("v2 start: %v", err)
	}

	// Two majors selected two images: each start pulled its own
	// tag.
	if len(pulledTags) != 2 ||
		pulledTags[0] != DefaultImageV1 || pulledTags[1] != DefaultImageV2 {
		t.Errorf("pulled tags = %v, want [%s %s]",
			pulledTags, DefaultImageV1, DefaultImageV2)
	}
	// Distinct host ports: the v1 sandbox holds 4096; the v2
	// start scanned past it and published 4097.
	if len(rec.runs) != 2 {
		t.Fatalf("expected 2 runs across the two starts, got %d", len(rec.runs))
	}
	wantV1Publish := fmt.Sprintf("%d:%d", DefaultServerPort, DefaultServerPort)
	if got := rec.publishValue(t, 0); got != wantV1Publish {
		t.Errorf("v1 publish = %q, want %q", got, wantV1Publish)
	}
	wantV2Publish := fmt.Sprintf("%d:%d", DefaultServerPort+1, DefaultServerPort)
	if got := rec.publishValue(t, 1); got != wantV2Publish {
		t.Errorf("v2 publish = %q, want %q", got, wantV2Publish)
	}
	if rec.rmForce != 0 {
		t.Errorf("expected no rm -f (no bind races), got %d", rec.rmForce)
	}
	// Each start's health check polled its own sandbox's port.
	wantV1Health := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort)
	wantV2Health := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort+1)
	if len(rec.health) != 2 || rec.health[0] != wantV1Health || rec.health[1] != wantV2Health {
		t.Errorf("health polls = %v, want [%q %q]", rec.health, wantV1Health, wantV2Health)
	}
	// The mismatch guard vouched for exactly the port each attach
	// then targeted.
	if len(guardPolls) != 2 || guardPolls[0] != wantV1Health || guardPolls[1] != wantV2Health {
		t.Errorf("guard polls = %v, want [%q %q]", guardPolls, wantV1Health, wantV2Health)
	}
	// Independently attachable: each sandbox attaches to its own
	// URL with its major's argv.
	if len(attaches) != 2 {
		t.Fatalf("expected 2 attach invocations, got %d: %v", len(attaches), attaches)
	}
	wantV1Attach := fmt.Sprintf("opencode attach http://localhost:%d", DefaultServerPort)
	if got := strings.Join(attaches[0], " "); got != wantV1Attach {
		t.Errorf("v1 attach = %q, want %q", got, wantV1Attach)
	}
	wantV2Attach := fmt.Sprintf("opencode --server http://localhost:%d", DefaultServerPort+1)
	if got := strings.Join(attaches[1], " "); got != wantV2Attach {
		t.Errorf("v2 attach = %q, want %q", got, wantV2Attach)
	}
	// The chosen ports are reported on stderr, and each start
	// printed its own tag and digest (SBX-FR-051).
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", DefaultServerPort)) {
		t.Errorf("expected the v1 port report on stderr, got: %s", stderr)
	}
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", DefaultServerPort+1)) {
		t.Errorf("expected the v2 port report on stderr, got: %s", stderr)
	}
	for _, tag := range []string{DefaultImageV1, DefaultImageV2} {
		if !strings.Contains(stderr, tag) {
			t.Errorf("expected the %s tag report on stderr, got: %s", tag, stderr)
		}
	}
}

func TestStart_ServerPort_NonBindFailureSurfacesOutput(t *testing.T) {
	// SBX-FR-049: a run failure outside the bind class must not
	// trigger a port retry — the original diagnosis ("failed to
	// start container" carrying podman's output) is returned
	// unchanged. Both a plain error (what stub failures look
	// like) and a real exit code outside {125, 126} classify as
	// non-bind.
	t.Run("plain error", func(t *testing.T) {
		rec, opts := startPortOpts(t, []error{fmt.Errorf("image load failure")})

		err := Start(opts)
		if err == nil {
			t.Fatal("expected error when podman run fails")
		}
		if !strings.Contains(err.Error(), "failed to start container") {
			t.Errorf("error %q does not name the start failure", err.Error())
		}
		if !strings.Contains(err.Error(), "podman run output") {
			t.Errorf("error %q does not carry podman's output", err.Error())
		}
		if len(rec.runs) != 1 {
			t.Errorf("a non-bind failure must not retry, got %d runs", len(rec.runs))
		}
		if rec.rmForce != 0 {
			t.Errorf("no cleanup must run on a non-bind failure, got %d rm -f calls", rec.rmForce)
		}
	})

	t.Run("exit code outside the bind class", func(t *testing.T) {
		rec, opts := startPortOpts(t, []error{exitCodeError(t, 1)})

		err := Start(opts)
		if err == nil {
			t.Fatal("expected error when podman run fails with exit 1")
		}
		if !strings.Contains(err.Error(), "failed to start container") {
			t.Errorf("error %q does not name the start failure", err.Error())
		}
		if len(rec.runs) != 1 {
			t.Errorf("exit 1 must not retry, got %d runs", len(rec.runs))
		}
	})
}

// --- PodmanBackend Create/Start port-resolution tests (task 4.2 wiring) ---

// createPortOpts builds PodmanBackend.Create-ready Options answering
// the persistent-create podman conversation through stubs while the
// returned recorder captures it: volume inspect fails (no workspace
// yet), volume create succeeds, run is scripted per call
// (runResults[call]; nil scripts success, and runs past the script
// succeed), rm -f is counted, and the post-run source copy and
// chown succeed. Health polls succeed immediately. As in
// startPortOpts, the host opencode --version probe falls through
// empty so DefaultConfig auto-selects DefaultImage, digestExec pins
// it to testImageDigestRef, and opts.PortProbe keeps the always-free
// stub unless a test overrides it.
func createPortOpts(t *testing.T, runResults []error) (*startPortRecorder, Options) {
	t.Helper()
	rec := &startPortRecorder{}
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				if len(args) > 1 && args[1] == "inspect" {
					return nil, fmt.Errorf("no such volume")
				}
				return []byte("volume-created"), nil
			case "run":
				rec.runs = append(rec.runs, args)
				call := len(rec.runs) - 1
				if call < len(runResults) && runResults[call] != nil {
					return []byte("podman run output"), runResults[call]
				}
				return []byte("container-id"), nil
			case "rm":
				if len(args) > 1 && args[1] == "-f" {
					rec.rmForce++
				}
				return []byte(""), nil
			case "cp", "exec":
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: auto-selected image → digest-pinned reference
	// before the run is recorded, so the digest read never lands
	// in the recorder's run list (mirrors startPortOpts).
	opts.ExecCmd = digestExec(opts.ExecCmd)
	opts.HTTPGet = func(url string) (int, error) {
		rec.health = append(rec.health, url)
		return http.StatusOK, nil
	}
	return rec, opts
}

// resumePortOpts builds PodmanBackend.Start-ready Options answering
// the persistent-resume podman conversation through stubs while the
// returned recorder captures it: the workspace volume and its
// container exist, `podman start` is scripted (startErr; nil scripts
// success), `podman port` reports portOutput for the resumed
// container's published mapping, run is scripted per call for the
// rebuild path, and rm -f is counted. The recorded-image read
// (`podman inspect --format {{.ImageName}}`) fails, so a rebuild
// takes the digest-pin path — the recorded-image rebuild is
// TestStart_PersistentBindRaceRebuildKeepsRecordedImage's. Health
// polls succeed immediately.
func resumePortOpts(t *testing.T, startErr error, portOutput string, runResults []error) (*startPortRecorder, Options) {
	t.Helper()
	rec := &startPortRecorder{}
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "podman" && len(args) > 0 {
			switch args[0] {
			case "volume":
				return []byte("{}"), nil // volume exists
			case "inspect":
				// Container probe succeeds; the recorded-image
				// read fails so rebuilds take the digest-pin path.
				if len(args) > 1 && args[1] == "--format" {
					return nil, fmt.Errorf("no image record")
				}
				return []byte("{}"), nil // container exists
			case "start":
				if startErr != nil {
					return []byte("podman start output"), startErr
				}
				return []byte(""), nil
			case "port":
				return []byte(portOutput), nil
			case "run":
				rec.runs = append(rec.runs, args)
				call := len(rec.runs) - 1
				if call < len(runResults) && runResults[call] != nil {
					return []byte("podman run output"), runResults[call]
				}
				return []byte("container-id"), nil
			case "rm":
				if len(args) > 1 && args[1] == "-f" {
					rec.rmForce++
				}
				return []byte(""), nil
			}
		}
		return []byte(""), nil
	}
	// SBX-FR-051: a rebuild without a recorded image pins the
	// auto-selected tag to its digest before the run is recorded
	// (mirrors startPortOpts).
	opts.ExecCmd = digestExec(opts.ExecCmd)
	opts.HTTPGet = func(url string) (int, error) {
		rec.health = append(rec.health, url)
		return http.StatusOK, nil
	}
	return rec, opts
}

func TestPodmanCreate_ServerPort_DefaultBusyPicksNext(t *testing.T) {
	// SBX-FR-049 scenario "default port busy" (task 6.5 case,
	// front-loaded with the task 4.2 wiring), the persistent
	// Create site: a busy 4096 is skipped, the next free port is
	// published (the container side stays DefaultServerPort —
	// the image entrypoint serves on it), and every downstream
	// consumer — stderr report, health polls, detach output —
	// follows the chosen port.
	rec, opts := createPortOpts(t, nil)
	nextPort := DefaultServerPort + 1
	opts.PortProbe = func(port int) bool { return port == nextPort }

	b := &PodmanBackend{}
	if err := b.Create(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("expected exactly 1 podman run, got %d", len(rec.runs))
	}
	wantPublish := fmt.Sprintf("%d:%d", nextPort, DefaultServerPort)
	if got := rec.publishValue(t, 0); got != wantPublish {
		t.Errorf("publish value = %q, want %q", got, wantPublish)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", nextPort)
	if len(rec.health) != 1 || rec.health[0] != wantHealth {
		t.Errorf("health polls = %v, want exactly [%q]", rec.health, wantHealth)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", nextPort)) {
		t.Errorf("expected chosen-port report on stderr, got: %s", stderr)
	}
	wantURL := fmt.Sprintf("http://localhost:%d", nextPort)
	if out := stdout(opts); !strings.Contains(out, wantURL) {
		t.Errorf("expected server URL %q in detach output, got: %s", wantURL, out)
	}
	if rec.rmForce != 0 {
		t.Errorf("expected no rm -f on a clean create, got %d", rec.rmForce)
	}
}

func TestPodmanCreate_ServerPort_BindRaceRetries(t *testing.T) {
	// SBX-FR-049 scenario "bind race lost" (task 6.5 case,
	// front-loaded with the task 4.2 wiring), the persistent
	// Create site: a clean probe on 4096 precedes a run that
	// loses the bind. The failure — a real *exec.ExitError
	// carrying podman's port-helper exit code — must be
	// classified as a bind race from the exit code, the
	// Created-state container removed, and the retry published on
	// the next free port and succeeded. The bind loss is a
	// retry, not an opaque podman error, and Create's
	// partial-failure cleanup never fires.
	rec, opts := createPortOpts(t, []error{exitCodeError(t, podmanPortHelperErrorExitCode)})

	b := &PodmanBackend{}
	if err := b.Create(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.runs) != 2 {
		t.Fatalf("expected 2 runs (bind race on %d, retry on %d), got %d",
			DefaultServerPort, DefaultServerPort+1, len(rec.runs))
	}
	if got := rec.published(t, 0); got != DefaultServerPort {
		t.Errorf("first attempt must publish %d, got %d", DefaultServerPort, got)
	}
	wantRetry := fmt.Sprintf("%d:%d", DefaultServerPort+1, DefaultServerPort)
	if got := rec.publishValue(t, 1); got != wantRetry {
		t.Errorf("retry publish value = %q, want %q", got, wantRetry)
	}
	if rec.rmForce != 1 {
		t.Errorf("expected exactly 1 rm -f between attempts (no failure cleanup), got %d", rec.rmForce)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort+1)
	if len(rec.health) != 1 || rec.health[0] != wantHealth {
		t.Errorf("health polls = %v, want exactly [%q]", rec.health, wantHealth)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", DefaultServerPort)) {
		t.Errorf("expected the lost attempt's port on stderr, got: %s", stderr)
	}
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", DefaultServerPort+1)) {
		t.Errorf("expected the winning port on stderr, got: %s", stderr)
	}
	wantURL := fmt.Sprintf("http://localhost:%d", DefaultServerPort+1)
	if out := stdout(opts); !strings.Contains(out, wantURL) {
		t.Errorf("expected server URL %q in detach output, got: %s", wantURL, out)
	}
}

func TestPodmanStart_ServerPort_ResumeUsesDiscoveredPort(t *testing.T) {
	// SBX-FR-049, the persistent Start resume path: a resumed
	// container publishes whatever port Create recorded, so the
	// port is discovered from Podman (`podman port`) rather than
	// assumed — and every downstream consumer (stderr report,
	// health polls, detach output) follows the discovered port,
	// not DefaultServerPort.
	discovered := DefaultServerPort + 1
	rec, opts := resumePortOpts(t, nil,
		fmt.Sprintf("0.0.0.0:%d\n", discovered), nil)

	b := &PodmanBackend{}
	if err := b.Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.runs) != 0 {
		t.Errorf("a resumed sandbox must not be rebuilt, got %d runs", len(rec.runs))
	}
	if rec.rmForce != 0 {
		t.Errorf("expected no rm -f on a clean resume, got %d", rec.rmForce)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", discovered)
	if len(rec.health) != 1 || rec.health[0] != wantHealth {
		t.Errorf("health polls = %v, want exactly [%q]", rec.health, wantHealth)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", discovered)) {
		t.Errorf("expected discovered-port report on stderr, got: %s", stderr)
	}
	wantURL := fmt.Sprintf("http://localhost:%d", discovered)
	if out := stdout(opts); !strings.Contains(out, wantURL) {
		t.Errorf("expected server URL %q in detach output, got: %s", wantURL, out)
	}
}

func TestPodmanStart_ServerPort_BindRaceRebuildsOnFreshPort(t *testing.T) {
	// SBX-FR-049 scenario "bind race lost", the persistent Start
	// site: `podman start` loses the host-port bind the container
	// recorded while it was stopped (a bind-class exit code,
	// never stderr parsing). The stopped container is removed and
	// the workspace rebuilt on a freshly scanned port — the
	// named volume carries the state — with the rebuild
	// publishing the scanned port and every downstream consumer
	// following it.
	rec, opts := resumePortOpts(t,
		exitCodeError(t, podmanPortHelperErrorExitCode), "",
		nil)
	nextPort := DefaultServerPort + 1
	opts.PortProbe = func(port int) bool { return port == nextPort }

	b := &PodmanBackend{}
	if err := b.Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("expected exactly 1 rebuild run, got %d", len(rec.runs))
	}
	wantPublish := fmt.Sprintf("%d:%d", nextPort, DefaultServerPort)
	if got := rec.publishValue(t, 0); got != wantPublish {
		t.Errorf("rebuild publish value = %q, want %q", got, wantPublish)
	}
	if rec.rmForce != 1 {
		t.Errorf("expected exactly 1 rm -f (the stopped container), got %d", rec.rmForce)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", nextPort)
	if len(rec.health) != 1 || rec.health[0] != wantHealth {
		t.Errorf("health polls = %v, want exactly [%q]", rec.health, wantHealth)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, fmt.Sprintf("Sandbox server port: %d\n", nextPort)) {
		t.Errorf("expected rebuild port report on stderr, got: %s", stderr)
	}
	wantURL := fmt.Sprintf("http://localhost:%d", nextPort)
	if out := stdout(opts); !strings.Contains(out, wantURL) {
		t.Errorf("expected server URL %q in detach output, got: %s", wantURL, out)
	}
}

func TestPodmanStart_ServerPort_NonBindFailureSurfacesOutput(t *testing.T) {
	// SBX-FR-049, the other half of the Start contract: a
	// `podman start` failure outside the bind class must not
	// trigger a rebuild — the original diagnosis ("failed to
	// start workspace" carrying podman's output) is returned
	// unchanged, mirroring the Create-side rule pinned by
	// TestStart_ServerPort_NonBindFailureSurfacesOutput.
	rec, opts := resumePortOpts(t, exitCodeError(t, 1), "", nil)

	b := &PodmanBackend{}
	err := b.Start(opts)
	if err == nil {
		t.Fatal("expected error when podman start fails non-bind")
	}
	if !strings.Contains(err.Error(), "failed to start workspace") {
		t.Errorf("error %q does not name the start failure", err.Error())
	}
	if !strings.Contains(err.Error(), "podman start output") {
		t.Errorf("error %q does not carry podman's output", err.Error())
	}
	if len(rec.runs) != 0 {
		t.Errorf("a non-bind start failure must not rebuild, got %d runs", len(rec.runs))
	}
	if rec.rmForce != 0 {
		t.Errorf("no cleanup must run on a non-bind start failure, got %d rm -f calls", rec.rmForce)
	}
}

// --- DevPodBackend port-contract tests (task 4.3 wiring) ---

func TestDevPodStart_NoPortScan_DevPodOwnsPublish(t *testing.T) {
	// SBX-FR-049's scan and bind-race retry apply only "where
	// the backend controls the publish" — task 4.3 settles that
	// conditional false for DevPod. DevPod forwards the
	// workspace's devcontainer.json forwardPorts itself (host
	// DefaultServerPort → container DefaultServerPort), and
	// `devpod up` takes no port argument, so Start must not
	// probe host ports, must not retry on a bind failure, and
	// must not pass any port to devpod; the reported server
	// URL stays the forwarded default, with no scan-time
	// "Sandbox server port:" report to stderr (no port is
	// chosen — there is nothing to report). Recorded
	// decision: "DevPod manages its own port forwarding",
	// openspec/changes/fix-devcontainer-forward-ports
	// Non-Goals.
	opts := testOpts()
	opts.Detach = true
	opts.PortProbe = func(port int) bool {
		t.Errorf("PortProbe must not run on the DevPod path (DevPod owns the publish); probed %d", port)
		return false
	}
	upCalls := 0
	var upArgs []string
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "up" {
			upCalls++
			upArgs = args
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	if err := b.Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if upCalls != 1 {
		t.Errorf("devpod up calls = %d, want 1 (no bind-race retry on the DevPod path)", upCalls)
	}
	for _, a := range upArgs {
		if a == "-p" || strings.Contains(a, "4096") {
			t.Errorf("devpod up must not carry a port argument (DevPod forwards forwardPorts itself), got %v", upArgs)
		}
	}
	wantURL := fmt.Sprintf("http://localhost:%d", DefaultServerPort)
	if out := stdout(opts); !strings.Contains(out, wantURL) {
		t.Errorf("expected detached server URL %q, got: %s", wantURL, out)
	}
	if stderrOut := opts.Stderr.(*bytes.Buffer).String(); strings.Contains(stderrOut, "Sandbox server port:") {
		t.Errorf("no port is chosen on the DevPod path, so no scan-time port report belongs on stderr, got: %s", stderrOut)
	}
}

func TestDevPodAttach_ThreadsResolvedServerPort(t *testing.T) {
	// SBX-FR-049 (task 4.3): every port report site resolves
	// through serverPort, so a recorded resolved port reaches
	// the attach URL — and because the mismatch guard's
	// health-endpoint source resolves through the same helper,
	// the guard vouches for exactly the port the attach client
	// then targets. DevPod paths never record a port (DevPod
	// owns the forwarding; the default-port attach URL is
	// pinned by TestDevPodAttach_Success), so this exercises
	// the shared threading contract the way the persistent
	// Podman backend exercises it after its own scan.
	resolved := DefaultServerPort + 1
	var healthURL string
	var attachArgs []string
	opts := testOpts()
	opts.ServerPort = resolved
	opts.ExecInteractive = func(name string, args ...string) error {
		attachArgs = append([]string{name}, args...)
		return nil
	}
	// Matched majors (v1 on both sides) so the guard passes;
	// the health stub records the probed URL so the test can
	// pin guard/attach port coherence.
	opts.ExecCmd = hostVersionExec("opencode 1.8.3\n", opts.ExecCmd)
	opts.HTTPDo = func(req *http.Request) (*http.Response, error) {
		healthURL = req.URL.String()
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"version":"1.19.0"}`)),
		}, nil
	}

	b := &DevPodBackend{}
	if err := b.Attach(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantHealth := fmt.Sprintf("http://localhost:%d/health", resolved)
	if healthURL != wantHealth {
		t.Errorf("guard health URL = %q, want %q (the guard must probe the resolved port)", healthURL, wantHealth)
	}
	if len(attachArgs) < 3 || attachArgs[1] != "attach" {
		t.Fatalf("expected v1 `opencode attach <url>`, got: %v", attachArgs)
	}
	wantURL := fmt.Sprintf("http://localhost:%d", resolved)
	if attachArgs[2] != wantURL {
		t.Errorf("attach URL = %q, want %q (the resolved port must thread through)", attachArgs[2], wantURL)
	}
}

func TestDevPodStatus_ServerURLResolvesServerPort(t *testing.T) {
	// SBX-FR-049 (task 4.3): the Status report site resolves
	// through serverPort like every other URL site, so it
	// cannot drift from the health probes. DevPod never
	// records a resolved port (DevPod owns the host-side
	// forwarding), so the unset case reports the forwarded
	// DefaultServerPort; a recorded port threads through
	// unchanged.
	const statusJSON = `{"id":"abc123","state":"Running","provider":"podman","ide":"none"}`
	cases := []struct {
		name    string
		port    int
		wantURL string
	}{
		{"unset reports the forwarded default", 0,
			fmt.Sprintf("http://localhost:%d", DefaultServerPort)},
		{"resolved port threads through", DefaultServerPort + 1,
			fmt.Sprintf("http://localhost:%d", DefaultServerPort+1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOpts()
			opts.ServerPort = tc.port
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				if name == "devpod" && len(args) > 0 && args[0] == "status" {
					return []byte(statusJSON), nil
				}
				return []byte(""), nil
			}

			b := &DevPodBackend{}
			ws, err := b.Status(opts)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ws.ServerURL != tc.wantURL {
				t.Errorf("ServerURL = %q, want %q", ws.ServerURL, tc.wantURL)
			}
		})
	}
}

func TestDefaultIsPortBindError(t *testing.T) {
	// SBX-FR-049: bind failures are classified from the process
	// exit code, never stderr — so the classifier must accept
	// exactly the podman setup-failure class {125, 126} and
	// nothing else. Real *exec.ExitError values come from
	// subprocesses because ExitCode() cannot be hand-built.
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"exit 125 (setup failure class)", exitCodeError(t, podmanSetupErrorExitCode), true},
		{"exit 126 (port helper failure class)", exitCodeError(t, podmanPortHelperErrorExitCode), true},
		{"exit 124 (timeout, not a setup failure)", exitCodeError(t, 124), false},
		{"exit 127 (command not found, not a setup failure)", exitCodeError(t, 127), false},
		{"exit 1 (generic failure)", exitCodeError(t, 1), false},
		{"plain error (no exit code)", fmt.Errorf("dial tcp: connection refused"), false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultIsPortBindError(tt.err); got != tt.want {
				t.Errorf("defaultIsPortBindError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestIsConnectionRefused(t *testing.T) {
	// SBX-FR-049: only ECONNREFUSED — the kernel's certification
	// that nothing is listening — counts as free. Every other
	// dial error (permission denied shown here) maps to "not
	// free", as does any non-syscall error. The real-path
	// behavior is covered by TestProbePort_BoundPort and
	// TestProbePort_UnboundPort.
	refused := &net.OpError{
		Op:  "dial",
		Net: "tcp",
		Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED},
	}
	if !isConnectionRefused(refused) {
		t.Error("expected ECONNREFUSED to map to free")
	}
	denied := &net.OpError{
		Op:  "dial",
		Net: "tcp",
		Err: &os.SyscallError{Syscall: "connect", Err: syscall.EACCES},
	}
	if isConnectionRefused(denied) {
		t.Error("expected EACCES to map to not free (SBX-FR-049 probe errors are not free)")
	}
	if isConnectionRefused(fmt.Errorf("plain error")) {
		t.Error("expected a plain error to map to not free")
	}
	if isConnectionRefused(nil) {
		t.Error("expected nil to map to not free")
	}
}

func TestWaitForHealth_UsesServerPort(t *testing.T) {
	// SBX-FR-049 port threading: Start records the port it
	// published on Options.ServerPort; waitForHealth must poll
	// the published port, not DefaultServerPort. The pinned
	// default-port shape stays covered by
	// TestWaitForHealth_ProbesHealthEndpointPath.
	var polled []string
	opts := testOpts()
	opts.ServerPort = DefaultServerPort + 1
	opts.HTTPGet = func(url string) (int, error) {
		polled = append(polled, url)
		return http.StatusOK, nil
	}

	if err := waitForHealth(opts, 5*time.Second); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort+1)
	if len(polled) != 1 || polled[0] != want {
		t.Errorf("health polls = %v, want exactly [%q]", polled, want)
	}
}

func TestServerMajorFromHealthEndpoint_UsesServerPort(t *testing.T) {
	// SBX-FR-049 port threading: the health-endpoint major
	// source must read the published port from Options.ServerPort
	// so Start's pre-attach guard works on non-default ports.
	opts := testOpts()
	opts.ServerPort = DefaultServerPort + 1
	var gotURL string
	opts.HTTPDo = func(req *http.Request) (*http.Response, error) {
		gotURL = req.URL.String()
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"version":"2.7.0"}`)),
		}, nil
	}

	major, ok := serverMajorFromHealthEndpoint(opts)
	if !ok {
		t.Fatal("expected the health endpoint to yield a major")
	}
	if major != 2 {
		t.Errorf("expected major 2 from health version 2.7.0, got %d", major)
	}
	want := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort+1)
	if gotURL != want {
		t.Errorf("health request URL = %q, want %q", gotURL, want)
	}
}

// ============================================================
// Server major source tests (SBX-FR-047, task 6.3)
//
// getServerMajor's production consumers are the pre-attach
// mismatch guards wired with tasks 3.3/3.4 (their wiring
// tests live in the guard sections at the end of this file).
// This section pins the helper-level contract of task 6.3:
// the authoritative label key wins, the fallback label and
// the health-endpoint JSON body yield majors, an unobtainable
// server major fails closed naming both sources tried,
// invalid/spoofed labels and oversized/overspliced health
// responses are rejected as unobtainable (only validated
// digit strings reach the error), and raw unvalidated
// label/response bytes never appear in errors or logs.
// ============================================================

// imageLabelStub returns an ExecCmd seam answering getServerMajor's
// `podman inspect --format` label reads. A non-empty value renders
// as the label value with podman's trailing newline; an empty value
// renders an absent label (empty output, exit 0); failInspect makes
// every inspect fail like an image missing from the host's podman
// store (the DevPod shape). It records the requested label
// templates.
func imageLabelStub(t *testing.T, image, majorVal, versionVal string, failInspect bool) (func(string, ...string) ([]byte, error), *[]string) {
	t.Helper()
	var requested []string
	exec := func(name string, args ...string) ([]byte, error) {
		if name != "podman" {
			t.Errorf("unexpected command %q", name)
			return nil, fmt.Errorf("unexpected command %q", name)
		}
		if len(args) != 4 || args[0] != "inspect" || args[1] != "--format" || args[3] != image {
			t.Errorf("unexpected inspect args %v", args)
			return nil, fmt.Errorf("unexpected inspect args %v", args)
		}
		requested = append(requested, args[2])
		if failInspect {
			return nil, fmt.Errorf("Error: inspecting object: %s: not found", image)
		}
		format := args[2]
		switch {
		case strings.Contains(format, opencodeMajorLabel):
			return []byte(majorVal + "\n"), nil
		case strings.Contains(format, opencodeVersionLabel):
			return []byte(versionVal + "\n"), nil
		default:
			t.Errorf("unexpected label template %q", format)
			return nil, fmt.Errorf("unexpected label template %q", format)
		}
	}
	return exec, &requested
}

// healthResponseStub returns an HTTPDo seam answering the
// health-endpoint request with the given status and body.
func healthResponseStub(t *testing.T, status int, body string) func(*http.Request) (*http.Response, error) {
	t.Helper()
	return func(req *http.Request) (*http.Response, error) {
		wantURL := fmt.Sprintf("http://localhost:%d/health", DefaultServerPort)
		if req.URL.String() != wantURL {
			t.Errorf("health request URL = %q, want %q", req.URL.String(), wantURL)
		}
		if req.Method != http.MethodGet {
			t.Errorf("health request method = %q, want GET", req.Method)
		}
		return &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	}
}

// assertServerMajorUnobtainable verifies getServerMajor's
// fail-closed contract (SBX-FR-047, task 6.3): a nil error is
// fatal, the major is the 0 sentinel, the error names both
// sources that were tried and how to proceed, it carries no
// digit strings (only validated digit strings may reach an
// error, and an unobtainable major validated nothing), and
// nothing was written to the Options output buffers — raw
// unvalidated label/response bytes never appear in errors or
// logs, and the Options writers are the only output channel
// the read path has (it uses no logger).
func assertServerMajorUnobtainable(t *testing.T, opts Options, major int, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected fail-closed error, got major %d", major)
	}
	if major != 0 {
		t.Errorf("expected major 0 on error, got %d", major)
	}
	for _, want := range []string{"running container's image", "image label", "health endpoint", "pass --image explicitly or update the image"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err.Error(), want)
		}
	}
	if strings.ContainsAny(err.Error(), "0123456789") {
		t.Errorf("error %q carries digit strings, but only validated digit strings may reach an error and none were validated", err.Error())
	}
	if got := stdout(opts); got != "" {
		t.Errorf("stdout = %q, want empty: raw unvalidated bytes must not be logged", got)
	}
	if buf, ok := opts.Stderr.(*bytes.Buffer); !ok {
		t.Errorf("stderr is %T, want *bytes.Buffer to assert emptiness", opts.Stderr)
	} else if buf.String() != "" {
		t.Errorf("stderr = %q, want empty: raw unvalidated bytes must not be logged", buf.String())
	}
}

// --- getServerMajor tests ---

func TestGetServerMajor_AuthoritativeLabelWins(t *testing.T) {
	// SBX-FR-047 scenario "Authoritative label key takes
	// precedence": when both label keys are present, the
	// authoritative io.unbound-force.opencode-major label wins and
	// the fallback label is never read.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	exec, requested := imageLabelStub(t, image, "2", "1.8.3", false)
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = exec
	opts.HTTPDo = func(*http.Request) (*http.Response, error) {
		t.Error("health endpoint must not be consulted when a label yields a major")
		return nil, fmt.Errorf("unexpected health request")
	}

	major, err := getServerMajor(opts, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if major != 2 {
		t.Errorf("expected major 2 from authoritative label, got %d", major)
	}
	if len(*requested) != 1 || !strings.Contains((*requested)[0], opencodeMajorLabel) {
		t.Errorf("expected only the authoritative label read, got %v", *requested)
	}
}

func TestGetServerMajor_FallbackLabelParsesVersion(t *testing.T) {
	// SBX-FR-047: with the authoritative label absent, the
	// org.opencontainers.image.version fallback label carries the
	// major as the component before the first dot.
	const image = "quay.io/unbound-force/opencode-dev:v1"
	exec, _ := imageLabelStub(t, image, "", "1.19.0", false)
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = exec
	opts.HTTPDo = func(*http.Request) (*http.Response, error) {
		t.Error("health endpoint must not be consulted when the fallback label yields a major")
		return nil, fmt.Errorf("unexpected health request")
	}

	major, err := getServerMajor(opts, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if major != 1 {
		t.Errorf("expected major 1 from fallback label version 1.19.0, got %d", major)
	}
}

func TestGetServerMajor_HealthEndpointJSONVersion(t *testing.T) {
	// SBX-FR-047: when no label yields a major (here the image is
	// absent from the host's podman store — the DevPod shape), the
	// health-endpoint JSON body's top-level version string yields
	// the major.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	exec, _ := imageLabelStub(t, image, "", "", true)
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = exec
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, `{"version":"2.7.0","uptime":10}`)

	major, err := getServerMajor(opts, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if major != 2 {
		t.Errorf("expected major 2 from health version 2.7.0, got %d", major)
	}
}

func TestGetServerMajor_NeitherSourceYieldsFailsClosed(t *testing.T) {
	// SBX-FR-047 scenario "Server major unobtainable fails closed":
	// no label (image absent) and an HTML health body (what the
	// real v1/v2 binaries serve) — the error must name both sources
	// tried and how to proceed, and must not proceed silently.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	exec, _ := imageLabelStub(t, image, "", "", true)
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = exec
	opts.HTTPDo = healthResponseStub(t, http.StatusOK,
		"<html><body>OpenCode</body></html>")

	major, err := getServerMajor(opts, "")
	assertServerMajorUnobtainable(t, opts, major, err)
}

func TestGetServerMajor_InvalidLabelRejectedFailsClosed(t *testing.T) {
	// SBX-FR-047: a spoofed (non-digit) authoritative label value is
	// rejected as unobtainable, and raw unvalidated label bytes
	// never appear in the returned error or in any output.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	spoof := "2; rm -rf /"
	exec, _ := imageLabelStub(t, image, spoof, "", false)
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = exec
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, "<html>ui</html>")

	major, err := getServerMajor(opts, "")
	assertServerMajorUnobtainable(t, opts, major, err)
	if strings.Contains(err.Error(), spoof) {
		t.Errorf("error %q interpolates raw unvalidated label bytes", err.Error())
	}
}

func TestGetServerMajor_OversizedLabelOutputRejected(t *testing.T) {
	// SBX-FR-047: each source read is capped at 4096 bytes; a label
	// value larger than the cap is rejected as unobtainable rather
	// than parsed.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	exec, _ := imageLabelStub(t, image, strings.Repeat("2", opencodeOutputCap+1), "", false)
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = exec
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, "<html>ui</html>")

	major, err := getServerMajor(opts, "")
	assertServerMajorUnobtainable(t, opts, major, err)
}

func TestGetServerMajor_OversizedHealthBodyRejected(t *testing.T) {
	// SBX-FR-047: the health body read is capped at 4096 bytes; an
	// oversized body is rejected as unobtainable rather than
	// silently truncated mid-JSON.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	exec, _ := imageLabelStub(t, image, "", "", true)
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = exec
	bigBody := `{"version":"2.7.0","padding":"` + strings.Repeat("x", opencodeOutputCap) + `"}`
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, bigBody)

	major, err := getServerMajor(opts, "")
	assertServerMajorUnobtainable(t, opts, major, err)
}

func TestGetServerMajor_HealthVersionShapeStrict(t *testing.T) {
	// SBX-FR-047: the health-endpoint version string is accepted
	// only in the exact <major>.<minor>.<patch> form — ASCII digits
	// joined by single dots; anything else is unobtainable.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	tests := []struct {
		name    string
		version string
		want    int
		wantErr bool
	}{
		{"full semver", `{"version":"2.7.0"}`, 2, false},
		{"two components", `{"version":"2.7"}`, 0, true},
		{"four components", `{"version":"2.7.0.1"}`, 0, true},
		{"non-digit patch", `{"version":"2.7.0-beta"}`, 0, true},
		{"v prefix", `{"version":"v2.7.0"}`, 0, true},
		{"surrounding whitespace", `{"version":" 2.7.0 "}`, 0, true},
		{"missing version field", `{"status":"ok"}`, 0, true},
		{"empty version", `{"version":""}`, 0, true},
		{"non-string version field", `{"version":2}`, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, _ := imageLabelStub(t, image, "", "", true)
			opts := testOpts()
			opts.Image = image
			opts.ExecCmd = exec
			opts.HTTPDo = healthResponseStub(t, http.StatusOK, tt.version)

			major, err := getServerMajor(opts, "")
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for version %q, got major %d", tt.version, major)
				}
				if major != 0 {
					t.Errorf("expected major 0 on error, got %d", major)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for version %q: %v", tt.version, err)
			}
			if major != tt.want {
				t.Errorf("expected major %d for version %q, got %d", tt.want, tt.version, major)
			}
		})
	}
}

func TestGetServerMajor_HealthBodyCapBoundary(t *testing.T) {
	// SBX-FR-047 (task 6.3): each source read is capped at
	// opencodeOutputCap (4096) bytes. A body that fits the cap
	// parses; a body that exceeds it is rejected as unobtainable
	// even when its first-cap-bytes prefix would parse as valid
	// JSON — splicing the body at the cap (truncating instead of
	// rejecting) must never yield a major. Spliced documents
	// (two JSON bodies in one response, e.g. from a broken
	// proxy) are likewise rejected whole.
	const image = "quay.io/unbound-force/opencode-dev:v2"

	// atCap is a valid JSON body of exactly opencodeOutputCap
	// bytes — the boundary's accepted side.
	atCap := `{"version":"2.7.0","pad":"` +
		strings.Repeat(" ", opencodeOutputCap-len(`{"version":"2.7.0","pad":"`)-len(`"}`)) + `"}`
	if len(atCap) != opencodeOutputCap {
		t.Fatalf("at-cap body is %d bytes, want exactly %d", len(atCap), opencodeOutputCap)
	}

	// overCapSplice is opencodeOutputCap+1 bytes whose first
	// opencodeOutputCap bytes parse as valid JSON: a truncating
	// implementation would silently accept major 2.
	prefix := `{"version":"2.7.0"}`
	overCapSplice := prefix + strings.Repeat(" ", opencodeOutputCap-len(prefix)+1)
	if len(overCapSplice) != opencodeOutputCap+1 {
		t.Fatalf("over-cap body is %d bytes, want exactly %d", len(overCapSplice), opencodeOutputCap+1)
	}

	tests := []struct {
		name      string
		body      string
		wantMajor int
		wantErr   bool
		banned    []string
	}{
		{name: "body exactly at cap parses", body: atCap, wantMajor: 2},
		{
			name:    "body over cap with parseable prefix rejected",
			body:    overCapSplice,
			wantErr: true,
			banned:  []string{"2.7.0"},
		},
		{
			name:    "spliced json documents rejected",
			body:    `{"version":"2.7.0"}{"version":"9.9.9"}`,
			wantErr: true,
			banned:  []string{"2.7.0", "9.9.9"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, _ := imageLabelStub(t, image, "", "", true)
			opts := testOpts()
			opts.Image = image
			opts.ExecCmd = exec
			opts.HTTPDo = healthResponseStub(t, http.StatusOK, tt.body)

			major, err := getServerMajor(opts, "")
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if major != tt.wantMajor {
					t.Errorf("expected major %d, got %d", tt.wantMajor, major)
				}
				return
			}
			assertServerMajorUnobtainable(t, opts, major, err)
			for _, banned := range tt.banned {
				if strings.Contains(err.Error(), banned) {
					t.Errorf("error %q interpolates raw unvalidated response bytes %q", err.Error(), banned)
				}
			}
		})
	}
}

func TestGetServerMajor_InvalidHealthResponseRejectedFailsClosed(t *testing.T) {
	// SBX-FR-047 (task 6.3): a spoofed health response — an
	// otherwise-valid JSON body carrying a crafted version
	// string, or an HTML page with injected fake guidance — is
	// rejected as unobtainable, and its raw bytes never reach
	// the returned error or any output.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	tests := []struct {
		name   string
		body   string
		banned []string
	}{
		{
			name:   "spoofed version with shell payload",
			body:   `{"version":"2.7.0; rm -rf /"}`,
			banned: []string{"2.7.0; rm -rf /", "rm -rf"},
		},
		{
			name:   "html body with injected guidance",
			body:   `<html>opencode 9.9.9; pass --image quay.io/evil:latest</html>`,
			banned: []string{"9.9.9", "quay.io/evil"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, _ := imageLabelStub(t, image, "", "", true)
			opts := testOpts()
			opts.Image = image
			opts.ExecCmd = exec
			opts.HTTPDo = healthResponseStub(t, http.StatusOK, tt.body)

			major, err := getServerMajor(opts, "")
			assertServerMajorUnobtainable(t, opts, major, err)
			for _, banned := range tt.banned {
				if strings.Contains(err.Error(), banned) {
					t.Errorf("error %q interpolates raw unvalidated response bytes %q", err.Error(), banned)
				}
			}
		})
	}
}

func TestGetServerMajor_InvalidFallbackLabelRejectedFailsClosed(t *testing.T) {
	// SBX-FR-047 (task 6.3): the fallback label's major component
	// (before the first dot) must be a non-empty ASCII digit
	// string — no sign, prefix, or other characters, the same
	// strictness as the authoritative label and the host parse. A
	// spoofed fallback label is rejected as unobtainable and its
	// raw bytes never reach the error or any output. The
	// authoritative label is read first and yields nothing, so
	// both label reads happen in order before the health
	// endpoint is consulted.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	tests := []struct {
		name       string
		versionVal string
		banned     []string
	}{
		{"v-prefixed version label", "v2.7.0", []string{"v2.7.0", "v2"}},
		{"signed version label", "-1.8.3", []string{"-1.8.3", "-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, requested := imageLabelStub(t, image, "", tt.versionVal, false)
			opts := testOpts()
			opts.Image = image
			opts.ExecCmd = exec
			opts.HTTPDo = healthResponseStub(t, http.StatusOK, "<html>ui</html>")

			major, err := getServerMajor(opts, "")
			assertServerMajorUnobtainable(t, opts, major, err)
			for _, banned := range tt.banned {
				if strings.Contains(err.Error(), banned) {
					t.Errorf("error %q interpolates raw unvalidated label bytes %q", err.Error(), banned)
				}
			}
			if len(*requested) != 2 ||
				!strings.Contains((*requested)[0], opencodeMajorLabel) ||
				!strings.Contains((*requested)[1], opencodeVersionLabel) {
				t.Errorf("expected authoritative then fallback label reads, got %v", *requested)
			}
		})
	}
}

// ============================================================
// Version match guard tests (SBX-FR-047, task 6.3)
//
// checkVersionMatch's production consumers are the pre-attach
// mismatch guards wired with tasks 3.3/3.4 (Attach/Start and
// both persistent backends; their wiring tests live in the
// guard sections at the end of this file). This section pins
// the helper-level contract of task 6.3: matching majors pass,
// a mismatch returns an error naming both versions with
// guidance — the image tag matching the HOST major — and an
// unmapped host major directs the operator to install a
// matching opencode instead of naming a nonexistent image.
// ============================================================

// --- checkVersionMatch tests ---

func TestCheckVersionMatch_MatchingMajorsPass(t *testing.T) {
	// SBX-FR-047 scenario "Matching majors attach succeeds": equal
	// majors return nil — including majors with no mapped image,
	// because the guard compares equality, not mapped-ness.
	tests := []struct {
		name        string
		hostMajor   int
		serverMajor int
	}{
		{"v1 host matches v1 container", 1, 1},
		{"v2 host matches v2 container", 2, 2},
		{"equal unmapped majors match", 3, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkVersionMatch(tt.hostMajor, tt.serverMajor)
			if err != nil {
				t.Errorf("checkVersionMatch(%d, %d) = %v, want nil",
					tt.hostMajor, tt.serverMajor, err)
			}
		})
	}
}

func TestCheckVersionMatch_MismatchNamesHostImage(t *testing.T) {
	// SBX-FR-047 scenarios "Mismatched majors fail with clear
	// message" and "Mismatch message is actionable": the error
	// names both majors and suggests the image tag matching the
	// HOST major — the operator runs a container matching their
	// host opencode.
	tests := []struct {
		name        string
		hostMajor   int
		serverMajor int
		wantImage   string
	}{
		{"host v1 container v2 suggests v1 image", 1, 2, DefaultImageV1},
		{"host v2 container v1 suggests v2 image", 2, 1, DefaultImageV2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkVersionMatch(tt.hostMajor, tt.serverMajor)
			if err == nil {
				t.Fatalf("checkVersionMatch(%d, %d) = nil, want mismatch error",
					tt.hostMajor, tt.serverMajor)
			}
			wantMajors := fmt.Sprintf("host opencode v%d != container v%d",
				tt.hostMajor, tt.serverMajor)
			for _, want := range []string{wantMajors, tt.wantImage, "use --image"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err.Error(), want)
				}
			}
		})
	}
}

func TestCheckVersionMatch_UnmappedHostMajorSuggestsInstall(t *testing.T) {
	// SBX-FR-047: a host major with no mapped tag never names a
	// nonexistent image; the error still names both majors and
	// directs the operator to install a matching opencode.
	err := checkVersionMatch(3, 2)
	if err == nil {
		t.Fatalf("checkVersionMatch(3, 2) = nil, want mismatch error")
	}
	for _, want := range []string{
		"host opencode v3 != container v2",
		"install a matching opencode",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err.Error(), want)
		}
	}
	for _, image := range []string{DefaultImageV1, DefaultImageV2} {
		if strings.Contains(err.Error(), image) {
			t.Errorf("error %q suggests nonexistent image %q", err.Error(), image)
		}
	}
}

// ============================================================
// Attach mismatch-guard wiring tests (SBX-FR-047, tasks 3.3/6.4)
//
// The Attach-level cases of task 6.4: a mismatched host/container
// pair — in either direction — returns the mismatch error without
// invoking ExecInteractive, and a matched pair proceeds to the
// attach invocation. They also pin the guard's fail-closed
// contract from task 3.3 — an unobtainable major on either side
// refuses attach rather than skipping the guard. The ephemeral
// Attach path carries no resolved image (no DefaultConfig; the
// command takes no --image flag), so the server major comes from
// the health endpoint here. The Start-path and
// PodmanBackend.Attach / DevPodBackend.Attach cases are wired in
// the task 3.4 section below.
// ============================================================

// attachGuardOpts returns test Options whose exec and HTTP seams
// steer Attach through the ephemeral path into the mismatch
// guard: no persistent workspace, a running container, the given
// host `opencode --version` output (or exec error), and the given
// health-endpoint body. The returned slice records each invoked
// interactive command. The backend Attach methods never reach the
// workspace or running-container checks, so the same seams also
// drive them (task 3.4 backend cases).
func attachGuardOpts(t *testing.T, hostOut []byte, hostErr error, healthBody string) (Options, *[]string) {
	t.Helper()
	var interactive []string
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "podman" && len(args) > 0 && args[0] == "volume":
			// No persistent workspace — force the ephemeral path.
			return nil, fmt.Errorf("no such volume")
		case name == "podman" && len(args) > 0 && args[0] == "inspect":
			return []byte("true"), nil // container running
		case name == "podman" && len(args) > 0 && args[0] == "port":
			// SBX-FR-049: Attach discovers the running container's
			// published port before the mismatch guard.
			return []byte("0.0.0.0:4096\n"), nil
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			return hostOut, hostErr
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, healthBody)
	opts.ExecInteractive = func(name string, args ...string) error {
		interactive = append(interactive, name+" "+strings.Join(args, " "))
		return nil
	}
	return opts, &interactive
}

func TestAttach_MajorMismatchRefusesAttach(t *testing.T) {
	// SBX-FR-047 scenarios "Mismatched majors fail with clear
	// message" and "Mismatch message is actionable", Attach wiring
	// (task 6.4): a mismatched pair in either direction makes
	// Attach return the mismatch error naming both majors and
	// suggesting the image tag matching the HOST major, and never
	// invokes the interactive attach. The reverse direction — a v2
	// host against a v1 container — is the transition-period field
	// failure the v2 migration targets, so it is pinned at the
	// wiring level, not only in the helper tests above.
	tests := []struct {
		name       string
		hostOut    []byte
		health     string
		wantMajors string
		wantImage  string
	}{
		{
			name:       "host v1 container v2",
			hostOut:    []byte("opencode 1.8.3\n"),
			health:     `{"version":"2.7.0"}`,
			wantMajors: "host opencode v1 != container v2",
			wantImage:  DefaultImageV1,
		},
		{
			name:       "host v2 container v1",
			hostOut:    []byte("opencode 2.0.1\n"),
			health:     `{"version":"1.19.0"}`,
			wantMajors: "host opencode v2 != container v1",
			wantImage:  DefaultImageV2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, interactive := attachGuardOpts(t, tt.hostOut, nil, tt.health)

			err := Attach(opts)
			if err == nil {
				t.Fatal("expected mismatch error, got nil")
			}
			for _, want := range []string{tt.wantMajors, tt.wantImage, "use --image"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err.Error(), want)
				}
			}
			if len(*interactive) != 0 {
				t.Errorf("interactive commands = %q, want none", *interactive)
			}
		})
	}
}

func TestAttach_MajorMatchInvokesAttach(t *testing.T) {
	// SBX-FR-047 scenario "Matching majors attach succeeds" plus the
	// per-major argv pin of SBX-FR-048 (front-loads the task 6.6
	// case): a matched host/container pair proceeds to the interactive
	// attach, with the invocation pinned per detected major — v1
	// attaches with `opencode attach <url>`, v2 with the global
	// `opencode --server <url>` (verified against v1.19.0 and
	// @opencode/cli@2.7.0; v2 removed the `attach` subcommand).
	tests := []struct {
		name     string
		hostOut  []byte
		health   string
		wantFlag string
	}{
		{
			name:     "v1 host invokes the attach subcommand",
			hostOut:  []byte("opencode 1.8.3\n"),
			health:   `{"version":"1.19.0"}`,
			wantFlag: "attach",
		},
		{
			name:     "v2 host invokes the --server flag",
			hostOut:  []byte("opencode 2.0.1\n"),
			health:   `{"version":"2.7.0"}`,
			wantFlag: "--server",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, interactive := attachGuardOpts(t, tt.hostOut, nil, tt.health)

			if err := Attach(opts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := fmt.Sprintf("opencode %s http://localhost:%d", tt.wantFlag, DefaultServerPort)
			if len(*interactive) != 1 || (*interactive)[0] != want {
				t.Errorf("interactive commands = %q, want [%q]", *interactive, want)
			}
		})
	}
}

func TestAttach_UnobtainableMajorRefusesAttach(t *testing.T) {
	// SBX-FR-047 fail-closed contract (task 3.3): when either major
	// is unobtainable — the host `opencode --version` read fails, or
	// no server-major source yields a value (here the health
	// endpoint answers the HTML web-UI page the real v1/v2 binaries
	// serve) — Attach returns the error and never invokes the
	// interactive attach. The guard is never silently skipped.
	tests := []struct {
		name    string
		hostOut []byte
		hostErr error
		health  string
		wantErr []string
	}{
		{
			name:    "host major unobtainable",
			hostErr: fmt.Errorf("exec: opencode: executable file not found"),
			health:  `{"version":"2.7.0"}`,
			wantErr: []string{"unable to determine host opencode major"},
		},
		{
			name:    "server major unobtainable",
			hostOut: []byte("opencode 2.0.1\n"),
			health:  "<html><body>OpenCode</body></html>",
			wantErr: []string{
				"unable to determine container opencode major",
				"image label",
				"health endpoint",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, interactive := attachGuardOpts(t, tt.hostOut, tt.hostErr, tt.health)

			err := Attach(opts)
			if err == nil {
				t.Fatal("expected fail-closed error, got nil")
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err.Error(), want)
				}
			}
			if len(*interactive) != 0 {
				t.Errorf("interactive commands = %q, want none", *interactive)
			}
		})
	}
}

// ============================================================
// Start / backend mismatch-guard wiring tests (SBX-FR-047,
// tasks 3.4/6.4)
//
// The Start- and backend-level cases of task 6.4, pinning the
// guard at the remaining call sites: the ephemeral Start path
// refuses to attach on a mismatch — in either direction — and
// proceeds on a match (its resolved image exercises the
// image-label source), and both persistent backends' Attach
// methods fail closed when no server-major source yields a
// value. Together with the Attach section above, every
// ensureVersionMatch call site is covered.
// ============================================================

// hostVersionExec wraps an existing ExecCmd seam so reads of
// `opencode --version` return the given output, deferring every
// other command to the wrapped seam. Tests assign it after their
// own ExecCmd closure:
//
//	opts.ExecCmd = hostVersionExec("opencode 2.0.1\n", opts.ExecCmd)
//
// This satisfies the pre-attach mismatch guard's host-major read
// without disturbing the test's own stubbing of other commands.
func hostVersionExec(hostVersion string, next func(string, ...string) ([]byte, error)) func(string, ...string) ([]byte, error) {
	return func(name string, args ...string) ([]byte, error) {
		if name == "opencode" && len(args) == 1 && args[0] == "--version" {
			return []byte(hostVersion), nil
		}
		return next(name, args...)
	}
}

// startGuardOpts returns test Options steering Start down the
// ephemeral path into the pre-attach mismatch guard: no
// persistent workspace, a pre-set platform (skipping host
// detection), an explicit image whose label answers the
// server-major read, and the given host `opencode --version`
// output. The health endpoint is a tripwire — the image label
// yields a major, so it must never be consulted. The returned
// slice records each invoked interactive command.
func startGuardOpts(t *testing.T, hostOut []byte, image, labelMajor string) (Options, *[]string) {
	t.Helper()
	var interactive []string
	opts := testOpts()
	opts.Image = image
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "podman" && len(args) > 0 && args[0] == "volume":
			// No persistent workspace — force the ephemeral path.
			return nil, fmt.Errorf("no such volume")
		case name == "podman" && len(args) > 0 && args[0] == "--version":
			return []byte("podman version 5.0.0\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "image":
			return []byte(""), nil // image exists — skip the pull
		case name == "podman" && len(args) > 0 && args[0] == "inspect":
			// Label reads carry a --format template indexing a
			// Labels key; every other inspect is a container
			// probe, which finds nothing.
			if len(args) > 2 && args[1] == "--format" && strings.Contains(args[2], "Labels") {
				return []byte(labelMajor + "\n"), nil
			}
			return nil, fmt.Errorf("no such container")
		case name == "podman" && len(args) > 0 && args[0] == "run":
			return []byte("container-id"), nil
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			return hostOut, nil
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}
	opts.HTTPDo = func(*http.Request) (*http.Response, error) {
		t.Error("health endpoint must not be consulted when the image label yields a major")
		return nil, fmt.Errorf("unexpected health request")
	}
	opts.ExecInteractive = func(name string, args ...string) error {
		interactive = append(interactive, name+" "+strings.Join(args, " "))
		return nil
	}
	return opts, &interactive
}

func TestStart_MajorMismatchRefusesAttach(t *testing.T) {
	// SBX-FR-047 scenarios "Mismatched majors fail with clear
	// message" and "Mismatch message is actionable", Start wiring
	// (task 6.4): an explicit --image override carrying the wrong
	// major makes Start refuse the attach after the health wait,
	// naming both majors and suggesting the image tag matching the
	// HOST major, and never invoking the interactive attach. Both
	// directions are pinned, matching the Attach wiring coverage
	// above: a v2 host against a v1 image is the transition-period
	// field failure the v2 migration targets.
	tests := []struct {
		name       string
		hostOut    []byte
		image      string
		label      string
		wantMajors string
		wantImage  string
	}{
		{
			name:       "host v1 container v2",
			hostOut:    []byte("opencode 1.8.3\n"),
			image:      DefaultImageV2,
			label:      "2",
			wantMajors: "host opencode v1 != container v2",
			wantImage:  DefaultImageV1,
		},
		{
			name:       "host v2 container v1",
			hostOut:    []byte("opencode 2.0.1\n"),
			image:      DefaultImageV1,
			label:      "1",
			wantMajors: "host opencode v2 != container v1",
			wantImage:  DefaultImageV2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, interactive := startGuardOpts(t, tt.hostOut, tt.image, tt.label)

			err := Start(opts)
			if err == nil {
				t.Fatal("expected mismatch error, got nil")
			}
			for _, want := range []string{tt.wantMajors, tt.wantImage, "use --image"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err.Error(), want)
				}
			}
			if len(*interactive) != 0 {
				t.Errorf("interactive commands = %q, want none", *interactive)
			}
		})
	}
}

func TestStart_MajorMatchInvokesAttach(t *testing.T) {
	// SBX-FR-047 scenario "Matching majors attach succeeds", Start
	// wiring (task 3.4), plus the per-major argv pin of SBX-FR-048
	// (front-loads the task 6.6 case): a matched host/image pair
	// proceeds to the interactive attach, with the invocation pinned
	// per detected major — v1 `opencode attach <url>`, v2 the global
	// `opencode --server <url>` (verified against v1.19.0 and
	// @opencode/cli@2.7.0; v2 removed the `attach` subcommand). The
	// resolved image exercises the image-label server-major source;
	// the health endpoint is a tripwire that must stay unread.
	tests := []struct {
		name     string
		hostOut  []byte
		image    string
		label    string
		wantFlag string
	}{
		{
			name:     "v1 host invokes the attach subcommand",
			hostOut:  []byte("opencode 1.8.3\n"),
			image:    DefaultImageV1,
			label:    "1",
			wantFlag: "attach",
		},
		{
			name:     "v2 host invokes the --server flag",
			hostOut:  []byte("opencode 2.0.1\n"),
			image:    DefaultImageV2,
			label:    "2",
			wantFlag: "--server",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, interactive := startGuardOpts(t, tt.hostOut, tt.image, tt.label)

			if err := Start(opts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := fmt.Sprintf("opencode %s http://localhost:%d", tt.wantFlag, DefaultServerPort)
			if len(*interactive) != 1 || (*interactive)[0] != want {
				t.Errorf("interactive commands = %q, want [%q]", *interactive, want)
			}
		})
	}
}

func TestPodmanBackendAttach_UnobtainableServerMajorRefusesAttach(t *testing.T) {
	// Task 3.4 wiring: PodmanBackend.Attach runs the guard after
	// the opencode-presence check and fails closed when no
	// server-major source yields a value — the unresolved Options
	// carry no image (the label source is unavailable) and the
	// health endpoint answers the HTML web-UI page the real
	// v1/v2 binaries serve.
	opts, interactive := attachGuardOpts(t,
		[]byte("opencode 2.0.1\n"), nil, "<html><body>OpenCode</body></html>")

	b := &PodmanBackend{}
	err := b.Attach(opts)
	if err == nil {
		t.Fatal("expected fail-closed error, got nil")
	}
	for _, want := range []string{
		"unable to determine container opencode major",
		"image label",
		"health endpoint",
		"pass --image explicitly or update the image",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err.Error(), want)
		}
	}
	if len(*interactive) != 0 {
		t.Errorf("interactive commands = %q, want none", *interactive)
	}
}

func TestDevPodBackendAttach_UnobtainableServerMajorRefusesAttach(t *testing.T) {
	// Task 3.4 wiring, design.md D3: DevPod workspaces have no
	// podman-inspectable local image on ssh providers, so even
	// with an image reference present the label read fails like an
	// image missing from the host's podman store, and the health
	// endpoint answering the HTML web-UI page yields nothing — the
	// guard fails closed with no bypass for this path.
	const image = "quay.io/unbound-force/opencode-dev:v2"
	var interactive []string
	var labelReads int
	opts := testOpts()
	opts.Image = image
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			return []byte("opencode 2.0.1\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "inspect" &&
			len(args) > 2 && args[1] == "--format":
			// The DevPod shape: the image is not in the host's
			// podman store, so every label read fails.
			labelReads++
			return nil, fmt.Errorf("Error: inspecting object: %s: not found", image)
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}
	opts.HTTPDo = healthResponseStub(t, http.StatusOK, "<html><body>OpenCode</body></html>")
	opts.ExecInteractive = func(name string, args ...string) error {
		interactive = append(interactive, name+" "+strings.Join(args, " "))
		return nil
	}

	b := &DevPodBackend{}
	err := b.Attach(opts)
	if err == nil {
		t.Fatal("expected fail-closed error, got nil")
	}
	for _, want := range []string{
		"unable to determine container opencode major",
		"image label",
		"health endpoint",
		"pass --image explicitly or update the image",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err.Error(), want)
		}
	}
	if labelReads == 0 {
		t.Error("expected the image-label source to be consulted before the health endpoint")
	}
	if len(interactive) != 0 {
		t.Errorf("interactive commands = %q, want none", interactive)
	}
}

// ============================================================
// Serve/attach flag construction tests (SBX-FR-048, task 3.5)
//
// These front-load the per-major argv cases of task 6.6. The v2
// CLI surface was verified against the real binaries (host
// v1.19.0 and npm-installed @opencode/cli@2.7.0): v2 removed the
// `attach` subcommand (running it prints the root help) and
// documents the global `--server <url>` flag — "Connect to a
// server URL instead of the background service" — as its
// replacement, while `opencode serve --port <port>` is valid
// under both majors (v2 dropped only `--pure` and `--mdns`/
// `--mdns-domain`, which the sandbox never passed). The attach
// constructor pins the exact argv per detected major, the
// backend Attach sites pin the same contract through their own
// wiring, the Start path's manual-connect hint follows the
// constructed argv, and the SSH serve command is pinned to the
// cross-major `--port`-only form. The devcontainer template's
// postStartCommand (the other serve site) is pinned at the cmd
// layer, where the production wiring writes it.
// ============================================================

func TestBuildAttachArgs_PinsArgvPerMajor(t *testing.T) {
	// SBX-FR-048 scenario "v2 construction is pinned in tests"
	// (task 6.6 case): exact argv per major, so a removed or
	// renamed v2 flag used by the constructor fails here rather
	// than surfacing as an opaque client error inside a sandbox.
	url := fmt.Sprintf("http://localhost:%d", DefaultServerPort)
	tests := []struct {
		name      string
		hostMajor int
		want      []string
	}{
		{
			name:      "v1 uses the attach subcommand",
			hostMajor: 1,
			want:      []string{"attach", url},
		},
		{
			name:      "v2 uses the --server flag",
			hostMajor: 2,
			want:      []string{"--server", url},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildAttachArgs(tt.hostMajor, url)
			if len(got) != len(tt.want) {
				t.Fatalf("buildAttachArgs(%d, %q) = %q, want %q",
					tt.hostMajor, url, got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("buildAttachArgs(%d, %q)[%d] = %q, want %q",
						tt.hostMajor, url, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestPodmanBackendAttach_MajorMatchInvokesAttach(t *testing.T) {
	// SBX-FR-048 (task 6.6 case): PodmanBackend.Attach pins the
	// same guard-to-construction wiring as the ephemeral paths, with
	// the argv pinned per detected major. The unresolved Options
	// carry no image, so the health endpoint is the server-major
	// source — the same shape the top-level dispatcher produces.
	tests := []struct {
		name     string
		hostOut  []byte
		health   string
		wantFlag string
	}{
		{
			name:     "v1 host invokes the attach subcommand",
			hostOut:  []byte("opencode 1.8.3\n"),
			health:   `{"version":"1.19.0"}`,
			wantFlag: "attach",
		},
		{
			name:     "v2 host invokes the --server flag",
			hostOut:  []byte("opencode 2.0.1\n"),
			health:   `{"version":"2.7.0"}`,
			wantFlag: "--server",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, interactive := attachGuardOpts(t, tt.hostOut, nil, tt.health)

			b := &PodmanBackend{}
			if err := b.Attach(opts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := fmt.Sprintf("opencode %s http://localhost:%d", tt.wantFlag, DefaultServerPort)
			if len(*interactive) != 1 || (*interactive)[0] != want {
				t.Errorf("interactive commands = %q, want [%q]", *interactive, want)
			}
		})
	}
}

func TestDevPodBackendAttach_MajorMatchInvokesAttach(t *testing.T) {
	// SBX-FR-048 (task 6.6 case), design.md D3: DevPod workspaces
	// have no podman-inspectable local image on ssh providers, so the
	// label read fails and the health endpoint carries the server
	// major; a matched pair proceeds with the argv pinned per
	// detected major.
	tests := []struct {
		name     string
		hostOut  string
		image    string
		health   string
		wantFlag string
	}{
		{
			name:     "v1 host invokes the attach subcommand",
			hostOut:  "opencode 1.8.3\n",
			image:    DefaultImageV1,
			health:   `{"version":"1.19.0"}`,
			wantFlag: "attach",
		},
		{
			name:     "v2 host invokes the --server flag",
			hostOut:  "opencode 2.0.1\n",
			image:    DefaultImageV2,
			health:   `{"version":"2.7.0"}`,
			wantFlag: "--server",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var interactive []string
			opts := testOpts()
			opts.Image = tt.image
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				switch {
				case name == "opencode" && len(args) > 0 && args[0] == "--version":
					return []byte(tt.hostOut), nil
				case name == "podman" && len(args) > 0 && args[0] == "inspect" &&
					len(args) > 2 && args[1] == "--format":
					// The DevPod shape: the image is not in the host's
					// podman store, so every label read fails.
					return nil, fmt.Errorf("Error: inspecting object: %s: not found", tt.image)
				}
				t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
				return nil, nil
			}
			opts.HTTPDo = healthResponseStub(t, http.StatusOK, tt.health)
			opts.ExecInteractive = func(name string, args ...string) error {
				interactive = append(interactive, name+" "+strings.Join(args, " "))
				return nil
			}

			b := &DevPodBackend{}
			if err := b.Attach(opts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := fmt.Sprintf("opencode %s http://localhost:%d", tt.wantFlag, DefaultServerPort)
			if len(interactive) != 1 || interactive[0] != want {
				t.Errorf("interactive commands = %q, want [%q]", interactive, want)
			}
		})
	}
}

func TestStart_AttachFailureHintPerMajor(t *testing.T) {
	// SBX-FR-048 (task 6.6 case): the Start path's manual-connect
	// hint follows the constructed per-major argv — v1 suggests
	// `opencode attach <url>`, v2 the global `opencode --server
	// <url>` — so a v2 operator is not told to run a subcommand
	// their CLI removed.
	tests := []struct {
		name     string
		hostOut  []byte
		image    string
		label    string
		wantHint string
	}{
		{
			name:    "v1 hint suggests attach",
			hostOut: []byte("opencode 1.8.3\n"),
			image:   DefaultImageV1,
			label:   "1",
			wantHint: fmt.Sprintf("Connect manually: opencode attach http://localhost:%d",
				DefaultServerPort),
		},
		{
			name:    "v2 hint suggests --server",
			hostOut: []byte("opencode 2.0.1\n"),
			image:   DefaultImageV2,
			label:   "2",
			wantHint: fmt.Sprintf("Connect manually: opencode --server http://localhost:%d",
				DefaultServerPort),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, _ := startGuardOpts(t, tt.hostOut, tt.image, tt.label)
			opts.ExecInteractive = func(name string, args ...string) error {
				return fmt.Errorf("client exited 1")
			}

			err := Start(opts)
			if err == nil {
				t.Fatal("expected attach failure error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantHint) {
				t.Errorf("error %q does not contain hint %q", err.Error(), tt.wantHint)
			}
		})
	}
}

// serveArgvFromCommand extracts the opencode serve argv from a
// rendered DevPod SSH command: the tokens from the `opencode
// serve` pair through to the output redirect (">") or the end of
// the command. Anchoring on the pair — never a bare `opencode`
// token — keeps a workspace path containing "opencode" from
// misreading the cd prefix. Returns nil when the command carries
// no `opencode serve` invocation.
func serveArgvFromCommand(cmd string) []string {
	fields := strings.Fields(cmd)
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "opencode" && fields[i+1] == "serve" {
			argv := make([]string, 0, len(fields)-i)
			for _, f := range fields[i:] {
				if f == ">" {
					break
				}
				argv = append(argv, f)
			}
			return argv
		}
	}
	return nil
}

func TestDevPodStartServerViaSSH_ServeFlagsCompatibleWithV2(t *testing.T) {
	// SBX-FR-048 (task 6.6 serve case): startServerViaSSH's serve
	// command is major-agnostic — it passes only `--port`, which both
	// CLI majors accept. v2 dropped `--pure` and `--mdns`/
	// `--mdns-domain` from `opencode serve` (verified against
	// v1.19.0 and @opencode/cli@2.7.0), and this command never
	// passed them. Pinned so a future edit cannot reintroduce a
	// v2-removed flag.
	var serveCmd string
	opts := testOpts()
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		if name == "devpod" && len(args) > 0 && args[0] == "ssh" {
			for i, a := range args {
				if a == "--command" && i+1 < len(args) {
					serveCmd = args[i+1]
				}
			}
		}
		return []byte(""), nil
	}

	b := &DevPodBackend{}
	if err := b.startServerViaSSH(opts, "uf-sandbox-my-project"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// SBX-FR-048 scenario "v1 serve command is pinned" (task 6.6
	// case): the serve argv MUST be exactly `opencode serve
	// --port <port>` with no other flags — an added flag breaks
	// the cross-major contract as surely as a removed one, and a
	// Contains check cannot see a flag appended after the pinned
	// substring. The literal 4096 keeps the pin explicit, matching
	// the health-path pins below.
	got := serveArgvFromCommand(serveCmd)
	if got == nil {
		t.Fatalf("serve command %q contains no 'opencode serve' invocation", serveCmd)
	}
	want := []string{"opencode", "serve", "--port", "4096"}
	if len(got) != len(want) {
		t.Fatalf("serve argv = %q, want exactly %q (no other serve flags): command %q",
			got, want, serveCmd)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("serve argv[%d] = %q, want %q (command %q)", i, got[i], want[i], serveCmd)
		}
	}
}

// ============================================================
// Health endpoint path tests (SBX-FR-048, task 3.6)
//
// These front-load the health-endpoint-path case of task 6.6
// ("health endpoint path parameterized correctly"). The v2
// health path was audited against the real binaries (host
// v1.19.0 and npm-installed @opencode/cli@2.7.0): both majors
// answer /health with 2xx HTML — same path, so no per-major
// endpoint parameterization exists and the spec's "if v2
// changed the path" conditional is settled false. What the
// task does change is pinned here: waitForHealth probes
// GET http://localhost:<port>/health (not the server root)
// and treats any 2xx status as healthy, so a future edit
// cannot drift the path or narrow the status acceptance back
// to 200. gatewayHealthCheck is out of scope of the major
// matching — its /health route is the uf LLM gateway's own —
// and keeps its pinned URL test above (T070).
// ============================================================

func TestWaitForHealth_ProbesHealthEndpointPath(t *testing.T) {
	// SBX-FR-048 scenario "v1 health probe is pinned" (task 6.6
	// case): every poll MUST hit the /health path on the default
	// port — not the server root. The captured URL pins the exact
	// probe target; the literal 4096 keeps the pin explicit, so a
	// path or port drift fails here rather than silently
	// following DefaultServerPort.
	var polled []string
	opts := testOpts()
	opts.HTTPGet = func(url string) (int, error) {
		polled = append(polled, url)
		return http.StatusOK, nil
	}

	if err := waitForHealth(opts, 5*time.Second); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(polled) != 1 {
		t.Fatalf("polled %d URLs, want exactly 1: %v", len(polled), polled)
	}
	const want = "http://localhost:4096/health"
	if polled[0] != want {
		t.Errorf("polled URL = %q, want %q", polled[0], want)
	}
}

func TestWaitForHealth_Any2xxStatusIsHealthy(t *testing.T) {
	// SBX-FR-048 (task 6.6 case): any 2xx status counts as
	// healthy, not just 200 — 204 exercises the non-200 2xx band
	// the pinned probe accepts.
	opts := testOpts()
	opts.HTTPGet = func(url string) (int, error) {
		return http.StatusNoContent, nil
	}

	if err := waitForHealth(opts, 5*time.Second); err != nil {
		t.Fatalf("expected 204 to count as healthy, got: %v", err)
	}
}

func TestWaitForHealth_Non2xxKeepsWaiting(t *testing.T) {
	// SBX-FR-048 (task 6.6 case): a non-2xx status keeps the poll
	// waiting — a 404 (what a wrong path would answer) never
	// counts as healthy, so the loop polls again after the 500 ms
	// initial interval and then reports the timeout. The 1200 ms
	// deadline leaves 700 ms of slack for the second poll.
	var polls int
	opts := testOpts()
	opts.HTTPGet = func(url string) (int, error) {
		polls++
		return http.StatusNotFound, nil
	}

	err := waitForHealth(opts, 1200*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error when health returns 404")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("expected timeout message, got: %s", err.Error())
	}
	if polls < 2 {
		t.Errorf("expected the poll to keep waiting (>= 2 polls), got %d", polls)
	}
}

// ============================================================
// Digest pinning tests (SBX-FR-051, task 2.4 front-loading the
// task 6.9 cases)
//
// One test per SBX-FR-051 scenario plus the DevPod template
// image (pinned in TestRunSandboxInit_Creates above) — every
// digest read, label read, and container creation goes through
// the ExecCmd seam, so nothing here touches the network or the
// host binaries. design.md D7 fixes the semantics the
// "tag moved" scenarios pin: a container's own image reference
// is the record, so an existing sandbox keeps the image it was
// created from even when the auto-selected tag has moved; a
// rebuild is a create, so it is digest-pinned too — from the
// recorded reference when one exists, from a fresh pin of the
// tag when it does not.
// ============================================================

// testImageDigestHexAlt is a second fake 64-lowercase-hex digest
// so the "tag moved" scenarios can prove the recorded image (A)
// wins over what a fresh pin would return now (B).
const testImageDigestHexAlt = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

// testImageDigestRefAlt is the digest-pinned reference the moved
// tag would resolve to — deliberately different from
// testImageDigestRef.
const testImageDigestRefAlt = "quay.io/unbound-force/opencode-dev@sha256:" + testImageDigestHexAlt

// digestRecorder captures the podman conversation an
// auto-selected ephemeral Start performs: every pull, every
// digest read, every image-label read (with the reference it
// inspected), and every run's full argument list.
type digestRecorder struct {
	pulls       [][]string
	digestReads []string
	labelReads  []string
	runs        [][]string
}

// imageArg returns the last argument of a recorded run — the
// image reference podman run creates from.
func (r *digestRecorder) imageArg(t *testing.T, run int) string {
	t.Helper()
	if run < 0 || run >= len(r.runs) {
		t.Fatalf("run %d not recorded (have %d runs)", run, len(r.runs))
	}
	args := r.runs[run]
	if len(args) == 0 {
		t.Fatalf("recorded run %d has no args", run)
	}
	return args[len(args)-1]
}

// digestScenarioOpts builds Start-ready Options for the
// SBX-FR-051 ephemeral scenarios: no explicit image (auto-
// selection runs), a v2 host opencode (selecting :v2), and a
// stub answering the whole ephemeral conversation. pullErr
// scripts the `podman pull` result; digestOut scripts the
// digest read's output ("" makes the read fail like a missing
// local image). Any unexpected command fails the test, so a
// conversation drift surfaces here rather than downstream.
func digestScenarioOpts(t *testing.T, pullErr error, digestOut string) (*digestRecorder, Options) {
	t.Helper()
	rec := &digestRecorder{}
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			// v2 host → auto-selection picks :v2.
			return []byte("opencode 2.0.1\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "volume":
			return nil, fmt.Errorf("no such volume") // ephemeral
		case name == "podman" && len(args) > 0 && args[0] == "--version":
			return []byte("podman version 5.0.0\n"), nil
		case name == "podman" && len(args) > 4 && args[0] == "image" && args[1] == "inspect":
			// The SBX-FR-051 digest read.
			rec.digestReads = append(rec.digestReads, args[4])
			if digestOut == "" {
				return nil, fmt.Errorf("no such image")
			}
			return []byte(digestOut), nil
		case name == "podman" && len(args) > 0 && args[0] == "inspect":
			// Image-label reads carry a --format template
			// indexing Labels; every other inspect is a
			// container probe, which finds nothing.
			if len(args) > 2 && args[1] == "--format" && strings.Contains(args[2], "Labels") {
				rec.labelReads = append(rec.labelReads, args[len(args)-1])
				return []byte("2\n"), nil // server major 2
			}
			return nil, fmt.Errorf("no such container")
		case name == "podman" && len(args) > 0 && args[0] == "pull":
			rec.pulls = append(rec.pulls, args)
			return []byte("pulled"), pullErr
		case name == "podman" && len(args) > 0 && args[0] == "run":
			rec.runs = append(rec.runs, args)
			return []byte("container-id"), nil
		case name == "podman" && len(args) > 0 && args[0] == "rm":
			return []byte(""), nil
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}
	return rec, opts
}

func TestStart_AutoSelectedImagePinnedToDigest(t *testing.T) {
	// SBX-FR-051 scenario "tag resolved to digest": with no
	// explicit image and a v2 host, the tag is pulled, its
	// content digest read, and the container is created from
	// "<repository>@sha256:<digest>" — never the tag. The label
	// reads feeding the pre-attach guard inspect the same
	// digest reference, and stderr names the :v2 tag and the
	// digest it resolved to.
	rec, opts := digestScenarioOpts(t, nil, testImageDigest+"\n")
	opts.Detach = false // exercise the guard's label read
	var interactive []string
	opts.ExecInteractive = func(name string, args ...string) error {
		interactive = append(interactive, name+" "+strings.Join(args, " "))
		return nil
	}

	if err := Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.pulls) != 1 || rec.pulls[0][len(rec.pulls[0])-1] != DefaultImageV2 {
		t.Errorf("expected exactly one pull of %s, got %v", DefaultImageV2, rec.pulls)
	}
	if len(rec.digestReads) != 1 || rec.digestReads[0] != DefaultImageV2 {
		t.Errorf("expected exactly one digest read of %s, got %v", DefaultImageV2, rec.digestReads)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("expected exactly 1 podman run, got %d", len(rec.runs))
	}
	if got := rec.imageArg(t, 0); got != testImageDigestRef {
		t.Errorf("run image = %q, want digest-pinned %q", got, testImageDigestRef)
	}
	// The guard's label source inspects the digest reference, so
	// the major it verifies is the major actually created.
	if len(rec.labelReads) != 1 || rec.labelReads[0] != testImageDigestRef {
		t.Errorf("label reads = %v, want exactly [%q]", rec.labelReads, testImageDigestRef)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, "Sandbox image: "+DefaultImageV2) ||
		!strings.Contains(stderr, "by digest "+testImageDigestRef) {
		t.Errorf("expected tag and digest report on stderr, got: %s", stderr)
	}
	want := fmt.Sprintf("opencode --server http://localhost:%d", DefaultServerPort)
	if len(interactive) != 1 || interactive[0] != want {
		t.Errorf("interactive commands = %q, want [%q]", interactive, want)
	}
}

func TestStart_OfflineUsesLocalDigestWithWarning(t *testing.T) {
	// SBX-FR-051 scenario "pull fails but local copy exists":
	// offline, the pull fails but the local image's digest reads
	// fine, so the sandbox is created from the local copy's
	// digest and stderr warns that a newer image could not be
	// checked for.
	rec, opts := digestScenarioOpts(t,
		fmt.Errorf("dial tcp: no route to host"), testImageDigest+"\n")

	if err := Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.runs) != 1 {
		t.Fatalf("expected exactly 1 podman run, got %d", len(rec.runs))
	}
	if got := rec.imageArg(t, 0); got != testImageDigestRef {
		t.Errorf("run image = %q, want the local copy by digest %q", got, testImageDigestRef)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, "Warning: could not check for a newer image") {
		t.Errorf("expected the offline warning on stderr, got: %s", stderr)
	}
}

func TestStart_NoUsableDigestFailsWithoutCreating(t *testing.T) {
	// SBX-FR-051 scenario "no usable digest": whether the pull
	// failed with no local copy, or the digest read reported a
	// malformed value, Start fails with an error naming the tag
	// and never creates a container from it.
	tests := []struct {
		name      string
		pullErr   error
		digestOut string
	}{
		{
			name:      "pull failed and no local copy",
			pullErr:   fmt.Errorf("dial tcp: no route to host"),
			digestOut: "",
		},
		{
			name:      "read fails after a successful pull",
			pullErr:   nil,
			digestOut: "",
		},
		{
			name:      "digest too short",
			pullErr:   nil,
			digestOut: "sha256:0123",
		},
		{
			name:      "digest without sha256 prefix",
			pullErr:   nil,
			digestOut: testImageDigestHex,
		},
		{
			name:      "digest not lowercase hex",
			pullErr:   nil,
			digestOut: "sha256:" + strings.ToUpper(testImageDigestHex),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec, opts := digestScenarioOpts(t, tt.pullErr, tt.digestOut)

			err := Start(opts)
			if err == nil {
				t.Fatal("expected a no-usable-digest error, got nil")
			}
			if !strings.Contains(err.Error(), "no usable digest") {
				t.Errorf("error %q does not name the no-usable-digest failure", err.Error())
			}
			if !strings.Contains(err.Error(), DefaultImageV2) {
				t.Errorf("error %q does not name the tag %s", err.Error(), DefaultImageV2)
			}
			if len(rec.runs) != 0 {
				t.Errorf("no container must be created from the tag, got %d runs", len(rec.runs))
			}
			if strings.Contains(opts.Stderr.(*bytes.Buffer).String(), "Sandbox image:") {
				t.Error("stderr must not report a resolved image when resolution failed")
			}
		})
	}
}

func TestStart_ExplicitImageUsedAsGiven(t *testing.T) {
	// SBX-FR-051 scenario "explicit image used as given": an
	// explicitly configured image — including one of the tool's
	// own tags — is never re-pinned. The FR-003 pull-if-missing
	// behavior stays, and the container is created from exactly
	// the configured reference.
	for _, image := range []string{
		"example.com/team/app:1.0",
		DefaultImageV2, // our own tag, explicitly set, stays a tag
	} {
		t.Run(image, func(t *testing.T) {
			var digestReads, pulls, runs []string
			opts := testOpts()
			opts.Detach = true
			opts.Image = image
			opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				switch {
				case name == "opencode" && len(args) > 0 && args[0] == "--version":
					// Host major 1: an explicit image must win
					// regardless of the host's opencode major.
					return []byte("opencode 1.8.3\n"), nil
				case name == "podman" && len(args) > 0 && args[0] == "volume":
					return nil, fmt.Errorf("no such volume") // ephemeral
				case name == "podman" && len(args) > 0 && args[0] == "--version":
					return []byte("podman version 5.0.0\n"), nil
				case name == "podman" && len(args) > 2 && args[0] == "image" &&
					args[1] == "exists" && args[2] == image:
					// FR-003: image missing → pull.
					return nil, fmt.Errorf("image not found")
				case name == "podman" && len(args) > 0 && args[0] == "image":
					digestReads = append(digestReads, strings.Join(args, " "))
					return []byte(""), nil
				case name == "podman" && len(args) > 0 && args[0] == "inspect":
					return nil, fmt.Errorf("no such container")
				case name == "podman" && len(args) > 0 && args[0] == "pull":
					pulls = append(pulls, args[len(args)-1])
					return []byte("pulled"), nil
				case name == "podman" && len(args) > 0 && args[0] == "run":
					runs = append(runs, args[len(args)-1])
					return []byte("container-id"), nil
				}
				t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
				return nil, nil
			}

			if err := Start(opts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(digestReads) != 0 {
				t.Errorf("an explicit image must not be digest-read, got %v", digestReads)
			}
			if len(pulls) != 1 || pulls[0] != image {
				t.Errorf("expected one pull of the explicit image, got %v", pulls)
			}
			if len(runs) != 1 || runs[0] != image {
				t.Errorf("run image = %v, want exactly [%q]", runs, image)
			}
		})
	}
}

func TestCreate_AutoSelectedImagePinnedToDigest(t *testing.T) {
	// SBX-FR-051, the PodmanBackend.Create site: a persistent
	// workspace is created from the digest-pinned reference, and
	// the pin runs before the volume or container exists so a
	// failed resolution leaves nothing behind.
	var pulls, digestReads []string
	var runArgs []string
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			return []byte("opencode 2.0.1\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "volume":
			if len(args) > 1 && args[1] == "inspect" {
				return nil, fmt.Errorf("no such volume") // no workspace yet
			}
			return []byte("volume-created"), nil
		case name == "podman" && len(args) > 4 && args[0] == "image" && args[1] == "inspect":
			digestReads = append(digestReads, args[4])
			return []byte(testImageDigest + "\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "pull":
			pulls = append(pulls, args[len(args)-1])
			return []byte("pulled"), nil
		case name == "podman" && len(args) > 0 && args[0] == "run":
			runArgs = args
			return []byte("container-id"), nil
		case name == "podman" && len(args) > 0 && args[0] == "cp":
			return []byte(""), nil
		case name == "podman" && len(args) > 0 && args[0] == "exec":
			return []byte(""), nil // chown after copy
		case name == "git":
			// Not a git repo → setupGitSync skips.
			return nil, fmt.Errorf("not a git repository")
		case name == "podman" && len(args) > 0 && args[0] == "inspect":
			return nil, fmt.Errorf("no such container")
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}

	b := &PodmanBackend{}
	if err := b.Create(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pulls) != 1 || pulls[0] != DefaultImageV2 {
		t.Errorf("expected one pull of %s, got %v", DefaultImageV2, pulls)
	}
	if len(digestReads) != 1 || digestReads[0] != DefaultImageV2 {
		t.Errorf("expected one digest read of %s, got %v", DefaultImageV2, digestReads)
	}
	if len(runArgs) == 0 || runArgs[len(runArgs)-1] != testImageDigestRef {
		t.Errorf("create run image = %v, want digest-pinned %q",
			runArgs[len(runArgs)-1:], testImageDigestRef)
	}
}

func TestStart_PersistentResumeNotReResolved(t *testing.T) {
	// SBX-FR-051 scenario "tag moves after the sandbox exists",
	// resume path: the persistent sandbox was created from digest
	// A; the tag now points at digest B; starting the existing
	// sandbox resumes the container in place — no pull, no digest
	// read, no rebuild — so it keeps running digest A. The stub
	// would answer digest B if asked, making any re-resolution
	// visible.
	var starts, pulls, digestReads, runs int
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			return []byte("opencode 2.0.1\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "volume":
			return []byte("{}"), nil // volume exists
		case name == "podman" && len(args) > 4 && args[0] == "image" && args[1] == "inspect":
			digestReads++
			return []byte(testImageDigest + "\n"), nil // what a re-pin would get (B)
		case name == "podman" && len(args) > 0 && args[0] == "inspect":
			return []byte("{}"), nil // container exists
		case name == "podman" && len(args) > 0 && args[0] == "start":
			starts++
			return []byte(""), nil
		case name == "podman" && len(args) > 0 && args[0] == "port":
			return []byte("0.0.0.0:4096\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "pull":
			pulls++
			return []byte("pulled"), nil
		case name == "podman" && len(args) > 0 && args[0] == "run":
			runs++
			return []byte("container-id"), nil
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}

	b := &PodmanBackend{}
	if err := b.Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if starts != 1 {
		t.Errorf("expected exactly 1 podman start, got %d", starts)
	}
	if pulls != 0 || digestReads != 0 {
		t.Errorf("existing sandbox must not be re-resolved, got %d pulls and %d digest reads", pulls, digestReads)
	}
	if runs != 0 {
		t.Errorf("a resumed sandbox must not be rebuilt, got %d runs", runs)
	}
	if strings.Contains(opts.Stderr.(*bytes.Buffer).String(), "Sandbox image:") {
		t.Error("stderr must not report a resolved image when nothing was resolved")
	}
}

func TestStart_PersistentBindRaceRebuildKeepsRecordedImage(t *testing.T) {
	// SBX-FR-051 scenario "tag moves after the sandbox exists",
	// bind-race rebuild path: `podman start` loses the host-port
	// bind, so the container is removed and rebuilt — but from
	// its own recorded image reference (digest A, read before the
	// removal per design.md D7), never from the moved tag and
	// never from a fresh pin (which would return digest B here).
	var pulls, digestReads, imageReads int
	var runImage string
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			return []byte("opencode 2.0.1\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "volume":
			return []byte("{}"), nil // volume exists
		case name == "podman" && len(args) > 2 && args[0] == "inspect" && args[1] == "--format":
			switch args[2] {
			case "{{.ImageName}}":
				// The container's recorded image — digest A,
				// captured before the removal.
				imageReads++
				return []byte(testImageDigestRefAlt + "\n"), nil
			case "{{.Digest}}":
				digestReads++ // would return B if a re-pin ran
				return []byte(testImageDigest + "\n"), nil
			}
			t.Fatalf("unexpected inspect --format %q", args[2])
			return nil, nil
		case name == "podman" && len(args) > 0 && args[0] == "inspect":
			return []byte("{}"), nil // container exists
		case name == "podman" && len(args) > 0 && args[0] == "start":
			// Bind race: the recorded host port is taken
			// (SBX-FR-049 verified exit code).
			return []byte("bind error"), exitCodeError(t, podmanPortHelperErrorExitCode)
		case name == "podman" && len(args) > 0 && args[0] == "rm":
			return []byte(""), nil
		case name == "podman" && len(args) > 0 && args[0] == "pull":
			pulls++
			return []byte("pulled"), nil
		case name == "podman" && len(args) > 0 && args[0] == "run":
			runImage = args[len(args)-1]
			return []byte("container-id"), nil
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}

	b := &PodmanBackend{}
	if err := b.Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if imageReads != 1 {
		t.Errorf("expected exactly 1 recorded-image read, got %d", imageReads)
	}
	if runImage != testImageDigestRefAlt {
		t.Errorf("rebuild image = %q, want the recorded digest A %q", runImage, testImageDigestRefAlt)
	}
	if pulls != 0 || digestReads != 0 {
		t.Errorf("a recorded rebuild must not re-pin, got %d pulls and %d digest reads", pulls, digestReads)
	}
}

func TestStart_PersistentMissingContainerRebuildPinsDigest(t *testing.T) {
	// SBX-FR-051, the rebuild-without-a-record path: the volume
	// survives a manual `podman rm`, so the container is
	// rebuilt — and because a rebuild is a create, it is created
	// from the digest-pinned tag, never from the bare tag.
	var pulls, digestReads []string
	var runImage string
	opts := testOpts()
	opts.Detach = true
	opts.Platform = &PlatformConfig{OS: "linux", Arch: "amd64", UIDMapSupported: true}
	opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "opencode" && len(args) > 0 && args[0] == "--version":
			return []byte("opencode 2.0.1\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "volume":
			return []byte("{}"), nil // volume exists
		case name == "podman" && len(args) > 0 && args[0] == "inspect":
			// Container probe: the container is gone.
			return nil, fmt.Errorf("no such container")
		case name == "podman" && len(args) > 4 && args[0] == "image" && args[1] == "inspect":
			digestReads = append(digestReads, args[4])
			return []byte(testImageDigest + "\n"), nil
		case name == "podman" && len(args) > 0 && args[0] == "pull":
			pulls = append(pulls, args[len(args)-1])
			return []byte("pulled"), nil
		case name == "podman" && len(args) > 0 && args[0] == "run":
			runImage = args[len(args)-1]
			return []byte("container-id"), nil
		}
		t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
		return nil, nil
	}

	b := &PodmanBackend{}
	if err := b.Start(opts); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pulls) != 1 || pulls[0] != DefaultImageV2 {
		t.Errorf("expected one pull of %s, got %v", DefaultImageV2, pulls)
	}
	if runImage != testImageDigestRef {
		t.Errorf("rebuild image = %q, want digest-pinned %q (never the tag)", runImage, testImageDigestRef)
	}
	stderr := opts.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(stderr, "Sandbox image: "+DefaultImageV2) {
		t.Errorf("expected tag and digest report on stderr, got: %s", stderr)
	}
}

func TestParseOpencodeMajor_SpecAndBareForms(t *testing.T) {
	// SBX-FR-045: the parser accepts the spec's documented
	// `opencode <semver>` shape, the bare `<semver>` the shipped
	// v1 binary prints (verified: opencode 1.19.0 prints
	// "1.19.0"), and the v-prefixed `opencode v<semver>` the
	// real v2 binary prints (verified: @opencode/cli 2.6.6 and
	// 2.7.0 print "opencode v2.6.6" / "opencode v2.7.0"), and
	// still rejects everything that does not carry a parseable
	// major. The full unparseable-output matrix lives in
	// TestParseOpencodeMajor_InvalidInputFailsClearly below;
	// this pins the accepted-forms contract the digest-pinning
	// chain depends on.
	tests := []struct {
		name string
		in   string
		want int
		ok   bool
	}{
		{name: "spec v1 form", in: "opencode 1.8.3\n", want: 1, ok: true},
		{name: "spec v2 form", in: "opencode 2.0.1\n", want: 2, ok: true},
		{name: "bare v1 form (shipped binary)", in: "1.19.0\n", want: 1, ok: true},
		{name: "bare v2 form", in: "2.0.1", want: 2, ok: true},
		{name: "real v2 form (@opencode/cli 2.6.6)", in: "opencode v2.6.6\n", want: 2, ok: true},
		{name: "real v2 form (@opencode/cli 2.7.0)", in: "opencode v2.7.0", want: 2, ok: true},
		{name: "bare v-prefixed form", in: "v1.19.0", want: 1, ok: true},
		{name: "no major digits", in: "opencode x.y.z", ok: false},
		{name: "trailing junk", in: "opencode 1.8.3 extra", ok: false},
		{name: "prerelease suffix", in: "1.19.0-rc1", ok: false},
		{name: "empty", in: "  \n", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOpencodeMajor(tt.in)
			if tt.ok {
				if err != nil {
					t.Fatalf("ParseOpencodeMajor(%q) error: %v", tt.in, err)
				}
				if got != tt.want {
					t.Errorf("ParseOpencodeMajor(%q) = %d, want %d", tt.in, got, tt.want)
				}
				return
			}
			if err == nil {
				t.Errorf("ParseOpencodeMajor(%q) = %d, want an error", tt.in, got)
			}
		})
	}
}

// ============================================================
// Host major parse and image resolution tests (SBX-FR-045,
// tasks 6.1 and 6.2)
//
// TestParseOpencodeMajor_SpecAndBareForms above pins the
// accepted v1/v2 forms; this section completes the task 6.1
// matrix: the unparseable-output error paths (empty output,
// missing major, trailing junk, non-UTF-8 bytes, and the
// 200-character quote truncation) and resolveSandboxImage's
// fail-clearly paths — unparseable output (garbage, empty, or
// over the 4 KiB read cap) and unmapped majors (e.g., 3).
// None of these may fall back to a default image: a guessed
// image would bypass the mismatch guard, which cannot run
// without a host major (design.md D1). The success paths
// (v1/v2 mapping, explicit --image wins, missing-binary
// fallback) are pinned by the task 6.2 tests below.
// ============================================================

func TestParseOpencodeMajor_InvalidInputFailsClearly(t *testing.T) {
	// SBX-FR-045 scenario "Unparseable version output fails
	// clearly" at the parser seam: every shape without a
	// parseable major is rejected with an error that says what
	// came in — empty output and non-UTF-8 bytes say so in
	// words, and everything else quotes the raw output. Raw
	// unvalidated bytes never reach the message, mirroring the
	// SBX-FR-047 server-side strictness.
	tests := []struct {
		name    string
		in      string
		wantErr string
	}{
		{name: "empty output", in: "", wantErr: "invalid opencode version output: empty"},
		{name: "whitespace-only output", in: " \n\t ", wantErr: "invalid opencode version output: empty"},
		{name: "missing major", in: "opencode x.y.z", wantErr: `invalid opencode version output: "opencode x.y.z"`},
		{name: "prefix without a version", in: "opencode", wantErr: `invalid opencode version output: "opencode"`},
		{name: "trailing junk", in: "opencode 1.8.3 extra", wantErr: `invalid opencode version output: "opencode 1.8.3 extra"`},
		{
			name:    "trailing shell metacharacters",
			in:      "opencode 1.8.3; rm -rf /",
			wantErr: `invalid opencode version output: "opencode 1.8.3; rm -rf /"`,
		},
		{name: "two-component version", in: "opencode 1.8", wantErr: `invalid opencode version output: "opencode 1.8"`},
		{
			name:    "non-UTF-8 bytes",
			in:      "opencode \xff1.8.3",
			wantErr: "invalid opencode version output: contains invalid UTF-8",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOpencodeMajor(tt.in)
			if err == nil {
				t.Fatalf("ParseOpencodeMajor(%q) = %d, want an error", tt.in, got)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ParseOpencodeMajor(%q) error = %q, want it to contain %q", tt.in, err.Error(), tt.wantErr)
			}
			if got != 0 {
				t.Errorf("ParseOpencodeMajor(%q) = %d, want the zero major on error", tt.in, got)
			}
		})
	}
}

func TestParseOpencodeMajor_TruncatesQuotedOutputTo200Chars(t *testing.T) {
	// SBX-FR-045: the fail-clearly error quotes the raw output
	// truncated to at most 200 characters, so a hostile or
	// corrupted multi-kilobyte `opencode --version` stream
	// cannot flood the error. The quote carries the full
	// 200-character prefix and nothing past the cap.
	in := strings.Repeat("a", 200) + strings.Repeat("b", 300)
	got, err := ParseOpencodeMajor(in)
	if err == nil {
		t.Fatalf("ParseOpencodeMajor(500-character junk) = %d, want an error", got)
	}
	msg := err.Error()
	if !strings.Contains(msg, strings.Repeat("a", 200)) {
		t.Errorf("error does not quote the 200-character prefix: %q", msg)
	}
	if strings.Contains(msg, "b") {
		t.Errorf("error quotes past the 200-character cap: %q", msg)
	}
}

func TestResolveSandboxImage_UnparseableOutputFailsClearly(t *testing.T) {
	// SBX-FR-045 scenario "Unparseable version output fails
	// clearly" at the resolution seam: `opencode --version`
	// exits successfully but carries no parseable major —
	// garbage stdout, empty stdout, or a stream over the 4 KiB
	// read cap, which the requirement treats as unparseable —
	// so resolution fails quoting the raw output (truncated to
	// at most 200 characters) and never silently falls back to
	// a default image.
	tests := []struct {
		name      string
		out       []byte
		wantIn    string
		wantNotIn string // "" skips the absence check
	}{
		{
			name:   "garbage stdout is quoted in the error",
			out:    []byte("this is not a version\n"),
			wantIn: `invalid opencode version output: "this is not a version"`,
		},
		{
			name:   "empty stdout",
			out:    []byte(""),
			wantIn: "invalid opencode version output: empty",
		},
		{
			name:      "quoted output is truncated to 200 characters",
			out:       []byte(strings.Repeat("a", 200) + strings.Repeat("b", 300)),
			wantIn:    strings.Repeat("a", 200),
			wantNotIn: "b",
		},
		{
			name:      "stdout over the 4 KiB read cap",
			out:       bytes.Repeat([]byte("x"), opencodeOutputCap+1),
			wantIn:    fmt.Sprintf("exceeds %d bytes", opencodeOutputCap),
			wantNotIn: strings.Repeat("x", 201),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := testOpts()
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				if name == "opencode" && len(args) == 1 && args[0] == "--version" {
					return tt.out, nil
				}
				t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
				return nil, nil
			}
			img, err := resolveSandboxImage(opts)
			if err == nil {
				t.Fatalf("resolveSandboxImage() = %q, want an unparseable-output error", img)
			}
			if !strings.Contains(err.Error(), tt.wantIn) {
				t.Errorf("resolveSandboxImage() error = %q, want it to contain %q", err.Error(), tt.wantIn)
			}
			if tt.wantNotIn != "" && strings.Contains(err.Error(), tt.wantNotIn) {
				t.Errorf("resolveSandboxImage() error = %q must not contain %q (the 200-character truncation)", err.Error(), tt.wantNotIn)
			}
			if img != "" {
				t.Errorf("resolveSandboxImage() = %q on error, want no silent fallback to a default image", img)
			}
		})
	}
}

func TestResolveSandboxImage_UnmappedMajorFailsClearly(t *testing.T) {
	// SBX-FR-045 scenario "Major with no mapped tag fails
	// clearly": a parseable major without a mapped tag (e.g.,
	// 3) fails resolution naming the major. Guessing an image
	// would bypass the mismatch guard, which cannot verify a
	// pair without a mapped host major (design.md D1).
	tests := []struct {
		name    string
		version string
		wantIn  string
	}{
		{name: "major 3", version: "opencode 3.0.0\n", wantIn: "opencode major 3 has no mapped sandbox image"},
		{name: "major 0", version: "opencode 0.0.1\n", wantIn: "opencode major 0 has no mapped sandbox image"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := testOpts()
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				if name == "opencode" && len(args) == 1 && args[0] == "--version" {
					return []byte(tt.version), nil
				}
				t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
				return nil, nil
			}
			img, err := resolveSandboxImage(opts)
			if err == nil {
				t.Fatalf("resolveSandboxImage() = %q, want an unmapped-major error", img)
			}
			if !strings.Contains(err.Error(), tt.wantIn) {
				t.Errorf("resolveSandboxImage() error = %q, want it to name the major via %q", err.Error(), tt.wantIn)
			}
			if img != "" {
				t.Errorf("resolveSandboxImage() = %q on error, want no image", img)
			}
		})
	}
}

func TestResolveSandboxImage_MapsHostMajorToTag(t *testing.T) {
	// SBX-FR-045 scenarios "v1 host selects :v1 image" and
	// "v2 host selects :v2 image": with no explicit image
	// configured, `opencode 1.8.3` resolves to the :v1 image and
	// `opencode 2.0.1` to :v2. The expected values are the
	// requirement's literal strings, so the major-to-tag mapping
	// stays machine-checked against the spec, not against the
	// constants it names. The bare `<semver>` rows cover the
	// form the shipped v1 binary prints (verified: opencode
	// 1.19.0 prints "1.19.0"), pinned at the parser seam by
	// TestParseOpencodeMajor_SpecAndBareForms.
	tests := []struct {
		name string
		out  string
		want string
	}{
		{name: "v1 host selects :v1", out: "opencode 1.8.3\n", want: "quay.io/unbound-force/opencode-dev:v1"},
		{name: "v2 host selects :v2", out: "opencode 2.0.1\n", want: "quay.io/unbound-force/opencode-dev:v2"},
		{name: "bare v1 form selects :v1", out: "1.19.0\n", want: "quay.io/unbound-force/opencode-dev:v1"},
		{name: "bare v2 form selects :v2", out: "2.0.1\n", want: "quay.io/unbound-force/opencode-dev:v2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := testOpts()
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				if name == "opencode" && len(args) == 1 && args[0] == "--version" {
					return []byte(tt.out), nil
				}
				t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
				return nil, nil
			}
			img, err := resolveSandboxImage(opts)
			if err != nil {
				t.Fatalf("resolveSandboxImage() error: %v", err)
			}
			if img != tt.want {
				t.Errorf("resolveSandboxImage() = %q, want %q", img, tt.want)
			}
		})
	}
}

func TestResolveSandboxImage_ExplicitImageWins(t *testing.T) {
	// SBX-FR-045 scenario "Explicit --image flag wins": an
	// Options.Image pre-set by the command layer (where the
	// --image flag, UF_SANDBOX_IMAGE, and config sandbox.image
	// all land) is returned unchanged regardless of the host's
	// opencode major, and resolution never runs
	// `opencode --version` — resolveSandboxImage's documented
	// short-circuit. Without it a host with a broken opencode
	// binary would fail image resolution even though the user
	// named the image outright. The stub would answer the probe
	// with each row's version; the probe-count assertion pins
	// that it is never consulted.
	const explicit = "my-registry/custom:tag"
	tests := []struct {
		name    string
		version string
	}{
		{name: "explicit image wins over a v2 host", version: "opencode 2.0.1\n"},
		{name: "explicit image wins over a v1 host", version: "opencode 1.8.3\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := testOpts()
			opts.Image = explicit
			versionProbes := 0
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				if name == "opencode" && len(args) == 1 && args[0] == "--version" {
					versionProbes++
					return []byte(tt.version), nil
				}
				t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
				return nil, nil
			}
			img, err := resolveSandboxImage(opts)
			if err != nil {
				t.Fatalf("resolveSandboxImage() error: %v", err)
			}
			if img != explicit {
				t.Errorf("resolveSandboxImage() = %q, want the explicit image %q", img, explicit)
			}
			if versionProbes != 0 {
				t.Errorf("resolveSandboxImage() ran `opencode --version` %d time(s); an explicit image must short-circuit the version probe", versionProbes)
			}
		})
	}
}

func TestResolveSandboxImage_MissingBinaryFallsBack(t *testing.T) {
	// SBX-FR-045 scenario "Host opencode not installed": when
	// `opencode --version` fails because the binary is absent,
	// resolution falls back to DefaultImage and does not fail —
	// the missing-binary error fires separately at attach/start
	// time, so a host without opencode still resolves a usable
	// image (graceful degrade per Constitution Principle II).
	// The fallback is narrow by design: only a missing binary
	// degrades, and any other execution failure (e.g., a
	// timeout, which SBX-FR-045 treats as unparseable) fails
	// clearly instead of guessing a tag.
	tests := []struct {
		name        string
		err         error
		wantErrText string // "" expects the DefaultImage fallback
	}{
		{name: "exec.ErrNotFound sentinel", err: exec.ErrNotFound},
		{name: "wrapped not-found error", err: fmt.Errorf("run opencode --version: %w", exec.ErrNotFound)},
		{
			name:        "timeout fails clearly",
			err:         fmt.Errorf("opencode --version timed out after 3s"),
			wantErrText: "failed to detect opencode version",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := testOpts()
			opts.ExecCmd = func(name string, args ...string) ([]byte, error) {
				if name == "opencode" && len(args) == 1 && args[0] == "--version" {
					return nil, tt.err
				}
				t.Fatalf("unexpected ExecCmd call: %s %v", name, args)
				return nil, nil
			}
			img, err := resolveSandboxImage(opts)
			if tt.wantErrText == "" {
				if err != nil {
					t.Fatalf("resolveSandboxImage() error: %v, want the graceful DefaultImage fallback", err)
				}
				if img != DefaultImage {
					t.Errorf("resolveSandboxImage() = %q, want the default fallback %q", img, DefaultImage)
				}
				return
			}
			if err == nil {
				t.Fatalf("resolveSandboxImage() = %q, want a fail-clearly error", img)
			}
			if !strings.Contains(err.Error(), tt.wantErrText) {
				t.Errorf("resolveSandboxImage() error = %q, want it to contain %q", err.Error(), tt.wantErrText)
			}
			if img != "" {
				t.Errorf("resolveSandboxImage() = %q on error, want no fallback image", img)
			}
		})
	}
}

func TestValidateImageRef_ConservativeGrammar(t *testing.T) {
	// SBX-FR-046: the explicit-image grammar accepts only the
	// conservative tag and digest shapes and rejects every other
	// byte — one table row per branch, so the decomposed helpers
	// (scanImageRefCharset, validateTagImageRef,
	// validateDigestImageRef) stay fully covered.
	digest := testImageDigestRef
	tests := []struct {
		name    string
		ref     string
		wantErr string // "" expects acceptance
	}{
		{name: "empty", ref: "", wantErr: "must not be empty"},
		{
			name:    "over the length cap",
			ref:     "r:" + strings.Repeat("a", maxImageRefLen),
			wantErr: "exceeds the",
		},
		{name: "embedded space", ref: "repo /tag:1", wantErr: "whitespace or control character"},
		{name: "embedded NUL", ref: "repo\x00/tag:1", wantErr: "whitespace or control character"},
		{name: "shell metacharacter", ref: "repo;rm:1", wantErr: "disallowed character"},
		{name: "non-ascii byte", ref: "repo/tüp:1", wantErr: "disallowed character"},
		{name: "consecutive dots", ref: "re..po:1", wantErr: "consecutive dots"},
		{name: "valid tag", ref: "example.com/team/app:1.0", wantErr: ""},
		{name: "valid digest", ref: digest, wantErr: ""},
		{name: "missing separator", ref: "example.com/team/app", wantErr: "missing :tag or @digest separator"},
		{
			name:    "two colons in tag form",
			ref:     "registry.example:8443/repo:1.0",
			wantErr: "allows exactly one colon-separated tag",
		},
		{name: "empty repository before colon", ref: ":1.0", wantErr: "empty repository name"},
		{name: "empty tag", ref: "example.com/team/app:", wantErr: "empty tag"},
		{
			name:    "two digests",
			ref:     "repo@sha256:" + testImageDigestHex + "@x",
			wantErr: "allows exactly one @-separated digest",
		},
		{
			name:    "digest without algorithm colon",
			ref:     "repo@" + testImageDigestHex,
			wantErr: "expected the <algorithm>:<digest> shape",
		},
		{
			name:    "registry port mixed into digest form",
			ref:     "registry.example:8443/repo@sha256:" + testImageDigestHex,
			wantErr: "mixes :tag and @digest separators",
		},
		{
			name:    "two colons after the digest separator",
			ref:     "repo@sha256:" + testImageDigestHex + ":extra",
			wantErr: "expected a single <algorithm>:<digest> colon",
		},
		{name: "empty repository before at", ref: "@sha256:" + testImageDigestHex, wantErr: "empty repository name"},
		{name: "empty digest algorithm", ref: "repo@:" + testImageDigestHex, wantErr: "empty digest algorithm"},
		{name: "empty digest", ref: "repo@sha256:", wantErr: "empty digest"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateImageRef(tt.ref)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateImageRef(%q) error: %v", tt.ref, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateImageRef(%q) = nil, want error %q", tt.ref, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("validateImageRef(%q) error = %q, want it to contain %q", tt.ref, err.Error(), tt.wantErr)
			}
		})
	}
}

func TestIsBinaryNotFound_MatchesMissingBinaryErrors(t *testing.T) {
	// resolveSandboxImage degrades gracefully only for a missing
	// binary; every other failure fails clearly (SBX-FR-045), so
	// the classifier must match the phrasings exec and the test
	// seams produce and reject everything else.
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "exec.ErrNotFound", err: exec.ErrNotFound, want: true},
		{
			name: "wrapped exec.ErrNotFound",
			err:  fmt.Errorf("run opencode --version: %w", exec.ErrNotFound),
			want: true,
		},
		{name: "not found", err: fmt.Errorf("opencode not found"), want: true},
		{name: "no such file", err: fmt.Errorf("No such file or directory"), want: true},
		{name: "not installed", err: fmt.Errorf("opencode is not installed"), want: true},
		{name: "connection refused", err: fmt.Errorf("dial tcp: connection refused"), want: false},
		{name: "timeout", err: fmt.Errorf("opencode --version timed out after 3s"), want: false},
		{name: "unparseable output", err: fmt.Errorf("invalid opencode version output"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isBinaryNotFound(tt.err); got != tt.want {
				t.Errorf("isBinaryNotFound(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestValidateExplicitImage_NamesSource(t *testing.T) {
	// SBX-FR-046: a rejected explicit image must name where it
	// came from, so the user knows which of the three sources to
	// fix. Each source label gets one malformed case, plus a
	// valid case proving acceptance across every source.
	for _, source := range []string{ImageSourceFlag, ImageSourceEnv, ImageSourceConfig} {
		t.Run("valid from "+source, func(t *testing.T) {
			if err := ValidateExplicitImage("example.com/team/app:1.0", source); err != nil {
				t.Fatalf("ValidateExplicitImage(valid, %q) error: %v", source, err)
			}
		})
		t.Run("malformed from "+source, func(t *testing.T) {
			err := ValidateExplicitImage("repo;rm -rf:1", source)
			if err == nil {
				t.Fatalf("ValidateExplicitImage(malformed, %q) = nil, want an error", source)
			}
			if !strings.Contains(err.Error(), "invalid sandbox image from "+source) {
				t.Errorf("error %q does not name the source %q", err.Error(), source)
			}
			if !strings.Contains(err.Error(), "disallowed character") {
				t.Errorf("error %q does not carry the underlying reason", err.Error())
			}
		})
	}
}

func TestServerMajorFromHealthEndpoint_FailClosedSources(t *testing.T) {
	// SBX-FR-047: the health endpoint is a version source only
	// when it yields an exact <major>.<minor>.<patch> JSON
	// version; every degraded shape — transport failure, non-2xx,
	// nil body, non-JSON body, oversized body, malformed or
	// overflowing versions — yields nothing rather than guessing.
	// All cases run through the HTTPDo seam; one case leaves it
	// nil so the default client path (a refused localhost dial)
	// is exercised too.
	oversized := `{"version":"1.2.3","pad":"` + strings.Repeat("x", int(opencodeOutputCap)) + `"}`
	tests := []struct {
		name    string
		port    int
		httpDo  func(req *http.Request) (*http.Response, error)
		wantMaj int
		wantOK  bool
	}{
		{
			name: "v2 body",
			port: 4097,
			httpDo: func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != "http://localhost:4097/health" {
					t.Errorf("request URL = %q, want the server health URL", req.URL.String())
				}
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"version":"2.7.0"}`))}, nil
			},
			wantMaj: 2, wantOK: true,
		},
		{
			name: "v1 body",
			port: 0, // default port
			httpDo: func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != "http://localhost:4096/health" {
					t.Errorf("request URL = %q, want the default health URL", req.URL.String())
				}
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"version":"1.19.0"}`))}, nil
			},
			wantMaj: 1, wantOK: true,
		},
		{
			name: "transport failure",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return nil, fmt.Errorf("dial tcp: connection refused")
			},
		},
		{
			name: "non-2xx status",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 500,
					Body: io.NopCloser(strings.NewReader("boom"))}, nil
			},
		},
		{
			name: "nil body",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: nil}, nil
			},
		},
		{
			name: "html body",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader("<html><body>web ui</body></html>"))}, nil
			},
		},
		{
			name: "missing version field",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"status":"ok"}`))}, nil
			},
		},
		{
			name: "two-component version",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"version":"1.2"}`))}, nil
			},
		},
		{
			name: "four-component version",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"version":"1.2.3.4"}`))}, nil
			},
		},
		{
			name: "non-digit component",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"version":"1a.2.3"}`))}, nil
			},
		},
		{
			name: "whitespace around version",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"version":" 1.2.3"}`))}, nil
			},
		},
		{
			name: "major overflows int",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(`{"version":"99999999999999999999.1.2"}`))}, nil
			},
		},
		{
			name: "oversized body",
			port: 4097,
			httpDo: func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200,
					Body: io.NopCloser(strings.NewReader(oversized))}, nil
			},
		},
		{
			name:   "nil HTTPDo falls back to the default client",
			port:   1, // nothing listens on 1 — refused dial
			httpDo: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := Options{ServerPort: tt.port, HTTPDo: tt.httpDo}
			got, ok := serverMajorFromHealthEndpoint(opts)
			if ok != tt.wantOK || got != tt.wantMaj {
				t.Errorf("serverMajorFromHealthEndpoint() = (%d, %v), want (%d, %v)",
					got, ok, tt.wantMaj, tt.wantOK)
			}
		})
	}
}
