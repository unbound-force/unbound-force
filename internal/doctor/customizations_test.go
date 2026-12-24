package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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
