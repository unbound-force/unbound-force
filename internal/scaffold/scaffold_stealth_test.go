package scaffold

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// stealthGitFake simulates the git commands that stealth mode issues. It
// lets tests inject a specific working-tree/index view without a real git
// binary, while ReadFile/WriteFile remain the real os functions.
type stealthGitFake struct {
	insideWorkTree string
	insideErr      error
	excludePath    string
	tracked        []string
	others         []string
	statusOut      string
	ref            string
	commit         string
	staged         []string
	restoreCalls   [][]string
}

func (g *stealthGitFake) exec(name string, args ...string) ([]byte, error) {
	cmd := name + " " + strings.Join(args, " ")
	switch cmd {
	case "git rev-parse --is-inside-work-tree":
		return []byte(g.insideWorkTree), g.insideErr
	case "git rev-parse --git-path info/exclude":
		return []byte(g.excludePath), nil
	case "git ls-files":
		return []byte(strings.Join(g.tracked, "\n")), nil
	case "git ls-files -s -z":
		var sb strings.Builder
		for _, p := range g.tracked {
			sb.WriteString("100644 deadbeef 0\t" + p + "\x00")
		}
		return []byte(sb.String()), nil
	case "git ls-files --others --exclude-standard -z":
		return []byte(strings.Join(g.others, "\x00")), nil
	case "git status --porcelain":
		return []byte(g.statusOut), nil
	case "git rev-parse --abbrev-ref HEAD":
		return []byte(g.ref), nil
	case "git rev-parse HEAD":
		return []byte(g.commit), nil
	case "git diff --cached --name-only -z":
		return []byte(strings.Join(g.staged, "\x00")), nil
	}
	if strings.HasPrefix(cmd, "git restore --staged") {
		g.restoreCalls = append(g.restoreCalls, args)
		return nil, nil
	}
	if strings.HasPrefix(cmd, "git") {
		return nil, fmt.Errorf("unexpected git command: %q", cmd)
	}
	return nil, nil
}

func newStealthGitFake() *stealthGitFake {
	return &stealthGitFake{
		insideWorkTree: "true",
		excludePath:    ".git/info/exclude",
		ref:            "opsx/test",
		commit:         "deadbeef",
	}
}

// newStealthOpts builds Options with the fake git ExecCmd and real os
// ReadFile/WriteFile/LookPath, targeting dir. Sub-tools except review
// plugins are reported unavailable so initSubTools only writes
// opencode.json + .uf/dcp.jsonc.
func newStealthOpts(dir string, g *stealthGitFake, stdout *bytes.Buffer) Options {
	return Options{
		TargetDir: dir,
		Stealth:   true,
		Version:   "1.2.3-test",
		Stdout:    stdout,
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
		LookPath:  stealthLookPath,
	}
}

// initGitDir creates dir/.git/info so writeGitInfoExclude has a writable
// parent directory for unit tests that fake git.
func initGitDir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".git", "info"), 0o755); err != nil {
		t.Fatalf("mkdir .git/info: %v", err)
	}
}

// writeFile writes content to path with the given mode, creating parents.
func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestEscapeExcludePattern(t *testing.T) {
	cases := []struct{ in, want string }{
		{"#comment", "\\#comment"},
		{"!negate", "\\!negate"},
		{".opencode/", ".opencode/"},
		{"normal/path", "normal/path"},
		{"a*b", "a\\*b"},
		{"a?b", "a\\?b"},
		{"a[b", "a\\[b"},
		{"a\\b", "a\\\\b"},
	}
	for _, c := range cases {
		if got := escapeExcludePattern(c.in); got != c.want {
			t.Errorf("escapeExcludePattern(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// stealthLookPath is exec.LookPath with the sub-tools uf init
// initializes (dewey, specify, openspec, replicator, gaze) reported
// missing, so the stealth tests never run them: they write into
// TargetDir (dewey appends to .gitignore), which is not what these
// tests check. Review plugin activation still finds node and npm.
func stealthLookPath(name string) (string, error) {
	if name == "dewey" {
		return "", fmt.Errorf("executable %q hidden from stealth tests", name)
	}
	for _, tool := range simpleTools {
		if name == tool.name {
			return "", fmt.Errorf("executable %q hidden from stealth tests", name)
		}
	}
	return exec.LookPath(name)
}

// deweyIgnoreLines are the paths real `dewey init` appends to the
// .gitignore of the directory it runs in.
const deweyIgnoreLines = ".uf/dewey/graph.db\n.uf/dewey/graph.db-shm\n" +
	".uf/dewey/graph.db-wal\n.uf/dewey/dewey.log\n.uf/dewey/dewey.lock\n"

// fakeDewey stands in for an installed dewey: LookPath finds it (the
// other sub-tools stay hidden), and execInDir plays `dewey init` the way
// the real tool does, creating .uf/dewey/ and appending deweyIgnoreLines
// to an existing .gitignore in the directory the command runs in.
// Other commands run for real, as in the other stealth tests.
type fakeDewey struct {
	initDirs []string
}

func (f *fakeDewey) lookPath(name string) (string, error) {
	if name == "dewey" {
		return "/fake/bin/dewey", nil
	}
	return stealthLookPath(name)
}

func (f *fakeDewey) execInDir(dir, name string, args ...string) ([]byte, error) {
	switch {
	case name == "dewey" && len(args) > 0 && args[0] == "init":
		f.initDirs = append(f.initDirs, dir)
		if err := os.MkdirAll(filepath.Join(dir, ".uf", "dewey"), 0o755); err != nil {
			return nil, err
		}
		gi := filepath.Join(dir, ".gitignore")
		if _, err := os.Stat(gi); err == nil {
			fh, err := os.OpenFile(gi, os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				return nil, err
			}
			defer func() { _ = fh.Close() }()
			if _, err := fh.WriteString(deweyIgnoreLines); err != nil {
				return nil, err
			}
		}
		return nil, nil
	case name == "dewey":
		return nil, nil
	case name == "git":
		return nil, errors.New("no remote")
	}
	return defaultExecCmdInDir(dir, name, args...)
}

// TestStealthInit_RevertsDeweyGitignoreEdit pins that stealth init runs
// dewey init in the target yet leaves the target's .gitignore as it was,
// whether git tracks the file or not, while normal init keeps dewey's
// entries.
func TestStealthInit_RevertsDeweyGitignoreEdit(t *testing.T) {
	cases := []struct {
		name    string
		stealth bool
		tracked bool
	}{
		{"stealth tracked", true, true},
		{"stealth untracked", true, false},
		{"normal", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			initGitDir(t, dir)
			const before = "existing-ignore\n"
			writeFile(t, filepath.Join(dir, ".gitignore"), before, 0o644)

			g := newStealthGitFake()
			if c.tracked {
				g.tracked = []string{".gitignore"}
			} else {
				g.others = []string{".gitignore"}
			}
			d := &fakeDewey{}
			var buf bytes.Buffer
			opts := Options{
				TargetDir:    dir,
				Stealth:      c.stealth,
				Version:      "1.2.3-test",
				Stdout:       &buf,
				ExecCmd:      g.exec,
				ExecCmdInDir: d.execInDir,
				ReadFile:     os.ReadFile,
				WriteFile:    os.WriteFile,
				LookPath:     d.lookPath,
				RuntimeProbe: stubRuntimeProbeV1,
			}
			if _, err := Run(opts); err != nil {
				t.Fatalf("Run() error: %v\n%s", err, buf.String())
			}

			if len(d.initDirs) != 1 || d.initDirs[0] != dir {
				t.Fatalf("dewey init ran in %v, want once in %s", d.initDirs, dir)
			}
			gi, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
			if err != nil {
				t.Fatalf("read .gitignore: %v", err)
			}
			if c.stealth {
				if string(gi) != before {
					t.Errorf("stealth init left dewey's .gitignore edit:\n%s", gi)
				}
				return
			}
			if !strings.Contains(string(gi), deweyIgnoreLines) {
				t.Errorf("normal init dropped dewey's .gitignore entries:\n%s", gi)
			}
		})
	}
}

// TestSnapshotUntrackedGitignore covers the snapshot's skip and error
// paths: an already-snapshotted (tracked) file, a missing file, a
// non-regular file, an unreadable file and an unstattable target.
func TestSnapshotUntrackedGitignore(t *testing.T) {
	t.Run("tracked entry kept", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, ".gitignore"), "on disk\n", 0o644)
		snap := map[string]trackedFileState{".gitignore": {mode: 0o644, bytes: []byte("tracked\n")}}
		if err := snapshotUntrackedGitignore(&Options{TargetDir: dir}, snap); err != nil {
			t.Fatalf("error: %v", err)
		}
		if got := string(snap[".gitignore"].bytes); got != "tracked\n" {
			t.Errorf("tracked snapshot overwritten: %q", got)
		}
	})
	t.Run("missing", func(t *testing.T) {
		snap := map[string]trackedFileState{}
		if err := snapshotUntrackedGitignore(&Options{TargetDir: t.TempDir()}, snap); err != nil {
			t.Fatalf("error: %v", err)
		}
		if len(snap) != 0 {
			t.Errorf("snapshot = %v, want empty", snap)
		}
	})
	t.Run("directory skipped", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, ".gitignore"), 0o755); err != nil {
			t.Fatal(err)
		}
		snap := map[string]trackedFileState{}
		if err := snapshotUntrackedGitignore(&Options{TargetDir: dir}, snap); err != nil {
			t.Fatalf("error: %v", err)
		}
		if len(snap) != 0 {
			t.Errorf("snapshot = %v, want empty", snap)
		}
	})
	t.Run("untracked captured", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, ".gitignore"), "mine\n", 0o600)
		snap := map[string]trackedFileState{}
		if err := snapshotUntrackedGitignore(&Options{TargetDir: dir}, snap); err != nil {
			t.Fatalf("error: %v", err)
		}
		st, ok := snap[".gitignore"]
		if !ok || string(st.bytes) != "mine\n" || st.mode.Perm() != 0o600 {
			t.Errorf("snapshot = %+v, want mine\\n with mode 0600", st)
		}
	})
	t.Run("unreadable", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads mode-000 files")
		}
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, ".gitignore"), "x\n", 0o000)
		if err := snapshotUntrackedGitignore(&Options{TargetDir: dir}, map[string]trackedFileState{}); err == nil {
			t.Error("want read error for mode-000 .gitignore")
		}
	})
	t.Run("target is a file", func(t *testing.T) {
		f := filepath.Join(t.TempDir(), "file")
		writeFile(t, f, "", 0o644)
		if err := snapshotUntrackedGitignore(&Options{TargetDir: f}, map[string]trackedFileState{}); err == nil {
			t.Error("want stat error when TargetDir is a file")
		}
	})
}

// TestStealthInit_LeavesTrackedFilesUnmodified is task 3.1.
func TestStealthInit_LeavesTrackedFilesUnmodified(t *testing.T) {
	cases := []struct {
		name    string
		stealth bool
		wantMod bool
	}{
		{"stealth", true, false},
		{"normal", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			initGitDir(t, dir)
			writeFile(t, filepath.Join(dir, ".gitignore"), "existing-ignore\n", 0o644)
			writeFile(t, filepath.Join(dir, "AGENTS.md"), "# AGENTS\n", 0o644)

			var buf bytes.Buffer
			g := newStealthGitFake()
			opts := Options{
				TargetDir: dir,
				Stealth:   c.stealth,
				Version:   "1.2.3-test",
				Stdout:    &buf,
				ExecCmd:   g.exec,
				ReadFile:  os.ReadFile,
				WriteFile: os.WriteFile,
				LookPath:  stealthLookPath,
			}
			if _, err := Run(opts); err != nil {
				t.Fatalf("Run() error: %v", err)
			}

			gi, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
			if err != nil {
				t.Fatalf("read .gitignore: %v", err)
			}
			ag, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
			if err != nil {
				t.Fatalf("read AGENTS.md: %v", err)
			}
			giMod := strings.Contains(string(gi), gitignoreMarker)
			agMod := strings.Contains(string(ag), agentsmdPackMarker)
			if c.wantMod {
				if !giMod {
					t.Errorf("normal mode: .gitignore missing UF block:\n%s", gi)
				}
				if !agMod {
					t.Errorf("normal mode: AGENTS.md missing pack section:\n%s", ag)
				}
			} else {
				if string(gi) != "existing-ignore\n" {
					t.Errorf("stealth mode modified .gitignore:\n%s", gi)
				}
				if string(ag) != "# AGENTS\n" {
					t.Errorf("stealth mode modified AGENTS.md:\n%s", ag)
				}
			}
		})
	}
}

// TestWriteGitInfoExclude_IdempotentAndEscaped is task 3.2.
func TestWriteGitInfoExclude_IdempotentAndEscaped(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	g := newStealthGitFake()
	opts := &Options{
		TargetDir: dir,
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
	}

	sr := writeGitInfoExclude(opts, nil)
	if sr.err != nil {
		t.Fatalf("writeGitInfoExclude() error: %v", sr.err)
	}

	p := filepath.Join(dir, ".git", "info", "exclude")
	first, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read exclude: %v", err)
	}
	if !strings.Contains(string(first), stealthExcludeMarker) {
		t.Errorf("exclude missing marker:\n%s", first)
	}
	for _, path := range stealthExcludePaths {
		if !strings.Contains(string(first), escapeExcludePattern(path)+"\n") {
			t.Errorf("exclude missing canonical path %q:\n%s", path, first)
		}
	}

	// Second write must not duplicate entries.
	if sr := writeGitInfoExclude(opts, nil); sr.err != nil {
		t.Fatalf("second write error: %v", sr.err)
	}
	second, _ := os.ReadFile(p)
	if strings.Count(string(second), stealthExcludeMarker) != 1 {
		t.Errorf("marker duplicated:\n%s", second)
	}
	for _, path := range stealthExcludePaths {
		if strings.Count(string(second), escapeExcludePattern(path)+"\n") != 1 {
			t.Errorf("path %q duplicated:\n%s", path, second)
		}
	}

	// The tracked .gitignore gains no new entry.
	writeFile(t, filepath.Join(dir, ".gitignore"), "existing\n", 0o644)
	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(gi) != "existing\n" {
		t.Errorf(".gitignore modified by exclude write:\n%s", gi)
	}
}

// TestRestoreTrackedFiles_PreservesModeAndSymlink is task 3.3. It fakes
// only ExecCmd; ReadFile/WriteFile remain the real os functions so the
// assertions observe the real on-disk bytes and modes.
func TestRestoreTrackedFiles_PreservesModeAndSymlink(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".gitignore"), "keep\n", 0o600)
	target := filepath.Join(dir, "target.txt")
	writeFile(t, target, "link-me", 0o644)
	link := filepath.Join(dir, "link")
	if err := os.Symlink("target.txt", link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	g := newStealthGitFake()
	g.tracked = []string{".gitignore", "link"}
	opts := &Options{
		TargetDir: dir,
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
	}

	snap, err := snapshotTrackedFiles(opts)
	if err != nil {
		t.Fatalf("snapshotTrackedFiles() error: %v", err)
	}

	// Simulate a sub-tool modifying bytes and mode of .gitignore, and
	// replacing the symlink with a regular file.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("modified\n"), 0o644); err != nil {
		t.Fatalf("modify .gitignore: %v", err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatalf("remove symlink: %v", err)
	}
	writeFile(t, link, "not-a-link", 0o644)

	restored, _ := restoreTrackedFiles(opts, snap)
	if len(restored) != 2 {
		t.Errorf("expected 2 restored paths, got %v", restored)
	}

	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(gi) != "keep\n" {
		t.Errorf(".gitignore bytes not restored: %q", gi)
	}
	fi, err := os.Lstat(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("lstat .gitignore: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf(".gitignore mode = %v, want 0600", fi.Mode().Perm())
	}

	lf, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("lstat link: %v", err)
	}
	if lf.Mode()&os.ModeSymlink == 0 {
		t.Errorf("link not restored as symlink")
	}
	if got, err := os.Readlink(link); err != nil || got != "target.txt" {
		t.Errorf("link target = %q, err %v; want target.txt", got, err)
	}
}

// TestNormalInit_Regression is task 3.4.
func TestNormalInit_Regression(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	var buf bytes.Buffer
	g := newStealthGitFake()
	opts := Options{
		TargetDir: dir,
		Stealth:   false,
		Version:   "1.2.3-test",
		Stdout:    &buf,
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
		LookPath:  stealthLookPath,
	}
	if _, err := Run(opts); err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	gi, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	if !strings.Contains(string(gi), gitignoreMarker) {
		t.Errorf("normal init did not write UF ignore block:\n%s", gi)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode")); os.IsNotExist(err) {
		t.Errorf("normal init did not scaffold .opencode/")
	}
}

// TestStealthCheck_ReportsCleanliness is task 3.5.
func TestStealthCheck_ReportsCleanliness(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		dir := t.TempDir()
		initGitDir(t, dir)
		writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), stealthExcludeMarker+"\n.opencode/\n", 0o644)
		g := newStealthGitFake()
		var buf bytes.Buffer
		opts := &Options{TargetDir: dir, Version: "9.9.9", Stdout: &buf, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if err := runStealthCheck(opts); err != nil {
			t.Fatalf("runStealthCheck() error: %v", err)
		}
		var rep stealthCheckReport
		if err := json.Unmarshal(buf.Bytes(), &rep); err != nil {
			t.Fatalf("unmarshal report: %v\n%s", err, buf.String())
		}
		if !rep.Clean {
			t.Errorf("expected clean, got %+v", rep)
		}
		if rep.Tool != "unbound-force" || rep.Version != "9.9.9" || rep.Timestamp == "" {
			t.Errorf("missing provenance fields: %+v", rep)
		}
		if rep.Ref != "opsx/test" || rep.Commit != "deadbeef" {
			t.Errorf("missing git provenance (ref/commit): %+v", rep)
		}
	})

	t.Run("dirty", func(t *testing.T) {
		dir := t.TempDir()
		initGitDir(t, dir)
		writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), stealthExcludeMarker+"\n.opencode/\n", 0o644)
		g := newStealthGitFake()
		g.others = []string{".opencode/foo.md"}
		var buf bytes.Buffer
		opts := &Options{TargetDir: dir, Version: "9.9.9", Stdout: &buf, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if err := runStealthCheck(opts); err == nil {
			t.Fatal("expected non-nil error for dirty tree")
		}
		var rep stealthCheckReport
		if err := json.Unmarshal(buf.Bytes(), &rep); err != nil {
			t.Fatalf("unmarshal report: %v\n%s", err, buf.String())
		}
		if rep.Clean {
			t.Errorf("expected not clean")
		}
	})

	t.Run("missing marker", func(t *testing.T) {
		dir := t.TempDir()
		initGitDir(t, dir)
		g := newStealthGitFake()
		var buf bytes.Buffer
		opts := &Options{TargetDir: dir, Version: "9.9.9", Stdout: &buf, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if err := runStealthCheck(opts); err == nil {
			t.Fatal("expected non-nil error for missing marker")
		}
	})

	t.Run("check without stealth", func(t *testing.T) {
		dir := t.TempDir()
		var buf bytes.Buffer
		_, err := Run(Options{TargetDir: dir, Check: true, Stealth: false, Stdout: &buf})
		if err == nil || !strings.Contains(err.Error(), "--check requires --stealth") {
			t.Fatalf("expected --check requires --stealth error, got %v", err)
		}
	})
}

// gitRunReal runs a real git command in dir for integration tests.
func gitRunReal(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// initRealGitRepo initializes a git repo with an initial commit and chdirs
// into it so the scaffold's default ExecCmd (which runs in-process cwd)
// targets the repo.
func initRealGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitRunReal(t, dir, "init", "-q")
	writeFile(t, filepath.Join(dir, "README.md"), "# readme\n", 0o644)
	gitRunReal(t, dir, "add", "README.md")
	gitRunReal(t, dir, "commit", "-q", "-m", "init")
	t.Chdir(dir)
	return dir
}

// realStealthOpts builds Options for integration tests using the real git
// binary (default ExecCmd) but disabling sub-tools via LookPath.
func realStealthOpts(dir string, stdout *bytes.Buffer, extra ...func(*Options)) Options {
	opts := Options{
		TargetDir: dir,
		Stealth:   true,
		Version:   "1.2.3-test",
		Stdout:    stdout,
		LookPath:  stealthLookPath,
	}
	for _, fn := range extra {
		fn(&opts)
	}
	return opts
}

// TestStealthInit_Integration_GitStatusClean is task 3.6.
func TestStealthInit_Integration_GitStatusClean(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := initRealGitRepo(t)
	writeFile(t, filepath.Join(dir, ".gitignore"), "existing\n", 0o644)
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "# AGENTS\n", 0o644)
	gitRunReal(t, dir, "add", ".gitignore", "AGENTS.md")
	gitRunReal(t, dir, "commit", "-q", "-m", "track files")

	var buf bytes.Buffer
	if _, err := Run(realStealthOpts(dir, &buf)); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	porcelain := gitRunReal(t, dir, "status", "--porcelain")
	if strings.TrimSpace(porcelain) != "" {
		t.Errorf("expected clean tree, got:\n%s", porcelain)
	}
	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(gi) != "existing\n" {
		t.Errorf(".gitignore modified:\n%s", gi)
	}
}

// TestStealthInit_NonGitDirErrors is task 3.7 (integration half).
func TestStealthInit_NonGitDirErrors(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	var buf bytes.Buffer
	_, err := Run(realStealthOpts(dir, &buf))
	if err == nil || !strings.Contains(err.Error(), "git repository") {
		t.Fatalf("expected git-requirement error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode")); !os.IsNotExist(err) {
		t.Errorf("expected no scaffolded files, but .opencode exists")
	}
}

// TestStealthInit_GitNotInstalled is task 3.7 (unit half, git not found).
func TestStealthInit_GitNotInstalled(t *testing.T) {
	dir := t.TempDir()
	g := newStealthGitFake()
	g.insideErr = &exec.Error{Name: "git", Err: errors.New("executable file not found in $PATH")}
	var buf bytes.Buffer
	_, err := Run(newStealthOpts(dir, g, &buf))
	if err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("expected git-not-installed error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode")); !os.IsNotExist(err) {
		t.Errorf("expected no scaffolded files, but .opencode exists")
	}
}

// TestStealthInit_RollbackOnFailure is task 3.8.
func TestStealthInit_RollbackOnFailure(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	// Pre-existing marker-delimited exclusion block that must survive.
	priorExclude := "# prior block\nprior/path\n"
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), priorExclude, 0o644)
	writeFile(t, filepath.Join(dir, ".gitignore"), "tracked\n", 0o644)
	writeFile(t, filepath.Join(dir, "preexisting.txt"), "pre\n", 0o644)

	g := newStealthGitFake()
	g.tracked = []string{".gitignore", "preexisting.txt"}
	g.staged = []string{"preexisting.txt"} // pre-existing staged change

	opts := &Options{
		TargetDir: dir,
		Stealth:   true,
		Version:   "1.2.3-test",
		Stdout:    &bytes.Buffer{},
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
		LookPath:  stealthLookPath,
	}

	ctx, err := beginStealth(opts)
	if err != nil {
		t.Fatalf("beginStealth() error: %v", err)
	}

	// Snapshot tracked files (Run() does this between beginStealth and
	// initSubTools; the test reproduces that step before simulating a
	// sub-tool mutation).
	snap, err := snapshotTrackedFiles(opts)
	if err != nil {
		t.Fatalf("snapshotTrackedFiles() error: %v", err)
	}
	ctx.snapshot = snap
	ctx.didSnapshot = true

	// Simulate a sub-tool: modify .gitignore, stage a new file, and scaffold
	// a canonical directory that rollback must remove.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("sub-tool edit\n"), 0o644); err != nil {
		t.Fatalf("sub-tool write: %v", err)
	}
	writeFile(t, filepath.Join(dir, "newfile.txt"), "new\n", 0o644)
	writeFile(t, filepath.Join(dir, ".opencode", "agents", "x.md"), "agent\n", 0o644)
	g.staged = append(g.staged, "newfile.txt")

	if err := ctx.rollback(opts); err != nil {
		t.Fatalf("rollback() error: %v", err)
	}

	// .gitignore restored.
	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(gi) != "tracked\n" {
		t.Errorf(".gitignore not restored: %q", gi)
	}
	// Scaffolded files removed (failure atomicity).
	if _, err := os.Stat(filepath.Join(dir, ".opencode")); !os.IsNotExist(err) {
		t.Errorf("expected scaffolded .opencode to be removed, got err=%v", err)
	}
	// Pre-existing exclusion block survived (current invocation's block removed).
	ex, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if string(ex) != priorExclude {
		t.Errorf("exclude not restored to prior state: %q", ex)
	}
	// Un-staging: newfile.txt was staged during init, preexisting.txt survives.
	if len(g.restoreCalls) == 0 {
		t.Fatalf("expected restore --staged to be called during rollback")
	}
	joined := strings.Join(g.restoreCalls[0], " ")
	if !strings.Contains(joined, "newfile.txt") {
		t.Errorf("expected newfile.txt to be un-staged via rollback, got args: %v", g.restoreCalls[0])
	}
	if strings.Contains(joined, "preexisting.txt") {
		t.Errorf("pre-existing staged file should NOT be un-staged, got args: %v", g.restoreCalls[0])
	}
}

// TestStealthInit_RollbackPreExistingCanonicalDir is task 3.8 (failure
// atomicity): rollback removes scaffolded files written INTO a pre-existing
// canonical directory while preserving the user's pre-existing files.
func TestStealthInit_RollbackPreExistingCanonicalDir(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	writeFile(t, filepath.Join(dir, ".opencode", "custom-agent.md"), "user\n", 0o644)

	g := newStealthGitFake()
	g.tracked = nil
	g.others = []string{".opencode/custom-agent.md"}

	opts := &Options{
		TargetDir: dir,
		Stealth:   true,
		Version:   "1.2.3-test",
		Stdout:    &bytes.Buffer{},
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
		LookPath:  stealthLookPath,
	}

	ctx, err := beginStealth(opts)
	if err != nil {
		t.Fatalf("beginStealth() error: %v", err)
	}

	// Simulate a sub-tool writing a new file into the pre-existing .opencode/
	// directory, then a later sub-tool failure.
	writeFile(t, filepath.Join(dir, ".opencode", "agents", "new.md"), "agent\n", 0o644)
	g.others = []string{".opencode/custom-agent.md", ".opencode/agents/new.md"}

	if err := ctx.rollback(opts); err != nil {
		t.Fatalf("rollback() error: %v", err)
	}

	// The user's pre-existing file survives.
	if _, err := os.Stat(filepath.Join(dir, ".opencode", "custom-agent.md")); err != nil {
		t.Errorf("pre-existing custom-agent.md should survive, got err=%v", err)
	}
	// The scaffolded file inside the pre-existing dir is removed.
	if _, err := os.Stat(filepath.Join(dir, ".opencode", "agents", "new.md")); !os.IsNotExist(err) {
		t.Errorf("scaffolded agents/new.md should be removed, got err=%v", err)
	}
}

// TestUnstageNewlyStaged is part of task 3.8's index-restore assertion.
func TestUnstageNewlyStaged(t *testing.T) {
	g := newStealthGitFake()
	g.staged = []string{"preexisting.txt", "newfile.txt"}
	opts := &Options{TargetDir: t.TempDir(), ExecCmd: g.exec}
	if err := unstageNewlyStaged(opts, []string{"preexisting.txt"}); err != nil {
		t.Fatalf("unstageNewlyStaged: %v", err)
	}

	if len(g.restoreCalls) == 0 {
		t.Fatalf("expected restore --staged to be called")
	}
	joined := strings.Join(g.restoreCalls[0], " ")
	if !strings.Contains(joined, "newfile.txt") {
		t.Errorf("expected newfile.txt to be un-staged, got args: %v", g.restoreCalls[0])
	}
	if strings.Contains(joined, "preexisting.txt") {
		t.Errorf("pre-existing staged file should NOT be un-staged, got args: %v", g.restoreCalls[0])
	}
}

// TestStealthInit_RollbackFailure_ReportsResidual asserts a failing rollback
// step surfaces a clear error naming the residual dirty path (task 3.8).
func TestStealthInit_RollbackFailure_ReportsResidual(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), "# prior\n", 0o644)
	writeFile(t, filepath.Join(dir, ".gitignore"), "tracked\n", 0o644)

	g := newStealthGitFake()
	g.tracked = []string{".gitignore"}

	opts := &Options{
		TargetDir: dir,
		Stealth:   true,
		Version:   "1.2.3-test",
		Stdout:    &bytes.Buffer{},
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
		LookPath:  stealthLookPath,
	}

	ctx, err := beginStealth(opts)
	if err != nil {
		t.Fatalf("beginStealth() error: %v", err)
	}
	snap, err := snapshotTrackedFiles(opts)
	if err != nil {
		t.Fatalf("snapshotTrackedFiles() error: %v", err)
	}
	ctx.snapshot = snap
	ctx.didSnapshot = true

	// Make the exclusion restore fail so rollback must report a residual path.
	opts.WriteFile = func(string, []byte, os.FileMode) error { return errors.New("injected write failure") }
	if err := ctx.rollback(opts); err == nil {
		t.Fatal("expected rollback to report a residual dirty path")
	} else if !strings.Contains(err.Error(), "rollback incomplete") {
		t.Fatalf("expected 'rollback incomplete' error, got: %v", err)
	}
}

// TestStealthInit_Integration_RollbackOnMidRunFailure drives a real mid-Run
// failure (snapshot error) through Run() and asserts the deferred rollback
// leaves a clean tree and a non-nil error (task 3.8 integration half).
func TestStealthInit_Integration_RollbackOnMidRunFailure(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := initRealGitRepo(t)
	writeFile(t, filepath.Join(dir, ".gitignore"), "existing\n", 0o644)
	gitRunReal(t, dir, "add", ".gitignore")
	gitRunReal(t, dir, "commit", "-q", "-m", "track")

	var buf bytes.Buffer
	opts := realStealthOpts(dir, &buf, func(o *Options) {
		o.ExecCmd = func(name string, args ...string) ([]byte, error) {
			if name == "git" && len(args) >= 2 && args[0] == "ls-files" && args[1] == "-s" {
				return nil, errors.New("injected snapshot failure")
			}
			cmd := exec.Command(name, args...)
			return cmd.CombinedOutput()
		}
	})
	if _, err := Run(opts); err == nil {
		t.Fatal("expected mid-run failure error")
	}
	porcelain := gitRunReal(t, dir, "status", "--porcelain")
	if strings.TrimSpace(porcelain) != "" {
		t.Errorf("expected clean tree after rollback, got:\n%s", porcelain)
	}
	gi, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(gi) != "existing\n" {
		t.Errorf(".gitignore not restored:\n%s", gi)
	}
}

// TestStealthInit_RunLevelCheck_WritesNothing drives the Run() Check branch
// (Check && Stealth) and asserts it writes no files (task 3.5).
func TestStealthInit_RunLevelCheck_WritesNothing(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), stealthExcludeMarker+"\n.opencode/\n", 0o644)
	g := newStealthGitFake()
	var buf bytes.Buffer
	opts := newStealthOpts(dir, g, &buf)
	opts.Check = true
	if _, err := Run(opts); err != nil {
		t.Fatalf("Run(check) error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode")); !os.IsNotExist(err) {
		t.Errorf("expected no scaffolded files, but .opencode exists")
	}
	var rep stealthCheckReport
	if err := json.Unmarshal(buf.Bytes(), &rep); err != nil {
		t.Fatalf("unmarshal report: %v\n%s", err, buf.String())
	}
	if !rep.Clean {
		t.Errorf("expected clean report, got %+v", rep)
	}
}

// TestStealthInit_PipelineOperability is task 3.9.
func TestStealthInit_PipelineOperability(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	g := newStealthGitFake()
	var buf bytes.Buffer
	if _, err := Run(newStealthOpts(dir, g, &buf)); err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	for _, rel := range []string{
		".opencode/agents/cobalt-crush-dev.md",
		"openspec",
		".specify",
	} {
		p := filepath.Join(dir, rel)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Errorf("expected %s to be present and readable", rel)
		}
	}
}

// TestStealthInit_RefusesTrackedScaffoldPaths is task 3.10.
func TestStealthInit_RefusesTrackedScaffoldPaths(t *testing.T) {
	for _, force := range []bool{false, true} {
		t.Run(fmt.Sprintf("force=%v", force), func(t *testing.T) {
			dir := t.TempDir()
			initGitDir(t, dir)
			g := newStealthGitFake()
			g.tracked = []string{"opencode.json", "README.md"}
			var buf bytes.Buffer
			opts := newStealthOpts(dir, g, &buf)
			opts.Force = force
			_, err := Run(opts)
			if err == nil || !strings.Contains(err.Error(), "opencode.json") {
				t.Fatalf("expected refusal naming opencode.json, got %v", err)
			}
			if _, statErr := os.Stat(filepath.Join(dir, ".opencode")); !os.IsNotExist(statErr) {
				t.Errorf("expected no scaffolded files, but .opencode exists")
			}
		})
	}
}

// TestStealthCheck_DetectsLostExclusion is task 3.11.
func TestStealthCheck_DetectsLostExclusion(t *testing.T) {
	t.Run("wiped", func(t *testing.T) {
		dir := t.TempDir()
		initGitDir(t, dir)
		g := newStealthGitFake()
		g.others = []string{".opencode/foo.md", "openspec/bar.md"}
		var buf bytes.Buffer
		opts := &Options{TargetDir: dir, Version: "9.9.9", Stdout: &buf, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if err := runStealthCheck(opts); err == nil {
			t.Fatal("expected error for wiped exclusion")
		}
		var rep stealthCheckReport
		_ = json.Unmarshal(buf.Bytes(), &rep)
		if rep.Clean {
			t.Errorf("expected not clean")
		}
		if len(rep.Visible) == 0 {
			t.Errorf("expected visible paths reported, got %v", rep.Visible)
		}
	})

	t.Run("partial", func(t *testing.T) {
		dir := t.TempDir()
		initGitDir(t, dir)
		// Marker present but one path removed.
		writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), stealthExcludeMarker+"\n.opencode/\n", 0o644)
		g := newStealthGitFake()
		g.others = []string{".specify/"} // .specify/ now visible
		var buf bytes.Buffer
		opts := &Options{TargetDir: dir, Version: "9.9.9", Stdout: &buf, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if err := runStealthCheck(opts); err == nil {
			t.Fatal("expected error for partially-edited block")
		}
		var rep stealthCheckReport
		_ = json.Unmarshal(buf.Bytes(), &rep)
		found := false
		for _, v := range rep.Visible {
			if v == ".specify/" {
				found = true
			}
		}
		if !found {
			t.Errorf("expected .specify/ reported as visible, got %v", rep.Visible)
		}
	})
}

// TestWriteGitInfoExclude_UnwritableAndResolution is task 3.12.
func TestWriteGitInfoExclude_UnwritableAndResolution(t *testing.T) {
	t.Run("unwritable target", func(t *testing.T) {
		dir := t.TempDir()
		g := newStealthGitFake()
		// Resolve to a path inside a missing parent directory so the
		// write fails portably (no chmod 000, which is ineffective as root).
		g.excludePath = filepath.Join(dir, "missing", ".git", "info", "exclude")
		opts := &Options{TargetDir: dir, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		sr := writeGitInfoExclude(opts, nil)
		if sr.err == nil {
			t.Fatal("expected clear error for unwritable exclusion target")
		}
		if !strings.Contains(sr.detail, "write failed") {
			t.Errorf("expected write-failed detail, got %v", sr.detail)
		}
	})

	t.Run("path resolution via git rev-parse", func(t *testing.T) {
		dir := t.TempDir()
		custom := filepath.Join(dir, "custom", "git", "info", "exclude")
		if err := os.MkdirAll(filepath.Dir(custom), 0o755); err != nil {
			t.Fatalf("mkdir parent: %v", err)
		}
		g := newStealthGitFake()
		g.excludePath = custom
		opts := &Options{TargetDir: dir, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if sr := writeGitInfoExclude(opts, nil); sr.err != nil {
			t.Fatalf("writeGitInfoExclude() error: %v", sr.err)
		}
		if _, err := os.Stat(custom); os.IsNotExist(err) {
			t.Errorf("expected exclusion written at %s (resolved via git), but missing", custom)
		}
	})
}

// TestStealthInit_FlagCompositions is task 3.13.
func TestStealthInit_FlagCompositions(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(*testing.T, string)
		mutate func(*Options)
		verify func(*testing.T, string, string)
	}{
		{
			name: "force",
			setup: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, ".opencode", "agents", "cobalt-crush-dev.md"), "DIVERGENT\n", 0o644)
			},
			mutate: func(o *Options) { o.Force = true },
			verify: func(t *testing.T, dir, exclude string) {
				if !strings.Contains(exclude, stealthExcludeMarker) {
					t.Errorf("force: exclusion block missing")
				}
				b, _ := os.ReadFile(filepath.Join(dir, ".opencode", "agents", "cobalt-crush-dev.md"))
				if strings.Contains(string(b), "DIVERGENT") {
					t.Errorf("force: untracked scaffolded file was not overwritten:\n%s", b)
				}
			},
		},
		{
			name:   "divisor",
			mutate: func(o *Options) { o.DivisorOnly = true },
			verify: func(t *testing.T, dir, exclude string) {
				if !strings.Contains(exclude, stealthExcludeMarker) {
					t.Errorf("divisor: exclusion block missing")
				}
				if _, err := os.Stat(filepath.Join(dir, ".opencode", "agents", "divisor-adversary.md")); os.IsNotExist(err) {
					t.Errorf("divisor: expected divisor agent scaffolded")
				}
				if _, err := os.Stat(filepath.Join(dir, ".opencode", "agents", "cobalt-crush-dev.md")); !os.IsNotExist(err) {
					t.Errorf("divisor: non-divisor agent should NOT be scaffolded")
				}
			},
		},
		{
			name:   "lang",
			mutate: func(o *Options) { o.DivisorOnly = true; o.Lang = "go" },
			verify: func(t *testing.T, dir, exclude string) {
				if !strings.Contains(exclude, stealthExcludeMarker) {
					t.Errorf("lang: exclusion block missing")
				}
				if _, err := os.Stat(filepath.Join(dir, ".opencode", "uf", "packs", "go.md")); os.IsNotExist(err) {
					t.Errorf("lang: expected go pack scaffolded")
				}
				for _, other := range []string{"python.md", "typescript.md"} {
					if _, err := os.Stat(filepath.Join(dir, ".opencode", "uf", "packs", other)); !os.IsNotExist(err) {
						t.Errorf("lang: non-go pack %s should NOT be scaffolded under --divisor --lang go", other)
					}
				}
			},
		},
		{
			name:   "dry-run",
			mutate: func(o *Options) { o.DryRun = true },
			verify: func(t *testing.T, dir, exclude string) {
				if !strings.Contains(exclude, stealthExcludeMarker) {
					t.Errorf("dry-run: exclusion block missing")
				}
				// The DryRun suppression of opencode.json is a pre-existing
				// configureOpencodeJSON behavior, asserted directly in
				// TestConfigureOpencodeJSON_DryRunSuppressesWrite below.
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			initGitDir(t, dir)
			if c.setup != nil {
				c.setup(t, dir)
			}
			g := newStealthGitFake()
			var buf bytes.Buffer
			opts := newStealthOpts(dir, g, &buf)
			c.mutate(&opts)
			if _, err := Run(opts); err != nil {
				t.Fatalf("Run() error: %v", err)
			}
			exclude, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
			c.verify(t, dir, string(exclude))
		})
	}
}

// TestConfigureOpencodeJSON_DryRunSuppressesWrite asserts that DryRun
// genuinely suppresses the opencode.json write (the discriminating half of
// task 3.13's "dry-run" composition, which the fake-git flag-composition
// table cannot observe because it reports all tools absent via LookPath).
func TestConfigureOpencodeJSON_DryRunSuppressesWrite(t *testing.T) {
	lookFoundDewey := func(name string) (string, error) {
		if name == "dewey" {
			return "/usr/local/bin/dewey", nil
		}
		return "", fmt.Errorf("not found: %s", name)
	}

	// DryRun=false: dewey present -> opencode.json is written with the MCP entry.
	dir := t.TempDir()
	opts := &Options{
		TargetDir:    dir,
		LookPath:     lookFoundDewey,
		RuntimeProbe: stubRuntimeProbeV1,
		ReadFile:     os.ReadFile,
		WriteFile:    os.WriteFile,
	}
	configureOpencodeJSON(opts)
	if _, err := os.Stat(filepath.Join(dir, "opencode.json")); os.IsNotExist(err) {
		t.Fatalf("expected opencode.json to be written when dewey is present")
	}

	// DryRun=true: the write is suppressed even though dewey is present.
	dir2 := t.TempDir()
	opts2 := &Options{
		TargetDir: dir2,
		DryRun:    true,
		LookPath:  lookFoundDewey,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
	}
	configureOpencodeJSON(opts2)
	if _, err := os.Stat(filepath.Join(dir2, "opencode.json")); !os.IsNotExist(err) {
		t.Fatalf("dry-run: opencode.json should be suppressed")
	}
}

// TestNormalInit_WarnsStaleStealthExclusion is task 3.14.
func TestNormalInit_WarnsStaleStealthExclusion(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), stealthExcludeMarker+"\n.opencode/\n", 0o644)
	g := newStealthGitFake()
	var buf bytes.Buffer
	opts := Options{
		TargetDir: dir,
		Stealth:   false,
		Version:   "1.2.3-test",
		Stdout:    &buf,
		ExecCmd:   g.exec,
		ReadFile:  os.ReadFile,
		WriteFile: os.WriteFile,
		LookPath:  stealthLookPath,
	}
	if _, err := Run(opts); err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if !strings.Contains(buf.String(), "stealth-mode exclusion block is present") {
		t.Errorf("expected stale stealth exclusion warning, got:\n%s", buf.String())
	}
}

// TestWriteGitInfoExclude_AppendsToExistingAndReadError covers the
// append-to-existing-content and read-error branches of writeGitInfoExclude.
func TestWriteGitInfoExclude_AppendsToExistingAndReadError(t *testing.T) {
	t.Run("appends to existing content", func(t *testing.T) {
		dir := t.TempDir()
		initGitDir(t, dir)
		g := newStealthGitFake()
		writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), "# existing\nfoo/bar", 0o644)
		opts := &Options{TargetDir: dir, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if sr := writeGitInfoExclude(opts, nil); sr.err != nil {
			t.Fatalf("writeGitInfoExclude() error: %v", sr.err)
		}
		b, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
		s := string(b)
		if !strings.Contains(s, "# existing") || !strings.Contains(s, "foo/bar") {
			t.Errorf("existing content not preserved:\n%s", s)
		}
		if !strings.Contains(s, stealthExcludeMarker) {
			t.Errorf("marker missing:\n%s", s)
		}
	})

	t.Run("extra paths", func(t *testing.T) {
		dir := t.TempDir()
		initGitDir(t, dir)
		g := newStealthGitFake()
		opts := &Options{TargetDir: dir, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
		if sr := writeGitInfoExclude(opts, []string{".custom/", "!negated"}); sr.err != nil {
			t.Fatalf("writeGitInfoExclude() error: %v", sr.err)
		}
		b, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
		s := string(b)
		if !strings.Contains(s, ".custom/\n") {
			t.Errorf("extra path .custom/ missing:\n%s", s)
		}
		if !strings.Contains(s, "\\!negated\n") {
			t.Errorf("extra path !negated not escaped:\n%s", s)
		}
	})

	t.Run("read error", func(t *testing.T) {
		dir := t.TempDir()
		g := newStealthGitFake()
		opts := &Options{
			TargetDir: dir,
			ExecCmd:   g.exec,
			ReadFile:  func(string) ([]byte, error) { return nil, errors.New("boom") },
			WriteFile: os.WriteFile,
		}
		sr := writeGitInfoExclude(opts, nil)
		if sr.err == nil || !strings.Contains(sr.detail, "read failed") {
			t.Fatalf("expected read-failed error, got %v (detail %q)", sr.err, sr.detail)
		}
	})
}

// TestWriteGitInfoExclude_FreshWriteIncludesSentinel is task 1.3
// (design D8): a fresh write delimits the managed region with the
// closing sentinel, and a re-run over the canonical block reports
// "unchanged" without writing.
func TestWriteGitInfoExclude_FreshWriteIncludesSentinel(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	g := newStealthGitFake()
	opts := &Options{TargetDir: dir, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}

	sr := writeGitInfoExclude(opts, nil)
	if sr.err != nil {
		t.Fatalf("writeGitInfoExclude() error: %v", sr.err)
	}
	if sr.action != "created" {
		t.Errorf("action = %q, want %q", sr.action, "created")
	}
	p := filepath.Join(dir, ".git", "info", "exclude")
	first, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read exclude: %v", err)
	}
	// The fresh file is exactly the canonical block: start marker,
	// escaped canonical paths, closing sentinel.
	if got, want := string(first), stealthExcludeBlock(); got != want {
		t.Errorf("fresh exclude = %q, want canonical block %q", got, want)
	}
	// Structural pin independent of stealthExcludeBlock: the block is
	// the marker line, one line per canonical path, then the sentinel.
	lines := strings.Split(strings.TrimSuffix(string(first), "\n"), "\n")
	if len(lines) != len(stealthExcludePaths)+2 {
		t.Errorf("fresh block has %d lines, want %d (marker + %d paths + sentinel)",
			len(lines), len(stealthExcludePaths)+2, len(stealthExcludePaths))
	}
	if lines[0] != stealthExcludeMarker {
		t.Errorf("first line = %q, want the start marker", lines[0])
	}
	if lines[len(lines)-1] != stealthExcludeEndMarker {
		t.Errorf("last line = %q, want the closing sentinel", lines[len(lines)-1])
	}

	// Re-run over the canonical region: "unchanged", a genuine no-op —
	// a failing WriteFile proves nothing is written.
	opts.WriteFile = func(string, []byte, os.FileMode) error { return errors.New("must not write") }
	sr2 := writeGitInfoExclude(opts, nil)
	if sr2.err != nil {
		t.Fatalf("second writeGitInfoExclude() error: %v", sr2.err)
	}
	if sr2.action != "unchanged" {
		t.Errorf("second action = %q, want %q", sr2.action, "unchanged")
	}
	second, _ := os.ReadFile(p)
	if string(second) != string(first) {
		t.Errorf("file changed across an unchanged disposition:\n%s", second)
	}
}

// TestWriteGitInfoExclude_UpgradesStaleRegionInPlace is task 1.3
// (design D8): a stale managed region is rewritten in place with the
// canonical block; content before the region is preserved and extra
// exclusion lines after the region (appended at end of file by
// appendNewUntrackedToExclude) survive the upgrade.
func TestWriteGitInfoExclude_UpgradesStaleRegionInPlace(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	g := newStealthGitFake()

	// A stale region: the .specify/ canonical path was hand-removed
	// and a stray line sits inside the region; a trailing extra line
	// lives after the sentinel, outside the managed region.
	stale := "# user preamble\n\n" +
		stealthExcludeMarker + "\n" +
		".opencode/\n" +
		"openspec/\n" +
		".uf/\n" +
		"opencode.json\n" +
		"stray-inside.log\n" +
		stealthExcludeEndMarker + "\n" +
		"trailing-extra.log\n"
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), stale, 0o644)

	opts := &Options{TargetDir: dir, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
	sr := writeGitInfoExclude(opts, nil)
	if sr.err != nil {
		t.Fatalf("writeGitInfoExclude() error: %v", sr.err)
	}
	if sr.action != "upgraded" {
		t.Fatalf("action = %q, want %q", sr.action, "upgraded")
	}

	want := "# user preamble\n\n" + stealthExcludeBlock() + "trailing-extra.log\n"
	got, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if string(got) != want {
		t.Errorf("upgraded exclude = %q, want %q", got, want)
	}
	if n := strings.Count(string(got), stealthExcludeMarker); n != 1 {
		t.Errorf("marker count = %d, want 1", n)
	}
	if n := strings.Count(string(got), stealthExcludeEndMarker); n != 1 {
		t.Errorf("sentinel count = %d, want 1", n)
	}

	// The extra line after the region stays counted by
	// stealthExcludedPaths (it parses all non-comment lines), and the
	// sentinel comment does not corrupt the accounting (spec review
	// advisory A2).
	excluded, err := stealthExcludedPaths(opts)
	if err != nil {
		t.Fatalf("stealthExcludedPaths() error: %v", err)
	}
	found := map[string]bool{}
	for _, p := range excluded {
		found[p] = true
	}
	if !found["trailing-extra.log"] {
		t.Errorf("extra line after the region must stay counted, got %v", excluded)
	}
	if found[stealthExcludeEndMarker] {
		t.Errorf("sentinel comment must not be counted as an excluded path")
	}

	// The upgraded region is canonical: a re-run converges to unchanged.
	if sr := writeGitInfoExclude(opts, nil); sr.err != nil || sr.action != "unchanged" {
		t.Errorf("re-run after upgrade: action = %q, err = %v; want unchanged, nil", sr.action, sr.err)
	}
}

// TestWriteGitInfoExclude_LegacyBlockWithoutSentinelSkipped is task
// 1.3 (design D8): a legacy block (start marker, no closing sentinel)
// takes the malformed-skip path — "skipped" with a detail naming the
// missing sentinel, and the file is left untouched.
func TestWriteGitInfoExclude_LegacyBlockWithoutSentinelSkipped(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	g := newStealthGitFake()
	legacy := stealthExcludeMarker + "\n.opencode/\n.specify/\nopenspec/\n.uf/\nopencode.json\n"
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), legacy, 0o644)

	opts := &Options{TargetDir: dir, ExecCmd: g.exec, ReadFile: os.ReadFile, WriteFile: os.WriteFile}
	// A failing WriteFile proves the skip is a genuine no-op.
	opts.WriteFile = func(string, []byte, os.FileMode) error { return errors.New("must not write") }
	sr := writeGitInfoExclude(opts, nil)
	if sr.err != nil {
		t.Fatalf("writeGitInfoExclude() error: %v", sr.err)
	}
	if sr.action != "skipped" {
		t.Errorf("action = %q, want %q", sr.action, "skipped")
	}
	if !strings.Contains(sr.detail, stealthExcludeEndMarker) {
		t.Errorf("detail should name the missing sentinel, got %q", sr.detail)
	}
	got, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if string(got) != legacy {
		t.Errorf("legacy block must be left untouched, got:\n%s", got)
	}
}

// TestSnapshotTrackedFiles_LstatError covers the non-IsNotExist Lstat error
// branch (a tracked path whose parent component is a regular file).
func TestSnapshotTrackedFiles_LstatError(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "file.txt"), "not-a-dir\n", 0o644)
	g := newStealthGitFake()
	g.tracked = []string{"file.txt/child.md"}
	opts := &Options{TargetDir: dir, ExecCmd: g.exec}
	if _, err := snapshotTrackedFiles(opts); err == nil {
		t.Fatal("expected snapshotTrackedFiles to error on ENOTDIR Lstat")
	}
}

// TestSnapshotTrackedFiles_MissingPath covers the IsNotExist skip branch.
func TestSnapshotTrackedFiles_MissingPath(t *testing.T) {
	dir := t.TempDir()
	g := newStealthGitFake()
	g.tracked = []string{"present.txt", "gone.txt"}
	writeFile(t, filepath.Join(dir, "present.txt"), "here\n", 0o644)
	opts := &Options{TargetDir: dir, ExecCmd: g.exec}
	snap, err := snapshotTrackedFiles(opts)
	if err != nil {
		t.Fatalf("snapshotTrackedFiles() error: %v", err)
	}
	if _, ok := snap["present.txt"]; !ok {
		t.Errorf("present.txt missing from snapshot")
	}
	if _, ok := snap["gone.txt"]; ok {
		t.Errorf("gone.txt (nonexistent) should be skipped, but present")
	}
}

// TestSnapshotTrackedFiles_SkipsGitlink covers the gitlink (submodule, index
// mode 160000) skip: a submodule's working tree is a directory and must never
// be treated as a replaced regular file (which would delete the checkout).
func TestSnapshotTrackedFiles_SkipsGitlink(t *testing.T) {
	dir := t.TempDir()
	opts := &Options{TargetDir: dir, ExecCmd: func(name string, args ...string) ([]byte, error) {
		if name == "git" && len(args) >= 1 && args[0] == "ls-files" {
			return []byte("100644 deadbeef 0\tREADME.md\x00160000 cafebabe 0\tsub\x00"), nil
		}
		return nil, fmt.Errorf("unexpected: %s %v", name, args)
	}}
	writeFile(t, filepath.Join(dir, "README.md"), "hi\n", 0o644)
	// Materialize the submodule working tree as a real directory so the gitlink
	// guard is exercised: without the mode-160000 skip, Lstat would classify
	// "sub" as a directory and snapshot it (the regression this test guards).
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	writeFile(t, filepath.Join(dir, "sub", "inner.txt"), "sub\n", 0o644)
	snap, err := snapshotTrackedFiles(opts)
	if err != nil {
		t.Fatalf("snapshotTrackedFiles() error: %v", err)
	}
	if _, ok := snap["README.md"]; !ok {
		t.Errorf("README.md missing from snapshot")
	}
	if _, ok := snap["sub"]; ok {
		t.Errorf("gitlink (submodule) entry should be skipped, but present")
	}
}

// TestRestoreTrackedFiles_RestoresDeletedAndUnchanged covers the
// deleted-file restore and unchanged-skip branches of restoreTrackedFiles.
func TestRestoreTrackedFiles_RestoresDeletedAndUnchanged(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "deleted.txt"), "orig\n", 0o644)
	writeFile(t, filepath.Join(dir, "unchanged.txt"), "same\n", 0o644)
	g := newStealthGitFake()
	g.tracked = []string{"deleted.txt", "unchanged.txt"}
	opts := &Options{TargetDir: dir, ExecCmd: g.exec}
	snap, err := snapshotTrackedFiles(opts)
	if err != nil {
		t.Fatalf("snapshotTrackedFiles() error: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "deleted.txt")); err != nil {
		t.Fatalf("remove deleted.txt: %v", err)
	}
	restored, _ := restoreTrackedFiles(opts, snap)
	if _, err := os.Stat(filepath.Join(dir, "deleted.txt")); err != nil {
		t.Errorf("deleted.txt not restored: %v", err)
	}
	foundDeleted := false
	for _, r := range restored {
		if r == "deleted.txt" {
			foundDeleted = true
		}
		if r == "unchanged.txt" {
			t.Errorf("unchanged.txt should not be in restored list")
		}
	}
	if !foundDeleted {
		t.Errorf("deleted.txt missing from restored list: %v", restored)
	}
}

// TestRestoreSymlink_AlreadyCorrect covers the already-correct fast path.
func TestRestoreSymlink_AlreadyCorrect(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "target.txt"), "x", 0o644)
	if err := os.Symlink("target.txt", filepath.Join(dir, "link")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if restoreSymlink(filepath.Join(dir, "link"), "target.txt") {
		t.Errorf("expected restoreSymlink to return false when already correct")
	}
}

// TestAppendNewUntrackedToExclude covers the discovery/append/dedup branch of
// appendNewUntrackedToExclude (task 3.x): extra untracked paths created during
// init are appended to the exclusion block as escaped literals, and a re-run
// appends no duplicates.
func TestAppendNewUntrackedToExclude(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)

	g := newStealthGitFake()
	g.others = []string{"extra.log", "!negated"}

	var buf bytes.Buffer
	opts := newStealthOpts(dir, g, &buf)
	if sr := writeGitInfoExclude(&opts, nil); sr.err != nil {
		t.Fatalf("writeGitInfoExclude: %v", sr.err)
	}
	if sr := appendNewUntrackedToExclude(&opts, nil); sr.err != nil {
		t.Fatalf("appendNewUntrackedToExclude: %v", sr.err)
	}

	ex, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	content := string(ex)
	if !strings.Contains(content, "extra.log") {
		t.Errorf("extra.log not appended to exclude: %q", content)
	}
	if !strings.Contains(content, "\\!negated") {
		t.Errorf("!negated not escaped in exclude: %q", content)
	}

	// Re-run: no duplicates.
	if sr := appendNewUntrackedToExclude(&opts, nil); sr.err != nil {
		t.Fatalf("second appendNewUntrackedToExclude: %v", sr.err)
	}
	ex2, _ := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if strings.Count(string(ex2), "extra.log") != 1 {
		t.Errorf("extra.log duplicated after re-run: %q", ex2)
	}
}

// TestEmitStealthSummary_NamesVisible asserts the post-init summary names the
// specific dirty paths rather than reporting clean:false with an empty list.
func TestEmitStealthSummary_NamesVisible(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)

	g := newStealthGitFake()
	g.statusOut = "?? .opencode/\n?? .uf/secrets\n"

	var buf bytes.Buffer
	opts := newStealthOpts(dir, g, &buf)
	emitStealthSummary(&opts)

	var report stealthCheckReport
	if err := json.Unmarshal(buf.Bytes(), &report); err != nil {
		t.Fatalf("summary is not valid JSON: %v (%q)", err, buf.String())
	}
	if report.Clean {
		t.Errorf("expected clean=false, got %+v", report)
	}
	if len(report.Visible) != 2 {
		t.Errorf("expected 2 visible paths, got %v", report.Visible)
	}
}

// TestStealthCheck_DetectsStaleExtraPath asserts --check flags a previously
// excluded (extra) path that has become visible even though the marker is
// still present.
func TestStealthCheck_DetectsStaleExtraPath(t *testing.T) {
	dir := t.TempDir()
	initGitDir(t, dir)
	// Pre-seed an exclusion block with the marker + canonical + an extra path.
	block := stealthExcludeMarker + "\n.opencode/\n.specify/\nopenspec/\n.uf/\nopencode.json\nextra.log\n"
	writeFile(t, filepath.Join(dir, ".git", "info", "exclude"), block, 0o644)

	g := newStealthGitFake()
	g.others = []string{"extra.log"}

	var buf bytes.Buffer
	opts := newStealthOpts(dir, g, &buf)
	if err := runStealthCheck(&opts); err == nil {
		t.Errorf("expected runStealthCheck to report stale extra path, got nil")
	}
}
