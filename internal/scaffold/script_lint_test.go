package scaffold

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const lintScriptPath = speckitScriptsDir + "setup-plan.sh"

// unlintedScript has the shapes shellcheck flags in stock Speckit 1.5.1
// scripts: SC2155 in functions and SC1091 on sourcing common.sh.
const unlintedScript = `#!/usr/bin/env bash
get_root() {
    local script_dir="$(CDPATH="" cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
    local cleaned=$(clean_branch_name "$description")
    local count=$((1 + 1))
    local dir="${1:-$(pwd)}"
    echo "$script_dir$cleaned$count$dir"
}
SCRIPT_DIR="$(CDPATH="" cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
  . "$SCRIPT_DIR/lib.sh"
`

const lintedScript = `#!/usr/bin/env bash
get_root() {
    local script_dir
    script_dir="$(CDPATH="" cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
    local cleaned
    cleaned=$(clean_branch_name "$description")
    local count=$((1 + 1))
    local dir="${1:-$(pwd)}"
    echo "$script_dir$cleaned$count$dir"
}
SCRIPT_DIR="$(CDPATH="" cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
source "$SCRIPT_DIR/common.sh"
  # shellcheck source=/dev/null
  . "$SCRIPT_DIR/lib.sh"
`

func TestFixScriptLint_SplitsLocalsAndAddsSourceDirectives(t *testing.T) {
	if got := string(fixScriptLint([]byte(unlintedScript))); got != lintedScript {
		t.Errorf("fixScriptLint =\n%s\nwant\n%s", got, lintedScript)
	}
}

func TestFixScriptLint_IsIdempotent(t *testing.T) {
	if got := string(fixScriptLint([]byte(lintedScript))); got != lintedScript {
		t.Errorf("second pass changed the script:\n%s", got)
	}
	// A directive the script already has is kept, not doubled.
	own := "# shellcheck source=./common.sh\nsource \"$SCRIPT_DIR/common.sh\"\n"
	if got := string(fixScriptLint([]byte(own))); got != own {
		t.Errorf("script with its own directive changed:\n%s", got)
	}
}

func TestIsSpeckitScript_ClassifiesPaths(t *testing.T) {
	for path, want := range map[string]bool{
		scriptPath: true,
		speckitScriptsDir + "markdown_sections.py": false,
		".specify/scripts/powershell/common.ps1":   false,
		".uf/scripts/common.sh":                    false,
	} {
		if got := isSpeckitScript(path); got != want {
			t.Errorf("isSpeckitScript(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestRefreshCustomizations_InstallsLintFixedScripts(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	f.script = unlintedScript
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if !ok || f.modelRuns() != 1 {
		t.Errorf("refresh = %v after %d model run(s), want true after one", ok, f.modelRuns())
	}
	if got := readTree(t, dir, lintScriptPath); got != lintedScript {
		t.Errorf("installed script =\n%s\nwant\n%s", got, lintedScript)
	}
	info, err := os.Stat(filepath.Join(dir, lintScriptPath))
	if err != nil {
		t.Fatalf("stat script: %v", err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("script mode = %v, want executable", info.Mode())
	}
	s := inspect(t, dir, "1.5.1", "1.14.1")
	if s.Lock.Files[lintScriptPath].SHA256 != sha256Hex([]byte(lintedScript)) {
		t.Error("lock does not record the fixed script")
	}
	if len(s.ScriptFixes)+len(s.Edited) != 0 {
		t.Errorf("status after refresh = %+v, want no script drift", s)
	}
}

func TestInspectCustomizations_ScriptFixesSkipEditedAndAccepted(t *testing.T) {
	_, dir := refreshedRepo(t)
	writeTree(t, dir, scriptPath, unlintedScript, 0o755)
	if s := inspect(t, dir, "", ""); len(s.ScriptFixes) != 0 || len(s.Edited) != 1 {
		t.Errorf("edited script: ScriptFixes = %v, Edited = %v; want only Edited", s.ScriptFixes, s.Edited)
	}
	if err := AcceptCustomizations(dir, []string{scriptPath}); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if s := inspect(t, dir, "", ""); len(s.ScriptFixes) != 0 {
		t.Errorf("accepted script: ScriptFixes = %v, want none", s.ScriptFixes)
	}
	if reasons := refreshReasons(inspect(t, dir, "", ""), false); strings.Join(reasons, "") != "" {
		t.Errorf("accepted script: refresh reasons = %v, want none", reasons)
	}
}

// A fresh clone of a repo that ignores .specify/scripts gets the
// stock scripts from uf init's own keep-mode `specify init`
// (issue #1783). Stock content whose lint fixes restore the locked
// bytes is not a user edit: it classifies as a missing fix, so a
// refresh restores the fixed script instead of stopping.
func TestInspectCustomizations_StockScriptIsAFixNotAnEdit(t *testing.T) {
	_, dir := refreshedRepo(t)
	// The lock holds the fixed script; the disk holds its stock form.
	s := inspect(t, dir, "", "")
	s.Lock.Files[scriptPath] = LockedFile{SHA256: sha256Hex([]byte(lintedScript))}
	data, err := s.Lock.encode()
	if err != nil {
		t.Fatalf("encode lock: %v", err)
	}
	writeTree(t, dir, CustomizationLockPath, string(data), 0o644)
	writeTree(t, dir, scriptPath, unlintedScript, 0o755)

	s = inspect(t, dir, "", "")
	if !slices.Equal(s.ScriptFixes, []string{scriptPath}) {
		t.Errorf("ScriptFixes = %v, want [%s]", s.ScriptFixes, scriptPath)
	}
	if len(s.Edited) != 0 {
		t.Errorf("Edited = %v, want none", s.Edited)
	}
	want := "shellcheck fixes are missing from " + scriptPath
	if reasons := refreshReasons(s, false); !slices.Contains(reasons, want) {
		t.Errorf("refresh reasons = %v, want %q", reasons, want)
	}
}

func TestFixStockScripts_SkipsNonRegularFiles(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, ".uf/target.sh", unlintedScript, 0o755)
	link := filepath.Join(dir, filepath.FromSlash(lintScriptPath))
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, ".uf", "target.sh"), link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, filepath.FromSlash(speckitScriptsDir), "dir.sh"), 0o755); err != nil {
		t.Fatalf("mkdir dir.sh: %v", err)
	}
	if err := fixStockScripts(dir); err != nil {
		t.Fatalf("fixStockScripts: %v", err)
	}
	if got := readTree(t, dir, ".uf/target.sh"); got != unlintedScript {
		t.Errorf("symlink target was rewritten:\n%s", got)
	}
}

func TestFixStockScripts_ReturnsErrors(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("file modes do not stop root")
	}
	tests := []struct {
		name  string
		setup func(t *testing.T) string
		want  string
	}{
		{"bad glob pattern", func(t *testing.T) string {
			return filepath.Join(t.TempDir(), "[")
		}, "find Speckit scripts"},
		{"unreadable script", func(t *testing.T) string {
			dir := t.TempDir()
			writeTree(t, dir, lintScriptPath, unlintedScript, 0o000)
			return dir
		}, "read "},
		{"unwritable script", func(t *testing.T) string {
			dir := t.TempDir()
			writeTree(t, dir, lintScriptPath, unlintedScript, 0o444)
			return dir
		}, "write "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fixStockScripts(tt.setup(t))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("fixStockScripts error = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestFixStockScripts_LeavesCleanScriptsUntouched(t *testing.T) {
	dir := t.TempDir()
	// Read-only: a write attempt would fail the call.
	writeTree(t, dir, lintScriptPath, lintedScript, 0o444)
	if err := fixStockScripts(dir); err != nil {
		t.Fatalf("fixStockScripts on a clean script: %v", err)
	}
}
