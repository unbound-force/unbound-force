package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/scaffold"
)

// noRefresh stands in for the model run in tests about scaffolding.
func noRefresh(scaffold.CustomizationOptions) (bool, error) { return false, nil }

func TestRunInit_RefreshErrorFailsInit(t *testing.T) {
	dir := t.TempDir()
	var got scaffold.CustomizationOptions
	wantErr := errors.New("customizations pending")
	err := runInit(initParams{
		targetDir: dir, version: "1.0.0-test", stdout: &bytes.Buffer{},
		refresh: func(o scaffold.CustomizationOptions) (bool, error) {
			got = o
			return false, wantErr
		},
	})
	if !errors.Is(err, wantErr) {
		t.Errorf("runInit() error = %v, want the refresh error", err)
	}
	if exitCode(err) != 1 {
		t.Errorf("exit code = %d, want 1", exitCode(err))
	}
	if got.TargetDir != dir || got.Version != "1.0.0-test" || got.Force {
		t.Errorf("refresh options = %+v, want this run's directory and version", got)
	}
	// The other files are still written.
	if _, err := os.Stat(filepath.Join(dir, ".opencode", "commands", "uf.init.md")); err != nil {
		t.Errorf("scaffolded file missing: %v", err)
	}
}

func TestRunInit_PartialModesDoNotRefresh(t *testing.T) {
	for name, p := range map[string]initParams{
		"divisor":   {divisorOnly: true},
		"overrides": {overridesOnly: true},
	} {
		p.targetDir, p.stdout = t.TempDir(), &bytes.Buffer{}
		p.refresh = func(scaffold.CustomizationOptions) (bool, error) {
			t.Errorf("%s: refresh ran", name)
			return false, nil
		}
		if err := runInit(p); err != nil {
			t.Errorf("%s: runInit() error: %v", name, err)
		}
	}
}

func TestRunInit_Accept(t *testing.T) {
	dir := t.TempDir()
	err := runInit(initParams{targetDir: dir, stdout: &bytes.Buffer{}, accept: []string{"x"}})
	if err == nil || !strings.Contains(err.Error(), "run uf init first") {
		t.Errorf("without a lock: error = %v, want it to ask for uf init", err)
	}
	err = runInit(initParams{targetDir: dir, stdout: &bytes.Buffer{}, accept: []string{"x"}, force: true})
	if err == nil || !strings.Contains(err.Error(), "--accept cannot be combined") {
		t.Errorf("with --force: error = %v, want the combination refused", err)
	}

	const path = ".specify/scripts/bash/common.sh"
	for file, content := range map[string]string{
		path: "edited",
		scaffold.CustomizationLockPath: `{"schema_version":1,"files":{"` + path + `":{"sha256":"` +
			strings.Repeat("a", 64) + `"}}}`,
	} {
		dst := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(dst, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	var out bytes.Buffer
	if err := runInit(initParams{targetDir: dir, stdout: &out, accept: []string{path}}); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if out.String() != "accepted: "+path+"\n" {
		t.Errorf("output = %q", out.String())
	}
	s, err := scaffold.InspectCustomizations(dir, "", "")
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}
	if len(s.Edited) != 0 || len(s.Accepted) != 1 || s.Accepted[0] != path {
		t.Errorf("edited = %v, accepted = %v; want only %s accepted", s.Edited, s.Accepted, path)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode")); !os.IsNotExist(err) {
		t.Errorf("accept also scaffolded files (stat error %v)", err)
	}
}

func TestRunInit_StrictRefusesOtherModes(t *testing.T) {
	for flag, p := range map[string]initParams{
		"--accept":    {accept: []string{"x"}},
		"--divisor":   {divisorOnly: true},
		"--overrides": {overridesOnly: true},
		"--stealth":   {stealth: true},
		"--check":     {check: true},
	} {
		p.strict, p.targetDir, p.stdout = true, t.TempDir(), &bytes.Buffer{}
		err := runInit(p)
		if err == nil || err.Error() != "--strict cannot be combined with "+flag {
			t.Errorf("%s: error = %v, want both flags named", flag, err)
		}
		if entries, _ := os.ReadDir(p.targetDir); len(entries) != 0 {
			t.Errorf("%s: wrote %v", flag, entries)
		}
	}
}

func TestRunInit_StrictChecksToolsBeforeScaffolding(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	unsupported := errors.New("unsupported")
	refreshed := false
	p := initParams{
		targetDir: dir, stdout: &bytes.Buffer{}, strict: true,
		checkTools: func(o scaffold.CustomizationOptions) error {
			if o.TargetDir != dir {
				t.Errorf("checked %q, want %q", o.TargetDir, dir)
			}
			return unsupported
		},
		refresh: func(o scaffold.CustomizationOptions) (bool, error) {
			refreshed = true
			if !o.Strict {
				t.Error("refresh does not know about --strict")
			}
			return false, nil
		},
	}
	if err := runInit(p); !errors.Is(err, unsupported) || exitCode(err) != 1 {
		t.Errorf("runInit() = %v, want the version error", err)
	}
	if entries, _ := os.ReadDir(dir); refreshed || len(entries) != 0 {
		t.Errorf("refreshed = %v, wrote %v; want no change", refreshed, entries)
	}

	p.checkTools = func(scaffold.CustomizationOptions) error { return nil }
	if err := runInit(p); err != nil || !refreshed {
		t.Errorf("supported versions: runInit() = %v, refreshed = %v; want nil, true", err, refreshed)
	}
}

func TestInitCmd_HasStrictFlag(t *testing.T) {
	if f := newInitCmd().Flags().Lookup("strict"); f == nil || f.DefValue != "false" {
		t.Errorf("strict flag = %+v, want a flag that is off by default", f)
	}
}
