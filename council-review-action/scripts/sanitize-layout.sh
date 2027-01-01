#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Build the sanitized review layout for OpenCode v2 (issue #1707,
# FR-022 layer 1: isolation by absence).
#
# OpenCode v2 has no --pure flag. Repo-declared plugins and MCP
# servers execute at startup regardless of model behavior, and the
# OPENCODE_CONFIG_CONTENT overlay can only ADD config — it cannot
# subtract a hostile checkout's opencode.json. The only verified
# replacement is to run the review from a sanitized copy of the
# workspace: nothing opencode can auto-load survives the copy.
#
# This is the ONE sanitize code path for every agent-discovery mode
# (repo / bundled / single). The "Detect Divisor agents" step has
# already normalized the workspace before this runs.
#
# The sanitized opencode.json (layer 2: deny-by-default v2
# permissions) comes from the fused, versioned artifact in
# isolation/ — one file produces BOTH layers so they cannot drift.
#
# Required env: ACTION_PATH, WORKSPACE_DIR, ISOLATION_VERSION
# Optional env: SCRATCH_DIR, AGENTS_PATTERN, GITHUB_OUTPUT
#
# Outputs (when GITHUB_OUTPUT is set): scratch_dir=<path>
set -euo pipefail

# Fallback GITHUB_OUTPUT for local testing
: "${GITHUB_OUTPUT:=/dev/null}"

: "${ACTION_PATH:?ACTION_PATH is required (the action checkout root)}"
: "${WORKSPACE_DIR:?WORKSPACE_DIR is required (the consumer workspace)}"
: "${ISOLATION_VERSION:?ISOLATION_VERSION is required (the fused artifact version the caller expects)}"

AGENTS_PATTERN="${AGENTS_PATTERN:-.opencode/agents/divisor-*.md}"
ISOLATION_DIR="${ACTION_PATH}/isolation"
FUSED_ARTIFACT="${ISOLATION_DIR}/sanitized-opencode.json"
MANIFEST="${ISOLATION_DIR}/manifest.json"
SCRATCH_DIR="${SCRATCH_DIR:-${RUNNER_TEMP:-${TMPDIR:-/tmp}}/council-review-v2-scratch}"

die() {
  echo "::error::sanitize-layout: ${1}"
  exit 1
}

for tool in jq sha256sum tar; do
  command -v "${tool}" >/dev/null 2>&1 || die "${tool} required but not found"
done

[[ -f "${FUSED_ARTIFACT}" ]] || die "fused artifact missing: ${FUSED_ARTIFACT}"
[[ -f "${MANIFEST}" ]] || die "manifest missing: ${MANIFEST}"

# ── Fused-artifact provenance (fail closed) ─────────────────────
# The manifest maps the artifact version to its sha256. A caller
# requesting a version that does not match the shipped artifact, or
# an artifact whose bytes no longer match the manifest, stops the
# run: isolation changes must be conscious and tested, never silent.
MANIFEST_VERSION=$(jq -r '.version' "${MANIFEST}")
MANIFEST_SHA=$(jq -r '.sha256' "${MANIFEST}")
MANIFEST_ARTIFACT=$(jq -r '.artifact' "${MANIFEST}")

[[ "${MANIFEST_VERSION}" != "null" ]] || die "manifest has no version field"
[[ "${MANIFEST_SHA}" != "null" ]] || die "manifest has no sha256 field"
[[ "${MANIFEST_ARTIFACT}" == "sanitized-opencode.json" ]] \
  || die "manifest artifact must be sanitized-opencode.json"

if [[ "${ISOLATION_VERSION}" != "${MANIFEST_VERSION}" ]]; then
  die "isolation-version ${ISOLATION_VERSION} requested, but the shipped fused artifact is version ${MANIFEST_VERSION} (sha256 ${MANIFEST_SHA:0:12}…). Bump the action's isolation-version input to ${MANIFEST_VERSION}."
fi

ACTUAL_SHA=$(sha256sum "${FUSED_ARTIFACT}" | awk '{print $1}')
if [[ "${ACTUAL_SHA}" != "${MANIFEST_SHA}" ]]; then
  die "fused artifact checksum mismatch: manifest records ${MANIFEST_SHA:0:12}…, file is ${ACTUAL_SHA:0:12}…. Regenerate isolation/manifest.json (version ${MANIFEST_VERSION}) in the same change."
fi

# ── Scratch-dir sanity (fail closed) ────────────────────────────
WORKSPACE_ABS=$(cd "${WORKSPACE_DIR}" && pwd)
mkdir -p "$(dirname "${SCRATCH_DIR}")"
SCRATCH_PARENT=$(dirname "${SCRATCH_DIR}")
SCRATCH_PARENT_ABS=$(cd "${SCRATCH_PARENT}" && pwd)
SCRATCH_ABS="${SCRATCH_PARENT_ABS}/$(basename "${SCRATCH_DIR}")"

[[ "${SCRATCH_ABS}" != "${WORKSPACE_ABS}" ]] \
  || die "SCRATCH_DIR must not equal the workspace"
case "${SCRATCH_ABS}/" in
  "${WORKSPACE_ABS}/"*) die "SCRATCH_DIR must live outside the workspace" ;;
esac

rm -rf "${SCRATCH_ABS}"
mkdir -p "${SCRATCH_ABS}"

# ── Stage the safe subset from the workspace .opencode/ ─────────
# Only reviewer methodology files come back after sanitization:
# agent definitions matching AGENTS_PATTERN, the two review
# commands the prompt references, and the convention packs the
# agents load. Plugins, packages and every config file never
# return — that absence is the isolation.
STAGE=$(mktemp -d)
trap 'rm -rf "${STAGE}"' EXIT

stage_under() {
  # stage_under <relative-dir-under-.opencode> <find-glob>
  local rel="$1" glob="$2" src f
  src="${WORKSPACE_ABS}/.opencode/${rel}"
  [[ -d "${src}" ]] || return 0
  while IFS= read -r f; do
    [[ -f "${f}" ]] || continue
    # Every staged path must stay under .opencode/
    case "${f}" in "${WORKSPACE_ABS}/.opencode/"*) ;; *) continue ;; esac
    mkdir -p "${STAGE}/${rel}"
    cp -a "${f}" "${STAGE}/${rel}/"
  done < <(find "${src}" -maxdepth 1 -name "${glob}" -type f 2>/dev/null)
}

# Agents: honor the caller's pattern, restricted to files directly
# under .opencode/agents/ (the pattern was validated by the
# "Detect Divisor agents" step: no "..", no absolute paths).
AGENT_GLOB=$(basename "${AGENTS_PATTERN}")
stage_under "agents" "${AGENT_GLOB}"

# Methodology commands and convention packs: fixed allowlist.
stage_under "commands" "review-council.md"
stage_under "commands" "review-pr.md"
stage_under "uf/packs" "*.md"

# ── Copy the workspace, minus every opencode load path ──────────
# Excluded from the copy: the entire .opencode/ directory (its
# plugins/ auto-load on v2 even with plugin: []), the repo's
# opencode.json / opencode.jsonc / .opencode.json (project config
# is discovered from the cwd), and .git (no review reads it and it
# roughly doubles the copy). Nothing else is removed: the reviewer
# keeps the same read surface over the PR tree it had on v1.
# Non-regular entries (symlinks, FIFOs, sockets, devices) never
# reach the archive: tar preserves them as-is, and a PR-planted
# symlink (`leak -> $RUNNER_TEMP/creds.json`) would survive into
# the scratch tree where the review model's read/glob allows could
# follow it — defeating the isolation-by-absence guarantee
# (FR-022 layer 1). The find filter prunes them at the source;
# the post-copy verification below re-asserts the invariant.
(
  cd "${WORKSPACE_ABS}"
  find . \
    \( -path './.opencode' -o -path './.git' \
       -o -path './opencode.json' -o -path './opencode.jsonc' \
       -o -path './.opencode.json' \) -prune -o \
    \( ! -type d -a ! -type f \) -prune -o \
    -print0 |
  tar --null --no-recursion --files-from=- -cf -
) | tar -C "${SCRATCH_ABS}" -xf -

# ── Write the fused artifact as the project config (layer 2) ────
cp "${FUSED_ARTIFACT}" "${SCRATCH_ABS}/opencode.json"

# ── Restore the staged safe subset ──────────────────────────────
if [[ -n "$(ls -A "${STAGE}" 2>/dev/null || true)" ]]; then
  mkdir -p "${SCRATCH_ABS}/.opencode"
  cp -a "${STAGE}/." "${SCRATCH_ABS}/.opencode/"
fi

# ── Verify the sanitized layout (fail closed) ───────────────────
[[ ! -d "${SCRATCH_ABS}/.opencode/plugins" ]] \
  || die "sanitized layout still contains .opencode/plugins/"
[[ ! -d "${SCRATCH_ABS}/.opencode/packages" ]] \
  || die "sanitized layout still contains .opencode/packages/"
for cfg in opencode.jsonc .opencode.json; do
  [[ ! -e "${SCRATCH_ABS}/${cfg}" ]] \
    || die "sanitized layout still contains ${cfg}"
done
# FR-022 layer 1: the scratch tree must hold only regular files
# and directories. A symlink, FIFO, socket, or device that slipped
# past the copy filter could let the review model's read/glob
# reach the runner's filesystem, so fail closed on the first
# non-regular entry found.
NONREGULAR=$(find "${SCRATCH_ABS}" \( ! -type f -a ! -type d \) -print -quit)
[[ -z "${NONREGULAR}" ]] \
  || die "sanitized layout contains non-regular entry: ${NONREGULAR}"
COPIED_SHA=$(sha256sum "${SCRATCH_ABS}/opencode.json" | awk '{print $1}')
[[ "${COPIED_SHA}" == "${MANIFEST_SHA}" ]] \
  || die "sanitized opencode.json does not match the fused artifact"

STAGED_AGENTS=$(find "${SCRATCH_ABS}/.opencode/agents" -type f 2>/dev/null | wc -l | tr -d ' ')
COPIED_FILES=$(find "${SCRATCH_ABS}" -type f | wc -l | tr -d ' ')

echo "::notice::Sanitized review layout ready at ${SCRATCH_ABS} (${COPIED_FILES} files, ${STAGED_AGENTS} agent(s), isolation v${MANIFEST_VERSION})"
echo "scratch_dir=${SCRATCH_ABS}" >> "${GITHUB_OUTPUT}"
