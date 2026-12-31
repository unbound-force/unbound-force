package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
	"github.com/unbound-force/unbound-force/internal/sandbox"
	"github.com/unbound-force/unbound-force/internal/scaffold"
	"github.com/unbound-force/unbound-force/internal/schemas"
)

// defaultEmbeddingModel is the enterprise-grade embedding model
// used by Dewey for semantic search. Defined locally to avoid a
// circular dependency on internal/setup. Overridden by
// Options.EmbeddingModel when set.
const defaultEmbeddingModel = "granite-embedding:30m"

// embeddingModel returns the configured embedding model name.
// Falls back to defaultEmbeddingModel when Options.EmbeddingModel
// is empty.
func embeddingModel(opts *Options) string {
	if opts.EmbeddingModel != "" {
		return opts.EmbeddingModel
	}
	return defaultEmbeddingModel
}

// checkDetectedEnvironment builds the "Detected Environment" group
// listing all detected managers per FR-000a. All items are Pass
// severity — this section is informational only.
func checkDetectedEnvironment(env DetectedEnvironment) CheckGroup {
	group := CheckGroup{
		Name:    "Detected Environment",
		Results: []CheckResult{},
	}

	for _, m := range env.Managers {
		group.Results = append(group.Results, CheckResult{
			Name:     string(m.Kind),
			Severity: Pass,
			Message:  managerDescription(m.Kind) + " (" + strings.Join(m.Manages, ", ") + ")",
			Detail:   m.Path,
		})
	}

	if len(group.Results) == 0 {
		group.Results = append(group.Results, CheckResult{
			Name:     "none",
			Severity: Pass,
			Message:  "No version managers detected",
			Detail:   "Using system defaults",
		})
	}

	return group
}

// managerDescription returns a human-readable description for a
// manager kind.
func managerDescription(kind ManagerKind) string {
	switch kind {
	case ManagerGoenv:
		return "Go version manager"
	case ManagerPyenv:
		return "Python version manager"
	case ManagerNvm:
		return "Node version manager"
	case ManagerFnm:
		return "Fast Node manager"
	case ManagerMise:
		return "Polyglot version manager"
	case ManagerBun:
		return "Bun JavaScript runtime"
	case ManagerHomebrew:
		return "Package manager"
	default:
		return string(kind)
	}
}

// toolSpec defines how to check a binary tool.
type toolSpec struct {
	name         string
	required     bool // true=Fail if missing, false=Warn or Pass(info)
	recommended  bool // true=Warn if missing (recommended tools)
	versionCmd   []string
	versionParse func(output string) (string, error)
	minVersion   string
	versionCheck func(version string, min string) bool
}

// coreToolSpecs defines the 8 binaries to check per FR-001/002/003.
var coreToolSpecs = []toolSpec{
	{
		name:         "go",
		required:     true,
		versionCmd:   []string{"go", "version"},
		versionParse: parseGoVersion,
		minVersion:   "1.24",
		versionCheck: checkGoVersion,
	},
	{
		name:     "opencode",
		required: true,
	},
	{
		name:        "gaze",
		recommended: true,
	},
	{
		name:         "node",
		versionCmd:   []string{"node", "--version"},
		versionParse: parseNodeVersion,
		minVersion:   "18",
		versionCheck: checkNodeVersion,
	},
	{
		name: "gh",
	},
	{
		name: "replicator",
	},
	{
		name: "ollama",
	},
	{
		name:         "podman",
		required:     true,
		versionCmd:   []string{"podman", "--version"},
		versionParse: parsePodmanVersion,
		minVersion:   "4.3",
		versionCheck: checkPodmanVersion,
	},
}

// checkCoreTools checks the core binaries per FR-001/002/003.
func checkCoreTools(opts *Options, env DetectedEnvironment) CheckGroup {
	group := CheckGroup{
		Name:    "Core Tools",
		Results: []CheckResult{},
	}

	for _, spec := range coreToolSpecs {
		result := checkOneTool(spec, opts, env)
		group.Results = append(group.Results, result)

		// Ollama post-check: when ollama is found, verify
		// the granite-embedding:30m model is pulled.
		if spec.name == "ollama" && result.Severity == Pass && result.Message != "not found" {
			result = checkOllamaModel(opts, result)
			// Replace the last result with the enriched one.
			group.Results[len(group.Results)-1] = result
		}

		// OpenCode post-check: when opencode is found, report the
		// installed major version line (v1 vs v2) and exact version
		// through the shared runtimeversion helper (SC-FR-030, design
		// D5). Doctor MUST NOT grow a second version detector: the
		// probe populates the named JSON fields on the opencode check
		// and the message the text output renders.
		if spec.name == "opencode" && result.Severity == Pass && result.Message != "not found" {
			result = checkOpenCodeMajor(opts, result)
			// Replace the last result with the enriched one.
			group.Results[len(group.Results)-1] = result
		}

		// Podman post-check: when podman passes presence +
		// version, verify runtime health via `podman info`.
		// Platform-aware: macOS checks machine existence first.
		if spec.name == "podman" && result.Severity == Pass && result.Message != "not found" {
			runtimeResult := checkPodmanRuntime(opts)
			group.Results = append(group.Results, runtimeResult)

			// Docker shim detection: check if `docker` in
			// PATH is a symlink/shim to Podman (D8a).
			if shimResult := checkDockerPodmanShim(opts); shimResult != nil {
				group.Results = append(group.Results, *shimResult)
			}
		}
	}

	return group
}

// checkOllamaModel checks whether the configured embedding model
// is available in the local Ollama installation. Enriches the
// existing CheckResult with model status.
func checkOllamaModel(opts *Options, base CheckResult) CheckResult {
	model := embeddingModel(opts)
	output, err := opts.ExecCmd("ollama", "list")
	if err != nil {
		// ollama list failed — keep existing result, add hint.
		base.InstallHint = "ollama pull " + model
		return base
	}

	if strings.Contains(string(output), "granite-embedding") {
		base.Message = base.Message + " (" + model + " model ready)"
		return base
	}

	// Model not pulled.
	base.InstallHint = "ollama pull " + model
	base.Message = base.Message + " (model not pulled)"
	return base
}

// checkOpenCodeMajor enriches the opencode presence result with the
// installed major version line and exact version per SC-FR-030: the check's
// JSON payload carries them as the named fields installed_major and
// installed_version, and its message states them so the text output reads
// "installed — v2 (2.6.6)". The major comes from the shared runtimeversion
// helper through the RuntimeProbe seam — the single version decision point
// (SC-FR-025, design D1) — so doctor never runs its own version probe. The
// operator-configured probe bound is parsed fail-closed: an invalid value
// fails this check fast, naming the received value and the accepted bounds,
// before any probe runs; an unverifiable major is a warning that names the
// probe error, never a guessed default.
func checkOpenCodeMajor(opts *Options, base CheckResult) CheckResult {
	timeout, err := runtimeversion.ParseTimeout(opts.ProbeTimeoutSeconds)
	if err != nil {
		return CheckResult{
			Name:     base.Name,
			Severity: Fail,
			Message:  err.Error(),
			Detail:   base.Detail,
		}
	}
	probe := opts.RuntimeProbe
	if probe == nil {
		probe = defaultRuntimeProbe
	}
	probed, err := probe(opts.LookPath, timeout)
	if err != nil {
		return CheckResult{
			Name:     base.Name,
			Severity: Warn,
			Message:  base.Message + " — major could not be verified: " + err.Error(),
			Detail:   base.Detail,
		}
	}
	base.InstalledMajor = strconv.FormatUint(uint64(probed.Major), 10)
	base.InstalledVersion = probed.Version.String()
	base.Message = base.Message + " — " + probed.Major.String() + " (" + probed.Version.String() + ")"
	return base
}

// checkPodmanRuntime validates that Podman is functional by
// running `podman info`. On macOS, first checks for a Podman
// machine via `podman machine list`. Uses opts.goos() for
// platform branching to enable cross-platform test isolation
// per Constitution Principle IV and design D8.
func checkPodmanRuntime(opts *Options) CheckResult {
	if opts.goos() == "darwin" {
		return checkPodmanRuntimeDarwin(opts)
	}
	return checkPodmanRuntimeLinux(opts)
}

// checkPodmanRuntimeDarwin checks Podman runtime health on macOS.
// First verifies a Podman machine exists, then checks `podman info`.
func checkPodmanRuntimeDarwin(opts *Options) CheckResult {
	// Check for machine existence.
	machineOutput, machineErr := opts.ExecCmd("podman", "machine", "list", "--format", "{{.Name}}")
	if machineErr != nil || strings.TrimSpace(string(machineOutput)) == "" {
		return CheckResult{
			Name:        "podman runtime",
			Severity:    Fail,
			Message:     "no Podman machine found",
			InstallHint: "podman machine init && podman machine start",
		}
	}

	// Machine exists — check if podman info succeeds.
	_, infoErr := opts.ExecCmd("podman", "info")
	if infoErr != nil {
		return CheckResult{
			Name:        "podman runtime",
			Severity:    Fail,
			Message:     "Podman machine may not be running",
			InstallHint: "podman machine start",
		}
	}

	return CheckResult{
		Name:     "podman runtime",
		Severity: Pass,
		Message:  "running",
	}
}

// checkPodmanRuntimeLinux checks Podman runtime health on Linux.
// Runs `podman info` directly since Linux does not use machines.
func checkPodmanRuntimeLinux(opts *Options) CheckResult {
	_, infoErr := opts.ExecCmd("podman", "info")
	if infoErr != nil {
		return CheckResult{
			Name:        "podman runtime",
			Severity:    Fail,
			Message:     "Podman not responding",
			InstallHint: "systemctl --user status podman.socket",
		}
	}

	return CheckResult{
		Name:     "podman runtime",
		Severity: Pass,
		Message:  "running",
	}
}

// checkDockerPodmanShim checks whether `docker` in PATH is a
// symlink or shim pointing to Podman. Returns nil if docker is
// not in PATH (silently skipped). When docker is found, resolves
// the binary via EvalSymlinks and checks if the resolved path
// contains "podman". Informational only (Pass severity in both
// cases). Design decision D8a.
func checkDockerPodmanShim(opts *Options) *CheckResult {
	dockerPath, err := opts.LookPath("docker")
	if err != nil {
		// docker not in PATH — skip silently.
		return nil
	}

	resolved, evalErr := opts.EvalSymlinks(dockerPath)
	if evalErr != nil {
		// Cannot resolve symlink — skip silently.
		return nil
	}

	if strings.Contains(strings.ToLower(resolved), "podman") {
		return &CheckResult{
			Name:     "docker",
			Severity: Pass,
			Message:  "docker is a Podman shim (" + resolved + ")",
		}
	}

	return &CheckResult{
		Name:     "docker",
		Severity: Pass,
		Message:  "Docker detected (not Podman)",
		Detail:   "Sandbox uses Podman, not Docker. docker and podman commands may behave differently.",
	}
}

// checkOneTool checks a single tool binary.
func checkOneTool(spec toolSpec, opts *Options, env DetectedEnvironment) CheckResult {
	// Apply ToolSeverities config override before checking.
	if opts.ToolSeverities != nil {
		if override, ok := opts.ToolSeverities[spec.name]; ok {
			switch override {
			case "required":
				spec.required = true
				spec.recommended = false
			case "recommended":
				spec.required = false
				spec.recommended = true
			case "optional":
				spec.required = false
				spec.recommended = false
			}
		}
	}

	path, err := opts.LookPath(spec.name)
	if err != nil {
		// Tool not found — determine severity based on classification.
		sev := Pass // optional: informational
		if spec.required {
			sev = Fail
		} else if spec.recommended {
			sev = Warn
		}

		return CheckResult{
			Name:        spec.name,
			Severity:    sev,
			Message:     "not found",
			InstallHint: installHint(spec.name, env),
			InstallURL:  installURL(spec.name),
		}
	}

	// Tool found — detect provenance and version.
	manager := DetectProvenance(path, opts)
	viaStr := ""
	if manager != ManagerUnknown {
		viaStr = " via " + string(manager)
	}

	// If there's a version command, run it.
	if len(spec.versionCmd) > 0 && spec.versionParse != nil {
		output, execErr := opts.ExecCmd(spec.versionCmd[0], spec.versionCmd[1:]...)
		if execErr != nil {
			// Command failed — pass with warning about version.
			return CheckResult{
				Name:     spec.name,
				Severity: Warn,
				Message:  "installed, version could not be verified" + viaStr,
				Detail:   path,
			}
		}

		version, parseErr := spec.versionParse(string(output))
		if parseErr != nil {
			// Unparseable version output — pass with warning per edge case.
			return CheckResult{
				Name:     spec.name,
				Severity: Warn,
				Message:  "installed, version could not be verified" + viaStr,
				Detail:   path,
			}
		}

		// Check minimum version if specified.
		if spec.minVersion != "" && spec.versionCheck != nil {
			if !spec.versionCheck(version, spec.minVersion) {
				hint := installHint(spec.name, env)
				return CheckResult{
					Name:        spec.name,
					Severity:    Fail,
					Message:     version + viaStr + " (requires >= " + spec.minVersion + ")",
					Detail:      path,
					InstallHint: hint,
					InstallURL:  installURL(spec.name),
				}
			}
		}

		return CheckResult{
			Name:     spec.name,
			Severity: Pass,
			Message:  version + viaStr,
			Detail:   path,
		}
	}

	// No version command — just report as installed.
	return CheckResult{
		Name:     spec.name,
		Severity: Pass,
		Message:  "installed" + viaStr,
		Detail:   path,
	}
}

// parseGoVersion extracts the version from `go version` output.
// Expected format: "go version go1.24.3 darwin/arm64"
func parseGoVersion(output string) (string, error) {
	parts := strings.Fields(output)
	for _, p := range parts {
		if strings.HasPrefix(p, "go") && len(p) > 2 {
			ver := strings.TrimPrefix(p, "go")
			// Verify it looks like a version number.
			if len(ver) > 0 && (ver[0] >= '0' && ver[0] <= '9') {
				return ver, nil
			}
		}
	}
	return "", fmt.Errorf("could not parse go version from: %s", output)
}

// checkGoVersion verifies Go version >= minimum.
func checkGoVersion(version, min string) bool {
	vMajor, vMinor := parseVersionParts(version)
	mMajor, mMinor := parseVersionParts(min)

	if vMajor != mMajor {
		return vMajor > mMajor
	}
	return vMinor >= mMinor
}

// parseVersionParts extracts major.minor from a version string.
// Handles non-numeric suffixes like "25-abcdef" by extracting
// the leading numeric portion.
func parseVersionParts(version string) (int, int) {
	parts := strings.SplitN(version, ".", 3)
	major := 0
	minor := 0
	if len(parts) >= 1 {
		major, _ = strconv.Atoi(extractLeadingDigits(parts[0]))
	}
	if len(parts) >= 2 {
		minor, _ = strconv.Atoi(extractLeadingDigits(parts[1]))
	}
	return major, minor
}

// extractLeadingDigits returns the leading numeric portion of a
// string. E.g., "25-abcdef" -> "25", "3" -> "3".
func extractLeadingDigits(s string) string {
	for i, c := range s {
		if c < '0' || c > '9' {
			return s[:i]
		}
	}
	return s
}

// parseNodeVersion extracts the version from `node --version` output.
// Expected format: "v22.15.0"
func parseNodeVersion(output string) (string, error) {
	trimmed := strings.TrimSpace(output)
	if strings.HasPrefix(trimmed, "v") {
		return strings.TrimPrefix(trimmed, "v"), nil
	}
	return "", fmt.Errorf("could not parse node version from: %s", output)
}

// checkNodeVersion verifies Node.js version >= minimum.
func checkNodeVersion(version, min string) bool {
	vMajor, _ := parseVersionParts(version)
	mMajor, _ := parseVersionParts(min)
	return vMajor >= mMajor
}

// parsePodmanVersion extracts the version from `podman --version`
// output. Expected format: "podman version X.Y.Z". Follows the
// doctor versionParse pattern (returns string, error) rather than
// the sandbox package's (int, int, error) pattern per design R5.
func parsePodmanVersion(output string) (string, error) {
	parts := strings.Fields(strings.TrimSpace(output))
	if len(parts) < 3 {
		return "", fmt.Errorf("could not parse podman version from: %s", output)
	}
	version := parts[len(parts)-1]
	// Verify it looks like a version number.
	if len(version) == 0 || version[0] < '0' || version[0] > '9' {
		return "", fmt.Errorf("could not parse podman version from: %s", output)
	}
	return version, nil
}

// checkPodmanVersion verifies Podman version >= minimum using
// major.minor comparison.
func checkPodmanVersion(version, min string) bool {
	vMajor, vMinor := parseVersionParts(version)
	mMajor, mMinor := parseVersionParts(min)
	if vMajor != mMajor {
		return vMajor > mMajor
	}
	return vMinor >= mMinor
}

// replicatorMinVersion is the minimum Replicator version the doctor
// accepts. Replicator v0.7.0 made `replicator init` smart-sync
// agent-kit scaffolding by default, which uf init and scaffold
// maintenance now rely on. Kept as a named constant for a single
// source of truth (a future bump is one line plus tests) and
// deliberately not configurable: the floor is a dependency
// statement of this CLI version, not a user preference.
// Provenance: openspec/changes/replicator-version-floor/ (design D5).
const replicatorMinVersion = "0.7.0"

// parseReplicatorVersion extracts the numeric major.minor.patch
// core from `replicator --version` output. Expected format
// (observed 2026-10-27): "replicator version v0.6.0-7-gea86d27-dirty".
//
// It locates the token immediately after the "version" keyword,
// strips the leading "v", cuts at the first "-" (dropping
// git-describe and semver pre-release suffixes), and validates
// that the remainder is exactly three dot-separated numeric
// components. The leading "v" is required rather than optional:
// a token without it signals output-format drift, which must
// surface as an error (a fail-open warning in the caller) rather
// than a silent pass.
// Provenance: openspec/changes/replicator-version-floor/ (design D4).
func parseReplicatorVersion(output string) (string, error) {
	parseErr := fmt.Errorf("could not parse replicator version from: %s", output)

	// Locate the first "version" keyword token.
	fields := strings.Fields(output)
	idx := -1
	for i, tok := range fields {
		if tok == "version" {
			idx = i
			break
		}
	}
	if idx < 0 || idx+1 >= len(fields) {
		return "", parseErr
	}
	token := fields[idx+1]
	// The leading "v" is part of the pinned output format.
	if !strings.HasPrefix(token, "v") {
		return "", parseErr
	}
	core := strings.TrimPrefix(token, "v")
	// Drop git-describe and pre-release suffixes (e.g.
	// "-7-gea86d27-dirty") before comparing against the floor.
	if idx := strings.IndexByte(core, '-'); idx >= 0 {
		core = core[:idx]
	}
	// Require a numeric major.minor.patch core.
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return "", parseErr
	}
	for _, part := range parts {
		if !isAllDigits(part) {
			return "", parseErr
		}
	}
	return core, nil
}

// isAllDigits reports whether s is non-empty and contains only
// ASCII digits. Stricter than strconv.Atoi, which also accepts
// signed values such as "+7".
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// checkReplicatorVersion reports whether a parsed Replicator
// version core is at or above the given floor, comparing all
// three major.minor.patch components numerically.
//
// It deliberately does not reuse parseVersionParts (major.minor
// only): a two-part compare cannot distinguish patch levels and
// would make a future floor such as 0.7.1 indistinguishable
// from 0.7.0. Both arguments are expected to be validated
// major.minor.patch cores — parseReplicatorVersion produces the
// version side and the caller passes replicatorMinVersion as
// the floor. A value that is not exactly three numeric
// components fails closed: it can never satisfy the floor, so
// malformed input surfaces as a below-floor warning rather than
// a silent pass.
// Provenance: openspec/changes/replicator-version-floor/ (design D4).
func checkReplicatorVersion(version, min string) bool {
	vMajor, vMinor, vPatch, vOK := parseVersionTriple(version)
	mMajor, mMinor, mPatch, mOK := parseVersionTriple(min)
	if !vOK || !mOK {
		return false
	}
	if vMajor != mMajor {
		return vMajor > mMajor
	}
	if vMinor != mMinor {
		return vMinor > mMinor
	}
	return vPatch >= mPatch
}

// parseVersionTriple splits a major.minor.patch core into its
// three numeric components. ok is false when the input is not
// exactly three dot-separated numeric components — unlike
// parseVersionParts it does not silently coerce malformed parts
// to zero, so the three-part comparison stays strict.
func parseVersionTriple(v string) (major, minor, patch int, ok bool) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	var nums [3]int
	for i, part := range parts {
		if !isAllDigits(part) {
			return 0, 0, 0, false
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			// isAllDigits rules out signs and letters, but
			// Atoi still fails on overflow for absurdly
			// long digit runs.
			return 0, 0, 0, false
		}
		nums[i] = n
	}
	return nums[0], nums[1], nums[2], true
}

// replicatorVersionResult runs `replicator --version` and shapes the
// version-floor sub-check result (design D1, D3, D6, D7). The
// applicable floor is serialized in Detail on every outcome — pass,
// below-floor, and fail-open — so machine consumers of `uf doctor
// --format json` can see which floor is enforced, per the change
// spec's JSON-visibility requirement.
// Provenance: openspec/changes/replicator-version-floor/.
func replicatorVersionResult(opts *Options) CheckResult {
	// The 5-second timeout mirrors the group's ExecCmdTimeout pattern
	// at a tighter bound than the 10-second doctor delegation: version
	// reporting is a fast local operation, so a hung or corrupted
	// binary surfaces as "version could not be verified" rather than
	// stalling doctor.
	verOutput, verErr := opts.ExecCmdTimeout(5*time.Second, "replicator", "--version")
	verCore := ""
	if verErr == nil {
		verCore, verErr = parseReplicatorVersion(string(verOutput))
	}
	if verErr != nil {
		// Fail open per design D2/D6: a failed, timed-out, or
		// unparseable version command means the version is unknown —
		// not known-bad — so this warns rather than fails. The
		// version outcome never suppresses the remaining sub-checks
		// (design D7): an old binary still yields a full picture.
		return CheckResult{
			Name:        "replicator version",
			Severity:    Warn,
			Message:     "version could not be verified",
			Detail:      "version floor: v" + replicatorMinVersion,
			InstallHint: "Run: replicator --version manually",
		}
	}
	if checkReplicatorVersion(verCore, replicatorMinVersion) {
		return CheckResult{
			Name:     "replicator version",
			Severity: Pass,
			Message:  "v" + verCore,
			Detail:   "version floor: v" + replicatorMinVersion,
		}
	}
	// Below floor: Warn, never Fail — an outdated install must not be
	// treated more harshly than a missing one (design D2).
	return CheckResult{
		Name:        "replicator version",
		Severity:    Warn,
		Message:     "v" + verCore + " (requires >= v" + replicatorMinVersion + ")",
		Detail:      "version floor: v" + replicatorMinVersion,
		InstallHint: "brew upgrade unbound-force/tap/replicator",
		InstallURL:  installURL("replicator"),
	}
}

// checkReplicator checks the Replicator installation and version floor,
// runs `replicator doctor`, checks .uf/replicator/ and MCP config per
// FR-011.
func checkReplicator(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "Replicator",
		Results: []CheckResult{},
	}

	// Check 1: replicator binary.
	replicatorPath, err := opts.LookPath("replicator")
	if err != nil {
		group.Results = append(group.Results, CheckResult{
			Name:        "replicator",
			Severity:    Warn,
			Message:     "not found",
			InstallHint: "brew install unbound-force/tap/replicator",
			InstallURL:  "https://github.com/unbound-force/replicator",
		})
		return group
	}

	group.Results = append(group.Results, CheckResult{
		Name:     "replicator",
		Severity: Pass,
		Message:  "installed",
		Detail:   replicatorPath,
	})

	// Check 2: replicator version floor (design D1, D3, D6, D7).
	group.Results = append(group.Results, replicatorVersionResult(opts))

	// Check 3: replicator doctor delegation with 10-second timeout.
	output, repErr := opts.ExecCmdTimeout(10*time.Second, "replicator", "doctor")
	if repErr != nil {
		errMsg := repErr.Error()
		if strings.Contains(errMsg, "timed out") || strings.Contains(errMsg, "deadline exceeded") {
			group.Results = append(group.Results, CheckResult{
				Name:        "replicator doctor",
				Severity:    Warn,
				Message:     "replicator doctor timed out",
				InstallHint: "Run replicator doctor manually",
			})
		} else {
			group.Embed = string(output)
			group.Results = append(group.Results, CheckResult{
				Name:        "replicator doctor",
				Severity:    Warn,
				Message:     "replicator doctor reported issues",
				InstallHint: "Run: uf setup",
			})
		}
	} else {
		group.Embed = string(output)
	}

	// Check 4: .uf/replicator/ existence.
	replicatorDirPath := filepath.Join(opts.TargetDir, ".uf", "replicator")
	if info, statErr := os.Stat(replicatorDirPath); statErr == nil && info.IsDir() {
		group.Results = append(group.Results, CheckResult{
			Name:     ".uf/replicator/",
			Severity: Pass,
			Message:  "initialized",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:        ".uf/replicator/",
			Severity:    Warn,
			Message:     "not initialized",
			InstallHint: "Run: uf init",
		})
	}

	// Check 5: MCP config — check for mcp.replicator in opencode.json.
	ocPath := filepath.Join(opts.TargetDir, "opencode.json")
	ocData, readErr := opts.ReadFile(ocPath)
	if readErr != nil {
		group.Results = append(group.Results, CheckResult{
			Name:        "MCP config",
			Severity:    Warn,
			Message:     "opencode.json not found",
			InstallHint: "Run: uf init",
		})
	} else {
		var ocMap map[string]json.RawMessage
		if jsonErr := json.Unmarshal(ocData, &ocMap); jsonErr != nil {
			group.Results = append(group.Results, CheckResult{
				Name:        "MCP config",
				Severity:    Warn,
				Message:     "opencode.json could not be parsed",
				InstallHint: "Fix JSON syntax in opencode.json",
			})
		} else {
			// Check canonical "mcp" key for replicator entry.
			found := false
			if mcpRaw, ok := ocMap["mcp"]; ok {
				var mcpMap map[string]json.RawMessage
				if json.Unmarshal(mcpRaw, &mcpMap) == nil {
					if _, hasKey := mcpMap["replicator"]; hasKey {
						found = true
					}
				}
			}
			if found {
				group.Results = append(group.Results, CheckResult{
					Name:     "MCP config",
					Severity: Pass,
					Message:  "mcp.replicator in opencode.json",
				})
			} else {
				group.Results = append(group.Results, CheckResult{
					Name:        "MCP config",
					Severity:    Warn,
					Message:     "mcp.replicator not in opencode.json",
					InstallHint: "Run: uf init",
				})
			}
		}
	}

	return group
}

// checkConfiguration checks for .uf/config.yaml existence and
// warns about deprecated .uf/sandbox.yaml.
func checkConfiguration(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "Configuration",
		Results: []CheckResult{},
	}

	// Check 1: .uf/config.yaml existence.
	configPath := filepath.Join(opts.TargetDir, ".uf", "config.yaml")
	if _, err := os.Stat(configPath); err == nil {
		group.Results = append(group.Results, CheckResult{
			Name:     ".uf/config.yaml",
			Severity: Pass,
			Message:  "found",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:     ".uf/config.yaml",
			Severity: Pass,
			Message:  "not found (using defaults)",
		})
	}

	// Check 2: deprecated .uf/sandbox.yaml.
	sandboxPath := filepath.Join(opts.TargetDir, ".uf", "sandbox.yaml")
	if _, err := os.Stat(sandboxPath); err == nil {
		group.Results = append(group.Results, CheckResult{
			Name:        ".uf/sandbox.yaml",
			Severity:    Warn,
			Message:     "deprecated — run 'uf config init' to migrate",
			InstallHint: "uf config init",
		})
	}

	return group
}

// checkScaffoldedFiles verifies that uf init files exist
// per FR-006.
func checkScaffoldedFiles(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "Scaffolded Files",
		Results: []CheckResult{},
	}

	// Check .opencode/agents/ with file count.
	agentsDir := filepath.Join(opts.TargetDir, ".opencode", "agents")
	group.Results = append(group.Results, checkDirWithCount(agentsDir, ".opencode/agents/", "agent files", ".md"))

	// Advisory: deployed agent files pinning model: while their
	// embedded template no longer sets one (SC-FR-018). Never
	// Fail — see checkStaleAgentModelPins.
	group.Results = append(group.Results, checkStaleAgentModelPins(opts))

	// Check .opencode/commands/ with file count.
	commandDir := filepath.Join(opts.TargetDir, ".opencode", "commands")
	group.Results = append(group.Results, checkDirWithCount(commandDir, ".opencode/commands/", "command files", ".md"))

	// Warn if legacy .opencode/command/ (singular) still exists.
	legacyCommandDir := filepath.Join(opts.TargetDir, ".opencode", "command")
	if info, err := os.Stat(legacyCommandDir); err == nil && info.IsDir() {
		group.Results = append(group.Results, CheckResult{
			Name:        ".opencode/command/",
			Severity:    Warn,
			Message:     "legacy directory — run 'uf init' to migrate to .opencode/commands/",
			InstallHint: "uf init",
		})
	}

	// Check .opencode/uf/packs/ for convention packs.
	packsDir := filepath.Join(opts.TargetDir, ".opencode", "uf", "packs")
	group.Results = append(group.Results, checkDirWithCount(packsDir, ".opencode/uf/packs/", "convention packs", ".md"))

	// Check .specify/ existence.
	specifyDir := filepath.Join(opts.TargetDir, ".specify")
	if info, err := os.Stat(specifyDir); err == nil && info.IsDir() {
		group.Results = append(group.Results, CheckResult{
			Name:     ".specify/",
			Severity: Pass,
			Message:  "present",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:        ".specify/",
			Severity:    Fail,
			Message:     "not found",
			InstallHint: "Run: uf init",
		})
	}

	// Advisory: a constitution still carrying the removed Cross-Repo
	// Documentation rule (DR-FR-001). Deployed constitutions are
	// user-owned and never overwritten (isNeverOverwrite), so the
	// owner deletes the bullet by hand — Warn only, never Fail.
	group.Results = append(group.Results, checkStaleWebsiteRule(opts))

	// Advisory: .opencode/.gitignore must stay visible to git so the
	// scaffold's deployment reaches the committed tree (SC-FR-019,
	// design D5).
	group.Results = append(group.Results, checkOpencodeGitignoreVisibility(opts))

	// Check .opencode/dcp.jsonc content — verifies that DCP's
	// protectTags feature is configured so <protect> tags in
	// scaffolded commands are honored during context compression.
	group.Results = append(group.Results, checkDCPConfig(opts))

	return group
}

// checkDCPConfig reads .opencode/dcp.jsonc and verifies that
// compress.protectTags is set to true. Returns Fail if the file
// is missing, Warn if it exists but protectTags is not enabled
// or the file is malformed, and Pass if correctly configured.
func checkDCPConfig(opts *Options) CheckResult {
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}

	dcpPath := filepath.Join(opts.TargetDir, ".opencode", "dcp.jsonc")
	data, err := readFile(dcpPath)
	if err != nil {
		return CheckResult{
			Name:        ".opencode/dcp.jsonc",
			Severity:    Fail,
			Message:     "not found",
			InstallHint: "Run: uf init",
		}
	}

	// Strip JSONC comments before parsing — same approach as
	// scaffold's stripJSONCComments but inlined to avoid
	// cross-package coupling for a trivial function.
	stripped := stripDCPComments(data)

	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(stripped, &parsed); err != nil {
		return CheckResult{
			Name:        ".opencode/dcp.jsonc",
			Severity:    Warn,
			Message:     "malformed config",
			InstallHint: "Run: uf init --force",
		}
	}

	compressRaw, ok := parsed["compress"]
	if !ok {
		return CheckResult{
			Name:        ".opencode/dcp.jsonc",
			Severity:    Warn,
			Message:     "protectTags not enabled",
			InstallHint: "Run: uf init --force",
		}
	}

	var compress map[string]json.RawMessage
	if err := json.Unmarshal(compressRaw, &compress); err != nil {
		return CheckResult{
			Name:        ".opencode/dcp.jsonc",
			Severity:    Warn,
			Message:     "malformed compress section",
			InstallHint: "Run: uf init --force",
		}
	}

	ptRaw, ok := compress["protectTags"]
	if !ok {
		return CheckResult{
			Name:        ".opencode/dcp.jsonc",
			Severity:    Warn,
			Message:     "protectTags not enabled",
			InstallHint: "Run: uf init --force",
		}
	}

	var protectTags bool
	if err := json.Unmarshal(ptRaw, &protectTags); err != nil || !protectTags {
		return CheckResult{
			Name:        ".opencode/dcp.jsonc",
			Severity:    Warn,
			Message:     "protectTags not enabled",
			InstallHint: "Run: uf init --force",
		}
	}

	return CheckResult{
		Name:     ".opencode/dcp.jsonc",
		Severity: Pass,
		Message:  "protectTags enabled",
	}
}

// stripDCPComments removes full-line // comments from JSONC content.
// This is intentionally simple — it only handles lines where the
// trimmed content starts with //. Sufficient for the small, well-known
// dcp.jsonc format. Inlined here to avoid cross-package coupling with
// the scaffold package's stripJSONCComments.
func stripDCPComments(data []byte) []byte {
	lines := strings.Split(string(data), "\n")
	var result []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		result = append(result, line)
	}
	return []byte(strings.Join(result, "\n"))
}

// staleAgentModelPinsName is the CheckResult name of the stale
// model-pin advisory, shared with the tests that verify the check.
const staleAgentModelPinsName = "stale model pins"

// checkStaleAgentModelPins surfaces deployed agent files whose YAML
// frontmatter pins model: while the embedded template for the same
// basename no longer sets one (SC-FR-018). It calls the injectable
// comparison core scaffold.FindStaleAgentModelPinsFS — the same core
// the uf init warning reaches through
// scaffold.FindStaleAgentModelPins — rather than reimplementing the
// glob, parse, and compare logic, so the two surfaces cannot drift.
// The scan covers only user-owned agent files: shipped Divisor
// personas are tool-owned (SC-FR-020) and excluded by the shared
// core, so the advisory never names a file uf init itself refreshes.
// Deployed-file reads route through the doctor ReadFile seam (the
// injection every other content-reading check honors); the template
// side still compares against the scaffold's embedded template set,
// so injection stays seam coexistence, never reimplementation.
//
// The check is advisory and never returns Fail: a pin may be
// intentional for a provider-specific deployment, so the doctor
// surfaces drift without blocking on it. Warn severity also keeps
// uf doctor's exit status unchanged, because Run returns an error
// only when a check fails. An empty scan reports Pass — whether no
// stale pins exist or the fail-open helper silently skipped a
// glob, read, or parse failure — and the two are indistinguishable
// by design.
func checkStaleAgentModelPins(opts *Options) CheckResult {
	// The nil fallback mirrors checkDCPConfig: defaults() already
	// fills opts.ReadFile with os.ReadFile, so production behavior
	// is unchanged, while direct check calls with a zero-value
	// Options still read the real filesystem.
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}
	pins := scaffold.FindStaleAgentModelPinsFS(opts.TargetDir, readFile, scaffold.AgentTemplates())
	if len(pins) == 0 {
		return CheckResult{
			Name:     staleAgentModelPinsName,
			Severity: Pass,
			Message:  "no stale pins",
		}
	}

	entries := make([]string, 0, len(pins))
	for _, pin := range pins {
		// pin.File needs no sanitization: a pin is reported only
		// when its basename resolves against the embedded template
		// asset set, so it is always one of the tool's own known
		// file names. pin.Model is arbitrary frontmatter content
		// and is rendered through the same sanitization core the
		// uf init warning uses, so a hostile value cannot break
		// the message into multiple lines or exceed the shared
		// bound.
		entries = append(entries, fmt.Sprintf("%s: %s", pin.File, scaffold.SanitizePinnedModel(pin.Model)))
	}
	return CheckResult{
		Name:        staleAgentModelPinsName,
		Severity:    Warn,
		Message:     fmt.Sprintf("agent files pin a model their template no longer sets: %s", strings.Join(entries, "; ")),
		InstallHint: "Remove the pin by hand or keep it on purpose; agent files are user-owned and `uf init` never edits them",
	}
}

// staleWebsiteRuleName is the CheckResult name of the stale website-rule
// advisory, shared with the tests that verify the check.
const staleWebsiteRuleName = "stale website rule"

// constitutionScanByteCap bounds how many bytes of the constitution the
// advisory reads (escalated spec-review advisory, covered by recorded
// human decision): a real constitution is a few kilobytes, so anything
// past 1 MiB is not a constitution worth scanning and is skipped before
// a single byte is allocated rather than read whole. Binary or
// non-UTF-8 content below the cap is harmless to the scan — the match
// is a plain case-insensitive byte-substring search that never
// interprets the content.
const constitutionScanByteCap = 1 << 20

// checkStaleWebsiteRule surfaces a constitution that still contains the
// Cross-Repo Documentation rule the current template no longer deploys
// (DR-FR-001, design D3-D4). Deployed constitutions are user-owned and
// isNeverOverwrite protects them even from `uf init --force`, so the
// advisory is the only migration path for already-scaffolded repos: it
// names the file, states the bullet is legacy, and leaves the deletion
// to the owner.
//
// The scan matches the anchor "unbound-force/website"
// case-insensitively — one canonical anchor is sufficient because the
// removed bullet is the only place the template referenced that
// repository (design D4). Content reads run through the doctor ReadFile
// seam (the injection every other content-reading check honors) with
// the same nil fallback as checkDCPConfig.
//
// The read is bounded and fails open (escalated spec-review advisory):
// a stat gate skips missing files, directories swapped in for the file,
// non-regular files, and anything past constitutionScanByteCap before
// reading; a post-read bound covers a file that grew between stat and
// read; and any read error — permission-denied among them — reports
// Pass. Fail-open mirrors checkStaleAgentModelPins: an advisory that
// cannot inspect content must not fail a run over it. The check never
// returns Fail, so it cannot change uf doctor's exit status, and its
// InstallHint names a hand deletion — mutating a user-owned
// constitution would contradict isNeverOverwrite semantics.
func checkStaleWebsiteRule(opts *Options) CheckResult {
	// The nil fallback mirrors checkDCPConfig: defaults() already
	// fills opts.ReadFile with os.ReadFile, so production behavior
	// is unchanged, while direct check calls with a zero-value
	// Options still read the real filesystem.
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}

	// filepath.Join over string concatenation (SC-003); the literal
	// segments keep the path anchored under TargetDir (SC-004) — no
	// component is user-controlled and ".." cannot appear. When
	// TargetDir is the repository root this is the repo's own
	// constitution; when it differs, the target directory's copy
	// (DR-FR-001).
	constitutionPath := filepath.Join(opts.TargetDir, ".specify", "memory", "constitution.md")

	// Bound the read before it happens: stat first, so a missing
	// file, a directory, a non-regular file, or an oversized file is
	// skipped without allocating. Every skip reports Pass — an
	// advisory that cannot inspect content must never panic or Fail
	// (DR-FR-001 missing-file scenario).
	info, err := os.Stat(constitutionPath)
	if err != nil {
		return CheckResult{Name: staleWebsiteRuleName, Severity: Pass, Message: "constitution not found"}
	}
	if !info.Mode().IsRegular() {
		return CheckResult{Name: staleWebsiteRuleName, Severity: Pass, Message: "not scanned (not a regular file)"}
	}
	if info.Size() > constitutionScanByteCap {
		return CheckResult{Name: staleWebsiteRuleName, Severity: Pass, Message: "not scanned (file too large)"}
	}

	data, err := readFile(constitutionPath)
	if err != nil {
		// Permission-denied and raced-away files land here; the
		// scan fails open rather than failing the run.
		return CheckResult{Name: staleWebsiteRuleName, Severity: Pass, Message: "not scanned (unreadable)"}
	}
	if len(data) > constitutionScanByteCap {
		// The file grew between stat and read; the post-read bound
		// keeps the scan capped even when the stat snapshot is
		// stale.
		return CheckResult{Name: staleWebsiteRuleName, Severity: Pass, Message: "not scanned (file too large)"}
	}

	// The needle is already lowercase, so lowercasing the content
	// once makes the match case-insensitive (the checkAgentContext
	// precedent). strings.ToLower and strings.Contains treat invalid
	// UTF-8 as opaque bytes, so binary content can neither panic nor
	// mislead the scan.
	if strings.Contains(strings.ToLower(string(data)), "unbound-force/website") {
		return CheckResult{
			Name:        staleWebsiteRuleName,
			Severity:    Warn,
			Message:     ".specify/memory/constitution.md still contains the legacy Cross-Repo Documentation rule (unbound-force/website); delete the bullet if unintended",
			InstallHint: "Delete the bullet by hand or keep it on purpose; the constitution is user-owned and `uf init` never edits it",
		}
	}
	return CheckResult{Name: staleWebsiteRuleName, Severity: Pass, Message: "rule absent"}
}

// checkDirWithCount checks a directory exists and counts files
// with the given extension.
func checkDirWithCount(dir, name, label, ext string) CheckResult {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return CheckResult{
			Name:        name,
			Severity:    Fail,
			Message:     "not found",
			InstallHint: "Run: uf init",
		}
	}

	count := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ext) {
			count++
		}
	}

	if count == 0 {
		return CheckResult{
			Name:        name,
			Severity:    Warn,
			Message:     "directory exists but no " + label,
			InstallHint: "Run: uf init",
		}
	}

	return CheckResult{
		Name:     name,
		Severity: Pass,
		Message:  fmt.Sprintf("%d %s", count, label),
	}
}

// checkMCPConfig parses opencode.json and checks MCP server
// binaries per FR-011.
func checkMCPConfig(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "MCP Server Config",
		Results: []CheckResult{},
	}

	ocPath := filepath.Join(opts.TargetDir, "opencode.json")
	data, err := opts.ReadFile(ocPath)
	if err != nil {
		group.Results = append(group.Results, CheckResult{
			Name:     "opencode.json",
			Severity: Warn,
			Message:  "not found",
		})
		return group
	}

	var ocMap map[string]json.RawMessage
	if jsonErr := json.Unmarshal(data, &ocMap); jsonErr != nil {
		group.Results = append(group.Results, CheckResult{
			Name:        "opencode.json",
			Severity:    Warn,
			Message:     "could not be parsed",
			InstallHint: "Fix JSON syntax in opencode.json",
		})
		return group
	}

	group.Results = append(group.Results, CheckResult{
		Name:     "opencode.json",
		Severity: Pass,
		Message:  "valid",
	})

	// Check MCP servers — prefer canonical "mcp" key, fall back to
	// legacy "mcpServers" key (FR-012).
	mcpRaw, ok := ocMap["mcp"]
	if !ok {
		mcpRaw, ok = ocMap["mcpServers"]
		if !ok {
			return group
		}
	}

	var servers map[string]json.RawMessage
	if sErr := json.Unmarshal(mcpRaw, &servers); sErr != nil {
		return group
	}

	for name, serverRaw := range servers {
		// Extract the binary name from the command field.
		// Handles both string-style ("command": "dewey") and
		// array-style ("command": ["dewey", "serve", "--vault", "."]).
		binary := extractMCPBinary(serverRaw)
		if binary == "" {
			continue
		}

		// Check if the command binary exists.
		if _, lookErr := opts.LookPath(binary); lookErr != nil {
			group.Results = append(group.Results, CheckResult{
				Name:        name,
				Severity:    Warn,
				Message:     fmt.Sprintf("%s binary not found", binary),
				InstallHint: installURL(binary),
			})
		} else {
			group.Results = append(group.Results, CheckResult{
				Name:     name,
				Severity: Pass,
				Message:  binary + " binary found",
			})
		}
	}

	return group
}

// extractMCPBinary extracts the binary name from an MCP server
// definition's command field. Handles both string-style
// ("command": "dewey") and array-style ("command": ["dewey",
// "serve", "--vault", "."]) formats (FR-014). For array-style,
// the first element is the binary name.
func extractMCPBinary(serverRaw json.RawMessage) string {
	// Try parsing with string command first (legacy format).
	var stringDef struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(serverRaw, &stringDef); err == nil && stringDef.Command != "" {
		return stringDef.Command
	}

	// Try parsing with array command (canonical format).
	var arrayDef struct {
		Command []string `json:"command"`
	}
	if err := json.Unmarshal(serverRaw, &arrayDef); err == nil && len(arrayDef.Command) > 0 {
		return arrayDef.Command[0]
	}

	return ""
}

// checkAgentSkillIntegrity validates YAML frontmatter in agent
// and skill files per FR-013/FR-014.
func checkAgentSkillIntegrity(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "Agent/Skill Integrity",
		Results: []CheckResult{},
	}

	// Validate agents (FR-013).
	agentDir := filepath.Join(opts.TargetDir, ".opencode", "agents")
	agentResult := validateAgents(agentDir, opts)
	group.Results = append(group.Results, agentResult)

	// Validate skills (FR-014) — check both skill/ and skills/ dirs.
	for _, skillBase := range []string{"skill", "skills"} {
		skillDir := filepath.Join(opts.TargetDir, ".opencode", skillBase)
		if info, err := os.Stat(skillDir); err == nil && info.IsDir() {
			skillResults := validateSkills(skillDir, opts)
			group.Results = append(group.Results, skillResults...)
		}
	}

	return group
}

// validateAgents walks .opencode/agents/*.md and validates YAML
// frontmatter per FR-013.
func validateAgents(agentDir string, opts *Options) CheckResult {
	entries, err := os.ReadDir(agentDir)
	if err != nil {
		return CheckResult{
			Name:        "agents",
			Severity:    Warn,
			Message:     "agents directory not found",
			InstallHint: "Run: uf init",
		}
	}

	total := 0
	invalid := 0
	var issues []string

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		total++

		data, readErr := opts.ReadFile(filepath.Join(agentDir, e.Name()))
		if readErr != nil {
			invalid++
			issues = append(issues, e.Name()+": could not read")
			continue
		}

		fm, parseErr := parseFrontmatter(data)
		if parseErr != nil {
			invalid++
			issues = append(issues, e.Name()+": invalid frontmatter")
			continue
		}

		desc, _ := fm["description"].(string)
		if desc == "" {
			invalid++
			issues = append(issues, e.Name()+": missing description")
		}
	}

	if total == 0 {
		return CheckResult{
			Name:        "agents",
			Severity:    Warn,
			Message:     "no agent files found",
			InstallHint: "Run: uf init",
		}
	}

	if invalid > 0 {
		return CheckResult{
			Name:        fmt.Sprintf("%d agents validated", total),
			Severity:    Warn,
			Message:     fmt.Sprintf("%d with issues: %s", invalid, strings.Join(issues, "; ")),
			InstallHint: "Fix frontmatter in agent files",
		}
	}

	return CheckResult{
		Name:     fmt.Sprintf("%d agents validated", total),
		Severity: Pass,
		Message:  "all frontmatter valid",
	}
}

// skillNameRegex validates skill names per FR-014.
var skillNameRegex = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// validateSkills walks skill directories and validates SKILL.md
// frontmatter per FR-014.
func validateSkills(skillDir string, opts *Options) []CheckResult {
	var results []CheckResult

	entries, err := os.ReadDir(skillDir)
	if err != nil {
		return results
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		skillFile := filepath.Join(skillDir, e.Name(), "SKILL.md")
		data, readErr := opts.ReadFile(skillFile)
		if readErr != nil {
			results = append(results, CheckResult{
				Name:        e.Name(),
				Severity:    Warn,
				Message:     "SKILL.md not found",
				InstallHint: "Create SKILL.md with name and description frontmatter",
			})
			continue
		}

		fm, parseErr := parseFrontmatter(data)
		if parseErr != nil {
			results = append(results, CheckResult{
				Name:        e.Name(),
				Severity:    Warn,
				Message:     "invalid frontmatter in SKILL.md",
				InstallHint: "Fix YAML frontmatter in SKILL.md",
			})
			continue
		}

		name, _ := fm["name"].(string)
		desc, _ := fm["description"].(string)

		var issues []string
		if name == "" {
			issues = append(issues, "missing name")
		} else {
			if !skillNameRegex.MatchString(name) {
				issues = append(issues, fmt.Sprintf("name %q does not match ^[a-z0-9]+(-[a-z0-9]+)*$", name))
			}
			if name != e.Name() {
				issues = append(issues, fmt.Sprintf("name %q does not match directory %q", name, e.Name()))
			}
		}
		if desc == "" {
			issues = append(issues, "missing description")
		}

		if len(issues) > 0 {
			results = append(results, CheckResult{
				Name:        e.Name(),
				Severity:    Warn,
				Message:     strings.Join(issues, "; "),
				InstallHint: "Fix frontmatter in SKILL.md",
			})
		} else {
			results = append(results, CheckResult{
				Name:     "1 skill validated",
				Severity: Pass,
				Message:  name,
			})
		}
	}

	return results
}

// defaultEmbedCheck returns a function that tests embedding
// generation by sending a POST to Ollama's /api/embed endpoint.
// Uses OLLAMA_HOST env var (default http://localhost:11434) and
// a 5-second timeout. Returns nil on success or a descriptive
// error on failure per contracts/doctor-checks.md.
func defaultEmbedCheck(getenv func(string) string) func(model string) error {
	return func(model string) error {
		host := getenv("OLLAMA_HOST")
		if host == "" {
			host = "http://localhost:11434"
		}

		url := host + "/api/embed"
		body := fmt.Sprintf(`{"model": %q, "input": "test"}`, model)

		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Post(url, "application/json", strings.NewReader(body))
		if err != nil {
			return fmt.Errorf("embed request failed: %w", err)
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusOK {
			// Read body for error details.
			var errResp struct {
				Error string `json:"error"`
			}
			if decErr := json.NewDecoder(resp.Body).Decode(&errResp); decErr == nil && errResp.Error != "" {
				return fmt.Errorf("%s", errResp.Error)
			}
			return fmt.Errorf("embed request returned status %d", resp.StatusCode)
		}

		// Parse response to verify embeddings were generated.
		var result struct {
			Embeddings [][]float64 `json:"embeddings"`
		}
		if decErr := json.NewDecoder(resp.Body).Decode(&result); decErr != nil {
			return fmt.Errorf("could not parse embed response: %w", decErr)
		}
		if len(result.Embeddings) == 0 {
			return fmt.Errorf("empty embeddings returned")
		}

		return nil
	}
}

// checkEmbeddingCapability tests whether the embedding model can
// generate embeddings end-to-end by calling opts.EmbedCheck.
// Returns Pass on success, Warn with categorized hints on failure
// per contracts/doctor-checks.md behavior matrix.
func checkEmbeddingCapability(opts *Options) CheckResult {
	model := embeddingModel(opts)
	err := opts.EmbedCheck(model)
	if err == nil {
		return CheckResult{
			Name:     "embedding capability",
			Severity: Pass,
			Message:  model + " generating embeddings",
		}
	}

	errMsg := err.Error()

	// Categorize error for actionable hints.
	if strings.Contains(errMsg, "connection refused") {
		return CheckResult{
			Name:        "embedding capability",
			Severity:    Warn,
			Message:     "cannot generate embeddings (Ollama not running)",
			InstallHint: "Start Ollama: ollama serve",
		}
	}
	if strings.Contains(errMsg, "not found") {
		return CheckResult{
			Name:        "embedding capability",
			Severity:    Warn,
			Message:     "cannot generate embeddings (model not loaded)",
			InstallHint: "ollama pull " + model,
		}
	}

	// Other errors (timeout, parse failure, etc.) — combined hint.
	return CheckResult{
		Name:        "embedding capability",
		Severity:    Warn,
		Message:     "cannot generate embeddings",
		InstallHint: "Start Ollama: ollama serve, then: ollama pull " + model,
	}
}

// checkDewey checks the Dewey knowledge layer components:
// binary, embedding model, and workspace directory.
// Design decision: Dewey checks are a separate group (not part of
// Core Tools) because Dewey has multiple interdependent components
// that should be reported together. When the dewey binary is absent,
// remaining checks are skipped per the contract.
func checkDewey(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "Dewey Knowledge Layer",
		Results: []CheckResult{},
	}

	// Check 1: dewey binary.
	deweyPath, err := opts.LookPath("dewey")
	if err != nil {
		group.Results = append(group.Results, CheckResult{
			Name:        "dewey binary",
			Severity:    Pass,
			Message:     "not found",
			InstallHint: "brew install unbound-force/tap/dewey",
		})
		// Skip remaining checks when dewey is not installed.
		group.Results = append(group.Results, CheckResult{
			Name:     "embedding model",
			Severity: Pass,
			Message:  "skipped: dewey not installed",
		})
		group.Results = append(group.Results, CheckResult{
			Name:     "embedding capability",
			Severity: Pass,
			Message:  "skipped: dewey not installed",
		})
		group.Results = append(group.Results, CheckResult{
			Name:     "workspace",
			Severity: Pass,
			Message:  "skipped: dewey not installed",
		})
		return group
	}

	group.Results = append(group.Results, CheckResult{
		Name:     "dewey binary",
		Severity: Pass,
		Message:  "found",
		Detail:   deweyPath,
	})

	// Check 2: embedding model via Ollama.
	model := embeddingModel(opts)
	ollamaOutput, ollamaErr := opts.ExecCmd("ollama", "list")
	if ollamaErr != nil {
		group.Results = append(group.Results, CheckResult{
			Name:        "embedding model",
			Severity:    Warn,
			Message:     "could not check (ollama not available)",
			InstallHint: "ollama pull " + model,
		})
	} else if strings.Contains(string(ollamaOutput), "granite-embedding") {
		// Annotate with Ollama demotion per US3 — Dewey manages
		// the Ollama lifecycle, so direct Ollama status is
		// informational rather than actionable.
		group.Results = append(group.Results, CheckResult{
			Name:     "embedding model",
			Severity: Pass,
			Message:  model + " installed (Dewey manages Ollama lifecycle)",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:        "embedding model",
			Severity:    Warn,
			Message:     "not pulled (graph-only mode available)",
			InstallHint: "ollama pull " + model,
		})
	}

	// Check 3: embedding capability — end-to-end verification.
	group.Results = append(group.Results, checkEmbeddingCapability(opts))

	// Check 4: .uf/dewey/ workspace directory.
	deweyDir := filepath.Join(opts.TargetDir, ".uf", "dewey")
	if info, statErr := os.Stat(deweyDir); statErr == nil && info.IsDir() {
		group.Results = append(group.Results, CheckResult{
			Name:     "workspace",
			Severity: Pass,
			Message:  "initialized",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:        "workspace",
			Severity:    Warn,
			Message:     "not initialized",
			InstallHint: "dewey init",
		})
	}

	return group
}

// isDevPodDetected returns true when DevPod is relevant to the
// project: either `devpod` is in PATH or the sandbox backend is
// configured as "devpod" in .uf/config.yaml. Used to gate the
// DevPod doctor check group per design D8.
func isDevPodDetected(opts *Options) bool {
	if _, err := opts.LookPath("devpod"); err == nil {
		return true
	}
	// Check config backend.
	configPath := filepath.Join(opts.TargetDir, ".uf", "config.yaml")
	data, err := opts.ReadFile(configPath)
	if err != nil {
		return false
	}
	// Simple string check — avoids YAML parsing dependency
	// for a single field. Matches "backend: devpod" or
	// "backend: \"devpod\"" in the sandbox section.
	return strings.Contains(string(data), "backend: devpod") ||
		strings.Contains(string(data), "backend: \"devpod\"")
}

// parseDevPodVersion extracts the version from `devpod version`
// output. Expected format: "v0.X.Y" or "0.X.Y". Strips leading
// "v" prefix and handles pre-release suffixes (e.g., "0.6.15-beta")
// by truncating at the first hyphen. Follows the doctor
// versionParse pattern per design D7a.
func parseDevPodVersion(output string) (string, error) {
	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		return "", fmt.Errorf("could not parse devpod version: empty output")
	}
	// Strip leading "v" prefix.
	trimmed = strings.TrimPrefix(trimmed, "v")
	// Truncate at first hyphen to handle pre-release suffixes.
	if idx := strings.IndexByte(trimmed, '-'); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	// Verify it looks like a version number.
	if len(trimmed) == 0 || trimmed[0] < '0' || trimmed[0] > '9' {
		return "", fmt.Errorf("could not parse devpod version from: %s", output)
	}
	return trimmed, nil
}

// checkDevPodVersionMin verifies DevPod version >= minimum using
// major.minor comparison. Uses the same parseVersionParts helper
// as other version checks.
func checkDevPodVersionMin(version, min string) bool {
	vMajor, vMinor := parseVersionParts(version)
	mMajor, mMinor := parseVersionParts(min)
	if vMajor != mMajor {
		return vMajor > mMajor
	}
	return vMinor >= mMinor
}

// hasDevPodProvider checks whether a provider named "podman" is
// registered in DevPod by parsing `devpod provider list` output.
// Uses exact first-column name matching per design D5 to avoid
// false positives from providers like "podman-custom".
func hasDevPodProvider(opts *Options, providerName string) (found bool, listFailed bool) {
	output, err := opts.ExecCmd("devpod", "provider", "list")
	if err != nil {
		return false, true
	}
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == providerName {
			return true, false
		}
	}
	return false, false
}

// checkDevPod checks DevPod-related components: binary presence,
// version, provider registration, and devcontainer configuration.
// The group is only included when DevPod is detected
// (isDevPodDetected), keeping output clean for Podman-only users
// per design D8.
func checkDevPod(opts *Options) *CheckGroup {
	if !isDevPodDetected(opts) {
		return nil
	}

	group := &CheckGroup{
		Name:    "DevPod",
		Results: []CheckResult{},
	}

	// Check 1: devpod binary presence.
	if _, err := opts.LookPath("devpod"); err != nil {
		group.Results = append(group.Results, CheckResult{
			Name:        "devpod",
			Severity:    Warn,
			Message:     "not found",
			InstallHint: "Install DevPod: https://devpod.sh/docs/getting-started/install",
		})
		return group
	}

	group.Results = append(group.Results, CheckResult{
		Name:     "devpod",
		Severity: Pass,
		Message:  "installed",
	})

	// Check 2: devpod version >= 0.5.0.
	versionOutput, versionErr := opts.ExecCmd("devpod", "version")
	if versionErr == nil {
		version, parseErr := parseDevPodVersion(string(versionOutput))
		if parseErr == nil {
			if checkDevPodVersionMin(version, "0.5") {
				group.Results = append(group.Results, CheckResult{
					Name:     "devpod version",
					Severity: Pass,
					Message:  version,
				})
			} else {
				group.Results = append(group.Results, CheckResult{
					Name:        "devpod version",
					Severity:    Warn,
					Message:     version + " (requires >= 0.5.0)",
					InstallHint: "brew upgrade devpod",
				})
			}
		} else {
			group.Results = append(group.Results, CheckResult{
				Name:     "devpod version",
				Severity: Warn,
				Message:  "version could not be parsed",
			})
		}
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:     "devpod version",
			Severity: Warn,
			Message:  "version could not be verified",
		})
	}

	// Check 3: podman provider registration.
	found, listFailed := hasDevPodProvider(opts, "podman")
	if listFailed {
		group.Results = append(group.Results, CheckResult{
			Name:     "podman provider",
			Severity: Warn,
			Message:  "could not check providers (devpod provider list failed)",
		})
	} else if found {
		group.Results = append(group.Results, CheckResult{
			Name:     "podman provider",
			Severity: Pass,
			Message:  "registered",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:        "podman provider",
			Severity:    Warn,
			Message:     "not registered",
			InstallHint: "devpod provider add docker --name podman -o DOCKER_PATH=podman",
		})
	}

	// Check 4: .devcontainer/devcontainer.json existence.
	dcPath := filepath.Join(opts.TargetDir,
		".devcontainer", "devcontainer.json")
	if _, err := os.Stat(dcPath); err == nil {
		group.Results = append(group.Results, CheckResult{
			Name:     "devcontainer config",
			Severity: Pass,
			Message:  ".devcontainer/devcontainer.json found",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:        "devcontainer config",
			Severity:    Warn,
			Message:     ".devcontainer/devcontainer.json not found",
			InstallHint: "Run: uf sandbox init",
		})
	}

	return group
}

// sandboxVersionName is the CheckResult name of the sandbox-version
// check, shared with the tests that verify it.
const sandboxVersionName = "sandbox version"

// checkSandboxVersion reports the host opencode major version and
// the sandbox image tag it maps to (SBX-FR-050, design.md D6).
//
// It delegates the parse and the major-to-tag mapping to the
// sandbox package's exported helpers (ParseOpencodeMajor,
// ImageForHostMajor) so the reported mapping is exactly the one
// `uf sandbox` resolves at start time — a local copy could drift
// apart and doctor would misreport the image the sandbox selects.
//
// The check reports Pass when the host major is read and maps to
// a tag, and Warn — never Fail — when opencode is absent, when
// the version output is unparseable, or when the reported major
// has no mapped tag: a sandbox that cannot report its image
// mapping is degraded, not broken, and Run returns an error
// (exit code 1) only when a check reports Fail, so a Warn here
// never changes the exit code by itself. Presence is resolved
// first through the LookPath seam (mirroring checkOneTool) so
// the absent case reports "not found" rather than inferring
// absence from an exec error; the version read then runs through
// the ExecCmd seam like every other doctor version command, with
// the probe command sourced from runtimeversion.ProbeCommand —
// the single version decision point (SC-FR-025, design D1) — so
// doctor never constructs a second detector.
//
// Provenance: openspec/changes/sandbox-opencode-major-matching/
// (design D6, SBX-FR-050).
func checkSandboxVersion(opts *Options) CheckResult {
	path, err := opts.LookPath("opencode")
	if err != nil {
		return CheckResult{
			Name:        sandboxVersionName,
			Severity:    Warn,
			Message:     "opencode not found — cannot detect the host opencode major",
			InstallHint: "Install opencode so `uf sandbox` can auto-select a matching image tag",
			InstallURL:  installURL("opencode"),
		}
	}

	probeBinary, probeArgs := runtimeversion.ProbeCommand()
	out, err := opts.ExecCmd(probeBinary, probeArgs...)
	if err != nil {
		return CheckResult{
			Name:     sandboxVersionName,
			Severity: Warn,
			Message:  "opencode version could not be verified",
			Detail:   path,
		}
	}

	major, parseErr := sandbox.ParseOpencodeMajor(string(out))
	if parseErr != nil {
		return CheckResult{
			Name:     sandboxVersionName,
			Severity: Warn,
			Message:  "opencode version output could not be parsed — cannot map to a sandbox image tag",
			Detail:   parseErr.Error(),
		}
	}

	image, mapped := sandbox.ImageForHostMajor(major)
	if !mapped {
		return CheckResult{
			Name:        sandboxVersionName,
			Severity:    Warn,
			Message:     fmt.Sprintf("host opencode v%d has no mapped sandbox image (available: :v1 for major 1, :v2 for major 2)", major),
			InstallHint: "Install opencode major 1 or 2, or pass --image to `uf sandbox` explicitly",
		}
	}

	// The mapped constants always carry a tag; the fallback keeps
	// the message honest if that ever changes.
	tag := image
	if idx := strings.LastIndexByte(image, ':'); idx >= 0 {
		tag = image[idx:]
	}
	return CheckResult{
		Name:     sandboxVersionName,
		Severity: Pass,
		Message:  fmt.Sprintf("host opencode v%d → sandbox image %s (%s)", major, tag, image),
		Detail:   path,
	}
}

// sandboxGroupName is the CheckGroup name that carries the
// sandbox-version result in doctor output. It doubles as the
// config `doctor.skip` key for skipping the whole group
// (filterSkippedChecks matches it case-insensitively), alongside
// the result-level `sandbox version` name.
const sandboxGroupName = "Sandbox"

// checkSandboxGroup wraps checkSandboxVersion in the "Sandbox"
// group so Run includes it unconditionally (SBX-FR-050, design.md
// D6). The group is unconditional rather than an
// appendConditionalGroups entry because the check reports exactly
// when it is most informative: with opencode absent the check
// still runs and tells the user why `uf sandbox` cannot
// auto-select an image (spec scenario "Doctor handles missing
// opencode"). Since the check never reports Fail, a degraded host
// adds a Warn without failing doctor's exit code by itself.
func checkSandboxGroup(opts *Options) CheckGroup {
	return CheckGroup{
		Name:    sandboxGroupName,
		Results: []CheckResult{checkSandboxVersion(opts)},
	}
}

// parseFrontmatter extracts YAML frontmatter from a Markdown file.
// Per research.md R6: split on --- delimiters, unmarshal with yaml.v3.
func parseFrontmatter(data []byte) (map[string]interface{}, error) {
	content := string(data)

	if !strings.HasPrefix(content, "---") {
		return nil, fmt.Errorf("no frontmatter delimiter found")
	}

	// Find the closing --- delimiter.
	rest := content[3:]
	// Skip the newline after opening ---
	if len(rest) > 0 && rest[0] == '\n' {
		rest = rest[1:]
	} else if len(rest) > 1 && rest[0] == '\r' && rest[1] == '\n' {
		rest = rest[2:]
	}

	endIdx := strings.Index(rest, "\n---")
	if endIdx == -1 {
		return nil, fmt.Errorf("no closing frontmatter delimiter found")
	}

	yamlContent := rest[:endIdx]

	var fm map[string]interface{}
	if err := yaml.Unmarshal([]byte(yamlContent), &fm); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}

	return fm, nil
}

// agentContextSection describes a required section in AGENTS.md
// with its display name and detection patterns.
type agentContextSection struct {
	name     string
	patterns []*regexp.Regexp
}

// agentContextTier1Sections are the essential sections every
// AGENTS.md must have.
var agentContextTier1Sections = []agentContextSection{
	{
		name: "Project Overview",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^##\s+.*overview`),
			regexp.MustCompile(`(?i)^##\s+about`),
		},
	},
	{
		name: "Build Commands",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^##\s+.*build`),
			regexp.MustCompile(`(?i)^##\s+development`),
		},
	},
	{
		name: "Project Structure",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^##\s+.*structure`),
			regexp.MustCompile(`(?i)^##\s+.*layout`),
			regexp.MustCompile(`(?i)^##\s+.*directory`),
		},
	},
	{
		name: "Code Conventions",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^##\s+.*convention`),
			regexp.MustCompile(`(?i)^##\s+.*coding\s+standard`),
			regexp.MustCompile(`(?i)^##\s+.*style\s+guide`),
			regexp.MustCompile(`(?i)^##\s+.*coding\s+convention`),
		},
	},
	{
		name: "Technology Stack",
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^##\s+.*technolog`),
			regexp.MustCompile(`(?i)^##\s+.*tech\s+stack`),
			regexp.MustCompile(`(?i)^##\s+.*active\s+technologies`),
		},
	},
}

// agentContextLineCountThreshold is the line count above which
// a warning is emitted suggesting the file be condensed.
const agentContextLineCountThreshold = 300

// Package-level compiled regexes used by agent context checks.
// These avoid recompilation on every function call.
var (
	// nextSectionPattern matches any level-2 Markdown heading.
	nextSectionPattern = regexp.MustCompile(`^##\s+`)
	// specFrameworkPattern matches spec framework references.
	specFrameworkPattern = regexp.MustCompile(
		`(?i)(speckit|openspec|spec\s*(ification)?\s*framework)`)
	// branchProtectionPattern matches instructions prohibiting
	// direct commits to main. Covers patterns like
	// "MUST NOT commit directly to main",
	// "never commit to main", "prohibited...main".
	branchProtectionPattern = regexp.MustCompile(
		`(?i)(must\s+not|never|prohibited).*commit.*main|` +
			`(?i)commit.*main.*(must\s+not|never|prohibited)`)
)

// detectAGENTSmdSections scans AGENTS.md content and returns
// which sections are present. Keys are section display names.
func detectAGENTSmdSections(content []byte) map[string]bool {
	found := make(map[string]bool)
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		for _, sec := range agentContextTier1Sections {
			if found[sec.name] {
				continue
			}
			for _, p := range sec.patterns {
				if p.MatchString(line) {
					found[sec.name] = true
					break
				}
			}
		}
	}
	return found
}

// hasBuildCodeBlocks checks whether the Build section of
// AGENTS.md contains at least one fenced code block. It
// reuses the build section patterns from
// agentContextTier1Sections to avoid duplicating regexes.
func hasBuildCodeBlocks(content []byte) bool {
	lines := strings.Split(string(content), "\n")
	inBuild := false
	// Reuse the "Build Commands" detection patterns from
	// agentContextTier1Sections[1] (index 1 = Build Commands).
	buildPatterns := agentContextTier1Sections[1].patterns

	for _, line := range lines {
		if !inBuild {
			for _, p := range buildPatterns {
				if p.MatchString(line) {
					inBuild = true
					break
				}
			}
			continue
		}
		if nextSectionPattern.MatchString(line) {
			break
		}
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			return true
		}
	}
	return false
}

// hasSpecNumberedDirs checks whether a specs/ directory contains
// any numbered subdirectories matching the NNN-* pattern.
func hasSpecNumberedDirs(specsDir string) bool {
	entries, err := os.ReadDir(specsDir)
	if err != nil {
		return false
	}
	specDirPattern := regexp.MustCompile(`^\d{3}-`)
	for _, e := range entries {
		if e.IsDir() && specDirPattern.MatchString(e.Name()) {
			return true
		}
	}
	return false
}

// checkAgentContext validates AGENTS.md content quality with a
// context-sensitive section taxonomy. Checks file existence,
// Tier 1 section headers, build code blocks, line count,
// constitution reference, spec framework description, and
// branch protection instructions.
func checkAgentContext(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "Agent Context",
		Results: []CheckResult{},
	}

	// Check #1: AGENTS.md existence.
	agentsMdPath := filepath.Join(opts.TargetDir, "AGENTS.md")
	content, readErr := opts.ReadFile(agentsMdPath)
	if readErr != nil {
		group.Results = append(group.Results, CheckResult{
			Name:        "AGENTS.md",
			Severity:    Fail,
			Message:     "not found",
			InstallHint: "Create an AGENTS.md file in your project root describing the project for AI agents",
		})
		return group
	}

	lineCount := strings.Count(string(content), "\n") + 1
	group.Results = append(group.Results, CheckResult{
		Name:     "AGENTS.md",
		Severity: Pass,
		Message:  fmt.Sprintf("present (%d lines)", lineCount),
	})

	// Checks #2-6: Tier 1 section presence.
	sections := detectAGENTSmdSections(content)
	for _, sec := range agentContextTier1Sections {
		if sections[sec.name] {
			group.Results = append(group.Results, CheckResult{
				Name:     "Tier 1: " + sec.name,
				Severity: Pass,
				Message:  "found",
			})
		} else {
			group.Results = append(group.Results, CheckResult{
				Name:        "Tier 1: " + sec.name,
				Severity:    Fail,
				Message:     "not found",
				InstallHint: fmt.Sprintf("Add a '%s' section to AGENTS.md", sec.name),
			})
		}
	}

	// Check #7: Build section has code blocks.
	if sections["Build Commands"] {
		if hasBuildCodeBlocks(content) {
			group.Results = append(group.Results, CheckResult{
				Name:     "Build code blocks",
				Severity: Pass,
				Message:  "found",
			})
		} else {
			group.Results = append(group.Results, CheckResult{
				Name:        "Build code blocks",
				Severity:    Warn,
				Message:     "no code blocks in Build section",
				InstallHint: "Add fenced code blocks with build/test commands",
			})
		}
	}

	// Check #8: Line count.
	if lineCount > agentContextLineCountThreshold {
		group.Results = append(group.Results, CheckResult{
			Name:        "Line count",
			Severity:    Warn,
			Message:     fmt.Sprintf("%d lines (threshold: %d)", lineCount, agentContextLineCountThreshold),
			InstallHint: "Condense AGENTS.md — current line count exceeds threshold",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:     "Line count",
			Severity: Pass,
			Message:  fmt.Sprintf("%d lines", lineCount),
		})
	}

	// Check #9: Constitution reference (context-sensitive).
	constitutionPath := filepath.Join(opts.TargetDir,
		".specify", "memory", "constitution.md")
	if _, err := os.Stat(constitutionPath); err == nil {
		contentStr := strings.ToLower(string(content))
		if strings.Contains(contentStr, "constitution") {
			group.Results = append(group.Results, CheckResult{
				Name:     "Constitution reference",
				Severity: Pass,
				Message:  "found (.specify/ detected)",
			})
		} else {
			group.Results = append(group.Results, CheckResult{
				Name:        "Constitution reference",
				Severity:    Warn,
				Message:     "not referenced (.specify/ detected)",
				InstallHint: "Add a constitution reference to AGENTS.md (e.g., Instructions from: .specify/memory/constitution.md)",
			})
		}
	}

	// Check #10: Spec framework description (context-sensitive).
	specsDir := filepath.Join(opts.TargetDir, "specs")
	openspecConfig := filepath.Join(opts.TargetDir, "openspec", "config.yaml")
	hasSpeckit := hasSpecNumberedDirs(specsDir)
	_, openspecErr := os.Stat(openspecConfig)
	hasOpenspec := openspecErr == nil

	if hasSpeckit || hasOpenspec {
		if specFrameworkPattern.Match(content) {
			group.Results = append(group.Results, CheckResult{
				Name:     "Spec framework described",
				Severity: Pass,
				Message:  "found",
			})
		} else {
			group.Results = append(group.Results, CheckResult{
				Name:        "Spec framework described",
				Severity:    Warn,
				Message:     "not described (specs/ or openspec/ detected)",
				InstallHint: "Add a Specification Workflow section to AGENTS.md describing your spec framework",
			})
		}
	}

	// Check #11: Branch protection instructions.
	if branchProtectionPattern.Match(content) {
		group.Results = append(group.Results, CheckResult{
			Name:     "Branch protection",
			Severity: Pass,
			Message:  "direct-to-main prohibition found",
		})
	} else {
		group.Results = append(group.Results, CheckResult{
			Name:        "Branch protection",
			Severity:    Warn,
			Message:     "no explicit prohibition of direct commits to main",
			InstallHint: "Add a Branch Protection section to AGENTS.md",
		})
	}

	return group
}

// pythonMarkerFiles lists the files that indicate a Python project.
// Duplicated from scaffold.detectLang() to avoid a cross-package
// import (per design D6 in the python-convention-pack spec).
var pythonMarkerFiles = []string{
	"pyproject.toml",
	"setup.py",
	"setup.cfg",
	"requirements.txt",
	"tox.ini",
	"Pipfile",
}

// isPythonProject returns true if any Python project marker file
// exists in the target directory.
func isPythonProject(targetDir string) bool {
	for _, f := range pythonMarkerFiles {
		if _, err := os.Stat(filepath.Join(targetDir, f)); err == nil {
			return true
		}
	}
	return false
}

// pythonToolCheck defines a Python tool category check. Categories
// with multiple alternatives (e.g., formatter: black or ruff) pass
// if any alternative is found.
type pythonToolCheck struct {
	name        string   // Display name for the check result
	binaries    []string // Binaries to look for (pass if any found)
	required    bool     // Fail severity if none found
	recommended bool     // Warn severity if none found
	installHint string   // Hint when none found
}

// pythonToolChecks defines the 9 Python tool category checks per
// design D5. Tool-agnostic categories list alternatives per D3.
var pythonToolChecks = []pythonToolCheck{
	{
		name:        "python3",
		binaries:    []string{"python3"},
		required:    true,
		installHint: "Install Python 3: https://www.python.org/downloads/",
	},
	{
		name:        "pip/uv",
		binaries:    []string{"pip", "uv"},
		recommended: true,
		installHint: "Install pip or uv: https://docs.astral.sh/uv/",
	},
	{
		name:        "pytest",
		binaries:    []string{"pytest"},
		required:    true,
		installHint: "pip install pytest",
	},
	{
		name:        "formatter",
		binaries:    []string{"black", "ruff"},
		recommended: true,
		installHint: "pip install black  (or: pip install ruff)",
	},
	{
		name:        "linter",
		binaries:    []string{"flake8", "ruff"},
		recommended: true,
		installHint: "pip install flake8  (or: pip install ruff)",
	},
	{
		name:        "import sorter",
		binaries:    []string{"isort", "ruff"},
		recommended: true,
		installHint: "pip install isort  (or: pip install ruff)",
	},
	{
		name:        "security scanner",
		binaries:    []string{"bandit", "ruff"},
		recommended: true,
		installHint: "pip install bandit  (or: pip install ruff)",
	},
	{
		name:        "mypy",
		binaries:    []string{"mypy"},
		installHint: "pip install mypy",
	},
	{
		name:        "tox",
		binaries:    []string{"tox"},
		installHint: "pip install tox",
	},
}

// checkPythonTools checks Python toolchain prerequisites.
// Returns a CheckGroup named "Python Tools" with results for
// each tool category. Tool-agnostic categories pass if any
// alternative binary is found.
func checkPythonTools(opts *Options) CheckGroup {
	group := CheckGroup{
		Name:    "Python Tools",
		Results: []CheckResult{},
	}

	for _, tc := range pythonToolChecks {
		result := checkAnyTool(tc, opts)
		group.Results = append(group.Results, result)
	}

	return group
}

// checkAnyTool checks whether any of the binaries in a
// pythonToolCheck are available. Returns Pass if the first
// found binary matches, with its name in the message. Returns
// Fail/Warn/Pass (informational) based on severity when none
// found. Respects ToolSeverities config overrides, consistent
// with checkOneTool.
func checkAnyTool(tc pythonToolCheck, opts *Options) CheckResult {
	// Apply ToolSeverities config override before checking.
	if opts.ToolSeverities != nil {
		if override, ok := opts.ToolSeverities[tc.name]; ok {
			switch override {
			case "required":
				tc.required = true
				tc.recommended = false
			case "recommended":
				tc.required = false
				tc.recommended = true
			case "optional":
				tc.required = false
				tc.recommended = false
			}
		}
	}

	for _, bin := range tc.binaries {
		path, err := opts.LookPath(bin)
		if err == nil {
			return CheckResult{
				Name:     tc.name,
				Severity: Pass,
				Message:  bin + " installed",
				Detail:   path,
			}
		}
	}

	sev := Pass
	if tc.required {
		sev = Fail
	} else if tc.recommended {
		sev = Warn
	}

	return CheckResult{
		Name:        tc.name,
		Severity:    sev,
		Message:     "not found",
		InstallHint: tc.installHint,
	}
}

// reviewPluginRuntimeRemediation mirrors the scaffold activation
// remediation for an unsupported or missing Node.js/npm runtime. Doctor
// must present the same Node 22 / npm 11 guidance without network access.
const reviewPluginRuntimeRemediation = "install Node.js 22 and npm 11 (or run the install through npx -y npm@11.6.2), then rerun uf init"

// reviewPluginInstallRemediation is the doctor remediation for a missing or
// inconsistent plugin dependency install. It mirrors the scaffold install
// remediation, including the npm 11 escape hatch: node 22's bundled npm
// 10.9.9 crashes in Arborist resolving the lockless peer graph when a
// target keeps devDependencies, so the retry command names the pinned
// npm 11 runner that avoids the crash.
const reviewPluginInstallRemediation = "run npm install --ignore-scripts --omit=dev --no-package-lock in .opencode (through npm 11, e.g. npx -y npm@11.6.2, when npm 10 crashes resolving devDependencies), then rerun uf init"

// reviewPluginPackages lists the direct runtime npm packages declared by the
// scaffolded review plugin manifest (design D13): the v1 plugin SDK
// (@opencode-ai/plugin), the v2 plugin SDK (@opencode/plugin, pinned at 2.6.6
// by the dual-emission mirror per SC-FR-030 and design D5), and zod. The
// scaffold ships no devDependencies (activation installs with --omit=dev,
// and generated projects never run the plugin suite), so only runtime
// packages are expected under node_modules. Order is significant: it mirrors
// the embedded manifest's declaration order and is the deterministic
// iteration order for the manifest-install and dependency presence checks.
var reviewPluginPackages = []string{
	"@opencode-ai/plugin",
	"@opencode/plugin",
	"zod",
}

// reviewPluginTools maps each review plugin directory to the tool names its
// source MUST register. It mirrors the scaffold provider-free tool-definition
// probe so doctor can verify "plugin loads" without running OpenCode or
// touching the network.
var reviewPluginTools = []struct {
	pluginDir string
	tools     []string
}{
	{pluginDir: "invoke-agent", tools: []string{"invoke_agent"}},
	{pluginDir: "review-dispatch", tools: []string{
		"plan_review_dispatch",
		"finalize_review_dispatch",
		"acquire_sibling_evidence",
		"prepare_lesson_learning",
	}},
}

// reviewPluginConfigEntries are the opencode.json plugin-array entries the
// scaffold writes for the two review plugins. They mirror the scaffold's asset
// paths, expressed relative to the repo root with a "./" prefix.
var reviewPluginConfigEntries = []string{
	"./.opencode/plugins/invoke-agent/index.ts",
	"./.opencode/plugins/review-dispatch/index.ts",
}

// npmPackageManifest is the subset of package.json that the review plugin
// doctor checks care about: the declared dependency and devDependency
// name→version maps.
type npmPackageManifest struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// installedPackage is the subset of an installed package's package.json
// needed to compare its version with the declared pin.
type installedPackage struct {
	Version string `json:"version"`
}

// mergedDependencies returns the union of dependencies and devDependencies.
// Dependency entries take precedence on name collision (npm cannot actually
// declare a name in both maps, so precedence is moot in practice).
func mergedDependencies(m npmPackageManifest) map[string]string {
	merged := make(map[string]string, len(m.Dependencies)+len(m.DevDependencies))
	for name, version := range m.DevDependencies {
		merged[name] = version
	}
	for name, version := range m.Dependencies {
		merged[name] = version
	}
	return merged
}

// checkReviewPlugins verifies the scaffolded review plugin activation state
// per SC-FR-005 and design D12: declared pins against installed versions, dependency
// presence, exact Node/npm versions, registration state, and plugin tool
// registration. Returns nil when the plugin scaffold is absent so existing
// projects without the review plugins are unaffected.
func checkReviewPlugins(opts *Options) *CheckGroup {
	manifestPath := filepath.Join(opts.TargetDir, ".opencode", "package.json")
	if info, err := os.Stat(manifestPath); err != nil || info.IsDir() {
		return nil
	}

	group := &CheckGroup{
		Name:    "Review Plugins",
		Results: []CheckResult{},
	}
	group.Results = append(group.Results, checkManifestInstallConsistency(opts))
	group.Results = append(group.Results, checkTrackedPluginLock(opts))
	group.Results = append(group.Results, checkReviewPluginDependencies(opts))
	group.Results = append(group.Results, checkReviewPluginRuntime(opts, "node", true))
	group.Results = append(group.Results, checkReviewPluginRuntime(opts, "npm", false))
	group.Results = append(group.Results, checkPluginRegistration(opts))
	group.Results = append(group.Results, checkPluginToolRegistration(opts))
	return group
}

// checkManifestInstallConsistency compares the package.json pins with the
// versions installed under .opencode/node_modules/. No lock file is shipped
// (stop-shipping-plugin-lock), so the exact pins in package.json are the
// reproducibility contract. Returns Pass when every installed declared
// package matches its pin, Warn for a repairable missing or malformed
// manifest, and Fail for an undeclared package or an installed version
// that differs from its pin (broken activation state). Packages that are not
// installed are reported by checkReviewPluginDependencies. Only the shipped
// reviewPluginPackages are compared: uf init keeps runtime packages a user
// adds to the manifest (merge-plugin-runtime-deps), and those are not drift.
func checkManifestInstallConsistency(opts *Options) CheckResult {
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}

	manifestPath := filepath.Join(opts.TargetDir, ".opencode", "package.json")
	manifestData, err := readFile(manifestPath)
	if err != nil {
		return CheckResult{
			Name:        "manifest-install",
			Severity:    Warn,
			Message:     "package.json missing",
			InstallHint: reviewPluginInstallRemediation,
		}
	}
	var manifest npmPackageManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return CheckResult{
			Name:        "manifest-install",
			Severity:    Warn,
			Message:     "package.json malformed",
			InstallHint: reviewPluginInstallRemediation,
		}
	}
	declared := mergedDependencies(manifest)

	var mismatches []string
	for _, name := range reviewPluginPackages {
		want := declared[name]
		if want == "" {
			mismatches = append(mismatches, fmt.Sprintf("%s not declared in package.json", name))
			continue
		}
		installedPath := filepath.Join(opts.TargetDir, ".opencode", "node_modules", filepath.FromSlash(name), "package.json")
		installedData, err := readFile(installedPath)
		if errors.Is(err, fs.ErrNotExist) {
			// Absence is the dependencies check's concern.
			continue
		}
		if err != nil {
			mismatches = append(mismatches, fmt.Sprintf("%s: installed package.json unreadable", name))
			continue
		}
		var installed installedPackage
		if err := json.Unmarshal(installedData, &installed); err != nil || installed.Version == "" {
			mismatches = append(mismatches, fmt.Sprintf("%s: installed package.json unreadable", name))
			continue
		}
		if installed.Version != want {
			mismatches = append(mismatches, fmt.Sprintf("%s: package.json %s != installed %s", name, want, installed.Version))
		}
	}
	if len(mismatches) > 0 {
		return CheckResult{
			Name:        "manifest-install",
			Severity:    Fail,
			Message:     strings.Join(mismatches, "; "),
			InstallHint: reviewPluginInstallRemediation,
		}
	}
	return CheckResult{
		Name:     "manifest-install",
		Severity: Pass,
		Message:  "installed packages match package.json pins",
	}
}

// gitNotARepositoryRe matches git's C-locale outside-a-repository fatal
// message only at the start of an output line.
var gitNotARepositoryRe = regexp.MustCompile(`(?m)^fatal: not a git repository\b`)

// checkTrackedPluginLock warns when .opencode/package-lock.json is still
// git-tracked. The merged .gitignore line (stop-shipping-plugin-lock D3)
// does not untrack an already-committed lock, so hero repositories that
// adopted the lock keep committing rewrites after the migration. The check
// is advisory: Pass outside a git repository or when the lock is not
// tracked, Warn with the untrack command when it is, and Warn with the
// underlying error when git itself fails — a command failure must not
// masquerade as the outside-a-repository skip.
func checkTrackedPluginLock(opts *Options) CheckResult {
	if opts.ExecCmd == nil {
		return CheckResult{Name: "tracked lock", Severity: Pass, Message: "not checked"}
	}
	lockPath := filepath.Join(".opencode", "package-lock.json")
	// LC_ALL=C pins git's messages to the untranslated C locale (gettext
	// ignores LANGUAGE under it), so the not-a-repository signature below
	// is stable whatever the user's locale (plugin-lock-advisories D2).
	output, err := opts.ExecCmd("env", "LC_ALL=C", "git", "-C", opts.TargetDir, "ls-files", "--", lockPath)
	if err != nil {
		// git exits 128 with "fatal: not a git repository" when the
		// target sits outside any repository; ExecCmd returns combined
		// output, so the signature is visible here. The signature must
		// start a line, so a TargetDir path that embeds the phrase
		// inside another git error cannot masquerade as the skip.
		// Anything else is a real git failure and gets its own
		// message, with the command output appended so the cause is
		// observable.
		if gitNotARepositoryRe.Match(output) {
			return CheckResult{Name: "tracked lock", Severity: Pass, Message: "not a git repository"}
		}
		message := fmt.Sprintf("git ls-files failed: %v", err)
		if detail := strings.TrimSpace(string(output)); detail != "" {
			message += ": " + detail
		}
		return CheckResult{
			Name:     "tracked lock",
			Severity: Warn,
			Message:  message,
		}
	}
	if strings.TrimSpace(string(output)) == "" {
		return CheckResult{Name: "tracked lock", Severity: Pass, Message: "no tracked plugin lock"}
	}
	return CheckResult{
		Name:        "tracked lock",
		Severity:    Warn,
		Message:     "package-lock.json is gitignored but still tracked",
		InstallHint: "git rm --cached .opencode/package-lock.json, then commit",
	}
}

// checkOpencodeGitignoreVisibility detects the state issue #1465 leaves
// behind: an .opencode/.gitignore that exists but git ignores, so the
// scaffold's deployment never reaches a committed tree (SC-FR-019,
// design D5). The file is a scaffold deployment, so the check belongs to
// the Scaffolded Files group; severity follows the group's bars — an
// absent file fails with the init hint like .specify/ and dcp.jsonc,
// while an ignored file only warns: the repo keeps working until the
// next tree-dirtying event and a uf init re-run repairs it through the
// SC-FR-015 merge path's removal step. checkTrackedPluginLock is the
// mechanical model — the probe runs under LC_ALL=C so the
// not-a-repository signature stays locale-stable, the signature is
// matched first so no real git failure can masquerade as the
// outside-a-repository skip, outside a repository the check passes
// reporting the skip, a nil Options.ExecCmd passes "not checked", and
// any other git failure warns with the underlying error and command
// output.
func checkOpencodeGitignoreVisibility(opts *Options) CheckResult {
	if opts.ExecCmd == nil {
		return CheckResult{Name: ".opencode/.gitignore", Severity: Pass, Message: "not checked"}
	}

	// Absence is judged before the probe: check-ignore reports ignore
	// rules, not file existence, so a missing file would otherwise
	// surface as the healthy state. The stat-and-fail form mirrors the
	// group's .specify/ missing-artifact precedent.
	gitignorePath := filepath.Join(opts.TargetDir, ".opencode", ".gitignore")
	if _, err := os.Stat(gitignorePath); err != nil {
		return CheckResult{
			Name:        ".opencode/.gitignore",
			Severity:    Fail,
			Message:     "not found",
			InstallHint: "Run: uf init",
		}
	}

	// check-ignore exits 0 when an ignore rule matches the path and 1
	// when none does. LC_ALL=C pins git's messages to the untranslated
	// C locale so the signature below stays stable whatever the user's
	// locale (the checkTrackedPluginLock pattern).
	output, err := opts.ExecCmd("env", "LC_ALL=C", "git", "-C", opts.TargetDir,
		"check-ignore", "-q", "--", filepath.Join(".opencode", ".gitignore"))
	if err == nil {
		return CheckResult{
			Name:        ".opencode/.gitignore",
			Severity:    Warn,
			Message:     "exists but is ignored by git",
			InstallHint: "uf init",
		}
	}
	// The outside-a-repository signature is matched first so no real
	// git failure can masquerade as the skip (design D5). Exit 1 is
	// check-ignore's "no rule matches" answer — the healthy
	// visible-to-git state. The exit status is read off *exec.ExitError
	// (the gate and stealth pattern): os/exec exposes it through no
	// other channel across the ExecCmd seam.
	if gitNotARepositoryRe.Match(output) {
		return CheckResult{Name: ".opencode/.gitignore", Severity: Pass, Message: "not a git repository"}
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return CheckResult{Name: ".opencode/.gitignore", Severity: Pass, Message: "visible to git"}
	}
	message := fmt.Sprintf("git check-ignore failed: %v", err)
	if detail := strings.TrimSpace(string(output)); detail != "" {
		message += ": " + detail
	}
	return CheckResult{
		Name:     ".opencode/.gitignore",
		Severity: Warn,
		Message:  message,
	}
}

// checkReviewPluginDependencies verifies the declared runtime packages are
// present under .opencode/node_modules/. Returns Pass when all are present,
// Warn (repairable) when one or more are missing.
func checkReviewPluginDependencies(opts *Options) CheckResult {
	var missing []string
	for _, pkg := range reviewPluginPackages {
		pkgDir := filepath.Join(opts.TargetDir, ".opencode", "node_modules", filepath.FromSlash(pkg))
		if info, err := os.Stat(pkgDir); err != nil || !info.IsDir() {
			missing = append(missing, pkg)
		}
	}
	if len(missing) > 0 {
		return CheckResult{
			Name:        "dependencies",
			Severity:    Warn,
			Message:     fmt.Sprintf("missing node_modules: %s", strings.Join(missing, ", ")),
			InstallHint: reviewPluginInstallRemediation,
		}
	}
	return CheckResult{
		Name:     "dependencies",
		Severity: Pass,
		Message:  fmt.Sprintf("%d packages installed", len(reviewPluginPackages)),
	}
}

// checkReviewPluginRuntime resolves and parses the exact Node.js or npm
// version, then verifies it falls in the supported range (Node 20-24,
// npm 10-11) per design D12. Parsing delegates to the shared
// runtimeversion helper (SC-FR-025): doctor MUST NOT keep a second
// version detector. Reports the precise detected version. A
// supported npm 10 still warns when the target's manifest declares
// devDependencies: a lockless install resolves them even under --omit=dev,
// and the vitest 5 peer graph crashes npm 10.9.9's Arborist (design D2a).
func checkReviewPluginRuntime(opts *Options, name string, allowVPrefix bool) CheckResult {
	if opts.ExecCmd == nil {
		return CheckResult{Name: name + " version", Severity: Warn, Message: "not checked", InstallHint: reviewPluginRuntimeRemediation}
	}
	path, err := opts.LookPath(name)
	if err != nil {
		return CheckResult{
			Name:        name + " version",
			Severity:    Warn,
			Message:     "not found",
			InstallHint: reviewPluginRuntimeRemediation,
		}
	}
	output, err := opts.ExecCmd(name, "--version")
	if err != nil {
		return CheckResult{
			Name:        name + " version",
			Severity:    Warn,
			Message:     "version could not be read",
			Detail:      path,
			InstallHint: reviewPluginRuntimeRemediation,
		}
	}
	parsed, parseErr := runtimeversion.Parse(output, allowVPrefix)
	if parseErr != nil {
		return CheckResult{
			Name:        name + " version",
			Severity:    Warn,
			Message:     "version could not be parsed",
			Detail:      strings.TrimSpace(string(output)),
			InstallHint: reviewPluginRuntimeRemediation,
		}
	}
	version := parsed.String()
	if !reviewPluginRuntimeSupported(name, parsed) {
		return CheckResult{
			Name:        name + " version",
			Severity:    Fail,
			Message:     fmt.Sprintf("%s %s (unsupported)", name, version),
			Detail:      path,
			InstallHint: reviewPluginRuntimeRemediation,
		}
	}
	if name == "npm" && parsed.Major == 10 && pluginManifestHasDevDependencies(opts) {
		return CheckResult{
			Name:        name + " version",
			Severity:    Warn,
			Message:     fmt.Sprintf("npm %s can crash resolving .opencode devDependencies", version),
			Detail:      path,
			InstallHint: reviewPluginRuntimeRemediation,
		}
	}
	return CheckResult{
		Name:     name + " version",
		Severity: Pass,
		Message:  version,
		Detail:   path,
	}
}

// pluginManifestHasDevDependencies reports whether the target's
// .opencode/package.json declares devDependencies. Reads through the
// Options.ReadFile seam like its sibling checks, falling back to
// os.ReadFile when the seam is unset. An unreadable or malformed manifest
// reports false: the manifest checks own that failure.
func pluginManifestHasDevDependencies(opts *Options) bool {
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}
	data, err := readFile(filepath.Join(opts.TargetDir, ".opencode", "package.json"))
	if err != nil {
		return false
	}
	var manifest npmPackageManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return false
	}
	return len(manifest.DevDependencies) > 0
}

// checkPluginRegistration reports the activation state of the two review
// plugin sources and their opencode.json registration. Pass when both sources
// are present AND both are registered in the opencode.json plugin array, Warn
// when the sources are absent (inactive but repairable via uf init), Warn when
// exactly one source is present (a partially-activated state), and Fail when
// both sources are present but either entry is missing from opencode.json (a
// broken activation state).
func checkPluginRegistration(opts *Options) CheckResult {
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}
	pluginsDir := filepath.Join(opts.TargetDir, ".opencode", "plugins")
	invokePresent := isRegularFile(filepath.Join(pluginsDir, "invoke-agent", "index.ts"))
	reviewPresent := isRegularFile(filepath.Join(pluginsDir, "review-dispatch", "index.ts"))

	switch {
	case invokePresent && reviewPresent:
	case !invokePresent && !reviewPresent:
		return CheckResult{
			Name:        "registration",
			Severity:    Warn,
			Message:     "plugin sources inactive (activation pending or failed)",
			InstallHint: "Run: uf init",
		}
	default:
		return CheckResult{
			Name:        "registration",
			Severity:    Warn,
			Message:     "partial activation (one plugin source missing)",
			InstallHint: "Run: uf init",
		}
	}

	registered := make(map[string]bool)
	if data, err := readFile(filepath.Join(opts.TargetDir, "opencode.json")); err == nil {
		var cfg struct {
			Plugin []string `json:"plugin"`
		}
		if json.Unmarshal(data, &cfg) == nil {
			for _, p := range cfg.Plugin {
				registered[p] = true
			}
		}
	}
	for _, entry := range reviewPluginConfigEntries {
		if !registered[entry] {
			return CheckResult{
				Name:        "registration",
				Severity:    Fail,
				Message:     fmt.Sprintf("plugin source not registered in opencode.json: %s", entry),
				InstallHint: "Run: uf init",
			}
		}
	}
	return CheckResult{
		Name:     "registration",
		Severity: Pass,
		Message:  "both plugin sources present and registered",
	}
}

// checkPluginToolRegistration verifies that each registered plugin source
// registers the expected tools. Returns Pass when every expected tool name is
// present, Warn when a source is absent (inactive), and Fail when a present
// source is missing a required tool (a hard-broken activation state).
func checkPluginToolRegistration(opts *Options) CheckResult {
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}
	pluginsDir := filepath.Join(opts.TargetDir, ".opencode", "plugins")

	var missingTools []string
	sourcesPresent := 0
	for _, spec := range reviewPluginTools {
		indexPath := filepath.Join(pluginsDir, spec.pluginDir, "index.ts")
		data, err := readFile(indexPath)
		if err != nil {
			continue // absent source is reported by checkPluginRegistration
		}
		sourcesPresent++
		source := string(data)
		for _, tool := range spec.tools {
			if !strings.Contains(source, tool) {
				missingTools = append(missingTools, spec.pluginDir+":"+tool)
			}
		}
	}

	if sourcesPresent == 0 {
		return CheckResult{
			Name:        "plugin tools",
			Severity:    Warn,
			Message:     "plugin sources not loaded (activation inactive)",
			InstallHint: "Run: uf init",
		}
	}
	if len(missingTools) > 0 {
		return CheckResult{
			Name:        "plugin tools",
			Severity:    Fail,
			Message:     "missing tool registration: " + strings.Join(missingTools, ", "),
			InstallHint: reviewPluginInstallRemediation,
		}
	}
	return CheckResult{
		Name:     "plugin tools",
		Severity: Pass,
		Message:  "invoke-agent and review-dispatch tools registered",
	}
}

// isRegularFile reports whether path exists and is a regular file.
func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// reviewPluginRuntimeSupported reports whether the parsed version is in the
// supported range for the named runtime per design D12: Node 20 through 24,
// npm 10 through 11 (inclusive).
func reviewPluginRuntimeSupported(name string, v runtimeversion.Version) bool {
	switch name {
	case "node":
		return v.Major >= 20 && v.Major <= 24
	case "npm":
		return v.Major >= 10 && v.Major <= 11
	default:
		return false
	}
}

// reviewMatrixGroupName is the report group the review matrix check
// populates (specs/038 User Story 3).
const reviewMatrixGroupName = "Review Matrix"

// reviewMatrixFileName names the deployed review matrix in result
// entries, matching the file-centric naming checkDCPConfig uses for
// per-file results (".opencode/dcp.jsonc").
const reviewMatrixFileName = ".uf/review-matrix.yaml"

// checkReviewMatrix builds the "Review Matrix" group: the doctor-side
// missing-reviewer advisory (specs/038 FR-011), the disabled-security
// warning (FR-017), and the superseding-pair suppression shared with the
// uf init merge (FR-020).
//
// It returns nil — the group is skipped entirely — when the target has no
// .uf/review-matrix.yaml. FR-011's advisory targets a STALE matrix: a
// shipped reviewer missing relative to the enrollment the current release
// ships. A repo without the file never scaffolded one, and the Scaffolded
// Files group already fails unscaffolded repos, so emitting
// every-reviewer-missing noise (six reviewers × four modes) for every
// non-uf directory doctor runs against would bury the signal. This
// mirrors checkReviewPlugins' nil-on-absent-manifest contract (SC-FR-005):
// existing projects without the artifact are unaffected.
//
// The check performs no network I/O and writes nothing: it reads the
// deployed matrix through the injected ReadFile seam (defaults() fills it
// with os.ReadFile in production), validates against the embedded
// canonical schema and capabilities via the narrow scaffold accessors,
// and reads embedded assets only.
func checkReviewMatrix(opts *Options) *CheckGroup {
	// The nil fallback mirrors checkDCPConfig: defaults() already fills
	// opts.ReadFile with os.ReadFile, so production behavior is
	// unchanged, while direct check calls with a zero-value Options
	// still read the real filesystem.
	readFile := opts.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}

	matrixData, err := readFile(filepath.Join(opts.TargetDir, ".uf", "review-matrix.yaml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	group := &CheckGroup{
		Name:    reviewMatrixGroupName,
		Results: []CheckResult{},
	}
	if err != nil {
		// Present but unreadable (permissions, dangling symlink): the
		// check cannot run, and silently skipping would hide the very
		// state it exists to surface. A Warn names the failure without
		// failing doctor over an environment problem.
		group.Results = append(group.Results, CheckResult{
			Name:     reviewMatrixFileName,
			Severity: Warn,
			Message:  fmt.Sprintf("could not read the review matrix: %v", err),
		})
		return group
	}

	group.Results = append(group.Results, reviewMatrixResults(matrixData)...)
	return group
}

// reviewMatrixResults evaluates the deployed review matrix bytes against
// the shipped enrollment and returns the group's result set: one
// validation advisory when the matrix fails validation (FR-011 second
// sentence), the per-(reviewer, mode) advisories otherwise, or a single
// Pass result when every shipped reviewer is listed, disabled, or
// superseded everywhere. Reviewers are evaluated in sorted name order and
// modes in ReviewModes order, so the result sequence is deterministic.
func reviewMatrixResults(matrixData []byte) []CheckResult {
	schemaData, err := scaffold.ReviewMatrixSchema()
	if err != nil {
		return reviewMatrixInternalError("read embedded review matrix schema", err)
	}
	capabilitiesData, err := scaffold.ReviewerCapabilities()
	if err != nil {
		return reviewMatrixInternalError("read embedded reviewer capabilities", err)
	}

	// Validation first, fail-closed (FR-002), exactly as the merge does:
	// on failure one advisory carries the wrapped validation error and
	// names the offending entry, standing in for the missing-reviewer
	// check on this run — and the FR-017 security warning stays
	// suspended too, because an invalid disabled entry cannot be
	// trusted to say who is disabled. Both checks resume once the entry
	// is fixed (FR-011 second sentence). Fail severity matches the
	// models' "required item ... invalid" contract: an invalid matrix
	// blocks the init merge and dispatch validation alike.
	if err := schemas.ValidateReviewMatrix(schemaData, matrixData, capabilitiesData); err != nil {
		return []CheckResult{{
			Name:        reviewMatrixFileName,
			Severity:    Fail,
			Message:     fmt.Sprintf("invalid review matrix: %v — fix the invalid entry; missing-reviewer advisories resume once the matrix validates", err),
			InstallHint: "Fix the disabled entry in .uf/review-matrix.yaml",
		}}
	}

	shipped, err := schemas.ShippedReviewers(capabilitiesData)
	if err != nil {
		return reviewMatrixInternalError("derive shipped reviewers", err)
	}
	securityClass, err := schemas.SecurityClassReviewers(capabilitiesData)
	if err != nil {
		return reviewMatrixInternalError("derive security-class reviewers", err)
	}

	// Post-validation the matrix decodes cleanly; alias-referenced
	// advisor lists resolve here (yaml.Unmarshal follows anchors), which
	// is the correct read-only semantics — the advisory reports the
	// effective matrix dispatch schedules, while the merge's Node pass
	// skips aliases because it must write bytes back.
	var matrix struct {
		Advisor  map[string][]string `yaml:"advisor"`
		Disabled any                 `yaml:"disabled"`
	}
	if err := yaml.Unmarshal(matrixData, &matrix); err != nil {
		return reviewMatrixInternalError("parse review matrix advisor entries", err)
	}

	// A mode with no advisor list is vacuously missing every shipped
	// reviewer — the doctor-side mirror of the T010 materialization
	// decision: an absent list is never read as "nothing to check", or
	// the advised `uf init` could never fulfill its half of the
	// remediation (FR-005/FR-008).
	listedByMode := make(map[string]map[string]bool, len(matrix.Advisor))
	for mode, agents := range matrix.Advisor {
		members := make(map[string]bool, len(agents))
		for _, agent := range agents {
			members[agent] = true
		}
		listedByMode[mode] = members
	}
	disabled := scaffold.NewDisabledSet(matrix.Disabled)

	reviewerNames := make([]string, 0, len(shipped))
	for name := range shipped {
		reviewerNames = append(reviewerNames, name)
	}
	slices.Sort(reviewerNames)

	var advisories []CheckResult
	for _, reviewer := range reviewerNames {
		superseders := scaffold.SupersedersOf(reviewer)
		for _, mode := range scaffold.ReviewModes() {
			switch {
			case disabled.IsDisabled(reviewer, mode):
				// FR-017: a disabled security-class reviewer always
				// warns, even when listed in the mode's advisor (the
				// disabled pair still suppresses its dispatch, FR-004),
				// so disabling the security review layer is never
				// invisible. Non-security suppression stays silent by
				// design — disabled is the documented opt-out.
				if securityClass[reviewer] {
					advisories = append(advisories, CheckResult{
						Name:     reviewer,
						Severity: Warn,
						Message: fmt.Sprintf("security-class reviewer '%s' is disabled for '%s' — security review coverage is off for that mode; remove '%s' from disabled[%s] to restore it",
							reviewer, mode, reviewer, mode),
						Detail: reviewMatrixAdvisoryDetail(reviewer, mode),
					})
				}
			case listedByMode[mode][reviewer]:
				// Listed: the healthy state, nothing to report.
			case supersedersListed(superseders, listedByMode[mode]):
				// FR-020: the mode lists a superseding reviewer, so the
				// superseded reviewer is intentionally absent here.
			default:
				advisories = append(advisories, CheckResult{
					Name:     reviewer,
					Severity: Warn,
					Message: fmt.Sprintf("shipped reviewer '%s' missing from '%s' advisor and not disabled — re-run 'uf init' or add to disabled[%s]",
						reviewer, mode, mode),
					Detail: reviewMatrixAdvisoryDetail(reviewer, mode),
				})
			}
		}
	}

	if len(advisories) == 0 {
		return []CheckResult{{
			Name:     reviewMatrixFileName,
			Severity: Pass,
			Message:  "all shipped review-capable personas are listed or disabled in every dispatch mode",
		}}
	}
	return advisories
}

// supersedersListed reports whether any of the superseding reviewers is
// a member of the mode's advisor list. An empty superseder set or an
// absent mode list never suppresses.
func supersedersListed(superseders []string, members map[string]bool) bool {
	for _, superseder := range superseders {
		if members[superseder] {
			return true
		}
	}
	return false
}

// reviewMatrixAdvisoryDetail renders the machine-parseable advisory
// payload (specs/038 data-model "Doctor Advisory"): reviewer and mode as
// a compact JSON object in CheckResult.Detail, the message template in
// CheckResult.Message. Stable fields — not prose — are what FR-019 pins,
// so prose-only governance cannot regress the payload silently.
func reviewMatrixAdvisoryDetail(reviewer, mode string) string {
	payload, err := json.Marshal(struct {
		Reviewer string `json:"reviewer"`
		Mode     string `json:"mode"`
	}{reviewer, mode})
	if err != nil {
		// Unreachable: marshalling two plain strings cannot fail. An
		// empty detail degrades the advisory to prose-only rather than
		// failing the check over an impossible encoding error.
		return ""
	}
	return string(payload)
}

// reviewMatrixInternalError renders the single Warn result the check
// degrades to when an input it cannot proceed without — an embedded
// asset, the enrollment derivation, or a post-validation decode — fails.
// All of these are unreachable with the embedded canonical assets (the
// same bytes the merge validates against); the branch exists so the
// check fails visibly instead of silently vacating behind an empty set.
func reviewMatrixInternalError(op string, err error) []CheckResult {
	return []CheckResult{{
		Name:     reviewMatrixFileName,
		Severity: Warn,
		Message:  fmt.Sprintf("review matrix check could not run: %s: %v", op, err),
	}}
}
