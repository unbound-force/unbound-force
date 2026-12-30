<!-- capability: sandbox
     change: sandbox-opencode-major-matching
     originating_issue: 1180
     Version gating for the sandbox command: host-major
     image mapping, pre-attach mismatch guard, v2
     serve/attach flag audit, port-collision resilience,
     a doctor sandbox-version check, and digest
     resolution for auto-selected images. Design rationale
     and rejected alternatives: design.md (D1-D7). -->

Requirement numbering: SBX-FR-045 through SBX-FR-051 are
allocated for this change. SBX-FR-052 through SBX-FR-055
are reserved for future sandbox changes. The earlier
sandbox requirements live in the capability's archived
deltas under `openspec/changes/archive/` (bare
FR-001..FR-044 numbering, also referenced from
`internal/sandbox/` code comments — e.g. FR-005 health
check, FR-040..044 parent mount); sibling capabilities'
requirements live in their own
`openspec/changes/<change>/specs/<capability>/spec.md`
deltas. Requirement ids MUST stay inside the allocated
range.

## ADDED Requirements

### Requirement: Host Major Detection and Image Mapping

**ID: SBX-FR-045** This requirement MUST be satisfied.

The sandbox MUST detect the host's opencode major version
by running `opencode --version` and parsing its output, and
MUST map the major to the matching container image tag
(`:v1` for major 1, `:v2` for major 2) when no explicit
image is configured. An explicit `--image` flag or
`UF_SANDBOX_IMAGE` / config `sandbox.image` value MUST take
precedence over the auto-selected tag. Version detection
MUST be bounded: the command runs with a 3000 ms timeout
and the output read is capped at 4096 bytes (4 KiB); a
timeout or oversized output is treated as unparseable and
takes the fail-clearly path below.

#### Scenario: v1 host selects :v1 image

- **GIVEN** the host's `opencode --version` output is
  `opencode 1.8.3`
- **AND** no explicit `--image` flag is set
- **WHEN** the sandbox resolves its image
- **THEN** the resolved image MUST be
  `quay.io/unbound-force/opencode-dev:v1`

#### Scenario: v2 host selects :v2 image

- **GIVEN** the host's `opencode --version` output is
  `opencode 2.0.1`
- **AND** no explicit `--image` flag is set
- **WHEN** the sandbox resolves its image
- **THEN** the resolved image MUST be
  `quay.io/unbound-force/opencode-dev:v2`

#### Scenario: Explicit --image flag wins

- **GIVEN** the host's `opencode --version` output is
  `opencode 2.0.1`
- **AND** the user passes `--image my-registry/custom:tag`
- **WHEN** the sandbox resolves its image
- **THEN** the resolved image MUST be
  `my-registry/custom:tag` regardless of host major

#### Scenario: Host opencode not installed

- **GIVEN** `opencode --version` fails (binary not found)
- **WHEN** the sandbox resolves its image
- **THEN** the sandbox MUST fall back to the default image
  tag and MUST NOT fail (the missing-binary check is
  handled separately at attach/start time)

#### Scenario: Unparseable version output fails clearly

- **GIVEN** `opencode --version` exits successfully but its
  output does not contain a parseable major version (e.g.,
  empty output, missing major, or unexpected characters)
- **WHEN** the sandbox resolves its image
- **THEN** the sandbox MUST fail with a clear error quoting
  the raw output (truncated to at most 200 characters) and
  MUST NOT silently fall back to a default image

#### Scenario: Major with no mapped tag fails clearly

- **GIVEN** `opencode --version` reports a major version for
  which no sandbox image tag exists (e.g., major 3)
- **WHEN** the sandbox resolves its image
- **THEN** the sandbox MUST fail with a clear error naming
  the reported major and stating that no sandbox image maps
  to it

### Requirement: Explicit Image Validation

**ID: SBX-FR-046** This requirement MUST be satisfied.

An explicitly configured image value (`--image` flag,
`UF_SANDBOX_IMAGE` environment variable, or config
`sandbox.image`) MUST be validated before it is passed to
the container runtime. The validation MUST reject values
that are empty, exceed 512 characters, contain
whitespace or control characters, or do not match a valid
image reference shape (`registry/repo:tag` or
`registry/repo@digest`). The allowed charset is the
conservative subset of the OCI reference grammar: letters,
digits, single dots, dashes, underscores, forward slashes,
exactly one colon-separated tag or one `@`-separated
digest, and no other characters — any other byte
(including shell metacharacters) MUST be rejected. A
rejected value MUST fail with
a clear error naming the offending source (flag,
environment variable, or config key).

#### Scenario: Valid custom image is accepted

- **GIVEN** the user passes `--image my-registry/custom:tag`
- **AND** the value matches a valid image reference shape
- **WHEN** the sandbox resolves its image
- **THEN** the value MUST be accepted and used as the
  resolved image

#### Scenario: Malformed image value fails clearly

- **GIVEN** `UF_SANDBOX_IMAGE` is set to a value containing
  whitespace or shell metacharacters
- **WHEN** the sandbox resolves its image
- **THEN** the sandbox MUST fail before invoking the
  container runtime and MUST return an error naming
  `UF_SANDBOX_IMAGE` as the offending source

#### Scenario: Empty image value fails clearly

- **GIVEN** the user supplies an empty image value (e.g.,
  `--image ""`)
- **WHEN** the sandbox validates the value
- **THEN** the sandbox MUST fail before invoking the
  container runtime with an error naming the offending
  source

#### Scenario: Over-length image value fails clearly

- **GIVEN** `UF_SANDBOX_IMAGE` is set to a value longer
  than 512 characters
- **WHEN** the sandbox validates the value
- **THEN** the sandbox MUST fail before invoking the
  container runtime with an error naming
  `UF_SANDBOX_IMAGE` as the offending source

#### Scenario: Embedded null byte fails clearly

- **GIVEN** config `sandbox.image` contains an embedded
  NUL byte (0x00)
- **WHEN** the sandbox validates the value
- **THEN** the sandbox MUST fail before invoking the
  container runtime with an error naming the config key
  as the offending source

#### Scenario: Missing tag separator fails clearly

- **GIVEN** the user passes `--image
  quay.io/unbound-force/opencode-dev` with no `:tag` or
  `@digest` separator
- **WHEN** the sandbox validates the value
- **THEN** the sandbox MUST reject the value for not
  matching the required image reference shape

#### Scenario: Multiple colons fail clearly

- **GIVEN** the user passes `--image
  my-registry/custom:v1:extra` (more than one colon)
- **WHEN** the sandbox validates the value
- **THEN** the sandbox MUST reject the value — the
  reference shape allows exactly one colon-separated tag

### Requirement: Version Mismatch Guard Before Attach

**ID: SBX-FR-047** This requirement MUST be satisfied.

Before running `opencode attach`, the sandbox MUST compare
the host's opencode major version against the server's
major version and MUST fail early with a clear error when
they differ. The server major MUST be obtained from the
container image label or the health-endpoint response,
under an authoritative source contract. The label key
`io.unbound-force.opencode-major` (set by
`unbound-force/containerfile#37`) is authoritative; when
it is absent, the label `org.opencontainers.image.version`
MUST be read instead, and no other label key MUST be
consulted. The health-endpoint version MUST be read from
the top-level `version` string of the JSON response body,
in the exact form `<major>.<minor>.<patch>` (ASCII digits
joined by single dots, e.g. `2.0.1`); the server major is
the component before the first dot. Each source read MUST
be capped at 4096 bytes (4 KiB, matching SBX-FR-045's
output cap), and every extracted value MUST be validated
for shape and charset before it is used or logged: only a
non-empty ASCII digit string is accepted as the server
major (no sign, whitespace, or other characters), the
same strictness as the host parse; a value that fails
validation MUST be treated as unobtainable, and raw
unvalidated label or response bytes MUST NOT be logged or
interpolated into any message. When neither source yields
a valid server major, the sandbox MUST fail with a clear
error naming the sources that were tried instead of
proceeding to attach. The error message MUST name both
versions and suggest the correct image tag, and MUST
carry only the validated digit strings.

#### Scenario: Matching majors attach succeeds

- **GIVEN** the host's opencode major is 2
- **AND** the container image reports major 2 (via label or
  health endpoint)
- **WHEN** the sandbox proceeds to `opencode attach`
- **THEN** the attach MUST proceed (no mismatch error)

#### Scenario: Mismatched majors fail with clear message

- **GIVEN** the host's opencode major is 1
- **AND** the container image reports major 2
- **WHEN** the sandbox checks version compatibility
- **THEN** the sandbox MUST return an error whose message
  contains both version strings (e.g., host major and
  server major) and MUST NOT invoke `opencode attach`

#### Scenario: Mismatch message is actionable

- **GIVEN** a version mismatch is detected (host v1,
  server v2)
- **WHEN** the error is returned
- **THEN** the error message MUST include guidance on
  resolving the mismatch (e.g., the correct image tag or
  `--image` flag usage)

#### Scenario: Server major unobtainable fails closed

- **GIVEN** the container image carries no version label
- **AND** the health-endpoint response carries no version
  field
- **WHEN** the sandbox checks version compatibility
- **THEN** the sandbox MUST fail before invoking
  `opencode attach` with an error stating that the
  container's opencode version could not be determined,
  naming both sources that were tried and how to proceed
  (e.g., pass `--image` explicitly or update the image),
  and MUST NOT proceed silently

#### Scenario: Authoritative label key takes precedence

- **GIVEN** the container image carries both
  `io.unbound-force.opencode-major=2` and
  `org.opencontainers.image.version=1.8.3`
- **WHEN** the sandbox reads the server major
- **THEN** the sandbox MUST use the authoritative
  `io.unbound-force.opencode-major` value (2) and MUST
  ignore every other label key

### Requirement: OpenCode Serve and Attach Flag Compatibility

**ID: SBX-FR-048** This requirement MUST be satisfied.

The commands the sandbox constructs MUST be correct for
the detected opencode major. Under v1 the contract is
pinned: `opencode serve --port <port>` inside the
container, `opencode attach <url>` with
`url = http://localhost:<port>` on the host, and a health
probe of `GET http://localhost:<port>/health` that treats
any 2xx status as healthy. When the host or container
major is 2, the sandbox MUST verify each element against
the v2 CLI (`opencode serve --help`, `opencode attach
--help`, and the v2 health path), adjust the construction
sites for any difference, and record the verified v2
surface in the PR description. Tests MUST pin the
constructed arguments per detected major so the branch is
machine-checked, not re-derived from prose.

#### Scenario: v1 serve command is pinned

- **GIVEN** the resolved container image is the v1 variant
- **WHEN** the sandbox constructs the `opencode serve`
  command for the container
- **THEN** the command MUST be `opencode serve --port
  <port>` with no other flags

#### Scenario: v1 attach invocation is pinned

- **GIVEN** the host's opencode major is 1
- **WHEN** the sandbox constructs the `opencode attach`
  command
- **THEN** the command MUST be `opencode attach
  http://localhost:<port>`

#### Scenario: v1 health probe is pinned

- **GIVEN** the container is running opencode v1 and the
  server is healthy
- **WHEN** the sandbox probes the health endpoint
- **THEN** the probe MUST be `GET
  http://localhost:<port>/health` and MUST treat a 2xx
  status as healthy

#### Scenario: v2 construction is pinned in tests

- **GIVEN** the host or container major is 2
- **WHEN** the sandbox constructs the serve command,
  attach command, and health probe for that major
- **THEN** the constructed arguments MUST match the v2
  surface recorded in the PR description, and the test
  suite MUST pin them per major (a removed or renamed v2
  flag used by the constructor fails the test)

### Requirement: Port-Collision Resilience

**ID: SBX-FR-049** This requirement MUST be satisfied.

The sandbox MUST detect when the default host port (4096)
is already in use and MUST select a free port instead of
failing. The scan range is 4096-4110 inclusive: the
default port is tried first, then successive ports in
order. Each probe MUST be bounded by a 500 ms timeout,
and a probe that errors (including permission denied)
MUST be treated as "not free". The scan range is
intentionally non-configurable in this change: no `--port`
flag or environment override is added, keeping the
configuration surface minimal; a future change SHOULD
widen or parameterize the range only with a demonstrated
need (e.g., more concurrent sandboxes on one host than
the range allows). When the container runtime reports
a bind failure, the failure MUST be detected from the
runtime's exit code, never by parsing its stderr text.
The chosen port MUST be reported to the user on
stderr, and in detached mode the server URL (which carries
the chosen port) MUST be printed on stdout. When
no free port can be found within the scan range, the
sandbox MUST fail with a clear message. Two sandboxes with
different majors on the same host MUST be able to run
concurrently on different host ports.

#### Scenario: Default port free uses 4096

- **GIVEN** host port 4096 is not in use
- **WHEN** the sandbox starts
- **THEN** the sandbox MUST bind host port 4096 and report
  it

#### Scenario: Default port busy picks free port

- **GIVEN** host port 4096 is already bound (e.g., by
  another sandbox)
- **WHEN** a second sandbox starts on the same host
- **THEN** the sandbox MUST bind a free port (e.g., 4097
  or next available), report the chosen port, and the
  `opencode attach` URL MUST use that port

#### Scenario: Two majors concurrent

- **GIVEN** a v1 sandbox is running on host port 4096
- **WHEN** a v2 sandbox starts on the same host
- **THEN** the v2 sandbox MUST start on a different host
  port and both sandboxes MUST be independently
  attachable

#### Scenario: Bind race lost retries next port

- **GIVEN** the sandbox probed host port 4097 as free
- **AND** another process binds 4097 before the container
  runtime publishes it
- **WHEN** the runtime reports the port as already in use
- **THEN** the sandbox MUST retry with the next free port
  in the scan range (bounded by the same range) and report
  the port actually used; when the range is exhausted, the
  sandbox MUST fail with a clear error naming the last
  port tried

### Requirement: Doctor Sandbox-Version Check

**ID: SBX-FR-050** This requirement MUST be satisfied.

`uf doctor` MUST include a check that reports the host
opencode major version and the sandbox image tag it maps
to. The check's severity mapping is defined: it reports
Pass when the host major is read and maps to a tag (`:v1`
or `:v2`), and Warn when opencode is absent, when the
version output is unparseable, or when the reported major
has no mapped tag; the check MUST NOT report Fail for any
outcome. In `uf doctor --format json` output the check
serializes as a result object with the fields `name`
(`sandbox version`), `severity` (lowercase `"pass"` or
`"warn"`), and `message`; `detail`, `install_hint`, and
`install_url` are omitted when empty. A Warn from this
check MUST NOT change the exit code: doctor exits 0 while
no check reports Fail.

#### Scenario: Doctor reports v1 mapping

- **GIVEN** the host's `opencode --version` output is
  `opencode 1.8.3`
- **WHEN** `uf doctor` runs
- **THEN** the doctor output MUST include a result naming
  the host major (1) and the mapped sandbox image tag
  (`:v1`)

#### Scenario: Doctor reports v2 mapping

- **GIVEN** the host's `opencode --version` output is
  `opencode 2.0.1`
- **WHEN** `uf doctor` runs
- **THEN** the doctor output MUST include a result naming
  the host major (2) and the mapped sandbox image tag
  (`:v2`)

#### Scenario: Doctor handles missing opencode

- **GIVEN** `opencode` is not installed on the host
- **WHEN** `uf doctor` runs
- **THEN** the sandbox-version check MUST report that
  opencode is not found and MUST NOT cause `uf doctor`
  to exit with a non-zero status for this check alone

#### Scenario: JSON output exposes the machine contract

- **GIVEN** the host's `opencode --version` output is
  `opencode 2.0.1`
- **WHEN** `uf doctor --format json` runs
- **THEN** the sandbox-version check MUST serialize as a
  result object with `name` `sandbox version`, `severity`
  `"pass"`, and a `message` naming the host major (2) and
  the mapped tag (`:v2`), with `detail`, `install_hint`,
  and `install_url` omitted when empty, and `uf doctor`
  MUST exit 0

### Requirement: Auto-Selected Images Run by Digest

**ID: SBX-FR-051** This requirement MUST be satisfied.

When no explicit image is configured, the sandbox MUST
pull the selected tag, read the content digest of the
resulting local image, and create the container from
`<repository>@sha256:<digest>`, never from the tag. The
digest MUST match `sha256:` followed by exactly 64
lowercase hexadecimal characters before it is used or
printed. The sandbox MUST print the tag and the digest to
stderr. An explicitly configured image MUST be used as
given.

#### Scenario: The tag is resolved to a digest

- **GIVEN** no explicit image and a host major of 2
- **WHEN** the sandbox starts
- **THEN** the image reference passed to `podman` when the
  container is created MUST be
  `quay.io/unbound-force/opencode-dev@sha256:<digest>`
- **AND** stderr MUST name the `:v2` tag and that digest

#### Scenario: The tag moves after the sandbox exists

- **GIVEN** a persistent sandbox created from digest A
- **AND** the tag now points to digest B
- **WHEN** the existing sandbox is started or attached
- **THEN** it MUST still run the image with digest A

#### Scenario: Pull fails but a local copy exists

- **GIVEN** no explicit image, a failing pull, and a local
  image for the selected tag
- **WHEN** the sandbox starts
- **THEN** it MUST use the local image by its digest and
  MUST warn on stderr that it could not check for a newer
  image

#### Scenario: No usable digest

- **GIVEN** no explicit image, and the digest is missing or
  malformed, or the pull failed with no local copy
- **WHEN** the sandbox starts
- **THEN** it MUST fail with an error naming the tag and
  MUST NOT create a container from the tag

#### Scenario: Explicit image is used as given

- **GIVEN** the user passes `--image my-registry/custom:tag`
- **WHEN** the sandbox starts
- **THEN** `my-registry/custom:tag` MUST be used unchanged

## MODIFIED Requirements

No requirements modified.

## REMOVED Requirements

No requirements removed.

