package doctor

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// Options configures a doctor run. All external dependencies are
// injected as function fields for testability per Constitution
// Principle IV. Zero-value fields are filled with production
// implementations by defaults().
type Options struct {
	// TargetDir is the project directory to check.
	TargetDir string

	// Format is the output format: "text" or "json".
	Format string

	// Stdout is the writer for output.
	Stdout io.Writer

	// LookPath finds a binary in PATH (like exec.LookPath).
	LookPath func(string) (string, error)

	// ExecCmd runs a command and returns combined output.
	// Arguments: name, args.
	ExecCmd func(name string, args ...string) ([]byte, error)

	// ExecCmdTimeout runs a command with a timeout and returns combined
	// output. Used for subprocess calls that may hang (e.g., swarm doctor).
	// Defaults to exec.CommandContext with the given timeout.
	ExecCmdTimeout func(timeout time.Duration, name string, args ...string) ([]byte, error)

	// RuntimeProbe reports the opencode runtime's major version line
	// through the shared internal/runtimeversion helper — the single
	// version decision point (SC-FR-025, design D1). It receives the
	// doctor's LookPath seam and the parsed probe bound. The default
	// (defaultRuntimeProbe) delegates to runtimeversion.Probe, so doctor
	// never grows its own version detector; the opencode check consumes
	// the result to report the installed major and exact version per
	// SC-FR-030. Tests stub this field instead of installing a binary.
	RuntimeProbe func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error)

	// EvalSymlinks resolves symlinks (like filepath.EvalSymlinks).
	EvalSymlinks func(string) (string, error)

	// Getenv reads an environment variable (like os.Getenv).
	Getenv func(string) string

	// ReadFile reads a file's contents (like os.ReadFile).
	ReadFile func(string) ([]byte, error)

	// EmbedCheck tests whether the embedding model can generate
	// embeddings. Returns nil on success or an error describing
	// the failure. Injected for testability per Constitution
	// Principle IV.
	//
	// Production implementation sends a POST request to the Ollama
	// /api/embed endpoint with a minimal test input. The endpoint
	// URL is derived from OLLAMA_HOST env var (default:
	// http://localhost:11434).
	EmbedCheck func(model string) error

	// SkipChecks lists check group names to skip entirely.
	// Populated from config.Doctor.Skip. Empty means run all.
	SkipChecks []string

	// ToolSeverities maps tool names to severity overrides.
	// Populated from config.Doctor.Tools.
	ToolSeverities map[string]string

	// EmbeddingModel is the embedding model name from config.
	// Used instead of the compiled default when non-empty.
	EmbeddingModel string

	// ProbeTimeoutSeconds bounds the opencode version probe as a raw
	// string merged from the shared scaffold config key: empty means the
	// 5-second default, and a value outside the accepted 1-to-60-second
	// range fails the opencode check fast through runtimeversion
	// ParseTimeout, naming the received value and the accepted bounds,
	// instead of clamping or hanging (SC-FR-025).
	ProbeTimeoutSeconds string

	// GOOS overrides runtime.GOOS when non-empty. Used for
	// platform-aware checks (e.g., Podman runtime health) and
	// enables cross-platform test isolation per Constitution
	// Principle IV. Matches the setup.Options GOOS pattern.
	GOOS string
}

// goos returns the resolved OS string. When GOOS is non-empty,
// it is used as the override; otherwise runtime.GOOS is returned.
// This enables cross-platform test isolation per Constitution
// Principle IV.
func (o *Options) goos() string {
	if o.GOOS != "" {
		return o.GOOS
	}
	return runtime.GOOS
}

// defaults fills zero-value fields with production implementations.
func (o *Options) defaults() {
	if o.TargetDir == "" {
		o.TargetDir, _ = os.Getwd()
	}
	if o.Format == "" {
		o.Format = "text"
	}
	if o.Stdout == nil {
		o.Stdout = os.Stdout
	}
	if o.LookPath == nil {
		o.LookPath = exec.LookPath
	}
	if o.ExecCmd == nil {
		o.ExecCmd = defaultExecCmd
	}
	if o.ExecCmdTimeout == nil {
		o.ExecCmdTimeout = defaultExecCmdTimeout
	}
	if o.RuntimeProbe == nil {
		o.RuntimeProbe = defaultRuntimeProbe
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
	if o.EmbedCheck == nil {
		o.EmbedCheck = defaultEmbedCheck(o.Getenv)
	}
}

// defaultExecCmd is the production implementation of ExecCmd.
func defaultExecCmd(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

// defaultExecCmdTimeout is the production implementation of ExecCmdTimeout.
// It uses exec.CommandContext with a context deadline for FR-009.
func defaultExecCmdTimeout(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

// defaultRuntimeProbe is the production RuntimeProbe: it delegates to
// runtimeversion.Probe, the single version decision point (SC-FR-025,
// design D1). doctor MUST NOT grow a second version detector; this
// wrapper only adapts the doctor's LookPath seam and the parsed probe
// bound to the helper's Options.
func defaultRuntimeProbe(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
	return runtimeversion.Probe(runtimeversion.Options{
		LookPath: lookPath,
		Timeout:  timeout,
	})
}

// Run executes all doctor checks and returns a Report.
// Returns an error if the platform is unsupported or if any
// check has Fail severity (for exit code 1).
func Run(opts Options) (*Report, error) {
	opts.defaults()

	// Platform guard: Windows is not supported (FR-037).
	if runtime.GOOS == "windows" {
		return nil, fmt.Errorf("platform not supported: doctor and setup require macOS or Linux")
	}

	env := DetectEnvironment(&opts)

	allGroups := []CheckGroup{
		checkDetectedEnvironment(env),
		checkCoreTools(&opts, env),
		checkSandboxGroup(&opts),
		checkReplicator(&opts),
		checkDewey(&opts),
		checkConfiguration(&opts),
		checkAgentContext(&opts),
		checkScaffoldedFiles(&opts),
		checkMCPConfig(&opts),
		checkAgentSkillIntegrity(&opts),
	}

	// Context-sensitive groups: only included when relevant
	// tools or project markers are detected.
	allGroups = appendConditionalGroups(allGroups, &opts)

	// Apply SkipChecks filter: remove check groups or
	// individual results whose name matches a skip entry.
	groups := filterSkippedChecks(allGroups, opts.SkipChecks)

	summary := computeSummary(groups)

	report := &Report{
		Environment: env,
		Groups:      groups,
		Summary:     summary,
	}

	// Return error for exit code 1 when any check failed.
	if summary.Failed > 0 {
		return report, fmt.Errorf("%d check(s) failed", summary.Failed)
	}

	return report, nil
}

// appendConditionalGroups adds context-sensitive check groups
// that are only relevant when specific tools or project markers
// are detected. Extracted from Run() to keep its complexity low.
func appendConditionalGroups(groups []CheckGroup, opts *Options) []CheckGroup {
	// DevPod tools: included when DevPod is detected (per design D8).
	if devpodGroup := checkDevPod(opts); devpodGroup != nil {
		groups = append(groups, *devpodGroup)
	}

	// Python tools: included when a Python project marker is detected.
	if isPythonProject(opts.TargetDir) {
		groups = append(groups, checkPythonTools(opts))
	}

	// Review plugins: included when the scaffolded .opencode/package.json
	// manifest is present (SC-FR-005). The check returns nil otherwise.
	if reviewGroup := checkReviewPlugins(opts); reviewGroup != nil {
		groups = append(groups, *reviewGroup)
	}

	// Review matrix: included when the deployed .uf/review-matrix.yaml is
	// present (specs/038 FR-011). The check returns nil otherwise — a
	// repo without the matrix never scaffolded one, and the Scaffolded
	// Files group already fails unscaffolded repos, so the
	// missing-reviewer advisory targets stale matrices, not absent ones.
	if matrixGroup := checkReviewMatrix(opts); matrixGroup != nil {
		groups = append(groups, *matrixGroup)
	}

	// Customizations: included when the repo has customized Speckit or
	// OpenSpec files, or a lock file for them.
	if group := checkCustomizations(opts); group != nil {
		groups = append(groups, *group)
	}

	return groups
}

// filterSkippedChecks removes check groups or individual results
// whose name matches a skip entry. Names are compared case-insensitively.
func filterSkippedChecks(groups []CheckGroup, skipChecks []string) []CheckGroup {
	if len(skipChecks) == 0 {
		return groups
	}

	skipSet := make(map[string]bool, len(skipChecks))
	for _, s := range skipChecks {
		skipSet[strings.ToLower(s)] = true
	}

	var filtered []CheckGroup
	for _, g := range groups {
		// Skip entire group if its name matches.
		if skipSet[strings.ToLower(g.Name)] {
			continue
		}

		// Filter individual results within the group.
		var results []CheckResult
		for _, r := range g.Results {
			if !skipSet[strings.ToLower(r.Name)] {
				results = append(results, r)
			}
		}
		if len(results) > 0 {
			g.Results = results
			filtered = append(filtered, g)
		}
	}
	return filtered
}

// computeSummary aggregates check result counts across all groups.
func computeSummary(groups []CheckGroup) Summary {
	var s Summary
	for _, g := range groups {
		for _, r := range g.Results {
			s.Total++
			switch r.Severity {
			case Pass:
				s.Passed++
			case Warn:
				s.Warned++
			case Fail:
				s.Failed++
			}
		}
	}
	return s
}
