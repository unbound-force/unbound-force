package scaffold

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
)

// ShippedDir holds the shipped files, relative to this repo's root.
const ShippedDir = "internal/scaffold/shipped"

// GenerateShippedFiles regenerates ShippedDir in the source checkout
// opts.TargetDir with the installed Speckit and OpenSpec versions, and
// runs the model through OpenCode. It returns the manifest's versions
// and revision, and false when the result equals the existing files.
func GenerateShippedFiles(opts CustomizationOptions) (SupportedTools, bool, error) {
	opts.defaults()
	ctx, cancel := context.WithTimeout(context.Background(), customizationTimeout)
	defer cancel()

	speckit, openspec, err := opts.toolVersions(ctx)
	if err != nil {
		return SupportedTools{}, false, err
	}
	root, err := os.OpenRoot(opts.TargetDir)
	if err != nil {
		return SupportedTools{}, false, fmt.Errorf("open %s: %w", opts.TargetDir, err)
	}
	defer func() { _ = root.Close() }()
	old, err := readShippedDir(root)
	if err != nil {
		return SupportedTools{}, false, err
	}

	result, err := opts.stage(ctx, root)
	if err != nil {
		return SupportedTools{}, false, err
	}
	m, files, err := newShippedManifest(old, result)
	if err != nil {
		return SupportedTools{}, false, err
	}
	m.SpeckitVersion, m.OpenSpecVersion = speckit, openspec
	changed := !old.equal(m, files)
	if changed {
		m.Revision++
		err = writeShippedDir(root, m, files)
	}
	return SupportedTools{speckit, openspec, m.Revision}, changed && err == nil, err
}

// newShippedManifest describes the generated files, still with the old
// revision. An old file stays when its content is the same.
func newShippedManifest(old *shippedDirContent, result *stageResult) (*shippedManifest, map[string]stagedFile, error) {
	files, err := installableFiles(result.stock, result.after)
	if err != nil {
		return nil, nil, err
	}
	m := &shippedManifest{
		SchemaVersion:      shippedManifestSchema,
		Revision:           old.manifest.Revision,
		InstructionsSHA256: result.instructionsSHA256,
		Files:              map[string]shippedFile{},
	}
	for p, f := range files {
		if o, ok := old.files[p]; ok && sameGenerated(p, o, f.data) {
			f.data = o
			files[p] = f
		}
		m.Files[p] = shippedFile{SHA256: sha256Hex(f.data), Mode: fmt.Sprintf("%04o", normalMode(f.mode))}
	}
	return m, files, nil
}

// CheckShippedFiles compares the shipped files with what the installed
// Speckit and OpenSpec, which must be the supported versions, generate.
// It runs no model. The result lists the problems.
func CheckShippedFiles(opts CustomizationOptions) ([]string, error) {
	opts.defaults()
	ctx, cancel := context.WithTimeout(context.Background(), customizationTimeout)
	defer cancel()

	if err := opts.checkStrict(ctx); err != nil {
		return nil, err
	}
	shipped, err := opts.shippedSet()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "uf-shipped-")
	if err != nil {
		return nil, fmt.Errorf("create staging directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := opts.generateStock(ctx, dir); err != nil {
		return nil, err
	}
	all, err := snapshotStaging(dir)
	if err != nil {
		return nil, err
	}
	stock, err := installableFiles(all, all)
	if err != nil {
		return nil, err
	}
	return compareWithStock(stock, shipped.files), nil
}

// compareWithStock lists where the shipped files lost stock text, or
// differ in files that /uf.init does not customize.
func compareWithStock(stock, shipped map[string]stagedFile) []string {
	var problems []string
	for p, want := range stock {
		got, ok := shipped[p]
		switch {
		case !ok:
			problems = append(problems, p+": not shipped")
		case isCustomizable(p):
			if err := checkStockKept(want.data, got.data); err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", p, err))
			}
		case !sameGenerated(p, want.data, got.data):
			problems = append(problems, p+": differs from the stock file")
		case normalMode(want.mode) != got.mode:
			problems = append(problems, fmt.Sprintf("%s: mode is %04o, stock has %04o", p, got.mode, normalMode(want.mode)))
		}
	}
	for p := range shipped {
		// No tool generates this command; it starts from the repo's copy.
		if _, ok := stock[p]; !ok && p != taskstoissuesPath {
			problems = append(problems, p+": shipped, but not generated")
		}
	}
	slices.Sort(problems)
	return problems
}

// installableFiles returns the files a refresh would write to a repo
// that has none.
func installableFiles(stock, after map[string]stagedFile) (map[string]stagedFile, error) {
	dir, err := os.MkdirTemp("", "uf-empty-")
	if err != nil {
		return nil, fmt.Errorf("create empty directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	empty, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open empty directory: %w", err)
	}
	defer func() { _ = empty.Close() }()
	selected, err := selectFiles(empty, stock, after, &CustomizationStatus{}, &CustomizationLock{Files: map[string]LockedFile{}})
	if err != nil {
		return nil, err
	}
	files := make(map[string]stagedFile, len(selected))
	for _, f := range selected {
		files[f.path] = f
	}
	return files, nil
}

// sameGenerated reports whether two versions of a generated file hold
// the same content. Speckit's JSON metadata records times, and lists
// files in the order the file system returns them; neither counts.
func sameGenerated(p string, a, b []byte) bool {
	if bytes.Equal(a, b) {
		return true
	}
	if path.Ext(p) != ".json" {
		return false
	}
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(withoutTimes(x), withoutTimes(y))
}

// withoutTimes removes the recorded times from decoded JSON.
func withoutTimes(v any) any {
	switch v := v.(type) {
	case map[string]any:
		delete(v, "installed_at")
		delete(v, "updated_at")
		for _, item := range v {
			withoutTimes(item)
		}
	case []any:
		for _, item := range v {
			withoutTimes(item)
		}
	}
	return v
}

// normalMode reduces a mode to what git records, so the result does not
// depend on the umask.
func normalMode(mode fs.FileMode) fs.FileMode {
	if mode&0o100 != 0 {
		return 0o755
	}
	return 0o644
}

// shippedDirContent is what ShippedDir held before a generation.
type shippedDirContent struct {
	manifest shippedManifest
	files    map[string][]byte
}

// equal reports whether the content is what m and files describe, apart
// from the revision.
func (c *shippedDirContent) equal(m *shippedManifest, files map[string]stagedFile) bool {
	o := &c.manifest
	return m.SpeckitVersion == o.SpeckitVersion && m.OpenSpecVersion == o.OpenSpecVersion &&
		m.InstructionsSHA256 == o.InstructionsSHA256 && maps.Equal(m.Files, o.Files) &&
		maps.EqualFunc(c.files, files, func(a []byte, b stagedFile) bool { return string(a) == string(b.data) })
}

// readShippedDir reads the previous files. It does not validate them,
// because generating is how a broken or outdated set is repaired. Only
// the manifest must parse, or its revision would be lost.
func readShippedDir(root *os.Root) (*shippedDirContent, error) {
	c := &shippedDirContent{files: map[string][]byte{}}
	raw, err := readIfExists(root, ShippedDir+"/"+shippedManifestName)
	if err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, fmt.Errorf("%s/%s not found: run this in the uf source checkout", ShippedDir, shippedManifestName)
	}
	if err := json.Unmarshal(raw, &c.manifest); err != nil {
		return nil, fmt.Errorf("parse %s/%s: %w", ShippedDir, shippedManifestName, err)
	}
	sub, err := fs.Sub(root.FS(), ShippedDir)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", ShippedDir, err)
	}
	err = fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == shippedManifestName {
			return err
		}
		c.files[p], err = fs.ReadFile(sub, p)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ShippedDir, err)
	}
	return c, nil
}

// writeShippedDir replaces the content of ShippedDir. The manifest goes
// last, so an interrupted write fails the tests instead of passing.
func writeShippedDir(root *os.Root, m *shippedManifest, files map[string]stagedFile) error {
	encoded, err := m.encode()
	if err != nil {
		return err
	}
	if err := root.RemoveAll(ShippedDir); err != nil {
		return fmt.Errorf("clear %s: %w", ShippedDir, err)
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if err := installFile(root, stagedFile{path: ShippedDir + "/" + p, data: files[p].data, mode: normalMode(files[p].mode)}); err != nil {
			return err
		}
	}
	return installFile(root, stagedFile{path: ShippedDir + "/" + shippedManifestName, data: encoded, mode: 0o644})
}

// CheckSupportedTools returns an error unless the installed Speckit and
// OpenSpec are the versions this uf ships files for. A repo that opts
// out of these files passes. It changes nothing.
func CheckSupportedTools(opts CustomizationOptions) error {
	opts.defaults()
	ctx, cancel := context.WithTimeout(context.Background(), customizationTimeout)
	defer cancel()
	if opts.optOut() != "" {
		return nil
	}
	return opts.checkStrict(ctx)
}

func (o *CustomizationOptions) checkStrict(ctx context.Context) error {
	shipped, err := o.shippedSet()
	if err != nil {
		return err
	}
	var problems []string
	for _, tool := range []struct{ command, name, supported string }{
		{"specify", "Speckit", shipped.Speckit},
		{"openspec", "OpenSpec", shipped.OpenSpec},
	} {
		found := "is not installed"
		if _, err := o.LookPath(tool.command); err == nil {
			version, err := o.toolVersion(ctx, tool.command)
			if err != nil {
				return err
			}
			if version == tool.supported {
				continue
			}
			found = version + " is installed"
		}
		problems = append(problems, fmt.Sprintf("%s %s, this uf supports %s", tool.name, found, tool.supported))
	}
	if len(problems) > 0 {
		return errors.New("unsupported tool versions: " + strings.Join(problems, "; "))
	}
	return nil
}
