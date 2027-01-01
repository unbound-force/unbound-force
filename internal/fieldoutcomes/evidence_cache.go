package fieldoutcomes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// CachedSource answers from JSON files under Dir before asking Next
// (openspec/changes/field-outcomes-evidence, design D6). A merged or
// closed PR's answer is kept for good; an open PR is asked again on
// every run, since its comments and head still move, and so is one
// cached before commit messages were kept. A compare of two commits,
// and a commit, never change and are always kept.
type CachedSource struct {
	Dir  string
	Next EvidenceSource
}

var (
	safeRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	safeSHA  = regexp.MustCompile(`^[0-9a-fA-F]{7,64}$`)
)

// repoDir returns the cache folder of a repo, refusing names that
// could leave Dir.
func (c CachedSource) repoDir(kind, repo string) (string, error) {
	if !safeRepo.MatchString(repo) || strings.Contains(repo, "..") {
		return "", fmt.Errorf("bad repo %q", repo)
	}
	owner, name, _ := strings.Cut(repo, "/")
	return filepath.Join(c.Dir, kind, owner, name), nil
}

// PR implements EvidenceSource.
func (c CachedSource) PR(repo string, number int) (PRData, error) {
	dir, err := c.repoDir("pr", repo)
	if err != nil {
		return PRData{}, err
	}
	path := filepath.Join(dir, strconv.Itoa(number)+".json")
	var pr PRData
	if ok, err := readCache(path, &pr); err != nil {
		return PRData{}, err
	} else if ok && !strings.EqualFold(pr.Info.State, "open") && (len(pr.Commits) == 0 || pr.Messages != nil) {
		return pr, nil
	}
	pr, err = c.Next.PR(repo, number)
	if err != nil {
		return PRData{}, err
	}
	return pr, writeCache(path, pr)
}

// Compare implements EvidenceSource.
func (c CachedSource) Compare(repo, base, head string) (Compare, error) {
	dir, err := c.repoDir("compare", repo)
	if err != nil {
		return Compare{}, err
	}
	if !safeSHA.MatchString(base) || !safeSHA.MatchString(head) {
		return Compare{}, fmt.Errorf("bad commit pair %q...%q", base, head)
	}
	path := filepath.Join(dir, base+"..."+head+".json")
	var cmp Compare
	if ok, err := readCache(path, &cmp); err != nil || ok {
		return cmp, err
	}
	cmp, err = c.Next.Compare(repo, base, head)
	if err != nil {
		return Compare{}, err
	}
	return cmp, writeCache(path, cmp)
}

// Commit implements EvidenceSource.
func (c CachedSource) Commit(repo, sha string) (Commit, error) {
	dir, err := c.repoDir("commit", repo)
	if err != nil {
		return Commit{}, err
	}
	if !safeSHA.MatchString(sha) {
		return Commit{}, fmt.Errorf("bad commit %q", sha)
	}
	path := filepath.Join(dir, sha+".json")
	var cm Commit
	if ok, err := readCache(path, &cm); err != nil || ok {
		return cm, err
	}
	cm, err = c.Next.Commit(repo, sha)
	if err != nil {
		return Commit{}, err
	}
	return cm, writeCache(path, cm)
}

// readCache decodes path into v, reporting whether it existed.
func readCache(path string, v any) (bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read cache: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return false, fmt.Errorf("read cache %s: %w", path, err)
	}
	return true, nil
}

// writeCache stores v at path, through a temporary file so a reader
// never sees half an answer.
func writeCache(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode cache: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("write cache: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write cache: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("write cache: %w", err)
	}
	return nil
}
