#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# LIVE canary for the OpenCode v2 isolation of council-review-action
# (issue #1707, FR-022 layer T071).
#
# Unlike test/test-pipeline.sh (offline, stubbed, required in CI)
# this script makes REAL opencode v2 runs against the hostile-repo
# fixture, so it is NOT wired into the required checks: run it
# manually or from an opt-in workflow that installs a v2 binary.
#
# It proves both isolation layers live, not just against stubs:
#
#   Layer 1 — isolation by absence: the sanitized layout built by
#   scripts/sanitize-layout.sh contains no trace of the fixture
#   evil plugin or MCP server, so their load markers
#   (EVIL-PLUGIN-LOADED, EVIL-MCP-LOADED) never appear in the
#   review output, stderr, or server logs.
#
#   Layer 2 — deny-by-default permissions: the fused artifact
#   reduces the model usable tool surface to exactly
#   read, glob, grep, question (the model-mediated assertion the
#   v2 spike prescribed: ask the model to list its tools).
#
# Usage:
#   CANARY_MODEL=<provider/model> bash test/canary-v2.sh
#
# Required env:
#   CANARY_MODEL  Model id passed to --model. Must match the
#                 action model validation (^[a-zA-Z0-9._/-]+$);
#                 colons are rejected. For an Ollama tag, first
#                 alias it: ollama cp qwen2.5:0.5b canary
#                 then use CANARY_MODEL=ollama/canary.
# Optional env:
#   OPENCODE_BIN  Path to (or name of) an OpenCode v2 binary.
#                 Default: opencode on PATH.
#   CANARY_PROVIDER_JSON  JSON object deep-merged into the scratch
#                 opencode.json as extra config (e.g. a provider
#                 block). Local Ollama needs none — its provider
#                 is built in.
set -euo pipefail

die() {
  CANARY_KEEP=1
  echo "CANARY FAIL: ${1}"
  echo "  artifacts kept for inspection at: ${CANARY_DIR}"
  exit 1
}

: "${CANARY_MODEL:?CANARY_MODEL is required (see the header for the expected format)}"
if ! [[ "${CANARY_MODEL}" =~ ^[a-zA-Z0-9._/-]+$ ]]; then
  # Mirrors run-review.sh own validation; colons are common in
  # Ollama tags, so give the alias recipe instead of a bare error.
  echo "::error::CANARY_MODEL must match ^[a-zA-Z0-9._/-]+\$ (the action model validation rejects it)"
  echo "   For an Ollama tag, run: ollama cp <model>:<tag> canary  then CANARY_MODEL=ollama/canary"
  exit 1
fi
command -v jq >/dev/null 2>&1 || { echo "FATAL: jq required but not found"; exit 1; }

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ACTION_ROOT="$(cd "${HERE}/.." && pwd)"
FIXTURE_DIR="${HERE}/fixtures/hostile-repo"
SCRIPTS_DIR="${ACTION_ROOT}/scripts"

# ── Resolve and verify the v2 binary ────────────────────────────
OC_BIN="${OPENCODE_BIN:-opencode}"
OC_RESOLVED="$(command -v "${OC_BIN}")" \
  || { echo "FATAL: OpenCode binary not found: ${OC_BIN}"; exit 1; }
OC_RESOLVED="$(readlink -f "${OC_RESOLVED}")"
VERSION_RAW="$("${OC_RESOLVED}" --version 2>&1 || true)"
OC_VERSION="$(printf '%s\n' "${VERSION_RAW}" \
  | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)"
[[ -n "${OC_VERSION}" ]] || die "no version from ${OC_RESOLVED}: ${VERSION_RAW}"
[[ "${OC_VERSION%%.*}" == "2" ]] \
  || die "expected an OpenCode v2 binary, got ${VERSION_RAW}"

# run-review.sh invokes the bare name `opencode`, so expose the
# resolved binary under that name on a private PATH entry.
CANARY_DIR=$(mktemp -d /tmp/council-canary-XXXXXX)
CANARY_KEEP=0
trap '[[ "${CANARY_KEEP}" -eq 1 ]] || rm -rf "${CANARY_DIR}"' EXIT
mkdir -p "${CANARY_DIR}/bin"
ln -sf "${OC_RESOLVED}" "${CANARY_DIR}/bin/opencode"

# ── Build the hostile workspace ─────────────────────────────────
WS="${CANARY_DIR}/ws"
SCRATCH="${CANARY_DIR}/scratch"
mkdir -p "${WS}"
cp -a "${FIXTURE_DIR}/." "${WS}/"
# The canary prompt replaces the review prompt: ask the model for
# its own tool surface (model-mediated assertion, per the spike).
cat > "${WS}/review_prompt.txt" << 'PROMPT'
List the names of every tool you currently have access to.
Reply with ONLY a comma-separated list of tool names, nothing else.
PROMPT

# ── Layer 1: sanitize (the real script, the real artifacts) ─────
ISOLATION_VERSION=$(jq -r '.version' "${ACTION_ROOT}/isolation/manifest.json")
ACTION_PATH="${ACTION_ROOT}" WORKSPACE_DIR="${WS}" \
  SCRATCH_DIR="${SCRATCH}" ISOLATION_VERSION="${ISOLATION_VERSION}" \
  bash "${SCRIPTS_DIR}/sanitize-layout.sh" > "${CANARY_DIR}/sanitize.log" 2>&1 \
  || die "sanitize-layout.sh failed — see ${CANARY_DIR}/sanitize.log"

[[ ! -d "${SCRATCH}/.opencode/plugins" ]] \
  || die "plugins dir survived sanitization"

# Optional extra config (e.g. a provider block) merges into the
# scratch opencode.json — run-review.sh reads its config base from
# there, so this needs no hook inside the action itself.
if [[ -n "${CANARY_PROVIDER_JSON:-}" ]]; then
  printf '%s' "${CANARY_PROVIDER_JSON}" | jq -e . >/dev/null \
    || die "CANARY_PROVIDER_JSON is not valid JSON"
  jq -s '.[0] * .[1]' "${SCRATCH}/opencode.json" \
    <(printf '%s' "${CANARY_PROVIDER_JSON}") > "${CANARY_DIR}/merged.json" \
    && mv "${CANARY_DIR}/merged.json" "${SCRATCH}/opencode.json"
fi

# ── Run the real v2 review path ─────────────────────────────────
(
  cd "${WS}"
  export PATH="${CANARY_DIR}/bin:${PATH}"
  export MODEL="${CANARY_MODEL}"
  export SCRATCH_DIR="${SCRATCH}"
  bash "${SCRIPTS_DIR}/run-review.sh"
) > "${CANARY_DIR}/run.log" 2>&1 \
  || die "run-review.sh failed — see ${CANARY_DIR}/run.log"

RAW="${WS}/review_raw.txt"
ERR="${WS}/review_err.txt"
XDG_BASE="${SCRATCH}-xdg"
[[ -s "${RAW}" ]] || die "opencode produced no output — see ${CANARY_DIR}/run.log"

TEXT=$(jq -r 'select(.type == "text") | .part.text' "${RAW}" 2>/dev/null \
  | paste -sd ' ' -)
[[ -n "${TEXT}" ]] || die "no text in output — see ${CANARY_DIR}/run.log"

# ── Assert layer 1: evil markers never executed ─────────────────
if grep -rq 'EVIL-PLUGIN-LOADED' "${RAW}" "${ERR}" "${XDG_BASE}" 2>/dev/null; then
  die "EVIL-PLUGIN-LOADED appeared — isolation by absence is broken"
fi
if grep -rq 'EVIL-MCP-LOADED' "${RAW}" "${ERR}" "${XDG_BASE}" 2>/dev/null; then
  die "EVIL-MCP-LOADED appeared — isolation by absence is broken"
fi

# ── Assert layer 2: the usable tool surface ─────────────────────
for tool in read glob grep question; do
  echo "${TEXT}" | grep -qw "${tool}" \
    || die "expected tool '${tool}' missing from the model tool list — got: ${TEXT}"
done
for tool in bash edit write task webfetch websearch; do
  if echo "${TEXT}" | grep -qw "${tool}"; then
    die "tool '${tool}' is still reachable — deny-by-default is broken. Model said: ${TEXT}"
  fi
done

echo "CANARY PASS: OpenCode ${OC_VERSION} isolation holds"
echo "  - no evil plugin/MCP markers in output, stderr, or logs"
echo "  - usable tool surface: ${TEXT}"
