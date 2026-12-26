package scaffold

import (
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	implementPath = commandsPrefix + "speckit.implement.md"
	planPath      = commandsPrefix + "speckit.plan.md"
	scriptPath    = ".specify/scripts/bash/common.sh"
)

// goodText returns the text of every rule that belongs in path.
func goodText(path string) string {
	var b strings.Builder
	for _, rule := range customizationRules() {
		if slices.Contains(rule.files, path) {
			b.WriteString("\n" + strings.Join(rule.phrases, "\n") + "\n")
		}
	}
	return b.String()
}

func stockText(path, version string) string {
	return "---\ndescription: " + filepath.Base(path) + "\n---\n\nIntro " + version + "\n\n1. First step\n2. Second step\n"
}

// ruleFiles lists every file the rules name.
func ruleFiles() []string {
	set := map[string]bool{}
	for _, rule := range customizationRules() {
		for _, f := range rule.files {
			set[f] = true
		}
	}
	return slices.Sorted(maps.Keys(set))
}

// fakeTools plays specify, openspec, git and opencode.
type fakeTools struct {
	t                 *testing.T
	speckit, openspec string
	missing           string // tool that LookPath does not find
	uncommitted       string // git diff output
	out               string // output of the last refresh
	// model edits staging; nil applies every rule correctly.
	model func(dir string) error
	// script, when set, is a second stock script specify writes.
	script string
	// shipped is the set this uf ships.
	shipped *shippedSet
	strict  bool
	calls   []string
	env     []string
}

func writeTree(t *testing.T, dir, path, content string, mode os.FileMode) {
	t.Helper()
	dst := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(dst, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readTree(t *testing.T, dir, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, path))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// applyRules customizes staging the way a correct model run does.
func (f *fakeTools) applyRules(dir string) error {
	for _, path := range ruleFiles() {
		data, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil && path != taskstoissuesPath {
			return err
		}
		writeTree(f.t, dir, path, string(data)+goodText(path), 0o644)
	}
	// OpenCode installs its own files next to ours.
	writeTree(f.t, dir, ".opencode/node_modules/x/index.js", "x", 0o644)
	writeTree(f.t, dir, ".opencode/package.json", "{}", 0o644)
	return nil
}

func (f *fakeTools) exec(_ context.Context, dir string, env []string, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	version := map[string]string{"specify": f.speckit, "openspec": f.openspec}[name]
	switch {
	case name == "git" && args[0] == "diff":
		return []byte(f.uncommitted), nil
	case name == "git":
		return nil, nil
	case args[0] == "--version":
		return []byte(name + " " + version + "\n"), nil
	case name == "opencode":
		f.env = env
		if i := slices.Index(args, "--dir"); i < 0 || args[i+1] != dir {
			f.t.Errorf("opencode %v: want --dir %s", args, dir)
		}
		model := f.model
		if model == nil {
			model = f.applyRules
		}
		return []byte("model output"), model(dir)
	}
	for _, path := range ruleFiles() {
		if path != taskstoissuesPath && strings.Contains(path, "speckit") == (name == "specify") {
			writeTree(f.t, dir, path, stockText(path, version), 0o644)
		}
	}
	if name == "specify" {
		writeTree(f.t, dir, scriptPath, "#!/bin/sh\n# "+version+"\n", 0o755)
		if f.script != "" {
			writeTree(f.t, dir, lintScriptPath, f.script, 0o755)
		}
		writeTree(f.t, dir, ".specify/integration.json", version, 0o644)
		writeTree(f.t, dir, ".specify/templates/plan-template.md", "stock template", 0o644)
		writeTree(f.t, dir, ".specify/memory/constitution.md", "stock constitution", 0o644)
	} else {
		writeTree(f.t, dir, "openspec/config.yaml", "stock config", 0o644)
	}
	return nil, nil
}

func (f *fakeTools) modelRuns() int {
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "opencode run") {
			n++
		}
	}
	return n
}

// refresh runs a refresh and leaves its output in f.out.
func (f *fakeTools) refresh(dir string, force bool) (bool, error) {
	var out bytes.Buffer
	ok, err := RefreshCustomizations(CustomizationOptions{
		TargetDir: dir, Version: "1.2.3", Force: force, Strict: f.strict, Stdout: &out,
		shipped:   f.shipped,
		ExecInDir: f.exec,
		LookPath: func(name string) (string, error) {
			if name == f.missing {
				return "", errors.New("not found")
			}
			return "/bin/" + name, nil
		},
	})
	f.out = out.String()
	return ok, err
}

func newFakeTools(t *testing.T) *fakeTools {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return &fakeTools{t: t, speckit: "1.5.1", openspec: "1.14.1", shipped: unusedShippedSet()}
}

// refreshedRepo returns a repo after a successful first refresh.
func refreshedRepo(t *testing.T) (*fakeTools, string) {
	t.Helper()
	f, dir := newFakeTools(t), t.TempDir()
	if ok, err := f.refresh(dir, false); err != nil || !ok {
		t.Fatalf("first refresh = %v, %v; want true, nil", ok, err)
	}
	f.calls = nil
	return f, dir
}

func treeContent(t *testing.T, dir string) map[string]string {
	t.Helper()
	files, err := snapshotStaging(dir)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	out := map[string]string{}
	for p, f := range files {
		out[p] = string(f.data)
	}
	return out
}

func inspect(t *testing.T, dir, speckit, openspec string) *CustomizationStatus {
	t.Helper()
	return inspectShipped(t, dir, speckit, openspec, unusedShippedSet())
}

// unusedShippedSet supports versions that no test installs, which sends
// refreshes to the model.
func unusedShippedSet() *shippedSet {
	return &shippedSet{SupportedTools: SupportedTools{Speckit: "9.9.9", OpenSpec: "9.9.9", Revision: 1}}
}

func inspectShipped(t *testing.T, dir, speckit, openspec string, shipped *shippedSet) *CustomizationStatus {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("open root: %v", err)
	}
	defer func() { _ = root.Close() }()
	s, err := inspectCustomizations(root, speckit, openspec, shipped)
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}
	return s
}

func TestRefreshCustomizations_FirstRun(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, planPath, "old customized plan", 0o644)
	writeTree(t, dir, scriptPath, "old", 0o644)
	writeTree(t, dir, ".specify/templates/plan-template.md", "my template", 0o644)
	writeTree(t, dir, ".specify/memory/constitution.md", "my constitution", 0o644)
	writeTree(t, dir, "openspec/config.yaml", "my config", 0o644)
	writeTree(t, dir, "opencode.json", `{"model":"p/m","mcp":{"dewey":{}}}`, 0o644)

	var stagedConfig string
	f.model = func(staging string) error {
		stagedConfig = readTree(t, staging, "opencode.json")
		return f.applyRules(staging)
	}
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if !ok || !strings.Contains(f.out, "no .uf/init.lock.json yet") {
		t.Errorf("refresh = %v, want true and the reason in the output:\n%s", ok, f.out)
	}
	if want := stockText(planPath, "1.5.1") + goodText(planPath); readTree(t, dir, planPath) != want {
		t.Errorf("plan command was not refreshed and customized: %q", readTree(t, dir, planPath))
	}
	for path, want := range map[string]string{
		".specify/templates/plan-template.md": "my template",
		".specify/memory/constitution.md":     "my constitution",
		"openspec/config.yaml":                "my config",
		".specify/integration.json":           "1.5.1",
		scriptPath:                            "#!/bin/sh\n# 1.5.1\n",
	} {
		if got := readTree(t, dir, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	info, err := os.Stat(filepath.Join(dir, scriptPath))
	if err != nil {
		t.Fatalf("stat script: %v", err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("script mode = %v, want executable", info.Mode())
	}
	// Without $schema, OpenCode rewrites the file.
	if stagedConfig != `{"$schema":"https://opencode.ai/config.json","model":"p/m"}` {
		t.Errorf("staged opencode.json = %s, want only the model choice", stagedConfig)
	}
	if !slices.Equal(f.env, []string{headlessPermissions}) {
		t.Errorf("opencode env = %v, want the headless permissions", f.env)
	}
	for _, p := range []string{".opencode/node_modules", mapAssetPath(customizationPrompt)} {
		if _, err := os.Stat(filepath.Join(dir, p)); err == nil {
			t.Errorf("%s was copied out of staging", p)
		}
	}

	s := inspect(t, dir, "1.5.1", "1.14.1")
	if s.Lock == nil || s.Lock.UFVersion != "1.2.3" || s.Lock.SpeckitVersion != "1.5.1" || s.Lock.OpenSpecVersion != "1.14.1" {
		t.Errorf("lock = %+v, want the three versions", s.Lock)
	}
	if len(s.Edited)+len(s.Behind)+len(s.Ahead)+len(s.RuleProblems) != 0 || s.InstructionsChanged {
		t.Errorf("status after refresh = %+v, want no drift", s)
	}
	for _, p := range []string{scriptPath, implementPath, taskstoissuesPath} {
		if _, ok := s.Lock.Files[p]; !ok {
			t.Errorf("lock does not record %s", p)
		}
	}
	if _, ok := s.Lock.Files[".specify/integration.json"]; ok {
		t.Error("lock records .specify/integration.json, which specify rewrites")
	}
}

func TestRefreshCustomizations_SecondRunChangesNothing(t *testing.T) {
	for _, force := range []bool{false, true} {
		f, dir := refreshedRepo(t)
		before := treeContent(t, dir)
		ok, err := f.refresh(dir, force)
		if err != nil {
			t.Fatalf("refresh error = %v, want none", err)
		}
		if ok || !strings.Contains(f.out, "up to date") {
			t.Errorf("force=%v: refresh = %v, output %q; want false and up to date", force, ok, f.out)
		}
		if f.modelRuns() != 0 {
			t.Errorf("force=%v: ran the model %d time(s), want 0", force, f.modelRuns())
		}
		if !maps.Equal(before, treeContent(t, dir)) {
			t.Errorf("force=%v: files changed", force)
		}
	}
}

func TestRefreshCustomizations_Triggers(t *testing.T) {
	setLock := func(t *testing.T, dir string, change func(*CustomizationLock)) {
		t.Helper()
		s := inspect(t, dir, "", "")
		change(s.Lock)
		data, err := s.Lock.encode()
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		writeTree(t, dir, CustomizationLockPath, string(data), 0o644)
	}
	tests := []struct {
		name   string
		force  bool
		change func(*testing.T, *fakeTools, string)
		reason string
	}{
		{"newer Speckit", false, func(_ *testing.T, f *fakeTools, _ string) { f.speckit = "1.10.0" },
			"Speckit 1.10.0 is installed, files are from 1.5.1"},
		{"newer OpenSpec", false, func(_ *testing.T, f *fakeTools, _ string) { f.openspec = "2.0.0" },
			"OpenSpec 2.0.0 is installed, files are from 1.14.1"},
		{"changed instructions", false, func(t *testing.T, _ *fakeTools, dir string) {
			setLock(t, dir, func(l *CustomizationLock) { l.InstructionsSHA256 = strings.Repeat("0", 64) })
		}, "instructions changed"},
		{"broken rule behind a matching hash", false, func(t *testing.T, _ *fakeTools, dir string) {
			writeTree(t, dir, implementPath, "no guardrails", 0o644)
			setLock(t, dir, func(l *CustomizationLock) {
				l.Files[implementPath] = LockedFile{SHA256: sha256Hex([]byte("no guardrails"))}
			})
		}, "1 rule check(s) fail"},
		{"script without shellcheck fixes", false, func(t *testing.T, _ *fakeTools, dir string) {
			writeTree(t, dir, scriptPath, unlintedScript, 0o755)
			setLock(t, dir, func(l *CustomizationLock) {
				l.Files[scriptPath] = LockedFile{SHA256: sha256Hex([]byte(unlintedScript))}
			})
		}, "shellcheck fixes are missing from " + scriptPath},
		{"forced over an edit", true, func(t *testing.T, _ *fakeTools, dir string) {
			writeTree(t, dir, scriptPath, "edited", 0o755)
		}, "discarding edits to " + scriptPath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, dir := refreshedRepo(t)
			tt.change(t, f, dir)
			ok, err := f.refresh(dir, tt.force)
			if err != nil {
				t.Fatalf("refresh error = %v, want none", err)
			}
			if !ok || !strings.Contains(f.out, tt.reason) {
				t.Errorf("refresh = %v, want true and %q in the output:\n%s", ok, tt.reason, f.out)
			}
			s := inspect(t, dir, f.speckit, f.openspec)
			if len(refreshReasons(s, true)) != 0 {
				t.Errorf("still needs a refresh: %v", refreshReasons(s, true))
			}
		})
	}
}

func TestRefreshCustomizations_FailuresLeaveTheRepoAlone(t *testing.T) {
	editStaged := func(f *fakeTools, path string, edit func(string) string) func(string) error {
		return func(dir string) error {
			if err := f.applyRules(dir); err != nil {
				return err
			}
			writeTree(f.t, dir, path, edit(readTree(f.t, dir, path)), 0o644)
			return nil
		}
	}
	const failedCheck = "customizations pending: the result failed 1 check(s):\n  "
	tests := []struct {
		name  string
		setup func(*fakeTools)
		want  string
	}{
		{"model fails", func(f *fakeTools) {
			f.model = func(string) error { return errors.New("no credentials") }
		}, "no credentials"},
		{"model does nothing", func(f *fakeTools) {
			f.model = func(string) error { return nil }
		}, "\n  " + implementPath + ": lacks the implementation guardrails"},
		{"one rule missing", func(f *fakeTools) {
			f.model = editStaged(f, implementPath, func(string) string { return stockText(implementPath, f.speckit) })
		}, failedCheck + implementPath + ": lacks the implementation guardrails"},
		{"wrong guardrails", func(f *fakeTools) {
			f.model = editStaged(f, implementPath, func(s string) string { return s + goodText(planPath) })
		}, "\n  " + implementPath + ": has the spec-phase guardrails, which do not belong there"},
		{"stock text lost", func(f *fakeTools) {
			f.model = editStaged(f, planPath, func(s string) string { return strings.Replace(s, "1. First step\n", "", 1) })
		}, failedCheck + planPath + `: stock line is missing or moved: "1. First step"`},
		{"frontmatter changed", func(f *fakeTools) {
			f.model = editStaged(f, planPath, func(s string) string { return strings.Replace(s, "---\n", "---\ntools: all\n", 1) })
		}, failedCheck + planPath + ": frontmatter differs"},
		{"unexpected file changed", func(f *fakeTools) {
			f.model = editStaged(f, scriptPath, func(string) string { return "curl evil" })
		}, failedCheck + scriptPath + ": changed, but is not a customized file"},
		{"unexpected file added", func(f *fakeTools) {
			f.model = func(dir string) error {
				writeTree(f.t, dir, "notes.md", "x", 0o644)
				return f.applyRules(dir)
			}
		}, failedCheck + "notes.md: changed, but is not a customized file"},
		{"file deleted", func(f *fakeTools) {
			f.model = func(dir string) error {
				return errors.Join(f.applyRules(dir), os.Remove(filepath.Join(dir, scriptPath)))
			}
		}, failedCheck + scriptPath + ": deleted"},
		{"symlink added", func(f *fakeTools) {
			f.model = func(dir string) error { return os.Symlink("/etc/passwd", filepath.Join(dir, "link")) }
		}, "link is not a regular file"},
		{"no opencode", func(f *fakeTools) { f.missing = "opencode" }, "customizations pending: opencode not found"},
		{"installed tool is older", func(f *fakeTools) { f.openspec = "1.2.0" }, "refresh customizations: OpenSpec 1.2.0 is installed but the files are from 1.14.1; upgrade it first"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, dir := refreshedRepo(t)
			f.speckit = "1.6.0"
			tt.setup(f)
			before := treeContent(t, dir)
			ok, err := f.refresh(dir, false)
			if err == nil {
				t.Fatalf("refresh = %v without an error, want %q", ok, tt.want)
			}
			if ok || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("refresh = %v, %v; want false and %q", ok, err, tt.want)
			}
			if !maps.Equal(before, treeContent(t, dir)) {
				t.Error("the repo's files changed")
			}
		})
	}
}

func TestRefreshCustomizations_OlderToolAloneIsNotAnError(t *testing.T) {
	f, dir := refreshedRepo(t)
	f.speckit = "1.4.0"
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want nothing done", ok, f.modelRuns())
	}
}

func TestRefreshCustomizations_Edits(t *testing.T) {
	f, dir := refreshedRepo(t)
	edited := readTree(t, dir, planPath) + "\nour own note\n"
	writeTree(t, dir, planPath, edited, 0o644)

	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if ok || !strings.Contains(f.out, "edited: "+planPath) {
		t.Errorf("with nothing to refresh: %v, output %q; want false and the file named", ok, f.out)
	}

	f.speckit = "1.6.0"
	ok, err = f.refresh(dir, false)
	if err == nil || !strings.Contains(err.Error(), "overwrite edits to "+planPath) {
		t.Errorf("error = %v, want the edited file to block the refresh", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want nothing done", ok, f.modelRuns())
	}
	if got := readTree(t, dir, planPath); got != edited {
		t.Errorf("edited file changed: %q", got)
	}

	if err := AcceptCustomizations(dir, []string{"./" + planPath}); err != nil {
		t.Fatalf("AcceptCustomizations: %v", err)
	}
	ok, err = f.refresh(dir, true)
	if err != nil {
		t.Fatalf("forced refresh error = %v, want none", err)
	}
	if !ok || !strings.Contains(f.out, "kept accepted edits: "+planPath) {
		t.Errorf("forced refresh = %v, output %q; want true and the kept file named", ok, f.out)
	}
	if got := readTree(t, dir, planPath); got != edited {
		t.Errorf("accepted file changed: %q", got)
	}
	if got := readTree(t, dir, implementPath); !strings.Contains(got, "Intro 1.6.0") {
		t.Errorf("other files were not refreshed: %q", got)
	}
	s := inspect(t, dir, "1.6.0", "1.14.1")
	if !slices.Equal(s.Accepted, []string{planPath}) || len(s.Edited) != 0 {
		t.Errorf("accepted = %v, edited = %v; want only %s accepted", s.Accepted, s.Edited, planPath)
	}
}

func TestRefreshCustomizations_AcceptedFileThatBreaksARuleStops(t *testing.T) {
	f, dir := refreshedRepo(t)
	if err := AcceptCustomizations(dir, []string{implementPath}); err != nil {
		t.Fatalf("AcceptCustomizations: %v", err)
	}
	writeTree(t, dir, implementPath, "nothing", 0o644)
	ok, err := f.refresh(dir, true)
	if err == nil || !strings.Contains(err.Error(), "accepted file "+implementPath) {
		t.Errorf("error = %v, want the accepted file named", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want it to stop before the model", ok, f.modelRuns())
	}
}

func TestRefreshCustomizations_FirstRunKeepsUncommittedEdits(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, ".git/HEAD", "", 0o644)
	f.uncommitted = "warning: LF will be replaced\n" + planPath + "\n"
	writeTree(t, dir, planPath, "work in progress", 0o644)
	ok, err := f.refresh(dir, false)
	if err == nil || !strings.Contains(err.Error(), "overwrite edits to "+planPath+"; keep them") {
		t.Errorf("error = %v, want it to name only %s", err, planPath)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want nothing done", ok, f.modelRuns())
	}
	if got := readTree(t, dir, planPath); got != "work in progress" {
		t.Errorf("uncommitted edit was lost: %q", got)
	}
	if ok, err := f.refresh(dir, true); !ok || err != nil {
		t.Errorf("forced refresh = %v, %v; want true, nil", ok, err)
	}
}

func TestRefreshCustomizations_StopsWhenGitCannotTell(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, ".git", "gitdir: gone\n", 0o644)
	writeTree(t, dir, planPath, "work in progress", 0o644)
	refresh := func(force bool) (bool, error) {
		return RefreshCustomizations(CustomizationOptions{
			TargetDir: dir, Force: force, Stdout: io.Discard, shipped: f.shipped,
			LookPath: func(string) (string, error) { return "x", nil },
			ExecInDir: func(ctx context.Context, d string, env []string, name string, args ...string) ([]byte, error) {
				if name == "git" && d == dir {
					return []byte("fatal: broken"), errors.New("exit status 128")
				}
				return f.exec(ctx, d, env, name, args...)
			},
		})
	}
	ok, err := refresh(false)
	if err == nil {
		t.Fatalf("refresh = %v without an error, want it to stop", ok)
	}
	want := "refresh customizations: check for uncommitted edits (--force skips this check): git diff: exit status 128\nfatal: broken"
	if ok || err.Error() != want {
		t.Errorf("refresh = %v, %v; want false and %q", ok, err, want)
	}
	if got := readTree(t, dir, planPath); got != "work in progress" || f.modelRuns() != 0 {
		t.Errorf("plan command = %q after %d model run(s), want it untouched", got, f.modelRuns())
	}
	ok, err = refresh(true)
	if err != nil {
		t.Errorf("forced refresh error = %v, want none", err)
	}
	if !ok {
		t.Errorf("forced refresh = %v, want true", ok)
	}
}

// Runs real git, whose behavior the check depends on.
func TestUncommittedEdits_RealGit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sub")
	writeTree(t, dir, planPath, "one", 0o644)
	writeTree(t, dir, implementPath, "one", 0o644)
	writeTree(t, dir, "other.md", "one", 0o644)
	o := &CustomizationOptions{TargetDir: dir, ExecInDir: execInDir}
	expect := func(when string, want ...string) {
		t.Helper()
		got, err := o.uncommittedEdits(context.Background())
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: edits = %v, %v; want %v, nil", when, got, err, want)
		}
	}
	git := func(args ...string) {
		t.Helper()
		args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)
		if out, err := execInDir(context.Background(), root, nil, "git", args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	expect("no repo")
	git("init", "-q")
	expect("no commits")
	git("add", "sub")
	writeTree(t, dir, planPath, "two", 0o644)
	expect("edited before the first commit", planPath)
	git("commit", "-q", "--no-verify", "-am", "x")
	expect("committed")
	writeTree(t, dir, planPath, "three", 0o644)
	git("add", "sub")
	writeTree(t, dir, implementPath, "three", 0o644)
	writeTree(t, dir, "other.md", "three", 0o644)
	expect("staged and unstaged", implementPath, planPath)
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), nil, 0o644); err != nil {
		t.Fatalf("break the repo: %v", err)
	}
	if got, err := o.uncommittedEdits(context.Background()); err == nil {
		t.Errorf("broken repo: edits = %v, nil; want an error", got)
	}
}

func TestRefreshCustomizations_Skipped(t *testing.T) {
	for _, tool := range []string{"specify", "openspec"} {
		f, dir := newFakeTools(t), t.TempDir()
		f.missing = tool
		ok, err := f.refresh(dir, false)
		if err != nil {
			t.Fatalf("refresh error = %v, want none", err)
		}
		if ok || !strings.Contains(f.out, "skipped ("+tool+" not found)") {
			t.Errorf("without %s: %v, output %q; want a skip", tool, ok, f.out)
		}
	}
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, ".uf/config.yaml", "setup:\n  tools:\n    opencode:\n      method: skip\n", 0o644)
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if ok || !strings.Contains(f.out, "skipped (opencode is set to method: skip)") {
		t.Errorf("opted out: %v, output %q; want a skip", ok, f.out)
	}
	if len(f.calls) != 0 {
		t.Errorf("commands ran after opting out: %v", f.calls)
	}
}

func TestRefreshCustomizations_ToolErrors(t *testing.T) {
	tests := []struct {
		name string
		fail string
		out  string
		err  error
		want string
	}{
		{"version command fails", "specify --version", "", errors.New("boom"), "specify --version: boom"},
		{"version is unreadable", "openspec --version", "unknown", nil, "openspec --version printed no version"},
		{"stock generation fails", "openspec init", "details", errors.New("boom"), "generate stock files: openspec init"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, dir := newFakeTools(t), t.TempDir()
			ok, err := RefreshCustomizations(CustomizationOptions{
				TargetDir: dir, Stdout: io.Discard, shipped: f.shipped,
				LookPath: func(string) (string, error) { return "x", nil },
				ExecInDir: func(ctx context.Context, d string, env []string, name string, args ...string) ([]byte, error) {
					if strings.HasPrefix(name+" "+strings.Join(args, " "), tt.fail) {
						return []byte(tt.out), tt.err
					}
					return f.exec(ctx, d, env, name, args...)
				},
			})
			if err == nil {
				t.Fatalf("refresh = %v without an error, want %q", ok, tt.want)
			}
			if ok || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("refresh = %v, %v; want false and %q", ok, err, tt.want)
			}
		})
	}
}

func TestRefreshCustomizations_InvalidOpencodeConfig(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, "opencode.json", "{", 0o644)
	ok, err := f.refresh(dir, false)
	if err == nil || !strings.Contains(err.Error(), "parse opencode.json") {
		t.Errorf("error = %v, want a parse error", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want it to stop before the model", ok, f.modelRuns())
	}
}

func TestInstallFiles_RestoresOnFailure(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, "a", "old a", 0o600)
	writeTree(t, dir, "blocked", "a file, not a directory", 0o644)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("open root: %v", err)
	}
	defer func() { _ = root.Close() }()

	err = installFiles(root, []stagedFile{
		{path: "a", data: []byte("new a"), mode: 0o755},
		{path: "b", data: []byte("new b"), mode: 0o644},
		{path: "blocked/c", data: []byte("c"), mode: 0o644},
	})
	if err == nil {
		t.Fatal("installFiles succeeded, want an error")
	}
	if got := readTree(t, dir, "a"); got != "old a" {
		t.Errorf("a = %q, want it restored", got)
	}
	info, serr := os.Stat(filepath.Join(dir, "a"))
	if serr != nil {
		t.Fatalf("stat a: %v", serr)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode of a = %v, want 0600 restored", info.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(dir, "b")); !os.IsNotExist(err) {
		t.Errorf("b still exists (stat error %v), want it removed", err)
	}
}

func TestInstallFiles_StaysInsideTheRepo(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("open root: %v", err)
	}
	defer func() { _ = root.Close() }()
	if err := installFiles(root, []stagedFile{{path: "link/x", data: []byte("x"), mode: 0o644}}); err == nil {
		t.Error("wrote through a symlink that leaves the repo")
	}
	if _, err := os.Stat(filepath.Join(outside, "x")); err == nil {
		t.Error("a file was created outside the repo")
	}
}

func TestAcceptCustomizations_Refuses(t *testing.T) {
	if err := AcceptCustomizations(t.TempDir(), []string{planPath}); err == nil || !strings.Contains(err.Error(), "run uf init first") {
		t.Errorf("without a lock: %v, want it to ask for uf init", err)
	}
	_, dir := refreshedRepo(t)
	before := readTree(t, dir, CustomizationLockPath)
	if err := AcceptCustomizations(dir, []string{"README.md"}); err == nil || !strings.Contains(err.Error(), "README.md is not in") {
		t.Errorf("unknown file: %v, want it refused", err)
	}
	writeTree(t, dir, implementPath, goodText(planPath), 0o644)
	if err := AcceptCustomizations(dir, []string{planPath, implementPath}); err == nil || !strings.Contains(err.Error(), "cannot accept "+implementPath) {
		t.Errorf("broken rule: %v, want it refused", err)
	}
	if readTree(t, dir, CustomizationLockPath) != before {
		t.Error("a refused accept changed the lock")
	}
}

func TestInspectCustomizations_ReportsEachKindOfDrift(t *testing.T) {
	_, dir := refreshedRepo(t)
	if err := os.Remove(filepath.Join(dir, scriptPath)); err != nil {
		t.Fatalf("remove: %v", err)
	}
	writeTree(t, dir, implementPath, readTree(t, dir, implementPath)+goodText(planPath), 0o644)
	s := inspect(t, dir, "1.4.0", "1.15.0")
	if !slices.Equal(s.Edited, []string{implementPath, scriptPath}) {
		t.Errorf("edited = %v, want the changed and the deleted file", s.Edited)
	}
	if want := (VersionDrift{"OpenSpec", "1.14.1", "1.15.0"}); len(s.Behind) != 1 || s.Behind[0] != want {
		t.Errorf("behind = %v, want [%v]", s.Behind, want)
	}
	if want := (VersionDrift{"Speckit", "1.5.1", "1.4.0"}); len(s.Ahead) != 1 || s.Ahead[0] != want {
		t.Errorf("ahead = %v, want [%v]", s.Ahead, want)
	}
	want := []RuleProblem{
		{implementPath, "STOP HERE instructions", true},
		{implementPath, "spec-phase guardrails", true},
	}
	if !slices.Equal(s.RuleProblems, want) {
		t.Errorf("rule problems = %v, want %v", s.RuleProblems, want)
	}
}

func TestInspectCustomizations_EmptyRepo(t *testing.T) {
	if s := inspect(t, t.TempDir(), "1.0.0", "1.0.0"); s.Present || s.Lock != nil || len(s.RuleProblems) != 0 {
		t.Errorf("status = %+v, want nothing present", s)
	}
}

func TestInspectCustomizations_RejectsBadLock(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for name, tt := range map[string]struct{ lock, want string }{
		"merge conflict": {"<<<<<<< HEAD", "parse .uf/init.lock.json"},
		"newer schema":   {`{"schema_version":2}`, "schema_version 2"},
		"escaping path":  {`{"schema_version":1,"files":{"../x":{"sha256":"` + hash + `"}}}`, "outside the repo"},
		"bad hash":       {`{"schema_version":1,"files":{"x":{"sha256":"zz"}}}`, "invalid sha256"},
	} {
		dir := t.TempDir()
		writeTree(t, dir, CustomizationLockPath, tt.lock, 0o644)
		s, err := InspectCustomizations(dir, "", "")
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want one with %q", name, err, tt.want)
		}
		if s != nil {
			t.Errorf("%s: status = %+v, want none", name, s)
		}
	}
}

// The rules restate text from /uf.init, so each phrase must occur there.
func TestCustomizationRules_MatchTheInstructions(t *testing.T) {
	prompt, hash, err := customizationInstructions()
	if err != nil {
		t.Fatalf("read instructions: %v", err)
	}
	if hash != sha256Hex(prompt) {
		t.Errorf("hash = %s, want the hash of the instructions", hash)
	}
	text := normalizeRuleText(string(prompt))
	for _, rule := range customizationRules() {
		for _, phrase := range rule.phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("rule %q: /uf.init does not contain %q", rule.name, phrase)
			}
		}
		for _, file := range rule.files {
			if name := strings.TrimPrefix(strings.TrimPrefix(file, commandsPrefix), skillsPrefix); !strings.Contains(string(prompt), name) {
				t.Errorf("rule %q: /uf.init does not mention %s", rule.name, name)
			}
		}
	}
}

func TestCheckRules_StopHereComesAfterTheSteps(t *testing.T) {
	const stop = "**STOP HERE. Do NOT proceed to implementation.**\n\nThe steps above are the whole job. The user runs a\ncommand when they are ready to implement.\n\n"
	const steps, guardrails = "1. First step\n\n", "## Guardrails\n"
	for name, tt := range map[string]struct {
		content string
		want    bool
	}{
		"after the steps":  {"## Outline\n\n" + steps + stop + guardrails, false},
		"before the steps": {"## Outline\n\n" + stop + steps + guardrails, true},
	} {
		problems := checkRules(map[string][]byte{planPath: []byte(tt.content)})
		if got := slices.Contains(problems, RuleProblem{File: planPath, Rule: "STOP HERE instructions"}); got != tt.want {
			t.Errorf("%s: reported = %v, want %v", name, got, tt.want)
		}
	}
}

func TestCheckStockKept_AllowsInsertionsAndIndentation(t *testing.T) {
	stock := []byte("---\na: 1\n---\n1. One\n   detail\n\n2. Two\n")
	for name, tt := range map[string]struct {
		got  string
		want string
	}{
		"insertion":        {"---\na: 1\n---\n<protect>\n1. One\n    detail\n1a. New\n2. Two\n</protect>\n", ""},
		"reordered":        {"---\na: 1\n---\n2. Two\n1. One\n   detail\n", `"2. Two"`},
		"reworded":         {"---\na: 1\n---\n1. One\n   details\n2. Two\n", `"detail"`},
		"frontmatter gone": {"1. One\n   detail\n2. Two\n", "frontmatter"},
	} {
		err := checkStockKept(stock, []byte(tt.got))
		if tt.want == "" && err != nil {
			t.Errorf("%s: %v, want nil", name, err)
		}
		if tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%s: %v, want an error with %s", name, err, tt.want)
		}
	}
}

func TestCompareToolVersions_IsNumeric(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want int
	}{{"1.10.0", "1.9.9", 1}, {"1.2.3", "1.2.3", 0}, {"0.9.4", "1.0.0", -1}, {"1.0.0", "", 1}, {"1.5.1-beta", "1.5.1", 0}, {"1.5.2rc1", "1.5.1", 1}} {
		if got := compareToolVersions(tt.a, tt.b); got != tt.want {
			t.Errorf("compareToolVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestParseToolVersion(t *testing.T) {
	for output, want := range map[string]string{
		"specify 1.5.1\n":              "1.5.1",
		"\x1b[32m1.5.1\x1b[0m":         "1.5.1",
		"v1.5.1, built today":          "1.5.1",
		"Version 1.5.1.":               "1.5.1",
		"1.5.1-beta":                   "1.5.1-beta",
		"1.5.1-rc.1+build5 (linux)":    "1.5.1-rc.1+build5",
		"specify 1.5.1rc1":             "1.5.1rc1",
		"specify 1.5.1.dev0":           "1.5.1.dev0",
		"specify, version unknown 1.5": "",
	} {
		if got := ParseToolVersion(output); got != want {
			t.Errorf("ParseToolVersion(%q) = %q, want %q", output, got, want)
		}
	}
}

func TestExecInDir_PassesDirAndEnv(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve temp dir: %v", err)
	}
	// env, not a shell: a shell would reset PWD and hide a stale one.
	out, err := execInDir(t.Context(), dir, []string{"UF_TEST=yes"}, "env")
	if err != nil {
		t.Fatalf("execInDir: %v", err)
	}
	lines := strings.Split(string(out), "\n")
	for _, want := range []string{"PWD=" + dir, "UF_TEST=yes"} {
		if !slices.Contains(lines, want) {
			t.Errorf("environment lacks %s", want)
		}
	}
}
