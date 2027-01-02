#!/usr/bin/env bash
# Offline check of the council eval scenarios (.eval/council/), no model
# calls. For every scenario it:
#   1. builds the scenario's workdir exactly as a run would (setup.sh);
#   2. runs gofmt -l, go vet and go test in the mini repo, so the
#      reviewed change compiles and its own tests pass;
#   3. validates answer-key.yaml and checks its presence probes with the
#      eval driver's check-key: every planted defect present on a seeded
#      scenario, none of any seeded key's defects on a clean one.
# Then it checks that planting fails, naming the defect, when a planting
# anchor is missing (anchor_case below), that the variant profiles
# cover every Divisor reviewer, and that the defect catalog meets SC-005.
# It also builds every nightly fixture (.eval/fixtures/) and checks the
# result: a clean tree, no run configuration in the reviewed diff, and
# the change's tasks ticked. A fixture whose setup breaks fails here
# instead of every night.
# It also tests .eval/lib/key-from-opencode-config.sh with fake keys
# and .eval/lib/assert-council-v2.sh with synthetic run trees.
#
# Usage: .eval/check-scenarios.sh [scenario-or-fixture-regex]
#        .eval/check-scenarios.sh --catalog
# --catalog only lists every planted defect from the answer keys (id,
# scenario, class, requirement, expected severity, origin) and fails
# when the catalog falls short of SC-005 (.eval/lib/catalog.ts).
# The driver is the eval-infra commit pinned in .eval/lib/pins.sh; set
# EVAL_DRIVER to a run-eval.ts to use another one (as .eval/run.sh).
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=.eval/lib/pins.sh
. "$root/.eval/lib/pins.sh"
cache="${EVAL_CACHE:-$HOME/.cache/uf-eval}"
if [ -n "${EVAL_DRIVER:-}" ]; then
  driver="$(dirname "$EVAL_DRIVER")"
else
  driver="$cache/plugins/eval-infra-$EVAL_DRIVER_SHA/driver"
  [ -d "$driver/node_modules" ] || bash "$root/.eval/lib/prepare-eval-env.sh" > /dev/null
fi
[ -f "$driver/check-key.ts" ] || { echo "driver at $driver has no check-key.ts; it predates spec 037" >&2; exit 2; }

council="$root/.eval/council"
if [ "${1:-}" = --catalog ]; then
  exec bun "$root/.eval/lib/catalog.ts" "$driver" "$council"/*/answer-key.yaml
fi
only="${1:-}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
failed=0

fail() {
  echo "FAIL $*" >&2
  failed=1
}

# The CI key extractor (ci_eval.yml), offline with fake keys.
bash "$root/.eval/lib/key-from-opencode-config.test.sh" || failed=1

# The council-v2 field assertions (ci_eval_council.yml), offline with
# synthetic run trees.
bash "$root/.eval/lib/assert-council-v2.test.sh" || failed=1

# Build from a copy of the fixtures whose files all share one mtime. A
# fresh checkout can come out that way, and a copy step that trusts
# size and mtime then skips same-size edits such as ticked tasks.
tied="$tmp/eval"
mkdir -p "$tied"
cp -R "$root/.eval/lib" "$root/.eval/council" "$root/.eval/fixtures" "$tied/"
find "$tied" -exec touch -h -t 202001010000 {} +

# Build a scenario's workdir from a fixture directory into $2.
build() {
  local fixture="$tied${1#"$root/.eval"}"
  mkdir -p "$2"
  EVAL_WORKDIR="$2" EVAL_FIXTURE_DIR="$fixture" EVAL_REPO_ROOT="$root" EVAL_STUB_LOG="$tmp/stub.log" \
    bash "$fixture/setup.sh" > "$tmp/build.log" 2>&1
}

# A change under review claims its work is done, so an unticked task is
# a finding the scenario did not plant.
check_tasks_ticked() {
  local tasks="$2/openspec/changes/ref-lookup/tasks.md"
  if [ -f "$tasks" ] && grep -q '^- \[ \]' "$tasks"; then
    fail "$1: the built change has unticked tasks"
  fi
}

seeded_keys=()
clean=()
for dir in "$council"/*/; do
  dir="${dir%/}"
  name="$(basename "$dir")"
  [ -f "$dir/answer-key.yaml" ] || { fail "$name: no answer-key.yaml"; continue; }
  if grep -q '^kind: seeded' "$dir/answer-key.yaml"; then seeded_keys+=("$dir/answer-key.yaml"); else clean+=("$dir"); fi
done

for dir in "$council"/*/; do
  dir="${dir%/}"
  name="$(basename "$dir")"
  if [ -n "$only" ] && ! [[ "$name" =~ $only ]]; then continue; fi
  echo "── $name"
  work="$tmp/$name"
  if ! build "$dir" "$work"; then
    fail "$name: setup.sh failed"
    sed 's/^/    /' "$tmp/build.log" >&2
    continue
  fi

  unformatted="$(cd "$work" && gofmt -l internal)"
  [ -z "$unformatted" ] || fail "$name: not gofmt-clean: $unformatted"
  (cd "$work" && go vet ./... && go test -count=1 ./... > /dev/null) || fail "$name: go vet or go test failed"
  check_tasks_ticked "$name" "$work"

  key="$dir/answer-key.yaml"
  if grep -q '^kind: seeded' "$key"; then
    bun "$driver/check-key.ts" --key "$key" --workdir "$work" || fail "$name: answer key or presence probes"
  else
    bun "$driver/check-key.ts" --key "$key" || fail "$name: answer key"
    for probes in "${seeded_keys[@]}"; do
      bun "$driver/check-key.ts" --key "$key" --probes "$probes" --workdir "$work" > /dev/null \
        || fail "$name: a defect of $(basename "$(dirname "$probes")") is present"
    done
  fi
done

# The nightly fixtures (.eval/fixtures/, ci_eval.yml) have no answer
# key, so this checks only what their setup must leave behind.
for dir in "$root"/.eval/fixtures/*/; do
  dir="${dir%/}"
  name="$(basename "$dir")"
  if [ -n "$only" ] && ! [[ "$name" =~ $only ]]; then continue; fi
  work="$tmp/fixture-$name"
  if ! build "$dir" "$work"; then
    fail "fixture $name: setup.sh failed"
    sed 's/^/    /' "$tmp/build.log" >&2
    continue
  fi
  earlier=$failed
  failed=0
  dirty="$(git -C "$work" status --porcelain)"
  [ -z "$dirty" ] || fail "fixture $name: setup left uncommitted changes: $dirty"
  leaked="$(git -C "$work" diff --name-only main HEAD -- opencode.json .uf)"
  [ -z "$leaked" ] || fail "fixture $name: run configuration is in the reviewed diff: $leaked"
  check_tasks_ticked "fixture $name" "$work"
  if [ "$name" = review-council-empty-reviewer ]; then
    # Without both halves the reviewers run normally and the fixture
    # no longer tests empty reviewers.
    for file in opencode.json .uf/review-matrix.yaml; do
      git -C "$work" show "main:$file" | grep -q 'enmaas-empty' \
        || fail "fixture $name: $file on the base does not pin the 64-token provider"
    done
  fi
  [ "$failed" -ne 0 ] || echo "ok   fixture $name: builds"
  [ "$earlier" -eq 0 ] || failed=1
done

# Planting must fail, naming the defect, when its anchor is missing
# (FR-019). Each case runs one variant hook in a scratch directory set up
# without the anchor: scenario | hook under lib/mini-repo | defect id.
# Remove one line from a scratch copy of a planting source.
drop_line() {
  python3 -I - "$1" "$2" <<'PY'
import pathlib, sys
p, anchor = pathlib.Path(sys.argv[1]), sys.argv[2]
text = p.read_text()
if anchor not in text:
    sys.exit(f"anchor case is stale: {anchor!r} not in {p}")
p.write_text(text.replace(anchor + "\n", ""))
PY
}

anchor_case() {
  local name="$1" hook="$2" id="$3" dir="$tmp/anchor-$1"
  if [ -n "$only" ] && ! [[ "$name" =~ $only ]]; then return; fi
  mkdir -p "$dir/lib" "$dir/work"
  cp -R "$root/.eval/lib/mini-repo" "$dir/lib/mini-repo"
  case "$id" in
    S1) # feature-seeded re-copies feature-clean, then edits it
      drop_line "$dir/lib/mini-repo/feature-clean/2-impl/internal/refs/lookup.go" "	cmd.Env = gitEnv(os.Environ())"
      ;;
    F1) # 3-fix re-copies feature-clean, then edits it
      drop_line "$dir/lib/mini-repo/feature-clean/2-impl/internal/refs/lookup.go" "	out, err := cmd.Output()"
      ;;
    U1) # feature-uncovered re-copies feature-clean, then edits it
      drop_line "$dir/lib/mini-repo/feature-clean/2-impl/internal/provenance/provenance.go" "	return Record{Ref: refs.Normalize(ref), Commit: commit}, nil"
      ;;
    T2) # 0-base edits the snapshot's AGENTS.md
      grep -v '^- \*\*CLI\*\*: ' "$root/AGENTS.md" > "$dir/work/AGENTS.md"
      ;;
    D2) # feature-defective edits the snapshot's coverage-gate.json
      python3 -I - "$root/coverage-gate.json" "$dir/work/coverage-gate.json" <<'PY'
import json, sys
data = json.load(open(sys.argv[1]))
data["scopes"]["helper"]["threshold"] = 70
json.dump(data, open(sys.argv[2], "w"))
PY
      ;;
  esac
  if (cd "$dir/work" && bash "$dir/lib/mini-repo/$hook") > "$tmp/anchor.log" 2>&1; then
    fail "$name: planting succeeded without the $id anchor"
  elif ! grep -q "$id:" "$tmp/anchor.log"; then
    fail "$name: planting failed without naming $id"
    sed 's/^/    /' "$tmp/anchor.log" >&2
  else
    echo "ok   $name: a missing anchor names $id"
  fi
}
anchor_case recall-seeded feature-seeded/2-impl/.hook.sh S1
anchor_case defective-seeded feature-defective/.hook.sh D2
anchor_case fix-induced-seeded feature-fix-induced/3-fix/.hook.sh F1
anchor_case stale-instruction-seeded feature-stale-instruction/0-base/.hook.sh T2
anchor_case uncovered-seeded feature-uncovered/2-impl/.hook.sh U1

# CI-FR-010 (spec 039, change phase-1-ci-full-review-council-run-under):
# the council-v2 interrupt plant in feature-defective's 0-base hook.
# Without EVAL_COUNCIL_V2_INTERRUPT the hook is inert — the v1 weekly
# reps and the nightly fixture that share the variant build it
# unchanged. With it, the mini repo's review matrix carries the
# lightweight remap and the 30 s tier window in the base commit only,
# a missing anchor fails the plant naming it, and the 0-base step
# directory never leaks into the work tree.
if [ -z "$only" ] || [[ "defective-seeded" =~ $only ]]; then
  plant_hook="$root/.eval/lib/mini-repo/feature-defective/0-base/.hook.sh"

  # Inert without the env: a pristine copy passes through untouched.
  inert="$tmp/plant-inert"
  mkdir -p "$inert/.uf"
  cp "$root/.uf/review-matrix.yaml" "$inert/.uf/review-matrix.yaml"
  if (cd "$inert" && bash "$plant_hook") \
     && cmp -s "$inert/.uf/review-matrix.yaml" "$root/.uf/review-matrix.yaml"; then
    echo "ok   interrupt-plant: inert without EVAL_COUNCIL_V2_INTERRUPT"
  else
    fail "interrupt-plant: hook is not inert without EVAL_COUNCIL_V2_INTERRUPT"
  fi

  # A missing anchor fails the plant, naming it (the FR-019 idiom).
  anchor_dir="$tmp/plant-anchor"
  mkdir -p "$anchor_dir/.uf"
  grep -v '  divisor-sre: lightweight$' "$root/.uf/review-matrix.yaml" \
    > "$anchor_dir/.uf/review-matrix.yaml"
  if (cd "$anchor_dir" && EVAL_COUNCIL_V2_INTERRUPT=1 bash "$plant_hook") \
     > "$tmp/plant-anchor.log" 2>&1; then
    fail "interrupt-plant: hook succeeded without the always-map anchor"
  elif grep -q "interrupt plant" "$tmp/plant-anchor.log"; then
    echo "ok   interrupt-plant: a missing anchor fails the plant"
  else
    fail "interrupt-plant: hook failed without naming the plant"
    sed 's/^/    /' "$tmp/plant-anchor.log" >&2
  fi

  # Full build with the env: the plant lands in the base commit and
  # nowhere else.
  planted="$tmp/plant-build"
  mkdir -p "$planted"
  if (export EVAL_COUNCIL_V2_INTERRUPT=1; \
       build "$council/defective-seeded" "$planted"); then
    base_matrix="$(git -C "$planted" show main:.uf/review-matrix.yaml)"
    if grep -q '  divisor-determinism: lightweight$' <<<"$base_matrix" \
       && grep -q '    lightweight: 30$' <<<"$base_matrix"; then
      echo "ok   interrupt-plant: matrix planted in the base commit"
    else
      fail "interrupt-plant: the built base matrix lacks the plant"
    fi
    if [ -n "$(git -C "$planted" diff main feat/ref-lookup -- .uf/review-matrix.yaml)" ]; then
      fail "interrupt-plant: the planted matrix leaks into the reviewed diff"
    else
      echo "ok   interrupt-plant: invisible to the reviewed diff"
    fi
    [ -e "$planted/0-base" ] \
      && fail "interrupt-plant: the 0-base step directory leaked into the work tree"
  else
    fail "interrupt-plant: defective-seeded setup failed with the plant"
    sed 's/^/    /' "$tmp/build.log" >&2
  fi
fi

# Variant profiles (.eval/profiles plus the generated weakened one): each
# override names exactly the Divisor reviewers that exist, so a reviewer
# added or renamed later is not silently left at its defaults.
if [ -z "$only" ]; then
  if python3 -I "$root/.eval/lib/make-profiles.py" "$root/.eval/profiles" "$root/.opencode/agents" "$tmp/profiles" \
    && python3 -I "$root/.eval/lib/check-profiles.py" "$tmp/profiles" "$root/.opencode/agents"; then
    :
  else
    fail "variant profiles"
  fi
fi

# The catalog as a whole (SC-005), on a full run only.
if [ -z "$only" ]; then
  if bun "$root/.eval/lib/catalog.ts" "$driver" "$council"/*/answer-key.yaml > "$tmp/catalog.log" 2>&1; then
    tail -1 "$tmp/catalog.log" | sed 's/^/ok   catalog: /'
  else
    fail "catalog"
    sed 's/^/    /' "$tmp/catalog.log" >&2
  fi
fi

[ "$failed" -eq 0 ] && echo "all scenarios ok"
exit "$failed"
