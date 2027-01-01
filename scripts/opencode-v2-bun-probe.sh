#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# OpenCode v2 Bun probe — the FR-013 re-check for the uf-finale v2 port
# (openspec change phase-1-port-uf-finale-to-run-on-opencod task 1.3;
# spec 039 FR-013 / change UF-FR-003 / design D3).
#
# Answers one question: does the pinned opencode v2 plugin runtime
# expose Bun, and does Bun.spawn(["echo","ok"]) work inside plugin
# setup()? The spike (#798, docs/opencode-v2-spike.md R7) verified this
# on 2.7.0; this probe re-checks it on the pinned version before
# uf-finale keeps its two direct Bun.spawn call sites (D3: success
# keeps them, failure routes both through a shared fallback helper).
#
# The procedure is deterministic and lives entirely in this script
# (DE-001/DE-005): the agent runs the script and never improvises the
# probe steps, and the scratch plugin stays inside the script's
# isolated prefix.
#
# Steps:
#   1. Resolve the pin from .github/workflows/ci_local.yml
#      (OPENCODE_V2_VERSION; an env var of the same name overrides it,
#      for re-checking FR-013 against a candidate bump per the bump
#      note in that workflow).
#   2. Install @opencode/cli@<pin> under an isolated prefix with
#      dedicated XDG dirs — the same FR-015 isolation posture as the
#      plugin-tests-v2 CI job: never on PATH as opencode, never in a
#      user's default XDG dirs, every invocation through the isolated
#      binary path. The install is pinned by content hash (Scorecard
#      Pinned-Dependencies): the exact version written into a manifest
#      resolves into a lockfile that records the tarball's sha512
#      integrity, and npm ci installs strictly from that lockfile.
#   3. Write a scratch project inside the prefix: an opencode.json
#      registering one temporary plugin whose setup() records
#      typeof Bun, Bun.version and the result of
#      Bun.spawn(["echo","ok"]) into $BUN_PROBE_RESULT_FILE.
#   4. Run the pinned binary's `plugin list` in the scratch root
#      (boots the background service, which loads the plugin and runs
#      setup), polling until the evidence file appears — the same
#      settle posture as .opencode/lib/plugin-load-check.ts.
#   5. Print the binary version, the captured stdout, the exit code
#      and the plugin evidence, then derive the verdict from the
#      evidence.
#   6. Stop the background service this run started (service.json pid,
#      then a prefix-bounded pkill backstop, mirroring the CI job's
#      always() kill step) and remove the prefix.
#
# Usage: scripts/opencode-v2-bun-probe.sh
#
# Environment:
#   OPENCODE_V2_VERSION  optional pin override (default: resolved from
#                        .github/workflows/ci_local.yml)
#   npm, node, timeout   required on PATH
#
# Exit codes: 0 Bun present and Bun.spawn(["echo","ok"]) returned "ok"
#                with exit 0;
#             1 conclusive negative — Bun absent or the spawn failed;
#             2 cannot measure — install, binary or plugin-load failure.
#
# stdout carries the report to paste into the PR body as the FR-013 Bun
# re-check; progress and diagnostics go to stderr.

set -euo pipefail

# Settle posture, mirroring .opencode/lib/plugin-load-check.ts: the v2
# server boots in seconds locally, every poll is a fresh bounded CLI
# call against the shared background service, and the deadline caps the
# whole settle loop.
POLL_TIMEOUT_SECONDS=30
SETTLE_TIMEOUT_SECONDS=120
POLL_INTERVAL_SECONDS=3

fail() {
	echo "bun-probe: $2" >&2
	exit "$1"
}

for tool in npm node timeout; do
	command -v "$tool" >/dev/null 2>&1 || fail 2 "required tool not on PATH: $tool"
done

repo_root=$(cd "$(dirname "$0")/.." && pwd)
workflow=$repo_root/.github/workflows/ci_local.yml

# 1. Resolve the pin. The workflow is the single source of truth; the
#    override exists for the documented bump flow (a bump must first
#    re-check FR-013's list before the pin moves).
pin=$(sed -n "s/^  OPENCODE_V2_VERSION: '\([^']*\)'/\1/p" "$workflow")
pin=${pin%%$'\n'*}
version=${OPENCODE_V2_VERSION:-$pin}
[ -n "$version" ] || fail 2 "could not resolve OPENCODE_V2_VERSION from $workflow"

# 2. Isolated prefix with dedicated XDG dirs (FR-015 posture; the same
#    shape as the plugin-tests-v2 job: <prefix>/xdg/{config,data,cache,state}).
prefix=$(mktemp -d "${TMPDIR:-/tmp}/opencode-v2-bun-probe.XXXXXXXX")
export XDG_CONFIG_HOME=$prefix/xdg/config
export XDG_DATA_HOME=$prefix/xdg/data
export XDG_CACHE_HOME=$prefix/xdg/cache
export XDG_STATE_HOME=$prefix/xdg/state
mkdir -p "$XDG_CONFIG_HOME" "$XDG_DATA_HOME" "$XDG_CACHE_HOME" "$XDG_STATE_HOME"

# serve --service persists across CLI invocations and must never
# outlive this script: stop what this run's XDG state owns, then the
# CI backstop bounded to this run's prefix.
cleanup() {
	local service_json=$XDG_STATE_HOME/opencode/service.json
	if [ -f "$service_json" ]; then
		local pid
		pid=$(node -e 'const fs=require("fs");try{const s=JSON.parse(fs.readFileSync(process.argv[1],"utf8"));if(typeof s.pid==="number")process.stdout.write(String(s.pid))}catch{}' "$service_json" 2>/dev/null || true)
		if [ -n "$pid" ]; then
			kill "$pid" 2>/dev/null || true
		fi
	fi
	pkill -f "$prefix" 2>/dev/null || true
	rm -rf "$prefix"
}
trap cleanup EXIT

echo "bun-probe: installing @opencode/cli@$version into isolated prefix $prefix" >&2
# Pin by content hash, not name and version alone (the Scorecard
# Pinned-Dependencies remediation for npm commands): the exact version
# written into the manifest resolves into a lockfile that records the
# registry's sha512 integrity for the tarball, and npm ci installs
# strictly from that lockfile, verifying the download against the
# recorded hash.
printf '{"private":true,"dependencies":{"@opencode/cli":"%s"}}\n' "$version" >"$prefix/package.json"
npm --prefix "$prefix" install --package-lock-only >/dev/null ||
	fail 2 "npm could not resolve @opencode/cli@$version into a lockfile"
npm --prefix "$prefix" ci >/dev/null ||
	fail 2 "npm ci of the hash-pinned @opencode/cli@$version lockfile failed"

# npm's allowScripts can block the CLI postinstall while the platform
# binary still links into the prefix: prove the binary runs instead of
# trusting the install (same check as the CI job).
bin=$prefix/node_modules/.bin/opencode
[ -x "$bin" ] || fail 2 "$bin is missing after the install"
version_line=$("$bin" --version) || fail 2 "the isolated binary does not run; $bin --version failed"

# 3. Scratch project, entirely inside the isolated prefix: config plus
#    one probe plugin. The scratch root has no node_modules, so the
#    plugin stays import-free apart from the node:fs builtin, and the
#    spike's R7 showed the bare { id, setup } default export loads on
#    v2 while a server()-only export does not.
root=$prefix/probe-root
result_file=$root/bun-probe-result.json
plugin_dir=$root/.opencode/plugins/bun-probe
mkdir -p "$plugin_dir"

cat >"$root/opencode.json" <<'JSON'
{
  "$schema": "https://opencode.ai/config.json",
  "plugin": ["./.opencode/plugins/bun-probe/index.ts"]
}
JSON

cat >"$plugin_dir/index.ts" <<'TS'
// Scratch probe plugin, generated by scripts/opencode-v2-bun-probe.sh.
// It answers one question from inside the pinned opencode v2 plugin
// runtime: is Bun present, and does Bun.spawn(["echo","ok"]) work?
// Recording must not depend on the runtime under test, so the only
// import is the node:fs builtin.
import { writeFileSync } from "node:fs"

interface Evidence {
	plugin: string
	typeofBun: string
	bunVersion: string | null
	spawnStdout: string | null
	spawnExitCode: number | null
	error: string | null
}

export default {
	id: "bun-probe",
	setup: async (): Promise<void> => {
		const evidence: Evidence = {
			plugin: "bun-probe",
			typeofBun: typeof Bun,
			bunVersion: null,
			spawnStdout: null,
			spawnExitCode: null,
			error: null,
		}
		const record = (line: string): void => {
			console.log(`bun-probe: ${line}`)
		}
		try {
			record(`typeof Bun = ${evidence.typeofBun}`)
			if (typeof Bun !== "undefined") {
				evidence.bunVersion = Bun.version
				record(`Bun.version = ${Bun.version}`)
				const proc = Bun.spawn(["echo", "ok"])
				const stdout = await new Response(proc.stdout).text()
				const exitCode = await proc.exited
				evidence.spawnStdout = stdout
				evidence.spawnExitCode = exitCode
				record(`Bun.spawn(["echo","ok"]) stdout = ${stdout.trim()}`)
				record(`Bun.spawn(["echo","ok"]) exitCode = ${exitCode}`)
			}
		} catch (e) {
			evidence.error = e instanceof Error ? `${e.name}: ${e.message}` : String(e)
			record(`error = ${evidence.error}`)
		}
		const resultFile = process.env.BUN_PROBE_RESULT_FILE
		if (resultFile !== undefined) {
			writeFileSync(resultFile, JSON.stringify(evidence, null, 2) + "\n")
		}
	},
}
TS

# 4. Run the pinned binary: `plugin list` boots the background service,
#    which loads the scratch plugin and runs setup(). Poll until the
#    evidence file appears; every poll is a fresh CLI call against the
#    shared service, bounded per call and by the settle deadline.
export BUN_PROBE_RESULT_FILE=$result_file
poll_stderr=$prefix/poll-stderr.txt
deadline=$((SECONDS + SETTLE_TIMEOUT_SECONDS))
stdout=""
status=-1
while :; do
	status=0
	stdout=$(cd "$root" && timeout "$POLL_TIMEOUT_SECONDS" "$bin" plugin list 2>"$poll_stderr") ||
		status=$?
	if [ -s "$result_file" ]; then
		break
	fi
	if ((SECONDS >= deadline)); then
		echo "bun-probe: the probe plugin produced no evidence within ${SETTLE_TIMEOUT_SECONDS}s" >&2
		echo "--- last plugin list stdout (exit $status) ---" >&2
		printf '%s\n' "$stdout" >&2
		echo "--- last plugin list stderr ---" >&2
		cat "$poll_stderr" >&2 2>/dev/null || true
		if grep -q "already in use" "$poll_stderr" 2>/dev/null; then
			echo "bun-probe: the managed service port is held by a stale v2 service from an" >&2
			echo "bun-probe: earlier session; after confirming the PID above is not part of" >&2
			echo "bun-probe: your own session (walk the PPID chain), kill only that PID and" >&2
			echo "bun-probe: re-run; leave unrelated v2 services on other ports alone." >&2
		fi
		log_dir=$XDG_DATA_HOME/opencode/log
		if [ -d "$log_dir" ]; then
			echo "--- bun-probe lines in the service log ---" >&2
			grep -h "bun-probe" "$log_dir"/* 2>/dev/null | tail -20 >&2 || true
		fi
		fail 2 "the probe plugin never ran under @opencode/cli@$version"
	fi
	sleep "$POLL_INTERVAL_SECONDS"
done

# 5. Report: version, stdout, exit code, then the evidence-derived
#    verdict. stdout here is the paste for the PR body.
echo "=== opencode-v2 bun probe (FR-013 re-check) ==="
echo "pin: @opencode/cli@$version"
if [ -n "$pin" ] && [ "$version" != "$pin" ]; then
	echo "note: OPENCODE_V2_VERSION env override in effect (workflow pin: $pin)"
fi
echo "isolated prefix: $prefix (scratch root: $root)"
echo
echo "version:"
printf '%s\n' "$version_line"
echo
echo "stdout:"
printf '%s\n' "$stdout"
echo "exit code: $status"
echo
echo "plugin evidence (bun-probe setup() inside the pinned runtime):"
verdict_status=0
# Single-quoted on purpose: the template literals inside the node
# script must reach node verbatim, never expand in bash.
# shellcheck disable=SC2016
node -e '
	const fs = require("fs")
	let r
	try {
		r = JSON.parse(fs.readFileSync(process.argv[1], "utf8"))
	} catch (e) {
		console.log(`  evidence file unparseable: ${e instanceof Error ? e.message : String(e)}`)
		process.exit(2)
	}
	console.log(`  typeof Bun: ${r.typeofBun}`)
	if (r.bunVersion !== null && r.bunVersion !== undefined) {
		console.log(`  Bun.version: ${r.bunVersion}`)
	}
	console.log(`  Bun.spawn(["echo","ok"]) stdout: ${JSON.stringify(r.spawnStdout)}`)
	console.log(`  Bun.spawn(["echo","ok"]) exitCode: ${r.spawnExitCode}`)
	if (r.error) {
		console.log(`  error: ${r.error}`)
	}
	const pass =
		r.typeofBun === "object" &&
		r.spawnExitCode === 0 &&
		typeof r.spawnStdout === "string" &&
		r.spawnStdout.trim() === "ok" &&
		!r.error
	process.exit(pass ? 0 : 1)
' "$result_file" || verdict_status=$?

case $verdict_status in
	0)
		echo
		echo "verdict: PASS — the pinned @opencode/cli@$version plugin runtime provides Bun and Bun.spawn([\"echo\",\"ok\"]) works"
		;;
	1)
		echo
		echo "verdict: FAIL — Bun is absent or Bun.spawn([\"echo\",\"ok\"]) failed under @opencode/cli@$version"
		fail 1 "conclusive negative on @opencode/cli@$version; D3 routes the Bun.spawn call sites through the shared fallback helper"
		;;
	*)
		fail 2 "the evidence file was not parseable"
		;;
esac
