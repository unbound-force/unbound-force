// Package setup implements automated tool chain installation for
// the Unbound Force development environment. It detects existing
// version managers, installs missing tools through the appropriate
// manager, configures Replicator, and scaffolds project files.
// All external dependencies are injected for testability per
// Constitution Principle IV.
package setup

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/unbound-force/unbound-force/internal/config"
	"github.com/unbound-force/unbound-force/internal/doctor"
	"github.com/unbound-force/unbound-force/internal/runtimeversion"
	"github.com/unbound-force/unbound-force/internal/scaffold"
	"github.com/unbound-force/unbound-force/internal/textutil"
)

// Options configures a setup run. All external dependencies are
// injected as function fields for testability.
type Options struct {
	// TargetDir is the project directory to set up.
	TargetDir string

	// DryRun prints what would be done without executing.
	DryRun bool

	// YesFlag skips curl|bash confirmation prompts.
	YesFlag bool

	// IsTTY returns whether stdout is a terminal (for interactive prompts).
	IsTTY func() bool

	// Stdout is the writer for output.
	Stdout io.Writer

	// Stderr is the writer for progress messages.
	Stderr io.Writer

	// LookPath finds a binary in PATH.
	LookPath func(string) (string, error)

	// ExecCmd runs a command and returns combined output.
	ExecCmd func(name string, args ...string) ([]byte, error)

	// EvalSymlinks resolves symlinks.
	EvalSymlinks func(string) (string, error)

	// Getenv reads an environment variable.
	Getenv func(string) string

	// ReadFile reads a file's contents.
	ReadFile func(string) ([]byte, error)

	// WriteFile writes data to a file atomically.
	WriteFile func(string, []byte, os.FileMode) error

	// GOOS overrides the detected operating system for testability.
	// Defaults to runtime.GOOS when empty.
	GOOS string

	// Version is the current uf binary version (e.g., "0.12.0").
	// Set by the CLI from the build-time version variable.
	// NOT used for companion tool RPM URLs — use ResolveRelease instead.
	Version string

	// ResolveRelease resolves the latest release tag for a GitHub
	// repository (e.g., "unbound-force/gaze" → "0.15.0"). Returns
	// the version string without the "v" prefix. Returns an error
	// if resolution fails (network, no releases, invalid format).
	ResolveRelease func(repo string) (string, error)

	// PackageManager is the preferred package manager from config.
	// Valid: "auto", "homebrew", "dnf", "apt", "manual".
	PackageManager string

	// SkipTools lists tool names to skip during setup.
	SkipTools []string

	// ToolMethods provides per-tool install method overrides from config.
	ToolMethods map[string]config.ToolConfig

	// EmbeddingModel is the embedding model name from config.
	// Defaults to "granite-embedding:30m".
	EmbeddingModel string

	// EmbeddingDimensions is the embedding vector dimension from config.
	// Defaults to 256.
	EmbeddingDimensions int

	// OpencodeMajor is the raw --opencode flag value (SETUP-FR-002).
	// It is only ever read by resolveRequestedMajor; no downstream
	// command, config write, or environment variable sees it.
	OpencodeMajor string

	// OpencodeMajorGiven reports whether the --opencode flag was
	// provided at all. False means the flag was absent and the
	// installer takes the default (v1) path — v2 stays opt-in until
	// cutover (FR-019). When true, Run validates OpencodeMajor
	// fail-closed before any install or detection step: exactly "v1"
	// or "v2", case-sensitive, no default fallback, no partial state.
	OpencodeMajorGiven bool

	// NpmTimeoutSeconds bounds each npm network step of the opencode
	// v2 install path (SETUP-FR-002) as a raw string: empty means the
	// 120-second default, and a value outside the accepted
	// 1-to-900-second range fails fast when the v2 install path
	// starts, before any network step. A string keeps non-numeric
	// values nameable in the fail-fast error instead of dying in
	// YAML decode; goccy/go-yaml coerces bare numbers ("150", "7.5")
	// into the string field.
	NpmTimeoutSeconds string

	// ExecBounded runs a command bound by ctx and returns combined
	// output (default: exec.CommandContext). The ctx deadline both
	// kills a hung process and, through the caller's ctx.Err()
	// check, classifies step expiry (SETUP-FR-002 network bounds).
	ExecBounded func(ctx context.Context, name string, args ...string) ([]byte, error)

	// ProbeTimeoutSeconds bounds the opencode version probe behind
	// the post-install major report (SETUP-FR-002) as a raw string
	// merged from the shared scaffold config key — one knob for the
	// same helper across commands. Empty means the 5-second default,
	// and a value outside the accepted 1-to-60-second range fails
	// closed at the report through runtimeversion.ParseTimeout,
	// naming the received value and the accepted bounds, instead of
	// clamping or hanging (SC-FR-025). A string keeps non-numeric
	// values nameable in the fail-closed warning instead of dying in
	// YAML decode.
	ProbeTimeoutSeconds string

	// RuntimeProbe reports the opencode runtime's major version line
	// through the shared internal/runtimeversion helper — the single
	// version decision point (SC-FR-025, design D1). It receives the
	// setup LookPath seam and the parsed probe bound. The default
	// (defaultRuntimeProbe) delegates to runtimeversion.Probe, so the
	// installer never grows its own version detector; the post-install
	// major report (SETUP-FR-002) consumes the result to name the
	// installed major and exact version. Tests stub this field instead
	// of installing a binary. The default binds at the report call
	// site (printInstalledOpenCodeMajor), not in defaults(): the extra
	// branch there tipped defaults over the CRAP gate.
	RuntimeProbe func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error)
}

// defaults fills zero-value fields with production implementations.
func (o *Options) defaults() {
	if o.TargetDir == "" {
		o.TargetDir, _ = os.Getwd()
	}
	if o.Stdout == nil {
		o.Stdout = os.Stdout
	}
	if o.Stderr == nil {
		o.Stderr = os.Stderr
	}
	if o.LookPath == nil {
		o.LookPath = exec.LookPath
	}
	if o.ExecCmd == nil {
		o.ExecCmd = defaultExecCmd
	}
	if o.EvalSymlinks == nil {
		o.EvalSymlinks = filepath.EvalSymlinks
	}
	if o.Getenv == nil {
		o.Getenv = os.Getenv
	}
	if o.ReadFile == nil {
		o.ReadFile = os.ReadFile
	}
	if o.WriteFile == nil {
		o.WriteFile = atomicWriteFile
	}
	if o.IsTTY == nil {
		o.IsTTY = func() bool { return false }
	}
	if o.GOOS == "" {
		o.GOOS = runtime.GOOS
	}
	if o.ResolveRelease == nil {
		o.ResolveRelease = o.defaultResolveRelease
	}
	if o.ExecBounded == nil {
		// The ctx deadline both kills a hung process and, through
		// the caller's ctx.Err() check, classifies step expiry
		// (SETUP-FR-002). Defined inline with the other defaults
		// so the exec contract lives in one place.
		o.ExecBounded = func(ctx context.Context, name string, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, name, args...).CombinedOutput()
		}
	}
}

// defaultExecCmd is the production implementation of ExecCmd.
func defaultExecCmd(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

// defaultRuntimeProbe is the production RuntimeProbe: it delegates to
// runtimeversion.Probe, the single version decision point (SC-FR-025,
// design D1). setup MUST NOT grow a second version detector; this
// wrapper only adapts the setup LookPath seam and the parsed probe
// bound to the helper's Options.
func defaultRuntimeProbe(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
	return runtimeversion.Probe(runtimeversion.Options{
		LookPath: lookPath,
		Timeout:  timeout,
	})
}

// repoPattern validates the GitHub "owner/repo" format per D7.
var repoPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+/[a-zA-Z0-9._-]+$`)

// semverPattern validates a basic semver version string (major.minor.patch)
// with bounded digit counts per D3.
var semverPattern = regexp.MustCompile(`^[0-9]{1,5}\.[0-9]{1,5}\.[0-9]{1,5}$`)

// defaultResolveRelease is the production implementation of ResolveRelease.
// It invokes `gh release view --repo {repo} --json tagName -q .tagName`
// and validates the returned tag per D1, D3, D7.
func (o *Options) defaultResolveRelease(repo string) (string, error) {
	// D7: validate repo parameter format before passing to ExecCmd.
	if !repoPattern.MatchString(repo) {
		return "", fmt.Errorf("invalid repository format %q: must match owner/repo", repo)
	}

	out, err := o.ExecCmd("gh", "release", "view", "--repo", repo, "--json", "tagName", "-q", ".tagName")
	if err != nil {
		return "", fmt.Errorf("resolve latest release for %s: %w", repo, err)
	}

	// D3 step 0: trim whitespace (including trailing newlines from ExecCmd).
	tag := strings.TrimSpace(string(out))

	// D3 step 1: strip leading "v" prefix.
	tag = strings.TrimPrefix(tag, "v")

	// D3 step 2: reject tags longer than 20 characters (defense-in-depth).
	// Checked before semver regex for early rejection of oversized input.
	if len(tag) > 20 {
		return "", fmt.Errorf("resolve latest release for %s: release tag too long (%d chars)", repo, len(tag))
	}

	// D3 step 3: verify basic semver format.
	if !semverPattern.MatchString(tag) {
		return "", fmt.Errorf("resolve latest release for %s: invalid release tag format %q", repo, tag)
	}

	return tag, nil
}

// stepResult tracks the outcome of a setup step.
// The output field captures stdout+stderr from CombinedOutput()
// for diagnostic reporting when a step fails.
type stepResult struct {
	name   string
	action string // "installed", "already installed", "skipped", "failed"
	detail string
	err    error
	output []byte // captured stdout+stderr from CombinedOutput()
}

// Default embedding model constants — used when config does not
// override. IBM Granite, Apache 2.0, permissibly licensed training data.
const (
	defaultEmbeddingModel = "granite-embedding:30m"
	defaultEmbeddingDim   = "256"
)

// embeddingModel returns the configured or default embedding model name.
func (o *Options) embeddingModel() string {
	if o.EmbeddingModel != "" {
		return o.EmbeddingModel
	}
	return defaultEmbeddingModel
}

// embeddingDim returns the configured or default embedding dimension as a string.
func (o *Options) embeddingDim() string {
	if o.EmbeddingDimensions > 0 {
		return strconv.Itoa(o.EmbeddingDimensions)
	}
	return defaultEmbeddingDim
}

// shouldSkipTool returns true if the tool should be skipped
// based on the config skip list or per-tool method override.
func (o *Options) shouldSkipTool(toolName string) bool {
	for _, s := range o.SkipTools {
		if s == toolName {
			return true
		}
	}
	if o.ToolMethods != nil {
		if tc, ok := o.ToolMethods[toolName]; ok && tc.Method == "skip" {
			return true
		}
	}
	if o.PackageManager == "manual" {
		// In manual mode, skip tools with auto method (no per-tool override).
		if o.ToolMethods == nil {
			return true
		}
		if tc, ok := o.ToolMethods[toolName]; !ok || tc.Method == "" || tc.Method == "auto" {
			return true
		}
	}
	return false
}

// toolMethod returns the configured install method for a tool,
// or "auto" if no override is set.
func (o *Options) toolMethod(toolName string) string {
	if o.ToolMethods != nil {
		if tc, ok := o.ToolMethods[toolName]; ok && tc.Method != "" {
			return tc.Method
		}
	}
	return "auto"
}

// resolveMethod resolves the effective install method for a tool by
// applying the precedence chain: per-tool override > global
// PackageManager preference > environment-aware auto detection.
// The fallbacks parameter defines the tool's preferred install
// methods in priority order (e.g., ["homebrew", "dnf", "go"]).
// For auto mode, resolveMethod returns the first fallback whose
// package manager is detected in the environment. This eliminates
// duplicated auto-mode fallback blocks in each install function.
func (o *Options) resolveMethod(toolName string, env doctor.DetectedEnvironment, fallbacks ...string) string {
	// (1) Per-tool override takes precedence.
	if method := o.toolMethod(toolName); method != "auto" {
		return method
	}

	// (2) Global PackageManager preference.
	switch o.PackageManager {
	case "homebrew", "dnf":
		return o.PackageManager
	case "apt":
		// apt support not yet implemented — inform the user and
		// fall through to auto-mode (D1, D5).
		fmt.Fprintf(o.Stderr, "apt support not yet implemented, using auto-mode fallback\n")
	}

	// (3) Auto-mode: return the first fallback whose manager is
	// detected in the environment.
	managerMap := map[string]doctor.ManagerKind{
		"homebrew": doctor.ManagerHomebrew,
		"dnf":      doctor.ManagerDnf,
	}
	for _, fb := range fallbacks {
		mgr, needsManager := managerMap[fb]
		if !needsManager {
			// Methods like "go" don't need a package manager —
			// they're always available as a fallback.
			return fb
		}
		if doctor.HasManager(env, mgr) {
			return fb
		}
	}

	return "skip"
}

// installViaBrew installs a tool using Homebrew. Returns a stepResult
// with the outcome. Uses opts.ExecCmd for testability per Constitution
// Principle IV.
func installViaBrew(opts *Options, toolName string, brewFormula string) stepResult {
	if opts.DryRun {
		return stepResult{
			name:   toolName,
			action: "dry-run",
			detail: "Would install: brew install " + brewFormula,
		}
	}
	if out, err := opts.ExecCmd("brew", "install", brewFormula); err != nil {
		return stepResult{
			name:   toolName,
			action: "failed",
			detail: "brew install failed",
			err:    fmt.Errorf("brew install %s: %w", brewFormula, err),
			output: out,
		}
	}
	return stepResult{name: toolName, action: "installed", detail: "via Homebrew"}
}

// installViaGo installs a Go binary tool using `go install`. Returns
// a stepResult with the outcome. Uses opts.LookPath and opts.ExecCmd
// for testability per Constitution Principle IV (D3).
func installViaGo(opts *Options, toolName, goModule string) stepResult {
	// Check if Go is available in PATH.
	if _, err := opts.LookPath("go"); err != nil {
		return stepResult{
			name:   toolName,
			action: "skipped",
			detail: "Go not available. Install Go or use Homebrew/dnf.",
		}
	}

	if opts.DryRun {
		return stepResult{
			name:   toolName,
			action: "dry-run",
			detail: "Would install: go install " + goModule + "@latest",
		}
	}

	if out, err := opts.ExecCmd("go", "install", goModule+"@latest"); err != nil {
		return stepResult{
			name:   toolName,
			action: "failed",
			detail: "go install failed — try: go install " + goModule + "@latest",
			err:    fmt.Errorf("go install %s: %w", goModule, err),
			output: out,
		}
	}
	return stepResult{name: toolName, action: "installed", detail: "via go install"}
}

// stepDef defines a single setup step for data-driven dispatch.
// Each step has a display name, a skip-tool key, an install function,
// and optional gate and effect callbacks. This struct replaces the
// repetitive if/else blocks in Run(), reducing cyclomatic complexity
// per CS-004 (DRY) and CS-010 (single responsibility).
type stepDef struct {
	// name is the display name shown in progress output (e.g., "OpenCode").
	name string

	// tool is the key passed to shouldSkipTool (e.g., "opencode").
	// Empty string means the step is never skipped by tool config.
	tool string

	// install executes the step and returns its result.
	install func(*Options, doctor.DetectedEnvironment) stepResult

	// gate returns true if the step should run. When non-nil and
	// returning false, the step is skipped with "prerequisite not met".
	gate func() bool

	// gateDetail overrides the default "prerequisite not met" skip
	// detail when the gate returns false.
	gateDetail string

	// effect is called after a successful install to update mutable
	// state (e.g., setting nodeAvailable based on the result).
	effect func(stepResult)
}

// Run executes the full setup workflow per FR-021/030/032/034/035.
func Run(opts Options) error {
	opts.defaults()

	// The --opencode value is validated before any install or
	// detection step (SETUP-FR-002): an invalid request aborts with
	// an error naming the received value and the accepted set, with
	// no default fallback and no partial state.
	if _, err := resolveRequestedMajor(opts.OpencodeMajorGiven, opts.OpencodeMajor); err != nil {
		return err
	}

	// Platform guard: Windows is not supported (FR-037).
	if runtime.GOOS == "windows" {
		return fmt.Errorf("platform not supported: doctor and setup require macOS or Linux")
	}

	// Set Ollama env vars so all embedding consumers use the same
	// embedding model. These are inherited by child processes
	// (replicator setup, dewey serve). Values come from config
	// or compiled defaults.
	_ = os.Setenv("OLLAMA_MODEL", opts.embeddingModel())
	_ = os.Setenv("OLLAMA_EMBED_DIM", opts.embeddingDim())

	// Detect environment (reuse from doctor package).
	doctorOpts := &doctor.Options{
		TargetDir:    opts.TargetDir,
		LookPath:     opts.LookPath,
		ExecCmd:      opts.ExecCmd,
		EvalSymlinks: opts.EvalSymlinks,
		Getenv:       opts.Getenv,
		ReadFile:     opts.ReadFile,
	}
	env := doctor.DetectEnvironment(doctorOpts)

	printHeader(&opts, env)

	// Mutable state tracked across steps — gate functions close
	// over these variables to enforce inter-step dependencies.
	var nodeAvailable, uvAvailable bool
	replicatorAvailable := true

	// Define all 16 steps as data. Order matters — later steps
	// may gate on state set by earlier steps' effect callbacks.
	steps := buildSteps(&opts, &nodeAvailable, &uvAvailable, &replicatorAvailable)

	results := executeSteps(&opts, env, steps)

	return printSummary(&opts, results)
}

// buildSteps constructs the ordered step definitions. Gate and effect
// closures capture mutable state pointers so inter-step dependencies
// are tracked without branching in Run().
func buildSteps(opts *Options, nodeAvailable, uvAvailable, replicatorAvailable *bool) []stepDef {
	return []stepDef{
		{name: "OpenCode", tool: "opencode", install: installOpenCode},
		{name: "GitHub CLI", tool: "gh", install: installGH},
		{name: "Gaze", tool: "gaze", install: installGaze},
		{
			name: "Node.js", tool: "node", install: ensureNodeJS,
			effect: func(r stepResult) {
				*nodeAvailable = r.err == nil && r.action != "failed"
			},
		},
		{
			name: "OpenSpec CLI", tool: "openspec", install: installOpenSpec,
			gate:       func() bool { return *nodeAvailable },
			gateDetail: "no Node.js",
		},
		{
			name: "uv", tool: "uv", install: installUV,
			effect: func(r stepResult) {
				*uvAvailable = r.err == nil && r.action != "failed"
			},
		},
		{
			name: "Specify CLI", tool: "specify", install: installSpecify,
			gate:       func() bool { return *uvAvailable },
			gateDetail: "no uv",
		},
		{
			name: "Replicator", tool: "replicator", install: installReplicator,
			effect: func(r stepResult) {
				*replicatorAvailable = r.err == nil && r.action != "failed" && r.action != "skipped"
			},
		},
		{
			name: "replicator setup",
			// No tool key — skip logic is handled entirely by the gate.
			install: func(o *Options, _ doctor.DetectedEnvironment) stepResult {
				return runReplicatorSetup(o)
			},
			gate:       func() bool { return *replicatorAvailable },
			gateDetail: "no replicator",
		},
		{name: "Ollama", tool: "ollama", install: installOllama},
		{name: "Podman", tool: "podman", install: installPodman},
		{name: "DevPod", tool: "devpod", install: installDevPod},
		{
			name: "DevPod provider",
			install: func(o *Options, _ doctor.DetectedEnvironment) stepResult {
				return configureDevPodProvider(o)
			},
		},
		{name: "Dewey", tool: "dewey", install: installDewey},
		{name: "golangci-lint", tool: "golangci-lint", install: installGolangciLint},
		{name: "govulncheck", tool: "govulncheck", install: installGovulncheck},
	}
}

// executeSteps iterates through step definitions, applying skip/gate
// logic and collecting results. This is the core dispatch loop that
// replaces the 16 repetitive if/else blocks.
func executeSteps(opts *Options, env doctor.DetectedEnvironment, steps []stepDef) []stepResult {
	total := len(steps)
	results := make([]stepResult, 0, total)

	for i, step := range steps {
		fmt.Fprintf(opts.Stdout, "  [%d/%d] %s...\n", i+1, total, step.name)

		// Check tool skip list first.
		if step.tool != "" && opts.shouldSkipTool(step.tool) {
			r := stepResult{name: step.name, action: "skipped", detail: "excluded by config"}
			results = append(results, r)
			if step.effect != nil {
				step.effect(r)
			}
			continue
		}

		// Check prerequisite gate.
		if step.gate != nil && !step.gate() {
			detail := "prerequisite not met"
			if step.gateDetail != "" {
				detail = step.gateDetail
			}
			results = append(results, stepResult{name: step.name, action: "skipped", detail: detail})
			continue
		}

		r := step.install(opts, env)
		results = append(results, r)

		if step.effect != nil {
			step.effect(r)
		}
	}

	return results
}

// printHeader writes the setup banner and detected environment.
func printHeader(opts *Options, env doctor.DetectedEnvironment) {
	fmt.Fprintln(opts.Stdout, "Unbound Force Setup")
	fmt.Fprintln(opts.Stdout, "===================")
	fmt.Fprintln(opts.Stdout)

	fmt.Fprintln(opts.Stdout, "Detected Environment")
	if len(env.Managers) > 0 {
		var parts []string
		for _, m := range env.Managers {
			parts = append(parts, fmt.Sprintf("  %s (%s)", m.Kind, strings.Join(m.Manages, ", ")))
		}
		fmt.Fprintln(opts.Stdout, strings.Join(parts, "\n"))
	} else {
		fmt.Fprintln(opts.Stdout, "  No version managers detected")
	}
	fmt.Fprintln(opts.Stdout)

	if opts.DryRun {
		fmt.Fprintln(opts.Stdout, "Dry run mode — no changes will be made")
		fmt.Fprintln(opts.Stdout)
	}

	fmt.Fprintln(opts.Stdout, "Installing...")
}

// printSummary writes step results and the completion message.
// Returns an error if any steps failed.
func printSummary(opts *Options, results []stepResult) error {
	for _, r := range results {
		printStepResult(opts.Stdout, r)
	}

	fmt.Fprintln(opts.Stdout)

	failCount := 0
	for _, r := range results {
		if r.action == "failed" {
			failCount++
		}
	}

	if failCount > 0 {
		fmt.Fprintln(opts.Stdout, "Setup partially complete. Fix the errors above, then re-run `uf setup`.")
		return fmt.Errorf("%d step(s) failed", failCount)
	}

	fmt.Fprintln(opts.Stdout, "Setup complete! Run `uf doctor` to verify.")

	// Post-install major report (SETUP-FR-002): the completion
	// summary names the installed major and exact version.
	printInstalledOpenCodeMajor(opts)

	// Embedding model alignment note.
	fmt.Fprintln(opts.Stdout)
	fmt.Fprintln(opts.Stdout, "Note: Replicator and Dewey are configured to use "+opts.embeddingModel()+".")
	fmt.Fprintln(opts.Stdout, "  Add to your shell profile for consistent behavior:")
	fmt.Fprintln(opts.Stdout, "  export OLLAMA_MODEL="+opts.embeddingModel())
	fmt.Fprintln(opts.Stdout, "  export OLLAMA_EMBED_DIM="+opts.embeddingDim())

	return nil
}

// printInstalledOpenCodeMajor prints the post-install major report
// (SETUP-FR-002): the completion summary names the installed opencode
// major and exact version, for example "OpenCode installed: v2
// (2.6.6)". The report is a statement of machine state, not of intent:
// the major comes from the shared runtimeversion helper through the
// RuntimeProbe seam — the single version decision point (SC-FR-025,
// design D1) — so the installer never grows its own version detector,
// and `uf doctor` reporting keeps following the output contract owned
// by SC-FR-030 instead of this line re-declaring its fields.
//
// A dry run installs nothing and reports nothing. A machine with no
// opencode on PATH — skipped by config, or pin-honored without a
// binary (SETUP-FR-001) — has no installed major to name, and the step
// results above already report what happened, including the detected
// manager for an honored pin. A configured probe bound that fails
// validation, or a present binary whose major cannot be verified, is
// surfaced as a stderr warning naming the error — never clamped, never
// a guessed major.
func printInstalledOpenCodeMajor(opts *Options) {
	if opts.DryRun {
		return
	}
	if _, err := opts.LookPath("opencode"); err != nil {
		return
	}
	timeout, err := runtimeversion.ParseTimeout(opts.ProbeTimeoutSeconds)
	if err != nil {
		fmt.Fprintf(opts.Stderr, "warning: %v — the installed OpenCode major was not reported\n", err)
		return
	}
	// The single default-binding point for the probe seam: defaults()
	// deliberately does not assign RuntimeProbe, because the extra
	// branch tipped defaults over the CRAP gate. The guard mirrors
	// doctor's checkOpenCodeMajor (SC-FR-030), which defends the same
	// way against callers that skip defaults().
	probe := opts.RuntimeProbe
	if probe == nil {
		probe = defaultRuntimeProbe
	}
	probed, err := probe(opts.LookPath, timeout)
	if err != nil {
		fmt.Fprintf(opts.Stderr, "warning: installed OpenCode major could not be verified: %v\n", err)
		return
	}
	fmt.Fprintf(opts.Stdout, "OpenCode installed: %s (%s)\n", probed.Major, probed.Version)
}

// installOpenCode installs OpenCode if missing per FR-022/FR-036 and
// SETUP-FR-001/002. Version-manager pins are honored before any
// install path — pin-honoring is absolute, so neither the default
// path nor the explicit --opencode v2 request installs a second
// unpinned copy on a pinning host. The explicit v2 request installs
// the pinned npm package with fail-closed integrity verification;
// the default and v1 paths keep the Homebrew/curl chain.
func installOpenCode(opts *Options, env doctor.DetectedEnvironment) stepResult {
	// Pin detection precedes every install path (SETUP-FR-001).
	pin := detectOpencodePin(opts)
	if pin.pinned {
		return opencodePinHonored(opts, pin)
	}

	// Fail closed on an invalid --opencode value here too: Run
	// already validated it, so this only fires for direct callers
	// that bypassed Run — never a silent fallback to v1.
	major, err := resolveRequestedMajor(opts.OpencodeMajorGiven, opts.OpencodeMajor)
	if err != nil {
		return stepResult{name: "OpenCode", action: "failed", detail: "invalid --opencode value", err: err}
	}

	// The explicit v2 request installs the pinned runtime even when
	// a binary is already present (npm install of the same pinned
	// version is idempotent); the default and v1 paths keep the
	// already-installed short-circuit below.
	if major == runtimeversion.MajorV2 {
		return installOpenCodeV2(opts)
	}

	if _, err := opts.LookPath("opencode"); err == nil {
		return stepResult{name: "OpenCode", action: "already installed"}
	}

	if opts.DryRun {
		if doctor.HasManager(env, doctor.ManagerHomebrew) {
			return stepResult{name: "OpenCode", action: "dry-run", detail: "Would install: brew install anomalyco/tap/opencode"}
		}
		return stepResult{name: "OpenCode", action: "dry-run", detail: "Would install: curl -fsSL https://opencode.ai/install | bash"}
	}

	// Try Homebrew first.
	if doctor.HasManager(env, doctor.ManagerHomebrew) {
		if out, err := opts.ExecCmd("brew", "install", "anomalyco/tap/opencode"); err != nil {
			return stepResult{name: "OpenCode", action: "failed", detail: "brew install failed", err: err, output: out}
		}
		return stepResult{name: "OpenCode", action: "installed", detail: "via Homebrew"}
	}

	// Fallback to curl|bash — requires --yes or TTY confirmation (FR-036).
	if !opts.YesFlag && !opts.IsTTY() {
		return stepResult{
			name:   "OpenCode",
			action: "skipped",
			detail: "curl|bash install requires --yes flag or interactive terminal",
		}
	}

	if out, err := opts.ExecCmd("bash", "-c", "curl -fsSL https://opencode.ai/install | bash"); err != nil {
		return stepResult{name: "OpenCode", action: "failed", detail: "curl install failed", err: err, output: out}
	}
	return stepResult{name: "OpenCode", action: "installed", detail: "via curl"}
}

// installGH installs the GitHub CLI if missing.
// Fallback chain (D2): Homebrew → dnf → skip (no go install — GH
// CLI is not a simple Go binary). GH CLI has its own dnf repo,
// so dnf install uses the package name directly, not installViaRpm (D4).
func installGH(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("gh"); err == nil {
		return stepResult{name: "GitHub CLI", action: "already installed"}
	}

	// Fallback chain (D2): Homebrew → dnf → skip.
	method := opts.resolveMethod("gh", env, "homebrew", "dnf")
	switch method {
	case "homebrew":
		return installViaBrew(opts, "GitHub CLI", "gh")
	case "dnf":
		return installGHViaDnf(opts)
	default:
		return ghSkipResult(opts)
	}
}

// installGHViaDnf installs GitHub CLI via dnf. On failure, returns a
// graceful skip (not a hard failure) with an actionable repo setup
// link (D4). GH CLI uses its own dnf repository, not GoReleaser RPMs.
func installGHViaDnf(opts *Options) stepResult {
	if opts.DryRun {
		return stepResult{name: "GitHub CLI", action: "dry-run", detail: "Would install: dnf install -y gh"}
	}
	if out, err := opts.ExecCmd("dnf", "install", "-y", "gh"); err != nil {
		_ = out // dnf gh failure is a graceful skip, not a hard failure
		return stepResult{
			name:   "GitHub CLI",
			action: "skipped",
			detail: "dnf install failed — configure the GitHub CLI repo: https://github.com/cli/cli/blob/trunk/docs/install_linux.md or download from https://cli.github.com",
		}
	}
	return stepResult{name: "GitHub CLI", action: "installed", detail: "via dnf"}
}

// ghSkipResult returns the appropriate skip/dry-run result when no
// package manager is available for GitHub CLI.
func ghSkipResult(opts *Options) stepResult {
	if opts.DryRun {
		return stepResult{
			name:   "GitHub CLI",
			action: "dry-run",
			detail: "Would install: download from https://cli.github.com",
		}
	}
	return stepResult{
		name:   "GitHub CLI",
		action: "skipped",
		detail: "Homebrew not available. Download from https://cli.github.com",
	}
}

// installOpenSpec installs the OpenSpec CLI if missing.
// Uses npm as the sole installation method (FR-004), and the version uf
// ships customized files for.
func installOpenSpec(opts *Options, env doctor.DetectedEnvironment) stepResult {
	supported, err := scaffold.SupportedToolVersions()
	if err != nil {
		return stepResult{name: "OpenSpec CLI", action: "failed", detail: "cannot tell the supported version", err: err}
	}
	if _, err := opts.LookPath("openspec"); err == nil {
		return stepResult{name: "OpenSpec CLI", action: "already installed", detail: unsupportedDetail(opts, "openspec", supported.OpenSpec)}
	}

	pkg := "@fission-ai/openspec@" + supported.OpenSpec
	if opts.DryRun {
		return stepResult{name: "OpenSpec CLI", action: "dry-run", detail: "Would install: npm install -g " + pkg}
	}

	if out, err := opts.ExecCmd("npm", "install", "-g", pkg); err != nil {
		return stepResult{
			name:   "OpenSpec CLI",
			action: "failed",
			detail: "npm install failed — fix npm permissions (see https://docs.npmjs.com/resolving-eacces-permissions-errors)",
			err:    err,
			output: out,
		}
	}
	return stepResult{name: "OpenSpec CLI", action: "installed", detail: "via npm"}
}

// unsupportedDetail describes an installed tool whose version is not the
// one uf ships customized files for, or returns "". Setup leaves such a
// tool alone, since something else may manage it.
func unsupportedDetail(opts *Options, tool, supported string) string {
	out, err := opts.ExecCmd(tool, "--version")
	version := scaffold.ParseToolVersion(string(out))
	switch {
	case err != nil || version == "":
		return "version unknown, uf supports " + supported
	case version != supported:
		return version + ", uf supports " + supported + "; not changed"
	}
	return ""
}

// installGaze installs Gaze if missing per FR-023.
// Fallback chain (D2): Homebrew → dnf (RPM) → go install → skip.
func installGaze(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("gaze"); err == nil {
		return stepResult{name: "Gaze", action: "already installed"}
	}

	// Fallback chain (D2): Homebrew → dnf → go install → skip.
	skipResult := stepResult{
		name:   "Gaze",
		action: "skipped",
		detail: "Homebrew not available. Download from https://github.com/unbound-force/gaze/releases",
	}
	method := opts.resolveMethod("gaze", env, "homebrew", "dnf", "go")
	switch method {
	case "homebrew":
		return installViaBrew(opts, "Gaze", "unbound-force/tap/gaze")
	case "rpm", "dnf":
		version, err := opts.ResolveRelease("unbound-force/gaze")
		if err != nil {
			return stepResult{
				name:   "Gaze",
				action: "failed",
				detail: "cannot resolve latest release: " + err.Error() +
					" — try --method go or set tool_methods.gaze: go in config",
				err: err,
			}
		}
		return installViaRpm(opts, "Gaze", "unbound-force/gaze", version)
	case "go":
		result := installViaGo(opts, "Gaze", "github.com/unbound-force/gaze/cmd/gaze")
		if result.action != "skipped" {
			return result
		}
		return skipResult
	default:
		return skipResult
	}
}

// ensureNodeJS checks for Node.js >= 18 and installs if needed per FR-024.
func ensureNodeJS(opts *Options, env doctor.DetectedEnvironment) stepResult {
	// Check if node is already available.
	if _, err := opts.LookPath("node"); err == nil {
		output, execErr := opts.ExecCmd("node", "--version")
		if execErr == nil {
			version := strings.TrimSpace(strings.TrimPrefix(string(output), "v"))
			// Verify version >= 18 per FR-024.
			if major, parseErr := parseNodeMajor(version); parseErr == nil {
				if major < 18 {
					// Node.js found but too old -- attempt upgrade.
					return installNodeJS(opts, env, fmt.Sprintf("version %s is below minimum 18", version))
				}
			}
			return stepResult{name: "Node.js", action: "already installed", detail: version}
		}
	}

	// Node.js not found in PATH — attempt install.
	return installNodeJS(opts, env, "not found")
}

// parseNodeMajor extracts the major version number from a Node.js version string.
// Accepts formats like "22.15.0" or "22".
func parseNodeMajor(version string) (int, error) {
	parts := strings.SplitN(version, ".", 2)
	if len(parts) == 0 {
		return 0, fmt.Errorf("empty version string")
	}
	return strconv.Atoi(parts[0])
}

// installNodeJS attempts to install Node.js through detected managers.
// Called when Node.js is either missing or below the minimum version.
func installNodeJS(opts *Options, env doctor.DetectedEnvironment, reason string) stepResult {
	if opts.DryRun {
		nvmDir := opts.Getenv("NVM_DIR")
		if nvmDir != "" {
			return stepResult{name: "Node.js", action: "dry-run", detail: fmt.Sprintf("%s. Would install: nvm install 22", reason)}
		}
		if doctor.HasManager(env, doctor.ManagerFnm) {
			return stepResult{name: "Node.js", action: "dry-run", detail: fmt.Sprintf("%s. Would install: fnm install 22", reason)}
		}
		if doctor.HasManager(env, doctor.ManagerHomebrew) {
			return stepResult{name: "Node.js", action: "dry-run", detail: fmt.Sprintf("%s. Would install: brew install node", reason)}
		}
		return stepResult{name: "Node.js", action: "dry-run", detail: fmt.Sprintf("%s. No Node.js manager detected", reason)}
	}

	// Try nvm first (bash function, not binary).
	nvmDir := opts.Getenv("NVM_DIR")
	if nvmDir != "" {
		cmd := fmt.Sprintf("source %s/nvm.sh && nvm install 22", nvmDir)
		if out, err := opts.ExecCmd("bash", "-c", cmd); err != nil {
			_ = out // nvm failure falls through to next manager
			fmt.Fprintf(opts.Stderr, "nvm install failed: %v\n", err)
			fmt.Fprintf(opts.Stderr, "Manual install: source %s/nvm.sh && nvm install 22\n", nvmDir)
		} else {
			return stepResult{name: "Node.js", action: "installed", detail: "via nvm"}
		}
	}

	// Try fnm.
	if doctor.HasManager(env, doctor.ManagerFnm) {
		if out, err := opts.ExecCmd("fnm", "install", "22"); err != nil {
			return stepResult{name: "Node.js", action: "failed", detail: "fnm install failed", err: err, output: out}
		}
		return stepResult{name: "Node.js", action: "installed", detail: "via fnm"}
	}

	// Try Homebrew.
	if doctor.HasManager(env, doctor.ManagerHomebrew) {
		if out, err := opts.ExecCmd("brew", "install", "node"); err != nil {
			return stepResult{name: "Node.js", action: "failed", detail: "brew install failed", err: err, output: out}
		}
		return stepResult{name: "Node.js", action: "installed", detail: "via Homebrew"}
	}

	return stepResult{
		name:   "Node.js",
		action: "failed",
		detail: fmt.Sprintf("%s. Install: brew install node or https://nodejs.org/", reason),
		err:    fmt.Errorf("node.js not available"),
	}
}

// installUV installs the uv Python package manager if missing.
// Follows the installOpenCode() pattern: Homebrew-first with curl
// fallback and interactive guard for curl|bash.
func installUV(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("uv"); err == nil {
		return stepResult{name: "uv", action: "already installed"}
	}

	if opts.DryRun {
		if doctor.HasManager(env, doctor.ManagerHomebrew) {
			return stepResult{name: "uv", action: "dry-run", detail: "Would install: brew install uv"}
		}
		return stepResult{name: "uv", action: "dry-run", detail: "Would install: curl -LsSf https://astral.sh/uv/install.sh | sh"}
	}

	// Try Homebrew first.
	if doctor.HasManager(env, doctor.ManagerHomebrew) {
		if out, err := opts.ExecCmd("brew", "install", "uv"); err != nil {
			return stepResult{name: "uv", action: "failed", detail: "brew install failed", err: err, output: out}
		}
		return stepResult{name: "uv", action: "installed", detail: "via Homebrew"}
	}

	// Fallback to curl|bash — requires --yes or TTY confirmation.
	if !opts.YesFlag && !opts.IsTTY() {
		return stepResult{
			name:   "uv",
			action: "skipped",
			detail: "curl|bash install requires --yes flag or interactive terminal",
		}
	}

	if out, err := opts.ExecCmd("bash", "-c", "curl -LsSf https://astral.sh/uv/install.sh | sh"); err != nil {
		return stepResult{name: "uv", action: "failed", detail: "curl install failed", err: err, output: out}
	}
	return stepResult{name: "uv", action: "installed", detail: "via curl"}
}

// installSpecify installs the Specify CLI via uv tool install.
// Gated by uv availability — if uv is not in PATH, the step is
// skipped. Follows the installOpenSpec() pattern (single install
// method, gated by package manager availability) and installs the
// version uf ships customized files for.
func installSpecify(opts *Options, env doctor.DetectedEnvironment) stepResult {
	supported, err := scaffold.SupportedToolVersions()
	if err != nil {
		return stepResult{name: "Specify CLI", action: "failed", detail: "cannot tell the supported version", err: err}
	}
	if _, err := opts.LookPath("specify"); err == nil {
		return stepResult{name: "Specify CLI", action: "already installed", detail: unsupportedDetail(opts, "specify", supported.Speckit)}
	}

	pkg := "specify-cli==" + supported.Speckit
	if opts.DryRun {
		return stepResult{name: "Specify CLI", action: "dry-run", detail: "Would install: uv tool install " + pkg}
	}

	// Check uv availability.
	if _, err := opts.LookPath("uv"); err != nil {
		return stepResult{
			name:   "Specify CLI",
			action: "skipped",
			detail: "uv not available — install uv first",
		}
	}

	if out, err := opts.ExecCmd("uv", "tool", "install", pkg); err != nil {
		return stepResult{
			name:   "Specify CLI",
			action: "failed",
			detail: "uv tool install failed — try: uv tool install " + pkg,
			err:    err,
			output: out,
		}
	}
	return stepResult{name: "Specify CLI", action: "installed", detail: "via uv"}
}

// installReplicator installs Replicator if missing per FR-001.
// Fallback chain (D2): Homebrew → dnf (RPM) → go install → skip.
func installReplicator(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("replicator"); err == nil {
		return stepResult{name: "Replicator", action: "already installed"}
	}

	// Fallback chain (D2): Homebrew → dnf → go install → skip.
	skipResult := stepResult{
		name:   "Replicator",
		action: "skipped",
		detail: "Homebrew not available. Download from https://github.com/unbound-force/replicator/releases",
	}
	method := opts.resolveMethod("replicator", env, "homebrew", "dnf", "go")
	switch method {
	case "homebrew":
		return installViaBrew(opts, "Replicator", "unbound-force/tap/replicator")
	case "rpm", "dnf":
		version, err := opts.ResolveRelease("unbound-force/replicator")
		if err != nil {
			return stepResult{
				name:   "Replicator",
				action: "failed",
				detail: "cannot resolve latest release: " + err.Error() +
					" — try --method go or set tool_methods.replicator: go in config",
				err: err,
			}
		}
		return installViaRpm(opts, "Replicator", "unbound-force/replicator", version)
	case "go":
		result := installViaGo(opts, "Replicator", "github.com/unbound-force/replicator/cmd/replicator")
		if result.action != "skipped" {
			return result
		}
		return skipResult
	default:
		return skipResult
	}
}

// runReplicatorSetup runs `replicator setup` per FR-002.
// Interactive guard prevents unattended execution.
func runReplicatorSetup(opts *Options) stepResult {
	if opts.DryRun {
		return stepResult{name: "replicator setup", action: "dry-run", detail: "Would run: replicator setup"}
	}

	if !opts.YesFlag && !opts.IsTTY() {
		return stepResult{
			name:   "replicator setup",
			action: "skipped",
			detail: "interactive — run `replicator setup` manually or use --yes",
		}
	}

	if out, err := opts.ExecCmd("replicator", "setup"); err != nil {
		return stepResult{name: "replicator setup", action: "failed", detail: "replicator setup failed", err: err, output: out}
	}
	return stepResult{name: "replicator setup", action: "completed"}
}

// installGolangciLint installs golangci-lint if missing per Spec 019
// FR-012. Fallback chain: go install → Homebrew → skip.
func installGolangciLint(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("golangci-lint"); err == nil {
		return stepResult{name: "golangci-lint", action: "already installed"}
	}

	// Fallback chain: go install → Homebrew → skip.
	skipResult := stepResult{
		name:   "golangci-lint",
		action: "skipped",
		detail: "Install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest or brew install golangci-lint",
	}
	method := opts.resolveMethod("golangci-lint", env, "go", "homebrew")
	switch method {
	case "go":
		result := installViaGo(opts, "golangci-lint", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint")
		if result.action != "skipped" && result.action != "failed" {
			return result
		}
		// Go not available or failed — fall through to Homebrew.
		if doctor.HasManager(env, doctor.ManagerHomebrew) {
			return installViaBrew(opts, "golangci-lint", "golangci-lint")
		}
		return skipResult
	case "homebrew":
		return installViaBrew(opts, "golangci-lint", "golangci-lint")
	default:
		return skipResult
	}
}

// installGovulncheck installs govulncheck if missing per Spec 019
// FR-012. Uses go install (the only installation method).
func installGovulncheck(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("govulncheck"); err == nil {
		return stepResult{name: "govulncheck", action: "already installed"}
	}

	if opts.DryRun {
		return stepResult{name: "govulncheck", action: "dry-run", detail: "Would install: go install golang.org/x/vuln/cmd/govulncheck@latest"}
	}

	if out, err := opts.ExecCmd("go", "install", "golang.org/x/vuln/cmd/govulncheck@latest"); err != nil {
		return stepResult{name: "govulncheck", action: "failed", detail: "go install failed", err: err, output: out}
	}
	return stepResult{name: "govulncheck", action: "installed", detail: "via go install"}
}

// rpmURL constructs the GitHub Release RPM download URL for a tool.
// The URL pattern follows GoReleaser's nfpms naming convention.
func rpmURL(repo, version, arch string) string {
	return fmt.Sprintf(
		"https://github.com/%s/releases/download/v%s/%s_%s_linux_%s.rpm",
		repo,
		version,
		repoName(repo),
		version,
		arch,
	)
}

// repoName extracts the repository name from a "owner/repo" string.
func repoName(repo string) string {
	parts := strings.SplitN(repo, "/", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return repo
}

// rpmArch returns the RPM architecture string for the current
// Go architecture.
func rpmArch() string {
	switch runtime.GOARCH {
	case "arm64":
		return "arm64"
	default:
		return "amd64"
	}
}

// installViaRpm installs a tool from a GitHub Release RPM URL
// using dnf. Returns a stepResult with the outcome.
func installViaRpm(opts *Options, toolName, repo, version string) stepResult {
	if version == "" {
		return stepResult{
			name:   toolName,
			action: "skipped",
			detail: "version unknown — cannot construct RPM URL",
		}
	}

	url := rpmURL(repo, version, rpmArch())

	if opts.DryRun {
		return stepResult{
			name:   toolName,
			action: "dry-run",
			detail: "Would install: dnf install -y " + url,
		}
	}

	if out, err := opts.ExecCmd("dnf", "install", "-y", url); err != nil {
		return stepResult{
			name:   toolName,
			action: "failed",
			detail: "dnf install failed — try: dnf install " + url,
			err:    err,
			output: out,
		}
	}
	return stepResult{name: toolName, action: "installed", detail: "via dnf (RPM)"}
}

// ollamaBrew returns the brew command arguments for installing
// Ollama on the given OS. macOS uses the cask (ollama-app) for
// .app bundle with auto-updates. Linux uses the formula (ollama)
// because Homebrew casks are macOS-only.
func ollamaBrew(goos string) []string {
	if goos == "darwin" {
		return []string{"brew", "install", "--cask", "ollama-app"}
	}
	return []string{"brew", "install", "ollama"}
}

// installOllama installs Ollama if missing. Ollama is the local
// model runtime used by both Dewey (semantic search embeddings)
// and Replicator (semantic memory). OS-aware: uses cask on macOS,
// formula on Linux. Falls back to the official curl installer when
// Homebrew is absent, gated by YesFlag/IsTTY per FR-DNF-003.
func installOllama(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("ollama"); err == nil {
		return stepResult{name: "Ollama", action: "already installed"}
	}

	brewArgs := ollamaBrew(opts.GOOS)

	if opts.DryRun {
		if doctor.HasManager(env, doctor.ManagerHomebrew) {
			return stepResult{name: "Ollama", action: "dry-run", detail: "Would install: brew install " + strings.Join(brewArgs[1:], " ")}
		}
		return stepResult{name: "Ollama", action: "dry-run", detail: "Would install via: curl -fsSL https://ollama.com/install.sh | sh"}
	}

	// Try Homebrew first.
	if doctor.HasManager(env, doctor.ManagerHomebrew) {
		if out, err := opts.ExecCmd(brewArgs[0], brewArgs[1:]...); err != nil {
			return stepResult{name: "Ollama", action: "failed", detail: "brew install failed", err: err, output: out}
		}
		return stepResult{name: "Ollama", action: "installed", detail: "via Homebrew"}
	}

	return installOllamaViaCurl(opts)
}

// installOllamaViaCurl installs Ollama via the official curl installer.
// Requires --yes or TTY confirmation (FR-DNF-003). Matches the
// installOpenCode() YesFlag/IsTTY pattern.
//
// Constitution V trade-off: the install script is fetched over HTTPS
// from the official domain without content-hash verification. Hash
// pinning is impractical — the script changes with each release.
// The YesFlag/IsTTY gate ensures no unattended execution.
func installOllamaViaCurl(opts *Options) stepResult {
	if !opts.YesFlag && !opts.IsTTY() {
		return stepResult{
			name:   "Ollama",
			action: "skipped",
			detail: "curl|bash install requires --yes flag or interactive terminal",
		}
	}

	if out, err := opts.ExecCmd("bash", "-c", "curl -fsSL https://ollama.com/install.sh | sh"); err != nil {
		return stepResult{name: "Ollama", action: "failed", detail: "curl install failed", err: err, output: out}
	}
	return stepResult{name: "Ollama", action: "installed", detail: "via curl installer"}
}

// podmanMachineTimeout is the timeout for podman machine init,
// which downloads a VM image (~300MB) and can be slow on
// constrained networks. 180 seconds balances patience with
// preventing indefinite hangs.
const podmanMachineTimeout = "180"

// installPodman installs Podman if missing. Podman is the container
// runtime used by the sandbox for isolated agent sessions.
// Fallback chain (D2): Homebrew → dnf → skip with download link.
// On macOS, after installation, a Podman machine is initialized and
// started (best-effort — failures are reported but do not block the
// step). A smoke test via `podman info` verifies the installation is
// functional.
func installPodman(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("podman"); err == nil {
		return stepResult{name: "Podman", action: "already installed"}
	}

	// Fallback chain (D2): Homebrew → dnf → skip.
	method := opts.resolveMethod("podman", env, "homebrew", "dnf")
	switch method {
	case "homebrew":
		return installPodmanViaBrew(opts, env)
	case "dnf":
		return installPodmanViaDnf(opts, env)
	default:
		return podmanSkipResult(opts)
	}
}

// installPodmanViaBrew installs Podman via Homebrew. Handles dry-run,
// macOS machine init, and smoke test.
func installPodmanViaBrew(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if opts.DryRun {
		return stepResult{name: "Podman", action: "dry-run", detail: "Would install: brew install podman"}
	}

	if out, err := opts.ExecCmd("brew", "install", "podman"); err != nil {
		return stepResult{name: "Podman", action: "failed", detail: "brew install failed", err: err, output: out}
	}

	return podmanPostInstall(opts, "via Homebrew")
}

// installPodmanViaDnf installs Podman via dnf. On failure, returns
// an actionable error with sudo guidance per FR-DNF-002.
func installPodmanViaDnf(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if opts.DryRun {
		return stepResult{name: "Podman", action: "dry-run", detail: "Would install: dnf install -y podman"}
	}

	if out, err := opts.ExecCmd("dnf", "install", "-y", "podman"); err != nil {
		return stepResult{
			name:   "Podman",
			action: "failed",
			detail: "dnf install requires root — run with sudo or install manually: sudo dnf install -y podman",
			err:    err,
			output: out,
		}
	}

	return podmanPostInstall(opts, "via dnf")
}

// podmanSkipResult returns the appropriate skip/dry-run result when
// no package manager is available for Podman.
func podmanSkipResult(opts *Options) stepResult {
	if opts.DryRun {
		return stepResult{
			name:   "Podman",
			action: "dry-run",
			detail: "Would install: download from https://podman.io/docs/installation",
		}
	}
	return stepResult{
		name:   "Podman",
		action: "skipped",
		detail: "Homebrew not available. Download from https://podman.io/docs/installation",
	}
}

// podmanPostInstall handles macOS machine init and smoke test after
// a successful Podman installation. Shared between brew and dnf paths.
func podmanPostInstall(opts *Options, detail string) stepResult {
	// macOS post-install: initialize and start a Podman machine.
	// Podman on macOS requires a VM to run Linux containers.
	if opts.GOOS == "darwin" {
		detail = podmanMachineInit(opts, detail)
	}

	// Smoke test: verify Podman is functional.
	if _, err := opts.ExecCmd("podman", "info"); err != nil {
		detail += "; podman info failed"
	} else {
		detail += "; verified"
	}

	return stepResult{name: "Podman", action: "installed", detail: detail}
}

// podmanMachineInit checks for an existing Podman machine on macOS
// and initializes one if none exists. Returns the updated detail
// string with machine status appended. Machine failures are
// best-effort — they are reported but do not fail the step (D6).
func podmanMachineInit(opts *Options, detail string) string {
	// Check if a machine already exists.
	output, err := opts.ExecCmd("podman", "machine", "list", "--format", "{{.Name}}")
	if err == nil && strings.TrimSpace(string(output)) != "" {
		// Machine already exists — no init needed.
		return detail
	}

	// No machine exists — initialize one with timeout to prevent
	// indefinite hangs on slow networks (D6). Try gtimeout (macOS
	// coreutils) first, then timeout (Linux), then fall back to
	// running without a timeout wrapper.
	if _, err := initMachineWithTimeout(opts); err != nil {
		return detail + "; machine init failed"
	}

	// Start the machine.
	if _, err := opts.ExecCmd("podman", "machine", "start"); err != nil {
		return detail + "; machine start failed"
	}

	return detail
}

// initMachineWithTimeout runs podman machine init with a timeout
// wrapper. Tries gtimeout (macOS Homebrew coreutils), then timeout
// (Linux/GNU), then falls back to running without a timeout.
func initMachineWithTimeout(opts *Options) ([]byte, error) {
	// macOS: gtimeout from brew install coreutils.
	if _, err := opts.LookPath("gtimeout"); err == nil {
		return opts.ExecCmd("gtimeout", podmanMachineTimeout, "podman", "machine", "init")
	}
	// Linux: GNU timeout is standard.
	if _, err := opts.LookPath("timeout"); err == nil {
		return opts.ExecCmd("timeout", podmanMachineTimeout, "podman", "machine", "init")
	}
	// Fallback: no timeout wrapper available.
	return opts.ExecCmd("podman", "machine", "init")
}

// devpodBinaryURL returns the GitHub Releases download URL for the
// DevPod CLI binary matching the current architecture. DevPod does
// not provide a curl|sh installer or native packages — the CLI is
// distributed as a standalone binary download (D4).
func devpodBinaryURL() string {
	return fmt.Sprintf(
		"https://github.com/loft-sh/devpod/releases/latest/download/devpod-linux-%s",
		rpmArch(),
	)
}

// installDevPod installs DevPod if missing. DevPod provides
// persistent workspace management on top of Podman. Fallback chain:
// Homebrew → binary download (gated by YesFlag/IsTTY) → skip.
func installDevPod(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("devpod"); err == nil {
		return stepResult{name: "DevPod", action: "already installed"}
	}

	if opts.DryRun {
		if doctor.HasManager(env, doctor.ManagerHomebrew) {
			return stepResult{name: "DevPod", action: "dry-run", detail: "Would install: brew install devpod"}
		}
		return stepResult{
			name:   "DevPod",
			action: "dry-run",
			detail: "Would install via: curl -L -o devpod " + devpodBinaryURL(),
		}
	}

	// Try Homebrew first.
	if doctor.HasManager(env, doctor.ManagerHomebrew) {
		if out, err := opts.ExecCmd("brew", "install", "devpod"); err != nil {
			return stepResult{name: "DevPod", action: "failed", detail: "brew install failed", err: err, output: out}
		}
		return stepResult{name: "DevPod", action: "installed", detail: "via Homebrew"}
	}

	return installDevPodViaBinary(opts)
}

// installDevPodViaBinary downloads and installs the DevPod CLI binary
// from GitHub Releases. Follows the official DevPod install method:
// curl the binary, then use install(1) to place it with 0755 perms.
// Requires --yes or TTY confirmation (FR-DNF-004).
//
// Constitution V trade-off: the binary is fetched over HTTPS from
// GitHub Releases without content-hash verification. The download
// URL uses /releases/latest/ which resolves to the newest version,
// making hash pinning impractical. The YesFlag/IsTTY gate ensures
// no unattended execution. Uses mktemp for the temporary file to
// avoid TOCTOU on multi-user systems.
func installDevPodViaBinary(opts *Options) stepResult {
	if !opts.YesFlag && !opts.IsTTY() {
		return stepResult{
			name:   "DevPod",
			action: "skipped",
			detail: "curl|bash install requires --yes flag or interactive terminal",
		}
	}

	url := devpodBinaryURL()
	cmd := fmt.Sprintf(
		"tmpfile=$(mktemp) && curl -L -o \"$tmpfile\" %q && sudo install -c -m 0755 \"$tmpfile\" /usr/local/bin/devpod && rm -f \"$tmpfile\"",
		url,
	)
	if out, err := opts.ExecCmd("bash", "-c", cmd); err != nil {
		return stepResult{
			name:   "DevPod",
			action: "failed",
			detail: "binary download failed — try: " + url,
			err:    fmt.Errorf("devpod binary download: %w", err),
			output: out,
		}
	}
	return stepResult{name: "DevPod", action: "installed", detail: "via binary download"}
}

// configureDevPodProvider configures the DevPod Podman provider
// alias. The standalone podman provider was removed from DevPod;
// users must alias the Docker provider with DOCKER_PATH=podman
// (D3). This step is gated on both devpod and podman being
// available in PATH. Provider detection uses exact first-column
// name matching on `devpod provider list` output (D5).
func configureDevPodProvider(opts *Options) stepResult {
	// Gate: both devpod and podman must be available.
	if _, err := opts.LookPath("devpod"); err != nil {
		return stepResult{name: "DevPod provider", action: "skipped", detail: "no devpod"}
	}
	if _, err := opts.LookPath("podman"); err != nil {
		return stepResult{name: "DevPod provider", action: "skipped", detail: "no podman"}
	}

	if opts.DryRun {
		return stepResult{
			name:   "DevPod provider",
			action: "dry-run",
			detail: "Would run: devpod provider add docker --name podman -o DOCKER_PATH=podman",
		}
	}

	// Check if provider is already registered.
	output, err := opts.ExecCmd("devpod", "provider", "list")
	if err != nil {
		return stepResult{
			name:   "DevPod provider",
			action: "skipped",
			detail: "devpod provider list failed — check devpod installation",
		}
	}

	// Parse provider list output: exact first-column name matching
	// to avoid false positives from providers like "podman-custom" (D5).
	if hasProvider(string(output), "podman") {
		return stepResult{name: "DevPod provider", action: "already installed"}
	}

	// Provider missing — add the Docker provider aliased to Podman.
	addCmd := "devpod provider add docker --name podman -o DOCKER_PATH=podman"
	if out, err := opts.ExecCmd("devpod", "provider", "add", "docker", "--name", "podman", "-o", "DOCKER_PATH=podman"); err != nil {
		return stepResult{
			name:   "DevPod provider",
			action: "failed",
			detail: "Run manually: " + addCmd,
			err:    err,
			output: out,
		}
	}
	return stepResult{name: "DevPod provider", action: "installed", detail: "podman provider configured"}
}

// hasProvider checks if a provider name appears as an exact match
// in the first column of `devpod provider list` output. Uses exact
// matching to avoid false positives from providers with similar
// names (e.g., "podman-custom" should not match "podman").
func hasProvider(output, name string) bool {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == name {
			return true
		}
	}
	return false
}

// installDewey installs Dewey and pulls the embedding model.
// Position: after Replicator, before golangci-lint.
// Design decision: Dewey is optional (Constitution Principle II —
// Composability First), so installation failures produce warnings
// rather than hard failures. Note: brew install and ollama pull are
// non-interactive (no stdin prompts), so no interactive guard is
// needed here (unlike swarm setup which may prompt for input).
// Fallback chain (D2): Homebrew → go install → skip (no RPMs).
func installDewey(opts *Options, env doctor.DetectedEnvironment) stepResult {
	if _, err := opts.LookPath("dewey"); err == nil {
		// Dewey already installed — check embedding model.
		return pullEmbeddingModel(opts)
	}

	// Fallback chain (D2): Homebrew → go install → skip.
	// Dewey has no RPMs, so dnf is not in the fallback list.
	method := opts.resolveMethod("dewey", env, "homebrew", "go")
	switch method {
	case "homebrew":
		result := installViaBrew(opts, "Dewey", "unbound-force/tap/dewey")
		if result.action == "installed" {
			return deweyPostInstall(opts, result.detail)
		}
		return result
	case "dnf", "go":
		// Dewey has no RPMs, so "dnf" falls through to go install
		// per D5 design: tools without dnf support gracefully
		// degrade to go install when Go is available.
		result := installViaGo(opts, "Dewey", "github.com/unbound-force/dewey/cmd/dewey")
		if result.action == "installed" {
			return deweyPostInstall(opts, result.detail)
		}
		if result.action != "skipped" {
			return result
		}
		return stepResult{
			name:   "Dewey",
			action: "skipped",
			detail: "Homebrew not available. Install from https://github.com/unbound-force/dewey",
		}
	default:
		return stepResult{
			name:   "Dewey",
			action: "skipped",
			detail: "Homebrew not available. Install from https://github.com/unbound-force/dewey",
		}
	}
}

// deweyPostInstall pulls the embedding model after a successful Dewey
// install. Extracted to avoid duplicating the post-install logic
// across multiple install paths (DRY per CS-004).
func deweyPostInstall(opts *Options, installDetail string) stepResult {
	modelResult := pullEmbeddingModel(opts)
	if modelResult.action == "failed" {
		return stepResult{
			name:   "Dewey",
			action: "installed",
			detail: installDetail + " (model pull failed — run 'ollama serve' then 'ollama pull " + opts.embeddingModel() + "')",
		}
	}
	return stepResult{name: "Dewey", action: "installed", detail: installDetail}
}

// pullEmbeddingModel pulls the enterprise-grade embedding model
// via Ollama. Used by both Dewey and Replicator for consistent
// semantic search across the toolchain.
func pullEmbeddingModel(opts *Options) stepResult {
	if _, err := opts.LookPath("ollama"); err != nil {
		return stepResult{name: "Dewey", action: "skipped", detail: "embedding model requires ollama (install from https://ollama.com/download)"}
	}

	if opts.DryRun {
		return stepResult{name: "Dewey", action: "dry-run", detail: "Would run: ollama pull " + opts.embeddingModel()}
	}

	// Check if model is already pulled.
	output, err := opts.ExecCmd("ollama", "list")
	if err == nil && strings.Contains(string(output), "granite-embedding") {
		return stepResult{name: "Dewey", action: "already installed", detail: "embedding model ready"}
	}

	if out, err := opts.ExecCmd("ollama", "pull", opts.embeddingModel()); err != nil {
		return stepResult{
			name:   "Dewey",
			action: "failed",
			detail: "ollama pull failed — ensure the Ollama server is running (ollama serve), then run: ollama pull " + opts.embeddingModel(),
			err:    err,
			output: out,
		}
	}

	return stepResult{name: "Dewey", action: "installed", detail: "embedding model pulled"}
}

// printStepError writes error details and truncated command output
// for failed steps. Only renders output when the action is "failed".
func printStepError(w io.Writer, r stepResult) {
	if r.err != nil {
		fmt.Fprintf(w, "                     Error: %v\n", r.err)
	}
	if len(r.output) > 0 && r.action == "failed" {
		if trimmed := textutil.TruncateOutput(r.output, 20); trimmed != "" {
			for _, line := range strings.Split(trimmed, "\n") {
				fmt.Fprintf(w, "                     %s\n", line)
			}
		}
	}
}

// printStepResult prints a formatted step result with symbol,
// name, action, and optional detail. Delegates error/output
// rendering to printStepError.
func printStepResult(w io.Writer, r stepResult) {
	symbol := "✓"
	switch r.action {
	case "failed":
		symbol = "✗"
	case "skipped":
		symbol = "-"
	case "dry-run":
		symbol = "~"
	}

	line := fmt.Sprintf("  %s %-16s %s", symbol, r.name, r.action)
	if r.detail != "" {
		line += " (" + r.detail + ")"
	}
	fmt.Fprintln(w, line)

	printStepError(w, r)
}

// FormatSetupText renders setup output with symbols per US4/T069.
// This is called by printStepResult during Run() — the setup
// command formats output inline as steps execute.
func FormatSetupText(w io.Writer, results []stepResult) {
	for _, r := range results {
		printStepResult(w, r)
	}
}

// atomicWriteFile writes data to a file atomically using
// write-to-temp-then-rename per FR-027a.
func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".unbound-setup-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()

	// Clean up temp file on error.
	defer func() {
		if err != nil {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	if err = os.Chmod(tmpPath, perm); err != nil {
		return fmt.Errorf("chmod temp file: %w", err)
	}

	if err = os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename temp to target: %w", err)
	}

	return nil
}
