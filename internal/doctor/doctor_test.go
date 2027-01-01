package doctor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
	"github.com/unbound-force/unbound-force/internal/sandbox"
	"github.com/unbound-force/unbound-force/internal/scaffold"
)

// --- Test helpers ---

// stubLookPath returns a function that simulates exec.LookPath.
// Keys in the map are binary names; values are their paths.
func stubLookPath(found map[string]string) func(string) (string, error) {
	return func(name string) (string, error) {
		if path, ok := found[name]; ok {
			return path, nil
		}
		return "", fmt.Errorf("executable %q not found", name)
	}
}

// stubLookPathSimple returns a LookPath that returns /usr/local/bin/<name>
// for found binaries.
func stubLookPathSimple(found map[string]bool) func(string) (string, error) {
	return func(name string) (string, error) {
		if found[name] {
			return "/usr/local/bin/" + name, nil
		}
		return "", fmt.Errorf("executable %q not found", name)
	}
}

// stubExecCmd returns a function that returns canned output for commands.
func stubExecCmd(outputs map[string]string, errors map[string]error) func(string, ...string) ([]byte, error) {
	return func(name string, args ...string) ([]byte, error) {
		key := name
		if len(args) > 0 {
			key = name + " " + strings.Join(args, " ")
		}
		if err, ok := errors[key]; ok {
			out := ""
			if o, ok2 := outputs[key]; ok2 {
				out = o
			}
			return []byte(out), err
		}
		if out, ok := outputs[key]; ok {
			return []byte(out), nil
		}
		return nil, fmt.Errorf("command %q not stubbed", key)
	}
}

// stubExecCmdTimeout wraps a stubExecCmd to match ExecCmdTimeout signature.
// The timeout parameter is ignored since tests control behavior via the map.
func stubExecCmdTimeout(outputs map[string]string, errors map[string]error) func(time.Duration, string, ...string) ([]byte, error) {
	inner := stubExecCmd(outputs, errors)
	return func(_ time.Duration, name string, args ...string) ([]byte, error) {
		return inner(name, args...)
	}
}

// stubRuntimeProbe pins the opencode runtime probe to a fixed result so
// tests never need a real binary (Constitution Principle IV). It mirrors
// the scaffold's stubRuntimeProbe helpers over the same seam
// (SC-FR-025, SC-FR-030).
func stubRuntimeProbe(result runtimeversion.Result) func(func(string) (string, error), time.Duration) (runtimeversion.Result, error) {
	return func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
		return result, nil
	}
}

// stubRuntimeProbeV1 pins a v1 runtime result, the dual-period default.
func stubRuntimeProbeV1() func(func(string) (string, error), time.Duration) (runtimeversion.Result, error) {
	return stubRuntimeProbe(runtimeversion.Result{
		Major:   runtimeversion.MajorV1,
		Version: runtimeversion.Version{Major: 1, Minor: 19, Patch: 6},
	})
}

// stubRuntimeProbeV2 pins the v2 runtime result named by SC-FR-030's
// reporting scenario (opencode 2.6.6).
func stubRuntimeProbeV2() func(func(string) (string, error), time.Duration) (runtimeversion.Result, error) {
	return stubRuntimeProbe(runtimeversion.Result{
		Major:   runtimeversion.MajorV2,
		Version: runtimeversion.Version{Major: 2, Minor: 6, Patch: 6},
	})
}

// stubEvalSymlinks returns a function that resolves paths via a map.
func stubEvalSymlinks(resolved map[string]string) func(string) (string, error) {
	return func(path string) (string, error) {
		if r, ok := resolved[path]; ok {
			return r, nil
		}
		return path, nil // identity if not in map
	}
}

// stubGetenv returns a function that reads env vars from a map.
func stubGetenv(vars map[string]string) func(string) string {
	return func(key string) string {
		return vars[key]
	}
}

// stubReadFile returns a function that reads files from a map.
func stubReadFile(files map[string][]byte) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		if data, ok := files[path]; ok {
			return data, nil
		}
		return nil, fmt.Errorf("file %q not found", path)
	}
}

// createFile creates a file with content in a temp dir.
func createFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// --- Options.defaults tests ---

func TestOptions_Defaults_FillsZeroFields(t *testing.T) {
	var opts Options
	opts.defaults()

	if opts.TargetDir == "" {
		t.Error("defaults() should set TargetDir when empty")
	}
	if opts.Format != "text" {
		t.Errorf("Format = %q, want %q", opts.Format, "text")
	}
	if opts.Stdout == nil {
		t.Error("defaults() should set Stdout when nil")
	}
	if opts.LookPath == nil {
		t.Error("defaults() should set LookPath when nil")
	}
	if opts.ExecCmd == nil {
		t.Error("defaults() should set ExecCmd when nil")
	}
	if opts.ExecCmdTimeout == nil {
		t.Error("defaults() should set ExecCmdTimeout when nil")
	}
	if opts.EvalSymlinks == nil {
		t.Error("defaults() should set EvalSymlinks when nil")
	}
	if opts.Getenv == nil {
		t.Error("defaults() should set Getenv when nil")
	}
	if opts.ReadFile == nil {
		t.Error("defaults() should set ReadFile when nil")
	}
	if opts.EmbedCheck == nil {
		t.Error("defaults() should set EmbedCheck when nil")
	}
}

func TestOptions_Defaults_PreservesNonZeroFields(t *testing.T) {
	customDir := "/custom/dir"
	customFormat := "json"
	var customBuf bytes.Buffer
	customLookPath := func(string) (string, error) { return "custom", nil }

	opts := Options{
		TargetDir: customDir,
		Format:    customFormat,
		Stdout:    &customBuf,
		LookPath:  customLookPath,
	}
	opts.defaults()

	if opts.TargetDir != customDir {
		t.Errorf("TargetDir = %q, want %q (should preserve)", opts.TargetDir, customDir)
	}
	if opts.Format != customFormat {
		t.Errorf("Format = %q, want %q (should preserve)", opts.Format, customFormat)
	}
	if opts.Stdout != &customBuf {
		t.Error("Stdout should be preserved when non-nil")
	}
	// LookPath is a function; test it returns the custom value.
	path, _ := opts.LookPath("anything")
	if path != "custom" {
		t.Error("LookPath should be preserved when non-nil")
	}
	// Other fields should still be populated.
	if opts.ExecCmd == nil {
		t.Error("ExecCmd should be set even when LookPath is pre-set")
	}
	if opts.EmbedCheck == nil {
		t.Error("EmbedCheck should be set by defaults()")
	}
}

// --- Phase 2: Foundation tests (T010) ---

func TestDetectEnvironment_GoenvDetected(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPath(map[string]string{"goenv": "/opt/homebrew/bin/goenv"}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
	}

	env := DetectEnvironment(opts)

	if len(env.Managers) != 1 {
		t.Fatalf("detected %d managers (%+v), want 1: only goenv is on PATH", len(env.Managers), env.Managers)
	}

	found := false
	for _, m := range env.Managers {
		if m.Kind == ManagerGoenv {
			found = true
			if m.Path != "/opt/homebrew/bin/goenv" {
				t.Errorf("goenv path = %q, want /opt/homebrew/bin/goenv", m.Path)
			}
		}
	}
	if !found {
		t.Error("goenv not detected")
	}
}

func TestDetectEnvironment_NvmDetected(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPathSimple(map[string]bool{}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{"NVM_DIR": "/home/user/.nvm"}),
	}

	env := DetectEnvironment(opts)

	if len(env.Managers) != 1 {
		t.Fatalf("detected %d managers (%+v), want 1: only NVM_DIR is set", len(env.Managers), env.Managers)
	}

	found := false
	for _, m := range env.Managers {
		if m.Kind == ManagerNvm {
			found = true
			if m.Path != "/home/user/.nvm" {
				t.Errorf("nvm path = %q, want /home/user/.nvm", m.Path)
			}
		}
	}
	if !found {
		t.Error("nvm not detected via NVM_DIR")
	}
}

func TestDetectEnvironment_HomebrewDetected(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPath(map[string]string{"brew": "/opt/homebrew/bin/brew"}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
	}

	env := DetectEnvironment(opts)

	if len(env.Managers) != 1 {
		t.Fatalf("detected %d managers (%+v), want 1: only brew is on PATH", len(env.Managers), env.Managers)
	}

	found := false
	for _, m := range env.Managers {
		if m.Kind == ManagerHomebrew {
			found = true
		}
	}
	if !found {
		t.Error("Homebrew not detected")
	}
}

func TestDetectEnvironment_DnfDetected(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPath(map[string]string{"dnf": "/usr/bin/dnf"}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
	}

	env := DetectEnvironment(opts)

	if len(env.Managers) != 1 {
		t.Fatalf("detected %d managers (%+v), want 1: only dnf is on PATH", len(env.Managers), env.Managers)
	}

	found := false
	for _, m := range env.Managers {
		if m.Kind == ManagerDnf {
			found = true
			if len(m.Manages) != 1 || m.Manages[0] != "packages" {
				t.Errorf("dnf manages = %v, want [packages]", m.Manages)
			}
		}
	}
	if !found {
		t.Error("dnf not detected")
	}
}

func TestDetectEnvironment_DnfNotDetected(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPathSimple(map[string]bool{}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
	}

	env := DetectEnvironment(opts)

	if len(env.Managers) != 0 {
		t.Fatalf("detected %d managers (%+v), want 0: nothing is on PATH or set", len(env.Managers), env.Managers)
	}

	for _, m := range env.Managers {
		if m.Kind == ManagerDnf {
			t.Error("dnf should not be detected when not in PATH")
		}
	}
}

func TestDetectEnvironment_NoManagers(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPathSimple(map[string]bool{}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
	}

	env := DetectEnvironment(opts)

	if env.Managers == nil {
		t.Error("Managers should be empty slice, not nil")
	}
	if len(env.Managers) != 0 {
		t.Errorf("expected 0 managers, got %d", len(env.Managers))
	}
}

func TestDetectEnvironment_Platform(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPathSimple(map[string]bool{}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
	}

	env := DetectEnvironment(opts)

	if env.Platform == "" {
		t.Error("Platform should not be empty")
	}
	if !strings.Contains(env.Platform, "/") {
		t.Errorf("Platform %q should contain /", env.Platform)
	}
}

func TestDetectProvenance_AllManagerKinds(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		resolved map[string]string
		want     ManagerKind
	}{
		{"goenv shims", "/home/user/.goenv/shims/go", nil, ManagerGoenv},
		{"goenv versions", "/home/user/.goenv/versions/1.24.3/bin/go", nil, ManagerGoenv},
		{"pyenv shims", "/home/user/.pyenv/shims/python", nil, ManagerPyenv},
		{"pyenv versions", "/home/user/.pyenv/versions/3.12/bin/python", nil, ManagerPyenv},
		{"nvm", "/home/user/.nvm/versions/node/v22.15.0/bin/node", nil, ManagerNvm},
		{"fnm multishells", "/tmp/fnm_multishells/123/bin/node", nil, ManagerFnm},
		{"fnm node-versions", "/home/user/.local/share/fnm/node-versions/v22/bin/node", nil, ManagerFnm},
		{"mise installs", "/home/user/.local/share/mise/installs/go/1.24/bin/go", nil, ManagerMise},
		{"mise shims", "/home/user/.local/share/mise/shims/go", nil, ManagerMise},
		{"bun", "/home/user/.bun/bin/bun", nil, ManagerBun},
		{"homebrew", "/usr/local/bin/gaze", map[string]string{"/usr/local/bin/gaze": "/usr/local/Cellar/gaze/0.10.0/bin/gaze"}, ManagerHomebrew},
		{"direct", "/usr/local/go/bin/go", nil, ManagerDirect},
		{"system usr/bin", "/usr/bin/python3", nil, ManagerSystem},
		{"system snap", "/snap/bin/go", nil, ManagerSystem},
		{"unknown", "/opt/custom/bin/tool", nil, ManagerUnknown},
		{"empty path", "", nil, ManagerUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &Options{
				EvalSymlinks: stubEvalSymlinks(tt.resolved),
			}
			got := DetectProvenance(tt.path, opts)
			if got != tt.want {
				t.Errorf("DetectProvenance(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestInstallHint_GoenvDetected(t *testing.T) {
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerGoenv, Path: "/opt/homebrew/bin/goenv", Manages: []string{"go"}},
		},
	}

	hint := installHint("go", env)
	if !strings.Contains(hint, "goenv install") {
		t.Errorf("hint = %q, want goenv install command", hint)
	}
}

func TestInstallHint_HomebrewFallback(t *testing.T) {
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerHomebrew, Path: "/opt/homebrew/bin/brew", Manages: []string{"packages"}},
		},
	}

	hint := installHint("gaze", env)
	if !strings.Contains(hint, "brew install") {
		t.Errorf("hint = %q, want brew install command", hint)
	}
}

func TestInstallHint_NoManager(t *testing.T) {
	env := DetectedEnvironment{
		Managers: []ManagerInfo{},
	}

	hint := installHint("opencode", env)
	if !strings.Contains(hint, "curl") {
		t.Errorf("hint = %q, want curl install command", hint)
	}
}

func TestInstallHint_NvmForNode(t *testing.T) {
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerNvm, Path: "/home/user/.nvm", Manages: []string{"node"}},
		},
	}

	hint := installHint("node", env)
	if !strings.Contains(hint, "nvm install") {
		t.Errorf("hint = %q, want nvm install command", hint)
	}
}

func TestSeverity_MarshalJSON(t *testing.T) {
	tests := []struct {
		sev  Severity
		want string
	}{
		{Pass, `"pass"`},
		{Warn, `"warn"`},
		{Fail, `"fail"`},
	}

	for _, tt := range tests {
		data, err := json.Marshal(tt.sev)
		if err != nil {
			t.Fatalf("Marshal(%v): %v", tt.sev, err)
		}
		if string(data) != tt.want {
			t.Errorf("Marshal(%v) = %s, want %s", tt.sev, data, tt.want)
		}
	}
}

func TestSeverity_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		input string
		want  Severity
	}{
		{`"pass"`, Pass},
		{`"warn"`, Warn},
		{`"fail"`, Fail},
	}

	for _, tt := range tests {
		var got Severity
		if err := json.Unmarshal([]byte(tt.input), &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", tt.input, err)
		}
		if got != tt.want {
			t.Errorf("Unmarshal(%s) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestSeverity_UnmarshalJSON_Invalid(t *testing.T) {
	var got Severity
	err := json.Unmarshal([]byte(`"invalid"`), &got)
	if err == nil {
		t.Error("expected error for invalid severity string")
	}
}

// --- Phase 3: User Story 1 tests (T011-T022) ---

func TestCheckCoreTools(t *testing.T) {
	opts := &Options{
		TargetDir: t.TempDir(),
		LookPath: stubLookPath(map[string]string{
			"go":         "/home/user/.goenv/shims/go",
			"gaze":       "/opt/homebrew/bin/gaze",
			"dewey":      "/opt/homebrew/bin/dewey",
			"node":       "/home/user/.nvm/versions/node/v22.15.0/bin/node",
			"replicator": "/usr/local/bin/replicator",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version":     "go version go1.24.3 darwin/arm64",
				"node --version": "v22.15.0",
			},
			nil,
		),
		EvalSymlinks: stubEvalSymlinks(map[string]string{
			"/opt/homebrew/bin/gaze": "/opt/homebrew/Cellar/gaze/0.10.0/bin/gaze",
		}),
		Getenv:   stubGetenv(map[string]string{}),
		ReadFile: stubReadFile(nil),
	}

	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerGoenv, Path: "/opt/homebrew/bin/goenv", Manages: []string{"go"}},
			{Kind: ManagerNvm, Path: "/home/user/.nvm", Manages: []string{"node"}},
			{Kind: ManagerHomebrew, Path: "/opt/homebrew/bin/brew", Manages: []string{"packages"}},
		},
	}

	group := checkCoreTools(opts, env)

	if group.Name != "Core Tools" {
		t.Errorf("group name = %q, want Core Tools", group.Name)
	}

	// Build result map for easy lookup.
	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	// go: found via goenv, version 1.24.3
	if r, ok := results["go"]; ok {
		if r.Severity != Pass {
			t.Errorf("go severity = %v, want Pass", r.Severity)
		}
		if !strings.Contains(r.Message, "1.24.3") {
			t.Errorf("go message = %q, want version 1.24.3", r.Message)
		}
		if !strings.Contains(r.Message, "goenv") {
			t.Errorf("go message = %q, want 'via goenv'", r.Message)
		}
	} else {
		t.Error("go check not found")
	}

	// opencode: not found -> Fail
	if r, ok := results["opencode"]; ok {
		if r.Severity != Fail {
			t.Errorf("opencode severity = %v, want Fail", r.Severity)
		}
		if r.InstallHint == "" {
			t.Error("opencode should have install hint")
		}
	} else {
		t.Error("opencode check not found")
	}

	// gaze: found via Homebrew
	if r, ok := results["gaze"]; ok {
		if r.Severity != Pass {
			t.Errorf("gaze severity = %v, want Pass", r.Severity)
		}
	} else {
		t.Error("gaze check not found")
	}

	// dewey is checked in the dedicated "Dewey Knowledge Layer" group,
	// not in Core Tools. See TestCheckDewey_* tests.

	// node: found via nvm, version 22.15.0
	if r, ok := results["node"]; ok {
		if r.Severity != Pass {
			t.Errorf("node severity = %v, want Pass", r.Severity)
		}
		if !strings.Contains(r.Message, "22.15.0") {
			t.Errorf("node message = %q, want version 22.15.0", r.Message)
		}
		if !strings.Contains(r.Message, "nvm") {
			t.Errorf("node message = %q, want 'via nvm'", r.Message)
		}
	} else {
		t.Error("node check not found")
	}

	// gh: not found -> Pass (optional, informational)
	if r, ok := results["gh"]; ok {
		if r.Severity != Pass {
			t.Errorf("gh severity = %v, want Pass (optional)", r.Severity)
		}
		if r.InstallHint == "" {
			t.Error("gh should have install hint even though optional")
		}
	} else {
		t.Error("gh check not found")
	}

	// replicator: found
	if r, ok := results["replicator"]; ok {
		if r.Severity != Pass {
			t.Errorf("replicator severity = %v, want Pass", r.Severity)
		}
	} else {
		t.Error("replicator check not found")
	}
}

func TestCheckCoreTools_UnparseableGoVersion(t *testing.T) {
	opts := &Options{
		TargetDir: t.TempDir(),
		LookPath: stubLookPath(map[string]string{
			"go": "/usr/local/go/bin/go",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version": "go version devel go1.25-abcdef Sat Mar 1 00:00:00 2026 +0000 darwin/arm64",
			},
			nil,
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     stubReadFile(nil),
	}

	env := DetectedEnvironment{Managers: []ManagerInfo{}}
	group := checkCoreTools(opts, env)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	// The devel version "1.25-abcdef" should still parse the major.minor
	// but the patch part is non-numeric. parseGoVersion should extract
	// "1.25-abcdef" which starts with a digit. checkGoVersion should
	// parse 1.25 which is >= 1.24, so it should pass.
	// But if parsing fails completely, it should warn.
	r := results["go"]
	if r.Severity == Fail {
		t.Errorf("go with devel version should not fail, got severity=%v message=%q", r.Severity, r.Message)
	}
}

func TestCheckScaffoldedFiles(t *testing.T) {
	dir := t.TempDir()

	// Create scaffolded directories with files.
	createFile(t, dir, ".opencode/agents/agent1.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/agents/agent2.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/commands/cmd1.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go pack")
	createFile(t, dir, ".specify/config.yaml", "# config")
	createFile(t, dir, "AGENTS.md", "# Agents")
	createFile(t, dir, ".opencode/dcp.jsonc", `{"compress":{"protectTags":true}}`)

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkScaffoldedFiles(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	if r := results[".opencode/agents/"]; r.Severity != Pass {
		t.Errorf("agents severity = %v, want Pass", r.Severity)
	}
	if r := results[".opencode/commands/"]; r.Severity != Pass {
		t.Errorf("commands severity = %v, want Pass", r.Severity)
	}
	if r := results[".specify/"]; r.Severity != Pass {
		t.Errorf("specify severity = %v, want Pass", r.Severity)
	}
	if r := results[".opencode/dcp.jsonc"]; r.Severity != Pass {
		t.Errorf("dcp.jsonc severity = %v, want Pass", r.Severity)
	}
	// AGENTS.md check moved to checkAgentContext; verify it is
	// NOT in this group.
	if _, ok := results["AGENTS.md"]; ok {
		t.Error("AGENTS.md should not be checked in Scaffolded Files (moved to Agent Context)")
	}
}

func TestCheckScaffoldedFiles_Missing(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkScaffoldedFiles(opts)

	for _, r := range group.Results {
		// The stale-model-pin advisory reports Pass in an empty
		// directory by design (SC-FR-018): no deployed agent files
		// means no stale pins. A clean advisory carries no
		// InstallHint (Pass plus a hint renders as the
		// optional-absent indicator), so it is exempt from both
		// empty-dir expectations below.
		if r.Name == staleAgentModelPinsName {
			if r.Severity != Pass {
				t.Errorf("%s severity = %v, want Pass in empty dir", r.Name, r.Severity)
			}
			continue
		}
		// The website-rule advisory also reports Pass in an empty
		// directory by design (DR-FR-001): with no constitution to
		// scan it answers "constitution not found". Like the
		// stale-pin advisory it carries no InstallHint, so it is
		// exempt from both empty-dir expectations below.
		if r.Name == staleWebsiteRuleName {
			if r.Severity != Pass {
				t.Errorf("%s severity = %v, want Pass in empty dir", r.Name, r.Severity)
			}
			continue
		}
		// The visibility advisory also reports Pass in an empty
		// directory by design (SC-FR-019): this test injects no
		// ExecCmd, so the advisory's nil guard answers "not checked"
		// before the absence branch can fail it. Like the stale-pin
		// advisory it carries no InstallHint, so it is exempt from
		// both empty-dir expectations below.
		if r.Name == opencodeGitignoreCheckName {
			if r.Severity != Pass {
				t.Errorf("%s severity = %v, want Pass in empty dir without ExecCmd", r.Name, r.Severity)
			}
			continue
		}
		if r.Severity == Pass {
			t.Errorf("%s should not pass in empty dir", r.Name)
		}
		if r.InstallHint == "" {
			t.Errorf("%s should have install hint", r.Name)
		}
	}
}

func TestCheckScaffoldedFiles_LegacyCommandDir(t *testing.T) {
	dir := t.TempDir()

	// Create BOTH legacy .opencode/command/ AND new .opencode/commands/.
	createFile(t, dir, ".opencode/commands/cmd1.md", "# Command")
	createFile(t, dir, ".opencode/command/old-cmd.md", "# Legacy Command")
	createFile(t, dir, ".opencode/agents/agent1.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go pack")
	createFile(t, dir, ".specify/config.yaml", "# config")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkScaffoldedFiles(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	// New commands/ directory should pass.
	if r := results[".opencode/commands/"]; r.Severity != Pass {
		t.Errorf("commands severity = %v, want Pass", r.Severity)
	}

	// Legacy command/ directory should produce a warning.
	r, ok := results[".opencode/command/"]
	if !ok {
		t.Fatal("legacy .opencode/command/ warning not found in results")
	}
	if r.Severity != Warn {
		t.Errorf("legacy command severity = %v, want Warn", r.Severity)
	}
	if !strings.Contains(r.Message, "legacy") {
		t.Errorf("legacy command message = %q, want 'legacy' substring", r.Message)
	}
	if !strings.Contains(r.InstallHint, "uf init") {
		t.Errorf("legacy command install hint = %q, want 'uf init'", r.InstallHint)
	}
}

// --- stale model pin advisory tests (SC-FR-018) ---
//
// These tests pin the doctor surface of the advisory wired into
// checkScaffoldedFiles: severity, name, message rendering,
// InstallHint, group membership, and exit-code neutrality. The
// advisory covers only user-owned agent files: shipped Divisor
// personas are tool-owned (SC-FR-020) and excluded by the shared
// core — pinned here by
// TestCheckStaleAgentModelPins_ExcludesShippedPersonas. The
// detection helper (scaffold.FindStaleAgentModelPins) and the shared
// sanitizer (scaffold.SanitizePinnedModel) are pinned by the scaffold
// suite in internal/scaffold/agent_model_pins_test.go and are
// deliberately not duplicated here.

// sanitizedModelMaxRunes mirrors the rune cap of the shared sanitizer
// the advisory renders pinned values through
// (scaffold.SanitizePinnedModel): 200 runes including the truncation
// ellipsis, per SC-FR-017/SC-FR-018. Deliberately a local literal
// rather than a cross-package import: the spec states the bound, and
// this suite pins it independently of the scaffold tests that pin the
// sanitizer itself.
const sanitizedModelMaxRunes = 200

// TestCheckStaleAgentModelPins_StalePinWarns pins the primary
// SC-FR-018 scenario: a deployed agent file whose frontmatter pins
// model while the embedded template for the same basename sets none
// surfaces a Warn result in the "Scaffolded Files" group naming the
// file and the pinned model, with an InstallHint explaining the
// manual remedy.
func TestCheckStaleAgentModelPins_StalePinWarns(t *testing.T) {
	dir := t.TempDir()
	// cobalt-crush-dev.md is an embedded template basename whose
	// template sets no model:, so this pin is stale by definition.
	content := "---\n" +
		"description: \"Adaptive implementation engine.\"\n" +
		"mode: subagent\n" +
		"model: google-vertex-anthropic/claude-opus-4-6@default\n" +
		"---\n\n# Role\n"
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md", content)

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	// Through the group builder rather than the check directly: group
	// membership in "Scaffolded Files" is part of the SC-FR-018
	// contract.
	group := checkScaffoldedFiles(opts)
	if group.Name != "Scaffolded Files" {
		t.Fatalf("group name = %q, want %q", group.Name, "Scaffolded Files")
	}

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}
	r, ok := results[staleAgentModelPinsName]
	if !ok {
		t.Fatalf("stale-pin advisory missing from %q group results", group.Name)
	}

	if r.Severity != Warn {
		t.Errorf("stale-pin advisory severity = %v, want Warn", r.Severity)
	}
	if !strings.Contains(r.Message, "cobalt-crush-dev.md: google-vertex-anthropic/claude-opus-4-6@default") {
		t.Errorf("stale-pin advisory message = %q, want it to name the agent file and pinned model", r.Message)
	}
	if !strings.Contains(r.InstallHint, "by hand") {
		t.Errorf("stale-pin advisory InstallHint = %q, want it to carry the manual remedy wording (\"by hand\")", r.InstallHint)
	}
}

// TestCheckStaleAgentModelPins_NoStalePinsPasses pins the clean-repo
// half of the SC-FR-018 advisory: a repo whose deployed agent file
// sets no model key reports Pass. A clean advisory must carry no
// InstallHint — Pass plus a hint renders as the optional-absent
// indicator (see formatIndicator), which would misrepresent a passing
// check as an absent optional tool.
func TestCheckStaleAgentModelPins_NoStalePinsPasses(t *testing.T) {
	dir := t.TempDir()
	// model-matrix-classifier.md is a user-owned embedded template
	// basename (SC-FR-020); with no model key in frontmatter there is
	// no pin to compare — the persona exclusion is not what passes.
	createFile(t, dir, ".opencode/agents/model-matrix-classifier.md",
		"---\ndescription: \"Model matrix classifier.\"\nmode: subagent\n---\n\n# Role\n")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	r := checkStaleAgentModelPins(opts)
	if r.Name != staleAgentModelPinsName {
		t.Errorf("advisory name = %q, want %q", r.Name, staleAgentModelPinsName)
	}
	if r.Severity != Pass {
		t.Errorf("advisory severity = %v, want Pass with no stale pins", r.Severity)
	}
	if r.Message != "no stale pins" {
		t.Errorf("advisory message = %q, want %q", r.Message, "no stale pins")
	}
	if r.InstallHint != "" {
		t.Errorf("clean advisory must not carry an InstallHint, got %q", r.InstallHint)
	}
}

// TestCheckStaleAgentModelPins_NonStalePinPasses pins the SC-FR-018
// distinction between "no pins" and "pins that are not stale": a repo
// that does contain a model pin the shared comparison does not
// consider stale still reports Pass. The constructible variant is a
// user-created custom agent — its basename matches no embedded
// template, so the shared helper skips it (staleness is defined only
// relative to a known template).
//
// The other non-stale variant — a pin whose template still sets
// model — still cannot be constructed at the doctor level: the
// advisory's template side always compares against the embedded
// template set, and no embedded agent template pins model: today
// (pinned by the scaffold suite's
// TestTemplateAgentModelPin_NoEmbeddedTemplatePinsModel). The
// scaffold suite covers that branch end-to-end through the
// injectable comparison core
// (TestFindStaleAgentModelPinsFS_TemplateStillPins); at the doctor
// level both variants flow into the same empty-collection Pass this
// test renders.
func TestCheckStaleAgentModelPins_NonStalePinPasses(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".opencode/agents/my-custom-agent.md",
		"---\ndescription: \"User-created agent.\"\nmodel: provider/model-id@default\n---\n\n# Role\n")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	r := checkStaleAgentModelPins(opts)
	if r.Severity != Pass {
		t.Errorf("advisory severity = %v, want Pass for a pin the comparison does not consider stale", r.Severity)
	}
	if r.Message != "no stale pins" {
		t.Errorf("advisory message = %q, want %q", r.Message, "no stale pins")
	}
}

// TestCheckStaleAgentModelPins_ExcludesShippedPersonas pins the
// SC-FR-018 narrowing: shipped Divisor personas are tool-owned
// (SC-FR-020) and excluded by the shared comparison core, so a
// persona pin that the prior scope would have flagged produces no
// warning — Pass on its own, and never named alongside a real
// user-owned pin. uf doctor never runs the scaffold walk, so the
// persona's stale pin is still on disk at check time; excluding it is
// the advisory's own contract, not a side effect of a refresh.
func TestCheckStaleAgentModelPins_ExcludesShippedPersonas(t *testing.T) {
	t.Run("persona-only repo reports Pass", func(t *testing.T) {
		dir := t.TempDir()
		// Stale by the pre-narrowing definition: known embedded
		// template basename, deployed model: pin, template that
		// sets none.
		createFile(t, dir, ".opencode/agents/divisor-curator.md",
			"---\nmodel: google-vertex-anthropic/claude-opus-4-6@default\n---\n\n# Role\n")

		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
		}
		r := checkStaleAgentModelPins(opts)
		if r.Severity != Pass {
			t.Errorf("advisory severity = %v, want Pass with the shipped persona excluded", r.Severity)
		}
		if r.Message != "no stale pins" {
			t.Errorf("advisory message = %q, want %q", r.Message, "no stale pins")
		}
	})

	t.Run("persona is not named alongside a user-owned pin", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/agents/divisor-curator.md",
			"---\nmodel: google-vertex-anthropic/claude-opus-4-6@default\n---\n\n# Role\n")
		// Control: the identical staleness in a user-owned agent
		// still warns, so the persona's absence from the message is
		// the exclusion, not a wiring bug that skipped everything.
		createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
			"---\nmodel: provider/user-owned-model@default\n---\n\n# Role\n")

		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
		}
		r := checkStaleAgentModelPins(opts)
		if r.Severity != Warn {
			t.Errorf("advisory severity = %v, want Warn for the user-owned pin", r.Severity)
		}
		if !strings.Contains(r.Message, "cobalt-crush-dev.md: provider/user-owned-model@default") {
			t.Errorf("advisory message = %q, want it to name the user-owned file and pinned model", r.Message)
		}
		if strings.Contains(r.Message, "divisor-curator.md") {
			t.Errorf("advisory message = %q, must not name the excluded shipped persona", r.Message)
		}
	})
}

// opencodeGitignoreCheckName is the CheckResult name the .opencode/.gitignore
// visibility advisory reports under (SC-FR-019, design D5) — the test-side
// reference for the name checks.go writes in every branch.
const opencodeGitignoreCheckName = ".opencode/.gitignore"

// opencodeGitignoreCanonicalFixture is the canonical five-line
// .opencode/.gitignore content SC-FR-015 deploys. The visibility advisory
// never reads the content (it stats existence and probes git), but the
// Run-level fixtures below deploy the real file so their rosters mirror a
// healthy scaffold.
const opencodeGitignoreCanonicalFixture = "node_modules\n" +
	"bun.lock\n" +
	"package-lock.json\n" +
	".vitest/\n" +
	"coverage/\n"

// opencodeGitignoreProbeCmd builds the exact stub key the visibility probe
// issues for a target dir, so fixtures stubbing the probe assemble the same
// command string the check produces.
func opencodeGitignoreProbeCmd(dir string) string {
	return "env LC_ALL=C git -C " + dir + " check-ignore -q -- .opencode/.gitignore"
}

// genuineExitOneError mints a genuine *exec.ExitError carrying exit status 1
// by running a one-shot shell. checkOpencodeGitignoreVisibility reads the
// exit status off *exec.ExitError via errors.As — os/exec exposes it through
// no other channel across the ExecCmd seam — so a fabricated error such as
// fmt.Errorf("exit status 1") never reaches the visible-to-git branch; the
// healthy-path fixtures need the real thing.
func genuineExitOneError(t *testing.T) error {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skipf("sh not available: %v", err)
	}
	err := exec.Command("sh", "-c", "exit 1").Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("minting exit status 1: got %v (%T), want *exec.ExitError", err, err)
	}
	if exitErr.ExitCode() != 1 {
		t.Fatalf("minted exit code = %d, want 1", exitErr.ExitCode())
	}
	return err
}

// TestCheckOpencodeGitignoreVisibility pins every SC-FR-019 outcome of the
// visibility advisory with a stubbed ExecCmd (the checkTrackedPluginLock
// test pattern): an ignored file warns naming git and the uf init
// remediation (the SC-FR-015 merge-path repair); a visible file passes; an
// absent file fails with the group's missing-artifact hint; outside a git
// repository the check skips as Pass through the shared not-a-repository
// signature; any other git failure warns carrying the underlying error and
// the command output; a nil ExecCmd passes "not checked"; the probe runs
// under LC_ALL=C so the signature stays locale-stable; and the advisory is
// registered in the Scaffolded Files group rather than standing alone.
func TestCheckOpencodeGitignoreVisibility(t *testing.T) {
	t.Run("warns when git ignores the file", func(t *testing.T) {
		dir := t.TempDir()
		// The opencode-written self-ignore line is the issue #1465
		// reproduction: the file exists and git's ignore machinery
		// matches it, so check-ignore exits 0 and the advisory warns —
		// not fails; the next uf init repairs it through the
		// SC-FR-015 merge path.
		createFile(t, dir, ".opencode/.gitignore", ".gitignore\n")
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			ExecCmd: stubExecCmd(
				map[string]string{
					opencodeGitignoreProbeCmd(dir): "",
				},
				nil,
			),
		}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Name != opencodeGitignoreCheckName {
			t.Errorf("result name = %q, want %q", result.Name, opencodeGitignoreCheckName)
		}
		if result.Severity != Warn {
			t.Errorf("severity = %v, want Warn (ignored file)", result.Severity)
		}
		if !strings.Contains(result.Message, "ignored by git") {
			t.Errorf("message %q should name git as the cause", result.Message)
		}
		if !strings.Contains(result.InstallHint, "uf init") {
			t.Errorf("install hint %q should name the uf init re-run", result.InstallHint)
		}
	})

	t.Run("passes when the file is visible to git", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			// check-ignore exits 1 when no ignore rule matches — the
			// healthy state. The status is read off *exec.ExitError
			// via errors.As, so the stub carries a genuine exit-1
			// error rather than a fabricated "exit status 1" string.
			ExecCmd: stubExecCmd(
				nil,
				map[string]error{
					opencodeGitignoreProbeCmd(dir): genuineExitOneError(t),
				},
			),
		}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Severity != Pass {
			t.Errorf("severity = %v, want Pass (visible)", result.Severity)
		}
		if result.Message != "visible to git" {
			t.Errorf("message = %q, want %q", result.Message, "visible to git")
		}
	})

	t.Run("fails with the init hint when the file is absent", func(t *testing.T) {
		dir := t.TempDir()
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			// Non-nil so the nil guard does not answer before the
			// absence branch; the probe never fires because absence
			// is judged first (check-ignore reports ignore rules,
			// not file existence, so a missing file must never
			// surface as the healthy state).
			ExecCmd: stubExecCmd(nil, nil),
		}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Severity != Fail {
			t.Errorf("severity = %v, want Fail (missing scaffold artifact)", result.Severity)
		}
		if result.Message != "not found" {
			t.Errorf("message = %q, want %q", result.Message, "not found")
		}
		if result.InstallHint != "Run: uf init" {
			t.Errorf("install hint = %q, want %q (the group's .specify/ precedent)",
				result.InstallHint, "Run: uf init")
		}
	})

	t.Run("passes outside a git repository", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
		// git exits 128 with a fatal message outside a repository.
		// ExecCmd returns the combined output, so the check can
		// recognize the shared signature and pass instead of warning.
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			ExecCmd: stubExecCmd(
				map[string]string{
					opencodeGitignoreProbeCmd(dir): "fatal: not a git repository (or any of the parent directories): .git\n",
				},
				map[string]error{
					opencodeGitignoreProbeCmd(dir): fmt.Errorf("exit status 128"),
				},
			),
		}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Severity != Pass {
			t.Errorf("severity = %v, want Pass (outside a repository)", result.Severity)
		}
		// The message names the benign skip, distinguishing it from
		// the "visible to git" pass and from the Warn branch that
		// real git failures take.
		if !strings.Contains(result.Message, "not a git repository") {
			t.Errorf("message %q should name the outside-repository skip", result.Message)
		}
	})

	t.Run("warns when git itself fails", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
		// A git failure without the not-a-repository signature (for
		// example a corrupted checkout) must surface as a warning
		// rather than silently pass, and carry the underlying error
		// and the command output so the cause is observable.
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			ExecCmd: stubExecCmd(
				map[string]string{
					opencodeGitignoreProbeCmd(dir): "fatal: dubious ownership in repository at '" + dir + "'\n",
				},
				map[string]error{
					opencodeGitignoreProbeCmd(dir): fmt.Errorf("exit status 128"),
				},
			),
		}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Severity != Warn {
			t.Errorf("severity = %v, want Warn (git failure)", result.Severity)
		}
		if !strings.Contains(result.Message, "git check-ignore failed") {
			t.Errorf("message %q should name the git failure", result.Message)
		}
		if !strings.Contains(result.Message, "exit status 128") {
			t.Errorf("message %q should carry the underlying error", result.Message)
		}
		if !strings.Contains(result.Message, "dubious ownership") {
			t.Errorf("message %q should surface the git output", result.Message)
		}
	})

	t.Run("warns when the path embeds the signature mid-line", func(t *testing.T) {
		// A TargetDir containing the phrase shows up inside another
		// git error. The signature must start a line, so this is a
		// real git failure, not the outside-repository skip.
		dir := filepath.Join(t.TempDir(), "fatal: not a git repository")
		createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			ExecCmd: stubExecCmd(
				map[string]string{
					opencodeGitignoreProbeCmd(dir): "fatal: cannot change to '" + dir + "': No such file or directory\n",
				},
				map[string]error{
					opencodeGitignoreProbeCmd(dir): fmt.Errorf("exit status 128"),
				},
			),
		}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Severity != Warn {
			t.Errorf("severity = %v, want Warn (spoofed signature is a git failure)", result.Severity)
		}
		if !strings.Contains(result.Message, "git check-ignore failed") {
			t.Errorf("message %q should name the git failure", result.Message)
		}
	})

	t.Run("probes under the C locale", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
		var got []string
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			ExecCmd: func(name string, args ...string) ([]byte, error) {
				got = append([]string{name}, args...)
				// Exit 1 — check-ignore's visible answer — so the
				// probe routes to the Pass branch and proves the
				// pointed-at command really ran.
				return nil, genuineExitOneError(t)
			},
		}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Severity != Pass {
			t.Errorf("severity = %v, want Pass (visible probe answer)", result.Severity)
		}
		want := []string{"env", "LC_ALL=C", "git", "-C", dir,
			"check-ignore", "-q", "--", ".opencode/.gitignore"}
		if len(got) != len(want) {
			t.Fatalf("command = %q, want %q", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("command[%d] = %q, want %q (LC_ALL=C keeps the not-a-repository signature locale-stable)",
					i, got[i], want[i])
			}
		}
	})

	t.Run("passes without an ExecCmd", func(t *testing.T) {
		dir := t.TempDir()
		// The file exists, proving the nil guard answers before the
		// probe — the degradation contract SC-FR-019 inherits from
		// checkTrackedPluginLock.
		createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		result := checkOpencodeGitignoreVisibility(opts)
		if result.Severity != Pass {
			t.Errorf("severity = %v, want Pass (not checked)", result.Severity)
		}
		if result.Message != "not checked" {
			t.Errorf("message = %q, want %q", result.Message, "not checked")
		}
	})

	t.Run("registered in the Scaffolded Files group", func(t *testing.T) {
		dir := t.TempDir()
		// A minimal full roster so the group builder runs its whole
		// pipeline over a healthy scaffold.
		createFile(t, dir, ".opencode/agents/test.md", "---\ndescription: test\n---\n# Agent")
		createFile(t, dir, ".opencode/commands/test.md", "# Command")
		createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
		createFile(t, dir, ".specify/config.yaml", "# config")
		createFile(t, dir, ".opencode/dcp.jsonc", `{"compress":{"protectTags":true}}`)
		createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
		opts := &Options{
			TargetDir: dir,
			ReadFile:  os.ReadFile,
			// The probe answers visible so the advisory reports the
			// healthy Pass, not the nil-guard skip.
			ExecCmd: stubExecCmd(
				nil,
				map[string]error{
					opencodeGitignoreProbeCmd(dir): genuineExitOneError(t),
				},
			),
		}
		// Through the group builder rather than the check directly:
		// group membership in "Scaffolded Files" is part of the
		// SC-FR-019 contract (the checkStaleAgentModelPins
		// registration precedent).
		group := checkScaffoldedFiles(opts)
		results := resultMap(&group)
		r, ok := results[opencodeGitignoreCheckName]
		if !ok {
			t.Fatalf("visibility advisory missing from %q group results", group.Name)
		}
		if r.Severity != Pass {
			t.Errorf("visibility advisory severity = %v, want Pass (visible file)", r.Severity)
		}
		if r.Message != "visible to git" {
			t.Errorf("visibility advisory message = %q, want %q", r.Message, "visible to git")
		}
	})
}

// TestDoctorRun_StalePinWarningDoesNotFail pins the SC-FR-018
// never-Fail semantics end to end through Run: over a repo whose
// agent file carries a stale model pin, with every other check
// passing, the advisory renders as a Warn in the report while Run
// returns no error and a zero Failed count. Run maps summary.Failed
// to its error return (the TestExitCode "warnings only" contract), so
// a zero Failed count is the clean exit status users see — the
// stale-pin warning alone must never produce it.
func TestDoctorRun_StalePinWarningDoesNotFail(t *testing.T) {
	dir := t.TempDir()

	// Same scaffolded-file and stub setup as TestDoctorRun_AllPass,
	// with one change: the agents file is a known-template basename
	// carrying a stale model pin, so the advisory is the warning under
	// test and nothing else in the repo content can fail the run.
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
		"---\n"+
			"description: \"Adaptive implementation engine.\"\n"+
			"mode: subagent\n"+
			"model: google-vertex-anthropic/claude-opus-4-6@default\n"+
			"---\n\n# Role\n")
	createFile(t, dir, ".opencode/commands/test.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
	createFile(t, dir, ".specify/config.yaml", "# config")
	createFile(t, dir, "AGENTS.md", completeAGENTSmd())
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)
	createFile(t, dir, ".opencode/dcp.jsonc", `{"compress":{"protectTags":true}}`)
	// The roster gains the deployed .opencode/.gitignore (SC-FR-019):
	// without it the visibility advisory fails the run, and this test
	// pins a repo whose only warning is the stale pin.
	createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
	if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
		t.Fatalf("mkdir .uf/replicator: %v", err)
	}

	replicatorOut := "✓ OK\n"

	// Once .opencode/.gitignore exists the SC-FR-019 visibility probe
	// fires during Run: a genuine exit-1 error answers check-ignore's
	// "no rule matches", so the advisory passes and the stale-pin
	// warning stays the report's only Warn.
	visibilityProbeErr := genuineExitOneError(t)

	var buf bytes.Buffer
	opts := Options{
		TargetDir: dir,
		Format:    "text",
		Stdout:    &buf,
		LookPath: stubLookPath(map[string]string{
			"go":         "/usr/local/go/bin/go",
			"opencode":   "/usr/local/bin/opencode",
			"gaze":       "/usr/local/bin/gaze",
			"replicator": "/usr/local/bin/replicator",
			"podman":     "/usr/local/bin/podman",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version":                             "go version go1.24.3 darwin/arm64",
				"opencode --version":                     "opencode 1.8.3\n",
				"replicator doctor":                      replicatorOut,
				"podman --version":                       "podman version 5.3.1",
				"podman info":                            "host info",
				"podman machine list --format {{.Name}}": "podman-machine-default",
			},
			map[string]error{
				opencodeGitignoreProbeCmd(dir): visibilityProbeErr,
			},
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{
				"replicator doctor": replicatorOut,
			},
			nil,
		),
		RuntimeProbe: stubRuntimeProbeV1(),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	if err != nil {
		t.Fatalf("Run returned error from a stale-pin warning alone: %v", err)
	}
	if report.Summary.Failed != 0 {
		t.Errorf("expected 0 failures, got %d", report.Summary.Failed)
	}

	// The assertions above must hold against a warning that is
	// actually present in the report, not its absence.
	var advisory CheckResult
	found := false
	for _, g := range report.Groups {
		if g.Name != "Scaffolded Files" {
			continue
		}
		for _, r := range g.Results {
			if r.Name == staleAgentModelPinsName {
				advisory = r
				found = true
			}
		}
	}
	if !found {
		t.Fatal("stale-pin advisory missing from Scaffolded Files group in report")
	}
	if advisory.Severity != Warn {
		t.Errorf("stale-pin advisory severity = %v, want Warn", advisory.Severity)
	}
	if !strings.Contains(advisory.Message, "cobalt-crush-dev.md: google-vertex-anthropic/claude-opus-4-6@default") {
		t.Errorf("stale-pin advisory message = %q, want it to name the agent file and pinned model", advisory.Message)
	}
}

// TestCheckStaleAgentModelPins_SanitizesHostilePinnedModel pins the
// rendering bound the doctor message inherits from the shared
// sanitizer: a pinned value carrying real newlines and a terminal
// escape (smuggled through YAML double-quoted escapes so the file
// stays well-formed YAML) plus a run past the rune cap renders as one
// line — control characters collapsed to spaces, the value truncated
// to sanitizedModelMaxRunes runes with an ellipsis — so a hostile
// frontmatter value cannot break the doctor's line structure or
// inject terminal escapes.
func TestCheckStaleAgentModelPins_SanitizesHostilePinnedModel(t *testing.T) {
	dir := t.TempDir()
	content := "---\n" +
		"model: \"evil\\nmodel\\u001b[2J" + strings.Repeat("x", 220) + "\"\n" +
		"---\n\n# Role\n"
	// constitution-check.md stays user-owned (SC-FR-020), so the
	// hostile pin reaches the advisory the persona exclusion would
	// otherwise block.
	createFile(t, dir, ".opencode/agents/constitution-check.md", content)

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	r := checkStaleAgentModelPins(opts)
	if r.Severity != Warn {
		t.Fatalf("advisory severity = %v, want Warn for a hostile stale pin", r.Severity)
	}

	// Expected entry: "evil\nmodel\x1b[2J" + 220 x runes collapses to
	// "evil model [2J" + 220 x runes, then truncation keeps the first
	// sanitizedModelMaxRunes-1 content runes and appends the ellipsis.
	collapsed := "evil model [2J"
	want := "constitution-check.md: " + collapsed +
		strings.Repeat("x", sanitizedModelMaxRunes-len([]rune(collapsed))-1) + "…"
	if !strings.Contains(r.Message, want) {
		t.Errorf("advisory message = %q, want the collapsed, truncated entry %q", r.Message, want)
	}

	// Single-line guarantee for the whole rendered message.
	if strings.ContainsAny(r.Message, "\n\r\t\x1b\x7f") {
		t.Errorf("advisory message still contains control characters: %q", r.Message)
	}
}

// TestCheckStaleAgentModelPins_FailOpenThroughReadFileSeam pins the
// doctor ReadFile seam the advisory honors — the same injection
// every other content-reading check uses: a stubbed opts.ReadFile
// that fails every deployed-file read fails the scan open to Pass
// with no stale pins. The Warn-to-Pass flip between real and stubbed
// reads over the same repo is the proof the stub is actually
// consulted: a check that bypassed the seam would keep reading the
// pinned file from disk and stay Warn. Mirrors the os.ErrNotExist
// simulation pattern the tool-severity tests use.
func TestCheckStaleAgentModelPins_FailOpenThroughReadFileSeam(t *testing.T) {
	dir := t.TempDir()
	// The exact repo that warns under real reads: a known-template
	// basename whose embedded template sets no model, with a
	// deployed model pin.
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
		"---\n"+
			"description: \"Adaptive implementation engine.\"\n"+
			"mode: subagent\n"+
			"model: google-vertex-anthropic/claude-opus-4-6@default\n"+
			"---\n\n# Role\n")

	// Baseline under real reads: the advisory must see the pin and
	// Warn — otherwise the stubbed run below could pass vacuously.
	realOpts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}
	if r := checkStaleAgentModelPins(realOpts); r.Severity != Warn {
		t.Fatalf("real-read advisory severity = %v, want Warn over the stale-pinned fixture", r.Severity)
	}

	// Stubbed reads: every deployed-file read fails; the scan fails
	// open and the observable result flips to Pass.
	stubbedOpts := &Options{
		TargetDir: dir,
		ReadFile:  func(string) ([]byte, error) { return nil, os.ErrNotExist },
	}
	r := checkStaleAgentModelPins(stubbedOpts)
	if r.Severity != Pass {
		t.Errorf("stubbed-read advisory severity = %v, want Pass (fail-open through the ReadFile seam)", r.Severity)
	}
	if r.Message != "no stale pins" {
		t.Errorf("stubbed-read advisory message = %q, want %q", r.Message, "no stale pins")
	}
}

// --- stale website rule advisory tests (DR-FR-001) ---
//
// These tests pin the doctor surface of the advisory wired into
// checkScaffoldedFiles: severity (Warn, never Fail), name, message
// rendering, InstallHint, group membership, the bounded read, and
// exit-code neutrality.

// staleWebsiteRuleConstitution is the fixture constitution carrying
// the removed Cross-Repo Documentation bullet: the exact anchor the
// advisory scans for, wrapped in surrounding Development Workflow text
// so the fixture reads like a real deployed constitution.
const staleWebsiteRuleConstitution = "# Constitution\n" +
	"\n" +
	"## Development Workflow\n" +
	"\n" +
	"- **Cross-Repo Documentation**: When a change affects user-facing\n" +
	"  behavior, a GitHub issue MUST be created in the\n" +
	"  `unbound-force/website` repository.\n" +
	"- **Branching**: All changes via feature branches.\n"

// TestCheckStaleWebsiteRule_StaleRuleWarns pins the primary DR-FR-001
// scenario: a constitution still containing the anchor surfaces a Warn
// result in the "Scaffolded Files" group naming the file and
// recommending deletion of the Cross-Repo Documentation bullet, with an
// InstallHint that names the hand remedy and no command that could
// mutate the user-owned file.
func TestCheckStaleWebsiteRule_StaleRuleWarns(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".specify/memory/constitution.md", staleWebsiteRuleConstitution)

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	// Through the group builder rather than the check directly: group
	// membership in "Scaffolded Files" is part of the DR-FR-001
	// contract.
	group := checkScaffoldedFiles(opts)
	if group.Name != "Scaffolded Files" {
		t.Fatalf("group name = %q, want %q", group.Name, "Scaffolded Files")
	}

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}
	r, ok := results[staleWebsiteRuleName]
	if !ok {
		t.Fatalf("website-rule advisory missing from %q group results", group.Name)
	}

	if r.Severity != Warn {
		t.Errorf("website-rule advisory severity = %v, want Warn — the advisory must never Fail (DR-FR-001)", r.Severity)
	}
	if !strings.Contains(r.Message, ".specify/memory/constitution.md") {
		t.Errorf("website-rule advisory message = %q, want it to name the constitution file", r.Message)
	}
	if !strings.Contains(r.Message, "Cross-Repo Documentation") {
		t.Errorf("website-rule advisory message = %q, want it to name the Cross-Repo Documentation bullet", r.Message)
	}
	if !strings.Contains(r.Message, "delete the bullet if unintended") {
		t.Errorf("website-rule advisory message = %q, want it to recommend deleting the bullet if unintended", r.Message)
	}
	// The InstallHint must be a manual remedy: no command that could
	// reach the file (DR-FR-001 forbids an InstallHint that
	// auto-mutates it).
	if !strings.Contains(r.InstallHint, "by hand") {
		t.Errorf("website-rule advisory InstallHint = %q, want it to carry the manual remedy wording (\"by hand\")", r.InstallHint)
	}
	if strings.Contains(r.InstallHint, "--force") || strings.Contains(r.InstallHint, "uf config") {
		t.Errorf("website-rule advisory InstallHint = %q, want no command that mutates the user-owned constitution", r.InstallHint)
	}
}

// TestCheckStaleWebsiteRule_CleanConstitutionPasses pins the clean-repo
// half of the advisory: a constitution without the anchor reports Pass.
// A clean advisory must carry no InstallHint — Pass plus a hint renders
// as the optional-absent indicator (see formatIndicator), which would
// misrepresent a passing check as an absent optional tool.
func TestCheckStaleWebsiteRule_CleanConstitutionPasses(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".specify/memory/constitution.md",
		"# Constitution\n\n## Development Workflow\n\n- **Branching**: All changes via feature branches.\n")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	r := checkStaleWebsiteRule(opts)
	if r.Name != staleWebsiteRuleName {
		t.Errorf("advisory name = %q, want %q", r.Name, staleWebsiteRuleName)
	}
	if r.Severity != Pass {
		t.Errorf("advisory severity = %v, want Pass with the rule absent", r.Severity)
	}
	if r.Message != "rule absent" {
		t.Errorf("advisory message = %q, want %q", r.Message, "rule absent")
	}
	if r.InstallHint != "" {
		t.Errorf("clean advisory must not carry an InstallHint, got %q", r.InstallHint)
	}
}

// TestCheckStaleWebsiteRule_MissingConstitutionPasses pins the
// DR-FR-001 missing-file scenario: a repo with no constitution (or no
// .specify/ at all) reports Pass without error — the advisory is a
// content scan, not an existence gate (the group Fails a missing
// .specify/ separately).
func TestCheckStaleWebsiteRule_MissingConstitutionPasses(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	r := checkStaleWebsiteRule(opts)
	if r.Severity != Pass {
		t.Errorf("advisory severity = %v, want Pass with the constitution missing", r.Severity)
	}
	if r.Message != "constitution not found" {
		t.Errorf("advisory message = %q, want %q", r.Message, "constitution not found")
	}
	if r.InstallHint != "" {
		t.Errorf("missing-file advisory must not carry an InstallHint, got %q", r.InstallHint)
	}
}

// TestCheckStaleWebsiteRule_CaseInsensitiveMatch pins design D4: the
// anchor matches case-insensitively, so a constitution whose reference
// was edited to a different case still warns.
func TestCheckStaleWebsiteRule_CaseInsensitiveMatch(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".specify/memory/constitution.md",
		"# Constitution\n\nFile docs in the UNBOUND-FORCE/WEBSITE repository.\n")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	r := checkStaleWebsiteRule(opts)
	if r.Severity != Warn {
		t.Errorf("advisory severity = %v, want Warn for a case-variant anchor", r.Severity)
	}
}

// TestCheckStaleWebsiteRule_BoundedReadSkipsOversizedFile pins the
// read bound (escalated spec-review advisory, covered by recorded
// human decision): a constitution past constitutionScanByteCap is
// skipped before any read — the anchor sits at byte 0 and still does
// not warn, proving the stat gate fired. The failing stubbed ReadFile
// proves the file was never handed to the seam: a check that skipped
// the stat gate would read (or fail) and report a different message.
func TestCheckStaleWebsiteRule_BoundedReadSkipsOversizedFile(t *testing.T) {
	dir := t.TempDir()
	content := "unbound-force/website" + strings.Repeat("x", constitutionScanByteCap)
	createFile(t, dir, ".specify/memory/constitution.md", content)

	stubbedOpts := &Options{
		TargetDir: dir,
		ReadFile:  func(string) ([]byte, error) { return nil, os.ErrNotExist },
	}
	r := checkStaleWebsiteRule(stubbedOpts)
	if r.Severity != Pass {
		t.Errorf("advisory severity = %v, want Pass past the scan cap", r.Severity)
	}
	if r.Message != "not scanned (file too large)" {
		t.Errorf("advisory message = %q, want %q", r.Message, "not scanned (file too large)")
	}
}

// TestCheckStaleWebsiteRule_PostReadBoundSkipsGrownFile pins the
// post-read size bound (escalated spec-review advisory, covered by
// recorded human decision): a file that stats under the cap but
// whose read returns over it — the file grew between stat and
// read — is skipped without scanning. The stat gate passes on the
// small real file, and the stubbed ReadFile hands back an
// over-cap payload with the anchor at byte 0, so a check that
// dropped this TOCTOU defense would scan the content and Warn
// instead of Pass.
func TestCheckStaleWebsiteRule_PostReadBoundSkipsGrownFile(t *testing.T) {
	dir := t.TempDir()
	// A small real file: stat sees a regular file under the cap,
	// so the stat gate passes and the read goes through the seam.
	createFile(t, dir, ".specify/memory/constitution.md", staleWebsiteRuleConstitution)

	stubbedOpts := &Options{
		TargetDir: dir,
		// Models a file that grew between stat and read: stat saw
		// the small file above, the read returns over the cap.
		ReadFile: func(string) ([]byte, error) {
			return []byte("unbound-force/website" + strings.Repeat("x", constitutionScanByteCap)), nil
		},
	}
	r := checkStaleWebsiteRule(stubbedOpts)
	if r.Severity != Pass {
		t.Errorf("advisory severity = %v, want Pass past the post-read cap", r.Severity)
	}
	if r.Message != "not scanned (file too large)" {
		t.Errorf("advisory message = %q, want %q", r.Message, "not scanned (file too large)")
	}
}

// TestCheckStaleWebsiteRule_DirectoryInPlaceOfFilePasses pins the
// is-a-directory branch of the bound (escalated spec-review advisory):
// a directory sitting where the constitution should be is skipped
// without a read attempt — os.ReadFile on a directory errors, and the
// advisory must neither panic nor Fail.
func TestCheckStaleWebsiteRule_DirectoryInPlaceOfFilePasses(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".specify", "memory", "constitution.md"), 0755); err != nil {
		t.Fatalf("mkdir constitution.md directory: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	r := checkStaleWebsiteRule(opts)
	if r.Severity != Pass {
		t.Errorf("advisory severity = %v, want Pass for a directory in place of the file", r.Severity)
	}
	if r.Message != "not scanned (not a regular file)" {
		t.Errorf("advisory message = %q, want %q", r.Message, "not scanned (not a regular file)")
	}
}

// TestCheckStaleWebsiteRule_FailOpenThroughReadFileSeam pins the
// doctor ReadFile seam the advisory honors — the same injection every
// other content-reading check uses: a stubbed opts.ReadFile that fails
// every read — permission-denied among the real errors it models —
// fails the scan open to Pass. The Warn-to-Pass flip between real and
// stubbed reads over the same repo is the proof the stub is actually
// consulted: a check that bypassed the seam would keep reading the
// stale constitution from disk and stay Warn. Mirrors the stale-pin
// seam test.
func TestCheckStaleWebsiteRule_FailOpenThroughReadFileSeam(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".specify/memory/constitution.md", staleWebsiteRuleConstitution)

	// Baseline under real reads: the advisory must see the anchor and
	// Warn — otherwise the stubbed run below could pass vacuously.
	realOpts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}
	if r := checkStaleWebsiteRule(realOpts); r.Severity != Warn {
		t.Fatalf("real-read advisory severity = %v, want Warn over the stale fixture", r.Severity)
	}

	// Stubbed reads: every read fails; the scan fails open and the
	// observable result flips to Pass.
	stubbedOpts := &Options{
		TargetDir: dir,
		ReadFile:  func(string) ([]byte, error) { return nil, os.ErrPermission },
	}
	r := checkStaleWebsiteRule(stubbedOpts)
	if r.Severity != Pass {
		t.Errorf("stubbed-read advisory severity = %v, want Pass (fail-open through the ReadFile seam)", r.Severity)
	}
	if r.Message != "not scanned (unreadable)" {
		t.Errorf("advisory message = %q, want %q", r.Message, "not scanned (unreadable)")
	}
}

// TestCheckStaleWebsiteRule_NilReadFileFallsBackToRealReads pins
// the documented nil fallback in checkStaleWebsiteRule: direct
// check calls with a zero-value Options still read the real
// filesystem (defaults() fills opts.ReadFile for production
// callers). Every other website-rule test sets ReadFile
// explicitly, so without this pin removing the fallback would
// pass the suite while panicking for zero-value callers.
func TestCheckStaleWebsiteRule_NilReadFileFallsBackToRealReads(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".specify/memory/constitution.md", staleWebsiteRuleConstitution)

	// Zero-value Options beyond TargetDir: ReadFile is nil, so the
	// check must fall back to os.ReadFile and read the stale
	// fixture from disk.
	r := checkStaleWebsiteRule(&Options{TargetDir: dir})
	if r.Severity != Warn {
		t.Errorf("advisory severity = %v, want Warn through the nil-ReadFile fallback", r.Severity)
	}
}

// TestCheckStaleWebsiteRule_BinaryContentIsByteSafe pins the
// never-panic property of the scan (escalated spec-review advisory):
// invalid UTF-8, NUL bytes, and terminal escapes flow through the
// case-insensitive byte-substring match without interpretation — a
// binary file without the anchor reports Pass, and the same bytes with
// the anchor spliced in still Warn. Go strings are arbitrary bytes, so
// the string-typed createFile helper preserves the content exactly.
func TestCheckStaleWebsiteRule_BinaryContentIsByteSafe(t *testing.T) {
	dir := t.TempDir()
	binary := "\x00\xff\xfe\x00\x1b[2J\x80\x00"

	createFile(t, dir, ".specify/memory/constitution.md", binary)
	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}
	if r := checkStaleWebsiteRule(opts); r.Severity != Pass {
		t.Errorf("clean-binary advisory severity = %v, want Pass", r.Severity)
	}

	createFile(t, dir, ".specify/memory/constitution.md", binary+"UNBOUND-force/website")
	r := checkStaleWebsiteRule(opts)
	if r.Severity != Warn {
		t.Errorf("binary-with-anchor advisory severity = %v, want Warn", r.Severity)
	}
}

// TestCheckStaleWebsiteRule_AdvisoryCopyCarriesNoClarificationMarker
// pins task 2.3: the advisory copy MUST NOT contain a bracketed phrase
// beginning with the two-word needs-clarification phrase in any of its
// three grammar forms. The needle is assembled by concatenation so this
// test file never carries a well-formed marker itself. Only the Warn
// branch carries advisory prose; every Pass-branch message is pinned
// verbatim (no brackets) by the branch tests above, so their
// exact-value assertions double as marker absence.
func TestCheckStaleWebsiteRule_AdvisoryCopyCarriesNoClarificationMarker(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".specify/memory/constitution.md", staleWebsiteRuleConstitution)

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}
	r := checkStaleWebsiteRule(opts)
	if r.Severity != Warn {
		t.Fatalf("advisory severity = %v, want Warn over the stale fixture", r.Severity)
	}

	markerNeedle := "[" + "needs clarification"
	for _, field := range []string{r.Message, r.InstallHint} {
		if strings.Contains(strings.ToLower(field), markerNeedle) {
			t.Errorf("advisory copy carries a clarification marker: %q", field)
		}
	}
}

// TestDoctorRun_StaleWebsiteRuleWarningDoesNotFail pins the
// exit-code-neutrality scenario of DR-FR-001: a repo whose only warning
// is the stale website rule completes Run with a nil error and zero
// failures, so CI pipelines treating doctor Fail as a gate stay green.
func TestDoctorRun_StaleWebsiteRuleWarningDoesNotFail(t *testing.T) {
	dir := t.TempDir()

	// Same scaffolded-file and stub setup as
	// TestDoctorRun_StalePinWarningDoesNotFail, with one change: the
	// constitution carries the stale rule, so the website-rule advisory
	// is the warning under test and nothing else in the repo content
	// can fail the run. The agent file sets no model pin, so the
	// stale-pin advisory stays Pass.
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
		"---\n"+
			"description: \"Adaptive implementation engine.\"\n"+
			"mode: subagent\n"+
			"---\n\n# Role\n")
	createFile(t, dir, ".opencode/commands/test.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
	createFile(t, dir, ".specify/config.yaml", "# config")
	createFile(t, dir, ".specify/memory/constitution.md", staleWebsiteRuleConstitution)
	createFile(t, dir, "AGENTS.md", completeAGENTSmd())
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)
	createFile(t, dir, ".opencode/dcp.jsonc", `{"compress":{"protectTags":true}}`)
	// The roster keeps the deployed .opencode/.gitignore (SC-FR-019):
	// without it the visibility advisory fails the run, and this test
	// pins a repo whose only warning is the stale website rule.
	createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
	if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
		t.Fatalf("mkdir .uf/replicator: %v", err)
	}

	replicatorOut := "✓ OK\n"

	// Once .opencode/.gitignore exists the SC-FR-019 visibility probe
	// fires during Run: a genuine exit-1 error answers check-ignore's
	// "no rule matches", so the advisory passes and the website-rule
	// warning stays the report's only Warn.
	visibilityProbeErr := genuineExitOneError(t)

	var buf bytes.Buffer
	opts := Options{
		TargetDir: dir,
		Format:    "text",
		Stdout:    &buf,
		LookPath: stubLookPath(map[string]string{
			"go":         "/usr/local/go/bin/go",
			"opencode":   "/usr/local/bin/opencode",
			"gaze":       "/usr/local/bin/gaze",
			"replicator": "/usr/local/bin/replicator",
			"podman":     "/usr/local/bin/podman",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version":                             "go version go1.24.3 darwin/arm64",
				"opencode --version":                     "opencode 1.8.3\n",
				"replicator doctor":                      replicatorOut,
				"podman --version":                       "podman version 5.3.1",
				"podman info":                            "host info",
				"podman machine list --format {{.Name}}": "podman-machine-default",
			},
			map[string]error{
				opencodeGitignoreProbeCmd(dir): visibilityProbeErr,
			},
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{
				"replicator doctor": replicatorOut,
			},
			nil,
		),
		RuntimeProbe: stubRuntimeProbeV1(),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	if err != nil {
		t.Fatalf("Run returned error from a stale-website-rule warning alone: %v", err)
	}
	if report.Summary.Failed != 0 {
		t.Errorf("expected 0 failures, got %d", report.Summary.Failed)
	}

	// The assertions above must hold against a warning that is
	// actually present in the report, not its absence.
	var advisory CheckResult
	found := false
	for _, g := range report.Groups {
		if g.Name != "Scaffolded Files" {
			continue
		}
		for _, r := range g.Results {
			if r.Name == staleWebsiteRuleName {
				advisory = r
				found = true
			}
		}
	}
	if !found {
		t.Fatal("website-rule advisory missing from Scaffolded Files group in report")
	}
	if advisory.Severity != Warn {
		t.Errorf("website-rule advisory severity = %v, want Warn", advisory.Severity)
	}
	if !strings.Contains(advisory.Message, ".specify/memory/constitution.md") {
		t.Errorf("website-rule advisory message = %q, want it to name the constitution file", advisory.Message)
	}
}

func TestCheckDCPConfig_Pass(t *testing.T) {
	dir := t.TempDir()
	content := `{
  "$schema": "https://raw.githubusercontent.com/Opencode-DCP/opencode-dynamic-context-pruning/master/dcp.schema.json",
  // Enable <protect> tag preservation during DCP compression.
  // Slash command files in .opencode/commands/ use <protect> tags
  // to mark execution-critical sections (guardrails, checklists,
  // mandatory gates) that must survive context pruning.
  "compress": {
    "protectTags": true
  }
}`
	createFile(t, dir, ".opencode/dcp.jsonc", content)

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	result := checkDCPConfig(opts)

	if result.Severity != Pass {
		t.Errorf("severity = %v, want Pass", result.Severity)
	}
	if result.Name != ".opencode/dcp.jsonc" {
		t.Errorf("name = %q, want %q", result.Name, ".opencode/dcp.jsonc")
	}
	if result.Message != "protectTags enabled" {
		t.Errorf("message = %q, want %q", result.Message, "protectTags enabled")
	}
}

func TestCheckDCPConfig_Missing(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	result := checkDCPConfig(opts)

	if result.Severity != Fail {
		t.Errorf("severity = %v, want Fail", result.Severity)
	}
	if result.Message != "not found" {
		t.Errorf("message = %q, want %q", result.Message, "not found")
	}
	if !strings.Contains(result.InstallHint, "uf init") {
		t.Errorf("install hint = %q, want 'uf init'", result.InstallHint)
	}
}

func TestCheckDCPConfig_NoProtectTags(t *testing.T) {
	dir := t.TempDir()
	content := `{
  "$schema": "https://example.com/dcp.schema.json",
  "compress": {
    "someOtherSetting": 42
  }
}`
	createFile(t, dir, ".opencode/dcp.jsonc", content)

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	result := checkDCPConfig(opts)

	if result.Severity != Warn {
		t.Errorf("severity = %v, want Warn", result.Severity)
	}
	if result.Message != "protectTags not enabled" {
		t.Errorf("message = %q, want %q", result.Message, "protectTags not enabled")
	}
	if !strings.Contains(result.InstallHint, "uf init --force") {
		t.Errorf("install hint = %q, want 'uf init --force'", result.InstallHint)
	}
}

func TestCheckDCPConfig_MalformedJSON(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".opencode/dcp.jsonc", "not valid json {{{")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	result := checkDCPConfig(opts)

	if result.Severity != Warn {
		t.Errorf("severity = %v, want Warn", result.Severity)
	}
	if result.Message != "malformed config" {
		t.Errorf("message = %q, want %q", result.Message, "malformed config")
	}
	if !strings.Contains(result.InstallHint, "uf init --force") {
		t.Errorf("install hint = %q, want 'uf init --force'", result.InstallHint)
	}
}

func TestCheckMCPConfig(t *testing.T) {
	dir := t.TempDir()

	ocJSON := `{
  "mcpServers": {
    "dewey": {
      "command": "dewey",
      "args": ["serve", "--vault", "."]
    }
  }
}`
	createFile(t, dir, "opencode.json", ocJSON)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{"dewey": true}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	if r := results["opencode.json"]; r.Severity != Pass {
		t.Errorf("opencode.json severity = %v, want Pass", r.Severity)
	}
	if r := results["dewey"]; r.Severity != Pass {
		t.Errorf("dewey severity = %v, want Pass", r.Severity)
	}
}

func TestCheckMCPConfig_MalformedJSON(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "opencode.json", "{invalid")

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)

	if len(group.Results) == 0 {
		t.Fatal("expected at least one result")
	}

	r := group.Results[0]
	if r.Severity != Warn {
		t.Errorf("severity = %v, want Warn for malformed JSON", r.Severity)
	}
	if !strings.Contains(r.Message, "could not be parsed") {
		t.Errorf("message = %q, want 'could not be parsed'", r.Message)
	}
}

func TestCheckAgentIntegrity(t *testing.T) {
	dir := t.TempDir()

	// Valid agent with frontmatter.
	createFile(t, dir, ".opencode/agents/valid.md", "---\ndescription: A valid agent\n---\n# Agent")
	// Agent with missing description.
	createFile(t, dir, ".opencode/agents/invalid.md", "---\ntitle: No description\n---\n# Agent")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkAgentSkillIntegrity(opts)

	// Should have agent result with warning about invalid.
	found := false
	for _, r := range group.Results {
		if strings.Contains(r.Name, "agents validated") {
			found = true
			if r.Severity != Warn {
				t.Errorf("agent integrity severity = %v, want Warn (1 invalid)", r.Severity)
			}
			if !strings.Contains(r.Message, "missing description") {
				t.Errorf("message = %q, want 'missing description'", r.Message)
			}
		}
	}
	if !found {
		t.Error("agent validation result not found")
	}
}

func TestCheckSkillIntegrity(t *testing.T) {
	dir := t.TempDir()

	// Valid skill.
	createFile(t, dir, ".opencode/skill/my-skill/SKILL.md",
		"---\nname: my-skill\ndescription: A valid skill\n---\n# Skill")
	// Invalid skill: name doesn't match directory.
	createFile(t, dir, ".opencode/skill/other-skill/SKILL.md",
		"---\nname: wrong-name\ndescription: Mismatched name\n---\n# Skill")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkAgentSkillIntegrity(opts)

	// Find skill results.
	var skillResults []CheckResult
	for _, r := range group.Results {
		if r.Name == "1 skill validated" || r.Name == "other-skill" || r.Name == "my-skill" {
			skillResults = append(skillResults, r)
		}
	}

	if len(skillResults) < 2 {
		t.Fatalf("expected at least 2 skill results, got %d", len(skillResults))
	}

	// One should pass, one should warn.
	passCount := 0
	warnCount := 0
	for _, r := range skillResults {
		if r.Severity == Pass {
			passCount++
		}
		if r.Severity == Warn {
			warnCount++
			if !strings.Contains(r.Message, "does not match directory") {
				t.Errorf("warn message = %q, want 'does not match directory'", r.Message)
			}
		}
	}
	if passCount == 0 {
		t.Error("expected at least one passing skill")
	}
	if warnCount == 0 {
		t.Error("expected at least one warning skill")
	}
}

// runMinimalDoctor runs the full doctor over a minimal scaffolded tree
// with the standard v1 stub set, failing the test when Run returns no
// report. The full-run scenario suites (group ordering, InstallHint
// hygiene) share this base so a new Options seam lands in one place.
func runMinimalDoctor(t *testing.T) (*Report, error) {
	t.Helper()
	dir := t.TempDir()

	// Create minimal scaffolded files.
	createFile(t, dir, ".opencode/agents/test.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/commands/test.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
	createFile(t, dir, ".specify/config.yaml", "# config")
	createFile(t, dir, "AGENTS.md", "# Agents")
	createFile(t, dir, "opencode.json", `{"mcpServers":{}}`)

	var buf bytes.Buffer
	opts := Options{
		TargetDir: dir,
		Format:    "text",
		Stdout:    &buf,
		LookPath: stubLookPath(map[string]string{
			"go":       "/usr/local/go/bin/go",
			"opencode": "/usr/local/bin/opencode",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version": "go version go1.24.3 darwin/arm64",
			},
			nil,
		),
		RuntimeProbe: stubRuntimeProbeV1(),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	return report, err
}

func TestDoctorRun(t *testing.T) {
	report, err := runMinimalDoctor(t)
	if (err != nil) != (report.Summary.Failed > 0) {
		t.Errorf("Run error = %v with %d failed check(s), want an error exactly when a check fails", err, report.Summary.Failed)
	}

	// Verify 10 groups in correct order.
	expectedGroups := []string{
		"Detected Environment",
		"Core Tools",
		"Sandbox",
		"Replicator",
		"Dewey Knowledge Layer",
		"Configuration",
		"Agent Context",
		"Scaffolded Files",
		"MCP Server Config",
		"Agent/Skill Integrity",
	}

	if len(report.Groups) != len(expectedGroups) {
		t.Fatalf("expected %d groups, got %d", len(expectedGroups), len(report.Groups))
	}

	for i, name := range expectedGroups {
		if report.Groups[i].Name != name {
			t.Errorf("group[%d] = %q, want %q", i, report.Groups[i].Name, name)
		}
	}

	// Verify summary counts are consistent.
	totalFromGroups := 0
	for _, g := range report.Groups {
		totalFromGroups += len(g.Results)
	}
	if report.Summary.Total != totalFromGroups {
		t.Errorf("summary total = %d, counted %d", report.Summary.Total, totalFromGroups)
	}
	if report.Summary.Passed+report.Summary.Warned+report.Summary.Failed != report.Summary.Total {
		t.Error("summary counts don't add up to total")
	}
}

// allPassDoctorOpts builds the Options a green full run needs: the
// complete scaffold roster (including the SC-FR-019 .opencode/.gitignore
// the visibility advisory probes), the v1 runtime probe stub, and the
// stub lookpath/exec set every core and replicator check answers.
func allPassDoctorOpts(t *testing.T) Options {
	t.Helper()
	dir := t.TempDir()

	// Create all scaffolded files.
	createFile(t, dir, ".opencode/agents/test.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/commands/test.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
	createFile(t, dir, ".specify/config.yaml", "# config")
	createFile(t, dir, "AGENTS.md", completeAGENTSmd())
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)
	createFile(t, dir, ".opencode/dcp.jsonc", `{"compress":{"protectTags":true}}`)
	// The roster gains the deployed .opencode/.gitignore (SC-FR-019):
	// without it the visibility advisory fails the run and the
	// all-pass contract breaks.
	createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
	if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
		t.Fatalf("mkdir .uf/replicator: %v", err)
	}

	// Once .opencode/.gitignore exists the SC-FR-019 visibility probe
	// fires during Run: a genuine exit-1 error answers check-ignore's
	// "no rule matches", keeping the advisory a Pass so every check in
	// the report stays green.
	visibilityProbeErr := genuineExitOneError(t)
	replicatorOut := "✓ OK\n"

	var buf bytes.Buffer
	return Options{
		TargetDir: dir,
		Format:    "text",
		Stdout:    &buf,
		LookPath: stubLookPath(map[string]string{
			"go":         "/usr/local/go/bin/go",
			"opencode":   "/usr/local/bin/opencode",
			"gaze":       "/usr/local/bin/gaze",
			"replicator": "/usr/local/bin/replicator",
			"podman":     "/usr/local/bin/podman",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version":                             "go version go1.24.3 darwin/arm64",
				"opencode --version":                     "opencode 1.8.3\n",
				"replicator doctor":                      replicatorOut,
				"podman --version":                       "podman version 5.3.1",
				"podman info":                            "host info",
				"podman machine list --format {{.Name}}": "podman-machine-default",
			},
			map[string]error{
				opencodeGitignoreProbeCmd(dir): visibilityProbeErr,
			},
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{
				"replicator doctor": replicatorOut,
			},
			nil,
		),
		RuntimeProbe: stubRuntimeProbeV1(),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}
}

// findCheckGroup returns the named group within groups, or nil when the
// report does not carry it.
func findCheckGroup(groups []CheckGroup, name string) *CheckGroup {
	for i := range groups {
		if groups[i].Name == name {
			return &groups[i]
		}
	}
	return nil
}

// findCheckResult returns the named result within group, or nil when the
// group does not carry it.
func findCheckResult(group *CheckGroup, name string) *CheckResult {
	if group == nil {
		return nil
	}
	for i := range group.Results {
		if group.Results[i].Name == name {
			return &group.Results[i]
		}
	}
	return nil
}

// assertOpenCodeNamedFields asserts the SC-FR-030 output contract on a
// group's opencode check: the installed major and exact version surface
// as named fields, and the message states them so the text output
// renders them.
func assertOpenCodeNamedFields(t *testing.T, group *CheckGroup, wantMajor, wantVersion string) {
	t.Helper()
	oc := findCheckResult(group, "opencode")
	if oc == nil {
		t.Fatal("opencode result not found in Core Tools")
	}
	if oc.InstalledMajor != wantMajor {
		t.Errorf("opencode installed_major = %q, want %q", oc.InstalledMajor, wantMajor)
	}
	if oc.InstalledVersion != wantVersion {
		t.Errorf("opencode installed_version = %q, want %q", oc.InstalledVersion, wantVersion)
	}
	wantMsg := fmt.Sprintf("v%s (%s)", wantMajor, wantVersion)
	if !strings.Contains(oc.Message, wantMsg) {
		t.Errorf("opencode message = %q, want it to contain %q", oc.Message, wantMsg)
	}
}

func TestDoctorRun_AllPass(t *testing.T) {
	opts := allPassDoctorOpts(t)

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	if err != nil {
		t.Errorf("Run returned error when all checks should pass: %v", err)
	}
	if report.Summary.Failed != 0 {
		t.Errorf("expected 0 failures, got %d", report.Summary.Failed)
	}

	// SC-FR-030: the opencode check carries the installed major and
	// exact version as named fields, and its message states them so
	// the text output renders them.
	assertOpenCodeNamedFields(t, findCheckGroup(report.Groups, "Core Tools"), "1", "1.19.6")
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		name    string
		results []CheckResult
		wantErr bool
	}{
		{
			name: "all pass",
			results: []CheckResult{
				{Name: "a", Severity: Pass, Message: "ok"},
				{Name: "b", Severity: Pass, Message: "ok"},
			},
			wantErr: false,
		},
		{
			name: "warnings only",
			results: []CheckResult{
				{Name: "a", Severity: Pass, Message: "ok"},
				{Name: "b", Severity: Warn, Message: "warn"},
			},
			wantErr: false,
		},
		{
			name: "any fail",
			results: []CheckResult{
				{Name: "a", Severity: Pass, Message: "ok"},
				{Name: "b", Severity: Fail, Message: "fail"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groups := []CheckGroup{{Name: "test", Results: tt.results}}
			summary := computeSummary(groups)

			hasErr := summary.Failed > 0
			if hasErr != tt.wantErr {
				t.Errorf("hasErr = %v, want %v", hasErr, tt.wantErr)
			}
		})
	}
}

func TestDoctorRun_NonGitDir(t *testing.T) {
	dir := t.TempDir()

	var buf bytes.Buffer
	opts := Options{
		TargetDir:    dir,
		Format:       "text",
		Stdout:       &buf,
		LookPath:     stubLookPathSimple(map[string]bool{}),
		ExecCmd:      stubExecCmd(nil, nil),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report in non-git dir")
	}
	if (err != nil) != (report.Summary.Failed > 0) {
		t.Errorf("Run error = %v with %d failed check(s), want an error exactly when a check fails", err, report.Summary.Failed)
	}

	// All checks should still execute.
	if len(report.Groups) != 10 {
		t.Errorf("expected 10 groups, got %d", len(report.Groups))
	}
}

func TestDoctorRun_DirFlag(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "AGENTS.md", "# Agents")

	var buf bytes.Buffer
	opts := Options{
		TargetDir:    dir,
		Format:       "text",
		Stdout:       &buf,
		LookPath:     stubLookPathSimple(map[string]bool{}),
		ExecCmd:      stubExecCmd(nil, nil),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	if (err != nil) != (report.Summary.Failed > 0) {
		t.Errorf("Run error = %v with %d failed check(s), want an error exactly when a check fails", err, report.Summary.Failed)
	}

	// AGENTS.md should be found in the specified dir.
	for _, g := range report.Groups {
		if g.Name == "Scaffolded Files" {
			for _, r := range g.Results {
				if r.Name == "AGENTS.md" && r.Severity != Pass {
					t.Errorf("AGENTS.md should pass when present in target dir")
				}
			}
		}
	}
}

// --- Replicator tests ---

// Version-floor helper unit tests (task 2.1, design D4/D8): the parser
// and three-part comparator backing the `replicator version` sub-check.
// The checkReplicator-level scenarios are covered by the tests below.

func TestParseReplicatorVersion_ExtractsCore(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   string
	}{
		{name: "verbatim git-describe output", output: "replicator version v0.6.0-7-gea86d27-dirty", want: "0.6.0"},
		{name: "plain release", output: "replicator version v0.7.0", want: "0.7.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseReplicatorVersion(tt.output)
			if err != nil {
				t.Fatalf("parseReplicatorVersion(%q) error: %v", tt.output, err)
			}
			if got != tt.want {
				t.Errorf("parseReplicatorVersion(%q) = %q, want %q", tt.output, got, tt.want)
			}
		})
	}
}

func TestParseReplicatorVersion_RejectsMalformed(t *testing.T) {
	tests := []struct {
		name   string
		output string
	}{
		{name: "missing v prefix", output: "replicator version 0.7.0"},
		{name: "missing patch component", output: "replicator version v0.7"},
		{name: "empty output", output: ""},
		{name: "no version token", output: "replicator version"},
		{name: "non-numeric patch component", output: "replicator version v0.7.x"},
		{name: "signed major component", output: "replicator version v+7.0.0"},
		{name: "empty patch component", output: "replicator version v0.7."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := parseReplicatorVersion(tt.output); err == nil {
				t.Errorf("parseReplicatorVersion(%q) = %q, want error", tt.output, got)
			}
		})
	}
}

func TestCheckReplicatorVersion_AtOrAboveFloor(t *testing.T) {
	tests := []struct {
		name    string
		version string
		min     string
		want    bool
	}{
		{name: "equal cores", version: "0.7.0", min: "0.7.0", want: true},
		{name: "higher patch", version: "0.7.1", min: "0.7.0", want: true},
		{name: "higher minor", version: "0.8.0", min: "0.7.0", want: true},
		{name: "lower minor", version: "0.6.9", min: "0.7.0", want: false},
		{name: "lower patch", version: "0.7.0", min: "0.7.1", want: false},
		{name: "higher major", version: "1.0.0", min: "0.7.0", want: true},
		{name: "lower major", version: "0.9.9", min: "1.0.0", want: false},
		{name: "two-component version fails closed", version: "0.7", min: "0.7.0", want: false},
		{name: "non-numeric component fails closed", version: "0.x.7", min: "0.7.0", want: false},
		{name: "overflowing component fails closed", version: "99999999999999999999.0.0", min: "0.7.0", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkReplicatorVersion(tt.version, tt.min); got != tt.want {
				t.Errorf("checkReplicatorVersion(%q, %q) = %v, want %v", tt.version, tt.min, got, tt.want)
			}
		})
	}
}

func TestCheckReplicator_NotInstalled(t *testing.T) {
	opts := &Options{
		TargetDir:      t.TempDir(),
		LookPath:       stubLookPathSimple(map[string]bool{}),
		ExecCmd:        stubExecCmd(nil, nil),
		ExecCmdTimeout: stubExecCmdTimeout(nil, nil),
		EvalSymlinks:   stubEvalSymlinks(nil),
		Getenv:         stubGetenv(map[string]string{}),
		ReadFile:       os.ReadFile,
	}

	group := checkReplicator(opts)

	if len(group.Results) == 0 {
		t.Fatal("expected at least one result")
	}

	// The Spec 024 early return must be preserved: with no binary
	// there is nothing to interrogate, so the group carries exactly
	// the binary-not-found result and no version-floor result.
	if len(group.Results) != 1 {
		t.Errorf("expected exactly 1 result for the early return, got %d", len(group.Results))
	}

	r := group.Results[0]
	if r.Severity != Warn {
		t.Errorf("replicator severity = %v, want Warn", r.Severity)
	}
	if !strings.Contains(r.InstallHint, "brew install unbound-force/tap/replicator") {
		t.Errorf("install hint = %q, want brew install command", r.InstallHint)
	}
	for _, res := range group.Results {
		if res.Name == "replicator version" {
			t.Error("replicator version result must not be emitted when the binary is absent")
		}
	}
}

func TestCheckReplicator_AllPass(t *testing.T) {
	dir := t.TempDir()

	// Create .uf/replicator/ dir and opencode.json with mcp.replicator entry.
	if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
		t.Fatalf("mkdir .uf/replicator: %v", err)
	}
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)

	replicatorDoctorOutput := "✓ All checks passed\n"
	// At-floor version: the fully healthy group now includes a
	// passing version-floor result (the exact-floor spec scenario).
	versionOutput := "replicator version v0.7.0"

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"replicator": "/usr/local/bin/replicator"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"replicator --version": versionOutput,
				"replicator doctor":    replicatorDoctorOutput,
			},
			nil,
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{
				"replicator --version": versionOutput,
				"replicator doctor":    replicatorDoctorOutput,
			},
			nil,
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	group := checkReplicator(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	// Every result in the fully healthy group must pass — the test
	// name promises it, and any future sub-check inherits the
	// guarantee.
	for _, r := range group.Results {
		if r.Severity != Pass {
			t.Errorf("%s severity = %v, want Pass", r.Name, r.Severity)
		}
	}

	// Pass is the Severity zero value, so a plain map lookup cannot
	// distinguish a passing result from a missing one — presence is
	// asserted explicitly for each expected sub-check.
	for _, name := range []string{"replicator", "replicator version", ".uf/replicator/", "MCP config"} {
		if _, ok := results[name]; !ok {
			t.Errorf("%s result not found", name)
		}
	}

	if r := results["replicator version"]; !strings.Contains(r.Message, "v0.7.0") {
		t.Errorf("replicator version message = %q, want it to contain v0.7.0", r.Message)
	}

	// Verify embed contains replicator doctor output.
	if !strings.Contains(group.Embed, "All checks passed") {
		t.Error("embed should contain replicator doctor output")
	}
}

// TestCheckReplicator_VersionFloor drives the `replicator version`
// sub-check through checkReplicator for every scenario in the spec
// delta (task 2.2, design D6/D8): exact floor, above floor, below
// floor (plain and verbatim git-describe), a dev build past the
// floor, and the three fail-open outcomes. Every case runs against
// a fully healthy environment so the design-D7 guarantee — the
// version outcome never suppresses the remaining sub-checks — is
// asserted in each outcome, not just the failing ones.
func TestCheckReplicator_VersionFloor(t *testing.T) {
	tests := []struct {
		name       string
		versionOut string // stubbed `replicator --version` stdout
		versionErr error  // stubbed `replicator --version` error; takes precedence over versionOut
		wantSev    Severity
		wantMsg    string // substring that MUST appear in Message
		wantHint   string // substring that MUST appear in InstallHint; empty skips
		wantURL    string // substring that MUST appear in InstallURL; empty skips
	}{
		{
			name:       "exact floor passes with version in message",
			versionOut: "replicator version v0.7.0",
			wantSev:    Pass,
			wantMsg:    "v0.7.0",
		},
		{
			name:       "above floor passes",
			versionOut: "replicator version v0.8.2",
			wantSev:    Pass,
			wantMsg:    "v0.8.2",
		},
		{
			name:       "below floor warns with floor in message and brew upgrade hint",
			versionOut: "replicator version v0.6.0",
			wantSev:    Warn,
			wantMsg:    "v0.6.0 (requires >= v0.7.0)",
			wantHint:   "brew upgrade unbound-force/tap/replicator",
			wantURL:    "https://github.com/unbound-force/replicator",
		},
		{
			name:       "verbatim git-describe below floor warns",
			versionOut: "replicator version v0.6.0-7-gea86d27-dirty",
			wantSev:    Warn,
			wantMsg:    "v0.6.0 (requires >= v0.7.0)",
			wantHint:   "brew upgrade unbound-force/tap/replicator",
		},
		{
			name:       "dev build past floor passes",
			versionOut: "replicator version v0.7.0-3-gabcdef",
			wantSev:    Pass,
			wantMsg:    "v0.7.0",
		},
		{
			name:       "version command error fails open",
			versionErr: fmt.Errorf("exit status 1"),
			wantSev:    Warn,
			wantMsg:    "version could not be verified",
			wantHint:   "Run: replicator --version manually",
		},
		{
			name:       "version command timeout fails open",
			versionErr: fmt.Errorf("context deadline exceeded: timed out"),
			wantSev:    Warn,
			wantMsg:    "version could not be verified",
			wantHint:   "Run: replicator --version manually",
		},
		{
			name:       "unparseable output fails open",
			versionOut: "replicator version",
			wantSev:    Warn,
			wantMsg:    "version could not be verified",
			wantHint:   "Run: replicator --version manually",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			// Healthy remainder of the group (.uf/replicator/ dir,
			// opencode.json with mcp.replicator) so the surviving
			// sub-checks can be asserted in every outcome.
			if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
				t.Fatalf("mkdir .uf/replicator: %v", err)
			}
			createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)

			outputs := map[string]string{
				"replicator doctor": "✓ All checks passed\n",
			}
			errs := map[string]error{}
			if tt.versionOut != "" {
				outputs["replicator --version"] = tt.versionOut
			}
			if tt.versionErr != nil {
				errs["replicator --version"] = tt.versionErr
			}

			opts := &Options{
				TargetDir:      dir,
				LookPath:       stubLookPath(map[string]string{"replicator": "/usr/local/bin/replicator"}),
				ExecCmd:        stubExecCmd(outputs, errs),
				ExecCmdTimeout: stubExecCmdTimeout(outputs, errs),
				EvalSymlinks:   stubEvalSymlinks(nil),
				Getenv:         stubGetenv(map[string]string{}),
				ReadFile:       os.ReadFile,
			}

			group := checkReplicator(opts)

			results := make(map[string]CheckResult)
			for _, r := range group.Results {
				results[r.Name] = r
			}

			ver, ok := results["replicator version"]
			if !ok {
				t.Fatal("replicator version result not found")
			}
			if ver.Severity != tt.wantSev {
				t.Errorf("replicator version severity = %v, want %v", ver.Severity, tt.wantSev)
			}
			if !strings.Contains(ver.Message, tt.wantMsg) {
				t.Errorf("replicator version message = %q, want it to contain %q", ver.Message, tt.wantMsg)
			}
			if tt.wantHint != "" && !strings.Contains(ver.InstallHint, tt.wantHint) {
				t.Errorf("replicator version install hint = %q, want it to contain %q", ver.InstallHint, tt.wantHint)
			}
			if tt.wantURL != "" && !strings.Contains(ver.InstallURL, tt.wantURL) {
				t.Errorf("replicator version install URL = %q, want it to contain %q", ver.InstallURL, tt.wantURL)
			}

			// Design D7: the version outcome must never suppress the
			// remaining sub-checks. A successful doctor delegation
			// emits no named result — its output lands in group.Embed —
			// so its survival is asserted via the embed.
			if !strings.Contains(group.Embed, "All checks passed") {
				t.Error("doctor delegation output missing from embed; version outcome must not suppress it")
			}
			if r, ok := results[".uf/replicator/"]; !ok || r.Severity != Pass {
				t.Errorf(".uf/replicator/ result missing or not Pass: %+v", r)
			}
			if r, ok := results["MCP config"]; !ok || r.Severity != Pass {
				t.Errorf("MCP config result missing or not Pass: %+v", r)
			}
		})
	}
}

// TestCheckReplicator_VersionFloorJSONVisibility asserts the spec's
// JSON-visibility scenario (task 2.3): the serialized Replicator
// group results include the `replicator version` result with its
// severity and message, so `uf doctor --format json` consumers can
// key on it (Constitution Principle III, Observable Quality; design
// D1). Every outcome class — below-floor, at-floor, and fail-open —
// must also serialize the applicable floor where a machine consumer
// can read it (the result's Detail field), per the spec requirement
// that the detected version, the applicable floor, and the severity
// are visible to machine consumers.
//
// The test drives the real checkReplicator, serializes the group
// through FormatJSON — the function behind `uf doctor --format
// json` — and locates the result structurally in the parsed output
// (Replicator group name, then result name), mirroring how a
// machine consumer reads the report rather than substring matching.
// Severity is compared via its lowercase wire string: the severity
// round-trip (MarshalJSON/UnmarshalJSON) accepts only "pass",
// "warn", and "fail", so the assertion pins the serialized format,
// not just the in-memory Go value.
func TestCheckReplicator_VersionFloorJSONVisibility(t *testing.T) {
	tests := []struct {
		name       string
		versionOut string // stubbed `replicator --version` stdout
		versionErr error  // stubbed `replicator --version` error; takes precedence over versionOut
		wantSev    string // expected severity wire string
		wantMsg    string // substring that MUST appear in Message
		wantFloor  string // the floor, which MUST appear in a serialized field (Detail)
	}{
		{
			name:       "below floor warn serialized with severity, message, and floor",
			versionOut: "replicator version v0.6.0-7-gea86d27-dirty",
			wantSev:    "warn",
			wantMsg:    "v0.6.0 (requires >= v0.7.0)",
			wantFloor:  "v0.7.0",
		},
		{
			name:       "at floor pass serialized with severity, message, and floor",
			versionOut: "replicator version v0.7.0",
			wantSev:    "pass",
			wantMsg:    "v0.7.0",
			wantFloor:  "v0.7.0",
		},
		{
			name:       "fail-open warn serialized with severity, message, and floor",
			versionErr: fmt.Errorf("exit status 1"),
			wantSev:    "warn",
			wantMsg:    "version could not be verified",
			wantFloor:  "v0.7.0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			// Healthy remainder of the group (.uf/replicator/ dir,
			// opencode.json with mcp.replicator) so the serialized
			// report carries the full Replicator group, not just the
			// version row.
			if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
				t.Fatalf("mkdir .uf/replicator: %v", err)
			}
			createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)

			outputs := map[string]string{
				"replicator doctor": "✓ All checks passed\n",
			}
			errs := map[string]error{}
			if tt.versionOut != "" {
				outputs["replicator --version"] = tt.versionOut
			}
			if tt.versionErr != nil {
				errs["replicator --version"] = tt.versionErr
			}
			opts := &Options{
				TargetDir:      dir,
				LookPath:       stubLookPath(map[string]string{"replicator": "/usr/local/bin/replicator"}),
				ExecCmd:        stubExecCmd(outputs, errs),
				ExecCmdTimeout: stubExecCmdTimeout(outputs, errs),
				EvalSymlinks:   stubEvalSymlinks(nil),
				Getenv:         stubGetenv(map[string]string{}),
				ReadFile:       os.ReadFile,
			}

			group := checkReplicator(opts)

			// Serialize exactly as `uf doctor --format json` does.
			report := &Report{
				Environment: DetectedEnvironment{Managers: []ManagerInfo{}, Platform: "test"},
				Groups:      []CheckGroup{group},
				Summary:     computeSummary([]CheckGroup{group}),
			}
			var buf bytes.Buffer
			if err := FormatJSON(report, &buf); err != nil {
				t.Fatalf("FormatJSON: %v", err)
			}

			// Parse the serialized output back and locate the result
			// by walking group name then result name — the lookup
			// path a JSON consumer keys on.
			var parsed Report
			if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}

			var ver *CheckResult
			replicatorGroupFound := false
			for i := range parsed.Groups {
				if parsed.Groups[i].Name != "Replicator" {
					continue
				}
				replicatorGroupFound = true
				for j := range parsed.Groups[i].Results {
					if parsed.Groups[i].Results[j].Name == "replicator version" {
						ver = &parsed.Groups[i].Results[j]
					}
				}
			}
			if !replicatorGroupFound {
				t.Fatal("Replicator group not found in serialized JSON output")
			}
			if ver == nil {
				t.Fatal("replicator version result not found in serialized Replicator group results")
			}
			if ver.Severity.String() != tt.wantSev {
				t.Errorf("replicator version severity = %q, want %q", ver.Severity.String(), tt.wantSev)
			}
			if !strings.Contains(ver.Message, tt.wantMsg) {
				t.Errorf("replicator version message = %q, want it to contain %q", ver.Message, tt.wantMsg)
			}
			// The floor must be machine-visible in every outcome class,
			// not only when the below-floor message happens to carry it:
			// it rides in Detail on all outcomes.
			if !strings.Contains(ver.Detail, tt.wantFloor) {
				t.Errorf("replicator version detail = %q, want it to contain the floor %q", ver.Detail, tt.wantFloor)
			}
		})
	}
}

func TestCheckReplicator_Timeout(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"replicator": "/usr/local/bin/replicator"}),
		ExecCmd: stubExecCmd(
			nil,
			map[string]error{"replicator doctor": fmt.Errorf("context deadline exceeded: timed out")},
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			nil,
			map[string]error{"replicator doctor": fmt.Errorf("context deadline exceeded: timed out")},
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	group := checkReplicator(opts)

	for _, r := range group.Results {
		if r.Name == "replicator doctor" {
			if r.Severity != Warn {
				t.Errorf("replicator doctor severity = %v, want Warn", r.Severity)
			}
			if !strings.Contains(r.Message, "timed out") {
				t.Errorf("message = %q, want 'timed out'", r.Message)
			}
			return
		}
	}
	t.Error("replicator doctor result not found")
}

func TestCheckReplicator_HiveMissing(t *testing.T) {
	dir := t.TempDir()
	// No .uf/replicator/ directory.
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"replicator": "/usr/local/bin/replicator"}),
		ExecCmd: stubExecCmd(
			map[string]string{"replicator doctor": "ok"},
			nil,
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{"replicator doctor": "ok"},
			nil,
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	group := checkReplicator(opts)

	for _, r := range group.Results {
		if r.Name == ".uf/replicator/" {
			if r.Severity != Warn {
				t.Errorf(".uf/replicator/ severity = %v, want Warn", r.Severity)
			}
			if !strings.Contains(r.InstallHint, "uf init") {
				t.Errorf("install hint = %q, want 'uf init'", r.InstallHint)
			}
			return
		}
	}
	t.Error(".uf/replicator/ result not found")
}

func TestCheckReplicator_MCPMissing(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
		t.Fatalf("mkdir .uf/replicator: %v", err)
	}
	// opencode.json exists but no mcp.replicator.
	createFile(t, dir, "opencode.json", `{"mcp":{"dewey":{"type":"local"}}}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"replicator": "/usr/local/bin/replicator"}),
		ExecCmd: stubExecCmd(
			map[string]string{"replicator doctor": "ok"},
			nil,
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{"replicator doctor": "ok"},
			nil,
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	group := checkReplicator(opts)

	for _, r := range group.Results {
		if r.Name == "MCP config" {
			if r.Severity != Warn {
				t.Errorf("MCP config severity = %v, want Warn", r.Severity)
			}
			if !strings.Contains(r.InstallHint, "uf init") {
				t.Errorf("install hint = %q, want 'uf init'", r.InstallHint)
			}
			return
		}
	}
	t.Error("MCP config result not found")
}

// --- Phase 6: User Story 4 tests (T063-T066) ---

func TestFormatText_NoColors(t *testing.T) {
	report := &Report{
		Groups: []CheckGroup{
			{
				Name: "Core Tools",
				Results: []CheckResult{
					{Name: "go", Severity: Pass, Message: "1.24.3"},
					{Name: "opencode", Severity: Fail, Message: "not found", InstallHint: "brew install opencode"},
					{Name: "gaze", Severity: Warn, Message: "outdated"},
				},
			},
		},
		Summary: Summary{Total: 3, Passed: 1, Warned: 1, Failed: 1},
	}

	var buf bytes.Buffer
	if err := FormatText(report, &buf); err != nil {
		t.Fatalf("FormatText: %v", err)
	}

	output := buf.String()

	// When writing to a buffer (not a TTY), lipgloss should detect
	// no color support. Check for plain text indicators.
	if !strings.Contains(output, "[PASS]") && !strings.Contains(output, "✅") {
		t.Error("expected pass indicator in output")
	}
	if !strings.Contains(output, "Unbound Force Doctor") {
		t.Error("expected header in output")
	}
	if !strings.Contains(output, "🩺") {
		t.Error("expected stethoscope emoji in header")
	}
	if !strings.Contains(output, "passed") && !strings.Contains(output, "failed") {
		t.Error("expected summary counters in output")
	}
}

func TestFormatText_ReplicatorDoctorEmbed(t *testing.T) {
	report := &Report{
		Groups: []CheckGroup{
			{
				Name: "Replicator",
				Results: []CheckResult{
					{Name: "replicator", Severity: Pass, Message: "installed"},
				},
				Embed: "✓ All checks passed\n✓ Dependencies: all installed\n",
			},
		},
		Summary: Summary{Total: 1, Passed: 1},
	}

	var buf bytes.Buffer
	if err := FormatText(report, &buf); err != nil {
		t.Fatalf("FormatText: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "All checks passed") {
		t.Error("expected embedded replicator doctor output")
	}
	if !strings.Contains(output, "─") {
		t.Error("expected separator lines around embed")
	}
}

func TestFormatText_InstallHints(t *testing.T) {
	report := &Report{
		Groups: []CheckGroup{
			{
				Name: "Core Tools",
				Results: []CheckResult{
					{
						Name:        "opencode",
						Severity:    Fail,
						Message:     "not found",
						InstallHint: "brew install anomalyco/tap/opencode",
						InstallURL:  "https://opencode.ai/docs",
					},
				},
			},
		},
		Summary: Summary{Total: 1, Failed: 1},
	}

	var buf bytes.Buffer
	if err := FormatText(report, &buf); err != nil {
		t.Fatalf("FormatText: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Fix: brew install anomalyco/tap/opencode") {
		t.Error("expected fix hint in output")
	}
	if !strings.Contains(output, "Docs: https://opencode.ai/docs") {
		t.Error("expected docs URL in output")
	}
}

// --- Phase 7: User Story 5 tests (T071-T072) ---

func TestFormatJSON(t *testing.T) {
	report := &Report{
		Environment: DetectedEnvironment{
			Managers: []ManagerInfo{
				{Kind: ManagerGoenv, Path: "/opt/homebrew/bin/goenv", Manages: []string{"go"}},
			},
			Platform: "darwin/arm64",
		},
		Groups: []CheckGroup{
			{
				Name: "Core Tools",
				Results: []CheckResult{
					{Name: "go", Severity: Pass, Message: "1.24.3 via goenv", Detail: "/home/.goenv/shims/go"},
					{Name: "opencode", Severity: Fail, Message: "not found", InstallHint: "brew install opencode", InstallURL: "https://opencode.ai/docs"},
				},
			},
			{
				Name: "Replicator",
				Results: []CheckResult{
					{Name: "replicator", Severity: Pass, Message: "installed"},
				},
				Embed: "✓ All checks passed\n",
			},
		},
		Summary: Summary{Total: 3, Passed: 2, Warned: 0, Failed: 1},
	}

	var buf bytes.Buffer
	if err := FormatJSON(report, &buf); err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}

	// Verify valid JSON.
	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Verify snake_case field names.
	output := buf.String()
	if !strings.Contains(output, `"install_hint"`) {
		t.Error("expected snake_case install_hint")
	}
	if !strings.Contains(output, `"install_url"`) {
		t.Error("expected snake_case install_url")
	}

	// Verify severity as lowercase strings.
	if !strings.Contains(output, `"severity": "pass"`) {
		t.Error("expected lowercase severity 'pass'")
	}
	if !strings.Contains(output, `"severity": "fail"`) {
		t.Error("expected lowercase severity 'fail'")
	}

	// Verify all top-level fields present.
	if _, ok := parsed["environment"]; !ok {
		t.Error("missing environment field")
	}
	if _, ok := parsed["groups"]; !ok {
		t.Error("missing groups field")
	}
	if _, ok := parsed["summary"]; !ok {
		t.Error("missing summary field")
	}
}

func TestSeverity_String(t *testing.T) {
	tests := []struct {
		sev  Severity
		want string
	}{
		{Pass, "pass"},
		{Warn, "warn"},
		{Fail, "fail"},
		{Severity(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.sev.String(); got != tt.want {
			t.Errorf("Severity(%d).String() = %q, want %q", tt.sev, got, tt.want)
		}
	}
}

func TestSeverity_MarshalJSON_Invalid(t *testing.T) {
	_, err := Severity(99).MarshalJSON()
	if err == nil {
		t.Error("expected error for invalid severity")
	}
}

func TestHasManager(t *testing.T) {
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerHomebrew, Path: "/opt/homebrew/bin/brew", Manages: []string{"packages"}},
		},
	}
	if !HasManager(env, ManagerHomebrew) {
		t.Error("expected HasManager to find Homebrew")
	}
	if HasManager(env, ManagerGoenv) {
		t.Error("expected HasManager not to find goenv")
	}
}

func TestDetectEnvironment_MultipleManagers(t *testing.T) {
	opts := &Options{
		LookPath: stubLookPath(map[string]string{
			"goenv": "/opt/homebrew/bin/goenv",
			"brew":  "/opt/homebrew/bin/brew",
			"mise":  "/usr/local/bin/mise",
			"bun":   "/home/user/.bun/bin/bun",
			"fnm":   "/usr/local/bin/fnm",
		}),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv: stubGetenv(map[string]string{
			"NVM_DIR":    "/home/user/.nvm",
			"PYENV_ROOT": "/home/user/.pyenv",
		}),
	}

	env := DetectEnvironment(opts)

	if len(env.Managers) != 7 {
		t.Fatalf("detected %d managers (%+v), want 7: one per manager on PATH or set", len(env.Managers), env.Managers)
	}

	// Should detect all managers.
	kinds := make(map[ManagerKind]bool)
	for _, m := range env.Managers {
		kinds[m.Kind] = true
	}

	for _, expected := range []ManagerKind{ManagerGoenv, ManagerPyenv, ManagerNvm, ManagerFnm, ManagerMise, ManagerBun, ManagerHomebrew} {
		if !kinds[expected] {
			t.Errorf("expected %s to be detected", expected)
		}
	}
}

func TestCheckDetectedEnvironment_Empty(t *testing.T) {
	env := DetectedEnvironment{Managers: []ManagerInfo{}}
	group := checkDetectedEnvironment(env)

	if len(group.Results) != 1 {
		t.Fatalf("expected 1 result for empty env, got %d", len(group.Results))
	}
	if group.Results[0].Name != "none" {
		t.Errorf("expected 'none' result, got %q", group.Results[0].Name)
	}
}

func TestCheckDetectedEnvironment_WithManagers(t *testing.T) {
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerGoenv, Path: "/opt/homebrew/bin/goenv", Manages: []string{"go"}},
			{Kind: ManagerNvm, Path: "/home/user/.nvm", Manages: []string{"node"}},
		},
	}
	group := checkDetectedEnvironment(env)

	if len(group.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(group.Results))
	}
	for _, r := range group.Results {
		if r.Severity != Pass {
			t.Errorf("detected env result %q should be Pass", r.Name)
		}
	}
}

func TestParseGoVersion_Invalid(t *testing.T) {
	_, err := parseGoVersion("not a version string")
	if err == nil {
		t.Error("expected error for invalid go version")
	}
}

func TestParseNodeVersion_Invalid(t *testing.T) {
	_, err := parseNodeVersion("not a version")
	if err == nil {
		t.Error("expected error for invalid node version")
	}
}

func TestCheckGoVersion(t *testing.T) {
	tests := []struct {
		version string
		min     string
		want    bool
	}{
		{"1.24.3", "1.24", true},
		{"1.23.0", "1.24", false},
		{"2.0.0", "1.24", true},
		{"1.24", "1.24", true},
	}
	for _, tt := range tests {
		got := checkGoVersion(tt.version, tt.min)
		if got != tt.want {
			t.Errorf("checkGoVersion(%q, %q) = %v, want %v", tt.version, tt.min, got, tt.want)
		}
	}
}

func TestCheckNodeVersion(t *testing.T) {
	tests := []struct {
		version string
		min     string
		want    bool
	}{
		{"22.15.0", "18", true},
		{"16.0.0", "18", false},
		{"18.0.0", "18", true},
	}
	for _, tt := range tests {
		got := checkNodeVersion(tt.version, tt.min)
		if got != tt.want {
			t.Errorf("checkNodeVersion(%q, %q) = %v, want %v", tt.version, tt.min, got, tt.want)
		}
	}
}

func TestInstallHint_ReplicatorHomebrew(t *testing.T) {
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerHomebrew, Path: "/opt/homebrew/bin/brew", Manages: []string{"packages"}},
		},
	}
	hint := installHint("replicator", env)
	if !strings.Contains(hint, "brew install unbound-force/tap/replicator") {
		t.Errorf("hint = %q, want brew install command", hint)
	}
}

func TestInstallURL(t *testing.T) {
	if url := installURL("opencode"); url == "" {
		t.Error("expected non-empty URL for opencode")
	}
	if url := installURL("unknown-tool"); url != "" {
		t.Errorf("expected empty URL for unknown tool, got %q", url)
	}
}

func TestFormatIndicator_AllCases(t *testing.T) {
	// Test with no color (plain text).
	tests := []struct {
		result CheckResult
		want   string
	}{
		{CheckResult{Severity: Pass}, "[PASS]"},
		{CheckResult{Severity: Pass, InstallHint: "hint"}, "[INFO]"},
		{CheckResult{Severity: Warn}, "[WARN]"},
		{CheckResult{Severity: Fail}, "[FAIL]"},
	}

	for _, tt := range tests {
		got := formatIndicator(tt.result, false, lipgloss.Style{}, lipgloss.Style{}, lipgloss.Style{}, lipgloss.Style{})
		if got != tt.want {
			t.Errorf("formatIndicator(%v, false) = %q, want %q", tt.result.Severity, got, tt.want)
		}
	}
}

func TestFormatIndicator_NoColor_UnknownSeverity(t *testing.T) {
	r := CheckResult{Severity: Severity(99)}
	got := formatIndicator(r, false, lipgloss.Style{}, lipgloss.Style{}, lipgloss.Style{}, lipgloss.Style{})
	if got != "[????]" {
		t.Errorf("formatIndicator(unknown, false) = %q, want %q", got, "[????]")
	}
}

func TestFormatIndicator_Color_AllCases(t *testing.T) {
	// With hasColor=true, lipgloss renders styled strings.
	// We verify the output is non-empty and contains the expected symbols.
	var buf bytes.Buffer
	renderer := lipgloss.NewRenderer(&buf)
	pass := renderer.NewStyle()
	warn := renderer.NewStyle()
	fail := renderer.NewStyle()
	dim := renderer.NewStyle()

	tests := []struct {
		name   string
		result CheckResult
		want   string // expected substring
	}{
		{"pass", CheckResult{Severity: Pass}, "✅"},
		{"pass-optional", CheckResult{Severity: Pass, InstallHint: "hint"}, "⊘"},
		{"warn", CheckResult{Severity: Warn}, "⚠"},
		{"fail", CheckResult{Severity: Fail}, "❌"},
		{"unknown", CheckResult{Severity: Severity(99)}, "?"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatIndicator(tc.result, true, pass, warn, fail, dim)
			if !strings.Contains(got, tc.want) {
				t.Errorf("formatIndicator(%v, true) = %q, want to contain %q", tc.result.Severity, got, tc.want)
			}
		})
	}
}

func TestParseFrontmatter_NoDelimiter(t *testing.T) {
	_, err := parseFrontmatter([]byte("no frontmatter here"))
	if err == nil {
		t.Error("expected error for missing frontmatter")
	}
}

func TestParseFrontmatter_NoClosing(t *testing.T) {
	_, err := parseFrontmatter([]byte("---\nkey: value\nno closing"))
	if err == nil {
		t.Error("expected error for missing closing delimiter")
	}
}

func TestParseFrontmatter_InvalidYAML(t *testing.T) {
	_, err := parseFrontmatter([]byte("---\n: invalid: yaml: [[\n---\n"))
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestManagerDescription(t *testing.T) {
	tests := []struct {
		kind ManagerKind
		want string
	}{
		{ManagerGoenv, "Go version manager"},
		{ManagerPyenv, "Python version manager"},
		{ManagerNvm, "Node version manager"},
		{ManagerFnm, "Fast Node manager"},
		{ManagerMise, "Polyglot version manager"},
		{ManagerBun, "Bun JavaScript runtime"},
		{ManagerHomebrew, "Package manager"},
		{ManagerKind("custom"), "custom"},
	}
	for _, tt := range tests {
		got := managerDescription(tt.kind)
		if got != tt.want {
			t.Errorf("managerDescription(%q) = %q, want %q", tt.kind, got, tt.want)
		}
	}
}

func TestHomebrewInstallCmd(t *testing.T) {
	tests := []struct {
		tool string
		want string
	}{
		{"go", "brew install go"},
		{"opencode", "brew install anomalyco/tap/opencode"},
		{"gaze", "brew install unbound-force/tap/gaze"},
		{"dewey", "brew install unbound-force/tap/dewey"},
		{"node", "brew install node"},
		{"gh", "brew install gh"},
		{"replicator", "brew install unbound-force/tap/replicator"},
		{"custom", "brew install custom"},
	}
	for _, tt := range tests {
		got := homebrewInstallCmd(tt.tool)
		if got != tt.want {
			t.Errorf("homebrewInstallCmd(%q) = %q, want %q", tt.tool, got, tt.want)
		}
	}
}

func TestGenericInstallCmd(t *testing.T) {
	tests := []struct {
		tool string
	}{
		{"opencode"},
		{"gaze"},
		{"go"},
		{"node"},
		{"replicator"},
		{"gh"},
		{"unknown"},
	}
	for _, tt := range tests {
		got := genericInstallCmd(tt.tool)
		if got == "" {
			t.Errorf("genericInstallCmd(%q) returned empty string", tt.tool)
		}
	}
}

func TestToolCategory(t *testing.T) {
	tests := []struct {
		tool string
		want string
	}{
		{"go", "go"},
		{"node", "node"},
		{"npm", "node"},
		{"python", "python"},
		{"python3", "python"},
		{"gaze", "packages"},
	}
	for _, tt := range tests {
		got := toolCategory(tt.tool)
		if got != tt.want {
			t.Errorf("toolCategory(%q) = %q, want %q", tt.tool, got, tt.want)
		}
	}
}

func TestManagerInstallCmd(t *testing.T) {
	tests := []struct {
		tool    string
		manager ManagerKind
		want    string
	}{
		{"go", ManagerGoenv, "goenv install 1.24.3 && goenv global 1.24.3"},
		{"node", ManagerNvm, "nvm install 22"},
		{"node", ManagerFnm, "fnm install 22"},
		{"go", ManagerMise, "mise install go@1.24"},
		{"node", ManagerMise, "mise install node@22"},
		{"replicator", ManagerHomebrew, "brew install unbound-force/tap/replicator"},
	}
	for _, tt := range tests {
		got := managerInstallCmd(tt.tool, tt.manager)
		if got != tt.want {
			t.Errorf("managerInstallCmd(%q, %q) = %q, want %q", tt.tool, tt.manager, got, tt.want)
		}
	}
}

func TestCheckCoreTools_GoVersionTooOld(t *testing.T) {
	opts := &Options{
		TargetDir: t.TempDir(),
		LookPath: stubLookPath(map[string]string{
			"go": "/usr/local/go/bin/go",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version": "go version go1.22.5 darwin/arm64",
			},
			nil,
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     stubReadFile(nil),
	}

	env := DetectedEnvironment{Managers: []ManagerInfo{}}
	group := checkCoreTools(opts, env)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	r := results["go"]
	if r.Severity != Fail {
		t.Errorf("go 1.22 should fail version check, got severity=%v", r.Severity)
	}
	if !strings.Contains(r.Message, "requires >= 1.24") {
		t.Errorf("message = %q, want 'requires >= 1.24'", r.Message)
	}
}

func TestCheckCoreTools_GoExecFails(t *testing.T) {
	opts := &Options{
		TargetDir: t.TempDir(),
		LookPath: stubLookPath(map[string]string{
			"go": "/usr/local/go/bin/go",
		}),
		ExecCmd: stubExecCmd(
			nil,
			map[string]error{"go version": fmt.Errorf("exec failed")},
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     stubReadFile(nil),
	}

	env := DetectedEnvironment{Managers: []ManagerInfo{}}
	group := checkCoreTools(opts, env)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	r := results["go"]
	if r.Severity != Warn {
		t.Errorf("go exec failure should warn, got severity=%v", r.Severity)
	}
	if !strings.Contains(r.Message, "could not be verified") {
		t.Errorf("message = %q, want 'could not be verified'", r.Message)
	}
}

func TestValidateAgents_ReadError(t *testing.T) {
	dir := t.TempDir()
	// Create agents dir with a file that can't be read (simulate via ReadFile stub).
	agentDir := filepath.Join(dir, ".opencode", "agents")
	createFile(t, dir, ".opencode/agents/test.md", "---\ndescription: test\n---\n# Agent")

	opts := &Options{
		TargetDir: dir,
		ReadFile: func(path string) ([]byte, error) {
			return nil, fmt.Errorf("permission denied")
		},
	}

	result := validateAgents(agentDir, opts)
	if result.Severity != Warn {
		t.Errorf("read error should produce Warn, got %v", result.Severity)
	}
}

func TestValidateSkills_NoSkillFile(t *testing.T) {
	dir := t.TempDir()
	// Create skill directory without SKILL.md.
	if err := os.MkdirAll(filepath.Join(dir, ".opencode", "skill", "empty-skill"), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	results := validateSkills(filepath.Join(dir, ".opencode", "skill"), opts)
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if results[0].Severity != Warn {
		t.Errorf("missing SKILL.md should produce Warn, got %v", results[0].Severity)
	}
}

func TestValidateSkills_InvalidFrontmatter(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".opencode/skill/bad-skill/SKILL.md", "---\n: invalid: yaml\n---\n# Skill")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	results := validateSkills(filepath.Join(dir, ".opencode", "skill"), opts)
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if results[0].Severity != Warn {
		t.Errorf("invalid frontmatter should produce Warn, got %v", results[0].Severity)
	}
}

func TestValidateSkills_MissingFields(t *testing.T) {
	dir := t.TempDir()
	// Skill with no name or description.
	createFile(t, dir, ".opencode/skill/no-fields/SKILL.md", "---\ntitle: something\n---\n# Skill")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	results := validateSkills(filepath.Join(dir, ".opencode", "skill"), opts)
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if results[0].Severity != Warn {
		t.Errorf("missing fields should produce Warn, got %v", results[0].Severity)
	}
	if !strings.Contains(results[0].Message, "missing name") {
		t.Errorf("message = %q, want 'missing name'", results[0].Message)
	}
}

func TestValidateSkills_InvalidNamePattern(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".opencode/skill/Bad_Name/SKILL.md", "---\nname: Bad_Name\ndescription: test\n---\n# Skill")

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	results := validateSkills(filepath.Join(dir, ".opencode", "skill"), opts)
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	if !strings.Contains(results[0].Message, "does not match") {
		t.Errorf("message = %q, want pattern mismatch", results[0].Message)
	}
}

func TestCheckMCPConfig_MissingServerBinary(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "opencode.json", `{
  "mcpServers": {
    "test-server": {
      "command": "missing-binary",
      "args": []
    }
  }
}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)

	found := false
	for _, r := range group.Results {
		if r.Name == "test-server" {
			found = true
			if r.Severity != Warn {
				t.Errorf("missing binary should produce Warn, got %v", r.Severity)
			}
		}
	}
	if !found {
		t.Error("test-server result not found")
	}
}

// --- Dewey Knowledge Layer tests ---

func TestCheckDewey_AllPresent(t *testing.T) {
	dir := t.TempDir()
	// Create .uf/dewey/ workspace directory.
	if err := os.MkdirAll(filepath.Join(dir, ".uf", "dewey"), 0755); err != nil {
		t.Fatalf("mkdir .uf/dewey: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"ollama list": "NAME                    ID              SIZE      MODIFIED\ngranite-embedding:30m   abc123          63 MB     2 days ago\n",
			},
			nil,
		),
		ReadFile:   os.ReadFile,
		EmbedCheck: func(model string) error { return nil },
	}

	group := checkDewey(opts)

	if group.Name != "Dewey Knowledge Layer" {
		t.Errorf("group name = %q, want Dewey Knowledge Layer", group.Name)
	}

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	if r := results["dewey binary"]; r.Severity != Pass {
		t.Errorf("dewey binary severity = %v, want Pass", r.Severity)
	}
	if r := results["embedding model"]; r.Severity != Pass {
		t.Errorf("embedding model severity = %v, want Pass", r.Severity)
	}
	if r := results["embedding capability"]; r.Severity != Pass {
		t.Errorf("embedding capability severity = %v, want Pass", r.Severity)
	}
	if r := results["workspace"]; r.Severity != Pass {
		t.Errorf("workspace severity = %v, want Pass", r.Severity)
	}
}

func TestCheckDewey_BinaryMissing(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir:  dir,
		LookPath:   stubLookPathSimple(map[string]bool{}),
		ExecCmd:    stubExecCmd(nil, nil),
		ReadFile:   os.ReadFile,
		EmbedCheck: func(model string) error { return nil },
	}

	group := checkDewey(opts)

	if len(group.Results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(group.Results))
	}

	// Binary not found -- severity MUST be Pass (Dewey is optional per Constitution Principle II).
	r := group.Results[0]
	if r.Name != "dewey binary" {
		t.Errorf("first result name = %q, want dewey binary", r.Name)
	}
	if r.Severity != Pass {
		t.Errorf("dewey binary severity = %v, want Pass (optional tool)", r.Severity)
	}
	if !strings.Contains(r.InstallHint, "brew install unbound-force/tap/dewey") {
		t.Errorf("install hint = %q, want brew install command", r.InstallHint)
	}

	// Remaining checks skipped -- severity MUST be Pass (skipped, not failed).
	if !strings.Contains(group.Results[1].Message, "skipped") {
		t.Errorf("embedding model should be skipped, got %q", group.Results[1].Message)
	}
	if group.Results[1].Severity != Pass {
		t.Errorf("embedding model severity = %v, want Pass (skipped)", group.Results[1].Severity)
	}
	if !strings.Contains(group.Results[2].Message, "skipped") {
		t.Errorf("embedding capability should be skipped, got %q", group.Results[2].Message)
	}
	if group.Results[2].Severity != Pass {
		t.Errorf("embedding capability severity = %v, want Pass (skipped)", group.Results[2].Severity)
	}
	if !strings.Contains(group.Results[3].Message, "skipped") {
		t.Errorf("workspace should be skipped, got %q", group.Results[3].Message)
	}
	if group.Results[3].Severity != Pass {
		t.Errorf("workspace severity = %v, want Pass (skipped)", group.Results[3].Severity)
	}
}

func TestCheckDewey_ModelMissing(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"ollama list": "NAME                    ID              SIZE      MODIFIED\nllama3:latest           abc123          4.7 GB    1 day ago\n",
			},
			nil,
		),
		ReadFile:   os.ReadFile,
		EmbedCheck: func(model string) error { return nil },
	}

	group := checkDewey(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	if r := results["embedding model"]; r.Severity != Warn {
		t.Errorf("embedding model severity = %v, want Warn", r.Severity)
	}
	if r := results["embedding model"]; !strings.Contains(r.Message, "graph-only") {
		t.Errorf("embedding model message = %q, want 'graph-only'", r.Message)
	}
}

func TestCheckDewey_WorkspaceMissing(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"ollama list": "NAME                    ID              SIZE      MODIFIED\ngranite-embedding:30m   abc123          63 MB     2 days ago\n",
			},
			nil,
		),
		ReadFile:   os.ReadFile,
		EmbedCheck: func(model string) error { return nil },
	}

	group := checkDewey(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	if r := results["workspace"]; r.Severity != Warn {
		t.Errorf("workspace severity = %v, want Warn", r.Severity)
	}
	if r := results["workspace"]; !strings.Contains(r.InstallHint, "dewey init") {
		t.Errorf("workspace hint = %q, want 'dewey init'", r.InstallHint)
	}
}

func TestCheckDewey_OllamaNotAvailable(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			nil,
			map[string]error{"ollama list": fmt.Errorf("ollama not found")},
		),
		ReadFile:   os.ReadFile,
		EmbedCheck: func(model string) error { return fmt.Errorf("connection refused") },
	}

	group := checkDewey(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	// Embedding model check should warn when ollama is unavailable.
	if r := results["embedding model"]; r.Severity != Warn {
		t.Errorf("embedding model severity = %v, want Warn", r.Severity)
	}
	if r := results["embedding model"]; !strings.Contains(r.Message, "not available") {
		t.Errorf("embedding model message = %q, want 'not available'", r.Message)
	}
}

func TestValidateAgents_NoAgents(t *testing.T) {
	dir := t.TempDir()
	agentDir := filepath.Join(dir, ".opencode", "agents")
	// Don't create the directory.

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	result := validateAgents(agentDir, opts)
	if result.Severity != Warn {
		t.Errorf("no agents dir should produce Warn, got %v", result.Severity)
	}
}

func TestValidateAgents_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	agentDir := filepath.Join(dir, ".opencode", "agents")
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	result := validateAgents(agentDir, opts)
	if result.Severity != Warn {
		t.Errorf("empty agents dir should produce Warn, got %v", result.Severity)
	}
}

func TestCheckReplicator_DoctorFails(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"replicator": "/usr/local/bin/replicator"}),
		ExecCmd: stubExecCmd(
			map[string]string{"replicator doctor": "✗ Not configured\n"},
			map[string]error{"replicator doctor": fmt.Errorf("exit status 1")},
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{"replicator doctor": "✗ Not configured\n"},
			map[string]error{"replicator doctor": fmt.Errorf("exit status 1")},
		),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	group := checkReplicator(opts)

	for _, r := range group.Results {
		if r.Name == "replicator doctor" {
			if r.Severity != Warn {
				t.Errorf("replicator doctor severity = %v, want Warn", r.Severity)
			}
			if !strings.Contains(r.InstallHint, "uf setup") {
				t.Errorf("install hint = %q, want 'uf setup'", r.InstallHint)
			}
			if !strings.Contains(group.Embed, "Not configured") {
				t.Error("embed should contain replicator doctor output")
			}
			return
		}
	}
	t.Error("replicator doctor result not found")
}

func TestCheckMCPConfig_NoFile(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)
	if len(group.Results) == 0 {
		t.Fatal("expected at least one result")
	}
	if group.Results[0].Severity != Warn {
		t.Errorf("missing opencode.json should produce Warn, got %v", group.Results[0].Severity)
	}
}

func TestFormatJSON_EmptyReport(t *testing.T) {
	report := &Report{
		Environment: DetectedEnvironment{
			Managers: []ManagerInfo{},
			Platform: "darwin/arm64",
		},
		Groups:  []CheckGroup{},
		Summary: Summary{},
	}

	var buf bytes.Buffer
	if err := FormatJSON(report, &buf); err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}

	// Verify valid JSON.
	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Verify groups is empty array, not null.
	output := buf.String()
	if strings.Contains(output, `"groups": null`) {
		t.Error("groups should be empty array, not null")
	}

	// Verify summary all zeros.
	summaryRaw, ok := parsed["summary"]
	if !ok {
		t.Fatal("missing summary field")
	}
	summary, ok := summaryRaw.(map[string]interface{})
	if !ok {
		t.Fatal("summary is not an object")
	}
	for _, key := range []string{"total", "passed", "warned", "failed"} {
		val, exists := summary[key]
		if !exists {
			t.Errorf("missing summary.%s", key)
			continue
		}
		num, numOK := val.(float64)
		if !numOK {
			t.Errorf("summary.%s is not a number", key)
			continue
		}
		if num != 0 {
			t.Errorf("summary.%s = %v, want 0", key, num)
		}
	}
}

// --- Ollama check tests ---

func TestCheckOllama_InstalledWithModel(t *testing.T) {
	dir := t.TempDir()

	ollamaListOutput := "NAME                    ID              SIZE    MODIFIED\ngranite-embedding:30m    abc123  63 MB   2 days ago\nllama3:latest            def456  4.7 GB  1 week ago\n"

	opts := &Options{
		TargetDir: dir,
		LookPath: stubLookPath(map[string]string{
			"go":       "/usr/local/bin/go",
			"opencode": "/usr/local/bin/opencode",
			"ollama":   "/usr/local/bin/ollama",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version":  "go version go1.24.3 darwin/arm64",
				"ollama list": ollamaListOutput,
			},
			nil,
		),
		RuntimeProbe: stubRuntimeProbeV1(),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	env := DetectEnvironment(opts)
	group := checkCoreTools(opts, env)

	// Find ollama result.
	for _, r := range group.Results {
		if r.Name == "ollama" {
			if r.Severity != Pass {
				t.Errorf("ollama severity = %v, want Pass", r.Severity)
			}
			if !strings.Contains(r.Message, "granite-embedding:30m model ready") {
				t.Errorf("ollama message = %q, want 'granite-embedding:30m model ready'", r.Message)
			}
			return
		}
	}
	t.Error("ollama result not found in Core Tools")
}

func TestCheckOllama_InstalledWithoutModel(t *testing.T) {
	dir := t.TempDir()

	ollamaListOutput := "NAME             ID       SIZE    MODIFIED\nllama3:latest    def456   4.7 GB  1 week ago\n"

	opts := &Options{
		TargetDir: dir,
		LookPath: stubLookPath(map[string]string{
			"go":       "/usr/local/bin/go",
			"opencode": "/usr/local/bin/opencode",
			"ollama":   "/usr/local/bin/ollama",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version":  "go version go1.24.3 darwin/arm64",
				"ollama list": ollamaListOutput,
			},
			nil,
		),
		RuntimeProbe: stubRuntimeProbeV1(),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	env := DetectEnvironment(opts)
	group := checkCoreTools(opts, env)

	for _, r := range group.Results {
		if r.Name == "ollama" {
			if r.Severity != Pass {
				t.Errorf("ollama severity = %v, want Pass", r.Severity)
			}
			if r.InstallHint != "ollama pull granite-embedding:30m" {
				t.Errorf("ollama install hint = %q, want 'ollama pull granite-embedding:30m'", r.InstallHint)
			}
			return
		}
	}
	t.Error("ollama result not found in Core Tools")
}

func TestCheckOllama_NotInstalled(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		LookPath: stubLookPath(map[string]string{
			"go":       "/usr/local/go/bin/go",
			"opencode": "/usr/local/bin/opencode",
		}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"go version": "go version go1.24.3 darwin/arm64",
			},
			nil,
		),
		RuntimeProbe: stubRuntimeProbeV1(),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	env := DetectEnvironment(opts)
	group := checkCoreTools(opts, env)

	for _, r := range group.Results {
		if r.Name == "ollama" {
			if r.Severity != Pass {
				t.Errorf("ollama severity = %v, want Pass (informational)", r.Severity)
			}
			if r.InstallHint == "" {
				t.Error("expected install hint when ollama not found")
			}
			return
		}
	}
	t.Error("ollama result not found in Core Tools")
}

// TestDoctorHints_NoBareUnboundReferences is a regression guard
// for FR-006: all doctor InstallHint fields must reference `uf`
// or `unbound-force`, not bare `unbound `.
func TestDoctorHints_NoBareUnboundReferences(t *testing.T) {
	report, err := runMinimalDoctor(t)
	if (err != nil) != (report.Summary.Failed > 0) {
		t.Errorf("Run error = %v with %d failed check(s), want an error exactly when a check fails", err, report.Summary.Failed)
	}

	// Check all InstallHint fields across all groups.
	for _, g := range report.Groups {
		for _, r := range g.Results {
			if r.InstallHint == "" {
				continue
			}
			hint := r.InstallHint

			// Check for bare "unbound " that is NOT "unbound-force" (FR-006).
			// Remove all "unbound-force" occurrences to isolate bare "unbound ".
			cleaned := strings.ReplaceAll(hint, "unbound-force", "")
			if strings.Contains(cleaned, "unbound ") || strings.Contains(cleaned, "unbound\t") {
				t.Errorf("InstallHint for %q contains bare 'unbound' reference: %q (FR-006 violation)",
					r.Name, r.InstallHint)
			}

			// Check for /uf. slash command patterns (tool-specific references).
			if strings.Contains(hint, "/uf.") {
				t.Errorf("InstallHint for %q contains /uf. slash command reference: %q",
					r.Name, r.InstallHint)
			}

			// Check for OpenCode-specific references.
			if strings.Contains(hint, "OpenCode") || strings.Contains(hint, "opencode") {
				t.Errorf("InstallHint for %q contains OpenCode-specific reference: %q",
					r.Name, r.InstallHint)
			}
		}
	}
}

// --- OpenCode major reporting tests (SC-FR-030) ---

func TestCheckOpenCodeMajor_ReportsInstalledMajorAndVersion(t *testing.T) {
	tests := []struct {
		name            string
		probe           func(func(string) (string, error), time.Duration) (runtimeversion.Result, error)
		wantMajor       string
		wantVersion     string
		wantMessagePart string
	}{
		{
			name:            "v1 runtime",
			probe:           stubRuntimeProbeV1(),
			wantMajor:       "1",
			wantVersion:     "1.19.6",
			wantMessagePart: "v1 (1.19.6)",
		},
		{
			name:            "v2 runtime",
			probe:           stubRuntimeProbeV2(),
			wantMajor:       "2",
			wantVersion:     "2.6.6",
			wantMessagePart: "v2 (2.6.6)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture the timeout the check hands the probe: an unset
			// configured bound must pass the helper's 5s default
			// through unchanged (SC-FR-025).
			var gotTimeout time.Duration
			opts := &Options{
				LookPath: stubLookPath(map[string]string{"opencode": "/usr/local/bin/opencode"}),
				RuntimeProbe: func(lp func(string) (string, error), d time.Duration) (runtimeversion.Result, error) {
					gotTimeout = d
					return tt.probe(lp, d)
				},
			}
			base := CheckResult{
				Name:     "opencode",
				Severity: Pass,
				Message:  "installed",
				Detail:   "/usr/local/bin/opencode",
			}

			result := checkOpenCodeMajor(opts, base)

			if result.Severity != Pass {
				t.Errorf("severity = %v, want Pass: a reported major is never a gate", result.Severity)
			}
			if result.InstalledMajor != tt.wantMajor {
				t.Errorf("InstalledMajor = %q, want %q", result.InstalledMajor, tt.wantMajor)
			}
			if result.InstalledVersion != tt.wantVersion {
				t.Errorf("InstalledVersion = %q, want %q", result.InstalledVersion, tt.wantVersion)
			}
			if !strings.Contains(result.Message, tt.wantMessagePart) {
				t.Errorf("message = %q, want it to contain %q", result.Message, tt.wantMessagePart)
			}
			if gotTimeout != runtimeversion.DefaultTimeout {
				t.Errorf("probe timeout = %v, want the %v default", gotTimeout, runtimeversion.DefaultTimeout)
			}
		})
	}
}

func TestCheckOpenCodeMajor_ProbeFailureWarnsWithoutFields(t *testing.T) {
	probeErr := errors.New("probe refused")
	opts := &Options{
		LookPath: stubLookPath(map[string]string{"opencode": "/usr/local/bin/opencode"}),
		RuntimeProbe: func(func(string) (string, error), time.Duration) (runtimeversion.Result, error) {
			return runtimeversion.Result{}, probeErr
		},
	}
	base := CheckResult{
		Name:     "opencode",
		Severity: Pass,
		Message:  "installed via mise",
		Detail:   "/usr/local/bin/opencode",
	}

	result := checkOpenCodeMajor(opts, base)

	if result.Severity != Warn {
		t.Errorf("severity = %v, want Warn", result.Severity)
	}
	if !strings.Contains(result.Message, "major could not be verified") {
		t.Errorf("message = %q, want it to contain %q", result.Message, "major could not be verified")
	}
	if !strings.Contains(result.Message, probeErr.Error()) {
		t.Errorf("message = %q, want it to contain the probe error %q", result.Message, probeErr.Error())
	}
	// An unverifiable major must not leak guessed named fields.
	if result.InstalledMajor != "" {
		t.Errorf("InstalledMajor = %q, want empty on probe failure", result.InstalledMajor)
	}
	if result.InstalledVersion != "" {
		t.Errorf("InstalledVersion = %q, want empty on probe failure", result.InstalledVersion)
	}
}

func TestCheckOpenCodeMajor_InvalidConfiguredTimeoutFails(t *testing.T) {
	tests := []struct {
		name       string
		configured string
	}{
		{name: "above range", configured: "70"},
		{name: "non-numeric", configured: "fast"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probeCalls := 0
			opts := &Options{
				ProbeTimeoutSeconds: tt.configured,
				RuntimeProbe: func(func(string) (string, error), time.Duration) (runtimeversion.Result, error) {
					probeCalls++
					return runtimeversion.Result{Major: runtimeversion.MajorV2}, nil
				},
			}
			base := CheckResult{
				Name:     "opencode",
				Severity: Pass,
				Message:  "installed",
				Detail:   "/usr/local/bin/opencode",
			}

			result := checkOpenCodeMajor(opts, base)

			if result.Severity != Fail {
				t.Errorf("severity = %v, want Fail", result.Severity)
			}
			if !strings.Contains(result.Message, tt.configured) {
				t.Errorf("message = %q, want it to name the configured value %q", result.Message, tt.configured)
			}
			if !strings.Contains(result.Message, "1 to 60 seconds") {
				t.Errorf("message = %q, want it to state the accepted bounds", result.Message)
			}
			// Fail fast: the probe must never run on an invalid bound.
			if probeCalls != 0 {
				t.Errorf("probe ran %d time(s), want 0", probeCalls)
			}
			if result.InstalledMajor != "" || result.InstalledVersion != "" {
				t.Errorf("named fields = (%q, %q), want empty on invalid timeout", result.InstalledMajor, result.InstalledVersion)
			}
		})
	}
}

func TestCheckOpenCodeMajor_MissingBinarySkipsProbe(t *testing.T) {
	probeCalls := 0
	opts := &Options{
		TargetDir: t.TempDir(),
		LookPath:  stubLookPathSimple(map[string]bool{}),
		ExecCmd:   stubExecCmd(nil, nil),
		RuntimeProbe: func(func(string) (string, error), time.Duration) (runtimeversion.Result, error) {
			probeCalls++
			return runtimeversion.Result{Major: runtimeversion.MajorV2}, nil
		},
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	env := DetectEnvironment(opts)
	group := checkCoreTools(opts, env)

	var oc *CheckResult
	for i := range group.Results {
		if group.Results[i].Name == "opencode" {
			oc = &group.Results[i]
		}
	}
	if oc == nil {
		t.Fatal("opencode result not found in Core Tools")
	}
	if oc.Severity != Fail {
		t.Errorf("severity = %v, want Fail", oc.Severity)
	}
	if oc.Message != "not found" {
		t.Errorf("message = %q, want %q", oc.Message, "not found")
	}
	if oc.InstalledMajor != "" || oc.InstalledVersion != "" {
		t.Errorf("named fields = (%q, %q), want empty: a missing binary reports no major", oc.InstalledMajor, oc.InstalledVersion)
	}
	if probeCalls != 0 {
		t.Errorf("probe ran %d time(s), want 0", probeCalls)
	}
}

func TestCheckOpenCodeMajor_JSONNamedFields(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPath(map[string]string{"opencode": "/usr/local/bin/opencode"}),
		ExecCmd:      stubExecCmd(nil, nil),
		RuntimeProbe: stubRuntimeProbeV2(),
	}
	base := CheckResult{
		Name:     "opencode",
		Severity: Pass,
		Message:  "installed",
		Detail:   "/usr/local/bin/opencode",
	}
	group := CheckGroup{Name: "Core Tools", Results: []CheckResult{checkOpenCodeMajor(opts, base)}}

	// Serialize exactly as `uf doctor --format json` does.
	report := &Report{
		Environment: DetectedEnvironment{Managers: []ManagerInfo{}, Platform: "test"},
		Groups:      []CheckGroup{group},
		Summary:     computeSummary([]CheckGroup{group}),
	}
	var buf bytes.Buffer
	if err := FormatJSON(report, &buf); err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}

	// The named fields are the machine contract (SC-FR-030): assert
	// them on the raw payload, not only via struct round-trip.
	for _, want := range []string{`"installed_major": "2"`, `"installed_version": "2.6.6"`} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("JSON payload missing %s: %s", want, buf.String())
		}
	}

	// Parse the serialized output back and locate the result by walking
	// group name then result name — the lookup path a JSON consumer
	// keys on.
	var parsed Report
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	var oc *CheckResult
	coreGroupFound := false
	for i := range parsed.Groups {
		if parsed.Groups[i].Name != "Core Tools" {
			continue
		}
		coreGroupFound = true
		for j := range parsed.Groups[i].Results {
			if parsed.Groups[i].Results[j].Name == "opencode" {
				oc = &parsed.Groups[i].Results[j]
			}
		}
	}
	if !coreGroupFound {
		t.Fatal("Core Tools group not found in serialized JSON output")
	}
	if oc == nil {
		t.Fatal("opencode result not found in serialized Core Tools group results")
	}
	if oc.InstalledMajor != "2" {
		t.Errorf("installed_major = %q, want %q", oc.InstalledMajor, "2")
	}
	if oc.InstalledVersion != "2.6.6" {
		t.Errorf("installed_version = %q, want %q", oc.InstalledVersion, "2.6.6")
	}
}

func TestCheckOpenCodeMajor_TextOutputStatesMajor(t *testing.T) {
	opts := &Options{
		LookPath:     stubLookPath(map[string]string{"opencode": "/usr/local/bin/opencode"}),
		RuntimeProbe: stubRuntimeProbeV2(),
	}
	base := CheckResult{
		Name:     "opencode",
		Severity: Pass,
		Message:  "installed",
		Detail:   "/usr/local/bin/opencode",
	}
	group := CheckGroup{Name: "Core Tools", Results: []CheckResult{checkOpenCodeMajor(opts, base)}}
	report := &Report{
		Environment: DetectedEnvironment{Managers: []ManagerInfo{}, Platform: "test"},
		Groups:      []CheckGroup{group},
		Summary:     computeSummary([]CheckGroup{group}),
	}

	var buf bytes.Buffer
	if err := FormatText(report, &buf); err != nil {
		t.Fatalf("FormatText: %v", err)
	}

	// SC-FR-030: the text output states which major is installed.
	if !strings.Contains(buf.String(), "v2 (2.6.6)") {
		t.Errorf("text output = %q, want it to state %q", buf.String(), "v2 (2.6.6)")
	}
}

// --- MCP Config key and command format tests (Spec 017) ---

func TestCheckMCPConfig_McpKey(t *testing.T) {
	dir := t.TempDir()

	// Uses canonical "mcp" key with array-style command.
	createFile(t, dir, "opencode.json", `{
  "mcp": {
    "dewey": {
      "type": "local",
      "command": ["dewey", "serve", "--vault", "."],
      "enabled": true
    }
  }
}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{"dewey": true}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	if r := results["opencode.json"]; r.Severity != Pass {
		t.Errorf("opencode.json severity = %v, want Pass", r.Severity)
	}
	if r, ok := results["dewey"]; !ok {
		t.Error("dewey result not found")
	} else if r.Severity != Pass {
		t.Errorf("dewey severity = %v, want Pass", r.Severity)
	}
}

func TestCheckMCPConfig_McpServersKey(t *testing.T) {
	dir := t.TempDir()

	// Uses legacy "mcpServers" key.
	createFile(t, dir, "opencode.json", `{
  "mcpServers": {
    "dewey": {
      "command": "dewey",
      "args": ["serve", "--vault", "."]
    }
  }
}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{"dewey": true}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	if r, ok := results["dewey"]; !ok {
		t.Error("dewey result not found — legacy mcpServers fallback failed")
	} else if r.Severity != Pass {
		t.Errorf("dewey severity = %v, want Pass", r.Severity)
	}
}

func TestCheckMCPConfig_ArrayCommand(t *testing.T) {
	dir := t.TempDir()

	createFile(t, dir, "opencode.json", `{
  "mcp": {
    "dewey": {
      "type": "local",
      "command": ["dewey", "serve", "--vault", "."],
      "enabled": true
    }
  }
}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{"dewey": true}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)

	// Verify dewey binary was extracted from array command.
	found := false
	for _, r := range group.Results {
		if r.Name == "dewey" && r.Severity == Pass {
			found = true
			if !strings.Contains(r.Message, "dewey binary found") {
				t.Errorf("message = %q, want 'dewey binary found'", r.Message)
			}
		}
	}
	if !found {
		t.Error("dewey result not found with Pass severity")
	}
}

// --- Phase 3: User Story 1 — Embedding Capability tests (T009-T012) ---

func TestCheckDewey_EmbeddingCapability_Pass(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".dewey"), 0755); err != nil {
		t.Fatalf("mkdir .dewey: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"ollama list": "NAME\ngranite-embedding:30m   abc123   63 MB\n",
			},
			nil,
		),
		ReadFile: os.ReadFile,
		// Mock EmbedCheck returning nil (success).
		EmbedCheck: func(model string) error { return nil },
	}

	group := checkDewey(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	r, ok := results["embedding capability"]
	if !ok {
		t.Fatal("embedding capability check not found in results")
	}
	if r.Severity != Pass {
		t.Errorf("embedding capability severity = %v, want Pass", r.Severity)
	}
	if !strings.Contains(r.Message, "granite-embedding:30m") {
		t.Errorf("embedding capability message = %q, want model name", r.Message)
	}

	// Verify JSON output includes the check (FR-007).
	var buf bytes.Buffer
	report := &Report{
		Environment: DetectedEnvironment{Managers: []ManagerInfo{}, Platform: "test"},
		Groups:      []CheckGroup{group},
		Summary:     computeSummary([]CheckGroup{group}),
	}
	if err := FormatJSON(report, &buf); err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}
	jsonOut := buf.String()
	if !strings.Contains(jsonOut, `"embedding capability"`) {
		t.Error("JSON output should contain embedding capability check")
	}
}

func TestCheckDewey_EmbeddingCapability_Fail(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".dewey"), 0755); err != nil {
		t.Fatalf("mkdir .dewey: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"ollama list": "NAME\ngranite-embedding:30m   abc123   63 MB\n",
			},
			nil,
		),
		ReadFile: os.ReadFile,
		// Mock EmbedCheck returning an error.
		EmbedCheck: func(model string) error {
			return fmt.Errorf("embed request returned status 500")
		},
	}

	group := checkDewey(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	r, ok := results["embedding capability"]
	if !ok {
		t.Fatal("embedding capability check not found in results")
	}
	if r.Severity != Warn {
		t.Errorf("embedding capability severity = %v, want Warn", r.Severity)
	}
	if r.InstallHint == "" {
		t.Error("embedding capability should have actionable install hint")
	}
}

func TestCheckDewey_EmbeddingCapability_Skip(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir:  dir,
		LookPath:   stubLookPathSimple(map[string]bool{}), // dewey not found
		ExecCmd:    stubExecCmd(nil, nil),
		ReadFile:   os.ReadFile,
		EmbedCheck: func(model string) error { return nil },
	}

	group := checkDewey(opts)

	// Find embedding capability in skip results.
	found := false
	for _, r := range group.Results {
		if r.Name == "embedding capability" {
			found = true
			if !strings.Contains(r.Message, "skipped: dewey not installed") {
				t.Errorf("embedding capability message = %q, want 'skipped: dewey not installed'", r.Message)
			}
			if r.Severity != Pass {
				t.Errorf("embedding capability severity = %v, want Pass (skipped)", r.Severity)
			}
		}
	}
	if !found {
		t.Error("embedding capability skip result not found")
	}
}

func TestCheckDewey_EmbeddingCapability_ConnectionRefused(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".dewey"), 0755); err != nil {
		t.Fatalf("mkdir .dewey: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"ollama list": "NAME\ngranite-embedding:30m   abc123   63 MB\n",
			},
			nil,
		),
		ReadFile: os.ReadFile,
		// Mock EmbedCheck returning connection refused error.
		EmbedCheck: func(model string) error {
			return fmt.Errorf("embed request failed: dial tcp 127.0.0.1:11434: connection refused")
		},
	}

	group := checkDewey(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	r, ok := results["embedding capability"]
	if !ok {
		t.Fatal("embedding capability check not found in results")
	}
	if r.Severity != Warn {
		t.Errorf("embedding capability severity = %v, want Warn", r.Severity)
	}
	if !strings.Contains(r.InstallHint, "ollama serve") {
		t.Errorf("install hint = %q, want 'ollama serve'", r.InstallHint)
	}
}

// --- Phase 5: User Story 3 — Ollama Demotion test (T031) ---

func TestCheckDewey_OllamaDemotion(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".dewey"), 0755); err != nil {
		t.Fatalf("mkdir .dewey: %v", err)
	}

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"ollama list": "NAME\ngranite-embedding:30m   abc123   63 MB\n",
			},
			nil,
		),
		ReadFile:   os.ReadFile,
		EmbedCheck: func(model string) error { return nil },
	}

	group := checkDewey(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	r, ok := results["embedding model"]
	if !ok {
		t.Fatal("embedding model check not found in results")
	}
	if !strings.Contains(r.Message, "(Dewey manages Ollama lifecycle)") {
		t.Errorf("embedding model message = %q, want '(Dewey manages Ollama lifecycle)' annotation", r.Message)
	}

	// Verify annotation appears in JSON output (FR-007 / T033).
	var buf bytes.Buffer
	report := &Report{
		Environment: DetectedEnvironment{Managers: []ManagerInfo{}, Platform: "test"},
		Groups:      []CheckGroup{group},
		Summary:     computeSummary([]CheckGroup{group}),
	}
	if err := FormatJSON(report, &buf); err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}
	jsonOut := buf.String()
	if !strings.Contains(jsonOut, "Dewey manages Ollama lifecycle") {
		t.Error("JSON output should contain Ollama demotion annotation")
	}
}

func TestCheckMCPConfig_StringCommand(t *testing.T) {
	dir := t.TempDir()

	// Uses string-style command (backward compat).
	createFile(t, dir, "opencode.json", `{
  "mcp": {
    "dewey": {
      "type": "local",
      "command": "dewey",
      "enabled": true
    }
  }
}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{"dewey": true}),
		ReadFile:  os.ReadFile,
	}

	group := checkMCPConfig(opts)

	found := false
	for _, r := range group.Results {
		if r.Name == "dewey" && r.Severity == Pass {
			found = true
		}
	}
	if !found {
		t.Error("dewey result not found — string command backward compat failed")
	}
}

// --- Config integration tests ---

func TestFilterSkippedChecks_SkipGroup(t *testing.T) {
	groups := []CheckGroup{
		{Name: "Core Tools", Results: []CheckResult{{Name: "go", Severity: Pass}}},
		{Name: "Configuration", Results: []CheckResult{{Name: "config", Severity: Pass}}},
	}
	filtered := filterSkippedChecks(groups, []string{"Configuration"})
	if len(filtered) != 1 {
		t.Fatalf("expected 1 group, got %d", len(filtered))
	}
	if filtered[0].Name != "Core Tools" {
		t.Errorf("expected Core Tools, got %s", filtered[0].Name)
	}
}

func TestFilterSkippedChecks_SkipIndividualResult(t *testing.T) {
	groups := []CheckGroup{
		{Name: "Core Tools", Results: []CheckResult{
			{Name: "go", Severity: Pass},
			{Name: "gaze", Severity: Warn},
		}},
	}
	filtered := filterSkippedChecks(groups, []string{"gaze"})
	if len(filtered) != 1 {
		t.Fatalf("expected 1 group, got %d", len(filtered))
	}
	if len(filtered[0].Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(filtered[0].Results))
	}
	for _, r := range filtered[0].Results {
		if r.Name == "gaze" {
			t.Error("gaze should have been filtered out")
		}
	}
}

func TestFilterSkippedChecks_CaseInsensitive(t *testing.T) {
	groups := []CheckGroup{
		{Name: "Core Tools", Results: []CheckResult{
			{Name: "go", Severity: Pass},
		}},
	}
	filtered := filterSkippedChecks(groups, []string{"core tools"})
	if len(filtered) != 0 {
		t.Errorf("expected 0 groups after case-insensitive skip, got %d", len(filtered))
	}
}

func TestFilterSkippedChecks_EmptySkipList(t *testing.T) {
	groups := []CheckGroup{
		{Name: "Core Tools", Results: []CheckResult{{Name: "go"}}},
	}
	filtered := filterSkippedChecks(groups, nil)
	if len(filtered) != 1 {
		t.Errorf("empty skip list should not filter anything, got %d groups", len(filtered))
	}
}

func TestToolSeverityOverride_Optional(t *testing.T) {
	dir := t.TempDir()
	opts := &Options{
		TargetDir:      dir,
		LookPath:       func(string) (string, error) { return "", fmt.Errorf("not found") },
		ExecCmd:        func(string, ...string) ([]byte, error) { return nil, nil },
		EvalSymlinks:   func(s string) (string, error) { return s, nil },
		Getenv:         func(string) string { return "" },
		ReadFile:       func(string) ([]byte, error) { return nil, os.ErrNotExist },
		ToolSeverities: map[string]string{"gaze": "optional"},
	}

	spec := toolSpec{name: "gaze", recommended: true}
	result := checkOneTool(spec, opts, DetectedEnvironment{})

	// With override to "optional", missing gaze should be Pass (info), not Warn.
	if result.Severity != Pass {
		t.Errorf("expected Pass (optional override), got %v", result.Severity)
	}
}

func TestToolSeverityOverride_Required(t *testing.T) {
	dir := t.TempDir()
	opts := &Options{
		TargetDir:      dir,
		LookPath:       func(string) (string, error) { return "", fmt.Errorf("not found") },
		ExecCmd:        func(string, ...string) ([]byte, error) { return nil, nil },
		EvalSymlinks:   func(s string) (string, error) { return s, nil },
		Getenv:         func(string) string { return "" },
		ReadFile:       func(string) ([]byte, error) { return nil, os.ErrNotExist },
		ToolSeverities: map[string]string{"gaze": "required"},
	}

	spec := toolSpec{name: "gaze", recommended: true}
	result := checkOneTool(spec, opts, DetectedEnvironment{})

	// With override to "required", missing gaze should be Fail, not Warn.
	if result.Severity != Fail {
		t.Errorf("expected Fail (required override), got %v", result.Severity)
	}
}

func TestToolSeverityOverride_NoOverride(t *testing.T) {
	dir := t.TempDir()
	opts := &Options{
		TargetDir:    dir,
		LookPath:     func(string) (string, error) { return "", fmt.Errorf("not found") },
		ExecCmd:      func(string, ...string) ([]byte, error) { return nil, nil },
		EvalSymlinks: func(s string) (string, error) { return s, nil },
		Getenv:       func(string) string { return "" },
		ReadFile:     func(string) ([]byte, error) { return nil, os.ErrNotExist },
	}

	spec := toolSpec{name: "gaze", recommended: true}
	result := checkOneTool(spec, opts, DetectedEnvironment{})

	// Without override, missing recommended tool should be Warn.
	if result.Severity != Warn {
		t.Errorf("expected Warn (no override), got %v", result.Severity)
	}
}

func TestCheckConfiguration_ConfigExists(t *testing.T) {
	dir := t.TempDir()
	ufDir := filepath.Join(dir, ".uf")
	if err := os.MkdirAll(ufDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ufDir, "config.yaml"), []byte("# test"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := &Options{
		TargetDir: dir,
		LookPath:  func(string) (string, error) { return "", fmt.Errorf("not found") },
		ReadFile:  os.ReadFile,
	}
	group := checkConfiguration(opts)

	found := false
	for _, r := range group.Results {
		if r.Name == ".uf/config.yaml" && r.Severity == Pass && strings.Contains(r.Message, "found") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected config.yaml found result, got %v", group.Results)
	}
}

func TestCheckConfiguration_SandboxYamlDeprecation(t *testing.T) {
	dir := t.TempDir()
	ufDir := filepath.Join(dir, ".uf")
	if err := os.MkdirAll(ufDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ufDir, "sandbox.yaml"), []byte("backend: podman"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := &Options{
		TargetDir: dir,
		LookPath:  func(string) (string, error) { return "", fmt.Errorf("not found") },
		ReadFile:  os.ReadFile,
	}
	group := checkConfiguration(opts)

	found := false
	for _, r := range group.Results {
		if r.Name == ".uf/sandbox.yaml" && r.Severity == Warn {
			found = true
		}
	}
	if !found {
		t.Errorf("expected sandbox.yaml deprecation warning, got %v", group.Results)
	}
}

// --- Agent Context check group tests ---

// completeAGENTSmd returns AGENTS.md content with all Tier 1
// sections and a constitution reference.
func completeAGENTSmd() string {
	return `# AGENTS.md

## Project Overview

This is a test project.

## Build & Test Commands

` + "```" + `bash
make build
make test
` + "```" + `

## Project Structure

` + "```" + `text
project/
├── cmd/
├── internal/
` + "```" + `

## Code Conventions

- Use gofmt
- Error wrapping with fmt.Errorf

## Active Technologies

- Go 1.24+
- Cobra CLI

## Architecture

Options/Result pattern.

## Testing Conventions

Standard library testing only.

## Git & Workflow

Conventional commits, feature branches.

## Behavioral Constraints

Never modify coverage thresholds.

### Branch Protection

Agents MUST NOT commit directly to main.

## Constitution (Highest Authority)

The org constitution at .specify/memory/constitution.md
defines the core principles. Speckit and OpenSpec changes
must both align with these principles regardless of framework.
`
}

func TestCheckAgentContext_NoFile(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkAgentContext(opts)

	if len(group.Results) != 1 {
		t.Fatalf("expected 1 result for missing file, got %d", len(group.Results))
	}
	r := group.Results[0]
	if r.Name != "AGENTS.md" {
		t.Errorf("name = %q, want AGENTS.md", r.Name)
	}
	if r.Severity != Fail {
		t.Errorf("severity = %v, want Fail", r.Severity)
	}
	wantHint := "Create an AGENTS.md file in your project root describing the project for AI agents"
	if r.InstallHint != wantHint {
		t.Errorf("install hint = %q, want %q", r.InstallHint, wantHint)
	}
}

func TestCheckAgentContext_AllTier1Present(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "AGENTS.md", completeAGENTSmd())

	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkAgentContext(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	tier1Sections := []string{
		"Tier 1: Project Overview",
		"Tier 1: Build Commands",
		"Tier 1: Project Structure",
		"Tier 1: Code Conventions",
		"Tier 1: Technology Stack",
	}
	for _, sec := range tier1Sections {
		r, ok := results[sec]
		if !ok {
			t.Errorf("missing check result for %q", sec)
			continue
		}
		if r.Severity != Pass {
			t.Errorf("%s severity = %v, want Pass", sec, r.Severity)
		}
	}
}

func TestCheckAgentContext_MissingTier1Section(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		missing     string
		sectionName string // canonical name from agentContextTier1Sections
	}{
		{
			name:        "missing overview",
			content:     "## Build\n## Project Structure\n## Code Conventions\n## Active Technologies\n",
			missing:     "Tier 1: Project Overview",
			sectionName: "Project Overview",
		},
		{
			name:        "missing build",
			content:     "## Project Overview\n## Project Structure\n## Code Conventions\n## Active Technologies\n",
			missing:     "Tier 1: Build Commands",
			sectionName: "Build Commands",
		},
		{
			name:        "missing structure",
			content:     "## Project Overview\n## Build\n## Code Conventions\n## Active Technologies\n",
			missing:     "Tier 1: Project Structure",
			sectionName: "Project Structure",
		},
		{
			name:        "missing conventions",
			content:     "## Project Overview\n## Build\n## Project Structure\n## Active Technologies\n",
			missing:     "Tier 1: Code Conventions",
			sectionName: "Code Conventions",
		},
		{
			name:        "missing tech stack",
			content:     "## Project Overview\n## Build\n## Project Structure\n## Code Conventions\n",
			missing:     "Tier 1: Technology Stack",
			sectionName: "Technology Stack",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			createFile(t, dir, "AGENTS.md", tt.content)

			opts := &Options{
				TargetDir: dir,
				ReadFile:  os.ReadFile,
			}

			group := checkAgentContext(opts)

			results := make(map[string]CheckResult)
			for _, r := range group.Results {
				results[r.Name] = r
			}

			r, ok := results[tt.missing]
			if !ok {
				t.Fatalf("missing check result for %q", tt.missing)
			}
			if r.Severity != Fail {
				t.Errorf("%s severity = %v, want Fail", tt.missing, r.Severity)
			}
			wantHint := fmt.Sprintf("Add a '%s' section to AGENTS.md", tt.sectionName)
			if r.InstallHint != wantHint {
				t.Errorf("%s install hint = %q, want %q", tt.missing, r.InstallHint, wantHint)
			}
		})
	}
}

func TestCheckAgentContext_BuildCodeBlocks(t *testing.T) {
	t.Run("no code blocks", func(t *testing.T) {
		dir := t.TempDir()
		content := "## Build & Test Commands\n\nRun make build.\n\n## Project Structure\n"
		createFile(t, dir, "AGENTS.md", content)

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		r, ok := results["Build code blocks"]
		if !ok {
			t.Fatal("missing Build code blocks check")
		}
		if r.Severity != Warn {
			t.Errorf("severity = %v, want Warn", r.Severity)
		}
	})

	t.Run("with code blocks", func(t *testing.T) {
		dir := t.TempDir()
		content := "## Build & Test Commands\n\n```bash\nmake build\n```\n\n## Project Structure\n"
		createFile(t, dir, "AGENTS.md", content)

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		r, ok := results["Build code blocks"]
		if !ok {
			t.Fatal("missing Build code blocks check")
		}
		if r.Severity != Pass {
			t.Errorf("severity = %v, want Pass", r.Severity)
		}
	})
}

func TestCheckAgentContext_LineCount(t *testing.T) {
	t.Run("under threshold", func(t *testing.T) {
		dir := t.TempDir()
		content := strings.Repeat("line\n", 100)
		createFile(t, dir, "AGENTS.md", content)

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		if r := results["Line count"]; r.Severity != Pass {
			t.Errorf("severity = %v, want Pass for 100 lines", r.Severity)
		}
	})

	t.Run("over threshold", func(t *testing.T) {
		dir := t.TempDir()
		content := strings.Repeat("line\n", 350)
		createFile(t, dir, "AGENTS.md", content)

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		r := results["Line count"]
		if r.Severity != Warn {
			t.Errorf("severity = %v, want Warn for 350 lines", r.Severity)
		}
		wantHint := "Condense AGENTS.md — current line count exceeds threshold"
		if r.InstallHint != wantHint {
			t.Errorf("install hint = %q, want %q", r.InstallHint, wantHint)
		}
	})
}

func TestCheckAgentContext_ConstitutionReference(t *testing.T) {
	t.Run("referenced", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, "AGENTS.md", "## Overview\nThe constitution governs all work.\n")
		createFile(t, dir, ".specify/memory/constitution.md", "# Constitution\n")

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		r, ok := results["Constitution reference"]
		if !ok {
			t.Fatal("missing Constitution reference check")
		}
		if r.Severity != Pass {
			t.Errorf("severity = %v, want Pass", r.Severity)
		}
	})

	t.Run("not referenced", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, "AGENTS.md", "## Overview\nJust a project.\n")
		createFile(t, dir, ".specify/memory/constitution.md", "# Constitution\n")

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		r, ok := results["Constitution reference"]
		if !ok {
			t.Fatal("missing Constitution reference check")
		}
		if r.Severity != Warn {
			t.Errorf("severity = %v, want Warn", r.Severity)
		}
		wantHint := "Add a constitution reference to AGENTS.md (e.g., Instructions from: .specify/memory/constitution.md)"
		if r.InstallHint != wantHint {
			t.Errorf("install hint = %q, want %q", r.InstallHint, wantHint)
		}
	})
}

func TestCheckAgentContext_ConstitutionSkipped(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "AGENTS.md", "## Overview\nJust a project.\n")
	// No .specify/memory/constitution.md

	opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
	group := checkAgentContext(opts)

	for _, r := range group.Results {
		if r.Name == "Constitution reference" {
			t.Error("Constitution reference check should be omitted when .specify/ does not exist")
		}
	}
}

func TestCheckAgentContext_SpecFrameworkReference(t *testing.T) {
	t.Run("described", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, "AGENTS.md", "## Overview\nThis project uses Speckit for specs.\n")
		createFile(t, dir, "specs/001-feature/spec.md", "# Spec")
		createFile(t, dir, "openspec/config.yaml", "schema: test")

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		r, ok := results["Spec framework described"]
		if !ok {
			t.Fatal("missing Spec framework described check")
		}
		if r.Severity != Pass {
			t.Errorf("severity = %v, want Pass", r.Severity)
		}
	})

	t.Run("not described", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, "AGENTS.md", "## Overview\nJust a project.\n")
		createFile(t, dir, "specs/001-feature/spec.md", "# Spec")

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		results := make(map[string]CheckResult)
		for _, r := range group.Results {
			results[r.Name] = r
		}

		r, ok := results["Spec framework described"]
		if !ok {
			t.Fatal("missing Spec framework described check")
		}
		if r.Severity != Warn {
			t.Errorf("severity = %v, want Warn", r.Severity)
		}
		wantHint := "Add a Specification Workflow section to AGENTS.md describing your spec framework"
		if r.InstallHint != wantHint {
			t.Errorf("install hint = %q, want %q", r.InstallHint, wantHint)
		}
	})
}

func TestCheckAgentContext_SpecFrameworkSkipped(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "AGENTS.md", "## Overview\nJust a project.\n")
	// No specs/ or openspec/ directories

	opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
	group := checkAgentContext(opts)

	for _, r := range group.Results {
		if r.Name == "Spec framework described" {
			t.Error("Spec framework check should be omitted when no specs/ or openspec/ exist")
		}
	}
}

// TestCheckAgentContext_ProjectAGENTSmdHasAllTier1Sections is a
// drift-detection test that reads the project's own AGENTS.md and
// asserts all five Tier 1 section patterns match. This prevents
// silent drift between the doctor's expectations and the actual
// project structure.
func TestCheckAgentContext_ProjectAGENTSmdHasAllTier1Sections(t *testing.T) {
	// Walk up from the test file directory to find the project root
	// (directory containing go.mod).
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	projectRoot := ""
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			projectRoot = d
			break
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
	}
	if projectRoot == "" {
		t.Skip("could not locate project root (no go.mod found)")
	}

	agentsMdPath := filepath.Join(projectRoot, "AGENTS.md")
	if _, err := os.Stat(agentsMdPath); err != nil {
		t.Skip("AGENTS.md not found at project root")
	}

	opts := &Options{
		TargetDir: projectRoot,
		ReadFile:  os.ReadFile,
	}

	group := checkAgentContext(opts)

	results := make(map[string]CheckResult)
	for _, r := range group.Results {
		results[r.Name] = r
	}

	for _, sec := range agentContextTier1Sections {
		checkName := "Tier 1: " + sec.name
		r, ok := results[checkName]
		if !ok {
			t.Errorf("missing check result for %q", checkName)
			continue
		}
		if r.Severity != Pass {
			t.Errorf("%s: severity = %v, want Pass — project AGENTS.md is missing this section", checkName, r.Severity)
		}
	}
}

func TestCheckAgentContext_FullPass(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "AGENTS.md", completeAGENTSmd())
	createFile(t, dir, ".specify/memory/constitution.md", "# Constitution\n")
	createFile(t, dir, "specs/001-feature/spec.md", "# Spec")
	createFile(t, dir, "openspec/config.yaml", "schema: unbound-force")
	opts := &Options{
		TargetDir: dir,
		ReadFile:  os.ReadFile,
	}

	group := checkAgentContext(opts)

	if group.Name != "Agent Context" {
		t.Errorf("group name = %q, want Agent Context", group.Name)
	}

	// All 11 checks should be present and passing.
	for _, r := range group.Results {
		if r.Severity != Pass {
			t.Errorf("check %q: severity = %v, want Pass (message: %s)",
				r.Name, r.Severity, r.Message)
		}
	}

	// Verify expected check count: 1 (existence) + 5 (tier1) +
	// 1 (code blocks) + 1 (line count) + 1 (constitution) +
	// 1 (spec framework) + 1 (branch protection) = 11.
	if len(group.Results) != 11 {
		t.Errorf("expected 11 check results, got %d", len(group.Results))
		for _, r := range group.Results {
			t.Logf("  %s: %v — %s", r.Name, r.Severity, r.Message)
		}
	}
}

func TestCheckAgentContext_NoBridgeFileResults(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, "AGENTS.md", "## Overview\n")
	// Create bridge files to ensure they don't trigger checks
	// even when present.
	createFile(t, dir, "CLAUDE.md", "# Claude\n@AGENTS.md\n")
	createFile(t, dir, ".cursorrules", "Read AGENTS.md for conventions.\n")

	opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
	group := checkAgentContext(opts)

	for _, r := range group.Results {
		if strings.Contains(r.Name, "Bridge") ||
			strings.Contains(r.Name, "CLAUDE") ||
			strings.Contains(r.Name, "cursorrules") {
			t.Errorf("checkAgentContext must not produce bridge file result %q after removal", r.Name)
		}
	}
}

// --- DevPod doctor check tests ---

func TestDevPodChecks_AllPresent(t *testing.T) {
	dir := t.TempDir()

	// Create .devcontainer/devcontainer.json.
	createFile(t, dir, ".devcontainer/devcontainer.json", `{"image":"test"}`)

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"devpod": "/usr/local/bin/devpod"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"devpod version":       "v0.6.15",
				"devpod provider list": "podman   docker   true\n",
			},
			nil,
		),
		ReadFile: os.ReadFile,
	}

	group := checkDevPod(opts)
	if group == nil {
		t.Fatal("expected non-nil DevPod group when devpod is in PATH")
	}
	if group.Name != "DevPod" {
		t.Errorf("group name = %q, want DevPod", group.Name)
	}
	// 4 checks: devpod binary, devpod version, podman provider,
	// devcontainer config.
	if len(group.Results) != 4 {
		t.Fatalf("expected 4 checks, got %d", len(group.Results))
	}

	// All checks should pass.
	for _, r := range group.Results {
		if r.Severity != Pass {
			t.Errorf("check %q: severity = %v, want Pass", r.Name, r.Severity)
		}
	}
}

func TestDevPodChecks_HiddenWhenNotDetected(t *testing.T) {
	dir := t.TempDir()

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPathSimple(map[string]bool{}), // No devpod
		ReadFile:  os.ReadFile,
	}

	group := checkDevPod(opts)
	if group != nil {
		t.Error("expected nil DevPod group when devpod not detected")
	}
}

func TestDevPodChecks_MissingDevcontainer(t *testing.T) {
	dir := t.TempDir()
	// No .devcontainer/devcontainer.json.

	opts := &Options{
		TargetDir: dir,
		LookPath:  stubLookPath(map[string]string{"devpod": "/usr/local/bin/devpod"}),
		ExecCmd: stubExecCmd(
			map[string]string{
				"devpod version":       "v0.6.15",
				"devpod provider list": "podman   docker   true\n",
			},
			nil,
		),
		ReadFile: os.ReadFile,
	}

	group := checkDevPod(opts)
	if group == nil {
		t.Fatal("expected non-nil DevPod group")
	}

	// Find devcontainer config check.
	for _, r := range group.Results {
		if r.Name == "devcontainer config" {
			if r.Severity != Warn {
				t.Errorf("severity = %v, want Warn", r.Severity)
			}
			if !strings.Contains(r.InstallHint, "uf sandbox init") {
				t.Errorf("install hint = %q, want 'uf sandbox init'", r.InstallHint)
			}
			return
		}
	}
	t.Error("devcontainer config check not found")
}

func TestCheckAgentContext_BranchProtection(t *testing.T) {
	t.Run("found when prohibition present", func(t *testing.T) {
		dir := t.TempDir()
		content := "## Overview\n\n### Branch Protection\n\nAgents MUST NOT commit directly to main.\n"
		createFile(t, dir, "AGENTS.md", content)

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		found := false
		for _, r := range group.Results {
			if r.Name == "Branch protection" {
				found = true
				if r.Severity != Pass {
					t.Errorf("severity = %v, want Pass", r.Severity)
				}
			}
		}
		if !found {
			t.Error("Branch protection check not found in results")
		}
	})

	t.Run("warning when missing", func(t *testing.T) {
		dir := t.TempDir()
		content := "## Overview\n\nJust a project.\n"
		createFile(t, dir, "AGENTS.md", content)

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		found := false
		for _, r := range group.Results {
			if r.Name == "Branch protection" {
				found = true
				if r.Severity != Warn {
					t.Errorf("severity = %v, want Warn", r.Severity)
				}
			}
		}
		if !found {
			t.Error("Branch protection check not found in results")
		}
	})

	t.Run("detects never-commit variant", func(t *testing.T) {
		dir := t.TempDir()
		content := "## Overview\n\nNever commit directly to main.\n"
		createFile(t, dir, "AGENTS.md", content)

		opts := &Options{TargetDir: dir, ReadFile: os.ReadFile}
		group := checkAgentContext(opts)

		for _, r := range group.Results {
			if r.Name == "Branch protection" && r.Severity != Pass {
				t.Errorf("severity = %v, want Pass for 'never commit' variant", r.Severity)
			}
		}
	})
}

// --- defaultEmbedCheck tests ---

func TestDefaultEmbedCheck_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"embeddings":[[0.1,0.2,0.3]]}`))
	}))
	defer ts.Close()

	getenv := func(key string) string {
		if key == "OLLAMA_HOST" {
			return ts.URL
		}
		return ""
	}

	check := defaultEmbedCheck(getenv)
	err := check("test-model")
	if err != nil {
		t.Errorf("defaultEmbedCheck() error = %v, want nil", err)
	}
}

func TestDefaultEmbedCheck_DefaultHost(t *testing.T) {
	// When OLLAMA_HOST is empty, it defaults to http://localhost:11434.
	// We verify the returned function uses the default by calling it
	// with a nonexistent model. The error depends on whether Ollama
	// is running locally:
	// - Running: "model not found" or similar server error
	// - Not running: "embed request failed: connection refused"
	// Either way, we get a non-nil error for a bogus model name.
	getenv := func(string) string { return "" }
	check := defaultEmbedCheck(getenv)

	err := check("__nonexistent_gaze_test_model__")
	if err == nil {
		t.Error("expected error for nonexistent model, got nil")
	}
}

func TestDefaultEmbedCheck_NonOKStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"model not found"}`))
	}))
	defer ts.Close()

	getenv := func(key string) string {
		if key == "OLLAMA_HOST" {
			return ts.URL
		}
		return ""
	}

	check := defaultEmbedCheck(getenv)
	err := check("nonexistent-model")
	if err == nil {
		t.Fatal("expected error for non-OK status")
	}
	if !strings.Contains(err.Error(), "model not found") {
		t.Errorf("error = %v, want to contain 'model not found'", err)
	}
}

func TestDefaultEmbedCheck_NonOKStatusNoBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("not json"))
	}))
	defer ts.Close()

	getenv := func(key string) string {
		if key == "OLLAMA_HOST" {
			return ts.URL
		}
		return ""
	}

	check := defaultEmbedCheck(getenv)
	err := check("test-model")
	if err == nil {
		t.Fatal("expected error for 500 status")
	}
	if !strings.Contains(err.Error(), "status 500") {
		t.Errorf("error = %v, want to contain 'status 500'", err)
	}
}

func TestDefaultEmbedCheck_EmptyEmbeddings(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"embeddings":[]}`))
	}))
	defer ts.Close()

	getenv := func(key string) string {
		if key == "OLLAMA_HOST" {
			return ts.URL
		}
		return ""
	}

	check := defaultEmbedCheck(getenv)
	err := check("test-model")
	if err == nil {
		t.Fatal("expected error for empty embeddings")
	}
	if !strings.Contains(err.Error(), "empty embeddings") {
		t.Errorf("error = %v, want to contain 'empty embeddings'", err)
	}
}

func TestDefaultEmbedCheck_MalformedResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not valid json at all"))
	}))
	defer ts.Close()

	getenv := func(key string) string {
		if key == "OLLAMA_HOST" {
			return ts.URL
		}
		return ""
	}

	check := defaultEmbedCheck(getenv)
	err := check("test-model")
	if err == nil {
		t.Fatal("expected error for malformed response")
	}
	if !strings.Contains(err.Error(), "could not parse embed response") {
		t.Errorf("error = %v, want to contain 'could not parse embed response'", err)
	}
}

// --- checkEmbeddingCapability tests ---

func TestCheckEmbeddingCapability_Success(t *testing.T) {
	opts := &Options{
		EmbedCheck: func(model string) error {
			return nil
		},
	}

	result := checkEmbeddingCapability(opts)
	if result.Severity != Pass {
		t.Errorf("severity = %v, want Pass", result.Severity)
	}
	if !strings.Contains(result.Message, "generating embeddings") {
		t.Errorf("message = %q, want to contain 'generating embeddings'", result.Message)
	}
}

func TestCheckEmbeddingCapability_ConnectionRefused(t *testing.T) {
	opts := &Options{
		EmbedCheck: func(string) error {
			return fmt.Errorf("embed request failed: connection refused")
		},
	}

	result := checkEmbeddingCapability(opts)
	if result.Severity != Warn {
		t.Errorf("severity = %v, want Warn", result.Severity)
	}
	if !strings.Contains(result.Message, "Ollama not running") {
		t.Errorf("message = %q, want to contain 'Ollama not running'", result.Message)
	}
	if !strings.Contains(result.InstallHint, "ollama serve") {
		t.Errorf("install hint = %q, want 'ollama serve'", result.InstallHint)
	}
}

func TestCheckEmbeddingCapability_ModelNotFound(t *testing.T) {
	opts := &Options{
		EmbedCheck: func(string) error {
			return fmt.Errorf("model not found")
		},
	}

	result := checkEmbeddingCapability(opts)
	if result.Severity != Warn {
		t.Errorf("severity = %v, want Warn", result.Severity)
	}
	if !strings.Contains(result.Message, "model not loaded") {
		t.Errorf("message = %q, want to contain 'model not loaded'", result.Message)
	}
	if !strings.Contains(result.InstallHint, "ollama pull") {
		t.Errorf("install hint = %q, want 'ollama pull'", result.InstallHint)
	}
}

func TestCheckEmbeddingCapability_GenericError(t *testing.T) {
	opts := &Options{
		EmbedCheck: func(string) error {
			return fmt.Errorf("timeout waiting for response")
		},
	}

	result := checkEmbeddingCapability(opts)
	if result.Severity != Warn {
		t.Errorf("severity = %v, want Warn", result.Severity)
	}
	if !strings.Contains(result.Message, "cannot generate embeddings") {
		t.Errorf("message = %q, want to contain 'cannot generate embeddings'", result.Message)
	}
	if !strings.Contains(result.InstallHint, "ollama serve") {
		t.Errorf("install hint = %q, want combined hint with 'ollama serve'", result.InstallHint)
	}
	if !strings.Contains(result.InstallHint, "ollama pull") {
		t.Errorf("install hint = %q, want combined hint with 'ollama pull'", result.InstallHint)
	}
}

// --- Python Tools tests ---

func TestIsPythonProject(t *testing.T) {
	markers := []string{
		"pyproject.toml",
		"setup.py",
		"setup.cfg",
		"requirements.txt",
		"tox.ini",
		"Pipfile",
	}

	for _, marker := range markers {
		t.Run(marker, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, marker), []byte{}, 0o644); err != nil {
				t.Fatalf("create marker %s: %v", marker, err)
			}
			if !isPythonProject(dir) {
				t.Errorf("isPythonProject() = false for %s, want true", marker)
			}
		})
	}

	t.Run("no markers", func(t *testing.T) {
		dir := t.TempDir()
		if isPythonProject(dir) {
			t.Error("isPythonProject() = true for empty dir, want false")
		}
	})

	t.Run("go project not python", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test"), 0o644); err != nil {
			t.Fatalf("create go.mod: %v", err)
		}
		if isPythonProject(dir) {
			t.Error("isPythonProject() = true for Go project, want false")
		}
	})
}

func TestCheckPythonTools_AllPresent(t *testing.T) {
	opts := &Options{
		LookPath: stubLookPathSimple(map[string]bool{
			"python3": true,
			"pip":     true,
			"pytest":  true,
			"black":   true,
			"flake8":  true,
			"isort":   true,
			"bandit":  true,
			"mypy":    true,
			"tox":     true,
		}),
	}
	opts.defaults()

	group := checkPythonTools(opts)

	if group.Name != "Python Tools" {
		t.Errorf("group name = %q, want %q", group.Name, "Python Tools")
	}

	for _, r := range group.Results {
		if r.Severity != Pass {
			t.Errorf("check %q: severity = %v, want Pass", r.Name, r.Severity)
		}
	}
}

func TestCheckPythonTools_NonePresent(t *testing.T) {
	opts := &Options{
		LookPath: stubLookPathSimple(map[string]bool{}),
	}
	opts.defaults()

	group := checkPythonTools(opts)

	expectedSeverity := map[string]Severity{
		"python3":          Fail, // required
		"pip/uv":           Warn, // recommended
		"pytest":           Fail, // required
		"formatter":        Warn, // recommended
		"linter":           Warn, // recommended
		"import sorter":    Warn, // recommended
		"security scanner": Warn, // recommended
		"mypy":             Pass, // optional
		"tox":              Pass, // optional
	}

	for _, r := range group.Results {
		want, ok := expectedSeverity[r.Name]
		if !ok {
			t.Errorf("unexpected check %q in results", r.Name)
			continue
		}
		if r.Severity != want {
			t.Errorf("check %q: severity = %v, want %v", r.Name, r.Severity, want)
		}
		if r.Message != "not found" {
			t.Errorf("check %q: message = %q, want %q", r.Name, r.Message, "not found")
		}
	}
}

func TestCheckPythonTools_RuffSatisfiesMultiple(t *testing.T) {
	// When only ruff is installed, it should satisfy formatter,
	// linter, import sorter, and security scanner categories.
	opts := &Options{
		LookPath: stubLookPathSimple(map[string]bool{
			"python3": true,
			"pytest":  true,
			"ruff":    true,
		}),
	}
	opts.defaults()

	group := checkPythonTools(opts)

	// These categories should pass via ruff.
	ruffCategories := map[string]bool{
		"formatter":        true,
		"linter":           true,
		"import sorter":    true,
		"security scanner": true,
	}

	for _, r := range group.Results {
		if ruffCategories[r.Name] {
			if r.Severity != Pass {
				t.Errorf("check %q: severity = %v, want Pass (ruff should satisfy)", r.Name, r.Severity)
			}
			if !strings.Contains(r.Message, "ruff") {
				t.Errorf("check %q: message = %q, want to contain 'ruff'", r.Name, r.Message)
			}
		}
	}
}

func TestCheckPythonTools_NotIncludedForGoProject(t *testing.T) {
	// Verify the Python Tools group is excluded from Run()
	// when no Python marker files exist in the target directory.
	dir := t.TempDir()

	// Create minimal scaffolded files (Go project, no Python).
	createFile(t, dir, ".opencode/agents/test.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/commands/test.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
	createFile(t, dir, "AGENTS.md", "# Agents")
	createFile(t, dir, "opencode.json", `{"mcpServers":{}}`)

	opts := Options{
		TargetDir:    dir,
		Format:       "text",
		Stdout:       &bytes.Buffer{},
		LookPath:     stubLookPath(map[string]string{}),
		ExecCmd:      stubExecCmd(nil, nil),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	if (err != nil) != (report.Summary.Failed > 0) {
		t.Errorf("Run error = %v with %d failed check(s), want an error exactly when a check fails", err, report.Summary.Failed)
	}

	for _, g := range report.Groups {
		if g.Name == "Python Tools" {
			t.Error("Python Tools group should not be included for non-Python project")
		}
	}
}

func TestCheckPythonTools_IncludedForPythonProject(t *testing.T) {
	// Verify the Python Tools group IS included in Run()
	// when a Python marker file exists.
	dir := t.TempDir()

	// Create minimal scaffolded files with a Python marker.
	createFile(t, dir, ".opencode/agents/test.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/commands/test.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
	createFile(t, dir, "AGENTS.md", "# Agents")
	createFile(t, dir, "opencode.json", `{"mcpServers":{}}`)
	createFile(t, dir, "pyproject.toml", "[project]\nname = \"test\"\n")

	opts := Options{
		TargetDir: dir,
		Format:    "text",
		Stdout:    &bytes.Buffer{},
		LookPath: stubLookPath(map[string]string{
			"python3": "/usr/bin/python3",
			"pytest":  "/usr/bin/pytest",
		}),
		ExecCmd:      stubExecCmd(nil, nil),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	if (err != nil) != (report.Summary.Failed > 0) {
		t.Errorf("Run error = %v with %d failed check(s), want an error exactly when a check fails", err, report.Summary.Failed)
	}

	found := false
	for _, g := range report.Groups {
		if g.Name == "Python Tools" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Python Tools group should be included for Python project")
	}
}

func TestCheckAnyTool_ToolSeveritiesOverride(t *testing.T) {
	// Verify ToolSeverities config overrides work for
	// Python tool categories, consistent with checkOneTool.
	opts := &Options{
		LookPath: stubLookPathSimple(map[string]bool{}),
		ToolSeverities: map[string]string{
			"mypy": "required", // default: optional (Pass) -> required (Fail)
		},
	}
	opts.defaults()

	tc := pythonToolCheck{
		name:        "mypy",
		binaries:    []string{"mypy"},
		installHint: "pip install mypy",
		// no required/recommended set -> default optional (Pass)
	}

	result := checkAnyTool(tc, opts)
	if result.Severity != Fail {
		t.Errorf("severity = %v, want Fail (ToolSeverities override to required)", result.Severity)
	}

	// Also test downgrade: required -> optional.
	opts.ToolSeverities = map[string]string{
		"python3": "optional",
	}
	tc = pythonToolCheck{
		name:        "python3",
		binaries:    []string{"python3"},
		required:    true, // normally Fail
		installHint: "Install Python 3",
	}

	result = checkAnyTool(tc, opts)
	if result.Severity != Pass {
		t.Errorf("severity = %v, want Pass (ToolSeverities override to optional)", result.Severity)
	}
}

func TestCheckAnyTool_FirstBinaryWins(t *testing.T) {
	// When multiple binaries are available, checkAnyTool
	// returns the first-listed binary in the message.
	opts := &Options{
		LookPath: stubLookPathSimple(map[string]bool{
			"black": true,
			"ruff":  true,
		}),
	}
	opts.defaults()

	tc := pythonToolCheck{
		name:        "formatter",
		binaries:    []string{"black", "ruff"},
		recommended: true,
		installHint: "pip install black  (or: pip install ruff)",
	}

	result := checkAnyTool(tc, opts)
	if result.Severity != Pass {
		t.Errorf("severity = %v, want Pass", result.Severity)
	}
	if result.Message != "black installed" {
		t.Errorf("message = %q, want %q (first binary wins)", result.Message, "black installed")
	}
}

// --- dnfInstallCmd tests ---

func TestDnfInstallCmd_ToolMapping(t *testing.T) {
	tests := []struct {
		tool string
		want string
	}{
		{"go", "dnf install -y golang"},
		{"node", "dnf install -y nodejs"},
		{"gh", "dnf install -y gh"},
		{"podman", "dnf install -y podman"},
		{"gaze", "sudo dnf install <gaze RPM from https://github.com/unbound-force/gaze/releases>"},
		{"replicator", "sudo dnf install <replicator RPM from https://github.com/unbound-force/replicator/releases>"},
		{"opencode", "dnf install -y opencode"},
		// Tools NOT in Fedora repos return empty string.
		{"ollama", ""},
		{"devpod", ""},
		{"dewey", ""},
	}
	for _, tt := range tests {
		t.Run(tt.tool, func(t *testing.T) {
			got := dnfInstallCmd(tt.tool)
			if got != tt.want {
				t.Errorf("dnfInstallCmd(%q) = %q, want %q", tt.tool, got, tt.want)
			}
		})
	}
}

func TestInstallHint_DnfDetected_NoHomebrew(t *testing.T) {
	// When only ManagerDnf is detected, installHint should return
	// dnf commands for tools in Fedora repos and generic download
	// links for tools not in Fedora repos.
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerDnf, Path: "/usr/bin/dnf", Manages: []string{"packages"}},
		},
	}

	tests := []struct {
		tool     string
		contains string
	}{
		{"podman", "dnf install -y podman"},
		{"gh", "dnf install -y gh"},
		{"gaze", "dnf install"},
		{"replicator", "dnf install"},
		// Tools not in Fedora repos fall through to genericInstallCmd.
		{"ollama", "Download from https://ollama.com/download"},
		{"devpod", "Download from https://devpod.sh/docs/getting-started/install"},
		{"dewey", "Install dewey"},
	}
	for _, tt := range tests {
		t.Run(tt.tool, func(t *testing.T) {
			hint := installHint(tt.tool, env)
			if !strings.Contains(hint, tt.contains) {
				t.Errorf("installHint(%q) = %q, want to contain %q", tt.tool, hint, tt.contains)
			}
		})
	}
}

func TestInstallHint_BothManagers_HomebrewPreferred(t *testing.T) {
	// When both Homebrew and dnf are detected, Homebrew takes
	// priority because it appears first in the manager iteration
	// (Homebrew is detected before dnf in DetectEnvironment).
	env := DetectedEnvironment{
		Managers: []ManagerInfo{
			{Kind: ManagerHomebrew, Path: "/opt/homebrew/bin/brew", Manages: []string{"packages"}},
			{Kind: ManagerDnf, Path: "/usr/bin/dnf", Manages: []string{"packages"}},
		},
	}

	tests := []struct {
		tool     string
		contains string
	}{
		{"podman", "brew install podman"},
		{"gaze", "brew install unbound-force/tap/gaze"},
		{"gh", "brew install gh"},
		{"ollama", "brew install"},
	}
	for _, tt := range tests {
		t.Run(tt.tool, func(t *testing.T) {
			hint := installHint(tt.tool, env)
			if !strings.Contains(hint, tt.contains) {
				t.Errorf("installHint(%q) = %q, want to contain %q", tt.tool, hint, tt.contains)
			}
		})
	}
}

func TestGenericInstallCmd_ReplicatorFixed(t *testing.T) {
	// Verify the replicator bug fix: genericInstallCmd should return
	// a download link, not a brew command.
	got := genericInstallCmd("replicator")
	if strings.Contains(got, "brew") {
		t.Errorf("genericInstallCmd(replicator) = %q, must not contain brew command", got)
	}
	if !strings.Contains(got, "https://github.com/unbound-force/replicator/releases") {
		t.Errorf("genericInstallCmd(replicator) = %q, want download URL", got)
	}
}

// --- Review matrix check (specs/038 User Story 3: FR-011, FR-017, FR-020) ---

// matrixBase is the minimal schema-valid review matrix: version,
// profiles, and defaults are the only keys the v3 schema requires. Every
// fixture below is matrixBase plus advisor and disabled blocks, so
// advisor membership and disabled coverage stay the only variables under
// test and each seed remains a valid matrix on its own terms.
const matrixBase = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
`

// matrixAdvisorsAllShipped lists every shipped review-capable persona
// (divisor-adversary, divisor-architect, divisor-curator, divisor-guard,
// divisor-sre, divisor-testing) in all four dispatch modes: the healthy
// state the check must clear.
const matrixAdvisorsAllShipped = `advisor:
  code: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
  spec: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
  triage: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
  feedback: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
`

// matrixAdvisorsMissingTesting lists five shipped reviewers (all but
// divisor-testing) in all four modes: the stale-matrix state FR-011
// exists to surface, one advisory per dispatch mode.
const matrixAdvisorsMissingTesting = `advisor:
  code: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre]
  spec: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre]
  triage: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre]
  feedback: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre]
`

// matrixAdvisorsMissingFeedbackMode lists all six shipped reviewers in
// code, spec, and triage, and omits the feedback key entirely. The v3
// schema's advisorModes declares the four mode properties but requires
// none, so the seed stays schema-valid — and per the T010 materialization
// decision (data-model transition 2) the absent feedback list counts as
// missing every shipped reviewer, so doctor must flag the mode exactly
// like a present list that lacks them.
const matrixAdvisorsMissingFeedbackMode = `advisor:
  code: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
  spec: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
  triage: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
`

// matrixAdvisorsGazeTestingInTwoModes lists divisor-gaze-testing — the
// superseding reviewer of divisor-testing (FR-020) — in code and spec,
// and omits divisor-testing everywhere. The pair suppresses the
// missing-reviewer advisory for code and spec; triage and feedback list
// no superseder, so the advisory still fires there.
const matrixAdvisorsGazeTestingInTwoModes = `advisor:
  code: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-gaze-testing]
  spec: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-gaze-testing]
  triage: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre]
  feedback: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre]
`

// matrixAdvisorsMissingSecurityInCode lists all six shipped reviewers in
// spec, triage, and feedback, but drops divisor-adversary and
// divisor-sre — the two security-class personas — from code. Combined
// with a per-mode disabled entry for divisor-sre it exercises the
// missing-not-disabled advisory (divisor-adversary) and the
// disabled-security warning (divisor-sre) in the same mode.
const matrixAdvisorsMissingSecurityInCode = `advisor:
  code: [divisor-architect, divisor-curator, divisor-guard, divisor-testing]
  spec: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
  triage: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
  feedback: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing]
`

// matrixAdvisorsSeamMergeSeed is the stale-matrix seed the task T046
// doctor seam test feeds to the real init merge before doctor reads
// the result: four shipped reviewers listed in every mode, the
// superseding reviewer divisor-gaze-testing closing the code list,
// and divisor-curator disabled for triage. divisor-curator and
// divisor-testing are missing everywhere, so the merge must adopt
// each of them into the modes its suppression does not cover — and
// doctor must then clear the merged file to a single Pass: curator
// is listed where adopted and disabled in triage, testing is listed
// where adopted and superseded in code (FR-020).
const matrixAdvisorsSeamMergeSeed = `advisor:
  code: [divisor-adversary, divisor-architect, divisor-guard, divisor-sre, divisor-gaze-testing]
  spec: [divisor-adversary, divisor-architect, divisor-guard, divisor-sre]
  triage: [divisor-adversary, divisor-architect, divisor-guard, divisor-sre]
  feedback: [divisor-adversary, divisor-architect, divisor-guard, divisor-sre]
disabled:
  triage: [divisor-curator]
`

// Disabled-key blocks appended to the advisor fixtures above.
const (
	// Flat disabled list: suppresses the listed agent in every mode.
	matrixDisabledTestingFlat   = "disabled: [divisor-testing]\n"
	matrixDisabledAdversaryFlat = "disabled: [divisor-adversary]\n"
	// Per-mode disabled map: suppresses only in the named mode.
	matrixDisabledTestingCodeOnly = "disabled:\n  code: [divisor-testing]\n"
	matrixDisabledSreCodeOnly     = "disabled:\n  code: [divisor-sre]\n"
	// Invalid disabled entries (FR-011 second sentence): a well-formed
	// name the current release does not ship (fails the enrollment
	// pass) and a non-list value (fails the schema pass).
	matrixDisabledRetired = "disabled: [divisor-retired]\n"
	matrixDisabledNonList = "disabled: \"divisor-curator\"\n"
)

// matrixAdvisoryPayload mirrors the machine-parseable Detail fields the
// review matrix advisories carry (specs/038 data-model "Doctor Advisory"
// payload, pinned by FR-019).
type matrixAdvisoryPayload struct {
	Reviewer string `json:"reviewer"`
	Mode     string `json:"mode"`
}

// matrixGroupOf seeds a review matrix into a fresh temp dir, runs
// checkReviewMatrix over it with the injected file reader, and fails the
// test when the check skips the group.
func matrixGroupOf(t *testing.T, matrix string) *CheckGroup {
	t.Helper()
	dir := t.TempDir()
	createFile(t, dir, ".uf/review-matrix.yaml", matrix)
	group := checkReviewMatrix(&Options{TargetDir: dir, ReadFile: os.ReadFile})
	if group == nil {
		t.Fatal("checkReviewMatrix returned nil group for a present review matrix")
	}
	return group
}

// matrixWarnResults returns the group's Warn results — the advisory set.
func matrixWarnResults(group *CheckGroup) []CheckResult {
	var warns []CheckResult
	for _, r := range group.Results {
		if r.Severity == Warn {
			warns = append(warns, r)
		}
	}
	return warns
}

// decodeMatrixAdvisory decodes one advisory result's machine-parseable
// Detail payload (FR-019 pin).
func decodeMatrixAdvisory(t *testing.T, r CheckResult) matrixAdvisoryPayload {
	t.Helper()
	var payload matrixAdvisoryPayload
	if err := json.Unmarshal([]byte(r.Detail), &payload); err != nil {
		t.Fatalf("advisory %q carries Detail %q that is not the machine-parseable payload: %v",
			r.Name, r.Detail, err)
	}
	return payload
}

// matrixMissingMessage renders the FR-011 advisory message the data
// model pins, duplicated here (not shared with the implementation) so
// the payload shape cannot regress silently (FR-019).
func matrixMissingMessage(reviewer, mode string) string {
	return fmt.Sprintf("shipped reviewer '%s' missing from '%s' advisor and not disabled — re-run 'uf init' or add to disabled[%s]",
		reviewer, mode, mode)
}

// TestCheckReviewMatrix_MissingReviewerAdvisoryPerMode pins FR-011's
// core advisory: a shipped reviewer missing from every mode with no
// disabled entry warns exactly once per dispatch mode, with the pinned
// message and machine-parseable payload (task T030).
func TestCheckReviewMatrix_MissingReviewerAdvisoryPerMode(t *testing.T) {
	group := matrixGroupOf(t, matrixBase+matrixAdvisorsMissingTesting)

	if len(group.Results) != 4 {
		t.Fatalf("missing divisor-testing with no disabled entry must produce exactly one advisory per mode (4), got %d: %v",
			len(group.Results), group.Results)
	}
	advisories := matrixWarnResults(group)
	if len(advisories) != 4 {
		t.Fatalf("all four results must be warnings, got %v", group.Results)
	}

	// Modes arrive in ReviewModes order (code, spec, triage, feedback)
	// and reviewers in sorted order, so the advisory sequence is
	// deterministic and pinnable.
	wantModes := []string{"code", "spec", "triage", "feedback"}
	for i, r := range advisories {
		if r.Name != "divisor-testing" {
			t.Errorf("advisory %d name = %q, want divisor-testing", i, r.Name)
		}
		payload := decodeMatrixAdvisory(t, r)
		if payload.Reviewer != "divisor-testing" {
			t.Errorf("advisory %d payload reviewer = %q, want divisor-testing", i, payload.Reviewer)
		}
		if payload.Mode != wantModes[i] {
			t.Errorf("advisory %d payload mode = %q, want %q", i, payload.Mode, wantModes[i])
		}
		if want := matrixMissingMessage("divisor-testing", wantModes[i]); r.Message != want {
			t.Errorf("advisory %d message = %q, want the pinned FR-011 message %q", i, r.Message, want)
		}
	}
}

// TestCheckReviewMatrix_AllShippedListedPasses pins FR-011's silent
// path: a matrix listing every shipped reviewer clears to a single Pass
// result (task T030, "no advisory when already listed").
func TestCheckReviewMatrix_AllShippedListedPasses(t *testing.T) {
	group := matrixGroupOf(t, matrixBase+matrixAdvisorsAllShipped)

	if len(group.Results) != 1 {
		t.Fatalf("healthy matrix must produce exactly one Pass result, got %d: %v",
			len(group.Results), group.Results)
	}
	result := group.Results[0]
	if result.Severity != Pass {
		t.Errorf("healthy matrix severity = %v, want Pass", result.Severity)
	}
	if result.Name != ".uf/review-matrix.yaml" {
		t.Errorf("healthy result name = %q, want .uf/review-matrix.yaml", result.Name)
	}
	if result.Message == "" {
		t.Error("healthy result message must be non-empty")
	}
}

// TestCheckReviewMatrix_FlatDisabledSuppressesAdvisory pins FR-011's
// disabled suppression for the flat shape: a globally disabled reviewer
// produces no missing-reviewer advisory in any mode (task T030).
func TestCheckReviewMatrix_FlatDisabledSuppressesAdvisory(t *testing.T) {
	group := matrixGroupOf(t, matrixBase+matrixAdvisorsMissingTesting+matrixDisabledTestingFlat)

	if warns := matrixWarnResults(group); len(warns) != 0 {
		t.Fatalf("flat disabled entry must suppress the missing-reviewer advisory in every mode, got %d: %v",
			len(warns), warns)
	}
	if len(group.Results) != 1 || group.Results[0].Severity != Pass {
		t.Fatalf("suppressed-by-disabled matrix must clear to one Pass result, got %v", group.Results)
	}
}

// TestCheckReviewMatrix_PerModeDisabledSuppressesAdvisory pins FR-011's
// disabled suppression for the per-mode shape: only the covered mode
// stays silent while the other three still warn (task T030).
func TestCheckReviewMatrix_PerModeDisabledSuppressesAdvisory(t *testing.T) {
	group := matrixGroupOf(t, matrixBase+matrixAdvisorsMissingTesting+matrixDisabledTestingCodeOnly)

	advisories := matrixWarnResults(group)
	if len(advisories) != 3 {
		t.Fatalf("per-mode disabled entry must suppress only the code advisory, got %d: %v",
			len(advisories), advisories)
	}
	wantModes := []string{"spec", "triage", "feedback"}
	for i, r := range advisories {
		payload := decodeMatrixAdvisory(t, r)
		if payload.Mode != wantModes[i] {
			t.Errorf("advisory %d payload mode = %q, want %q (code must stay suppressed)", i, payload.Mode, wantModes[i])
		}
		if want := matrixMissingMessage("divisor-testing", wantModes[i]); r.Message != want {
			t.Errorf("advisory %d message = %q, want %q", i, r.Message, want)
		}
	}
}

// TestCheckReviewMatrix_AbsentAdvisorListTreatedAsMissing pins the
// consistency decision shared with the T010 materialization correction:
// a mode whose advisor list is absent (schema-valid) is vacuously
// missing every shipped reviewer, so the advisory fires for all of them
// in that mode — never read as "nothing to check".
func TestCheckReviewMatrix_AbsentAdvisorListTreatedAsMissing(t *testing.T) {
	group := matrixGroupOf(t, matrixBase+matrixAdvisorsMissingFeedbackMode)

	advisories := matrixWarnResults(group)
	if len(advisories) != 6 {
		t.Fatalf("absent feedback list must warn for all six shipped reviewers, got %d: %v",
			len(advisories), advisories)
	}
	sortedShipped := []string{
		"divisor-adversary", "divisor-architect", "divisor-curator",
		"divisor-guard", "divisor-sre", "divisor-testing",
	}
	for i, r := range advisories {
		payload := decodeMatrixAdvisory(t, r)
		if payload.Reviewer != sortedShipped[i] {
			t.Errorf("advisory %d payload reviewer = %q, want %q (sorted order)", i, payload.Reviewer, sortedShipped[i])
		}
		if payload.Mode != "feedback" {
			t.Errorf("advisory %d payload mode = %q, want feedback", i, payload.Mode)
		}
	}
}

// TestCheckReviewMatrix_SupersedingReviewerSuppressesAdvisory pins
// FR-020 on the doctor side: a mode listing the superseding reviewer
// (divisor-gaze-testing) stays silent for the superseded reviewer
// (divisor-testing), while modes without the superseder still receive
// the advisory (task T051).
func TestCheckReviewMatrix_SupersedingReviewerSuppressesAdvisory(t *testing.T) {
	group := matrixGroupOf(t, matrixBase+matrixAdvisorsGazeTestingInTwoModes)

	advisories := matrixWarnResults(group)
	if len(advisories) != 2 {
		t.Fatalf("superseder-listed modes must stay silent; only triage and feedback may warn, got %d: %v",
			len(advisories), advisories)
	}
	wantModes := []string{"triage", "feedback"}
	for i, r := range advisories {
		if r.Name != "divisor-testing" {
			t.Errorf("advisory %d name = %q, want divisor-testing", i, r.Name)
		}
		payload := decodeMatrixAdvisory(t, r)
		if payload.Mode != wantModes[i] {
			t.Errorf("advisory %d payload mode = %q, want %q (code and spec list the superseder)", i, payload.Mode, wantModes[i])
		}
		if want := matrixMissingMessage("divisor-testing", wantModes[i]); r.Message != want {
			t.Errorf("advisory %d message = %q, want %q", i, r.Message, want)
		}
	}
}

// TestCheckReviewMatrix_InitMergedMatrixClearsToPass pins the doctor
// seam of task T046(c): the bytes uf init's merge actually writes —
// produced here through the same exported engine the init path calls
// (scaffold.MergeReviewMatrix), so appends have landed and the
// suppression block survived the re-encode — must satisfy
// checkReviewMatrix with a single Pass result. The seed carries all
// three suppression kinds at once: adoption (curator and testing
// appended into the modes that lack them), disabled (curator
// suppressed for triage), and superseding (testing suppressed for
// code by the listed divisor-gaze-testing, FR-020). The unmerged
// seed still warns, so the contrast leg proves the Pass comes from
// what the merge wrote, not from a lax check.
func TestCheckReviewMatrix_InitMergedMatrixClearsToPass(t *testing.T) {
	seed := matrixBase + matrixAdvisorsSeamMergeSeed

	if seedWarns := matrixWarnResults(matrixGroupOf(t, seed)); len(seedWarns) == 0 {
		t.Fatal("unmerged seed must warn for the missing reviewers, or the merge leg below proves nothing")
	}

	mergeRes, err := scaffold.MergeReviewMatrix([]byte(seed))
	if err != nil {
		t.Fatalf("merge the stale seed: %v", err)
	}
	if !mergeRes.Changed {
		t.Fatal("seed must produce a writing merge: divisor-curator and divisor-testing are adoptable in modes their suppressions do not cover")
	}

	group := matrixGroupOf(t, string(mergeRes.Merged))
	if warns := matrixWarnResults(group); len(warns) != 0 {
		t.Fatalf("init-merged matrix must clear the missing-reviewer advisories (disabled honored for curator in triage, superseding honored for testing in code), got %d: %v",
			len(warns), warns)
	}
	if len(group.Results) != 1 || group.Results[0].Severity != Pass {
		t.Fatalf("init-merged matrix must clear to one Pass result, got %v", group.Results)
	}
}

// TestCheckReviewMatrix_SecurityClassDisabledWarns pins FR-017: a
// disabled security-class reviewer (scopes include "security" —
// currently divisor-adversary and divisor-sre) always emits a distinct
// warning, flat or per-mode, even though its missing-reviewer advisory
// stays suppressed (task T045).
func TestCheckReviewMatrix_SecurityClassDisabledWarns(t *testing.T) {
	t.Run("flat disabled warns in every mode", func(t *testing.T) {
		group := matrixGroupOf(t, matrixBase+matrixAdvisorsAllShipped+matrixDisabledAdversaryFlat)
		advisories := matrixWarnResults(group)
		if len(advisories) != 4 {
			t.Fatalf("flat-disabled security-class reviewer must warn once per mode, got %d: %v",
				len(advisories), advisories)
		}
		wantModes := []string{"code", "spec", "triage", "feedback"}
		for i, r := range advisories {
			if r.Name != "divisor-adversary" {
				t.Errorf("warning %d name = %q, want divisor-adversary", i, r.Name)
			}
			payload := decodeMatrixAdvisory(t, r)
			if payload.Mode != wantModes[i] {
				t.Errorf("warning %d payload mode = %q, want %q", i, payload.Mode, wantModes[i])
			}
			want := fmt.Sprintf("security-class reviewer '%s' is disabled for '%s' — security review coverage is off for that mode; remove '%s' from disabled[%s] to restore it",
				"divisor-adversary", wantModes[i], "divisor-adversary", wantModes[i])
			if r.Message != want {
				t.Errorf("warning %d message = %q, want %q", i, r.Message, want)
			}
		}
	})

	t.Run("per-mode disabled warns for that mode", func(t *testing.T) {
		group := matrixGroupOf(t, matrixBase+matrixAdvisorsAllShipped+matrixDisabledSreCodeOnly)
		advisories := matrixWarnResults(group)
		if len(advisories) != 1 {
			t.Fatalf("per-mode disabled security-class reviewer must warn once, got %d: %v",
				len(advisories), advisories)
		}
		payload := decodeMatrixAdvisory(t, advisories[0])
		if payload.Reviewer != "divisor-sre" || payload.Mode != "code" {
			t.Errorf("warning payload = %+v, want reviewer divisor-sre in mode code", payload)
		}
	})

	t.Run("warns even though the missing advisory is suppressed", func(t *testing.T) {
		// divisor-adversary is missing from code and not disabled, so
		// its FR-011 advisory fires. divisor-sre is disabled in code
		// (and missing there too), so its missing-reviewer advisory is
		// suppressed — but the FR-017 warning still fires, keeping a
		// disabled security layer never invisible.
		group := matrixGroupOf(t, matrixBase+matrixAdvisorsMissingSecurityInCode+matrixDisabledSreCodeOnly)
		advisories := matrixWarnResults(group)
		if len(advisories) != 2 {
			t.Fatalf("want one missing-reviewer advisory (divisor-adversary) plus one security warning (divisor-sre), got %d: %v",
				len(advisories), advisories)
		}
		first := decodeMatrixAdvisory(t, advisories[0])
		if first.Reviewer != "divisor-adversary" || first.Mode != "code" {
			t.Errorf("first advisory payload = %+v, want divisor-adversary in code", first)
		}
		if want := matrixMissingMessage("divisor-adversary", "code"); advisories[0].Message != want {
			t.Errorf("first advisory message = %q, want %q", advisories[0].Message, want)
		}
		second := decodeMatrixAdvisory(t, advisories[1])
		if second.Reviewer != "divisor-sre" || second.Mode != "code" {
			t.Errorf("second advisory payload = %+v, want divisor-sre in code", second)
		}
		if !strings.Contains(advisories[1].Message, "security-class reviewer 'divisor-sre' is disabled for 'code'") {
			t.Errorf("second advisory message = %q, want the FR-017 disabled-security warning", advisories[1].Message)
		}
	})
}

// TestCheckReviewMatrix_InvalidDisabledEmitsValidationAdvisory pins the
// FR-011 invalid-disabled branch: a matrix whose disabled entry fails
// validation yields one advisory carrying the validation error and
// naming the offending entry, stands in for the missing-reviewer check,
// and never crashes (task T053).
func TestCheckReviewMatrix_InvalidDisabledEmitsValidationAdvisory(t *testing.T) {
	t.Run("unknown agent fails the enrollment pass", func(t *testing.T) {
		// divisor-testing is missing from every mode, so without the
		// validation gate four missing-reviewer advisories would fire;
		// the invalid disabled entry must replace the whole
		// missing-reviewer check instead (FR-011 second sentence).
		group := matrixGroupOf(t, matrixBase+matrixAdvisorsMissingTesting+matrixDisabledRetired)
		if len(group.Results) != 1 {
			t.Fatalf("invalid disabled entry must replace the missing-reviewer check with exactly one result, got %d: %v",
				len(group.Results), group.Results)
		}
		result := group.Results[0]
		if result.Severity != Fail {
			t.Errorf("validation advisory severity = %v, want Fail", result.Severity)
		}
		if !strings.Contains(result.Message, "unknown shipped reviewer: 'divisor-retired'") {
			t.Errorf("validation advisory message = %q, want it to carry the enrollment error naming 'divisor-retired'", result.Message)
		}
		if !strings.Contains(result.Message, "invalid review matrix") {
			t.Errorf("validation advisory message = %q, want the validation context prefix", result.Message)
		}
	})

	t.Run("non-list disabled fails the schema pass", func(t *testing.T) {
		group := matrixGroupOf(t, matrixBase+matrixAdvisorsAllShipped+matrixDisabledNonList)
		if len(group.Results) != 1 {
			t.Fatalf("non-list disabled entry must produce exactly one validation advisory, got %d: %v",
				len(group.Results), group.Results)
		}
		result := group.Results[0]
		if result.Severity != Fail {
			t.Errorf("validation advisory severity = %v, want Fail", result.Severity)
		}
		if !strings.Contains(result.Message, "invalid review matrix") {
			t.Errorf("validation advisory message = %q, want the validation context prefix", result.Message)
		}
		if !strings.Contains(result.Message, "disabled") {
			t.Errorf("validation advisory message = %q, want it to name the disabled entry", result.Message)
		}
	})
}

// TestCheckReviewMatrix_AbsentMatrixSkipsGroup pins the T027 absent-file
// decision: a repo without .uf/review-matrix.yaml never scaffolded one,
// so the check skips (returns nil) rather than emitting
// every-reviewer-missing noise — the Scaffolded Files group already
// fails unscaffolded repos, mirroring checkReviewPlugins'
// nil-on-absent-manifest contract. The zero-value ReadFile also
// exercises the check's os.ReadFile fallback.
func TestCheckReviewMatrix_AbsentMatrixSkipsGroup(t *testing.T) {
	dir := t.TempDir()
	group := checkReviewMatrix(&Options{TargetDir: dir})
	if group != nil {
		t.Fatalf("checkReviewMatrix must return nil for an absent review matrix, got group %q with %d results",
			group.Name, len(group.Results))
	}
}

// TestDoctorRun_ReviewMatrixGroupWired pins the Run wiring: the group
// appears in a full doctor run only when the deployed matrix exists,
// carries the missing-reviewer advisories, and the rendered JSON output
// preserves the machine-parseable payload end to end (FR-019).
func TestDoctorRun_ReviewMatrixGroupWired(t *testing.T) {
	// Minimal Run rig (TestDoctorRun_NonGitDir pattern): an
	// unscaffolded dir where every conditional group stays absent, so
	// the seeded review matrix is the only marker.
	dir := t.TempDir()
	createFile(t, dir, ".uf/review-matrix.yaml", matrixBase+matrixAdvisorsMissingTesting)

	var buf bytes.Buffer
	opts := Options{
		TargetDir:    dir,
		Format:       "json",
		Stdout:       &buf,
		LookPath:     stubLookPathSimple(map[string]bool{}),
		ExecCmd:      stubExecCmd(nil, nil),
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
	}

	report, err := Run(opts)
	if report == nil {
		t.Fatal("Run returned nil report")
	}
	// The unscaffolded dir also fails unrelated groups.
	if (err != nil) != (report.Summary.Failed > 0) {
		t.Errorf("Run error = %v with %d failed check(s), want an error exactly when a check fails", err, report.Summary.Failed)
	}

	var group *CheckGroup
	for i := range report.Groups {
		if report.Groups[i].Name == "Review Matrix" {
			group = &report.Groups[i]
		}
	}
	if group == nil {
		t.Fatal("Run report lacks the Review Matrix group (wiring into appendConditionalGroups is missing)")
	}
	if advisories := matrixWarnResults(group); len(advisories) != 4 {
		t.Fatalf("wired group must carry the four missing-reviewer advisories, got %d: %v",
			len(advisories), group.Results)
	}

	// FR-019 end-to-end leg: the rendered JSON output carries the
	// machine-parseable advisory payload, so prose-only governance
	// cannot regress it silently.
	if err := FormatJSON(report, &buf); err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}
	var rendered struct {
		Groups []struct {
			Name    string `json:"name"`
			Results []struct {
				Name     string `json:"name"`
				Severity string `json:"severity"`
				Message  string `json:"message"`
				Detail   string `json:"detail"`
			} `json:"results"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(buf.Bytes(), &rendered); err != nil {
		t.Fatalf("rendered report is not valid JSON: %v", err)
	}
	var renderedAdvisories int
	wantModes := []string{"code", "spec", "triage", "feedback"}
	for _, g := range rendered.Groups {
		if g.Name != "Review Matrix" {
			continue
		}
		for _, r := range g.Results {
			if r.Name != "divisor-testing" {
				continue
			}
			if renderedAdvisories >= len(wantModes) {
				t.Fatalf("rendered report carries more divisor-testing advisories than the expected four")
			}
			if r.Severity != "warn" {
				t.Errorf("rendered advisory severity = %q, want warn", r.Severity)
			}
			var payload matrixAdvisoryPayload
			if err := json.Unmarshal([]byte(r.Detail), &payload); err != nil {
				t.Fatalf("rendered advisory detail %q is not the machine-parseable payload: %v", r.Detail, err)
			}
			if payload.Reviewer != "divisor-testing" || payload.Mode != wantModes[renderedAdvisories] {
				t.Errorf("rendered advisory payload = %+v, want divisor-testing in %q", payload, wantModes[renderedAdvisories])
			}
			if want := matrixMissingMessage("divisor-testing", wantModes[renderedAdvisories]); r.Message != want {
				t.Errorf("rendered advisory message = %q, want %q", r.Message, want)
			}
			renderedAdvisories++
		}
	}
	if renderedAdvisories != len(wantModes) {
		t.Errorf("rendered JSON report carries %d divisor-testing advisories in the Review Matrix group, want %d",
			renderedAdvisories, len(wantModes))
	}
}

func TestCheckPodmanRuntimeDarwin(t *testing.T) {
	const list, info = "podman machine list --format {{.Name}}", "podman info"
	noMachine := CheckResult{Name: "podman runtime", Severity: Fail, Message: "no Podman machine found",
		InstallHint: "podman machine init && podman machine start"}
	for name, tt := range map[string]struct {
		machines string
		errs     map[string]error
		want     CheckResult
	}{
		"list fails":  {"", map[string]error{list: errors.New("exit status 125")}, noMachine},
		"no machine":  {"\n", nil, noMachine},
		"not running": {"podman-machine-default*\n", map[string]error{info: errors.New("exit status 125")}, CheckResult{Name: "podman runtime", Severity: Fail, Message: "Podman machine may not be running", InstallHint: "podman machine start"}},
		"running":     {"podman-machine-default*\n", nil, CheckResult{Name: "podman runtime", Severity: Pass, Message: "running"}},
	} {
		t.Run(name, func(t *testing.T) {
			opts := &Options{GOOS: "darwin", ExecCmd: stubExecCmd(map[string]string{list: tt.machines, info: "host:"}, tt.errs)}
			got := checkPodmanRuntimeDarwin(opts)
			if got != tt.want {
				t.Errorf("result = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCheckSandboxVersion_MappingAndSeverity(t *testing.T) {
	// SBX-FR-050: the check reports the mapping `uf sandbox`
	// resolves at start time (v1 → :v1, v2 → :v2) through the
	// sandbox package's own helpers, and Warns — never Fails — on
	// every degraded path, so a Warn cannot change doctor's exit
	// code by itself. The Run-level exit-code and --format json
	// serialization matrix lives below in
	// TestDoctorRun_SandboxVersion_SeverityAndExitCode and
	// TestDoctorRun_SandboxVersion_JSONSerialization; this pins the
	// check's own contract through its injected seams.
	const version = "opencode --version"
	tests := []struct {
		name string
		opts *Options
		want CheckResult
	}{
		{
			name: "v1 host maps to :v1",
			opts: &Options{
				LookPath: stubLookPathSimple(map[string]bool{"opencode": true}),
				ExecCmd:  stubExecCmd(map[string]string{version: "opencode 1.8.3\n"}, nil),
			},
			want: CheckResult{
				Name:     sandboxVersionName,
				Severity: Pass,
				Message:  fmt.Sprintf("host opencode v1 → sandbox image :v1 (%s)", sandbox.DefaultImageV1),
				Detail:   "/usr/local/bin/opencode",
			},
		},
		{
			name: "v2 host maps to :v2",
			opts: &Options{
				LookPath: stubLookPathSimple(map[string]bool{"opencode": true}),
				ExecCmd:  stubExecCmd(map[string]string{version: "opencode 2.0.1\n"}, nil),
			},
			want: CheckResult{
				Name:     sandboxVersionName,
				Severity: Pass,
				Message:  fmt.Sprintf("host opencode v2 → sandbox image :v2 (%s)", sandbox.DefaultImageV2),
				Detail:   "/usr/local/bin/opencode",
			},
		},
		{
			name: "missing opencode warns",
			opts: &Options{
				LookPath: stubLookPathSimple(map[string]bool{}),
				ExecCmd:  stubExecCmd(nil, nil),
			},
			want: CheckResult{
				Name:        sandboxVersionName,
				Severity:    Warn,
				Message:     "opencode not found — cannot detect the host opencode major",
				InstallHint: "Install opencode so `uf sandbox` can auto-select a matching image tag",
				InstallURL:  "https://opencode.ai/docs",
			},
		},
		{
			name: "version command failure warns",
			opts: &Options{
				LookPath: stubLookPathSimple(map[string]bool{"opencode": true}),
				ExecCmd:  stubExecCmd(nil, map[string]error{version: errors.New("exit status 1")}),
			},
			want: CheckResult{
				Name:     sandboxVersionName,
				Severity: Warn,
				Message:  "opencode version could not be verified",
				Detail:   "/usr/local/bin/opencode",
			},
		},
		{
			name: "unparseable output warns",
			opts: &Options{
				LookPath: stubLookPathSimple(map[string]bool{"opencode": true}),
				ExecCmd:  stubExecCmd(map[string]string{version: "opencode x.y.z\n"}, nil),
			},
			want: CheckResult{
				Name:     sandboxVersionName,
				Severity: Warn,
				Message:  "opencode version output could not be parsed — cannot map to a sandbox image tag",
				Detail:   `invalid opencode version output: "opencode x.y.z"`,
			},
		},
		{
			name: "unmapped major warns",
			opts: &Options{
				LookPath: stubLookPathSimple(map[string]bool{"opencode": true}),
				ExecCmd:  stubExecCmd(map[string]string{version: "opencode 3.0.0\n"}, nil),
			},
			want: CheckResult{
				Name:        sandboxVersionName,
				Severity:    Warn,
				Message:     "host opencode v3 has no mapped sandbox image (available: :v1 for major 1, :v2 for major 2)",
				InstallHint: "Install opencode major 1 or 2, or pass --image to `uf sandbox` explicitly",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkSandboxVersion(tt.opts)
			if got != tt.want {
				t.Errorf("result = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// sandboxVersionRunRig builds the TestDoctorRun_AllPass scaffold with the
// opencode seams parameterized, so each SBX-FR-050 scenario varies only the
// host-opencode signals the sandbox-version check consumes: opencodeFound
// toggles the LookPath entry, versionOutput stubs `opencode --version`
// (empty leaves the command unstubbed — nothing calls it when the binary
// is absent), and toolSeverities threads the config doctor.tools override
// into Options (nil keeps opencode required in Core Tools, matching the
// default configuration). Everything else mirrors AllPass, so the Sandbox
// group's result is the run's only moving part.
func sandboxVersionRunRig(t *testing.T, opencodeFound bool, versionOutput string, toolSeverities map[string]string) Options {
	t.Helper()
	dir := t.TempDir()

	createFile(t, dir, ".opencode/agents/test.md", "---\ndescription: test\n---\n# Agent")
	createFile(t, dir, ".opencode/commands/test.md", "# Command")
	createFile(t, dir, ".opencode/uf/packs/go.md", "# Go")
	createFile(t, dir, ".specify/config.yaml", "# config")
	createFile(t, dir, "AGENTS.md", completeAGENTSmd())
	createFile(t, dir, "opencode.json", `{"mcp":{"replicator":{"type":"local","command":["replicator","serve"],"enabled":true}}}`)
	createFile(t, dir, ".opencode/dcp.jsonc", `{"compress":{"protectTags":true}}`)
	createFile(t, dir, ".opencode/.gitignore", opencodeGitignoreCanonicalFixture)
	if err := os.MkdirAll(filepath.Join(dir, ".uf", "replicator"), 0755); err != nil {
		t.Fatalf("mkdir .uf/replicator: %v", err)
	}

	replicatorOut := "✓ OK\n"

	// Once .opencode/.gitignore exists the SC-FR-019 visibility probe
	// fires during Run: a genuine exit-1 error answers check-ignore's
	// "no rule matches", keeping the advisory a Pass so the Sandbox
	// group's result stays the run's only variable (the AllPass note).
	visibilityProbeErr := genuineExitOneError(t)

	lookPath := map[string]string{
		"go":         "/usr/local/go/bin/go",
		"gaze":       "/usr/local/bin/gaze",
		"replicator": "/usr/local/bin/replicator",
		"podman":     "/usr/local/bin/podman",
	}
	if opencodeFound {
		lookPath["opencode"] = "/usr/local/bin/opencode"
	}

	outputs := map[string]string{
		"go version":                             "go version go1.24.3 darwin/arm64",
		"replicator doctor":                      replicatorOut,
		"podman --version":                       "podman version 5.3.1",
		"podman info":                            "host info",
		"podman machine list --format {{.Name}}": "podman-machine-default",
	}
	if versionOutput != "" {
		outputs["opencode --version"] = versionOutput
	}

	var buf bytes.Buffer
	return Options{
		TargetDir: dir,
		Format:    "text",
		Stdout:    &buf,
		LookPath:  stubLookPath(lookPath),
		ExecCmd: stubExecCmd(
			outputs,
			map[string]error{
				opencodeGitignoreProbeCmd(dir): visibilityProbeErr,
			},
		),
		ExecCmdTimeout: stubExecCmdTimeout(
			map[string]string{
				"replicator doctor": replicatorOut,
			},
			nil,
		),
		EvalSymlinks:   stubEvalSymlinks(nil),
		Getenv:         stubGetenv(map[string]string{}),
		ReadFile:       os.ReadFile,
		ToolSeverities: toolSeverities,
	}
}

// findSandboxVersionResult returns the single `sandbox version`
// CheckResult from a Run report. Failing the test when the Sandbox group
// or its result is missing or duplicated keeps the exit-code assertions
// from passing vacuously on an absent check.
func findSandboxVersionResult(t *testing.T, report *Report) CheckResult {
	t.Helper()
	var found []CheckResult
	for _, g := range report.Groups {
		if g.Name != sandboxGroupName {
			continue
		}
		for _, r := range g.Results {
			if r.Name == sandboxVersionName {
				found = append(found, r)
			}
		}
	}
	if len(found) != 1 {
		t.Fatalf("report carries %d %q results in the %q group, want exactly 1",
			len(found), sandboxVersionName, sandboxGroupName)
	}
	return found[0]
}

// TestDoctorRun_SandboxVersion_SeverityAndExitCode pins SBX-FR-050's
// Run-level matrix: the check the Sandbox group wires into Run reports
// the host major and its mapped image tag (v1 → :v1, v2 → :v2) as Pass,
// and Warn — never Fail — when opencode is absent, when the version
// output is unparseable, or when the major has no mapped tag. A Warn
// never changes doctor's exit code: Run returns an error only when a
// check reports Fail, so every Warn row must leave the run error-free
// with zero failures. The missing-opencode rows isolate that contract
// both ways: doctor.tools downgrades the Core Tools opencode check to
// optional so the sandbox-version Warn is the run's only degraded
// result (the scenario's "for this check alone"), and under default
// severities the non-zero exit a missing binary produces must belong
// to the Core Tools opencode check alone — never to `sandbox version`.
func TestDoctorRun_SandboxVersion_SeverityAndExitCode(t *testing.T) {
	tests := []struct {
		name            string
		opencodeFound   bool
		versionOutput   string
		toolSeverities  map[string]string
		want            CheckResult
		wantRunErr      bool
		wantFailedNames []string
	}{
		{
			name:          "v1 host reports v1 mapping",
			opencodeFound: true,
			versionOutput: "opencode 1.8.3\n",
			want: CheckResult{
				Name:     sandboxVersionName,
				Severity: Pass,
				Message:  fmt.Sprintf("host opencode v1 → sandbox image :v1 (%s)", sandbox.DefaultImageV1),
				Detail:   "/usr/local/bin/opencode",
			},
		},
		{
			name:          "v2 host reports v2 mapping",
			opencodeFound: true,
			versionOutput: "opencode 2.0.1\n",
			want: CheckResult{
				Name:     sandboxVersionName,
				Severity: Pass,
				Message:  fmt.Sprintf("host opencode v2 → sandbox image :v2 (%s)", sandbox.DefaultImageV2),
				Detail:   "/usr/local/bin/opencode",
			},
		},
		{
			name:           "missing opencode warns without failing doctor",
			opencodeFound:  false,
			toolSeverities: map[string]string{"opencode": "optional"},
			want: CheckResult{
				Name:        sandboxVersionName,
				Severity:    Warn,
				Message:     "opencode not found — cannot detect the host opencode major",
				InstallHint: "Install opencode so `uf sandbox` can auto-select a matching image tag",
				InstallURL:  "https://opencode.ai/docs",
			},
		},
		{
			name:          "unparseable version output warns",
			opencodeFound: true,
			versionOutput: "opencode x.y.z\n",
			want: CheckResult{
				Name:     sandboxVersionName,
				Severity: Warn,
				Message:  "opencode version output could not be parsed — cannot map to a sandbox image tag",
				Detail:   `invalid opencode version output: "opencode x.y.z"`,
			},
		},
		{
			name:          "unmapped major warns",
			opencodeFound: true,
			versionOutput: "opencode 3.0.0\n",
			want: CheckResult{
				Name:        sandboxVersionName,
				Severity:    Warn,
				Message:     "host opencode v3 has no mapped sandbox image (available: :v1 for major 1, :v2 for major 2)",
				InstallHint: "Install opencode major 1 or 2, or pass --image to `uf sandbox` explicitly",
			},
		},
		{
			name:          "missing opencode under default severities attributes the exit to core tools",
			opencodeFound: false,
			want: CheckResult{
				Name:        sandboxVersionName,
				Severity:    Warn,
				Message:     "opencode not found — cannot detect the host opencode major",
				InstallHint: "Install opencode so `uf sandbox` can auto-select a matching image tag",
				InstallURL:  "https://opencode.ai/docs",
			},
			wantRunErr:      true,
			wantFailedNames: []string{"opencode"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := sandboxVersionRunRig(t, tt.opencodeFound, tt.versionOutput, tt.toolSeverities)

			report, err := Run(opts)
			if report == nil {
				t.Fatal("Run returned nil report")
			}
			if (err != nil) != tt.wantRunErr {
				t.Errorf("Run error = %v, want error presence = %v", err, tt.wantRunErr)
			}

			got := findSandboxVersionResult(t, report)
			if got != tt.want {
				t.Errorf("sandbox-version result = %+v, want %+v", got, tt.want)
			}

			if tt.wantRunErr {
				// The exit code is non-zero, but only the Core Tools
				// opencode check may own a Fail — the sandbox-version
				// Warn must not add one of its own.
				var failed []CheckResult
				for _, g := range report.Groups {
					for _, r := range g.Results {
						if r.Severity == Fail {
							failed = append(failed, r)
						}
					}
				}
				matches := len(failed) == len(tt.wantFailedNames)
				if matches {
					for _, wantName := range tt.wantFailedNames {
						present := false
						for _, r := range failed {
							if r.Name == wantName {
								present = true
								break
							}
						}
						if !present {
							matches = false
							break
						}
					}
				}
				if !matches {
					names := make([]string, 0, len(failed))
					for _, r := range failed {
						names = append(names, r.Name)
					}
					t.Errorf("failed checks = %v, want exactly %v", names, tt.wantFailedNames)
				}
				return
			}

			// A Warn (or Pass) from the sandbox-version check must not
			// change the exit code: no check may report Fail.
			if report.Summary.Failed != 0 {
				t.Errorf("expected 0 failures so the Warn leaves the exit code 0, got %d", report.Summary.Failed)
			}
		})
	}
}

// TestDoctorRun_SandboxVersion_JSONSerialization pins SBX-FR-050's
// `uf doctor --format json` machine contract: the check serializes as a
// result object carrying `name` ("sandbox version"), lowercase
// `severity` ("pass" or "warn"), and `message`, with `detail`,
// `install_hint`, and `install_url` omitted when empty — and the run
// still exits 0. Each row pins one outcome's exact key set, so an
// optional field that regresses to always-present (or a required field
// that goes missing) fails the test.
func TestDoctorRun_SandboxVersion_JSONSerialization(t *testing.T) {
	tests := []struct {
		name            string
		opencodeFound   bool
		versionOutput   string
		toolSeverities  map[string]string
		wantSeverity    string
		wantMessage     string
		wantDetail      string
		wantInstallHint string
		wantInstallURL  string
	}{
		{
			name:          "v2 host serializes pass with detail and no hints",
			opencodeFound: true,
			versionOutput: "opencode 2.0.1\n",
			wantSeverity:  "pass",
			wantMessage:   fmt.Sprintf("host opencode v2 → sandbox image :v2 (%s)", sandbox.DefaultImageV2),
			wantDetail:    "/usr/local/bin/opencode",
		},
		{
			name:          "unparseable output serializes warn with detail",
			opencodeFound: true,
			versionOutput: "opencode x.y.z\n",
			wantSeverity:  "warn",
			wantMessage:   "opencode version output could not be parsed — cannot map to a sandbox image tag",
			wantDetail:    `invalid opencode version output: "opencode x.y.z"`,
		},
		{
			name:            "unmapped major serializes warn with install hint only",
			opencodeFound:   true,
			versionOutput:   "opencode 3.0.0\n",
			wantSeverity:    "warn",
			wantMessage:     "host opencode v3 has no mapped sandbox image (available: :v1 for major 1, :v2 for major 2)",
			wantInstallHint: "Install opencode major 1 or 2, or pass --image to `uf sandbox` explicitly",
		},
		{
			name:            "missing opencode serializes warn with hint and url",
			opencodeFound:   false,
			toolSeverities:  map[string]string{"opencode": "optional"},
			wantSeverity:    "warn",
			wantMessage:     "opencode not found — cannot detect the host opencode major",
			wantInstallHint: "Install opencode so `uf sandbox` can auto-select a matching image tag",
			wantInstallURL:  "https://opencode.ai/docs",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := sandboxVersionRunRig(t, tt.opencodeFound, tt.versionOutput, tt.toolSeverities)
			opts.Format = "json"

			report, err := Run(opts)
			if report == nil {
				t.Fatal("Run returned nil report")
			}
			// The JSON scenario requires exit 0 alongside the payload.
			if err != nil {
				t.Fatalf("Run returned error: %v", err)
			}
			if report.Summary.Failed != 0 {
				t.Fatalf("expected 0 failures so doctor exits 0, got %d", report.Summary.Failed)
			}

			var buf bytes.Buffer
			if err := FormatJSON(report, &buf); err != nil {
				t.Fatalf("FormatJSON: %v", err)
			}

			var rendered struct {
				Groups []struct {
					Name    string            `json:"name"`
					Results []json.RawMessage `json:"results"`
				} `json:"groups"`
			}
			if err := json.Unmarshal(buf.Bytes(), &rendered); err != nil {
				t.Fatalf("rendered report is not valid JSON: %v", err)
			}

			var resultRaw json.RawMessage
			found := false
			for _, g := range rendered.Groups {
				if g.Name != sandboxGroupName {
					continue
				}
				if len(g.Results) != 1 {
					t.Fatalf("%q group carries %d results, want exactly 1", sandboxGroupName, len(g.Results))
				}
				resultRaw = g.Results[0]
				found = true
			}
			if !found {
				t.Fatalf("rendered report lacks the %q group", sandboxGroupName)
			}

			// Exact key set: the three required fields plus each
			// optional field only when the row expects a value.
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(resultRaw, &fields); err != nil {
				t.Fatalf("rendered result is not a JSON object: %v", err)
			}
			wantKeys := map[string]bool{
				"name":     true,
				"severity": true,
				"message":  true,
			}
			if tt.wantDetail != "" {
				wantKeys["detail"] = true
			}
			if tt.wantInstallHint != "" {
				wantKeys["install_hint"] = true
			}
			if tt.wantInstallURL != "" {
				wantKeys["install_url"] = true
			}
			keysMatch := len(fields) == len(wantKeys)
			if keysMatch {
				for key := range wantKeys {
					if _, ok := fields[key]; !ok {
						keysMatch = false
						break
					}
				}
			}
			if !keysMatch {
				got := make([]string, 0, len(fields))
				for key := range fields {
					got = append(got, key)
				}
				t.Errorf("serialized result keys = %v, want exactly %v (empty optional fields must be omitted)", got, wantKeys)
			}

			var serialized struct {
				Name        string `json:"name"`
				Severity    string `json:"severity"`
				Message     string `json:"message"`
				Detail      string `json:"detail"`
				InstallHint string `json:"install_hint"`
				InstallURL  string `json:"install_url"`
			}
			if err := json.Unmarshal(resultRaw, &serialized); err != nil {
				t.Fatalf("rendered result does not unmarshal: %v", err)
			}
			if serialized.Name != sandboxVersionName {
				t.Errorf("serialized name = %q, want %q", serialized.Name, sandboxVersionName)
			}
			if serialized.Severity != tt.wantSeverity {
				t.Errorf("serialized severity = %q, want %q", serialized.Severity, tt.wantSeverity)
			}
			if serialized.Message != tt.wantMessage {
				t.Errorf("serialized message = %q, want %q", serialized.Message, tt.wantMessage)
			}
			if serialized.Detail != tt.wantDetail {
				t.Errorf("serialized detail = %q, want %q", serialized.Detail, tt.wantDetail)
			}
			if serialized.InstallHint != tt.wantInstallHint {
				t.Errorf("serialized install_hint = %q, want %q", serialized.InstallHint, tt.wantInstallHint)
			}
			if serialized.InstallURL != tt.wantInstallURL {
				t.Errorf("serialized install_url = %q, want %q", serialized.InstallURL, tt.wantInstallURL)
			}
		})
	}
}
