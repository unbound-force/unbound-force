package sandbox

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	// PortScanEnd is the inclusive upper bound of the
	// ephemeral port scan range (SBX-FR-049). The default
	// port is DefaultServerPort (4096); the scan covers
	// 4096–4110 inclusive.
	PortScanEnd = 4110

	// portProbeTimeout is the I/O timeout for the default
	// TCP probe (SBX-FR-049 bounded probe).
	portProbeTimeout = 500 * time.Millisecond
)

// findFreePort probes ports starting at startPort using the
// injectable checkPort predicate and returns the first free
// port. The scan is bounded to the inclusive range
// [startPort, PortScanEnd] (SBX-FR-049 4096–4110). A probe
// that errors (including permission denied) counts as "not
// free" — the predicate itself is responsible for mapping
// errors to false, and findFreePort treats false as busy.
//
// Returns an error when no free port exists in the scan
// range, naming the last port tried for operator clarity.
func findFreePort(startPort int, checkPort func(port int) bool) (int, error) {
	if checkPort == nil {
		return 0, fmt.Errorf("checkPort must not be nil")
	}
	if startPort < 1 || startPort > 65535 {
		return 0, fmt.Errorf("invalid start port %d: must be 1–65535", startPort)
	}
	// Clamp scan end to PortScanEnd per SBX-FR-049. The
	// range is inclusive; callers starting at DefaultServerPort
	// (4096) scan 4096–4110. A startPort above PortScanEnd
	// is still validated but immediately exhausts the range.
	end := PortScanEnd
	if startPort > end {
		return 0, fmt.Errorf("no free port in range %d–%d (start %d beyond scan window)", startPort, end, startPort)
	}
	for port := startPort; port <= end; port++ {
		if checkPort(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free port in range %d–%d", startPort, end)
}

// isPortFree is a listen-based checkPort implementation: it
// attempts to listen on the given TCP port on all interfaces;
// when the listen succeeds the port is free, otherwise it is
// not (including permission-denied and already-bound cases).
// Any listen error maps to "not free", so it satisfies the
// SBX-FR-049 "probe error counts as not free" rule by
// construction. net.Listen is a local, non-blocking syscall, so
// no explicit timeout applies.
//
// Design note (SBX-FR-049 predicate choice): probePort is the
// production PortProbe default on Options, not this helper,
// because the spec pins a bounded 500 ms probe and the dial
// probe carries that bound explicitly. A listen probe remains
// the more direct test of bind-availability — dial succeeding
// only proves something is listening — so it is kept here as an
// injectable alternative for platforms where dial semantics
// mislead (e.g. interface-specific bindings invisible from
// loopback); the Start bind-race retry backstops both.
func isPortFree(port int) bool {
	addr := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// probePort reports whether the given host port is free, using a
// dial probe bounded by portProbeTimeout (SBX-FR-049). It is the
// production PortProbe default on Options: dial semantics keep the
// spec's bounded 500 ms probe, and the Start bind-race retry
// covers the residual window where a clean probe precedes a lost
// bind (SBX-FR-049, design.md D5).
//
// A refused connection is the kernel's certification that nothing
// is listening on the probed address, so it counts as free. Every
// other dial failure — permission denied, timeout, network
// unreachable — counts as "not free" per SBX-FR-049: the probe
// could not establish that the port is bindable, so the scan moves
// on. A completed dial means something answered, so the port is
// busy.
func probePort(port int) bool {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := net.DialTimeout("tcp", addr, portProbeTimeout)
	if err != nil {
		return isConnectionRefused(err)
	}
	_ = conn.Close()
	return false
}

// isConnectionRefused reports whether err is the kernel's
// ECONNREFUSED — the one dial outcome that certifies nothing is
// listening on the probed address. Every other dial error maps to
// "not free" (SBX-FR-049: "a probe that errors, including
// permission denied, MUST be treated as 'not free'"), so only
// ECONNREFUSED yields true here.
func isConnectionRefused(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED)
}

// discoverServerPort asks Podman which host port carries the
// sandbox server's container-side DefaultServerPort mapping
// (SBX-FR-049: the chosen port MUST be reported, and the
// `opencode attach` URL MUST use it). It runs
// `podman port <ctrName> <DefaultServerPort>/tcp` through the
// opts.ExecCmd seam with the same bounded-execution machinery as
// the version reads (opencodeVersionTimeout), so a hung Podman
// cannot stall an attach or status call. It fails closed on every
// unusable answer — an exec failure, empty output (what Podman
// prints for a stopped or missing container), or an unparseable
// mapping — rather than silently falling back to DefaultServerPort:
// reporting a wrong port would be worse than reporting an error.
// Callers gate it on a running container, since Podman answers
// nothing for a stopped one.
func discoverServerPort(opts Options, ctrName string) (int, error) {
	execCmd := opts.ExecCmd
	if execCmd == nil {
		execCmd = defaultExecCmd
	}
	out, err := runExecWithTimeout(execCmd, opencodeVersionTimeout,
		"podman port", "podman", "port", ctrName,
		fmt.Sprintf("%d/tcp", DefaultServerPort))
	if err != nil {
		return 0, fmt.Errorf("determine sandbox server port for %s: %w", ctrName, err)
	}
	hostPort, err := parseHostPort(string(out))
	if err != nil {
		return 0, fmt.Errorf("determine sandbox server port for %s: %w", ctrName, err)
	}
	return hostPort, nil
}

// parseHostPort extracts the host port from `podman port` output.
// The command prints one host:port pair per published address —
// "0.0.0.0:4096", "[::]:4096", or "localhost:4096" (verified on
// podman 5.8.11; a stopped or missing container prints nothing).
// The port is the suffix after the last colon of the first line,
// so the IPv6 bracket form parses the same as the IPv4 ones.
// Output without a numeric 1–65535 port fails the parse; only the
// caller knows which container was asked, so the error quotes the
// raw output and the caller adds that context.
func parseHostPort(output string) (int, error) {
	first := strings.TrimSpace(output)
	if idx := strings.IndexByte(first, '\n'); idx >= 0 {
		first = strings.TrimSpace(first[:idx])
	}
	if first == "" {
		return 0, fmt.Errorf("no host port mapping in `podman port` output: %q",
			truncateForError(output, 200))
	}
	colon := strings.LastIndexByte(first, ':')
	if colon < 0 || colon == len(first)-1 {
		return 0, fmt.Errorf("unparseable host port mapping %q",
			truncateForError(output, 200))
	}
	portStr := first[colon+1:]
	if !isDigitString(portStr) {
		return 0, fmt.Errorf("unparseable host port mapping %q",
			truncateForError(output, 200))
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid host port %q", portStr)
	}
	return port, nil
}
