// opencode_pin.go implements the opencode version-manager pin
// detection of SETUP-FR-001 (change scaffold-v2-dual-emission,
// design D6): before any install path runs, `uf setup` checks the
// machine for a version-manager pin — mise or asdf on PATH together
// with a config declaring an opencode pin, or an explicit
// version-manager environment variable — and leaves a pinned
// opencode alone instead of installing a second unpinned copy.
// Pin-honoring is absolute: no flag overrides a detected pin, and a
// detection failure fails safe (the machine is treated as pinned),
// because the installer MUST NOT fall through to an unpinned install
// on an uncertain host.
//
// Detection reads are path-safe, the reciprocal of the scaffold
// write guard (internal/scaffold/write_guard.go): every candidate
// MUST resolve within the scope it names (the target directory, the
// home directory, or the standard config location), and a candidate
// whose resolution escapes that scope — a symlink escape, a `..`
// traversal, or a symlink chain that loops — is rejected as an
// unreadable signal and treated exactly like a failed detection
// step. All signals resolve through injected dependencies
// (LookPath, Getenv, ReadFile) so detection is testable without
// external services (Constitution Principle IV).

package setup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// opencodeVersionEnvVars lists the version-manager environment
// variables that constitute an explicit opencode pin (SETUP-FR-001),
// each with the manager it names. MISE_OPencode_VERSION is the form
// the requirement names; MISE_OPENCODE_VERSION and
// ASDF_OPENCODE_VERSION follow the managers' own
// <MANAGER>_<TOOL>_VERSION convention, which the requirement covers
// as "the manager's equivalent".
var opencodeVersionEnvVars = []struct {
	name    string
	manager string
}{
	{"MISE_OPencode_VERSION", "mise"},
	{"MISE_OPENCODE_VERSION", "mise"},
	{"ASDF_OPENCODE_VERSION", "asdf"},
}

// opencodePin is the SETUP-FR-001 pin-detection verdict for the
// opencode install step.
type opencodePin struct {
	// pinned is true when a positive pin signal was found, or when a
	// detection failure must fail safe and the machine is treated as
	// pinned.
	pinned bool
	// manager names the detected version manager ("mise", "asdf") the
	// signal belongs to.
	manager string
	// failSafeReason, when non-empty, marks a detection failure
	// treated as pinned and names the failed signal (SETUP-FR-001:
	// the skip warning MUST name it).
	failSafeReason string
}

// miseDeclarationPattern matches an opencode pin declaration in a
// mise TOML config line: a key assignment (`opencode = "2.6.6"`,
// quoted or dotted forms included) or a tools table header
// (`[tools.opencode]`, `[opencode]`).
var miseDeclarationPattern = regexp.MustCompile(`^\s*"?opencode"?\s*[=.]`)

// miseSectionPattern matches a table header naming opencode, the
// nested `[tools.opencode]` pin form and its bare `[opencode]`
// variant.
var miseSectionPattern = regexp.MustCompile(`^\s*\[\s*(tools\s*\.\s*)?opencode\s*\]`)

// opencodeMentionPattern matches an opencode mention that is not a
// classifiable declaration: a config line that names the tool in a
// form the scan cannot classify (for example a newer manager syntax)
// is treated as a malformed entry — uncertain, so fail-safe — rather
// than a negative signal.
var opencodeMentionPattern = regexp.MustCompile(`\bopencode\b`)

// opencodePinHonored renders the step result for a pinned machine
// (SETUP-FR-001): an already-installed opencode is left alone with
// the pin named, and a missing one is skipped (never installed
// unpinned on a pinning host), reporting the detected manager name.
// A fail-safe verdict (detection failure treated as pinned) also
// warns on stderr, naming the failed signal.
func opencodePinHonored(opts *Options, pin opencodePin) stepResult {
	if pin.failSafeReason != "" {
		fmt.Fprintf(opts.Stderr, "opencode pin detection failed: %s — treating the machine as pinned and skipping the install (SETUP-FR-001)\n", pin.failSafeReason)
	}
	if _, err := opts.LookPath("opencode"); err == nil {
		detail := "managed pin honored (" + pin.manager + ")"
		if pin.failSafeReason != "" {
			detail = "pin unresolved (" + pin.failSafeReason + ") — left unchanged"
		}
		return stepResult{name: "OpenCode", action: "already installed", detail: detail}
	}
	detail := "version-manager pin honored (" + pin.manager + ") — change the pin in your version-manager config to install opencode through uf setup"
	if pin.failSafeReason != "" {
		detail = "treated as pinned (" + pin.failSafeReason + ") — install skipped; fix the detection problem or manage opencode in your version-manager config"
	}
	return stepResult{name: "OpenCode", action: "skipped", detail: detail}
}

// detectOpencodePin reports whether opencode is pinned on this
// machine. Signals are checked cheapest first: the version-manager
// environment variables, then each manager's config candidates
// (mise covers mise.toml, .mise.toml, and .tool-versions plus the
// standard ~/.config/mise/config.toml; asdf covers .tool-versions).
// A manager that is not on PATH contributes no candidates; a
// manager that is on PATH with all candidates absent contributes no
// pin. The first decisive signal wins.
func detectOpencodePin(opts *Options) opencodePin {
	for _, envVar := range opencodeVersionEnvVars {
		if opts.Getenv(envVar.name) != "" {
			return opencodePin{pinned: true, manager: envVar.manager}
		}
	}
	for _, manager := range []struct{ binary, name string }{
		{"mise", "mise"},
		{"asdf", "asdf"},
	} {
		if _, err := opts.LookPath(manager.binary); err != nil {
			continue
		}
		if pin := scanManagerPins(opts, manager.name); pin.pinned {
			return pin
		}
	}
	return opencodePin{}
}

// scanManagerPins checks one version manager's pin candidates.
// Target-directory candidates always form; home-directory candidates
// need HOME, and a manager on PATH with no readable home directory
// is an uncertain host — the pin check fails safe rather than
// skipping the home candidates (SETUP-FR-001).
func scanManagerPins(opts *Options, manager string) opencodePin {
	target := opts.TargetDir
	candidates := []opencodePinCandidate{}
	switch manager {
	case "mise":
		candidates = append(candidates,
			opencodePinCandidate{path: filepath.Join(target, "mise.toml"), scope: target, manager: manager, miseFormat: true},
			opencodePinCandidate{path: filepath.Join(target, ".mise.toml"), scope: target, manager: manager, miseFormat: true},
			opencodePinCandidate{path: filepath.Join(target, ".tool-versions"), scope: target, manager: manager, miseFormat: false},
		)
	case "asdf":
		candidates = append(candidates,
			opencodePinCandidate{path: filepath.Join(target, ".tool-versions"), scope: target, manager: manager, miseFormat: false},
		)
	}

	home := opts.Getenv("HOME")
	if home == "" {
		return opencodePin{
			pinned:         true,
			manager:        manager,
			failSafeReason: fmt.Sprintf("the %s pin check reads configs under the home directory, but HOME is not set", manager),
		}
	}
	switch manager {
	case "mise":
		candidates = append(candidates,
			opencodePinCandidate{path: filepath.Join(home, "mise.toml"), scope: home, manager: manager, miseFormat: true},
			opencodePinCandidate{path: filepath.Join(home, ".mise.toml"), scope: home, manager: manager, miseFormat: true},
			opencodePinCandidate{path: filepath.Join(home, ".tool-versions"), scope: home, manager: manager, miseFormat: false},
		)
		// The standard config location: the candidate names
		// ~/.config/mise, so its resolution must stay within that
		// directory, not merely within the home directory.
		miseConfigDir := filepath.Join(home, ".config", "mise")
		candidates = append(candidates,
			opencodePinCandidate{path: filepath.Join(miseConfigDir, "config.toml"), scope: miseConfigDir, manager: manager, miseFormat: true},
		)
	case "asdf":
		candidates = append(candidates,
			opencodePinCandidate{path: filepath.Join(home, ".tool-versions"), scope: home, manager: manager, miseFormat: false},
		)
	}

	return scanPinCandidates(opts, candidates)
}

// opencodePinCandidate is one pin-detection read: a config file that
// may declare an opencode pin, the scope its resolution must stay
// within (SETUP-FR-001 path-safe reads), and the manager it reports
// for. miseFormat selects the TOML line scan; otherwise the
// .tool-versions scan runs.
type opencodePinCandidate struct {
	path       string
	scope      string
	manager    string
	miseFormat bool
}

// scanPinCandidates reads each candidate in order and returns the
// first decisive verdict: a declaration (pinned), a rejected path,
// an unreadable file, or a mention that cannot be classified
// (fail-safe pinned, naming the signal); all candidates absent means
// no pin from this list.
func scanPinCandidates(opts *Options, candidates []opencodePinCandidate) opencodePin {
	for _, candidate := range candidates {
		resolved, exists, err := checkReadScope(candidate.scope, candidate.path)
		if err != nil {
			return opencodePin{
				pinned:         true,
				manager:        candidate.manager,
				failSafeReason: fmt.Sprintf("rejected detection read %s: %v", candidate.path, err),
			}
		}
		if !exists {
			continue
		}
		content, readErr := opts.ReadFile(resolved)
		if readErr != nil {
			if errors.Is(readErr, fs.ErrNotExist) {
				// The file vanished between resolution and read:
				// absent, not failed.
				continue
			}
			return opencodePin{
				pinned:         true,
				manager:        candidate.manager,
				failSafeReason: fmt.Sprintf("unreadable %s: %v", candidate.path, readErr),
			}
		}
		declared, uncertain := scanOpencodeDeclaration(content, candidate.miseFormat)
		if declared {
			return opencodePin{pinned: true, manager: candidate.manager}
		}
		if uncertain {
			return opencodePin{
				pinned:         true,
				manager:        candidate.manager,
				failSafeReason: fmt.Sprintf("malformed %s: an opencode entry could not be classified", candidate.path),
			}
		}
	}
	return opencodePin{}
}

// scanOpencodeDeclaration reports whether config content declares an
// opencode pin, and whether it mentions opencode in a form the scan
// cannot classify (uncertain — the caller fails safe). Comments are
// stripped at the first `#` on each line, a conservative scan for
// these config dialects.
func scanOpencodeDeclaration(content []byte, miseFormat bool) (declared, uncertain bool) {
	for _, line := range strings.Split(string(content), "\n") {
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = line[:idx]
		}
		if miseFormat {
			if miseDeclarationPattern.MatchString(line) || miseSectionPattern.MatchString(line) {
				return true, false
			}
			if opencodeMentionPattern.MatchString(line) {
				return false, true
			}
			continue
		}
		// .tool-versions: one `<tool> <version>...` entry per line.
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "opencode" {
			if len(fields) >= 2 {
				return true, false
			}
			// The tool is named with no version: malformed entry.
			return false, true
		}
	}
	return false, false
}

// checkReadScope verifies that reading path stays within the scope
// it names (SETUP-FR-001): scope resolves first, then the candidate,
// and a candidate resolution that escapes the resolved scope — a
// symlink escape — is rejected naming both paths. A candidate that
// does not exist carries no signal and needs no scope verdict; the
// same holds when the scope itself is absent.
func checkReadScope(scope, path string) (resolved string, exists bool, err error) {
	resolvedScope, scopeExists, err := resolveReadPath(scope)
	if err != nil {
		return "", false, fmt.Errorf("resolve scope %s: %w", scope, err)
	}
	if !scopeExists {
		return "", false, nil
	}
	resolved, exists, err = resolveReadPath(path)
	if err != nil {
		return "", false, err
	}
	if !exists {
		return "", false, nil
	}
	if resolved != resolvedScope && !strings.HasPrefix(resolved, resolvedScope+string(filepath.Separator)) {
		return "", false, fmt.Errorf("refusing read outside its scope: %s resolves to %s, outside %s", path, resolved, resolvedScope)
	}
	return resolved, true, nil
}

// resolveReadPath resolves path to its real location on disk for a
// pin-detection read — the read guard, reciprocal of the scaffold
// write guard. Resolution is component-based rather than a single
// filepath.EvalSymlinks call so a symlink chain that loops — a
// resolution revisiting an already-followed symlink, or the
// kernel's ELOOP surfacing from Lstat/Readlink — is refused naming
// the offending symlink, and so a missing tail reports "absent"
// instead of failing: nothing below a non-existent component can
// redirect a read that will not happen. The walk starts at the
// filesystem root (relative paths anchor at the working directory);
// relative symlink targets resolve against the symlink's containing
// directory and absolute targets restart from the root.
func resolveReadPath(path string) (resolved string, exists bool, err error) {
	cleaned := filepath.Clean(path)
	if !filepath.IsAbs(cleaned) {
		cwd, wdErr := os.Getwd()
		if wdErr != nil {
			return "", false, fmt.Errorf("resolve %s: %w", path, wdErr)
		}
		cleaned = filepath.Join(cwd, cleaned)
	}

	visited := make(map[string]bool)
	current := string(filepath.Separator)
	stack := splitReadComponents(cleaned)
	for len(stack) > 0 {
		component := stack[0]
		stack = stack[1:]
		switch component {
		case ".":
			continue
		case "..":
			current = filepath.Dir(current)
			continue
		}
		next := filepath.Join(current, component)
		info, lerr := os.Lstat(next)
		if lerr != nil {
			if os.IsNotExist(lerr) {
				// The candidate (or a component of it) is absent: no
				// signal, never an error.
				return "", false, nil
			}
			return "", false, fmt.Errorf("resolve %s: %w", next, lerr)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			current = next
			continue
		}
		if visited[next] {
			return "", false, fmt.Errorf("symlink loop refused: %s revisits a symlink already followed on this resolution", next)
		}
		visited[next] = true
		target, rerr := os.Readlink(next)
		if rerr != nil {
			return "", false, fmt.Errorf("read symlink %s: %w", next, rerr)
		}
		if filepath.IsAbs(target) {
			current = string(filepath.Separator)
		}
		stack = append(splitReadComponents(target), stack...)
	}
	return current, true, nil
}

// splitReadComponents splits a cleaned path into its non-separator
// components, preserving "." and ".." markers for the walker to
// handle. Mirrors the scaffold write guard's splitter; both stay
// unexported leaf helpers of their packages.
func splitReadComponents(path string) []string {
	cleaned := filepath.Clean(path)
	if cleaned == "." {
		return nil
	}
	cleaned = strings.TrimPrefix(cleaned, string(filepath.Separator))
	if cleaned == "" {
		return nil
	}
	return strings.Split(cleaned, string(filepath.Separator))
}
