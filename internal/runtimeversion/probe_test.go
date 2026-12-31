package runtimeversion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestProbe_ReportsSupportedMajors runs the probe against injected
// fakes for both supported majors and pins the command shape it
// executes (SC-FR-025 "v1 runtime produces v1-shaped project" and
// "v2 runtime produces v2-native project" GIVEN clauses).
func TestProbe_ReportsSupportedMajors(t *testing.T) {
	tests := []struct {
		name        string
		output      string
		wantMajor   Major
		wantVersion Version
	}{
		{name: "v1 bare output", output: "1.19.0\n", wantMajor: MajorV1, wantVersion: Version{1, 19, 0}},
		{name: "v2 bare output", output: "2.6.6", wantMajor: MajorV2, wantVersion: Version{2, 6, 6}},
		{name: "v2 v-prefixed output", output: "v2.6.6\r\n", wantMajor: MajorV2, wantVersion: Version{2, 6, 6}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var gotName string
			var gotArgs []string
			result, err := Probe(Options{
				LookPath: func(name string) (string, error) {
					return filepath.Join("/tools", name), nil
				},
				Exec: func(_ context.Context, name string, args ...string) ([]byte, error) {
					gotName, gotArgs = name, args
					return []byte(test.output), nil
				},
			})
			if err != nil {
				t.Fatalf("Probe() error: %v", err)
			}
			if result.Major != test.wantMajor {
				t.Errorf("Probe() Major = %v, want %v", result.Major, test.wantMajor)
			}
			if result.Version != test.wantVersion {
				t.Errorf("Probe() Version = %+v, want %+v", result.Version, test.wantVersion)
			}
			if want := filepath.Join("/tools", "opencode"); gotName != want {
				t.Errorf("Probe() exec name = %q, want the resolved path %q", gotName, want)
			}
			if len(gotArgs) != 1 || gotArgs[0] != "--version" {
				t.Errorf("Probe() exec args = %v, want [--version]", gotArgs)
			}
		})
	}
}

// TestProbeCommand_SourcesTheCanonicalProbeCommand pins the single
// definition of the probe command (SC-FR-025, design D1): consumers
// that execute the probe through their own seams (sandbox image
// resolution, SBX-FR-045) source the command from ProbeCommand, so
// it MUST report exactly the binary and arguments Probe itself
// executes, and the returned slice MUST be safe to hold.
func TestProbeCommand_SourcesTheCanonicalProbeCommand(t *testing.T) {
	binary, args := ProbeCommand()
	if binary != "opencode" {
		t.Errorf("ProbeCommand() binary = %q, want %q", binary, "opencode")
	}
	if len(args) != 1 || args[0] != "--version" {
		t.Errorf("ProbeCommand() args = %v, want [--version]", args)
	}
	// A mutated returned slice MUST NOT leak into later calls: the
	// command definition stays the package's, never the caller's.
	args[0] = "--mutated"
	if _, args = ProbeCommand(); len(args) != 1 || args[0] != "--version" {
		t.Errorf("ProbeCommand() args after caller mutation = %v, want [--version] (fresh slice per call)", args)
	}
}

// TestProbe_FailsClosed pins the probe's fail-closed contract
// (SC-FR-025 "Probe failure fails closed" and "Unknown major fails
// closed"): every indeterminate outcome returns an error naming the
// probe failure, never a default major.
func TestProbe_FailsClosed(t *testing.T) {
	tests := []struct {
		name        string
		lookPathErr error
		execErr     error
		output      string
		wantInError []string
	}{
		{
			name:        "binary missing from PATH",
			lookPathErr: errors.New(`exec: "opencode": executable file not found in $PATH`),
			wantInError: []string{"resolve opencode on PATH"},
		},
		{
			name:        "exec failure",
			execErr:     errors.New("signal: killed"),
			wantInError: []string{"opencode --version", "signal: killed"},
		},
		{
			name:        "malformed version output",
			output:      "opencode 1.x\n",
			wantInError: []string{`malformed opencode --version output "opencode 1.x\n"`},
		},
		{
			name:        "unsupported major 3",
			output:      "3.0.0\n",
			wantInError: []string{"unsupported opencode version 3.0.0", "supported majors are 1 and 2"},
		},
		{
			name:        "unsupported major 0",
			output:      "0.0.1\n",
			wantInError: []string{"unsupported opencode version 0.0.1"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, err := Probe(Options{
				LookPath: func(string) (string, error) {
					return "", test.lookPathErr
				},
				Exec: func(context.Context, string, ...string) ([]byte, error) {
					return []byte(test.output), test.execErr
				},
			})
			if err == nil {
				t.Fatalf("Probe() = %+v, want an error", result)
			}
			for _, want := range test.wantInError {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("Probe() error %q does not name %q", err, want)
				}
			}
		})
	}
}

// TestProbe_ExpiryCountsAsFailure pins that an expired bound is probe
// failure even when the command eventually returns a well-formed
// version: expiry beats success (SC-FR-025, "expiry counts as a probe
// failure"). The fake honors ctx like the production CommandContext
// boundary does. The bound cannot be shortened below MinTimeout, so
// this case costs one second.
func TestProbe_ExpiryCountsAsFailure(t *testing.T) {
	start := time.Now()
	result, err := Probe(Options{
		Timeout: MinTimeout,
		LookPath: func(string) (string, error) {
			return filepath.Join("/tools", "opencode"), nil
		},
		Exec: func(ctx context.Context, _ string, _ ...string) ([]byte, error) {
			<-ctx.Done()
			// A late but well-formed answer must not be trusted.
			return []byte("1.19.0\n"), nil
		},
	})
	if err == nil {
		t.Fatalf("Probe() = %+v, want an expiry error", result)
	}
	if !strings.Contains(err.Error(), "exceeded the 1s probe bound") {
		t.Errorf("Probe() error %q does not name the expired bound", err)
	}
	if elapsed := time.Since(start); elapsed < MinTimeout {
		t.Errorf("Probe() returned after %s, before the %s bound expired", elapsed, MinTimeout)
	}
}

// TestProbe_ValidatesTimeoutBounds pins the Options.Timeout contract:
// zero means the default, the inclusive bounds are accepted, and any
// other value fails fast with an error naming the accepted bounds
// before any command runs (SC-FR-025 "Invalid configured timeout fails
// fast").
func TestProbe_ValidatesTimeoutBounds(t *testing.T) {
	execRan := false
	newOptions := func(timeout time.Duration) Options {
		return Options{
			Timeout: timeout,
			LookPath: func(string) (string, error) {
				return filepath.Join("/tools", "opencode"), nil
			},
			Exec: func(context.Context, string, ...string) ([]byte, error) {
				execRan = true
				return []byte("1.19.0\n"), nil
			},
		}
	}
	tests := []struct {
		name    string
		timeout time.Duration
		wantErr bool
	}{
		{name: "zero means default", timeout: 0},
		{name: "minimum accepted", timeout: MinTimeout},
		{name: "maximum accepted", timeout: MaxTimeout},
		{name: "below range fails fast", timeout: 500 * time.Millisecond, wantErr: true},
		{name: "above range fails fast", timeout: 61 * time.Second, wantErr: true},
		{name: "negative fails fast", timeout: -time.Second, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			execRan = false
			result, err := Probe(newOptions(test.timeout))
			if test.wantErr {
				if err == nil {
					t.Fatalf("Probe() = %+v, want a timeout-bounds error", result)
				}
				if !strings.Contains(err.Error(), "accepted bounds are 1 to 60 seconds inclusive") {
					t.Errorf("Probe() error %q does not name the accepted bounds", err)
				}
				if execRan {
					t.Error("Probe() ran the command before rejecting the invalid timeout; must fail fast first")
				}
				return
			}
			if err != nil {
				t.Fatalf("Probe() error: %v", err)
			}
			if result.Major != MajorV1 {
				t.Errorf("Probe() Major = %v, want %v", result.Major, MajorV1)
			}
		})
	}
}

// TestProbe_DefaultsResolveAndRunARealCommand exercises the production
// wiring end to end with zero options: exec.LookPath resolves a fake
// opencode binary from PATH and the default exec.CommandContext
// boundary runs it under the default bound.
func TestProbe_DefaultsResolveAndRunARealCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the shell-script shim is unix-only")
	}
	binDir := t.TempDir()
	script := filepath.Join(binDir, "opencode")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '1.19.0\\n'\n"), 0o755); err != nil {
		t.Fatalf("write fake opencode: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	result, err := Probe(Options{})
	if err != nil {
		t.Fatalf("Probe() error: %v", err)
	}
	if result.Major != MajorV1 {
		t.Errorf("Probe() Major = %v, want %v", result.Major, MajorV1)
	}
	if result.Version != (Version{1, 19, 0}) {
		t.Errorf("Probe() Version = %+v, want {1 19 0}", result.Version)
	}
}

// TestParseTimeout_ValidatesConfiguredBounds pins the
// operator-configured timeout contract (SC-FR-025): empty means the
// default, in-range values pass through, and non-numeric,
// non-positive, NaN, infinite, or out-of-range values fail fast with
// an error naming the accepted bounds.
func TestParseTimeout_ValidatesConfiguredBounds(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    time.Duration
		wantErr bool
	}{
		{name: "empty means default", raw: "", want: DefaultTimeout},
		{name: "spaces mean default", raw: "  \t", want: DefaultTimeout},
		{name: "five seconds", raw: "5", want: 5 * time.Second},
		{name: "leading zero seconds", raw: "05", want: 5 * time.Second},
		{name: "fractional seconds", raw: "2.5", want: 2500 * time.Millisecond},
		{name: "minimum bound", raw: "1", want: MinTimeout},
		{name: "maximum bound", raw: "60", want: MaxTimeout},
		{name: "non-numeric fails fast", raw: "five", wantErr: true},
		{name: "unit suffix fails fast", raw: "5s", wantErr: true},
		{name: "zero fails fast", raw: "0", wantErr: true},
		{name: "negative fails fast", raw: "-3", wantErr: true},
		{name: "below range fails fast", raw: "0.5", wantErr: true},
		{name: "above range fails fast", raw: "60.1", wantErr: true},
		{name: "far above range fails fast", raw: "1e6", wantErr: true},
		{name: "NaN fails fast", raw: "NaN", wantErr: true},
		{name: "infinity fails fast", raw: "Inf", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseTimeout(test.raw)
			if test.wantErr {
				if err == nil {
					t.Fatalf("ParseTimeout(%q) = %s, want an error", test.raw, got)
				}
				if !strings.Contains(err.Error(), "accepted bounds are 1 to 60 seconds inclusive") {
					t.Errorf("ParseTimeout(%q) error %q does not name the accepted bounds", test.raw, err)
				}
				if !strings.Contains(err.Error(), test.raw) {
					t.Errorf("ParseTimeout(%q) error %q does not name the received value", test.raw, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseTimeout(%q) error: %v", test.raw, err)
			}
			if got != test.want {
				t.Errorf("ParseTimeout(%q) = %s, want %s", test.raw, got, test.want)
			}
		})
	}
}
