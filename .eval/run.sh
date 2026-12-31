#!/usr/bin/env bash
# Run eval fixtures in the isolated environment.
#
# Usage: .eval/run.sh [run-eval args]
# Example: .eval/run.sh --only review-council-clean --output /tmp/out
#
# Needs ENMAAS_KEY. The driver comes from the eval-infra commit pinned in
# .eval/lib/pins.sh; set EVAL_DRIVER to a run-eval.ts to use another one.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=.eval/lib/pins.sh
. "$root/.eval/lib/pins.sh"
model="${EVAL_MODEL:-enmaas/rits/zai-org/glm-5-3}"
cache="${EVAL_CACHE:-$HOME/.cache/uf-eval}"

# Tools and API keys: chezmoi's env.sh locally, plain env vars in CI.
if [ -r "$HOME/.config/shell/env.sh" ]; then
  # shellcheck disable=SC1091
  . "$HOME/.config/shell/env.sh"
fi
: "${ENMAAS_KEY:?ENMAAS_KEY must be set}"

# An inherited inline opencode config would take precedence over the
# eval's own and change the runtime under test (EV-FR-001, D3).
unset OPENCODE_CONFIG_CONTENT OPENCODE_CONFIG

version="$(opencode --version)"
# v2 prefixes its version banner ("opencode v2.6.6"); v1 prints the bare
# version ("1.19.0"). Strip the prefix so one comparison covers both
# runtimes (the council-v2 leg, spec 039 FR-017, runs v2 through here).
version="${version#opencode v}"
if [ "$version" != "$EVAL_OPENCODE_VERSION" ]; then
  echo "opencode $version at $(command -v opencode); evals are pinned to $EVAL_OPENCODE_VERSION" >&2
  exit 1
fi

xdg="$(bash "$root/.eval/lib/prepare-eval-env.sh")"
export XDG_CONFIG_HOME="$xdg"
driver="${EVAL_DRIVER:-$cache/plugins/eval-infra-$EVAL_DRIVER_SHA/driver/run-eval.ts}"

cd "$root"
echo "opencode $version ($(command -v opencode)), driver $driver"
# The commit under test, recorded in every run record for scoring.
sha="$(git rev-parse HEAD)"
branch="$(git branch --show-current)"

# Variants (--profile/--profiles): .eval/profiles plus the generated
# weakened-no-spec-check profile, built from the current agent files.
profiles="$(mktemp -d "${TMPDIR:-/tmp}/uf-eval-profiles.XXXXXX")"
trap 'rm -rf "$profiles"' EXIT
python3 -I "$root/.eval/lib/make-profiles.py" "$root/.eval/profiles" "$root/.opencode/agents" "$profiles"

bun run "$driver" --fixtures "$root/.eval/fixtures" --model "$model" \
  --answerer plugin --agent autonomy --require-tools compress \
  --profiles-dir "$profiles" \
  --git-sha "$sha" --git-branch "${branch:-detached}" "$@"
