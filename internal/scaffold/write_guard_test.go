package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// symlinkTarget describes one guarded-write scenario in the table below.
type symlinkGuardCase struct {
	name    string
	arrange func(t *testing.T, root string) string // returns the path to write
	// wantErrSubstr is empty when the write must be allowed.
	wantErrSubstr string
}

// TestCheckWritePath_SymlinkEscapeAndLoopRefused covers the SC-FR-025 guard:
// escapes and loops are refused naming the offending path, while benign
// in-root symlinks and not-yet-existing tails are allowed.
func TestCheckWritePath_SymlinkEscapeAndLoopRefused(t *testing.T) {
	outside := t.TempDir()

	cases := []symlinkGuardCase{
		{
			name: "plain path under root",
			arrange: func(t *testing.T, root string) string {
				return filepath.Join(root, "opencode.json")
			},
		},
		{
			name: "missing tail is allowed",
			arrange: func(t *testing.T, root string) string {
				return filepath.Join(root, ".opencode", "plugins", "invoke-agent", "index.ts")
			},
		},
		{
			name: "benign symlink inside root is allowed",
			arrange: func(t *testing.T, root string) string {
				realDir := filepath.Join(root, "real")
				if err := os.MkdirAll(realDir, 0o755); err != nil {
					t.Fatalf("mkdir real dir: %v", err)
				}
				if err := os.Symlink(realDir, filepath.Join(root, "linked")); err != nil {
					t.Fatalf("symlink: %v", err)
				}
				return filepath.Join(root, "linked", "file.txt")
			},
		},
		{
			name: "relative symlink escape is refused",
			arrange: func(t *testing.T, root string) string {
				if err := os.Symlink("..", filepath.Join(root, "escape")); err != nil {
					t.Fatalf("symlink: %v", err)
				}
				return filepath.Join(root, "escape", "outside.txt")
			},
			wantErrSubstr: "refusing write outside the target directory",
		},
		{
			name: "absolute symlink escape is refused",
			arrange: func(t *testing.T, root string) string {
				if err := os.Symlink(outside, filepath.Join(root, ".opencode")); err != nil {
					t.Fatalf("symlink: %v", err)
				}
				return filepath.Join(root, ".opencode", "dcp.jsonc")
			},
			wantErrSubstr: "refusing write outside the target directory",
		},
		{
			name: "symlinked file escape is refused",
			arrange: func(t *testing.T, root string) string {
				target := filepath.Join(outside, "hostage.txt")
				if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
					t.Fatalf("write outside target: %v", err)
				}
				if err := os.Symlink(target, filepath.Join(root, "opencode.json")); err != nil {
					t.Fatalf("symlink: %v", err)
				}
				return filepath.Join(root, "opencode.json")
			},
			wantErrSubstr: "refusing write outside the target directory",
		},
		{
			name: "self symlink loop is refused",
			arrange: func(t *testing.T, root string) string {
				if err := os.Symlink("loop", filepath.Join(root, "loop")); err != nil {
					t.Fatalf("symlink: %v", err)
				}
				return filepath.Join(root, "loop", "file.txt")
			},
			wantErrSubstr: "symlink loop refused",
		},
		{
			name: "two-symlink loop is refused",
			arrange: func(t *testing.T, root string) string {
				if err := os.Symlink("loop-b", filepath.Join(root, "loop-a")); err != nil {
					t.Fatalf("symlink a: %v", err)
				}
				if err := os.Symlink("loop-a", filepath.Join(root, "loop-b")); err != nil {
					t.Fatalf("symlink b: %v", err)
				}
				return filepath.Join(root, "loop-a", "file.txt")
			},
			wantErrSubstr: "symlink loop refused",
		},
		{
			name: "loop through intermediate directories is refused",
			arrange: func(t *testing.T, root string) string {
				nest := filepath.Join(root, "nest")
				if err := os.MkdirAll(nest, 0o755); err != nil {
					t.Fatalf("mkdir nest: %v", err)
				}
				// nest/in → nest/mid, nest/mid → nest/in: resolution of
				// nest/in never terminates.
				if err := os.Symlink("mid", filepath.Join(nest, "in")); err != nil {
					t.Fatalf("symlink in: %v", err)
				}
				if err := os.Symlink("in", filepath.Join(nest, "mid")); err != nil {
					t.Fatalf("symlink mid: %v", err)
				}
				return filepath.Join(nest, "in", "file.txt")
			},
			wantErrSubstr: "symlink loop refused",
		},
		{
			name: "lexical parent hop stays allowed inside root",
			arrange: func(t *testing.T, root string) string {
				sub := filepath.Join(root, "sub")
				if err := os.MkdirAll(sub, 0o755); err != nil {
					t.Fatalf("mkdir sub: %v", err)
				}
				return filepath.Join(sub, "..", "opencode.json")
			},
		},
		{
			name: "lexical escape via dotdot is refused",
			arrange: func(t *testing.T, root string) string {
				// Callers build paths with filepath.Join, which neutralizes
				// a literal "..", so exercise the guard directly with a
				// lexically-escaped absolute path: the target's parent is
				// outside the target.
				return filepath.Join(root, "..", "evil.txt")
			},
			wantErrSubstr: "refusing write outside the target directory",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := tc.arrange(t, root)
			err := checkWritePath(root, path)
			if tc.wantErrSubstr == "" {
				if err != nil {
					t.Fatalf("checkWritePath(%q) refused an in-target write: %v", path, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("checkWritePath(%q) allowed a guarded write", path)
			}
			if !strings.Contains(err.Error(), tc.wantErrSubstr) {
				t.Fatalf("checkWritePath(%q) error %q does not name the condition %q", path, err, tc.wantErrSubstr)
			}
			// The refusal must name the offending path (SC-FR-025).
			if !strings.Contains(err.Error(), filepath.Base(path)) && !strings.Contains(err.Error(), root) {
				t.Fatalf("checkWritePath(%q) error %q does not name the offending path", path, err)
			}
		})
	}
}

// TestCheckWritePath_RootItselfAllowed verifies the degenerate case of
// addressing the target root directly.
func TestCheckWritePath_RootItselfAllowed(t *testing.T) {
	root := t.TempDir()
	if err := checkWritePath(root, root); err != nil {
		t.Fatalf("checkWritePath(root, root) = %v, want nil", err)
	}
}
