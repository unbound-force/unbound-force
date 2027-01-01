#!/usr/bin/env bash
# Tests for key-from-opencode-config.sh, with fake keys only. Run by
# .eval/check-scenarios.sh (make eval-scenarios); needs bun and jq.
set -uo pipefail

script="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/key-from-opencode-config.sh"
failed=0

# expect NAME CONFIG WANT_RC WANT_STDOUT [WANT_STDERR_SUBSTRING]
expect() {
  local out err rc
  err="$(mktemp)"
  out="$(OPENCODE_CONFIG_CONTENT="$2" bash "$script" 2> "$err")"
  rc=$?
  if [ "$rc" != "$3" ] || [ "$out" != "$4" ] \
      || { [ -n "${5:-}" ] && ! grep -qF "$5" "$err"; }; then
    echo "FAIL key-from-opencode-config: $1 (rc=$rc stdout=[$out] stderr=[$(cat "$err")])" >&2
    failed=1
  fi
  # Errors must never echo the config back.
  if grep -q "fake-secret" "$err"; then
    echo "FAIL key-from-opencode-config: $1 printed config text to stderr" >&2
    failed=1
  fi
  rm -f "$err"
}

jsonc='{
  // the org secret is written like this
  "provider": {
    "enmaas": {
      "options": {
        "baseURL": "https://api.enmaas.devshift.net/v1",
        "apiKey": "fake-key-jsonc", /* trailing comma next */
      },
    },
  },
}'
json='{"provider":{"enmaas":{"options":{"baseURL":"https://api.enmaas.devshift.net/v1","apiKey":"fake-key-json"}}}}'

expect "JSONC config" "$jsonc" 0 "fake-key-jsonc"
expect "JSON config" "$json" 0 "fake-key-json"
expect "unparseable config" '{"provider": fake-secret-xyz' 1 "" "not an opencode JSON or JSONC config"
expect "no EnMaaS provider" '{"provider":{}}' 1 "" "no provider whose baseURL is the EnMaaS endpoint"
expect "no apiKey" '{"provider":{"e":{"options":{"baseURL":"https://api.enmaas.devshift.net"}}}}' 1 "" "has no options.apiKey"
expect "env reference key" '{"provider":{"e":{"options":{"baseURL":"https://api.enmaas.devshift.net","apiKey":"{env:X}"}}}}' 1 "" "is a reference, not a literal key"
expect "provider not an object" '{"provider":"fake-secret-xyz"}' 1 "" "not shaped like an opencode config"

# expect_without TOOL [broken]: with TOOL off PATH, or with a TOOL on
# PATH that can't run, the helper names TOOL instead of blaming the config.
expect_without() {
  local dir err out rc t want="$1 is not on PATH"
  dir="$(mktemp -d)"
  for t in bun jq; do
    [ "$t" = "$1" ] || ln -s "$(command -v "$t")" "$dir/$t"
  done
  if [ "${2:-}" = broken ]; then
    printf '#!/bin/sh\nexit 1\n' > "$dir/$1"
    chmod +x "$dir/$1"
    want="$1 is on PATH but doesn't run"
  fi
  err="$(mktemp)"
  out="$(PATH="$dir" OPENCODE_CONFIG_CONTENT="$json" "$BASH" "$script" 2> "$err")"
  rc=$?
  if [ "$rc" != 1 ] || [ -n "$out" ] || ! grep -qF "$want" "$err" \
      || grep -q "fake-key" "$err"; then
    echo "FAIL key-from-opencode-config: ${2:-missing} $1 (rc=$rc stdout=[$out] stderr=[$(cat "$err")])" >&2
    failed=1
  fi
  rm -rf "$dir" "$err"
}

expect_without bun
expect_without jq
expect_without bun broken
expect_without jq broken

[ "$failed" -eq 0 ] && echo "ok key-from-opencode-config"
exit "$failed"
