package coveragegate

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The CRAP Gate in ci_local.yml is Gaze's reusable gate: it scores the
// PR and its base commit and fails only on what the PR changed. These
// tests pin how this repo calls it and how CI OK judges its result.

const (
	gazeGateWorkflow = "unbound-force/gaze/.github/workflows/reusable_gaze_gate.yml"
	gazeAIWorkflow   = "unbound-force/gaze/.github/workflows/reusable_gaze_ai_report.yml"
	gazeV2111SHA     = "5583b130748915abf92643a350690c33f2eb4e11"
	coverageCommand  = "go test -race -count=1 -coverprofile=coverage.out ./..."
)

type workflowStep struct {
	Name string            `yaml:"name"`
	Uses string            `yaml:"uses"`
	Run  string            `yaml:"run"`
	With map[string]string `yaml:"with"`
	Env  map[string]string `yaml:"env"`
}

type workflowJob struct {
	Name  string            `yaml:"name"`
	If    string            `yaml:"if"`
	Needs needsList         `yaml:"needs"`
	Uses  string            `yaml:"uses"`
	With  map[string]string `yaml:"with"`
	Steps []workflowStep    `yaml:"steps"`
}

// needsList reads a job's needs, written as one name or a list.
type needsList []string

func (n *needsList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*n = needsList{node.Value}
		return nil
	}
	var list []string
	if err := node.Decode(&list); err != nil {
		return err
	}
	*n = list
	return nil
}

func readRepoFile(t *testing.T, path string) []byte {
	t.Helper()
	_, testFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test file")
	}
	content, err := os.ReadFile(filepath.Join(filepath.Dir(testFile), "..", "..", path))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return content
}

func localCIJobs(t *testing.T) map[string]workflowJob {
	t.Helper()
	var workflow struct {
		Jobs map[string]workflowJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(readRepoFile(t, ".github/workflows/ci_local.yml"), &workflow); err != nil {
		t.Fatalf("parse ci_local.yml: %v", err)
	}
	return workflow.Jobs
}

func job(t *testing.T, jobs map[string]workflowJob, id string) workflowJob {
	t.Helper()
	j, ok := jobs[id]
	if !ok {
		t.Fatalf("ci_local.yml has no %s job", id)
	}
	return j
}

// stepRunning returns the job's step whose run script is exactly cmd.
func stepRunning(j workflowJob, cmd string) (workflowStep, bool) {
	for _, s := range j.Steps {
		if strings.TrimSpace(s.Run) == cmd {
			return s, true
		}
	}
	return workflowStep{}, false
}

func uploadedArtifact(t *testing.T, j workflowJob, jobID string) workflowStep {
	t.Helper()
	for _, s := range j.Steps {
		if strings.HasPrefix(s.Uses, "actions/upload-artifact@") {
			return s
		}
	}
	t.Fatalf("%s uploads no artifact", jobID)
	return workflowStep{}
}

// TestCIWorkflow_CRAPGateCallsGazeReusableGate checks that the CRAP Gate
// is Gaze's change-based gate at v2.11.1, on code PRs only, fed by the
// two coverage jobs, keeping only the contract coverage minimum as a
// whole-repo limit.
func TestCIWorkflow_CRAPGateCallsGazeReusableGate(t *testing.T) {
	t.Parallel()
	jobs := localCIJobs(t)
	gate := job(t, jobs, "crap-gate")

	if want := gazeGateWorkflow + "@" + gazeV2111SHA; gate.Uses != want {
		t.Errorf("crap-gate uses %q, want %q", gate.Uses, want)
	}
	if got := gate.With["gaze-version"]; got != "v2.11.1" {
		t.Errorf("crap-gate gaze-version = %q, want v2.11.1 (the pinned release)", got)
	}
	if got := gate.With["min-contract-coverage"]; got != "55" {
		t.Errorf("crap-gate min-contract-coverage = %q, want 55", got)
	}
	for _, limit := range []string{"max-crapload", "max-gaze-crapload"} {
		if v, ok := gate.With[limit]; ok {
			t.Errorf("crap-gate sets the whole-repo limit %s = %q; PRs are gated on what they change", limit, v)
		}
	}
	if got := gate.With["coverage-artifact"]; got != uploadedArtifact(t, job(t, jobs, "build-and-test"), "build-and-test").With["name"] {
		t.Errorf("crap-gate coverage-artifact = %q, want the artifact build-and-test uploads", got)
	}
	if got := gate.With["base-coverage-artifact"]; got != uploadedArtifact(t, job(t, jobs, "base-coverage"), "base-coverage").With["name"] {
		t.Errorf("crap-gate base-coverage-artifact = %q, want the artifact base-coverage uploads", got)
	}
	for _, need := range []string{"changes", "build-and-test", "base-coverage"} {
		if !contains(gate.Needs, need) {
			t.Errorf("crap-gate does not need %s", need)
		}
	}
	// Runs when a coverage job failed, so it fails closed on the missing
	// artifact; never on a push or a chore PR.
	for _, part := range []string{"!cancelled()", "github.event_name == 'pull_request'", "needs.changes.outputs.code == 'true'"} {
		if !strings.Contains(gate.If, part) {
			t.Errorf("crap-gate if %q is missing %q", gate.If, part)
		}
	}
}

// TestCIWorkflow_BaseCoverageMatchesPRCoverage checks that the base
// coverage is made at the PR's base commit with the very test command
// that makes the PR's, in parallel with it, and that it blanks the
// committed baseline the gate would otherwise compare the base with.
func TestCIWorkflow_BaseCoverageMatchesPRCoverage(t *testing.T) {
	t.Parallel()
	jobs := localCIJobs(t)
	base := job(t, jobs, "base-coverage")

	if _, ok := stepRunning(job(t, jobs, "build-and-test"), coverageCommand); !ok {
		t.Errorf("build-and-test does not run %q", coverageCommand)
	}
	if _, ok := stepRunning(base, coverageCommand); !ok {
		t.Errorf("base-coverage does not run %q, the test command build-and-test runs", coverageCommand)
	}
	if contains(base.Needs, "build-and-test") {
		t.Error("base-coverage needs build-and-test; the two must run in parallel")
	}
	for _, part := range []string{"github.event_name == 'pull_request'", "needs.changes.outputs.code == 'true'"} {
		if !strings.Contains(base.If, part) {
			t.Errorf("base-coverage if %q is missing %q", base.If, part)
		}
	}
	checkout := base.Steps[0]
	if !strings.HasPrefix(checkout.Uses, "actions/checkout@") || checkout.With["ref"] != "${{ github.event.pull_request.base.sha }}" {
		t.Errorf("base-coverage must first check out the PR's base commit, got %+v", checkout)
	}
	if _, ok := stepRunning(base, "mkdir -p .gaze\n: > .gaze/baseline.json"); !ok {
		t.Error("base-coverage does not blank .gaze/baseline.json")
	}
	upload := uploadedArtifact(t, base, "base-coverage")
	paths := strings.Fields(upload.With["path"])
	if !contains(paths, "coverage.out") || !contains(paths, ".gaze/baseline.json") {
		t.Errorf("base-coverage uploads %q, want coverage.out and the blank .gaze/baseline.json", paths)
	}
	if upload.With["include-hidden-files"] != "true" {
		t.Error("base-coverage must upload with include-hidden-files: true, or .gaze/ is left out")
	}
}

// TestGazeConfig_GateThresholdsKeepTheOldLimitsStrict checks that the
// gate flags functions at the score the replaced CRAPload and
// GazeCRAPload limits counted (15), not gaze's default of 30.
func TestGazeConfig_GateThresholdsKeepTheOldLimitsStrict(t *testing.T) {
	t.Parallel()
	var cfg struct {
		Baseline map[string]float64 `yaml:"baseline"`
	}
	if err := yaml.Unmarshal(readRepoFile(t, ".gaze.yaml"), &cfg); err != nil {
		t.Fatalf("parse .gaze.yaml: %v", err)
	}
	for _, key := range []string{"new_function_threshold", "new_function_gaze_crap_threshold"} {
		if got, ok := cfg.Baseline[key]; !ok || got != 15 {
			t.Errorf(".gaze.yaml baseline.%s = %v (set: %v), want 15", key, got, ok)
		}
	}
}

// TestCIWorkflow_GazeAIReportOnV2110KeepsMainLimits checks that the
// push-time AI report moved to v2.11.1 with its whole-repo limits intact.
func TestCIWorkflow_GazeAIReportOnV2110KeepsMainLimits(t *testing.T) {
	t.Parallel()
	report := job(t, localCIJobs(t), "gaze-ai-report")
	if want := gazeAIWorkflow + "@" + gazeV2111SHA; report.Uses != want {
		t.Errorf("gaze-ai-report uses %q, want %q", report.Uses, want)
	}
	for input, want := range map[string]string{
		"max-crapload":          "30",
		"max-gaze-crapload":     "12",
		"min-contract-coverage": "55",
	} {
		if got := report.With[input]; got != want {
			t.Errorf("gaze-ai-report %s = %q, want %q", input, got, want)
		}
	}
}

// TestMakefile_CRAPGateMatchesCI checks that make crap-gate runs the
// local twin of the gate with the contract coverage minimum CI uses.
func TestMakefile_CRAPGateMatchesCI(t *testing.T) {
	t.Parallel()
	makefile := string(readRepoFile(t, "Makefile"))
	if !regexp.MustCompile(`(?m)^CRAP_GATE_MIN_CONTRACT_COVERAGE := 55$`).MatchString(makefile) {
		t.Error("Makefile CRAP_GATE_MIN_CONTRACT_COVERAGE is not 55, the CRAP Gate's min-contract-coverage")
	}
	for _, gone := range []string{"CRAP_GATE_MAX_CRAPLOAD", "CRAP_GATE_MAX_GAZE_CRAPLOAD"} {
		if strings.Contains(makefile, gone) {
			t.Errorf("Makefile still sets %s, a whole-repo limit CI no longer enforces on PRs", gone)
		}
	}
	if !strings.Contains(makefile, "scripts/crap-gate.sh $(CRAP_GATE_BASE) $(GAZE_COVERPROFILE) $(CRAP_GATE_REPORT) $(CRAP_GATE_MIN_CONTRACT_COVERAGE)") {
		t.Error("make crap-gate does not run scripts/crap-gate.sh")
	}
	script := string(readRepoFile(t, "scripts/crap-gate.sh"))
	for _, part := range []string{coverageCommand, "--baseline-regressions=over-threshold", ": >\"$tmp/base/.gaze/baseline.json\""} {
		if !strings.Contains(script, part) {
			t.Errorf("scripts/crap-gate.sh is missing %q", part)
		}
	}
}

// Job ids in needs may carry digits (plugin-tests-v2); the lookup
// below still fails closed when ci-ok reads a job it does not need.
var needsExpr = regexp.MustCompile(`^\$\{\{ needs\.([a-z0-9-]+)\.result \}\}$`)

// TestCIWorkflow_CIOKVerdicts runs CI OK's script against job results:
// on a code PR the gate and its base coverage must succeed; on a push
// or a chore PR they must be skipped.
func TestCIWorkflow_CIOKVerdicts(t *testing.T) {
	t.Parallel()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found")
	}
	ok := job(t, localCIJobs(t), "ci-ok")
	if len(ok.Steps) != 1 {
		t.Fatalf("ci-ok has %d steps, want 1", len(ok.Steps))
	}
	step := ok.Steps[0]
	for _, need := range []string{"base-coverage", "crap-gate"} {
		if !contains(ok.Needs, need) {
			t.Errorf("ci-ok does not need %s", need)
		}
	}

	all := func(result string) map[string]string {
		r := map[string]string{}
		for _, n := range ok.Needs {
			r[n] = result
		}
		r["changes"] = "success"
		return r
	}
	with := func(base map[string]string, kv ...string) map[string]string {
		r := map[string]string{}
		for k, v := range base {
			r[k] = v
		}
		for i := 0; i+1 < len(kv); i += 2 {
			r[kv[i]] = kv[i+1]
		}
		return r
	}
	pushResults := with(all("success"), "base-coverage", "skipped", "crap-gate", "skipped")

	cases := []struct {
		name    string
		event   string
		code    string
		results map[string]string
		pass    bool
	}{
		{"code PR, all succeed", "pull_request", "true", all("success"), true},
		{"code PR, gate fails", "pull_request", "true", with(all("success"), "crap-gate", "failure"), false},
		{"code PR, gate skipped", "pull_request", "true", with(all("success"), "crap-gate", "skipped"), false},
		{"code PR, gate cancelled", "pull_request", "true", with(all("success"), "crap-gate", "cancelled"), false},
		{"code PR, base coverage failed first", "pull_request", "true", with(all("success"), "base-coverage", "failure", "crap-gate", "failure"), false},
		{"code PR, base coverage failed, gate skipped", "pull_request", "true", with(all("success"), "base-coverage", "failure", "crap-gate", "skipped"), false},
		{"code PR, PR coverage failed, gate skipped", "pull_request", "true", with(all("success"), "build-and-test", "failure", "crap-gate", "skipped"), false},
		{"code PR, v2 plugin suite fails", "pull_request", "true", with(all("success"), "plugin-tests-v2", "failure"), false},
		{"code PR, v2 plugin suite skipped", "pull_request", "true", with(all("success"), "plugin-tests-v2", "skipped"), false},
		{"chore PR, all skipped", "pull_request", "false", all("skipped"), true},
		{"chore PR, gate ran", "pull_request", "false", with(all("skipped"), "crap-gate", "success"), false},
		{"push, gate skipped", "push", "true", pushResults, true},
		{"push, gate ran", "push", "true", with(pushResults, "crap-gate", "success"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := []string{"PATH=" + os.Getenv("PATH")}
			for name, expr := range step.Env {
				var value string
				switch {
				case expr == "${{ github.event_name }}":
					value = tc.event
				case expr == "${{ needs.changes.outputs.code }}":
					value = tc.code
				case needsExpr.MatchString(expr):
					need := needsExpr.FindStringSubmatch(expr)[1]
					if !contains(ok.Needs, need) {
						t.Fatalf("ci-ok reads %s but does not need it", need)
					}
					value = tc.results[need]
				default:
					t.Fatalf("ci-ok env %s = %q: unknown expression", name, expr)
				}
				env = append(env, name+"="+value)
			}
			cmd := exec.Command(bash, "-e", "-c", step.Run)
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if passed := err == nil; passed != tc.pass {
				t.Errorf("CI OK passed = %v, want %v; output:\n%s", passed, tc.pass, out)
			}
		})
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
