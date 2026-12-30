<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Foundation — host version helpers and port probe

- [x] 1.1 Add `parseOpencodeMajor(versionOutput string) (int, error)` in `internal/sandbox/version.go` — parses `opencode --version` output (e.g., `opencode 1.8.3`, `opencode 2.0.1`) and returns the major version; rejects unexpected formats with an error.
- [x] 1.2 Add `resolveSandboxImage(opts Options) string` helper in `internal/sandbox/version.go` — runs `opencode --version` via `opts.ExecCmd` with a 3000 ms timeout and a 4096-byte (4 KiB) output cap (timeout or oversized output takes the unparseable fail-clearly path), calls `parseOpencodeMajor`, maps major 1 to `quay.io/unbound-force/opencode-dev:v1` and major 2 to `:v2`; when `opts.Image` is already set (explicit `--image` / env / config) returns it unchanged; when opencode is absent falls back to the current default tag.
- [x] 1.3 Add `findFreePort(startPort int, checkPort func(port int) bool) int` helper in `internal/sandbox/port.go` — probes ports starting at `startPort` (4096) using an injectable `checkPort` function (TCP dial/listen probe bounded by a 500 ms timeout in production, stub in tests; a probe error, including permission denied, counts as "not free"); returns the first free port or an error when none is free in the scan range (4096–4110).

## 2. Image selection wiring

- [x] 2.1 Update `DefaultConfig(opts Options) Options` in `internal/sandbox/config.go` to call `resolveSandboxImage` when `opts.Image` is empty (after the existing `UF_SANDBOX_IMAGE` env check); keep the explicit-flag-wins precedence chain intact.
- [x] 2.2 Add `DefaultImageV1` / `DefaultImageV2` constants in `internal/sandbox/config.go` — `quay.io/unbound-force/opencode-dev:v1` and `:v2`; keep `DefaultImage` as the fallback for the missing-binary path.
- [x] 2.3 Add `validateImageRef(ref string) error` in `internal/sandbox/config.go` and call it wherever an explicit image value enters the resolution path (`--image` flag / `UF_SANDBOX_IMAGE` / config `sandbox.image`) — reject empty, over-length (>512 chars), whitespace or control characters, and values outside the conservative OCI-reference charset (letters, digits, single dots, dashes, underscores, forward slashes, exactly one colon tag or `@digest`, nothing else), with an error naming the offending source; the auto-selected `:v1`/`:v2` constants bypass the check.
- [x] 2.4 Resolve auto-selected images to a digest (SBX-FR-051, design.md D7): add a helper that pulls the selected tag, reads and validates the local image's digest via `opts.ExecCmd`, and returns `<repository>@sha256:<digest>`; use the result for label reads, ephemeral `Start`, `PodmanBackend.Create` and the DevPod template; print the tag and digest to stderr; offline, use the local copy by digest with a warning; with no usable digest, fail. Explicit images are unchanged. Existing persistent containers are not re-resolved.

## 3. Version mismatch guard

- [x] 3.1 Add `getServerMajor(opts Options) (int, error)` helper in `internal/sandbox/sandbox.go` — obtains the container's opencode major from the image label (via `podman inspect` label) or, when no label yields a major, from the health-endpoint response body; the label key `io.unbound-force.opencode-major` is authoritative, `org.opencontainers.image.version` is the fallback label, and no other label key is read; the health-endpoint version is the top-level `version` string of the JSON body in the form `<major>.<minor>.<patch>` (major = component before the first dot); each source read is capped at 4096 bytes (4 KiB) and every extracted value is validated for shape and charset before it is used or logged (only a non-empty ASCII digit string is accepted, mirroring `parseOpencodeMajor` strictness; raw unvalidated bytes are never logged or interpolated); returns an error when neither source yields a valid major, naming both sources that were tried (image label, health endpoint) and how to proceed (pass `--image` explicitly or update the image).
- [x] 3.2 Add `checkVersionMatch(hostMajor, serverMajor int) error` helper — returns nil when majors match, otherwise an error naming both majors and suggesting the correct image tag (e.g., `host opencode v1 != container v2 — use --image ...:v1 or install matching opencode`).
- [x] 3.3 Wire the mismatch guard into `Attach(opts Options) error` in `internal/sandbox/sandbox.go` — after the running-container check but before `ExecInteractive("opencode", "attach", ...)`, call `parseOpencodeMajor` (host) and `getServerMajor` (container), then `checkVersionMatch`; on mismatch OR unobtainable server major return the error without invoking attach (fail closed).
- [x] 3.4 Wire the same guard into the ephemeral `Start` path in `internal/sandbox/sandbox.go` (after health check, before attach) and into `PodmanBackend.Attach` / `DevPodBackend.Attach` where they construct the attach URL; the unobtainable-server-major path fails closed there too.
- [x] 3.5 Audit and update `opencode serve` flag construction for v2 — run `opencode serve --help` under both v1 and v2, diff the flag surface, and adjust `buildRunArgs` / `buildPersistentRunArgs` and any devcontainer `postStartCommand` generation so v2 flags are correct; similarly verify `opencode attach` URL/flag format for v2.
- [x] 3.6 Verify and update the health-check endpoint path for v2 — confirm whether `http://localhost:<port>/health` is still correct under v2; if v2 changed the path, parameterize it (e.g., `healthEndpoint(major int) string`) and thread it through `waitForHealth` and `gatewayHealthCheck`.

## 4. Port-collision resilience

- [x] 4.1 Update ephemeral `Start` in `internal/sandbox/sandbox.go` to call `findFreePort(DefaultServerPort, probePort)` before `buildRunArgs`; pass the chosen port into `buildRunArgs` (replace the hard-coded `DefaultServerPort` in the `-p` publish arg and in the health-check/attach URLs) and log the chosen port to `opts.Stderr`; when the runtime reports the chosen port already in use at bind time (TOCTOU race), retry with the next free port in the scan range and fail with a clear error naming the last port tried when exhausted.
- [x] 4.2 Update `PodmanBackend.Create` in `internal/sandbox/podman.go` and `PodmanBackend.Start` similarly — resolve the free port, use it for the container publish and server URL, and surface bind-time port-in-use failures as a retry, not an opaque podman error.
- [x] 4.3 Update `DevPodBackend` paths in `internal/sandbox/devpod.go` if they publish or report the sandbox port, with the same bind-race retry behavior where the backend controls the publish.

## 5. Doctor integration

- [x] 5.1 Add `checkSandboxVersion(opts *Options) CheckResult` in `internal/doctor/checks.go` — runs `opencode --version` via `opts.ExecCmd`, parses major, maps to `:v1`/`:v2`, and returns Pass with a message like `host opencode v2 → sandbox image :v2 (quay.io/...:v2)`; returns Warn (never Fail) when opencode is absent, when the version output is unparseable, or when the reported major has no mapped tag; the result carries `name` `sandbox version`, `severity`, and `message` (serializing `detail`/`install_hint`/`install_url` only when non-empty), and a Warn does not change doctor's exit code.
- [x] 5.2 Wire the new check into `Run` in `internal/doctor/doctor.go` (via `appendConditionalGroups` or as an unconditional group) so `uf doctor` includes it.

## 6. Tests

- [x] 6.1 Tests for `parseOpencodeMajor` — v1 string (`opencode 1.8.3` → 1), v2 string (`opencode 2.0.1` → 2), edge formats, and invalid input error (empty output, missing major, trailing junk, non-UTF8) in `internal/sandbox/sandbox_test.go`; tests for `resolveSandboxImage` unparseable-output and unmapped-major (e.g., 3) failure paths with clear errors quoting the raw output (truncated to at most 200 characters) or naming the major.
- [x] 6.2 Tests for `resolveSandboxImage` — v1 host selects `:v1`, v2 host selects `:v2`, explicit `--image` wins, missing binary falls back, in `internal/sandbox/sandbox_test.go`.
- [x] 6.3 Tests for `checkVersionMatch` and `getServerMajor` — mismatched majors return error naming both versions, matching majors pass, error message contains guidance, unobtainable server major (no label, no version in health response) fails closed naming both sources tried, invalid/spoofed label or oversized/overspliced health responses are rejected as unobtainable (only validated digit strings reach the error), the authoritative label key wins when both label keys are present, the health-endpoint `version` string is accepted only in `<major>.<minor>.<patch>` form, and raw unvalidated label/response bytes never appear in errors or logs, in `internal/sandbox/sandbox_test.go`.
- [x] 6.4 Tests for the mismatch guard in `Attach`/`Start` — mismatched pair does not invoke `ExecInteractive("opencode", "attach", ...)`, matched pair proceeds, in `internal/sandbox/sandbox_test.go`.
- [x] 6.5 Tests for port resilience — default port free uses 4096, default busy picks next free, two majors concurrent get distinct ports, bind-race lost retries next port, scan exhausted returns clear error, in `internal/sandbox/sandbox_test.go` (inject `checkPort` stub).
- [x] 6.6 Tests for serve/attach flag correctness — v1 and v2 flag construction produces correct args (no removed/renamed flags), health endpoint path parameterized correctly, in `internal/sandbox/sandbox_test.go`.
- [x] 6.7 Tests for the doctor sandbox-version check — v1 mapping, v2 mapping, missing opencode reports Warn without failing doctor, unparseable version output and unmapped major report Warn (never Fail), `--format json` serialization carries `name` `sandbox version`, `severity`, and `message` with empty optional fields omitted, and a Warn leaves the exit code 0, in `internal/doctor/doctor_test.go` (or new test file).
- [x] 6.8 Tests for `validateImageRef` — valid custom image accepted; malformed values (empty, whitespace/shell metacharacters, over-length >512 chars, embedded NUL byte, missing `:tag`/`@digest` separator, multiple colons) rejected with an error naming the offending source, in `internal/sandbox/sandbox_test.go`.
- [x] 6.9 Tests for digest resolution — one per SBX-FR-051 scenario, plus the DevPod template image, all through the `ExecCmd` seam with no network.

## 7. Validation and constitution alignment

- [x] 7.1 Run `go test -race -count=1 ./internal/sandbox/... ./internal/doctor/...` — all tests pass; `go vet ./...` and `golangci-lint run` clean.
- [x] 7.2 Manual verification: `uf sandbox` from a v1 host starts with `:v1` and attaches; from a v2 host starts with `:v2` and attaches; mismatched pair (e.g., host v1 + `:v2` image via explicit flag) fails early with message naming both versions; two sandboxes on one host get distinct ports; `uf doctor` reports host major and mapped image.
- [x] 7.3 Constitution alignment verification — confirm: I. Autonomous Collaboration PASS (no hero coupling), II. Composability First PASS (graceful degrade when opencode absent), III. Observable Quality PASS (structured mismatch error, doctor provenance), IV. Testability PASS (all new behavior via injected seams), V. Security by Default PASS (no new secrets/privileges; auto-selected images run by digest, SBX-FR-051), VI. Deterministic Execution PASS (mechanical helpers with tests).
- [x] 7.4 Documentation: update `docs/cli-reference.md` (image-tag selection, the printed image digest, mismatch error, port reporting, doctor sandbox-version check), `docs/usage.md` (sandbox examples), and `docs/configuration.md` (`sandbox.image` / `UF_SANDBOX_IMAGE` precedence and the new default tag mapping); add a `CHANGELOG.md` entry; file the documentation tracker issue for the user-facing changes per the AGENTS.md documentation gate.

