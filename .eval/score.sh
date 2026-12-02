#!/usr/bin/env bash
# Score stored council eval runs against their answer keys, offline.
#
# Usage: .eval/score.sh --in OUT [--in OUT ...] --out DIR [score args]
# Example: .eval/score.sh --in ~/.cache/uf-eval/out/local-1 --out ~/.cache/uf-eval/out/local-1/scores
#
# Keys come from .eval/council (a corrected key re-scores old runs).
# Writes DIR/scores.json and DIR/report.md; exit 0 whatever the scores,
# 2 on invalid input. The driver is the eval-infra commit pinned in
# .eval/lib/pins.sh; set EVAL_DRIVER to a run-eval.ts to use another one.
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
[ -f "$driver/score.ts" ] || { echo "driver at $driver has no score.ts; it predates spec 037" >&2; exit 2; }

exec bun "$driver/score.ts" --fixtures "$root/.eval/council" "$@"
