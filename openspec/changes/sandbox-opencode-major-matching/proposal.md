## Why

`uf sandbox` launches `opencode serve --port 4096` inside
`quay.io/unbound-force/opencode-dev:latest`
(`internal/sandbox/config.go:DefaultImage`) and connects
from the host with `opencode attach <url>`
(`internal/sandbox/sandbox.go`, `podman.go`, `devpod.go`).
OpenCode v2 introduced breaking API changes to the
server/client protocol, so the host's `opencode` and the
container's must share the same major version. Today nothing
checks this: the image tag is `:latest` with an unpinned
opencode inside, and a mismatch surfaces only as an obscure
`opencode attach` failure with no diagnostic hint.

During the v1-to-v2 transition period both majors are in
use across machines. Two users on one shared host (one on
v1, one on v2) can each run a sandbox, but both bind host
port 4096, so the second start fails with a port collision.
There is also no way to see which major the host or the
sandbox is using without manually running
`opencode --version` inside and outside the container.

This change is Phase 2 of the sandbox v2-migration work
(epic #1854). It makes `uf sandbox` work from either a v1
host or a v2 host with no extra flags, and fail early with
a clear message when a mismatched pair is detected.

Related: #1180 (this change), #801 (devcontainer
`opencode serve` flags — out of scope here), #1854 (epic),
`unbound-force/containerfile#37` (image tags).

## What Changes

- Host version detection: run `opencode --version` on the
  host, parse its major version, and map it to the
  matching image tag (`:v1` / `:v2`) by default. An
  explicit `--image` flag still wins unconditionally.
- Mismatch guard before `attach`: after the health check
  passes, compare the host's major version against the
  server's (container image label or health-endpoint
  version field) and fail early with a message naming both
  versions instead of an obscure attach error. When the
  server version cannot be determined, fail closed with an
  error naming the sources tried rather than attaching
  blindly.
- `opencode serve` / `attach` flag audit: verify and, if
  needed, adjust the flags passed to `opencode serve`
  inside the container and `opencode attach` on the host
  for correctness under v2.
- Port-collision handling: when host port 4096 is busy,
  pick a free port (or fall back) instead of failing, and
  report the chosen port.
- `uf doctor`: new check group entry reporting the host
  opencode major and the sandbox image it maps to.
- Auto-selected images run by digest: the tag is resolved
  to its current digest at start, and the container is
  created from that digest, which is printed.
- Tests for both majors plus the mismatch error path.

## Capabilities

### New Capabilities
- `sandbox-version-gating`: Host major detection, image-tag
  mapping, and mismatch guard for the sandbox command.
- `sandbox-port-resilience`: Free-port selection when the
  default sandbox port is occupied.
- `doctor-sandbox-version`: Doctor check reporting host
  opencode major and mapped sandbox image.

### Modified Capabilities
- `sandbox-lifecycle`: `start`/`create`/`attach` flows
  updated to use version-gated image selection, mismatch
  guard, and port resilience.

### Removed Capabilities
- None.

## Impact

- `internal/sandbox/config.go`: `DefaultImage` handling
  and `DefaultConfig` updated; new helper to resolve the
  image tag from the host major.
- `internal/sandbox/sandbox.go`: New
  `detectHostMajor`/`checkVersionMatch` helpers; updated
  `Start`, `Create`, and `Attach` flows for mismatch
  guard and port selection.
- `internal/sandbox/podman.go`, `internal/sandbox/devpod.go`:
  Updated to thread the resolved port and version-check
  through.
- `internal/doctor/checks.go` (or new check file):
  New sandbox-version check group entry.
- `internal/sandbox/sandbox_test.go`: Tests for v1/v2
  image mapping, mismatch error, port fallback, and
  explicit `--image` override.
- `internal/doctor/*_test.go`: Test for the new doctor
  check.
- `docs/cli-reference.md`, `docs/usage.md`,
  `docs/configuration.md`: user-facing behavior changes
  (auto image-tag selection, mismatch error, port
  reporting, doctor sandbox-version check) documented,
  plus a `CHANGELOG.md` entry and the documentation
  tracker issue per the AGENTS.md documentation gate.
- No changes to `main`'s committed config shape (stays
  v1) and no duplication of #801's devcontainer scope.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

No inter-hero communication affected. The sandbox and
doctor artifacts remain self-describing; version labels on
the container image are consumed locally, not via runtime
hero coupling.

### II. Composability First

**Assessment**: PASS

The sandbox remains usable standalone. Version detection
degrades gracefully — when `opencode` is not installed,
existing error paths still apply. No new mandatory
dependency is introduced.

### III. Observable Quality

**Assessment**: PASS

Version-mismatch errors are machine-parseable (structured
error with both version strings). Doctor output is
self-describing with provenance. No format contract is
broken.

### IV. Testability

**Assessment**: PASS

All new behavior is testable via injected seams
(`ExecCmd`, `HTTPGet`/`HTTPDo`, `LookPath`) already
present in `sandbox.Options`. Tests cover both majors and
the mismatch path without external services.

### V. Security by Default

**Assessment**: PASS

No new secrets or privileged operations; port selection
uses only unprivileged ports; input validation on version
strings and explicit image references rejects unexpected
formats before the container runtime is invoked. Image
tags `:v1`/`:v2` are name-addressed references owned by
`unbound-force/containerfile#37`, so uf resolves an
auto-selected tag to its digest and creates the container
from the digest (SBX-FR-051, design.md D7). Residual: the
first resolution trusts the registry; verifying the
publisher is a follow-up (#1874).

### VI. Deterministic Execution

**Assessment**: PASS

Version detection and port selection are mechanical
procedures extracted to helpers with unit tests, not
re-reasoned from prose. Determinism pack DE-001 applies.

