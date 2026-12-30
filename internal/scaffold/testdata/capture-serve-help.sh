#!/usr/bin/env bash
# capture-serve-help.sh — mechanically captures the `opencode serve --help`
# output of both majors (SC-FR-028; design D7) so the scaffold drift suite
# can pin the embedded devcontainer template's postStartCommand flags
# (`opencode serve --port 4096`) against each surface.
#
# Procedure (the captures are never hand-authored):
#   1. v1 leg: verify the opencode on PATH reports a 1.x version, then
#      capture its `serve --help` (v1 prints the help text to stderr, so
#      the capture merges streams).
#   2. v2 leg: run the pinned @opencode/cli@<PIN> through npx, verify it
#      reports a 2.x version, then capture its `serve --help` from stdout
#      only (v2 prints the help text to stdout; stderr stays discarded so
#      npx noise can never pollute the golden).
#   3. Sanity-check each capture: non-empty, naming `serve`, and listing
#      `--port` — the flag the devcontainer postStartCommand passes today.
#      A pinned binary that dropped or renamed the flag fails the capture
#      here; that failure is the SC-FR-028 drift signal. Resolve it
#      (template change or requirement change) before refreshing the
#      goldens, and update the `--port` sanity check whenever the
#      template's flags change.
#
# Re-run this script on every 2.x pin bump (the FR-013 / Gatekeeping
# re-check list names serve flags) and whenever the devcontainer
# template's serve flags change; commit the regenerated captures with the
# change and keep `go test ./internal/scaffold` green.
#
# Requires: opencode (v1) on PATH, npx (node), and network access to the
# npm registry on first run.

set -euo pipefail

PIN="2.6.6"
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
out_v1="${1:-$script_dir/serve-help-v1.txt}"
out_v2="${2:-$script_dir/serve-help-v2.txt}"

for tool in opencode npx; do
  command -v "$tool" >/dev/null 2>&1 || {
    echo "missing required tool: $tool" >&2
    exit 1
  }
done

# verify_major <version-output> <major> — fails unless the binary's
# reported version names the expected major, in either major's output
# shape (v1 prints bare semver; v2 prefixes the binary name).
verify_major() {
  local version="$1" major="$2"
  if ! grep -qE "(^|[[:space:]])v?${major}\.[0-9]+" <<<"$version"; then
    echo "capture failed: expected a v${major} binary, got version '${version}'" >&2
    exit 1
  fi
}

# verify_capture <file> — sanity-checks a captured help surface so a
# failed or wrong-command capture cannot pose as a golden.
verify_capture() {
  local file="$1"
  if [[ ! -s "$file" ]]; then
    echo "capture failed: ${file} is empty" >&2
    exit 1
  fi
  if ! grep -qE '(^|[[:space:]])serve([[:space:]]|$)' "$file"; then
    echo "capture failed: ${file} does not name the serve command" >&2
    exit 1
  fi
  if ! grep -qE '(^|[[:space:]])--port([[:space:]=]|$)' "$file"; then
    echo "capture failed: ${file} does not list --port, the flag the devcontainer postStartCommand passes (SC-FR-028 drift — resolve before refreshing the goldens)" >&2
    exit 1
  fi
}

# v1 leg — the local binary must report major 1 before its help is
# golden. The capture runs into a temp file and moves into place only on
# success, so a failed capture never clobbers the committed golden.
v1_version="$(opencode --version 2>&1)"
verify_major "$v1_version" 1
tmp_v1="$(mktemp)"
if ! opencode serve --help >"$tmp_v1" 2>&1; then
  rm -f "$tmp_v1"
  echo "capture failed: opencode serve --help exited non-zero" >&2
  exit 1
fi
mv "$tmp_v1" "$out_v1"
verify_capture "$out_v1"

# v2 leg — the pinned CLI must report major 2 before its help is golden.
v2_version="$(npx -y "@opencode/cli@$PIN" --version 2>&1)"
verify_major "$v2_version" 2
tmp_v2="$(mktemp)"
if ! npx -y "@opencode/cli@$PIN" serve --help >"$tmp_v2" 2>/dev/null; then
  rm -f "$tmp_v2"
  echo "capture failed: npx -y @opencode/cli@$PIN serve --help exited non-zero" >&2
  exit 1
fi
mv "$tmp_v2" "$out_v2"
verify_capture "$out_v2"

echo "captured serve help for both majors:"
echo "  v1 (${v1_version}) -> ${out_v1}"
echo "  v2 (${v2_version}, @opencode/cli@${PIN}) -> ${out_v2}"
