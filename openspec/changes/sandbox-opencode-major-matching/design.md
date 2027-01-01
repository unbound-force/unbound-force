## Context

Today `uf sandbox` hard-codes its container image to
`quay.io/unbound-force/opencode-dev:latest` with an
unpinned opencode inside (`internal/sandbox/config.go`
`DefaultImage`). The host connects via
`opencode attach http://localhost:4096` after the health
check passes. OpenCode v2 broke the server/client API,
so host and container must share the same major version.
Nothing checks this — a mismatch fails as an opaque attach
error.

The v1-to-v2 transition runs on `main` in v1 form per epic
#1854. Committed config stays v1 until cutover. Image tags
`:v1`/`:v2` come from `unbound-force/containerfile#37`
(assume both exist on quay). Devcontainer `opencode serve`
flag handling is in #801; this change covers only the
sandbox command itself.

Two users on one host (v1 and v2) can run sandboxes
concurrently today but both bind host port 4096, so the
second start fails. Doctor has no sandbox-version check.

## Goals / Non-Goals

### Goals

- `uf sandbox` works from a v1 host and from a v2 host
  with no extra flags (auto-selects `:v1` / `:v2`).
- Mismatched host/container majors fail early with a
  message naming both versions.
- Port collisions are handled: free-port fallback with
  reported port.
- `opencode serve`/`attach` flags and health-check path
  are correct under v2.
- `uf doctor` reports host major and mapped image.
- Tests for both majors and the mismatch path.

### Non-Goals

- Devcontainer `opencode serve` flags (owned by #801).
- Changing committed config shape on `main` (stays v1 per
  epic #1854).
- Modifying the container image build or entrypoint beyond
  what containerfile#37 already provides (labels/tags).
- Supporting more than two concurrent sandboxes beyond
  best-effort free-port scan.
- Committing a frozen image digest. Auto-selection must
  pick the newest build of the matching major, so the
  digest is resolved at start time instead (D7).
- Verifying who published the image (signatures). The
  first resolution of a tag still trusts the registry;
  that is tracked as a follow-up (#1874).

## Decisions

### D1: Host major via `opencode --version` stdout

Run `opencode --version` through the existing `ExecCmd`
seam and parse the major with a regex
(e.g., `opencode\s+(\d+)\.`). The read is bounded by a
3000 ms timeout and a 4096-byte (4 KiB) output cap
(SBX-FR-045); a timeout or oversized output is
unparseable and takes the fail-clearly path. This reuses
the testability pattern (`sandbox.Options` injection,
Principle IV) and avoids adding a new dependency. When
opencode is absent, fall back to the current default
image — the existing missing-binary error at
attach/start time still fires.
When opencode is present but its version output cannot be
parsed, or the reported major has no mapped tag, fail at
resolution time with a clear error quoting the raw output
(truncated) or naming the major — a guessed image would
bypass the mismatch guard, which cannot run without a
host major.

Alternatives considered: reading a config file or env var
for the major — rejected because the source of truth is the
installed binary, not configuration.

### D2: Image tags `:v1` / `:v2` from containerfile#37

Map major 1 to `:v1`, major 2 to `:v2` on the same base
image (`quay.io/unbound-force/opencode-dev:<tag>`).
Explicit `--image` / `UF_SANDBOX_IMAGE` / config
`sandbox.image` still win via the existing precedence chain
in `DefaultConfig`. No new flag is needed.

Constitution alignment: Gatekeeping rule in AGENTS.md —
tag selection is the user-visible name; the container is
started by the digest that tag resolves to (D7).

### D3: Mismatch guard from image label or health endpoint

Read the container image label first — it is readable
without the container running. The label key
`io.unbound-force.opencode-major` (from
unbound-force/containerfile#37) is authoritative;
`org.opencontainers.image.version` is the fallback label,
and no other label key is consulted (SBX-FR-047). Fall
back to the health-endpoint response body when no label
yields a major: the version is the top-level `version`
string of the JSON body in the exact form
`<major>.<minor>.<patch>` (e.g., `2.0.1`). Each source
read is capped at 4096 bytes (4 KiB, matching the
SBX-FR-045 output cap), and every extracted value is
validated for shape and charset before it is used or
logged — only a non-empty ASCII digit string is accepted
as the server major, and raw unvalidated bytes are never
logged or interpolated into messages. When neither source
yields a server major, the guard fails closed: attach is
refused with an error naming both sources that were tried
and how to proceed (pass `--image` explicitly or update
the image). A silently skipped guard would resurface the
obscure attach failure this change exists to eliminate.

The guard runs after the health check but before
`ExecInteractive("opencode", "attach", ...)`.

### D4: Serve/attach flags and health path audited for v2

Enumerate the v2 CLI surface (`opencode serve --help`,
`opencode attach --help`, health endpoint path) and adjust
flag construction in `internal/sandbox/config.go` and the
attach call sites. If v2 renamed or removed flags, the code
branches on the detected host/container major. Health-check
URL construction (`http://localhost:<port>/health`) is
verified — if v2 changed the path, it is parameterized.

The v1 surface `uf` relies on today (from
`internal/sandbox/devpod.go` and `sandbox.go`):

- Server start: `opencode serve --port <port>` (devpod
  path; the podman path delegates to the image
  entrypoint, which starts the same command).
- Attach: `opencode attach <url>` with
  `url = http://localhost:<port>` (no extra flags).
- Health: HTTP GET `http://localhost:<port>/health`,
  success is any 2xx status.

The implementation MUST verify each element against the
v2 binary (`opencode serve --help`, `opencode attach
--help`, and the v2 health path) and adjust the
construction sites (`internal/sandbox/devpod.go`,
`internal/sandbox/config.go`, and the attach call sites)
when the v2 surface differs, branching on the detected
host/container major. The verified v2 diff is recorded in
the PR description; tests pin the constructed args per
major so the contract is machine-checked, not re-derived
from prose.

### D5: Port resilience via bind-probe or scan

On start, attempt to bind the default port 4096; on
`EADDRINUSE`, scan the range 4097–4110 (so the full scan
range including the default is 4096–4110) for a free
port, each probe bounded by a 500 ms timeout
(SBX-FR-049). The chosen port is used for both the podman `-p`
publish and the `opencode attach` URL, and is printed to
stderr. The scan uses a TCP dial/listen probe through an
injectable helper (testable without real sockets). Two
concurrent sandboxes (v1 on 4096, v2 on next free) work
because each picks a distinct host port; container port
remains 4096.

Alternative: require users to pass `--port` — rejected
because the done-when is "no flags" for the common case.
The scan range is intentionally non-configurable in this
change (SBX-FR-049): minimal configuration surface,
revisited only with a demonstrated need.

### D6: Doctor check as a conditional group

Add a new check function `checkSandboxVersion(opts)` that
runs `opencode --version`, maps to the image tag, and
returns a `CheckResult` named `sandbox version` with Pass
severity. It reports Warn when opencode is absent, when
the version output is unparseable, or when the reported
major has no mapped tag — never Fail (SBX-FR-050). The
result serializes through the existing CheckResult JSON
shape (`name`, `severity`, `message`, with `detail`,
`install_hint`, and `install_url` omitted when empty),
and a Warn does not change doctor's exit code (doctor
exits 0 while no check reports Fail). Wire it into
`appendConditionalGroups` or as a new unconditional group
if sandbox is always relevant. This follows the existing
doctor pattern (`internal/doctor/checks.go`, `doctor.go`).

### D7: Auto-selected images run by digest

Added 2026-12-30 at the maintainer's decision, to bring
the change in line with Constitution V (issue #1180).

A tag is only a name: the publisher can move it. When uf
picks the image itself, it pulls the tag, reads the
digest of the pulled image (`podman image inspect`,
through the `ExecCmd` seam), checks its shape, and uses
`<repository>@sha256:<digest>` everywhere after that:
label reads, `podman run`/`create`, and the DevPod
template. The tag and the digest are printed to stderr.
The container's own image reference is the record, so an
existing sandbox keeps the image it was created from
even if the tag moves.

Pulling every time replaces today's "pull only if the
image is missing" for auto-selected images; otherwise a
stale local `:v1`/`:v2` would be used forever. When the
pull fails (offline) and a local copy of the tag exists,
that copy is used by its digest, with a warning. When no
digest can be read, start fails: falling back to the tag
would silently drop the check.

An explicit image (`--image`, `UF_SANDBOX_IMAGE`,
`sandbox.image`) is used exactly as given. The user chose
it, and can give a digest.

Alternative: a digest committed in the source. Rejected
because every image build would need a uf release.

## Risks / Trade-offs

- **First pull trusts the registry**: resolving a tag to
  a digest shows and fixes what runs; it does not prove
  who published it. Signature checks are #1874.

- **Version parse brittleness**: `opencode --version`
  output format could change. Mitigation: the regex is
  permissive (`(\d+)\.`), unparseable output and unmapped
  majors fail with clear errors, and only the
  missing-binary case falls back to the default image.
- **Label vs. endpoint divergence**: Image label and
  health endpoint could disagree if the image is stale.
  Mitigation: label is preferred; endpoint is fallback;
  mismatch on either source triggers the guard.
- **Port scan race**: Free-port scan has a TOCTOU window
  (port free at scan time, busy at bind time). Mitigation:
  handle bind failure gracefully and retry next port;
  podman itself will error if the race is lost, and the
  error is surfaced clearly.
- **Explicit image bypasses guard**: User who passes
  `--image` with a mismatched major still hits the guard
  (guard compares host major vs. running container, not
  vs. requested tag), so the safety net holds.
- **Cutover timing**: Committed config stays v1 until
  epic #1854 cutover; host auto-selection is runtime-only
  and does not rewrite config files.

