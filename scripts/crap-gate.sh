#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Local twin of the CRAP Gate job in .github/workflows/ci_local.yml,
# which calls Gaze's reusable gate (reusable_gaze_gate.yml). Run through
# `make crap-gate` after `make coverage`.
#
# It scores the base commit and the working tree with the same test
# command, then fails when the change adds a function over the
# thresholds in .gaze.yaml or makes a function worse on a metric now
# over them (gaze crap --baseline-regressions=over-threshold). Last, it
# checks the whole-repo contract coverage minimum. No AI.
#
# Usage: scripts/crap-gate.sh <base-ref> <coverprofile> <report> <min-contract-coverage>
#
#   base-ref                the change is compared with the merge base of
#                           this ref and HEAD (CI: the PR's base commit)
#   coverprofile            the working tree's coverage (make coverage)
#   report                  where the comparison report is written
#   min-contract-coverage   the whole-repo contract coverage minimum
#
# Environment: GAZE (default: gaze), gaze v2.11.0 or later.
#
# Exit codes: 0 pass, 1 gate failure, 2 cannot measure or usage error.

set -euo pipefail

fail() {
	echo "crap-gate: $2" >&2
	exit "$1"
}

[ $# -eq 4 ] || fail 2 "usage: $0 <base-ref> <coverprofile> <report> <min-contract-coverage>"
base_ref=$1
profile=$2
report=$3
min_contract_coverage=$4
gaze=${GAZE:-gaze}

# The gate never passes without measuring.
[ -s "$profile" ] || fail 2 "$profile is missing or empty; run 'make coverage' first"
grep -qv '^mode:' "$profile" || fail 2 "$profile holds no coverage blocks; did the tests run?"

base=$(git merge-base "$base_ref" HEAD) || fail 2 "no merge base between '$base_ref' and HEAD"
tmp=$(mktemp -d)
cleanup() {
	git worktree remove --force "$tmp/base" >/dev/null 2>&1 || true
	rm -rf "$tmp"
}
trap cleanup EXIT
git worktree add --detach --quiet "$tmp/base" "$base"

echo "crap-gate: measuring base $base (tests log: $tmp/base-test.log)"
# Same test command as `make coverage` and both CI coverage jobs.
(cd "$tmp/base" && go test -race -count=1 -coverprofile=coverage.out ./...) >"$tmp/base-test.log" 2>&1 ||
	{
		tail -20 "$tmp/base-test.log" >&2
		fail 2 "the tests failed at base $base"
	}
# As in CI (the Base Coverage job): blank the committed .gaze/baseline.json
# so the base is scored on its own, not compared with that old file.
if [ -e "$tmp/base/.gaze/baseline.json" ]; then
	: >"$tmp/base/.gaze/baseline.json"
fi
(cd "$tmp/base" && "$gaze" crap ./... --format=json --coverprofile=coverage.out) >"$tmp/base.json" ||
	fail 2 "gaze could not analyze the base commit $base"

mkdir -p "$(dirname "$report")"
status=0
"$gaze" crap ./... --format=json --coverprofile="$profile" \
	--baseline="$tmp/base.json" --baseline-root="$tmp/base" \
	--baseline-regressions=over-threshold >"$report" || status=$?
passed=$(jq -r '.comparison.passed' "$report" 2>/dev/null) ||
	fail 2 "gaze wrote no readable report (exit $status)"
case "$passed" in
true)
	[ "$status" -eq 0 ] || fail 2 "gaze exited $status after a passing comparison"
	;;
false) ;;
*) fail 2 "gaze did not compare the change against the base (exit $status)" ;;
esac

jq -r '.comparison | "crap-gate: \(.new_violations) new over threshold, \(.regression_violations // .regressions) made worse over threshold (thresholds: CRAP > \(.new_function_threshold), GazeCRAP > \(.new_function_gaze_crap_threshold))"' "$report"
if [ "$passed" != true ]; then
	jq -r '
		([.new_functions[]? | select(.status == "new_violation") | . + {why: "new function over threshold"}]
		 + [.scores[]? | select(.violation == true) | . + {why: "made worse, now over threshold"}])[]
		| "  \(.function) \(.file):\(.line) CRAP \(.baseline_crap // "-") -> \(.crap) GazeCRAP \(.baseline_gaze_crap // "-") -> \(.gaze_crap // "-"): \(.why)"
	' "$report" >&2
	fail 1 "FAIL (report: $report)"
fi

"$gaze" report ./... --format=json --coverprofile="$profile" \
	--min-contract-coverage="$min_contract_coverage" >/dev/null ||
	fail 1 "contract coverage is under $min_contract_coverage"
echo "crap-gate: PASS"
