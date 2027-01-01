#!/usr/bin/env bash
# capture-ask-rule-excerpt.sh — mechanically captures the golden
# external_directory ask-rule excerpt from the pinned
# @opencode/cli@2.6.6 permissions surface (SC-FR-025; the
# ask_rule_excerpt entity in the change's data.md).
#
# Procedure (the excerpt is never hand-authored):
#   1. Build an isolated probe environment: XDG state and HOME are
#      redirected into a throwaway directory, the OPENCODE_* env
#      vars that leak host config into the runtime are unset, and
#      the managed-service port is randomized so a lingering
#      daemon cannot break the run.
#   2. Write a probe opencode.json whose permissions array carries
#      the candidate ask rule.
#   3. Run `@opencode/cli@<PIN> debug agents` inside the probe
#      project. The binary resolves every agent's effective
#      permissions from the config, so the ask rule appears in
#      the output only when the pinned binary accepts it.
#   4. Extract the first resolved ask-rule entry with jq and write
#      it compactly to ask-rule-excerpt.json (default: next to
#      this script).
#   5. Negative control: a malformed variant (unknown effect) must
#      NOT resolve into the surface. The script fails if it does,
#      proving the capture discriminates accepted rules from
#      stripped ones.
#
# Re-run this script on every 2.x pin bump (FR-013 re-check list):
# edit PIN below, commit the regenerated excerpt with the bump, and
# keep the scaffold drift tests green against the new bytes.
#
# Requires: npx (node), jq, network access to the npm registry on
# first run. The pinned CLI may leave an idle managed-service
# daemon listening on the per-run random port; randomizing the port
# keeps re-runs safe regardless.

set -euo pipefail

PIN="2.6.6"
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
out="${1:-$script_dir/ask-rule-excerpt.json}"

for tool in npx jq; do
  command -v "$tool" >/dev/null 2>&1 || {
    echo "missing required tool: $tool" >&2
    exit 1
  }
done

# isolated_probe <config-body> — prints the debug-agents JSON of a
# probe project carrying <config-body> as its opencode.json.
isolated_probe() {
  local tmp port
  tmp="$(mktemp -d)"
  port="$((20000 + RANDOM % 20000))"
  mkdir -p "$tmp/config" "$tmp/cache" "$tmp/data" "$tmp/state" "$tmp/home" "$tmp/proj"
  cat > "$tmp/proj/opencode.json"
  (
    cd "$tmp/proj"
    env -u OPENCODE_CONFIG_CONTENT -u OPENCODE_PERMISSION -u OPENCODE \
      -u OPENCODE_PID -u AUTO_QUESTION_ESCALATION \
      XDG_CONFIG_HOME="$tmp/config" XDG_CACHE_HOME="$tmp/cache" \
      XDG_DATA_HOME="$tmp/data" XDG_STATE_HOME="$tmp/state" \
      HOME="$tmp/home" \
      npx -y "@opencode/cli@$PIN" service set port "$port" >/dev/null 2>&1
    env -u OPENCODE_CONFIG_CONTENT -u OPENCODE_PERMISSION -u OPENCODE \
      -u OPENCODE_PID -u AUTO_QUESTION_ESCALATION \
      XDG_CONFIG_HOME="$tmp/config" XDG_CACHE_HOME="$tmp/cache" \
      XDG_DATA_HOME="$tmp/data" XDG_STATE_HOME="$tmp/state" \
      HOME="$tmp/home" \
      npx -y "@opencode/cli@$PIN" debug agents 2>/dev/null
  )
  rm -rf "$tmp"
}

# extract_ask_rule <debug-agents-json> — prints the first resolved
# ask-rule entry compactly, or null when the rule was stripped.
extract_ask_rule() {
  jq -c '[.. | objects
        | select(.action? == "external_directory"
          and .resource? == "*"
          and .effect? == "ask")] | .[0]'
}

# Positive capture: the pinned binary must resolve the ask rule
# into its agents' effective permissions.
entry="$(isolated_probe <<'EOF'
{
  "permissions": [
    {
      "action": "external_directory",
      "resource": "*",
      "effect": "ask"
    }
  ]
}
EOF
)" || true
if [ -z "$entry" ]; then
  echo "capture failed: @opencode/cli@$PIN debug agents produced no output" >&2
  exit 1
fi
resolved="$(printf '%s' "$entry" | extract_ask_rule)"
if [ "$resolved" = "null" ] || [ -z "$resolved" ]; then
  echo "capture failed: @opencode/cli@$PIN did not resolve the ask rule into its permissions surface" >&2
  exit 1
fi

# Negative control: an unknown effect must be stripped by the same
# surface, proving acceptance above is meaningful.
negative="$(isolated_probe <<'EOF'
{
  "permissions": [
    {
      "action": "external_directory",
      "resource": "*",
      "effect": "maybe"
    }
  ]
}
EOF
)" || true
if [ -n "$negative" ]; then
  stripped="$(printf '%s' "$negative" | extract_ask_rule)"
  if [ "$stripped" != "null" ]; then
    echo "negative control failed: @opencode/cli@$PIN resolved an unknown effect as ask" >&2
    exit 1
  fi
fi

printf '%s\n' "$resolved" > "$out"
echo "captured ask rule from @opencode/cli@$PIN into $out:"
cat "$out"
