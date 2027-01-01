package doctor

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/unbound-force/unbound-force/internal/scaffold"
)

const (
	customizationsGroupName = "Customizations"
	customizationsHint      = "Run: uf init"
	toolVersionTimeout      = 10 * time.Second
)

// checkCustomizations compares the Speckit and OpenSpec files with
// .uf/init.lock.json and the rules /uf.init applies. Each kind of drift
// is its own result, so automation can tell them apart. It returns nil
// when the repo has neither the files nor a lock.
func checkCustomizations(opts *Options) *CheckGroup {
	status, err := scaffold.InspectCustomizations(opts.TargetDir,
		installedToolVersion(opts, "specify"), installedToolVersion(opts, "openspec"))
	if err != nil {
		return &CheckGroup{Name: customizationsGroupName, Results: []CheckResult{{
			Name:        "lock file",
			Severity:    Fail,
			Message:     err.Error(),
			InstallHint: "Restore " + scaffold.CustomizationLockPath + " from git, or delete it and run uf init",
		}}}
	}
	if !status.Present {
		return nil
	}
	results := slices.Concat(lockResults(status), shippedResults(status), ruleResults(status))
	return &CheckGroup{Name: customizationsGroupName, Results: results}
}

// installedToolVersion returns "" when the tool is missing or its
// version cannot be read; the version is then not compared.
func installedToolVersion(opts *Options, tool string) string {
	if _, err := opts.LookPath(tool); err != nil {
		return ""
	}
	out, err := opts.ExecCmdTimeout(toolVersionTimeout, tool, "--version")
	if err != nil {
		return ""
	}
	return scaffold.ParseToolVersion(string(out))
}

// lockResults reports what the lock file shows.
func lockResults(status *scaffold.CustomizationStatus) []CheckResult {
	if status.Lock == nil {
		return []CheckResult{{
			Name:        "lock file",
			Severity:    Warn,
			Message:     scaffold.CustomizationLockPath + " not found: drift cannot be detected",
			InstallHint: customizationsHint,
		}}
	}

	edited := CheckResult{Name: "edited files", Severity: Pass, Message: "none"}
	if len(status.Edited) > 0 {
		edited.Severity = Warn
		edited.Message = strings.Join(status.Edited, ", ")
		edited.InstallHint = "Keep with uf init --accept <path>, or discard with uf init --force"
	}
	if len(status.Accepted) > 0 {
		edited.Detail = "accepted: " + strings.Join(status.Accepted, ", ")
	}

	versions := CheckResult{
		Name:     "tool versions",
		Severity: Pass,
		Message:  fmt.Sprintf("files are from Speckit %s and OpenSpec %s", status.Lock.SpeckitVersion, status.Lock.OpenSpecVersion),
	}
	var notes []string
	for _, d := range status.Behind {
		notes = append(notes, fmt.Sprintf("%s files are from %s, %s is installed", d.Tool, d.Locked, d.Installed))
		versions.InstallHint = customizationsHint
	}
	for _, d := range status.Ahead {
		notes = append(notes, fmt.Sprintf("installed %s %s is older than the files (%s)", d.Tool, d.Installed, d.Locked))
		versions.InstallHint = "Upgrade the older tool"
	}
	if len(notes) > 0 {
		versions.Severity = Warn
		versions.Message = strings.Join(notes, "; ")
	}

	instructions := CheckResult{Name: "instructions", Severity: Pass, Message: "current"}
	if status.InstructionsChanged {
		instructions.Severity = Warn
		instructions.Message = "the /uf.init instructions changed since they were applied"
		instructions.InstallHint = customizationsHint
	}
	return []CheckResult{edited, versions, instructions}
}

// shippedResults compares the tools and the lock with the files this uf
// ships.
func shippedResults(status *scaffold.CustomizationStatus) []CheckResult {
	supported := status.SupportedTools
	versions := CheckResult{
		Name:     "supported versions",
		Severity: Pass,
		Message:  fmt.Sprintf("uf ships files for Speckit %s and OpenSpec %s", supported.Speckit, supported.OpenSpec),
	}
	var notes []string
	for _, u := range status.Unsupported {
		notes = append(notes, fmt.Sprintf("%s %s is installed, uf ships files for %s", u.Tool, u.Installed, u.Supported))
	}
	if len(notes) > 0 {
		versions.Severity = Warn
		versions.Message = strings.Join(notes, "; ")
		versions.InstallHint = "Install the supported versions, or uf init needs a model"
	}
	if status.Lock == nil {
		return []CheckResult{versions}
	}

	files := CheckResult{Name: "shipped files", Severity: Pass, Message: "current"}
	switch {
	case status.OlderRevision():
		files.Severity = Warn
		files.Message = fmt.Sprintf("files are revision %d, uf ships revision %d", status.Lock.Revision, supported.Revision)
		files.InstallHint = customizationsHint
	case status.FromModel() && status.Supported:
		files.Severity = Warn
		files.Message = "files came from a model run, shipped files are available"
		files.InstallHint = customizationsHint
	case status.FromModel():
		files.Message = "not used, files came from a model run"
	case status.NewerUF:
		files.Message = fmt.Sprintf("a newer uf wrote revision %d, this uf has %d", status.Lock.Revision, supported.Revision)
	}
	return []CheckResult{versions, files}
}

// ruleResults reports one failure per broken rule. Without a lock the
// repo was never refreshed, so missing rules are one warning; a
// misplaced rule misdirects an agent either way and always fails.
func ruleResults(status *scaffold.CustomizationStatus) []CheckResult {
	var results []CheckResult
	pending := 0
	for _, p := range status.RuleProblems {
		if status.Lock == nil && !p.Misplaced {
			pending++
			continue
		}
		results = append(results, CheckResult{
			Name:        "rules",
			Severity:    Fail,
			Message:     p.String(),
			InstallHint: customizationsHint,
		})
	}
	if pending > 0 {
		results = append(results, CheckResult{
			Name:        "rules",
			Severity:    Warn,
			Message:     fmt.Sprintf("%d customization(s) not applied", pending),
			InstallHint: customizationsHint,
		})
	}
	if len(results) == 0 {
		results = append(results, CheckResult{Name: "rules", Severity: Pass, Message: "every file has its customizations"})
	}
	return results
}
