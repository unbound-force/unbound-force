package scaffold

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// fakeOpencodeOnPath writes a fake opencode executable that prints version
// and prepends its directory to PATH, so the production LookPath resolution
// and the helper's default exec.CommandContext boundary run it for real
// (shim precedent: runtimeversion's TestProbe_DefaultsResolveAndRunARealCommand).
// The version strings passed here are test constants, never operator input.
func fakeOpencodeOnPath(t *testing.T, version string) {
	t.Helper()
	binDir := t.TempDir()
	script := filepath.Join(binDir, "opencode")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '"+version+"\\n'\n"), 0o755); err != nil {
		t.Fatalf("write fake opencode: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestRuntimeProbeSeam_RegistrationSurfaceDelegatesToHelper is the DE-007
// seam verification for the shared runtimeversion helper (task 2.5,
// SC-FR-025, design D1): a prose-to-tool migration increment must verify, in
// the same increment, the seams it creates. The three layers, mapped to this
// seam:
//
//   - Registration surface (this test plus
//     TestRuntimeProbeSeam_NoSecondVersionDetectorAnywhere): the scaffold
//     gate's production probe — Options.RuntimeProbe's default — delegates
//     to runtimeversion.Probe for both supported majors, and nothing outside
//     the leaf package runs its own opencode version probe. Doctor's
//     node/npm parsing already delegates to runtimeversion.Parse (its
//     private parseExactSemver mirror was deleted in this change), its
//     opencode check reports the installed major through the helper via
//     its own RuntimeProbe seam (SC-FR-030, task 3.1), and the installer
//     runs no opencode version command at all (its post-install summary,
//     task 4.2, reports through the helper) — the guard test keeps all
//     three that way.
//   - Documented output shape: the helper's Result{Major, Version} — the
//     major-version result type every consumer branches on — is pinned
//     exactly at the delegation seam, including the "v1"/"v2" rendering the
//     doctor text contract (SC-FR-030) consumes.
//   - Write→read round-trip (TestRuntimeProbeSeam_WriteReadRoundTrip): a v1
//     runtime on PATH drives the scaffold emission through the production
//     probe — no stub — and the helper reads the same runtime back
//     reporting major 1.
func TestRuntimeProbeSeam_RegistrationSurfaceDelegatesToHelper(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the shell-script shim is unix-only")
	}
	for _, test := range []struct {
		name    string
		version string
		want    runtimeversion.Result
	}{
		{
			name:    "v1",
			version: "1.19.6",
			want: runtimeversion.Result{
				Major:   runtimeversion.MajorV1,
				Version: runtimeversion.Version{Major: 1, Minor: 19, Patch: 6},
			},
		},
		{
			name:    "v2",
			version: "2.6.6",
			want: runtimeversion.Result{
				Major:   runtimeversion.MajorV2,
				Version: runtimeversion.Version{Major: 2, Minor: 6, Patch: 6},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			fakeOpencodeOnPath(t, test.version)

			// The scaffold gate's production probe, exactly as
			// resolveEmissionMajor invokes it: the scaffold's LookPath seam
			// plus the parsed default bound.
			got, err := defaultRuntimeProbe(exec.LookPath, runtimeversion.DefaultTimeout)
			if err != nil {
				t.Fatalf("defaultRuntimeProbe() error: %v", err)
			}
			// The helper directly, zero options: its own production wiring.
			helper, err := runtimeversion.Probe(runtimeversion.Options{})
			if err != nil {
				t.Fatalf("runtimeversion.Probe() error: %v", err)
			}
			if got != helper {
				t.Errorf("the scaffold gate's default probe drifted from the helper: defaultRuntimeProbe() = %+v, runtimeversion.Probe() = %+v", got, helper)
			}
			// Documented output shape: the exact Result every consumer
			// branches on.
			if got != test.want {
				t.Errorf("defaultRuntimeProbe() = %+v, want %+v", got, test.want)
			}
			// Major.String is the documented operator-facing rendering the
			// doctor text output contract (SC-FR-030) consumes; the subtest
			// name is that rendering.
			if got.Major.String() != test.name {
				t.Errorf("Major.String() = %q, want %q", got.Major.String(), test.name)
			}
		})
	}
}

// TestRuntimeProbeSeam_NoSecondVersionDetectorAnywhere is the registration
// surface's structural layer: internal/runtimeversion is the single opencode
// version decision point (SC-FR-025, design D1), so no other non-test Go
// source under internal/ or cmd/ may run its own opencode version probe. The
// guard parses every file and flags the command shapes a second detector
// needs — a call or composite literal carrying both the "opencode" and
// "--version" string literals as sibling elements (how every other version
// command in this repo is written, including doctor's toolSpec versionCmd
// slices), and any string literal embedding "opencode --version" (the
// shell-string exec form). Comments are not parsed into the AST, so prose
// cannot false-positive. The predicate's own positive and negative cases are
// pinned by TestOpencodeVersionDetectorViolations_FlagsDetectorShapes so the
// repo scan cannot pass vacuously.
func TestRuntimeProbeSeam_NoSecondVersionDetectorAnywhere(t *testing.T) {
	root := findProjectRoot(t)
	if root == "" {
		t.Fatalf("project root not found; cannot scan for second version detectors")
	}

	var violations []string
	for _, top := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				// The leaf package is the one sanctioned detector (design D1).
				if path == filepath.Join(root, "internal", "runtimeversion") {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			source, readErr := os.ReadFile(path)
			if readErr != nil {
				return fmt.Errorf("read %s: %w", path, readErr)
			}
			file, parseErr := parser.ParseFile(token.NewFileSet(), path, source, 0)
			if parseErr != nil {
				return fmt.Errorf("parse %s: %w", path, parseErr)
			}
			violations = append(violations, opencodeVersionDetectorViolations(path, file)...)
			return nil
		})
		if err != nil {
			t.Fatalf("scan %s under the project root: %v", top, err)
		}
	}
	for _, violation := range violations {
		t.Errorf("second opencode version detector (SC-FR-025, design D1): %s", violation)
	}
}

// opencodeVersionDetectorViolations reports the opencode version-probe
// command shapes in one parsed Go source file: any call or composite literal
// carrying both the "opencode" and "--version" string literals as sibling
// elements (call arguments, version-command slices), and any string literal
// embedding "opencode --version" (the shell-string exec form and hand-rolled
// probe error text). Only executable literals can trip — comments are not
// part of the parsed AST.
func opencodeVersionDetectorViolations(path string, file *ast.File) []string {
	var violations []string
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.BasicLit:
			if node.Kind != token.STRING {
				return true
			}
			value := unquoteStringLiteral(node.Value)
			if strings.Contains(value, "opencode --version") {
				violations = append(violations, fmt.Sprintf("%s: string literal %q embeds the opencode version probe command; gate on internal/runtimeversion instead", path, value))
			}
		case *ast.CallExpr:
			if hasSiblingStringLiterals(node.Args, "opencode", "--version") {
				violations = append(violations, fmt.Sprintf("%s: call passes \"opencode\" and \"--version\" as literal arguments; delegate to internal/runtimeversion instead", path))
			}
		case *ast.CompositeLit:
			if hasSiblingStringLiterals(node.Elts, "opencode", "--version") {
				violations = append(violations, fmt.Sprintf("%s: composite literal carries \"opencode\" and \"--version\" as sibling elements; delegate to internal/runtimeversion instead", path))
			}
		}
		return true
	})
	return violations
}

// hasSiblingStringLiterals reports whether both wantA and wantB appear as
// direct string-literal elements of exprs (call arguments or composite
// literal elements) — the shape every version command in this repo uses,
// from opts.ExecCmd(name, "--version") calls to toolSpec versionCmd slices.
func hasSiblingStringLiterals(exprs []ast.Expr, wantA, wantB string) bool {
	hasA, hasB := false, false
	for _, expr := range exprs {
		lit, ok := expr.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		switch unquoteStringLiteral(lit.Value) {
		case wantA:
			hasA = true
		case wantB:
			hasB = true
		}
	}
	return hasA && hasB
}

// TestOpencodeVersionDetectorViolations_FlagsDetectorShapes is the guard's
// negative proof (DE-007): the scan predicates must flag every second-
// detector command shape and leave the legitimate sibling calls — node/npm
// version checks, the plugin probe, presence lookups — untouched. Without
// this pin, the repo scan above could pass vacuously on a predicate that
// matches nothing.
func TestOpencodeVersionDetectorViolations_FlagsDetectorShapes(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		wantHits int
	}{
		{
			name:     "call with opencode and --version literals is flagged",
			source:   "package x\nfunc f() { exec(\"opencode\", \"--version\") }",
			wantHits: 1,
		},
		{
			name:     "version command slice is flagged",
			source:   "package x\nvar cmd = []string{\"opencode\", \"--version\"}",
			wantHits: 1,
		},
		{
			name:     "shell-string form is flagged",
			source:   "package x\nfunc f() { sh(\"-c\", \"opencode --version\") }",
			wantHits: 1,
		},
		{
			name:     "hand-rolled probe error text is flagged",
			source:   "package x\nfunc f() { errors.New(\"opencode --version failed\") }",
			wantHits: 1,
		},
		{
			name:     "node version check call is not flagged",
			source:   "package x\nfunc f() { check(\"node\", \"--version\") }",
			wantHits: 0,
		},
		{
			name:     "plugin probe command is not flagged",
			source:   "package x\nfunc f() { probe(dir, \"opencode\", \"debug\", \"config\") }",
			wantHits: 0,
		},
		{
			name:     "presence lookup is not flagged",
			source:   "package x\nfunc f() { lookPath(\"opencode\") }",
			wantHits: 0,
		},
		{
			name:     "node version command slice is not flagged",
			source:   "package x\nvar cmd = []string{\"node\", \"--version\"}",
			wantHits: 0,
		},
		{
			name:     "comment mention is not flagged",
			source:   "package x // run opencode --version manually\nvar a int",
			wantHits: 0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "case.go", test.source, 0)
			if err != nil {
				t.Fatalf("parse case source: %v", err)
			}
			violations := opencodeVersionDetectorViolations("case.go", file)
			if len(violations) != test.wantHits {
				t.Errorf("opencodeVersionDetectorViolations() = %v, want %d violation(s)", violations, test.wantHits)
			}
		})
	}
}

// unquoteStringLiteral returns a Go string literal's value, falling back to
// the raw token when unquoting fails.
func unquoteStringLiteral(value string) string {
	if unquoted, err := strconv.Unquote(value); err == nil {
		return unquoted
	}
	return value
}

// TestRuntimeProbeSeam_WriteReadRoundTrip is the DE-007 write→read
// round-trip layer (task 2.5): it emits a v1-shaped config through the
// scaffold path with the production probe — Options.RuntimeProbe left nil,
// so defaultRuntimeProbe delegates to runtimeversion.Probe, which resolves
// and really executes the fake v1 binary — then sniffs the same runtime
// back through the helper. The write leg must produce the committed v1
// golden byte-for-byte (SC-FR-027's golden, same maximal environment as the
// drift matrix), and the read leg must report major 1 with the exact
// version the fake binary printed.
func TestRuntimeProbeSeam_WriteReadRoundTrip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the shell-script shim is unix-only")
	}
	fakeOpencodeOnPath(t, "1.19.6")

	dir := t.TempDir()
	writeManagedPluginSources(t, dir)

	// LookPath seam: opencode resolves through the real PATH (finding the
	// fake v1 binary) exactly as production would; the MCP tools resolve to
	// the deterministic maximal environment so the emission byte-matches the
	// v1 golden.
	stubbed := stubScaffoldLookPath(maxEmissionTools())
	lookPath := func(name string) (string, error) {
		if name == "opencode" {
			return exec.LookPath(name)
		}
		return stubbed(name)
	}

	// WRITE: the scaffold path with the production probe (no stub).
	opts := &Options{TargetDir: dir, LookPath: lookPath}
	results := configureOpencodeJSON(opts)
	if len(results) != 1 || results[0].action != "created" {
		t.Fatalf("emission through the production probe must succeed with action 'created', got %v", results)
	}
	emitted, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatalf("read emitted opencode.json: %v", err)
	}
	if msg := emissionGoldenDrift(runtimeversion.MajorV1, emitted); msg != "" {
		t.Errorf("write leg: %s", msg)
	}

	// v1 shape markers (SC-FR-025 "v2 project not produced on v1"): the
	// golden byte-match above is the strong pin; these make the shape
	// legible at the seam.
	var ocMap map[string]json.RawMessage
	if err := json.Unmarshal(emitted, &ocMap); err != nil {
		t.Fatalf("parse emitted opencode.json: %v", err)
	}
	if _, ok := ocMap["plugin"]; !ok {
		t.Error("emitted opencode.json must carry the v1 'plugin' array")
	}
	mcpRaw, ok := ocMap["mcp"]
	if !ok {
		t.Fatalf("emitted opencode.json must carry the v1 'mcp' map")
	}
	var mcpMap map[string]json.RawMessage
	if err := json.Unmarshal(mcpRaw, &mcpMap); err != nil {
		t.Fatalf("parse emitted mcp map: %v", err)
	}
	if _, ok := mcpMap["servers"]; ok {
		t.Error("v1 emission must not nest mcp.servers (v2-only shape)")
	}
	for _, server := range []string{"dewey", "replicator"} {
		if _, ok := mcpMap[server]; !ok {
			t.Errorf("v1 emission must carry mcp.%s", server)
		}
	}
	for _, v2Only := range []string{"plugins", "permissions", "experimental"} {
		if _, ok := ocMap[v2Only]; ok {
			t.Errorf("v1 emission must not carry the v2-only %q key", v2Only)
		}
	}

	// READ: sniff the same runtime back through the helper, zero options —
	// the same production wiring the write leg's gate used.
	result, err := runtimeversion.Probe(runtimeversion.Options{})
	if err != nil {
		t.Fatalf("runtimeversion.Probe() error: %v", err)
	}
	want := runtimeversion.Result{
		Major:   runtimeversion.MajorV1,
		Version: runtimeversion.Version{Major: 1, Minor: 19, Patch: 6},
	}
	if result != want {
		t.Errorf("read leg: runtimeversion.Probe() = %+v, want %+v", result, want)
	}
}
