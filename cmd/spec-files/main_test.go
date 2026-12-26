package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/scaffold"
)

// fakeOptions replaces the tools: stock generation runs write, and the
// versions are the supported ones.
func fakeOptions(t *testing.T, stdout *bytes.Buffer, write func(dir, tool string) error) scaffold.CustomizationOptions {
	t.Helper()
	v, err := scaffold.SupportedToolVersions()
	if err != nil {
		t.Fatalf("SupportedToolVersions: %v", err)
	}
	return scaffold.CustomizationOptions{
		TargetDir: t.TempDir(), Stdout: stdout,
		LookPath: func(name string) (string, error) { return name, nil },
		ExecInDir: func(_ context.Context, dir string, _ []string, name string, args ...string) ([]byte, error) {
			if args[0] == "--version" {
				return []byte(map[string]string{"specify": v.Speckit, "openspec": v.OpenSpec}[name]), nil
			}
			return nil, write(dir, name)
		},
	}
}

// shippedAsStock writes the shipped files, which hold all stock text.
func shippedAsStock(dir, tool string) error {
	src := os.DirFS(filepath.Join("..", "..", scaffold.ShippedDir))
	if tool != "specify" {
		return nil
	}
	if err := os.CopyFS(dir, src); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, ".opencode/commands/speckit.taskstoissues.md")); err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, "manifest.json"))
}

func TestRun_Check(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"check"}, fakeOptions(t, &out, shippedAsStock), &errOut); code != 0 {
		t.Errorf("exit code = %d, want 0; stderr:\n%s", code, errOut.String())
	}
	if out.String() != "shipped files match the stock files\n" {
		t.Errorf("output = %q", out.String())
	}

	out.Reset()
	errOut.Reset()
	code := run([]string{"check"}, fakeOptions(t, &out, func(string, string) error { return nil }), &errOut)
	if code != 1 || !strings.Contains(errOut.String(), "speckit.plan.md: shipped, but not generated") ||
		!strings.Contains(errOut.String(), "run make ship-spec-files") {
		t.Errorf("exit code = %d, stderr = %q; want 1 and the files named", code, errOut.String())
	}
}

func TestRun_Errors(t *testing.T) {
	boom := func(string, string) error { return errors.New("boom") }
	for _, tt := range []struct {
		args []string
		code int
		want string
	}{
		{nil, 2, "usage:"},
		{[]string{"publish"}, 2, "usage:"},
		{[]string{"check", "extra"}, 2, "usage:"},
		{[]string{"check"}, 1, "boom"},
		{[]string{"generate"}, 1, "source checkout"},
	} {
		var out, errOut bytes.Buffer
		if code := run(tt.args, fakeOptions(t, &out, boom), &errOut); code != tt.code || !strings.Contains(errOut.String(), tt.want) {
			t.Errorf("run(%v) = %d, stderr %q; want %d and %q", tt.args, code, errOut.String(), tt.code, tt.want)
		}
	}
}

// The fake model returns the shipped files, so nothing changes.
func TestRun_GenerateUnchanged(t *testing.T) {
	var out, errOut bytes.Buffer
	opts := fakeOptions(t, &out, shippedAsStock)
	if err := os.CopyFS(filepath.Join(opts.TargetDir, scaffold.ShippedDir), os.DirFS(filepath.Join("..", "..", scaffold.ShippedDir))); err != nil {
		t.Fatalf("copy shipped files: %v", err)
	}
	const issues = ".opencode/commands/speckit.taskstoissues.md"
	data, err := os.ReadFile(filepath.Join(opts.TargetDir, scaffold.ShippedDir, issues))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	dst := filepath.Join(opts.TargetDir, issues)
	if err := errors.Join(os.MkdirAll(filepath.Dir(dst), 0o755), os.WriteFile(dst, data, 0o644)); err != nil {
		t.Fatalf("write: %v", err)
	}
	if code := run([]string{"generate"}, opts, &errOut); code != 0 || !strings.Contains(out.String(), ": unchanged\n") {
		t.Errorf("exit code = %d, output %q, stderr %q; want 0 and unchanged", code, out.String(), errOut.String())
	}
}
