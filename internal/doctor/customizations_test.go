package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unbound-force/unbound-force/internal/scaffold"
)

const (
	testImplement  = ".opencode/commands/speckit.implement.md"
	specGuardrails = "- **NEVER modify source code** — this command\n  updates spec artifacts ONLY.\n"
)

func writeRepoFile(t *testing.T, dir, path, content string) {
	t.Helper()
	dst := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(dst, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func writeTestLock(t *testing.T, dir string, files map[string]scaffold.LockedFile) {
	t.Helper()
	data, err := json.Marshal(scaffold.CustomizationLock{
		SchemaVersion: 1, SpeckitVersion: "1.5.1", OpenSpecVersion: "1.14.1",
		InstructionsSHA256: strings.Repeat("0", 64), Files: files,
	})
	if err != nil {
		t.Fatalf("marshal lock: %v", err)
	}
	writeRepoFile(t, dir, scaffold.CustomizationLockPath, string(data))
}

func customizationOpts(dir string, versions map[string]string) *Options {
	return &Options{
		TargetDir: dir,
		LookPath: func(name string) (string, error) {
			if versions[name] == "" {
				return "", errors.New("not found")
			}
			return name, nil
		},
		ExecCmdTimeout: func(_ time.Duration, name string, _ ...string) ([]byte, error) {
			if versions[name] == "broken" {
				return nil, errors.New("boom")
			}
			return []byte(name + " " + versions[name]), nil
		},
	}
}

// resultNamed returns the first result with the name, preferring failures.
func resultNamed(t *testing.T, g *CheckGroup, name string) CheckResult {
	t.Helper()
	if g == nil {
		t.Fatal("no Customizations group")
	}
	var found *CheckResult
	for i, r := range g.Results {
		if r.Name == name && (found == nil || r.Severity > found.Severity) {
			found = &g.Results[i]
		}
	}
	if found == nil {
		t.Fatalf("no %q result in %+v", name, g.Results)
	}
	return *found
}

func TestCheckCustomizations_AbsentWithoutFiles(t *testing.T) {
	if g := checkCustomizations(customizationOpts(t.TempDir(), nil)); g != nil {
		t.Errorf("group = %+v, want nil", g)
	}
}

func TestCheckCustomizations_NoLock(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, testImplement, "stock\n")
	g := checkCustomizations(customizationOpts(dir, nil))
	if r := resultNamed(t, g, "lock file"); r.Severity != Warn {
		t.Errorf("lock file severity = %v, want warn", r.Severity)
	}
	if r := resultNamed(t, g, "rules"); r.Severity != Warn || !strings.Contains(r.Message, "not applied") {
		t.Errorf("rules = %+v, want one warning", r)
	}

	writeRepoFile(t, dir, testImplement, specGuardrails)
	r := resultNamed(t, checkCustomizations(customizationOpts(dir, nil)), "rules")
	if r.Severity != Fail || !strings.Contains(r.Message, testImplement+": has the spec-phase guardrails") {
		t.Errorf("rules = %+v, want a failure for the wrong guardrails", r)
	}
}

func TestCheckCustomizations_WrongRuleBehindMatchingHash(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, testImplement, specGuardrails)
	sum := sha256.Sum256([]byte(specGuardrails))
	writeTestLock(t, dir, map[string]scaffold.LockedFile{testImplement: {SHA256: hex.EncodeToString(sum[:]), Accepted: true}})

	g := checkCustomizations(customizationOpts(dir, map[string]string{"specify": "1.5.1", "openspec": "1.14.1"}))
	if r := resultNamed(t, g, "edited files"); r.Severity != Pass || r.Detail != "accepted: "+testImplement {
		t.Errorf("edited files = %+v, want a pass that names the accepted file", r)
	}
	found := false
	for _, r := range g.Results {
		found = found || (r.Severity == Fail && strings.HasPrefix(r.Message, testImplement+": has the spec-phase guardrails"))
	}
	if !found {
		t.Errorf("results = %+v, want a failure for the wrong guardrails", g.Results)
	}
}

func TestCheckCustomizations_SeparateResults(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, testImplement, "changed")
	writeTestLock(t, dir, map[string]scaffold.LockedFile{testImplement: {SHA256: strings.Repeat("a", 64)}})

	g := checkCustomizations(customizationOpts(dir, map[string]string{"specify": "1.6.0", "openspec": "1.2.0"}))
	if r := resultNamed(t, g, "edited files"); r.Severity != Warn || r.Message != testImplement {
		t.Errorf("edited files = %+v, want a warning that names the file", r)
	}
	wantVersions := "Speckit files are from 1.5.1, 1.6.0 is installed; installed OpenSpec 1.2.0 is older than the files (1.14.1)"
	if r := resultNamed(t, g, "tool versions"); r.Severity != Warn || r.Message != wantVersions {
		t.Errorf("tool versions = %+v, want %q", r, wantVersions)
	}
	if r := resultNamed(t, g, "instructions"); r.Severity != Warn {
		t.Errorf("instructions = %+v, want a warning", r)
	}

	// A tool that is missing or broken is not compared.
	g = checkCustomizations(customizationOpts(dir, map[string]string{"specify": "broken"}))
	if r := resultNamed(t, g, "tool versions"); r.Severity != Pass {
		t.Errorf("tool versions = %+v, want a pass when nothing can be compared", r)
	}
}

func TestCheckCustomizations_BadLock(t *testing.T) {
	dir := t.TempDir()
	writeRepoFile(t, dir, scaffold.CustomizationLockPath, "{")
	if r := resultNamed(t, checkCustomizations(customizationOpts(dir, nil)), "lock file"); r.Severity != Fail {
		t.Errorf("lock file = %+v, want a failure", r)
	}
}

func TestRuleResults_AllPresent(t *testing.T) {
	r := ruleResults(&scaffold.CustomizationStatus{Lock: &scaffold.CustomizationLock{}})
	if len(r) != 1 || r[0].Severity != Pass {
		t.Errorf("results = %+v, want one pass", r)
	}
}

func TestCheckCustomizations_ShippedFiles(t *testing.T) {
	supported, err := scaffold.SupportedToolVersions()
	if err != nil {
		t.Fatalf("SupportedToolVersions: %v", err)
	}
	pair := map[string]string{"specify": supported.Speckit, "openspec": supported.OpenSpec}
	other := map[string]string{"specify": "1.4.8", "openspec": supported.OpenSpec}
	tests := []struct {
		name          string
		lock          *scaffold.CustomizationLock
		installed     map[string]string
		versions      Severity
		versionsMsg   string
		files         Severity
		filesMsg      string
		noFilesResult bool
	}{
		{name: "current", lock: &scaffold.CustomizationLock{Source: "shipped", Revision: supported.Revision}, installed: pair,
			versions: Pass, files: Pass, filesMsg: "current"},
		{name: "unsupported version", lock: &scaffold.CustomizationLock{Source: "model"}, installed: other,
			versions: Warn, versionsMsg: "Speckit 1.4.8 is installed, uf ships files for " + supported.Speckit,
			files: Pass, filesMsg: "not used, files came from a model run"},
		{name: "older revision", lock: &scaffold.CustomizationLock{Source: "shipped", Revision: supported.Revision - 1}, installed: pair,
			versions: Pass, files: Warn, filesMsg: fmt.Sprintf("files are revision %d, uf ships revision %d", supported.Revision-1, supported.Revision)},
		{name: "model files on supported versions", lock: &scaffold.CustomizationLock{}, installed: pair,
			versions: Pass, files: Warn, filesMsg: "files came from a model run, shipped files are available"},
		{name: "newer uf", lock: &scaffold.CustomizationLock{Source: "shipped", Revision: supported.Revision + 1}, installed: pair,
			versions: Pass, files: Pass, filesMsg: fmt.Sprintf("a newer uf wrote revision %d, this uf has %d", supported.Revision+1, supported.Revision)},
		{name: "no lock", installed: other, versions: Warn, noFilesResult: true},
		{name: "tools missing", lock: &scaffold.CustomizationLock{Source: "shipped", Revision: supported.Revision},
			versions: Pass, files: Pass, filesMsg: "current"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeRepoFile(t, dir, testImplement, "stock")
			if tt.lock != nil {
				tt.lock.SchemaVersion = 1
				data, err := json.Marshal(tt.lock)
				if err != nil {
					t.Fatalf("marshal lock: %v", err)
				}
				writeRepoFile(t, dir, scaffold.CustomizationLockPath, string(data))
			}
			g := checkCustomizations(customizationOpts(dir, tt.installed))
			if r := resultNamed(t, g, "supported versions"); r.Severity != tt.versions || !strings.Contains(r.Message, tt.versionsMsg) {
				t.Errorf("supported versions = %+v, want severity %v and %q", r, tt.versions, tt.versionsMsg)
			}
			if tt.noFilesResult {
				for _, r := range g.Results {
					if r.Name == "shipped files" {
						t.Errorf("unexpected result %+v without a lock", r)
					}
				}
				return
			}
			if r := resultNamed(t, g, "shipped files"); r.Severity != tt.files || r.Message != tt.filesMsg {
				t.Errorf("shipped files = %+v, want severity %v and %q", r, tt.files, tt.filesMsg)
			}
		})
	}
}
