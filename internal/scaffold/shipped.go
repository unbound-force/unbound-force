package scaffold

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// shippedAssets holds the customized Speckit and OpenSpec files for the
// supported versions, at their repo paths, and the manifest that lists
// them. `make ship-spec-files` writes both.
//
//go:embed all:shipped
var shippedAssets embed.FS

const (
	shippedManifestSchema = 1
	shippedManifestName   = "manifest.json"
	// sourceShipped and sourceModel are the lock's source values.
	sourceShipped = "shipped"
	sourceModel   = "model"
)

// SupportedTools is the version pair this uf release ships files for.
type SupportedTools struct {
	Speckit  string
	OpenSpec string
	// Revision counts the content changes of the shipped files.
	Revision int
}

// matches reports whether both installed versions are the supported ones.
func (s SupportedTools) matches(speckit, openspec string) bool {
	return speckit == s.Speckit && openspec == s.OpenSpec
}

// shippedManifest is the content of shipped/manifest.json.
type shippedManifest struct {
	SchemaVersion      int                    `json:"schema_version"`
	Revision           int                    `json:"revision"`
	SpeckitVersion     string                 `json:"speckit_version"`
	OpenSpecVersion    string                 `json:"openspec_version"`
	InstructionsSHA256 string                 `json:"instructions_sha256"`
	Files              map[string]shippedFile `json:"files"`
}

// shippedFile describes one file. Embedding drops file modes, so the
// manifest records them.
type shippedFile struct {
	SHA256 string `json:"sha256"`
	Mode   string `json:"mode"` // octal
}

// shippedSet is a validated manifest with the content of its files.
type shippedSet struct {
	SupportedTools
	instructionsSHA256 string
	files              map[string]stagedFile
}

// SupportedToolVersions returns the Speckit and OpenSpec versions this
// uf release supports.
func SupportedToolVersions() (SupportedTools, error) {
	set, err := embeddedShippedSet()
	if err != nil {
		return SupportedTools{}, err
	}
	return set.SupportedTools, nil
}

func embeddedShippedSet() (*shippedSet, error) {
	sub, err := fs.Sub(shippedAssets, "shipped")
	if err != nil {
		return nil, fmt.Errorf("open shipped files: %w", err)
	}
	return loadShippedSet(sub)
}

var fullToolVersion = regexp.MustCompile(`^(?:` + toolVersionPattern.String() + `)$`)

// loadShippedSet reads and checks the manifest and every file it lists.
func loadShippedSet(fsys fs.FS) (*shippedSet, error) {
	raw, err := fs.ReadFile(fsys, shippedManifestName)
	if err != nil {
		return nil, fmt.Errorf("read shipped manifest: %w", err)
	}
	var m shippedManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("parse shipped manifest: %w", err)
	}
	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("shipped manifest: %w", err)
	}

	set := &shippedSet{
		SupportedTools:     SupportedTools{Speckit: m.SpeckitVersion, OpenSpec: m.OpenSpecVersion, Revision: m.Revision},
		instructionsSHA256: m.InstructionsSHA256,
		files:              make(map[string]stagedFile, len(m.Files)),
	}
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == shippedManifestName {
			return err
		}
		f, ok := m.Files[p]
		if !ok {
			return fmt.Errorf("%s is not in the manifest", p)
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if sha256Hex(data) != f.SHA256 {
			return fmt.Errorf("%s does not match its sha256", p)
		}
		mode, err := f.mode()
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		set.files[p] = stagedFile{path: p, data: data, mode: mode}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("shipped files: %w", err)
	}
	for p := range m.Files {
		if _, ok := set.files[p]; !ok {
			return nil, fmt.Errorf("shipped files: %s is missing", p)
		}
	}
	return set, nil
}

func (m *shippedManifest) validate() error {
	if m.SchemaVersion != shippedManifestSchema {
		return fmt.Errorf("schema_version is %d; this uf reads %d", m.SchemaVersion, shippedManifestSchema)
	}
	if m.Revision < 1 {
		return fmt.Errorf("invalid revision %d", m.Revision)
	}
	if !fullToolVersion.MatchString(m.SpeckitVersion) {
		return fmt.Errorf("invalid speckit_version %q", m.SpeckitVersion)
	}
	if !fullToolVersion.MatchString(m.OpenSpecVersion) {
		return fmt.Errorf("invalid openspec_version %q", m.OpenSpecVersion)
	}
	if !sha256Pattern.MatchString(m.InstructionsSHA256) {
		return errors.New("invalid instructions_sha256")
	}
	if len(m.Files) == 0 {
		return errors.New("lists no files")
	}
	for p, f := range m.Files {
		if !filepath.IsLocal(p) || path.Clean(p) != p || strings.Contains(p, `\`) {
			return fmt.Errorf("path %q is not a plain path inside the repo", p)
		}
		if !sha256Pattern.MatchString(f.SHA256) {
			return fmt.Errorf("invalid sha256 for %q", p)
		}
		if _, err := f.mode(); err != nil {
			return fmt.Errorf("%q: %w", p, err)
		}
	}
	return nil
}

// mode parses the octal mode. Only permission bits that a regular
// repo file has are valid.
func (f shippedFile) mode() (fs.FileMode, error) {
	n, err := strconv.ParseUint(f.Mode, 8, 32)
	if err != nil || (n != 0o644 && n != 0o755) {
		return 0, fmt.Errorf("invalid mode %q", f.Mode)
	}
	return fs.FileMode(n), nil
}

// encode renders the manifest with stable key order and a final newline.
func (m *shippedManifest) encode() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, fmt.Errorf("encode shipped manifest: %w", err)
	}
	return buf.Bytes(), nil
}
