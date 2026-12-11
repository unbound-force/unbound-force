#!/usr/bin/env bash
# Offline test of plan-council.sh: valid inputs plan the expected matrix
# and each invalid input is refused with exit 2 and a message naming it.
# No model calls; ci_eval_council.yml's dry-run job runs it on PRs.
#
# Usage: .eval/lib/plan-council-test.sh (needs origin/main fetched)
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
plan="$here/plan-council.sh"
head="$(git rev-parse HEAD)"
failures=0

# plan VAR=value... : run the planner with only the given inputs set.
plan() {
  env -u GITHUB_OUTPUT -u REF -u SET -u PROFILES -u REPS "$@" bash "$plan" 2>&1
}

expect_ok() {
  local name="$1" want_jobs="$2" out jobs
  shift 2
  if ! out="$(plan "$@")"; then
    echo "FAIL $name: refused: $out"
    failures=$((failures + 1))
    return
  fi
  jobs="$(printf '%s\n' "$out" | sed -n 's/^matrix=//p' | jq '.include | length')"
  if [ "$jobs" != "$want_jobs" ]; then
    echo "FAIL $name: planned $jobs jobs, want $want_jobs"
    failures=$((failures + 1))
    return
  fi
  echo "ok   $name ($jobs jobs)"
}

expect_refused() {
  local name="$1" want="$2" out code
  shift 2
  out="$(plan "$@")"
  code=$?
  if [ "$code" -ne 2 ] || ! printf '%s' "$out" | grep -qF -- "$want"; then
    echo "FAIL $name: exit $code, want 2 with '$want': $out"
    failures=$((failures + 1))
    return
  fi
  echo "ok   $name (refused)"
}

full="$(git ls-tree -d --name-only "$head" .eval/council/ | wc -l | tr -d ' ')"
profiles="$(git ls-tree --name-only "$head" .eval/profiles/ | grep -c '\.json$')"

expect_ok "defaults plan the quick set" 6 REF="$head"
# A fork's stale origin/main can predate the profiles; resolution is
# still exercised there through the refusal naming origin/main's commit.
if git cat-file -e "origin/main:.eval/profiles/baseline.json" 2> /dev/null; then
  expect_ok "branch on origin" 6 REF=main
else
  expect_refused "branch on origin (predates profiles)" "at $(git rev-parse origin/main)" REF=main
fi
expect_ok "full set, every profile, 3 reps" $((full * (profiles + 1) * 3)) \
  REF="$head" SET=full REPS=3 \
  PROFILES="$(git ls-tree --name-only "$head" .eval/profiles/ | sed -n 's|.*/\(.*\)\.json$|\1|p' | paste -sd, -),weakened-no-spec-check"
expect_ok "spaces around profile names" 4 REF="$head" PROFILES="baseline, weakened-no-spec-check" REPS=1

expect_refused "unknown set" "set 'nightly'" REF="$head" SET=nightly
expect_refused "reps 0" "reps '0'" REF="$head" REPS=0
expect_refused "reps 11" "reps '11'" REF="$head" REPS=11
expect_refused "reps not a number" "reps '3;id'" REF="$head" REPS='3;id'
expect_refused "missing profile" "profile 'nope'" REF="$head" PROFILES=baseline,nope
expect_refused "profile with a path" "profile '../x'" REF="$head" PROFILES=../x
expect_refused "profile twice" "listed twice" REF="$head" PROFILES=baseline,baseline
expect_refused "empty profiles" "profile ''" REF="$head" PROFILES=,
expect_refused "ref with a shell metacharacter" "ref 'main;id'" REF='main;id'
expect_refused "ref starting with a dash" "must not start with '-'" REF=--all
expect_refused "unknown ref" "does not resolve" REF=no-such-branch-037
expect_refused "abbreviated SHA" "not a branch on origin" REF="${head:0:12}"

if [ "$failures" -gt 0 ]; then
  echo "plan-council-test: $failures failed"
  exit 1
fi
echo "plan-council-test: all passed"
