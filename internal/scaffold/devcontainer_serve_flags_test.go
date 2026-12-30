package scaffold

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// SC-FR-028 (design D7): the embedded devcontainer template starts the
// opencode server with `opencode serve --port 4096` once a sandbox boots.
// Both majors default to 127.0.0.1:4096, but accepting --port is a
// property of each CLI release, not a law of nature: a v2 that drops or
// renames the flag would break every sandbox at container start (R3).
// The check below pins the template's serve invocation to the captured
// `opencode serve --help` output of BOTH majors — the committed goldens
// testdata/serve-help-v{1,2}.txt — because CI holds at most one binary
// while the requirement names both surfaces. The captures regenerate
// only through testdata/capture-serve-help.sh (never hand-edited), which
// verifies each binary's major before trusting its output; the FR-013 /
// Gatekeeping re-check list re-runs it on every 2.x pin bump.

// serveHelpGoldenName returns the committed capture file name for a
// major's `opencode serve --help` output.
func serveHelpGoldenName(major runtimeversion.Major) string {
	return "serve-help-" + major.String() + ".txt"
}

// serveHelpGoldenDiskPath returns the package-relative capture path the
// SC-FR-028 check reads (tests run with the package directory as CWD).
func serveHelpGoldenDiskPath(major runtimeversion.Major) string {
	return filepath.Join("testdata", serveHelpGoldenName(major))
}

// serveHelpGoldenRepoPath returns the repo-relative capture path for
// failure messages, so a drift failure names the file a developer can
// open.
func serveHelpGoldenRepoPath(major runtimeversion.Major) string {
	return filepath.Join("internal", "scaffold", "testdata", serveHelpGoldenName(major))
}

// postStartCommand extracts the postStartCommand field from raw
// devcontainer template bytes, failing when the field is absent, empty,
// or not a string — a template edit that drops it must fail the check
// loudly, never pass vacuously.
func postStartCommand(tmpl []byte) (string, error) {
	var doc struct {
		PostStartCommand string `json:"postStartCommand"`
	}
	if err := json.Unmarshal(tmpl, &doc); err != nil {
		return "", fmt.Errorf("parse devcontainer template: %w", err)
	}
	if doc.PostStartCommand == "" {
		return "", errors.New("devcontainer template carries no postStartCommand")
	}
	return doc.PostStartCommand, nil
}

// embeddedServeInvocation returns the opencode subcommand and the flags
// its invocation carries in the embedded devcontainer template's
// postStartCommand. DevcontainerContent is the same read path
// `uf sandbox init` uses, so the check validates the exact bytes that
// reach a target repo, never a stale copy of the template.
func embeddedServeInvocation() (string, []string, error) {
	tmpl, err := DevcontainerContent()
	if err != nil {
		return "", nil, fmt.Errorf("read embedded devcontainer template: %w", err)
	}
	command, err := postStartCommand(tmpl)
	if err != nil {
		return "", nil, err
	}
	return opencodeServeInvocation(command)
}

// opencodeServeInvocation extracts the opencode subcommand and the flags
// its invocation carries from a devcontainer postStartCommand. Tokens
// after the subcommand that start with "--" are flags (--flag=value
// contributes its name); positional values (for example the 4096 after
// --port) are skipped; the first shell operator — a redirect, background
// marker, or separator — ends the invocation, because its operands are
// shell syntax, not CLI flags. Only the first opencode invocation is
// extracted.
func opencodeServeInvocation(postStartCommand string) (string, []string, error) {
	fields := strings.Fields(postStartCommand)
	start := slices.Index(fields, "opencode")
	if start == -1 || start+1 >= len(fields) {
		return "", nil, fmt.Errorf("no opencode invocation found in postStartCommand %q", postStartCommand)
	}
	subcommand := fields[start+1]
	var flags []string
	seen := make(map[string]bool)
	for _, field := range fields[start+2:] {
		if isShellOperator(field) {
			break
		}
		if !strings.HasPrefix(field, "--") {
			continue
		}
		name := field
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			name = name[:eq]
		}
		if !seen[name] {
			seen[name] = true
			flags = append(flags, name)
		}
	}
	return subcommand, flags, nil
}

// isShellOperator reports whether a postStartCommand token is shell
// syntax rather than a CLI flag operand: redirects, background markers,
// and separators that end the opencode invocation.
func isShellOperator(field string) bool {
	switch field {
	case ">", "<", ">>", "2>", "2>>", "2>&1", "1>&2", "&", "&&", "|", "||", ";", "&>":
		return true
	}
	return strings.HasPrefix(field, ">") || strings.HasPrefix(field, "<")
}

// helpListsToken reports whether a captured help output carries token as
// a standalone token: a field equal to the token (or opening an attached
// value with =) after stripping list separators. The boundary matters in
// both directions — a line listing --ports must not satisfy --port, and
// a [choices: ...] value cannot pose as a flag. A token the output
// mentions in prose counts as listed; the check is drift detection
// against a capture, not a formal CLI grammar.
func helpListsToken(help, token string) bool {
	for _, line := range strings.Split(help, "\n") {
		for _, field := range strings.Fields(line) {
			field = strings.TrimSuffix(field, ",")
			if field == token || strings.HasPrefix(field, token+"=") {
				return true
			}
		}
	}
	return false
}

// serveFlagViolation checks the devcontainer template's opencode serve
// invocation against one major's captured `opencode serve --help` output
// (SC-FR-028; design D7). It returns "" when the capture names the
// subcommand and lists every flag the invocation passes, and a violation
// naming the missing flag and the capture file otherwise — never a
// silent pass. Drift here means one of two things: the capture is stale
// (regenerate it with testdata/capture-serve-help.sh) or the pinned
// surface really dropped the flag, and the template or the requirement
// must change; refreshing the capture alone cannot fix a surface that
// lacks the flag.
func serveFlagViolation(major runtimeversion.Major, subcommand string, flags []string, help string) string {
	if !helpListsToken(help, subcommand) {
		return fmt.Sprintf("capture drift: the %s golden %s does not name the %q command; regenerate it with testdata/capture-serve-help.sh",
			major, serveHelpGoldenRepoPath(major), subcommand)
	}
	for _, flag := range flags {
		if !helpListsToken(help, flag) {
			return fmt.Sprintf("flag drift: the devcontainer postStartCommand passes %s, but the captured %s %s help %s does not list it. Regenerate the capture with testdata/capture-serve-help.sh; if the fresh capture still omits the flag, the %s surface really dropped it and the template or the requirement must change — a capture refresh alone must not mask a missing flag",
				flag, major, subcommand, serveHelpGoldenRepoPath(major), major)
		}
	}
	return ""
}

// TestSCFR028_DevcontainerServeFlagsValidOnBothMajors pins the SC-FR-028
// "Serve flags valid on v2" scenario: every flag the embedded
// devcontainer template's postStartCommand passes to `opencode serve`
// must exist on BOTH majors' serve surfaces, asserted against the
// committed captures.
func TestSCFR028_DevcontainerServeFlagsValidOnBothMajors(t *testing.T) {
	subcommand, flags, err := embeddedServeInvocation()
	if err != nil {
		t.Fatalf("parse the embedded devcontainer template's serve invocation: %v", err)
	}
	if subcommand != "serve" {
		t.Fatalf("devcontainer postStartCommand runs opencode %q, want %q; if the template changed commands, repoint the SC-FR-028 check at the new surface",
			subcommand, "serve")
	}
	// SC-FR-028's subject is the --port invocation specifically; pin that
	// the template still passes it before validating the whole set.
	if !slices.Contains(flags, "--port") {
		t.Errorf("the devcontainer postStartCommand passes flags %v, none of which is --port; SC-FR-028 verifies the --port invocation", flags)
	}
	for _, major := range []runtimeversion.Major{runtimeversion.MajorV1, runtimeversion.MajorV2} {
		t.Run(major.String(), func(t *testing.T) {
			help, err := os.ReadFile(serveHelpGoldenDiskPath(major))
			if err != nil {
				t.Fatalf("read %s capture: %v (regenerate with testdata/capture-serve-help.sh)",
					serveHelpGoldenRepoPath(major), err)
			}
			if msg := serveFlagViolation(major, subcommand, flags, string(help)); msg != "" {
				t.Error(msg)
			}
		})
	}
}

// TestSCFR028_FlagRemovalFailsVerification proves the SC-FR-028 "Flag
// removal fails verification" scenario from the committed v2 capture: a
// v2 surface that drops or renames a flag the postStartCommand passes
// must fail the check naming the missing flag. Each case mutates the
// committed v2 golden — never the template — so the rejection is
// attributable to the surface alone. The prefix-trap case also pins the
// matcher's boundary: a renamed --ports line must not satisfy --port by
// substring.
func TestSCFR028_FlagRemovalFailsVerification(t *testing.T) {
	const flagUnderTest = "--port"
	v2Help, err := os.ReadFile(serveHelpGoldenDiskPath(runtimeversion.MajorV2))
	if err != nil {
		t.Fatalf("read v2 capture: %v", err)
	}
	subcommand, flags, err := embeddedServeInvocation()
	if err != nil {
		t.Fatalf("parse the embedded devcontainer template's serve invocation: %v", err)
	}
	if !slices.Contains(flags, flagUnderTest) {
		t.Fatalf("the devcontainer postStartCommand must pass %s for this scenario; it passes %v",
			flagUnderTest, flags)
	}

	// flagRemoved drops every line that lists --port from the committed
	// v2 capture, simulating a v2 surface that dropped the flag outright.
	flagRemoved := strings.Join(slices.DeleteFunc(
		strings.Split(string(v2Help), "\n"),
		func(line string) bool { return helpListsToken(line, flagUnderTest) },
	), "\n")

	cases := []struct {
		name    string
		mutated string
	}{
		{name: "flag removed", mutated: flagRemoved},
		{name: "flag renamed", mutated: strings.ReplaceAll(string(v2Help), flagUnderTest, "--listen-port")},
		{name: "prefix trap: --ports must not satisfy --port", mutated: strings.ReplaceAll(string(v2Help), flagUnderTest, "--ports")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			msg := serveFlagViolation(runtimeversion.MajorV2, subcommand, flags, c.mutated)
			if msg == "" {
				t.Fatal("the check must reject a v2 serve surface that no longer lists the postStartCommand's flag")
			}
			if !strings.Contains(msg, flagUnderTest) {
				t.Errorf("rejection must name the missing flag %s; got %q", flagUnderTest, msg)
			}
			if !strings.Contains(msg, serveHelpGoldenName(runtimeversion.MajorV2)) {
				t.Errorf("rejection must name the drifted capture file; got %q", msg)
			}
		})
	}
}
