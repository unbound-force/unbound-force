#!/usr/bin/env bash
# Validate ci_eval_council.yml's inputs and plan its run matrix.
#
# Usage: REF=main SET=quick PROFILES=baseline REPS=3 .eval/lib/plan-council.sh
#
# Inputs come only from the environment (contracts/ci-workflow.md: no
# ${{ }} in run steps). REF must resolve to a commit: a full SHA, a
# branch on origin, or a tag. Scenarios and profiles are read from that
# commit, not from the checkout. Prints sha=<commit> and
# matrix=<{"include":[{scenario,profile,rep}...]}>, and appends them to
# $GITHUB_OUTPUT when it is set. Exit 2 names the first invalid input.
set -euo pipefail

# The quick set (contracts/ci-workflow.md); full is every scenario.
QUICK="recall-seeded recall-clean"
# Built at run time by make-profiles.py, so it has no file at any ref.
GENERATED="weakened-no-spec-check"
# GitHub Actions refuses a matrix of more than 256 jobs.
MAX_JOBS=256

fail() {
  echo "plan-council: $*" >&2
  exit 2
}

ref="${REF:-main}"
set_name="${SET:-quick}"
profiles="${PROFILES:-baseline}"
reps="${REPS:-3}"

[[ "$ref" =~ ^[A-Za-z0-9._/-]{1,200}$ ]] || fail "ref '$ref' must match ^[A-Za-z0-9._/-]{1,200}\$"
[[ "$ref" != -* ]] || fail "ref '$ref' must not start with '-'"

sha=""
for candidate in "refs/remotes/origin/$ref" "refs/tags/$ref" "$ref"; do
  if sha="$(git rev-parse --verify --quiet "$candidate^{commit}")"; then
    break
  fi
  sha=""
done
[ -n "$sha" ] || fail "ref '$ref' does not resolve to a commit (branch on origin, tag or SHA)"
# A bare name matched only as a local ref or abbreviated SHA is ambiguous
# on a runner; require the full SHA for anything not on origin or tagged.
if [ "$(git rev-parse --verify --quiet "refs/remotes/origin/$ref^{commit}" || true)" != "$sha" ] \
  && [ "$(git rev-parse --verify --quiet "refs/tags/$ref^{commit}" || true)" != "$sha" ] \
  && [ "$ref" != "$sha" ]; then
  fail "ref '$ref' is not a branch on origin, a tag or a full SHA"
fi

case "$set_name" in
  quick) scenarios="$QUICK" ;;
  full) scenarios="$(git ls-tree -d --name-only "$sha" .eval/council/ | sed 's|^\.eval/council/||' | sort | tr '\n' ' ')" ;;
  *) fail "set '$set_name' must be quick or full" ;;
esac
for s in $scenarios; do
  # Names go into JSON, artifact names and an --only regex unescaped.
  [[ "$s" =~ ^[a-z0-9-]{1,60}$ ]] || fail "scenario directory '$s' must match ^[a-z0-9-]{1,60}\$"
  git cat-file -e "$sha:.eval/council/$s/task.yaml" 2> /dev/null \
    || fail "scenario '$s' has no task.yaml at $sha"
done
[ -n "${scenarios// /}" ] || fail "no scenarios under .eval/council at $sha"

[[ "$reps" =~ ^[0-9]{1,2}$ ]] && [ "$reps" -ge 1 ] && [ "$reps" -le 10 ] \
  || fail "reps '$reps' must be an integer from 1 to 10"

profile_list=()
IFS=',' read -r -a raw <<< "$profiles"
for p in "${raw[@]}"; do
  p="${p//[[:space:]]/}"
  [[ "$p" =~ ^[a-z0-9-]{1,40}$ ]] || fail "profile '$p' must match ^[a-z0-9-]{1,40}\$"
  if [ "$p" != "$GENERATED" ]; then
    git cat-file -e "$sha:.eval/profiles/$p.json" 2> /dev/null \
      || fail "profile '$p' has no .eval/profiles/$p.json at $sha"
  fi
  for seen in "${profile_list[@]+"${profile_list[@]}"}"; do
    [ "$seen" != "$p" ] || fail "profile '$p' is listed twice"
  done
  profile_list+=("$p")
done
[ "${#profile_list[@]}" -gt 0 ] || fail "profiles must name at least one profile"

entries=()
for s in $scenarios; do
  for p in "${profile_list[@]}"; do
    for ((k = 1; k <= reps; k++)); do
      entries+=("{\"scenario\":\"$s\",\"profile\":\"$p\",\"rep\":$k}")
    done
  done
done
[ "${#entries[@]}" -le "$MAX_JOBS" ] \
  || fail "${#entries[@]} jobs (scenarios x profiles x reps) exceed GitHub's matrix limit of $MAX_JOBS"

matrix="{\"include\":[$(IFS=','; echo "${entries[*]}")]}"
echo "sha=$sha"
echo "matrix=$matrix"
if [ -n "${GITHUB_OUTPUT:-}" ]; then
  {
    echo "sha=$sha"
    echo "matrix=$matrix"
  } >> "$GITHUB_OUTPUT"
fi
