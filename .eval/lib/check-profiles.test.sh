#!/usr/bin/env bash
set -uo pipefail

script="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check-profiles.py"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
agents="$tmp/agents"
mkdir -p "$agents" "$tmp/valid"
printf -- '---\nname: divisor-a\n---\nreview\n' > "$agents/divisor-a.md"

valid='{"config_override":{"agent":{"divisor-a":{"prompt":"no spec-requirement check"}}},"record_agents":"^divisor-"}'
printf '%s\n' "$valid" > "$tmp/valid/weakened-no-spec-check.json"
if ! out="$(python3 -I "$script" "$tmp/valid" "$agents" 2>&1)"; then
  echo "FAIL check-profiles: valid profiles rejected: $out" >&2
  exit 1
fi
case "$out" in
  *"ok   profile weakened-no-spec-check"*) ;;
  *) echo "FAIL check-profiles: valid profile not reported ok: $out" >&2; exit 1 ;;
esac

failed=0
check_bad() {
  local name="$1" json="$2" want="$3" dir rc out
  dir="$tmp/bad"
  rm -rf "$dir"
  mkdir -p "$dir"
  printf '%s\n' "$valid" > "$dir/weakened-no-spec-check.json"
  printf '%s\n' "$json" > "$dir/broken.json"
  out="$(python3 -I "$script" "$dir" "$agents" 2>&1)"
  rc=$?
  if [ "$rc" != 1 ]; then
    echo "FAIL check-profiles: $name exited $rc, want 1: $out" >&2
    failed=1
  elif printf '%s' "$out" | grep -q 'Traceback'; then
    echo "FAIL check-profiles: $name printed a traceback: $out" >&2
    failed=1
  elif ! printf '%s' "$out" | grep -qF "$want"; then
    echo "FAIL check-profiles: $name did not name the problem ($want): $out" >&2
    failed=1
  fi
}

check_bad 'profile-is-list' '[1, 2]' 'broken.json'
check_bad 'config-override-is-string' '{"config_override":"oops"}' 'config_override'
check_bad 'agent-is-list' '{"config_override":{"agent":["divisor-a"]}}' 'config_override.agent'
check_bad 'agent-entry-is-string' '{"config_override":{"agent":{"divisor-a":"oops"}}}' 'divisor-a'
check_bad 'record-agents-is-number' '{"record_agents":123}' 'record_agents'

# A non-string prompt is only meaningful on the weakened profile, which
# requires a weakening notice in a string prompt.
dir="$tmp/bad"; rm -rf "$dir"; mkdir -p "$dir"
printf '%s\n' '{"config_override":{"agent":{"divisor-a":{"prompt":123}}}}' > "$dir/weakened-no-spec-check.json"
out="$(python3 -I "$script" "$dir" "$agents" 2>&1)"; rc=$?
if [ "$rc" != 1 ] || printf '%s' "$out" | grep -q 'Traceback' || ! printf '%s' "$out" | grep -qF 'prompt'; then
  echo "FAIL check-profiles: prompt-is-number (weakened) rc=$rc: $out" >&2
  failed=1
fi

[ "$failed" -eq 0 ] && echo "check-profiles tests passed"
exit "$failed"
