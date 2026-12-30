#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Run council review via opencode run. OpenCode auto-discovers
# .opencode/ context (agents, commands, packs) and delegates to
# Divisor personas when available.
#
# Supports OpenCode v1 and v2 (issue #1707, FR-022):
#   v1 — --pure skips external MCP plugins; the v1 "permission"
#        object denies write/execute tools. Runs from the
#        workspace, exactly as before.
#   v2 — --pure no longer exists. The review runs from the
#        sanitized layout built by scripts/sanitize-layout.sh
#        (isolation by absence: repo plugins/MCP/config never
#        enter the run directory) and the fused, versioned
#        artifact supplies the deny-by-default v2 "permissions"
#        array (wildcard deny + read/glob/grep allows).
#
# Required env: MODEL
# Required env on v2: SCRATCH_DIR (the sanitize step's
#                     scratch_dir output)
# Optional env: GOOGLE_CLOUD_PROJECT, VERTEX_LOCATION,
#               GOOGLE_APPLICATION_CREDENTIALS
set -euo pipefail

# Validate model input against shell metacharacters
if ! [[ "${MODEL}" =~ ^[a-zA-Z0-9._/-]+$ ]]; then
  echo "::error::model contains invalid characters"
  exit 1
fi

PROVIDER="${MODEL%%/*}"
MODEL_NAME="${MODEL#*/}"

# ── OpenCode version detection (fail closed) ─────────────────────
# v1 and v2 need different isolation mechanics. An unparseable or
# unsupported version stops the run rather than guessing: printing
# a review under the wrong isolation model is worse than failing.
# v1 prints a bare semver ("1.15.13"); v2 prefixes it
# ("opencode v2.6.6") — the first semver in the output wins.
VERSION_RAW="$(opencode --version 2>&1 || true)"
OC_VERSION="$(printf '%s\n' "${VERSION_RAW}" \
  | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1 || true)"
if [[ -z "${OC_VERSION}" ]]; then
  echo "::error::unable to detect OpenCode version from: ${VERSION_RAW}"
  exit 1
fi
OC_MAJOR="${OC_VERSION%%.*}"
case "${OC_MAJOR}" in
  1|2) ;;
  *)
    echo "::error::unsupported OpenCode version ${OC_VERSION} (major ${OC_MAJOR}); supported majors: 1, 2"
    exit 1
    ;;
esac

export OPENCODE_CONFIG_CONTENT

if [[ "${OC_MAJOR}" == "2" ]]; then
  # ── v2: config from the sanitized layout ───────────────────────
  # The scratch's opencode.json IS the checksum-verified fused
  # artifact (plugin: [], mcp: {}, deny-by-default permissions).
  # OPENCODE_CONFIG_CONTENT can only ADD to it, never subtract.
  : "${SCRATCH_DIR:?SCRATCH_DIR is required on OpenCode v2 (set it to the scratch_dir output of the sanitize step)}"
  if [[ ! -d "${SCRATCH_DIR}" ]]; then
    echo "::error::sanitized scratch dir not found: ${SCRATCH_DIR} — run scripts/sanitize-layout.sh first"
    exit 1
  fi
  if [[ ! -f "${SCRATCH_DIR}/opencode.json" ]]; then
    echo "::error::sanitized opencode.json missing under ${SCRATCH_DIR}"
    exit 1
  fi
  CONFIG_BASE=$(cat "${SCRATCH_DIR}/opencode.json")

  if [[ "${PROVIDER}" == "google-vertex-anthropic" ]]; then
    # Merge Vertex provider config with the fused isolation
    # config. jq '+' uses right-side-wins for duplicate keys.
    # Safe: left ($base) contributes "$schema", "plugin", "mcp",
    # "permissions"; right contributes "provider" — no overlap.
    # Do NOT add any left-side key to the right block; it would
    # silently overwrite the deny config.
    OPENCODE_CONFIG_CONTENT=$(jq -n \
      --arg model "${MODEL_NAME}" \
      --argjson base "${CONFIG_BASE}" \
      '$base + {
        "provider": {
          "google-vertex-anthropic": {
            "models": {
              ($model): {}
            }
          }
        }
      }')
  else
    OPENCODE_CONFIG_CONTENT="${CONFIG_BASE}"
  fi

  # v2 reads user-level config and plugins from XDG directories
  # even when OPENCODE_CONFIG_CONTENT is set. Point every XDG home
  # at a throwaway sibling of the scratch dir so a runner user's
  # own opencode configuration cannot influence the review.
  # (v1 does not do this — its behavior stays byte-identical.)
  XDG_BASE="${SCRATCH_DIR}-xdg"
  rm -rf "${XDG_BASE}"
  mkdir -p "${XDG_BASE}/config" "${XDG_BASE}/data" \
    "${XDG_BASE}/cache" "${XDG_BASE}/state"
  export XDG_CONFIG_HOME="${XDG_BASE}/config"
  export XDG_DATA_HOME="${XDG_BASE}/data"
  export XDG_CACHE_HOME="${XDG_BASE}/cache"
  export XDG_STATE_HOME="${XDG_BASE}/state"
else
  # ── v1: defense-in-depth sandbox (runtime permissions + plugin
  # isolation). Permission denials are enforced by OpenCode's
  # permission system at runtime, not by prompt instructions.
  #
  # Denied tools:
  #   edit               — no file modifications (covers edit, write,
  #                        and patch tools per OpenCode docs)
  #   bash               — no shell command execution
  #   webfetch           — no URL fetching
  #   websearch          — no web search
  #   skill              — no skill loading
  #   external_directory — no access outside project (defaults to ask)
  #   doom_loop          — no stuck-loop recovery (defaults to ask)
  #
  # NOT denied (intentionally):
  #   read, glob, grep — allowed by OpenCode defaults
  #   task — required for multi-agent Divisor subagent invocation;
  #          denying it removes subagents from the Task tool
  #          description, silently degrading to single-agent mode
  #
  # All permissions that default to "ask" (external_directory,
  # doom_loop) are explicitly denied so no TTY prompt is needed.
  # This avoids --dangerously-skip-permissions / --auto which
  # would blanket-approve everything not denied.
  # shellcheck disable=SC2016  # JSON string, no shell expansion intended
  PERMISSION_CONFIG='{
    "$schema": "https://opencode.ai/config.json",
    "permission": {
      "edit": "deny",
      "bash": "deny",
      "webfetch": "deny",
      "websearch": "deny",
      "skill": "deny",
      "external_directory": "deny",
      "doom_loop": "deny"
    }
  }'

  if [[ "${PROVIDER}" == "google-vertex-anthropic" ]]; then
    # Merge Vertex provider config with permission config.
    # jq '+' uses right-side-wins for duplicate keys. Currently safe:
    # left ($perms) contributes "$schema" and "permission", right
    # contributes "provider" — no overlap. Do NOT add "permission" or
    # "$schema" to the right-side block; it would silently overwrite
    # the deny config.
    OPENCODE_CONFIG_CONTENT=$(jq -n \
      --arg model "${MODEL_NAME}" \
      --argjson perms "${PERMISSION_CONFIG}" \
      '$perms + {
        "provider": {
          "google-vertex-anthropic": {
            "models": {
              ($model): {}
            }
          }
        }
      }')
  else
    OPENCODE_CONFIG_CONTENT="${PERMISSION_CONFIG}"
  fi
fi

# Unset GH_TOKEN before invoking OpenCode to limit blast radius
# if prompt injection triggers tool execution. GH_TOKEN is not
# needed by the review invocation (no gh CLI calls).
# NOTE: GOOGLE_APPLICATION_CREDENTIALS must NOT be unset — it
# points to the WIF credential file that the Vertex AI SDK
# reads for authentication. Unsetting it breaks auth.
unset GH_TOKEN 2>/dev/null || true

if [[ "${OC_MAJOR}" == "2" ]]; then
  # ── v2 invocation: run from the sanitized layout ───────────────
  # --standalone replaces v1's background-service isolation with a
  # private stdio server for this run only. --print-logs surfaces
  # server logs on stderr (review_err.txt) for post-mortem.
  # --auto is never used: it would blanket-approve permissions not
  # explicitly denied. The wildcard deny in the fused artifact
  # removes the task tool, so v2 reviews run single-agent (an
  # accepted cost of deny-by-default; FR-022 / issue #1707).
  WORKSPACE_PWD="$(pwd)"
  cd "${SCRATCH_DIR}"
  OPENCODE_EXIT=0
  timeout 300 opencode run \
    --standalone \
    --print-logs \
    --model "${MODEL}" \
    --format json \
    --file review_prompt.txt \
    -- "Review this PR according to the attached prompt." \
    > review_raw.txt 2>review_err.txt || OPENCODE_EXIT=$?
  cd "${WORKSPACE_PWD}"
  # The parse step runs from the workspace; bring the raw output
  # back. (cp || true: a hard timeout may leave the files missing.)
  cp "${SCRATCH_DIR}/review_raw.txt" "${SCRATCH_DIR}/review_err.txt" . \
    2>/dev/null || true
else
  # v1: --pure: skip external MCP plugins (closes plugin bypass vector)
  OPENCODE_EXIT=0
  timeout 300 opencode run \
    --model "${MODEL}" \
    --format json \
    --pure \
    --file review_prompt.txt \
    -- "Review this PR according to the attached prompt." \
    > review_raw.txt 2>review_err.txt || OPENCODE_EXIT=$?
fi

# Exit code 124 is coreutils timeout's sentinel: it means the
# child process was killed after the time limit expired.
if [[ "${OPENCODE_EXIT}" -eq 124 ]]; then
  echo "::warning::OpenCode timed out after 300s"
  cat review_err.txt >&2
elif [[ "${OPENCODE_EXIT}" -ne 0 ]]; then
  echo "::warning::OpenCode invocation failed (exit ${OPENCODE_EXIT})"
  cat review_err.txt >&2
fi

if [[ ! -s review_raw.txt ]]; then
  echo "::warning::OpenCode produced no output"
  echo '{"summary": "No output.", "inline_comments": []}' \
    > review_raw.txt
fi
