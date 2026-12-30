package setup

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unbound-force/unbound-force/internal/doctor"
	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// --- SETUP-FR-002: --opencode flag validation ---

func TestResolveRequestedMajor(t *testing.T) {
	tests := []struct {
		name    string
		given   bool
		raw     string
		want    runtimeversion.Major
		wantErr bool
	}{
		{name: "absent flag means default v1", given: false, raw: "", want: runtimeversion.MajorV1},
		{name: "absent flag ignores stray raw value", given: false, raw: "garbage", want: runtimeversion.MajorV1},
		{name: "explicit v1", given: true, raw: "v1", want: runtimeversion.MajorV1},
		{name: "explicit v2", given: true, raw: "v2", want: runtimeversion.MajorV2},
		{name: "explicit empty", given: true, raw: "", wantErr: true},
		{name: "uppercase V2", given: true, raw: "V2", wantErr: true},
		{name: "uppercase V1", given: true, raw: "V1", wantErr: true},
		{name: "unknown token v3", given: true, raw: "v3", wantErr: true},
		{name: "bare major 2", given: true, raw: "2", wantErr: true},
		{name: "trailing space", given: true, raw: "v2 ", wantErr: true},
		{name: "overlong value", given: true, raw: strings.Repeat("v2 ", 500), wantErr: true},
		{name: "injection payload", given: true, raw: "v2; rm -rf /", wantErr: true},
		{name: "newline payload", given: true, raw: "v2\n--yes", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveRequestedMajor(tt.given, tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("resolveRequestedMajor(%v, %q) = %v, want error", tt.given, tt.raw, got)
				}
				// The error names the received value and the
				// accepted set, and states no fallback ran.
				for _, want := range []string{fmt.Sprintf("%q", tt.raw), `"v1"`, `"v2"`, "no default fallback"} {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q missing %q", err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveRequestedMajor(%v, %q): %v", tt.given, tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("resolveRequestedMajor(%v, %q) = %v, want %v", tt.given, tt.raw, got, tt.want)
			}
		})
	}
}

// TestRun_InvalidOpencodeMajor_AbortsBeforeAnyStep verifies the
// fail-closed contract at the command boundary: an invalid
// --opencode value aborts Run before any install or detection step
// — no environment variable is read, no binary is looked up, no
// command runs — with no default fallback and no partial state.
func TestRun_InvalidOpencodeMajor_AbortsBeforeAnyStep(t *testing.T) {
	var getenvCalls, lookPathCalls, execCalls int
	var buf bytes.Buffer
	opts := Options{
		TargetDir: t.TempDir(),
		Stdout:    &buf,
		Stderr:    &buf,
		LookPath: func(string) (string, error) {
			lookPathCalls++
			return "", fmt.Errorf("not found")
		},
		Getenv: func(string) string {
			getenvCalls++
			return ""
		},
		ExecBounded: func(context.Context, string, ...string) ([]byte, error) {
			execCalls++
			return nil, fmt.Errorf("must not run")
		},
		OpencodeMajor:      "V2",
		OpencodeMajorGiven: true,
	}
	err := Run(opts)
	if err == nil {
		t.Fatal("Run with invalid --opencode value succeeded, want fail-closed abort")
	}
	for _, want := range []string{`"V2"`, `"v1"`, `"v2"`, "no default fallback"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}
	if getenvCalls != 0 || lookPathCalls != 0 || execCalls != 0 {
		t.Errorf("abort was not before all steps: getenv=%d lookPath=%d exec=%d", getenvCalls, lookPathCalls, execCalls)
	}
}

// TestRun_ValidOpencodeMajor_V2ReachesNpmNotHomebrew verifies the
// full Run wiring of the explicit v2 request: npm is the transport
// (never Homebrew), the fetch runs with --ignore-scripts, and —
// because the stubbed fetch cannot produce the real registry
// tarball — the recorded sha512 verification aborts fail-closed,
// naming expected and observed digests, with nothing installed.
func TestRun_ValidOpencodeMajor_V2ReachesNpmNotHomebrew(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)
	for _, d := range []string{".hive", ".opencode", ".dewey"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	rec := &cmdRecorder{outputs: map[string]string{}}
	var boundedCalls []string
	var buf bytes.Buffer
	opts := Options{
		TargetDir: dir,
		Stdout:    &buf,
		Stderr:    &buf,
		LookPath: stubLookPath(map[string]string{
			// opencode absent on purpose: v2 installs even when a
			// binary is already present, but the npm stub below
			// cannot satisfy the integrity check, so this test
			// asserts the fail-closed abort path end to end.
			"opencode":      "/usr/local/bin/opencode",
			"gaze":          "/usr/local/bin/gaze",
			"gh":            "/usr/local/bin/gh",
			"node":          "/usr/local/bin/node",
			"npm":           "/usr/local/bin/npm",
			"openspec":      "/usr/local/bin/openspec",
			"uv":            "/usr/local/bin/uv",
			"specify":       "/usr/local/bin/specify",
			"replicator":    "/usr/local/bin/replicator",
			"dewey":         "/usr/local/bin/dewey",
			"ollama":        "/usr/local/bin/ollama",
			"podman":        "/usr/local/bin/podman",
			"devpod":        "/usr/local/bin/devpod",
			"golangci-lint": "/usr/local/bin/golangci-lint",
			"govulncheck":   "/usr/local/bin/govulncheck",
		}),
		ExecCmd:      rec.execCmd,
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
		WriteFile:    os.WriteFile,
		ExecBounded: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			boundedCalls = append(boundedCalls, name+" "+strings.Join(args, " "))
			if len(args) > 0 && args[0] == "pack" {
				// Write a tarball whose bytes cannot match the
				// recorded dist.integrity of the real package.
				dest := ""
				for i, a := range args {
					if a == "--pack-destination" && i+1 < len(args) {
						dest = args[i+1]
					}
				}
				if err := os.WriteFile(filepath.Join(dest, "opencode-cli-2.6.6.tgz"), []byte("stub tarball"), 0644); err != nil {
					return nil, err
				}
			}
			return []byte(""), nil
		},
		OpencodeMajor:      "v2",
		OpencodeMajorGiven: true,
	}
	err := Run(opts)
	if err == nil {
		t.Fatal("Run with a stubbed v2 fetch should fail on the integrity mismatch, got success")
	}

	// npm pack ran with --ignore-scripts, and the install step never
	// ran because verification failed first.
	packCalled := false
	installCalled := false
	for _, call := range boundedCalls {
		if strings.HasPrefix(call, "npm pack ") && strings.Contains(call, "--ignore-scripts") && strings.Contains(call, "@opencode/cli@2.6.6") {
			packCalled = true
		}
		if strings.HasPrefix(call, "npm install -g ") {
			installCalled = true
		}
	}
	if !packCalled {
		t.Errorf("expected bounded npm pack with --ignore-scripts, calls: %v", boundedCalls)
	}
	if installCalled {
		t.Error("npm install ran despite integrity verification failing")
	}
	// v2 never goes through Homebrew or curl.
	for _, call := range rec.calls {
		if strings.Contains(call, "anomalyco/tap/opencode") || strings.Contains(call, "opencode.ai/install") {
			t.Errorf("v2 request used a non-npm transport: %s", call)
		}
	}
	// The failure names expected and observed digests.
	out := buf.String()
	if !strings.Contains(out, "integrity mismatch") || !strings.Contains(out, opencodeV2Integrity) {
		t.Errorf("output missing integrity mismatch naming digests: %s", out)
	}
}

// --- SETUP-FR-002: npm step bound ---

func TestNpmStepTimeout(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    time.Duration
		wantErr bool
	}{
		{name: "empty means default 120s", raw: "", want: 120 * time.Second},
		{name: "all-space means default 120s", raw: "   ", want: 120 * time.Second},
		{name: "bare integer", raw: "150", want: 150 * time.Second},
		{name: "fractional", raw: "7.5", want: 7500 * time.Millisecond},
		{name: "minimum bound", raw: "1", want: 1 * time.Second},
		{name: "maximum bound", raw: "900", want: 900 * time.Second},
		{name: "below range", raw: "0.5", wantErr: true},
		{name: "zero", raw: "0", wantErr: true},
		{name: "negative", raw: "-5", wantErr: true},
		{name: "above range", raw: "901", wantErr: true},
		{name: "non-numeric", raw: "abc", wantErr: true},
		{name: "NaN", raw: "NaN", wantErr: true},
		{name: "infinity", raw: "Inf", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := npmStepTimeout(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("npmStepTimeout(%q) = %v, want error", tt.raw, got)
				}
				for _, want := range []string{fmt.Sprintf("%q", tt.raw), "1 to 900 seconds"} {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q missing %q", err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("npmStepTimeout(%q): %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("npmStepTimeout(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

// --- SETUP-FR-001: version-manager pin detection ---

func TestDetectOpencodePin_EnvVar(t *testing.T) {
	for _, envVar := range opencodeVersionEnvVars {
		t.Run(envVar.name, func(t *testing.T) {
			opts := &Options{
				TargetDir: t.TempDir(),
				Getenv:    stubGetenv(map[string]string{envVar.name: "2.6.6"}),
				LookPath:  stubLookPath(map[string]string{}),
				ReadFile:  os.ReadFile,
			}
			pin := detectOpencodePin(opts)
			if !pin.pinned || pin.manager != envVar.manager || pin.failSafeReason != "" {
				t.Errorf("detectOpencodePin = %+v, want pinned by %s", pin, envVar.manager)
			}
		})
	}
}

func TestDetectOpencodePin_MiseTargetConfig(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, target, "mise.toml", "[tools]\nopencode = \"2.6.6\"\n")
	opts := &Options{
		TargetDir: target,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || pin.manager != "mise" || pin.failSafeReason != "" {
		t.Errorf("detectOpencodePin = %+v, want pinned by mise", pin)
	}
}

func TestDetectOpencodePin_MiseHomeToolVersions(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, home, ".tool-versions", "nodejs 22.15.0\nopencode 2.6.6\n")
	opts := &Options{
		TargetDir: target,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || pin.manager != "mise" || pin.failSafeReason != "" {
		t.Errorf("detectOpencodePin = %+v, want pinned by mise", pin)
	}
}

func TestDetectOpencodePin_MiseStandardConfigLocation(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, filepath.Join(home, ".config", "mise"), "config.toml", "[tools]\nopencode = \"2.6.6\"\n")
	opts := &Options{
		TargetDir: target,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || pin.manager != "mise" || pin.failSafeReason != "" {
		t.Errorf("detectOpencodePin = %+v, want pinned by mise", pin)
	}
}

func TestDetectOpencodePin_AsdfToolVersions(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, target, ".tool-versions", "opencode 2.6.6\nnodejs 22.15.0\n")
	opts := &Options{
		TargetDir: target,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"asdf": "/usr/bin/asdf"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || pin.manager != "asdf" || pin.failSafeReason != "" {
		t.Errorf("detectOpencodePin = %+v, want pinned by asdf", pin)
	}
}

func TestDetectOpencodePin_NoPin(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, home, "mise.toml", "[tools]\nnodejs = \"22.15.0\"\n")
	createFile(t, home, ".tool-versions", "nodejs 22.15.0\n")
	opts := &Options{
		TargetDir: target,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise", "asdf": "/usr/bin/asdf"}),
		ReadFile:  os.ReadFile,
	}
	if pin := detectOpencodePin(opts); pin.pinned {
		t.Errorf("detectOpencodePin = %+v, want no pin from configs that never mention opencode", pin)
	}
}

func TestDetectOpencodePin_PinFileWithoutManagerIsNotAPin(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, home, ".tool-versions", "opencode 2.6.6\n")
	opts := &Options{
		TargetDir: target,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{}),
		ReadFile:  os.ReadFile,
	}
	if pin := detectOpencodePin(opts); pin.pinned {
		t.Errorf("detectOpencodePin = %+v, want no pin without a manager on PATH", pin)
	}
}

func TestDetectOpencodePin_MiseWithoutHomeFailsSafe(t *testing.T) {
	var stderr bytes.Buffer
	opts := &Options{
		TargetDir: t.TempDir(),
		Stderr:    &stderr,
		Getenv:    stubGetenv(map[string]string{}), // HOME unset
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || pin.failSafeReason == "" {
		t.Fatalf("detectOpencodePin = %+v, want fail-safe pinned with a reason", pin)
	}
	if !strings.Contains(pin.failSafeReason, "home") {
		t.Errorf("fail-safe reason %q must name the failed signal", pin.failSafeReason)
	}
	result := opencodePinHonored(opts, pin)
	if result.action != "skipped" {
		t.Errorf("action = %q, want skipped", result.action)
	}
	if !strings.Contains(stderr.String(), pin.failSafeReason) {
		t.Errorf("stderr %q missing warning naming %q", stderr.String(), pin.failSafeReason)
	}
}

func TestDetectOpencodePin_SymlinkEscapeFailsSafe(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target bool // escape via the target-dir candidate, else home
	}{
		{name: "target", target: true},
		{name: "home", target: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := t.TempDir()
			home := t.TempDir()
			outside := t.TempDir()
			createFile(t, outside, "evil.toml", "[tools]\nopencode = \"2.6.6\"\n")

			var linkPath string
			if tc.target {
				linkPath = filepath.Join(target, "mise.toml")
			} else {
				linkPath = filepath.Join(home, ".config", "mise", "config.toml")
				if err := os.MkdirAll(filepath.Dir(linkPath), 0755); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
			}
			if err := os.Symlink(filepath.Join(outside, "evil.toml"), linkPath); err != nil {
				t.Fatalf("symlink: %v", err)
			}

			var stderr bytes.Buffer
			opts := &Options{
				TargetDir: target,
				Stderr:    &stderr,
				Getenv:    stubGetenv(map[string]string{"HOME": home}),
				LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
				ReadFile:  os.ReadFile,
			}
			pin := detectOpencodePin(opts)
			if !pin.pinned || pin.failSafeReason == "" {
				t.Fatalf("detectOpencodePin = %+v, want fail-safe pinned", pin)
			}
			for _, want := range []string{"rejected", "resolves to", "outside"} {
				if !strings.Contains(pin.failSafeReason, want) {
					t.Errorf("fail-safe reason %q missing %q", pin.failSafeReason, want)
				}
			}
			// The skip warning on stderr names the failed signal.
			result := opencodePinHonored(opts, pin)
			if result.action != "skipped" {
				t.Errorf("action = %q, want skipped", result.action)
			}
			if !strings.Contains(stderr.String(), "pin detection failed") || !strings.Contains(stderr.String(), pin.failSafeReason) {
				t.Errorf("stderr %q missing fail-safe warning naming %q", stderr.String(), pin.failSafeReason)
			}
		})
	}
}

func TestDetectOpencodePin_SymlinkLoopFailsSafe(t *testing.T) {
	home := t.TempDir()
	// A mise.toml that links to itself: resolution revisits the
	// symlink and must be refused as a loop.
	linkPath := filepath.Join(home, "mise.toml")
	if err := os.Symlink(linkPath, linkPath); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	var stderr bytes.Buffer
	opts := &Options{
		TargetDir: t.TempDir(),
		Stderr:    &stderr,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || !strings.Contains(pin.failSafeReason, "symlink loop") {
		t.Fatalf("detectOpencodePin = %+v, want fail-safe pinned naming the loop", pin)
	}
	if result := opencodePinHonored(opts, pin); result.action != "skipped" {
		t.Errorf("action = %q, want skipped", result.action)
	}
	if !strings.Contains(stderr.String(), "pin detection failed") {
		t.Errorf("stderr %q missing fail-safe warning", stderr.String())
	}
}

func TestDetectOpencodePin_MalformedToolVersionsEntryFailsSafe(t *testing.T) {
	home := t.TempDir()
	// opencode named with no version: a malformed entry the scan
	// cannot classify, so the machine is treated as pinned.
	createFile(t, home, ".tool-versions", "nodejs 22.15.0\nopencode\n")
	opts := &Options{
		TargetDir: t.TempDir(),
		Stderr:    &bytes.Buffer{},
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || pin.failSafeReason == "" {
		t.Fatalf("detectOpencodePin = %+v, want fail-safe pinned on malformed entry", pin)
	}
	if !strings.Contains(pin.failSafeReason, "malformed") {
		t.Errorf("fail-safe reason %q must name the malformed signal", pin.failSafeReason)
	}
}

func TestDetectOpencodePin_UnclassifiableMentionFailsSafe(t *testing.T) {
	home := t.TempDir()
	// A dotted `tools.opencode` pin is a valid mise form this scan
	// does not classify as a declaration: uncertain, so fail-safe.
	createFile(t, home, "mise.toml", "tools.opencode = \"2.6.6\"\n")
	opts := &Options{
		TargetDir: t.TempDir(),
		Stderr:    &bytes.Buffer{},
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	pin := detectOpencodePin(opts)
	if !pin.pinned || pin.failSafeReason == "" {
		t.Fatalf("detectOpencodePin = %+v, want fail-safe pinned on unclassifiable mention", pin)
	}
	if !strings.Contains(pin.failSafeReason, "could not be classified") {
		t.Errorf("fail-safe reason %q must name the uncertainty", pin.failSafeReason)
	}
}

func TestDetectOpencodePin_CommentsAreNotDeclarations(t *testing.T) {
	home := t.TempDir()
	createFile(t, home, "mise.toml", "# opencode = \"disabled\"\n[tools]\nnodejs = \"22.15.0\" # opencode mention\n")
	opts := &Options{
		TargetDir: t.TempDir(),
		Stderr:    &bytes.Buffer{},
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise"}),
		ReadFile:  os.ReadFile,
	}
	if pin := detectOpencodePin(opts); pin.pinned {
		t.Errorf("detectOpencodePin = %+v, want no pin from comments", pin)
	}
}

// TestScanOpencodeDeclaration_MiseForms pins the accepted mise
// declaration forms, so a syntax tweak cannot silently turn a pin
// into a negative signal.
func TestScanOpencodeDeclaration_MiseForms(t *testing.T) {
	// Each accepted declaration form reports declared, not
	// uncertain.
	for _, declared := range []string{
		"[tools]\nopencode = \"2.6.6\"\n",
		"opencode = \"2.6.6\"\n",
		"\"opencode\" = \"2.6.6\"\n",
		"opencode=\"2.6.6\"\n",
		"[tools]\nnodejs = \"22\"\n[tools.opencode]\nversion = \"2.6.6\"\n",
		"[opencode]\nversion = \"2.6.6\"\n",
	} {
		if d, u := scanOpencodeDeclaration([]byte(declared), true); !d || u {
			t.Errorf("scanOpencodeDeclaration(%q) = declared=%v uncertain=%v, want a recognized declaration", declared, d, u)
		}
	}
	// Configs that never declare opencode carry no signal —
	// including a commented-out pin, since comments are stripped.
	for _, plain := range []string{
		"[tools]\nnodejs = \"22.15.0\"\n",
		"# opencode = \"2.6.6\"\n",
	} {
		if d, u := scanOpencodeDeclaration([]byte(plain), true); d || u {
			t.Errorf("scanOpencodeDeclaration(%q) = declared=%v uncertain=%v, want no signal", plain, d, u)
		}
	}
	// The dotted tools.opencode pin is a valid mise form this scan
	// does not classify as a declaration: uncertain, so the caller
	// fails safe.
	if d, u := scanOpencodeDeclaration([]byte("tools.opencode = \"2.6.6\"\n"), true); d || !u {
		t.Errorf("scanOpencodeDeclaration(dotted form) = declared=%v uncertain=%v, want uncertain", d, u)
	}
}

// --- SETUP-FR-001: pin-honoring through the install dispatch ---

func TestInstallOpenCode_PinHonoredOnV2Request(t *testing.T) {
	// A version-manager pin outranks the explicit v2 request: no
	// npm step runs (pin-honoring is absolute), and the already
	// pinned binary is left alone.
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, target, "mise.toml", "[tools]\nopencode = \"2.6.6\"\n")

	var boundedCalls []string
	var buf bytes.Buffer
	opts := &Options{
		TargetDir: target,
		Stdout:    &buf,
		Stderr:    &buf,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath: stubLookPath(map[string]string{
			"opencode": "/opencode-root/bin/opencode",
			"mise":     "/usr/bin/mise",
		}),
		ReadFile: os.ReadFile,
		ExecBounded: func(context.Context, string, ...string) ([]byte, error) {
			boundedCalls = append(boundedCalls, "exec")
			return nil, nil
		},
		OpencodeMajor:      "v2",
		OpencodeMajorGiven: true,
	}
	result := installOpenCode(opts, doctor.DetectedEnvironment{})
	if result.action != "already installed" {
		t.Errorf("action = %q, want already installed", result.action)
	}
	if !strings.Contains(result.detail, "mise") {
		t.Errorf("detail %q must name the manager", result.detail)
	}
	if len(boundedCalls) != 0 {
		t.Errorf("pin must prevent every install step, got %v", boundedCalls)
	}
}

func TestInstallOpenCode_PinnedWithoutBinarySkips(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, target, ".tool-versions", "opencode 2.6.6\n")

	var buf bytes.Buffer
	opts := &Options{
		TargetDir:          target,
		Stdout:             &buf,
		Stderr:             &buf,
		Getenv:             stubGetenv(map[string]string{"HOME": home}),
		LookPath:           stubLookPath(map[string]string{"asdf": "/usr/bin/asdf"}),
		ReadFile:           os.ReadFile,
		OpencodeMajor:      "v2",
		OpencodeMajorGiven: true,
	}
	result := installOpenCode(opts, doctor.DetectedEnvironment{})
	if result.action != "skipped" {
		t.Errorf("action = %q, want skipped (never install unpinned on a pinning host)", result.action)
	}
	if !strings.Contains(result.detail, "asdf") {
		t.Errorf("detail %q must name the manager", result.detail)
	}
}

func TestInstallOpenCode_DefaultPathStillHonorsPin(t *testing.T) {
	// The default (no --opencode flag) path must honor pins exactly
	// like the explicit v2 path.
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, target, "mise.toml", "opencode = \"2.6.6\"\n")

	var buf bytes.Buffer
	opts := &Options{
		TargetDir: target,
		Stdout:    &buf,
		Stderr:    &buf,
		Getenv:    stubGetenv(map[string]string{"HOME": home}),
		LookPath:  stubLookPath(map[string]string{"mise": "/usr/bin/mise", "opencode": "/usr/local/bin/opencode"}),
		ReadFile:  os.ReadFile,
	}
	result := installOpenCode(opts, doctor.DetectedEnvironment{})
	if result.action != "already installed" || !strings.Contains(result.detail, "mise") {
		t.Errorf("result = %+v, want already installed with the pin named", result)
	}
}

func TestInstallOpenCode_InvalidMajorDirectCallFailsClosed(t *testing.T) {
	// Direct callers that bypass Run's validation still get the
	// fail-closed abort — never a silent fallback to v1.
	var buf bytes.Buffer
	opts := Options{
		TargetDir: t.TempDir(),
		Stdout:    &buf,
		Stderr:    &buf,
		Getenv:    stubGetenv(map[string]string{}),
		LookPath:  stubLookPath(map[string]string{}),
		ReadFile:  os.ReadFile,
		ExecBounded: func(context.Context, string, ...string) ([]byte, error) {
			t.Error("ExecBounded must not run for an invalid major")
			return nil, nil
		},
		OpencodeMajor:      "v2 && echo pwned",
		OpencodeMajorGiven: true,
	}
	result := installOpenCode(&opts, doctor.DetectedEnvironment{})
	if result.action != "failed" {
		t.Errorf("action = %q, want failed", result.action)
	}
	if result.err == nil || !strings.Contains(result.err.Error(), "invalid --opencode value") {
		t.Errorf("err = %v, want fail-closed invalid-value error", result.err)
	}
}
