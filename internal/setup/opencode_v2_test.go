package setup

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unbound-force/unbound-force/internal/doctor"
	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// npmExecStub records bounded npm calls and simulates npm pack by
// writing the configured tarball bytes into the --pack-destination
// directory it parses from the args. blockUntilCtxDone simulates a
// hung step that outlives its bound.
type npmExecStub struct {
	calls             []string
	tarball           []byte
	extraTarball      []byte
	packErr           error
	installErr        error
	blockUntilCtxDone bool
}

func (s *npmExecStub) exec(ctx context.Context, name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	s.calls = append(s.calls, key)

	if s.blockUntilCtxDone {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	if len(args) > 0 && args[0] == "pack" {
		if s.packErr != nil {
			return []byte("pack failed"), s.packErr
		}
		dest := ""
		for i, a := range args {
			if a == "--pack-destination" && i+1 < len(args) {
				dest = args[i+1]
			}
		}
		if s.tarball != nil {
			if err := os.WriteFile(filepath.Join(dest, "opencode-cli-2.6.6.tgz"), s.tarball, 0644); err != nil {
				return nil, err
			}
		}
		if s.extraTarball != nil {
			if err := os.WriteFile(filepath.Join(dest, "opencode-cli-extra.tgz"), s.extraTarball, 0644); err != nil {
				return nil, err
			}
		}
		return []byte(""), nil
	}
	if len(args) > 0 && args[0] == "install" {
		if s.installErr != nil {
			return []byte("install failed"), s.installErr
		}
	}
	return []byte(""), nil
}

// v2TestPin builds a pin record whose integrity matches the given
// tarball bytes, so the full pack → verify → install flow is
// exercisable without the real registry tarball.
func v2TestPin(t *testing.T, tarball []byte) npmPinnedPackage {
	t.Helper()
	return npmPinnedPackage{
		pkg:       opencodeV2Package,
		version:   opencodeV2Version,
		integrity: sriSHA512(tarball),
	}
}

func v2TestOptions(t *testing.T, stub *npmExecStub, lookups map[string]string) *Options {
	t.Helper()
	var buf bytes.Buffer
	return &Options{
		TargetDir: t.TempDir(),
		Stdout:    &buf,
		Stderr:    &buf,
		Getenv:    stubGetenv(map[string]string{}),
		LookPath:  stubLookPath(lookups),
		ReadFile:  os.ReadFile,
		ExecBounded: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			return stub.exec(ctx, name, args...)
		},
	}
}

func TestInstallPinnedNPMPackage_Success(t *testing.T) {
	tarball := []byte("verified tarball bytes")
	stub := &npmExecStub{tarball: tarball}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})

	result := installPinnedNPMPackage(opts, v2TestPin(t, tarball))
	if result.action != "installed" {
		t.Fatalf("action = %q, err = %v, want installed", result.action, result.err)
	}
	if !strings.Contains(result.detail, "@opencode/cli@2.6.6") || !strings.Contains(result.detail, "integrity verified") {
		t.Errorf("detail = %q, want the pinned package and verification named", result.detail)
	}
	if len(stub.calls) != 2 {
		t.Fatalf("calls = %v, want pack then install", stub.calls)
	}
	pack := stub.calls[0]
	for _, want := range []string{"npm pack ", "--ignore-scripts", "@opencode/cli@2.6.6", "--pack-destination"} {
		if !strings.Contains(pack, want) {
			t.Errorf("pack call %q missing %q", pack, want)
		}
	}
	install := stub.calls[1]
	if !strings.HasPrefix(install, "npm install -g ") || !strings.HasSuffix(install, ".tgz") {
		t.Errorf("install call %q must install the fetched tarball", install)
	}
}

func TestInstallPinnedNPMPackage_IntegrityMismatchAborts(t *testing.T) {
	stub := &npmExecStub{tarball: []byte("tampered tarball")}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})

	// The pin carries a digest the fetched bytes do not match, as
	// they would not after a tampered or mis-versioned fetch.
	pin := v2TestPin(t, []byte("legitimate tarball"))
	pin.version = "2.6.6"
	result := installPinnedNPMPackage(opts, pin)
	if result.action != "failed" {
		t.Fatalf("action = %q, want failed", result.action)
	}
	if result.err == nil {
		t.Fatal("expected integrity mismatch error")
	}
	for _, want := range []string{"integrity mismatch", "expected", "observed"} {
		if !strings.Contains(result.err.Error(), want) {
			t.Errorf("error %q missing %q", result.err, want)
		}
	}
	// Verification runs before installation: the install step never
	// ran, so no partial state exists.
	for _, call := range stub.calls {
		if strings.HasPrefix(call, "npm install -g ") {
			t.Errorf("install ran despite failed verification: %s", call)
		}
	}
	if !strings.Contains(result.detail, "nothing installed") {
		t.Errorf("detail = %q, want the no-partial-state statement", result.detail)
	}
}

func TestInstallPinnedNPMPackage_RealDigestRejectsStubBytes(t *testing.T) {
	// The production pin's recorded dist.integrity must reject
	// anything but the real registry tarball: a stub fetch cannot
	// pass verification.
	stub := &npmExecStub{tarball: []byte("stub tarball")}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})

	result := installOpenCodeV2(opts)
	if result.action != "failed" || result.err == nil {
		t.Fatalf("result = %+v, want fail-closed integrity abort", result)
	}
	if !strings.Contains(result.err.Error(), opencodeV2Integrity) {
		t.Errorf("error %q must name the recorded digest %s", result.err, opencodeV2Integrity)
	}
}

func TestInstallPinnedNPMPackage_InvalidBoundFailsFast(t *testing.T) {
	stub := &npmExecStub{tarball: []byte("tarball")}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})
	opts.NpmTimeoutSeconds = "1200"

	result := installPinnedNPMPackage(opts, v2TestPin(t, stub.tarball))
	if result.action != "failed" {
		t.Fatalf("action = %q, want failed", result.action)
	}
	if result.err == nil || !strings.Contains(result.err.Error(), "1 to 900 seconds") {
		t.Errorf("err = %v, want fail-fast bound error", result.err)
	}
	// Fail fast means before any network step.
	if len(stub.calls) != 0 {
		t.Errorf("bound validation must precede all npm steps, got %v", stub.calls)
	}
}

func TestInstallPinnedNPMPackage_NpmMissing(t *testing.T) {
	stub := &npmExecStub{}
	opts := v2TestOptions(t, stub, map[string]string{}) // npm absent

	result := installPinnedNPMPackage(opts, v2TestPin(t, []byte("x")))
	if result.action != "failed" {
		t.Fatalf("action = %q, want failed", result.action)
	}
	if result.err == nil || !strings.Contains(result.err.Error(), "npm") {
		t.Errorf("err = %v, want missing-npm error", result.err)
	}
	if len(stub.calls) != 0 {
		t.Errorf("no npm step may run without npm on PATH, got %v", stub.calls)
	}
}

func TestInstallPinnedNPMPackage_PackFailureAborts(t *testing.T) {
	stub := &npmExecStub{packErr: fmt.Errorf("network unreachable")}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})

	result := installPinnedNPMPackage(opts, v2TestPin(t, []byte("x")))
	if result.action != "failed" || result.err == nil {
		t.Fatalf("result = %+v, want failed pack", result)
	}
	if !strings.Contains(result.err.Error(), "npm pack") {
		t.Errorf("error %q must name the failed step", result.err)
	}
	if len(stub.calls) != 1 {
		t.Errorf("calls = %v, want only the pack attempt", stub.calls)
	}
}

func TestInstallPinnedNPMPackage_NoTarballWritten(t *testing.T) {
	stub := &npmExecStub{} // writes nothing
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})

	result := installPinnedNPMPackage(opts, v2TestPin(t, []byte("x")))
	if result.action != "failed" || result.err == nil {
		t.Fatalf("result = %+v, want failed on empty staging", result)
	}
	if !strings.Contains(result.err.Error(), "no tarball") {
		t.Errorf("error %q must name the missing tarball", result.err)
	}
}

func TestInstallPinnedNPMPackage_AmbiguousTarballsRefused(t *testing.T) {
	stub := &npmExecStub{tarball: []byte("a"), extraTarball: []byte("b")}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})

	result := installPinnedNPMPackage(opts, v2TestPin(t, []byte("a")))
	if result.action != "failed" || result.err == nil {
		t.Fatalf("result = %+v, want failed on ambiguous staging", result)
	}
	if !strings.Contains(result.err.Error(), "refusing to guess") {
		t.Errorf("error %q must refuse to guess", result.err)
	}
}

func TestInstallPinnedNPMPackage_InstallFailureAborts(t *testing.T) {
	tarball := []byte("verified tarball bytes")
	stub := &npmExecStub{tarball: tarball, installErr: fmt.Errorf("EACCES")}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})

	result := installPinnedNPMPackage(opts, v2TestPin(t, tarball))
	if result.action != "failed" || result.err == nil {
		t.Fatalf("result = %+v, want failed install", result)
	}
	if !strings.Contains(result.err.Error(), "npm install") {
		t.Errorf("error %q must name the failed step", result.err)
	}
}

func TestInstallPinnedNPMPackage_StepExpiryAbortsFailClosed(t *testing.T) {
	stub := &npmExecStub{blockUntilCtxDone: true}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})
	opts.NpmTimeoutSeconds = "1"

	result := installPinnedNPMPackage(opts, v2TestPin(t, []byte("x")))
	if result.action != "failed" || result.err == nil {
		t.Fatalf("result = %+v, want failed on step expiry", result)
	}
	// The error names the expired step and the bound it exceeded,
	// instead of hanging.
	for _, want := range []string{"npm pack", "exceeded the 1s npm step bound"} {
		if !strings.Contains(result.err.Error(), want) {
			t.Errorf("error %q missing %q", result.err, want)
		}
	}
	if len(stub.calls) != 1 {
		t.Errorf("calls = %v, want only the expired pack attempt", stub.calls)
	}
}

func TestInstallPinnedNPMPackage_DryRun(t *testing.T) {
	stub := &npmExecStub{tarball: []byte("x")}
	opts := v2TestOptions(t, stub, map[string]string{"npm": "/usr/local/bin/npm"})
	opts.DryRun = true

	pin := v2TestPin(t, []byte("x"))
	result := installPinnedNPMPackage(opts, pin)
	if result.action != "dry-run" {
		t.Fatalf("action = %q, want dry-run", result.action)
	}
	for _, want := range []string{"npm pack --ignore-scripts", "@opencode/cli@2.6.6", pin.integrity} {
		if !strings.Contains(result.detail, want) {
			t.Errorf("detail %q missing %q", result.detail, want)
		}
	}
	if len(stub.calls) != 0 {
		t.Errorf("dry-run must execute nothing, got %v", stub.calls)
	}
}

// TestInstallOpenCode_V2RequestInstallsDespiteExistingBinary pins
// the v2 dispatch semantics: the explicit v2 request does not take
// the already-installed short-circuit — it installs the pinned
// runtime even when a binary is present. The stub fetch cannot
// satisfy the recorded digest, so the observable outcome is the
// fail-closed integrity abort after a genuine pack attempt.
func TestInstallOpenCode_V2RequestInstallsDespiteExistingBinary(t *testing.T) {
	stub := &npmExecStub{tarball: []byte("stub tarball")}
	opts := v2TestOptions(t, stub, map[string]string{
		"npm":      "/usr/local/bin/npm",
		"opencode": "/usr/local/bin/opencode",
	})
	opts.OpencodeMajor = "v2"
	opts.OpencodeMajorGiven = true

	result := installOpenCode(opts, doctor.DetectedEnvironment{})
	if result.action != "failed" {
		t.Fatalf("action = %q, want the fail-closed integrity abort", result.action)
	}
	if !strings.Contains(result.err.Error(), "integrity mismatch") {
		t.Errorf("err = %v, want integrity mismatch from the pack attempt", result.err)
	}
	if len(stub.calls) != 1 || !strings.HasPrefix(stub.calls[0], "npm pack ") {
		t.Errorf("calls = %v, want the pack attempt to run despite the existing binary", stub.calls)
	}
}

// TestInstallOpenCode_V1RequestKeepsAlreadyInstalled guards the v1
// half of the dispatch: the already-installed short-circuit applies
// only to the default and v1 paths.
func TestInstallOpenCode_V1RequestKeepsAlreadyInstalled(t *testing.T) {
	stub := &npmExecStub{}
	opts := v2TestOptions(t, stub, map[string]string{"opencode": "/usr/local/bin/opencode"})
	opts.OpencodeMajor = "v1"
	opts.OpencodeMajorGiven = true

	result := installOpenCode(opts, doctor.DetectedEnvironment{})
	if result.action != "already installed" {
		t.Fatalf("action = %q, want already installed", result.action)
	}
	if len(stub.calls) != 0 {
		t.Errorf("calls = %v, want none", stub.calls)
	}
}

func TestSRISHA512(t *testing.T) {
	// Known vector: the SRI form of the sha512 of the empty string.
	if got := sriSHA512(nil); got != "sha512-z4PhNX7vuL3xVChQ1m2AB9Yg5AULVxXcg/SpIdNs6c5H0NE8XYXysP+DGNKHfuwvY7kxvUdBeoGlODJ6+SfaPg==" {
		t.Errorf("sriSHA512(nil) = %q, want the empty-string sha512 vector", got)
	}
	// Shape: prefix plus base64 of the 64-byte digest (88 chars).
	if got := sriSHA512([]byte("tarball")); len(got) != len("sha512-")+88 {
		t.Errorf("sriSHA512 length = %d, want %d", len(got), len("sha512-")+88)
	}
	if sriSHA512([]byte("a")) == sriSHA512([]byte("b")) {
		t.Error("different inputs must produce different digests")
	}
}

// --- SETUP-FR-002: post-install major report ---

// probeStub pins a RuntimeProbe seam result for the post-install major
// report tests (Constitution IV: no real binary is ever executed) and
// records the probe bound each call received.
type probeStub struct {
	result runtimeversion.Result
	err    error
	calls  int
	bound  time.Duration
}

func (p *probeStub) probe(_ func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
	p.calls++
	p.bound = timeout
	return p.result, p.err
}

// v2Result is the probe result for the canonical v2 fixture version.
func v2Result() runtimeversion.Result {
	return runtimeversion.Result{
		Major:   runtimeversion.MajorV2,
		Version: runtimeversion.Version{Major: 2, Minor: 6, Patch: 6},
	}
}

// TestPrintInstalledOpenCodeMajor is the SETUP-FR-002 post-install
// report contract: the completion summary prints a line naming the
// installed major and exact version through the shared helper seam. It
// stays silent when no major can be named (a dry run, an absent
// binary), and it surfaces an invalid configured probe bound or an
// unverifiable major as a stderr warning naming the error — never
// clamped, never a guessed major.
func TestPrintInstalledOpenCodeMajor(t *testing.T) {
	tests := []struct {
		name       string
		dryRun     bool
		lookups    map[string]string
		timeoutRaw string
		probe      *probeStub
		wantCalls  int
		wantBound  time.Duration
		wantLine   string
		wantWarn   []string
	}{
		{
			name:      "v2 runtime states major and exact version",
			lookups:   map[string]string{"opencode": "/usr/local/bin/opencode"},
			probe:     &probeStub{result: v2Result()},
			wantCalls: 1,
			wantBound: runtimeversion.DefaultTimeout,
			wantLine:  "OpenCode installed: v2 (2.6.6)",
		},
		{
			name:      "v1 runtime states major and exact version",
			lookups:   map[string]string{"opencode": "/usr/local/bin/opencode"},
			probe:     &probeStub{result: runtimeversion.Result{Major: runtimeversion.MajorV1, Version: runtimeversion.Version{Major: 1, Minor: 19, Patch: 6}}},
			wantCalls: 1,
			wantBound: runtimeversion.DefaultTimeout,
			wantLine:  "OpenCode installed: v1 (1.19.6)",
		},
		{
			name:       "configured bound reaches the probe",
			lookups:    map[string]string{"opencode": "/usr/local/bin/opencode"},
			timeoutRaw: "30",
			probe:      &probeStub{result: v2Result()},
			wantCalls:  1,
			wantBound:  30 * time.Second,
			wantLine:   "OpenCode installed: v2 (2.6.6)",
		},
		{
			name:    "dry run reports nothing",
			dryRun:  true,
			lookups: map[string]string{"opencode": "/usr/local/bin/opencode"},
			probe:   &probeStub{result: v2Result()},
		},
		{
			name:    "absent binary reports nothing",
			lookups: map[string]string{},
			probe:   &probeStub{result: v2Result()},
		},
		{
			name:       "absent binary with invalid bound stays silent",
			lookups:    map[string]string{},
			timeoutRaw: "abc",
			probe:      &probeStub{result: v2Result()},
		},
		{
			name:      "unverifiable major warns and prints no line",
			lookups:   map[string]string{"opencode": "/usr/local/bin/opencode"},
			probe:     &probeStub{err: fmt.Errorf("probe exploded")},
			wantCalls: 1,
			wantBound: runtimeversion.DefaultTimeout,
			wantWarn:  []string{"could not be verified", "probe exploded"},
		},
		{
			name:       "invalid configured bound warns naming value and bounds",
			lookups:    map[string]string{"opencode": "/usr/local/bin/opencode"},
			timeoutRaw: "abc",
			probe:      &probeStub{result: v2Result()},
			wantWarn:   []string{`"abc"`, "1 to 60 seconds"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			opts := &Options{
				TargetDir:           t.TempDir(),
				DryRun:              tt.dryRun,
				Stdout:              &stdout,
				Stderr:              &stderr,
				LookPath:            stubLookPath(tt.lookups),
				ProbeTimeoutSeconds: tt.timeoutRaw,
				RuntimeProbe:        tt.probe.probe,
			}

			printInstalledOpenCodeMajor(opts)

			if tt.probe.calls != tt.wantCalls {
				t.Errorf("probe calls = %d, want %d", tt.probe.calls, tt.wantCalls)
			}
			if tt.wantCalls > 0 && tt.probe.bound != tt.wantBound {
				t.Errorf("probe bound = %v, want %v", tt.probe.bound, tt.wantBound)
			}
			if tt.wantLine != "" {
				if !strings.Contains(stdout.String(), tt.wantLine) {
					t.Errorf("stdout = %q, want the line %q", stdout.String(), tt.wantLine)
				}
			} else if stdout.Len() > 0 {
				t.Errorf("stdout = %q, want no output", stdout.String())
			}
			if len(tt.wantWarn) == 0 {
				if stderr.Len() > 0 {
					t.Errorf("stderr = %q, want no warning", stderr.String())
				}
				return
			}
			for _, want := range tt.wantWarn {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr %q missing %q", stderr.String(), want)
				}
			}
			if stdout.Len() > 0 {
				t.Errorf("stdout = %q, want no line alongside the warning", stdout.String())
			}
		})
	}
}

// newRunTestOptions builds the hermetic Options core shared by the
// Run-level post-install tests (Constitution IV: every external
// effect is stubbed, no real binary is executed): a shared output
// buffer, a recording ExecCmd, identity EvalSymlinks, empty Getenv,
// real file I/O, and a stubbed version probe. Callers set LookPath
// and any per-test fields on the returned value. Extracted so the
// Run-level fixtures do not restate the scaffolding every Run test
// in setup_test.go inlines.
func newRunTestOptions(dir string, rec *cmdRecorder, probe *probeStub) (Options, *bytes.Buffer) {
	var buf bytes.Buffer
	return Options{
		TargetDir:    dir,
		Stdout:       &buf,
		Stderr:       &buf,
		ExecCmd:      rec.execCmd,
		EvalSymlinks: stubEvalSymlinks(nil),
		Getenv:       stubGetenv(map[string]string{}),
		ReadFile:     os.ReadFile,
		WriteFile:    os.WriteFile,
		RuntimeProbe: probe.probe,
	}, &buf
}

// TestRun_PostInstallSummaryStatesMajor runs the SETUP-FR-002 scenario
// "Post-install reports installed major" end to end: when `uf setup`
// completes on a machine with opencode installed, its output states
// the installed major and exact version, naming both.
func TestRun_PostInstallSummaryStatesMajor(t *testing.T) {
	rec := &cmdRecorder{outputs: map[string]string{"node --version": "v22.15.0"}}
	probe := &probeStub{result: v2Result()}
	opts, buf := newRunTestOptions(t.TempDir(), rec, probe)
	opts.LookPath = stubLookPath(map[string]string{
		"opencode": "/usr/local/bin/opencode",
		"node":     "/usr/local/bin/node",
		"npm":      "/usr/local/bin/npm",
	})

	if err := Run(opts); err != nil {
		t.Fatalf("Run: %v", err)
	}

	out := buf.String()
	for _, want := range []string{"Setup complete!", "OpenCode installed: v2 (2.6.6)"} {
		if !strings.Contains(out, want) {
			t.Errorf("post-install output missing %q:\n%s", want, out)
		}
	}
	if probe.calls != 1 {
		t.Errorf("probe calls = %d, want 1", probe.calls)
	}
}

// TestRun_PostInstallSummaryOnPinnedHostNamesManagerAndMajor runs the
// SETUP-FR-002 scenario "Pin still honored on explicit v2 request"
// through the full completion summary: the OpenCode step reports the
// honored pin naming the detected manager (SETUP-FR-001), no npm step
// runs (pin-honoring is absolute), and the summary still states the
// installed major and exact version.
func TestRun_PostInstallSummaryOnPinnedHostNamesManagerAndMajor(t *testing.T) {
	target := t.TempDir()
	home := t.TempDir()
	createFile(t, target, "mise.toml", "[tools]\nopencode = \"2.6.6\"\n")

	rec := &cmdRecorder{outputs: map[string]string{"node --version": "v22.15.0"}}
	probe := &probeStub{result: v2Result()}
	bounded := &npmExecStub{}

	opts, buf := newRunTestOptions(target, rec, probe)
	opts.LookPath = stubLookPath(map[string]string{
		"opencode": "/opencode-root/bin/opencode",
		"mise":     "/usr/bin/mise",
		"node":     "/usr/local/bin/node",
		"npm":      "/usr/local/bin/npm",
	})
	opts.Getenv = stubGetenv(map[string]string{"HOME": home})
	opts.ExecBounded = bounded.exec
	opts.OpencodeMajor = "v2"
	opts.OpencodeMajorGiven = true

	if err := Run(opts); err != nil {
		t.Fatalf("Run: %v", err)
	}

	out := buf.String()
	for _, want := range []string{"managed pin honored (mise)", "OpenCode installed: v2 (2.6.6)"} {
		if !strings.Contains(out, want) {
			t.Errorf("post-install output missing %q:\n%s", want, out)
		}
	}
	if len(bounded.calls) != 0 {
		t.Errorf("the explicit v2 request must not run any npm step on a pinned host, got %v", bounded.calls)
	}
}
