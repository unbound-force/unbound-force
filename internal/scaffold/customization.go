package scaffold

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// CustomizationLockPath is the committed lock file that records the
// customized Speckit and OpenSpec files, relative to the repo root.
const CustomizationLockPath = ".uf/init.lock.json"

const (
	customizationLockSchema = 1
	customizationPrompt     = "opencode/commands/uf.init.md"
	commandsPrefix          = ".opencode/commands/"
	skillsPrefix            = ".opencode/skills/"
	taskstoissuesPath       = commandsPrefix + "speckit.taskstoissues.md"
)

// LockedFile records one file as the last refresh wrote it, or as its
// owner accepted it.
type LockedFile struct {
	SHA256 string `json:"sha256"`
	// Accepted marks a deliberate edit that a refresh never overwrites.
	Accepted bool `json:"accepted,omitempty"`
}

// CustomizationLock is the content of CustomizationLockPath.
type CustomizationLock struct {
	SchemaVersion      int    `json:"schema_version"`
	UFVersion          string `json:"uf_version"`
	SpeckitVersion     string `json:"speckit_version"`
	OpenSpecVersion    string `json:"openspec_version"`
	InstructionsSHA256 string `json:"instructions_sha256"`
	// Source says where the files came from: "shipped" or "model".
	// Locks from before shipped files have none, which means "model".
	Source string `json:"source,omitempty"`
	// Revision is the shipped files' revision; only set with "shipped".
	Revision int                   `json:"revision,omitempty"`
	Files    map[string]LockedFile `json:"files"`
}

// RuleProblem is one rule that a customized file breaks.
type RuleProblem struct {
	File string
	Rule string
	// Misplaced is true when the rule is in a file it does not belong
	// to, and false when a file that needs the rule lacks it.
	Misplaced bool
}

// String describes the problem in one line.
func (p RuleProblem) String() string {
	if p.Misplaced {
		return fmt.Sprintf("%s: has the %s, which do not belong there", p.File, p.Rule)
	}
	return fmt.Sprintf("%s: lacks the %s", p.File, p.Rule)
}

// VersionDrift compares the tool version in the lock with the installed one.
type VersionDrift struct {
	Tool      string
	Locked    string
	Installed string
}

// UnsupportedVersion is an installed tool version that this uf does not
// ship files for.
type UnsupportedVersion struct {
	Tool      string
	Installed string
	Supported string
}

// CustomizationStatus compares a repo with its lock file and the rules.
type CustomizationStatus struct {
	// Present is true when the repo has a lock or any customized file.
	Present bool
	Lock    *CustomizationLock
	// Edited lists locked files whose content differs from the lock,
	// including deleted ones.
	Edited []string
	// Accepted lists files recorded as deliberate edits.
	Accepted []string
	// Behind lists tools installed at a newer version than the lock's.
	Behind []VersionDrift
	// Ahead lists tools installed at an older version than the lock's.
	Ahead               []VersionDrift
	InstructionsChanged bool
	// SupportedTools is what this uf ships files for.
	SupportedTools SupportedTools
	// Supported is true when both installed versions are the supported
	// ones. A version that was not given is not supported.
	Supported bool
	// Unsupported lists installed versions that differ from the
	// supported ones.
	Unsupported []UnsupportedVersion
	// NewerUF is true when the files are a later shipped revision than
	// this uf's.
	NewerUF bool
	// ScriptFixes lists unedited locked Speckit scripts that lack the
	// shellcheck fixes uf applies to stock scripts.
	ScriptFixes  []string
	RuleProblems []RuleProblem
}

// FromModel reports whether a model run wrote the locked files.
func (s *CustomizationStatus) FromModel() bool {
	return s.Lock != nil && s.Lock.Source != sourceShipped
}

// OlderRevision reports whether the locked files are an earlier shipped
// revision than this uf's.
func (s *CustomizationStatus) OlderRevision() bool {
	return s.Lock != nil && !s.FromModel() && s.Lock.Revision < s.SupportedTools.Revision
}

// shippedFilesNewer reports whether the shipped files should replace
// the locked ones. Files from a newer tool version are never replaced.
func (s *CustomizationStatus) shippedFilesNewer() bool {
	return s.Supported && len(s.Ahead) == 0 && (s.FromModel() || s.OlderRevision())
}

// customizationRule is text that /uf.init adds. phrases are compared
// after normalizeRuleText; the first identifies the rule.
type customizationRule struct {
	name    string
	phrases []string
	files   []string
	// exclusive rules must not appear in any other customized file.
	exclusive bool
}

func commandFiles(names ...string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, commandsPrefix+n+".md")
	}
	return out
}

func skillFiles(names ...string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, skillsPrefix+n+"/SKILL.md")
	}
	return out
}

// customizationRules lists what /uf.init must add and where. Keep it in
// step with .opencode/commands/uf.init.md: a test checks each phrase
// against those instructions.
func customizationRules() []customizationRule {
	specPhase := commandFiles("speckit.specify", "speckit.clarify", "speckit.plan",
		"speckit.tasks", "speckit.checklist")
	analyze := commandFiles("speckit.analyze")
	propose := append(commandFiles("opsx-propose"), skillFiles("openspec-propose")...)
	apply := append(commandFiles("opsx-apply"), skillFiles("openspec-apply-change")...)
	archive := append(commandFiles("opsx-archive"), skillFiles("openspec-archive-change")...)
	explore := skillFiles("openspec-explore")

	return []customizationRule{
		{"spec-phase guardrails", []string{
			"never modify source code — this command updates spec artifacts only",
			"defeats the purpose of the spec-first workflow",
			"`.specify/feature.json` (`/speckit.specify` only",
			"dewey_semantic_search",
			".specify/memory/constitution.md",
		}, specPhase, true},
		{"STOP HERE instructions", []string{
			"stop here. do not proceed to implementation",
			"the steps above are the whole job",
			// After every step, or the command stops without doing them.
			"when they are ready to implement. ## guardrails",
		}, slices.Concat(specPhase, analyze), true},
		{"analysis guardrails", []string{
			"this command is read-only. do not modify any files.",
			"dewey_semantic_search",
			".specify/memory/constitution.md",
		}, analyze, true},
		{"implementation guardrails", []string{
			"this command writes source code",
			"dewey_semantic_search",
			".specify/memory/constitution.md",
			"/uf.review-council",
		}, commandFiles("speckit.implement"), true},
		{"constitution guardrails", []string{
			"the only file this command may write is `.specify/memory/constitution.md`",
			"dewey_semantic_search",
			".specify/memory/constitution.md",
		}, commandFiles("speckit.constitution"), true},
		{"issue creation guardrails", []string{
			"this command creates github issues via the mcp api",
		}, []string{taskstoissuesPath}, true},
		{"OpenSpec proposal guardrails", []string{
			"never implement code changes",
		}, commandFiles("opsx-propose"), false},
		{"branch creation checks", []string{
			"git checkout -b opsx/<name>",
			"git status --short",
		}, propose, false},
		{"branch validation checks", []string{
			"must be on branch `opsx/<change-name>`",
		}, apply, false},
		{"commit and return-to-main steps", []string{
			"git checkout main",
			"git add",
			"git commit",
		}, archive, false},
		{"branch switch confirmation", []string{
			"don't switch branches without confirmation",
		}, explore, false},
		{"Dewey steps", []string{
			"dewey_semantic_search",
		}, slices.Concat(propose, apply, explore), false},
		{"Dewey availability tiers", []string{
			"tier 3", "tier 2", "tier 1",
		}, slices.Concat(skillFiles("openspec-propose", "openspec-apply-change"), explore), false},
	}
}

var ruleMarkup = strings.NewReplacer("*", "", "’", "'", "\n>", "\n")

// normalizeRuleText drops emphasis marks, quote prefixes, case and line
// breaks, which a model may change without changing a rule.
func normalizeRuleText(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(ruleMarkup.Replace(s)), " "))
}

// checkRules reports the rules that files, keyed by repo path, break. A
// file a rule needs that is absent from files counts as lacking it.
func checkRules(files map[string][]byte) []RuleProblem {
	text := make(map[string]string, len(files))
	for path, data := range files {
		text[path] = normalizeRuleText(string(data))
	}

	var problems []RuleProblem
	for _, rule := range customizationRules() {
		for _, path := range rule.files {
			for _, phrase := range rule.phrases {
				if !strings.Contains(text[path], phrase) {
					problems = append(problems, RuleProblem{File: path, Rule: rule.name})
					break
				}
			}
		}
		if !rule.exclusive {
			continue
		}
		for path, t := range text {
			if !slices.Contains(rule.files, path) && strings.Contains(t, rule.phrases[0]) {
				problems = append(problems, RuleProblem{File: path, Rule: rule.name, Misplaced: true})
			}
		}
	}
	sort.Slice(problems, func(i, j int) bool {
		if problems[i].File != problems[j].File {
			return problems[i].File < problems[j].File
		}
		return problems[i].Rule < problems[j].Rule
	})
	return problems
}

// checkStockKept reports whether got still holds stock: the same
// frontmatter, and every non-blank line in order. Indentation is
// ignored, because list text is re-indented when steps are added.
func checkStockKept(stock, got []byte) error {
	stockFront, stockBody := splitFrontmatter(string(stock))
	gotFront, gotBody := splitFrontmatter(string(got))
	if stockFront != gotFront {
		return errors.New("frontmatter differs from the stock file")
	}
	gotLines := strings.Split(gotBody, "\n")
	next := 0
	for _, line := range strings.Split(stockBody, "\n") {
		want := strings.TrimSpace(line)
		if want == "" {
			continue
		}
		for next < len(gotLines) && strings.TrimSpace(gotLines[next]) != want {
			next++
		}
		if next == len(gotLines) {
			return fmt.Errorf("stock line is missing or moved: %q", want)
		}
		next++
	}
	return nil
}

// splitFrontmatter separates a leading YAML frontmatter block, with its
// delimiters, from the rest of a Markdown file.
func splitFrontmatter(s string) (front, body string) {
	if !strings.HasPrefix(s, "---\n") {
		return "", s
	}
	end := strings.Index(s[4:], "\n---\n")
	if end < 0 {
		return "", s
	}
	end += 4 + len("\n---\n")
	return s[:end], s[end:]
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// customizationInstructions returns the embedded /uf.init prompt and its hash.
func customizationInstructions() ([]byte, string, error) {
	data, err := assetContent(customizationPrompt)
	if err != nil {
		return nil, "", fmt.Errorf("read embedded %s: %w", customizationPrompt, err)
	}
	return data, sha256Hex(data), nil
}

var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// parseCustomizationLock decodes and validates lock file content.
func parseCustomizationLock(data []byte) (*CustomizationLock, error) {
	var lock CustomizationLock
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, fmt.Errorf("parse %s: %w", CustomizationLockPath, err)
	}
	if lock.SchemaVersion != customizationLockSchema {
		return nil, fmt.Errorf("%s has schema_version %d; this uf reads %d",
			CustomizationLockPath, lock.SchemaVersion, customizationLockSchema)
	}
	for path, f := range lock.Files {
		if !filepath.IsLocal(path) {
			return nil, fmt.Errorf("%s names a path outside the repo: %q", CustomizationLockPath, path)
		}
		if !sha256Pattern.MatchString(f.SHA256) {
			return nil, fmt.Errorf("%s has an invalid sha256 for %q", CustomizationLockPath, path)
		}
	}
	return &lock, nil
}

// encode renders the lock with stable key order and a final newline.
func (l *CustomizationLock) encode() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(l); err != nil {
		return nil, fmt.Errorf("encode %s: %w", CustomizationLockPath, err)
	}
	return buf.Bytes(), nil
}

// readIfExists returns nil content and no error for an absent file.
func readIfExists(root *os.Root, path string) ([]byte, error) {
	data, err := root.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return data, nil
}

// InspectCustomizations compares targetDir with its lock file and the
// rules. It runs no commands: the caller passes the installed Speckit
// and OpenSpec versions, or "" to leave one uncompared.
func InspectCustomizations(targetDir, speckitVersion, openspecVersion string) (*CustomizationStatus, error) {
	root, err := os.OpenRoot(targetDir)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", targetDir, err)
	}
	defer func() { _ = root.Close() }()
	shipped, err := embeddedShippedSet()
	if err != nil {
		return nil, err
	}
	return inspectCustomizations(root, speckitVersion, openspecVersion, shipped)
}

func inspectCustomizations(root *os.Root, speckitVersion, openspecVersion string, shipped *shippedSet) (*CustomizationStatus, error) {
	status := &CustomizationStatus{
		SupportedTools: shipped.SupportedTools,
		Supported:      shipped.matches(speckitVersion, openspecVersion),
	}
	for _, v := range []UnsupportedVersion{
		{"Speckit", speckitVersion, shipped.Speckit},
		{"OpenSpec", openspecVersion, shipped.OpenSpec},
	} {
		if v.Installed != "" && v.Installed != v.Supported {
			status.Unsupported = append(status.Unsupported, v)
		}
	}
	raw, err := readIfExists(root, CustomizationLockPath)
	if err != nil {
		return nil, err
	}
	if raw != nil {
		if status.Lock, err = parseCustomizationLock(raw); err != nil {
			return nil, err
		}
		status.Present = true
		status.NewerUF = !status.FromModel() && status.Lock.Revision > shipped.Revision
		if err := status.compareLock(root, speckitVersion, openspecVersion); err != nil {
			return nil, err
		}
	}

	files, err := customizedFiles(root, status.Lock)
	if err != nil {
		return nil, err
	}
	if len(files) > 0 {
		status.Present = true
	}
	if status.Present {
		status.RuleProblems = checkRules(files)
	}
	return status, nil
}

func (s *CustomizationStatus) compareLock(root *os.Root, speckitVersion, openspecVersion string) error {
	for path, f := range s.Lock.Files {
		data, err := readIfExists(root, path)
		if err != nil {
			return err
		}
		switch {
		case data == nil:
			s.Edited = append(s.Edited, path)
		case sha256Hex(data) == f.SHA256:
			if !f.Accepted && isSpeckitScript(path) && string(fixScriptLint(data)) != string(data) {
				s.ScriptFixes = append(s.ScriptFixes, path)
			}
		case isSpeckitScript(path) && !f.Accepted && sha256Hex(fixScriptLint(data)) == f.SHA256:
			// uf init's own keep-mode `specify init --integration none`
			// writes this stock script over the locked, fixed one when a
			// fresh clone lacks .specify/scripts. Content that fixes back
			// to the locked bytes is not a user edit: a refresh restores
			// the fixed version instead of stopping.
			s.ScriptFixes = append(s.ScriptFixes, path)
		default:
			s.Edited = append(s.Edited, path)
		}
		if f.Accepted {
			s.Accepted = append(s.Accepted, path)
		}
	}
	sort.Strings(s.Edited)
	sort.Strings(s.Accepted)
	sort.Strings(s.ScriptFixes)

	for _, d := range []VersionDrift{
		{"Speckit", s.Lock.SpeckitVersion, speckitVersion},
		{"OpenSpec", s.Lock.OpenSpecVersion, openspecVersion},
	} {
		if d.Installed == "" {
			continue
		}
		switch compareToolVersions(d.Installed, d.Locked) {
		case 1:
			s.Behind = append(s.Behind, d)
		case -1:
			s.Ahead = append(s.Ahead, d)
		}
	}

	_, hash, err := customizationInstructions()
	if err != nil {
		return err
	}
	// A newer uf has other instructions; that is no reason to go back.
	s.InstructionsChanged = hash != s.Lock.InstructionsSHA256 && !s.NewerUF
	return nil
}

// customizedFiles reads the files the rules cover: those the rules name
// and any other command or skill in the lock.
func customizedFiles(root *os.Root, lock *CustomizationLock) (map[string][]byte, error) {
	paths := map[string]bool{}
	for _, rule := range customizationRules() {
		for _, p := range rule.files {
			paths[p] = true
		}
	}
	if lock != nil {
		for p := range lock.Files {
			if isCustomizable(p) {
				paths[p] = true
			}
		}
	}
	files := map[string][]byte{}
	for p := range paths {
		data, err := readIfExists(root, p)
		if err != nil {
			return nil, err
		}
		if data != nil {
			files[p] = data
		}
	}
	return files, nil
}

// isCustomizable reports whether /uf.init may change the generated file.
func isCustomizable(path string) bool {
	return strings.HasPrefix(path, commandsPrefix) || strings.HasPrefix(path, skillsPrefix)
}

// toolVersionPattern matches x.y.z with an optional pre-release or build
// suffix, as npm (1.2.3-beta.1) and PyPI (1.2.3rc1, 1.2.3.dev0) write it.
var toolVersionPattern = regexp.MustCompile(`\d+\.\d+\.\d+(?:[-+.]?[0-9A-Za-z]+)*`)

// ParseToolVersion extracts the first x.y.z version, with its suffix,
// from a tool's --version output, or returns "".
func ParseToolVersion(output string) string {
	return toolVersionPattern.FindString(output)
}

var versionNumbers = regexp.MustCompile(`^\d+\.\d+\.\d+`)

// compareToolVersions returns 1, 0 or -1 for the numbers of the x.y.z
// versions a and b, without their suffixes. A part that is missing
// counts as 0.
func compareToolVersions(a, b string) int {
	pa, pb := strings.Split(versionNumbers.FindString(a), "."), strings.Split(versionNumbers.FindString(b), ".")
	part := func(p []string, i int) int {
		if i >= len(p) {
			return 0
		}
		n, err := strconv.Atoi(p[i])
		if err != nil {
			return 0
		}
		return n
	}
	for i := range 3 {
		if x, y := part(pa, i), part(pb, i); x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

// AcceptCustomizations records the current content of the locked files
// in paths as deliberate edits. It changes only the lock file.
func AcceptCustomizations(targetDir string, paths []string) error {
	root, err := os.OpenRoot(targetDir)
	if err != nil {
		return fmt.Errorf("open %s: %w", targetDir, err)
	}
	defer func() { _ = root.Close() }()

	shipped, err := embeddedShippedSet()
	if err != nil {
		return err
	}
	status, err := inspectCustomizations(root, "", "", shipped)
	if err != nil {
		return err
	}
	if status.Lock == nil {
		return fmt.Errorf("%s not found: run uf init first", CustomizationLockPath)
	}
	for _, p := range paths {
		p = filepath.ToSlash(filepath.Clean(p))
		if _, ok := status.Lock.Files[p]; !ok {
			return fmt.Errorf("%s is not in %s", p, CustomizationLockPath)
		}
		for _, problem := range status.RuleProblems {
			if problem.File == p {
				return fmt.Errorf("cannot accept %s", problem)
			}
		}
		data, err := root.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		status.Lock.Files[p] = LockedFile{SHA256: sha256Hex(data), Accepted: true}
	}
	encoded, err := status.Lock.encode()
	if err != nil {
		return err
	}
	return installFiles(root, []stagedFile{{path: CustomizationLockPath, data: encoded, mode: 0o644}})
}
