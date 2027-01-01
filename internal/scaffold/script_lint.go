package scaffold

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// speckitScriptsDir holds the bash scripts that specify init writes.
const speckitScriptsDir = ".specify/scripts/bash/"

// sourceDirective tells shellcheck not to follow a sourced file. Stock
// scripts set variables by eval of common.sh output, so following it
// reports them as possibly unassigned (SC2153).
const sourceDirective = "# shellcheck source=/dev/null"

var (
	// localSubst matches `local name=$(...)`, quoted or not (SC2155).
	// Arithmetic $((...)) and a $(...) inside another expansion are
	// not flagged, so they are left as they are.
	localSubst = regexp.MustCompile(`^([ \t]*)local ([A-Za-z_][A-Za-z0-9_]*)=("?\$\([^(].*)$`)
	// sourceLine matches a source or . of a file named by a variable
	// (SC1091).
	sourceLine = regexp.MustCompile(`^([ \t]*)(source|\.) "\$[A-Za-z_][A-Za-z0-9_]*/[^"]+"`)
)

// isSpeckitScript reports whether repoPath is a stock Speckit bash script.
func isSpeckitScript(repoPath string) bool {
	return strings.HasPrefix(repoPath, speckitScriptsDir) && path.Ext(repoPath) == ".sh"
}

// fixScriptLint rewrites stock Speckit script content so shellcheck,
// run as linters run it (style and up, the scripts as a file list),
// reports nothing. It only splits `local x=$(...)` declarations and
// adds source directives, so it is idempotent and a no-op on scripts
// that are already clean.
func fixScriptLint(data []byte) []byte {
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	for i, line := range lines {
		if m := localSubst.FindStringSubmatch(line); m != nil {
			out = append(out, m[1]+"local "+m[2], m[1]+m[2]+"="+m[3])
			continue
		}
		if m := sourceLine.FindStringSubmatch(line); m != nil {
			prev := ""
			if i > 0 {
				prev = strings.TrimSpace(lines[i-1])
			}
			if !strings.HasPrefix(prev, "# shellcheck source=") {
				out = append(out, m[1]+sourceDirective)
			}
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, "\n"))
}

// fixStockScripts applies fixScriptLint to the Speckit scripts that
// specify init wrote under dir, keeping their modes.
func fixStockScripts(dir string) error {
	matches, err := filepath.Glob(filepath.Join(dir, filepath.FromSlash(speckitScriptsDir), "*.sh"))
	if err != nil {
		return fmt.Errorf("find Speckit scripts: %w", err)
	}
	for _, file := range matches {
		info, err := os.Lstat(file)
		if err != nil {
			return fmt.Errorf("stat %s: %w", file, err)
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}
		fixed := fixScriptLint(data)
		if string(fixed) == string(data) {
			continue
		}
		if err := os.WriteFile(file, fixed, info.Mode().Perm()); err != nil {
			return fmt.Errorf("write %s: %w", file, err)
		}
	}
	return nil
}
