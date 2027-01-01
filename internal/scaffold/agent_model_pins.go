package scaffold

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// agentTemplateAssetDir is the embedded directory holding the agent
// templates, relative to the embed.FS root. Deployed agent files are
// compared against templates from this set to detect stale model
// pins (SC-FR-017).
const agentTemplateAssetDir = "assets/opencode/agents"

// StaleAgentModelPin identifies one deployed agent file whose YAML
// frontmatter pins model while the embedded template for the same
// basename no longer sets one.
type StaleAgentModelPin struct {
	// File is the basename of the deployed agent file, for example
	// "cobalt-crush-dev.md".
	File string
	// Model is the pinned model value exactly as written in the
	// deployed file's frontmatter. Consumers that print it must
	// collapse control characters and newlines to spaces and
	// truncate to one line; SanitizePinnedModel implements that
	// contract.
	Model string
}

// FindStaleAgentModelPins scans the deployed agent files in
// targetDir/.opencode/agents (direct children only) and returns each
// file whose YAML frontmatter pins a top-level, non-empty scalar
// string model value while the embedded template for the same
// basename does not. A deployed file whose basename has no matching
// embedded template asset is skipped: staleness is defined only
// relative to a known template, so user-created custom agents never
// produce pins. The scan covers only user-owned agent files
// (SC-FR-017 as amended): shipped Divisor personas are tool-owned
// (SC-FR-020) and rewritten by uf init whenever their content
// differs, so they are excluded and never produce pins. The result
// is sorted by File.
//
// The scan is read-only and fail-open (SC-FR-017). It never modifies
// any file, and glob, read, and parse failures are skipped silently
// rather than returned as errors: the check is advisory, so a
// skipped file degrades to "no warning" and can never fail the
// caller or change its exit status the way an error return would.
// This mirrors the resilience contract of warnStaleCommandRefs.
//
// It is the one exported convenience wrapper over the injectable
// core: it reads deployed files with os.ReadFile and compares
// against the embedded template set, the behavior every existing
// caller has always observed. Callers with their own injection
// seams (the uf doctor advisory, SC-FR-018) use
// FindStaleAgentModelPinsFS so per-package injection never becomes
// per-package reimplementation.
func FindStaleAgentModelPins(targetDir string) []StaleAgentModelPin {
	return FindStaleAgentModelPinsFS(targetDir, os.ReadFile, AgentTemplates())
}

// AgentTemplates returns the embedded agent templates as an fs.FS
// rooted at the agents template directory, so a template is
// addressed by the deployed file's basename — the comparison set
// and lookup key of the stale-pin scan (SC-FR-017). Callers that
// route the scan through their own injection seams (the uf doctor
// advisory, SC-FR-018) pass this FS to FindStaleAgentModelPinsFS,
// keeping one comparison core serving every surface.
func AgentTemplates() fs.FS {
	sub, err := fs.Sub(assets, agentTemplateAssetDir)
	if err != nil {
		// Unreachable: fs.Sub validates only path syntax, and
		// agentTemplateAssetDir is a valid constant over the
		// embedded set. Degrading to the un-rooted asset set rather
		// than panicking on an impossible misconfiguration keeps
		// the scan fail-open: basename lookups miss, every deployed
		// file resolves as an unknown template and is skipped — the
		// same skip the scan already applies to unreadable
		// templates.
		return assets
	}
	return sub
}

// agentAssetPath maps a deployed agent file's basename to its
// embedded asset path — the address space the scaffold ownership
// predicate isToolOwned is defined over (SC-FR-020). path.Join,
// never filepath.Join: embedded asset paths are forward-slash paths
// on every GOOS, and the OS-native separators filepath.Join emits on
// Windows would never match the predicate's prefixes.
func agentAssetPath(base string) string {
	return path.Join("opencode", "agents", base)
}

// FindStaleAgentModelPinsFS is the injectable core behind
// FindStaleAgentModelPins: readFile supplies the contents of the
// deployed agent files (os.ReadFile in the default scan), and
// templates is the agent template set, rooted at the template
// directory and keyed by the deployed file's basename (AgentTemplates
// supplies the embedded set). The user-owned scope, glob, fence
// parsing, comparison, sorting, and fail-open contract are identical
// to FindStaleAgentModelPins — this is the same scan with its inputs
// injected, not a second implementation — so the uf init warning and
// the uf doctor advisory (SC-FR-018) cannot drift apart, and the
// ownership exclusion below serves both surfaces at once.
func FindStaleAgentModelPinsFS(targetDir string, readFile func(string) ([]byte, error), templates fs.FS) []StaleAgentModelPin {
	// filepath.Join builds the deployed-file glob (never raw string
	// concatenation) and *.md matches direct children only.
	pattern := filepath.Join(targetDir, ".opencode", "agents", "*.md")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		// Fail-open: a glob error means no files to check, never a
		// failed caller.
		return nil
	}

	var pins []StaleAgentModelPin
	for _, match := range matches {
		// The template lookup key is the basename of the glob match,
		// resolved against the injected template set — never a path
		// derived from the deployed file's location.
		base := filepath.Base(match)

		// The scan covers only user-owned agent files (SC-FR-017 as
		// amended): shipped Divisor personas are tool-owned
		// (SC-FR-020) and rewritten by uf init whenever their
		// content differs, so a stale pin in them is self-healing
		// and warning about it is noise. Ownership lives in
		// isToolOwned, which the scaffold walk calls with embedded
		// asset paths; agentAssetPath maps the deployed basename
		// into that space.
		if isToolOwned(agentAssetPath(base)) {
			continue
		}

		// The template is resolved before reading the deployed file
		// so custom agents (no matching template) skip without file
		// I/O. The order is otherwise unobservable.
		tmplPinned, known := templateAgentModelPin(templates, base)
		if !known || tmplPinned {
			// No matching template (custom agent), an unusable
			// template, or a template that still pins model: none of
			// these is a stale pin.
			continue
		}

		model, pinned := deployedAgentModelPin(readFile, match)
		if !pinned {
			continue
		}
		pins = append(pins, StaleAgentModelPin{File: base, Model: model})
	}

	sort.Slice(pins, func(i, j int) bool { return pins[i].File < pins[j].File })
	return pins
}

// maxPinnedModelRunes bounds how much of a pinned model value the
// stale-pin warning prints, including the truncation ellipsis
// (SC-FR-017).
const maxPinnedModelRunes = 200

// warnStaleAgentModelPins prints an advisory block listing deployed
// agent files whose YAML frontmatter pins model while the embedded
// template for the same basename no longer sets one (SC-FR-017).
// Only user-owned agent files are listed: shipped Divisor personas
// are tool-owned (SC-FR-020) and excluded by the shared scan. Each
// line names the file and its pinned model value, sanitized to
// a single line, and the block states the files are user-owned so
// the pin must be removed by hand or kept on purpose. Nothing is
// printed when no stale pins exist.
//
// The path is non-fatal by construction, mirroring
// warnStaleCommandRefs: FindStaleAgentModelPins is read-only and
// swallows its own glob, read, and parse failures (each degrades to
// "no warning"), so there is no error to propagate into Run() and
// the Result is untouched; write errors below are discarded, so a
// broken writer costs a warning, never a failed init.
func warnStaleAgentModelPins(w io.Writer, targetDir string) {
	pins := FindStaleAgentModelPins(targetDir)
	if len(pins) == 0 {
		return
	}

	_, _ = fmt.Fprintln(w)
	_, _ = fmt.Fprintln(w, "⚠  Stale model pins in agent files:")
	for _, pin := range pins {
		// pin.File needs no sanitization: a pin is reported only
		// when the basename resolves against the embedded template
		// asset set, so it is always one of the tool's own known
		// file names. pin.Model is arbitrary frontmatter content.
		value := SanitizePinnedModel(pin.Model)
		_, _ = fmt.Fprintf(w, "    %s: %s\n", pin.File, value)
	}
	_, _ = fmt.Fprintln(w, "  These files are user-owned and not auto-updated.")
	_, _ = fmt.Fprintln(w, "  Remove the pin by hand or keep it on purpose; `uf init`")
	_, _ = fmt.Fprintln(w, "  never edits agent files.")
}

// SanitizePinnedModel renders a pinned model value safe for one
// output line: every control character (C0 controls including
// newlines, DEL, and C1 controls) collapses to a space, so a
// hostile frontmatter value cannot smuggle line breaks or terminal
// escape sequences into tool output, and the result is truncated
// to at most maxPinnedModelRunes runes. The truncation marker is
// the single-rune ellipsis (U+2026), so a truncated value keeps
// 199 content runes plus the marker and the printed value never
// exceeds the cap (SC-FR-017).
//
// Exported next to FindStaleAgentModelPins so the uf init warning
// and the uf doctor advisory (SC-FR-018) sanitize pinned values
// through one core and cannot drift apart.
func SanitizePinnedModel(model string) string {
	collapsed := strings.Map(func(r rune) rune {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return ' '
		}
		return r
	}, model)
	runes := []rune(collapsed)
	if len(runes) <= maxPinnedModelRunes {
		return collapsed
	}
	return string(runes[:maxPinnedModelRunes-1]) + "…"
}

// deployedAgentModelPin reads a deployed agent file through readFile
// and returns the model pin in its YAML frontmatter. Every failure
// mode — an unreadable file, missing frontmatter fences, malformed
// YAML, or a model value that is not a non-empty scalar string —
// collapses to ("", false). Swallowing these errors is safe because
// the caller treats a non-pin as "no warning": the check is advisory
// and must never fail uf init or change its exit status (SC-FR-017).
// readFile is injected so cross-package callers (the uf doctor
// advisory, SC-FR-018) can route the read through their own seam
// without duplicating the parse pipeline.
func deployedAgentModelPin(readFile func(string) ([]byte, error), path string) (string, bool) {
	data, err := readFile(path)
	if err != nil {
		return "", false
	}
	yamlText, ok := extractFrontmatterYAML(data)
	if !ok {
		return "", false
	}
	model, pinned, err := parseFrontmatterModelPin(yamlText)
	if err != nil {
		return "", false
	}
	return model, pinned
}

// templateAgentModelPin reports whether the agent template for the
// given basename, resolved from templates, pins model in its
// frontmatter. ok is false when no template matches the basename (a
// user-created custom agent) or when the template cannot be read or
// parsed: staleness is undefined in both cases, so the caller must
// skip the file rather than risk a false warning.
//
// The lookup key is the basename alone: templates is rooted at the
// agents template directory (see AgentTemplates), and a basename
// from filepath.Base is a single clean path element — a valid fs
// path on every GOOS, including Windows where a filepath.Join key
// would emit OS-native separators — so the key can never escape the
// template set.
func templateAgentModelPin(templates fs.FS, base string) (bool, bool) {
	data, err := fs.ReadFile(templates, base)
	if err != nil {
		return false, false
	}
	yamlText, hasFrontmatter := extractFrontmatterYAML(data)
	if !hasFrontmatter {
		// A template without frontmatter fences sets no model pin,
		// so the absence is confirmed rather than indeterminate.
		return false, true
	}
	// The template's own pinned value is irrelevant here; only its
	// presence or absence matters.
	_, tmplPinned, err := parseFrontmatterModelPin(yamlText)
	if err != nil {
		// Malformed template frontmatter leaves staleness
		// indeterminate; skip rather than risk a false warning.
		return false, false
	}
	return tmplPinned, true
}

// extractFrontmatterYAML returns the YAML text between the opening
// and closing frontmatter fences of a Markdown file. Fence matching
// follows the SC-FR-017 contract: the file's first line must be
// exactly "---", the frontmatter ends at the next line that is
// exactly "---", and CRLF line endings are normalized before
// matching. ok is false when the first line is not an opening fence
// or when no closing fence exists; such a file has no frontmatter
// and produces no pin detection.
func extractFrontmatterYAML(content []byte) (string, bool) {
	normalized := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return "", false
	}
	for i := 1; i < len(lines); i++ {
		if lines[i] == "---" {
			return strings.Join(lines[1:i], "\n"), true
		}
	}
	return "", false
}

// parseFrontmatterModelPin returns the model pin in YAML frontmatter
// text. pinned is true only when the top-level "model" key holds a
// non-empty scalar string: empty, null, commented, or non-string
// values are not pins, and a "model" key nested under another
// mapping is not a pin. err is non-nil when the text is malformed
// YAML; well-formed frontmatter without a model key is a confirmed
// absence and returns ("", false, nil).
func parseFrontmatterModelPin(yamlText string) (string, bool, error) {
	var fm map[string]any
	if err := yaml.Unmarshal([]byte(yamlText), &fm); err != nil {
		return "", false, fmt.Errorf("parse agent frontmatter YAML: %w", err)
	}
	value, present := fm["model"]
	if !present || value == nil {
		// Covers a missing key, an explicit null ("model:" with no
		// value, "model: null", "model: ~"), and empty frontmatter
		// (fm is nil, and reading a nil map is safe).
		return "", false, nil
	}
	model, isString := value.(string)
	if !isString || model == "" {
		return "", false, nil
	}
	return model, true, nil
}
