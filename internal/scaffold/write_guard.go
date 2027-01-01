package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// checkWritePath verifies that writing to path keeps the write inside root's
// directory tree (SC-FR-025): a symlinked path whose resolution escapes root
// MUST be refused, and a resolution that revisits a symlink already followed
// on the same resolution — a symlink loop, including loops through
// intermediate directories — MUST be refused exactly like an escape. Both
// refusals name the offending path.
//
// Resolution is component-based rather than a single filepath.EvalSymlinks
// call so loops are attributed to the offending symlink instead of surfacing
// as an opaque kernel error, and so a missing trailing tail (directories and
// file the write is about to create) is accepted: nothing below a
// non-existent component can redirect the write.
func checkWritePath(root, path string) error {
	resolvedRoot, err := resolveWritePath(root, make(map[string]bool))
	if err != nil {
		return fmt.Errorf("resolve scaffold target %s: %w", root, err)
	}
	resolved, err := resolveWritePath(path, make(map[string]bool))
	if err != nil {
		return err
	}
	if resolved != resolvedRoot && !strings.HasPrefix(resolved, resolvedRoot+string(filepath.Separator)) {
		return fmt.Errorf("refusing write outside the target directory: %s resolves to %s", path, resolved)
	}
	return nil
}

// refuseGuardedWrite applies the symlink-guard verdict (SC-FR-025) for a
// managed-file writer: when checkWritePath refuses path, it returns the
// "failed" subToolResult carrying the refusal and true, for the caller to
// return immediately; otherwise it returns a zero result and false.
func refuseGuardedWrite(opts *Options, name, path string) (result subToolResult, refused bool) {
	guardErr := checkWritePath(opts.TargetDir, path)
	if guardErr == nil {
		return subToolResult{}, false
	}
	return subToolResult{
		name:   name,
		action: "failed",
		err:    guardErr,
		detail: fmt.Sprintf("refusing to write: %v", guardErr),
	}, true
}

// createAssetDir enforces the SC-FR-025 symlink guard for an embedded
// asset write — refusing a path whose resolution escapes the target
// directory or loops before anything is created — and then creates the
// file's parent directory.
func createAssetDir(targetDir, outPath string) error {
	if guardErr := checkWritePath(targetDir, outPath); guardErr != nil {
		return fmt.Errorf("write %s: %w", outPath, guardErr)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create directory %s: %w", filepath.Dir(outPath), err)
	}
	return nil
}

// createEmptyDirs guards and creates the workspace's empty marker
// directories (SC-FR-025): each path is refused when its resolution
// escapes the target directory or loops before anything is created.
func createEmptyDirs(targetDir string, dirs []string) error {
	for _, d := range dirs {
		if guardErr := checkWritePath(targetDir, d); guardErr != nil {
			return fmt.Errorf("create directory %s: %w", d, guardErr)
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("create directory %s: %w", d, err)
		}
	}
	return nil
}

// resolveWritePath resolves path to its real location on disk. visited
// tracks every symlink node followed during this resolution; encountering
// one twice is a loop and is refused naming the symlink. The walk starts at
// the filesystem root (relative paths are anchored at the working
// directory): symlinks are read and their target components spliced onto
// the work stack — relative targets resolve against the containing
// directory, absolute targets restart from the filesystem root — real
// directories are descended, and the first missing component ends
// resolution with the not-yet-existing tail appended lexically, because a
// write through a missing component creates it and nothing below can
// redirect the write.
func resolveWritePath(path string, visited map[string]bool) (string, error) {
	cleaned := filepath.Clean(path)
	if !filepath.IsAbs(cleaned) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", path, err)
		}
		cleaned = filepath.Join(cwd, cleaned)
	}

	current := string(filepath.Separator)
	stack := splitPathComponents(cleaned)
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
				// The write creates this component and everything below
				// it; a missing tail cannot redirect the write.
				return filepath.Join(append([]string{next}, stack...)...), nil
			}
			return "", fmt.Errorf("resolve %s: %w", next, lerr)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			current = next
			continue
		}
		if visited[next] {
			return "", fmt.Errorf("symlink loop refused: %s revisits a symlink already followed on this resolution", next)
		}
		visited[next] = true
		target, rerr := os.Readlink(next)
		if rerr != nil {
			return "", fmt.Errorf("read symlink %s: %w", next, rerr)
		}
		if filepath.IsAbs(target) {
			current = string(filepath.Separator)
		}
		// A relative target resolves against the symlink's containing
		// directory, which is current.
		stack = append(splitPathComponents(target), stack...)
	}
	return current, nil
}

// splitPathComponents splits a cleaned path into its non-separator
// components, preserving "." and ".." markers for the walker to handle.
func splitPathComponents(path string) []string {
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
