#!/usr/bin/env bash
# CI-FR-010 (spec 039, change phase-1-ci-full-review-council-run-under):
# plant one deterministic child interrupt for the council-v2 job. The
# mini repo's .uf/review-matrix.yaml is edited in the BASE commit — the
# 0-base step amends it before the feature branch — so the reviewed
# diff never shows it:
#   - always: divisor-determinism -> lightweight. The agent is
#     advisor-listed for code mode and its standard scope matches this
#     diff, so the planner includes it; adversary keeps D1 and guard
#     keeps D2 in answer-key.yaml.
#   - limits.per_run_timeout_tiers.lightweight: 30 (the schema floor).
# The remapped run derives a window of round((30 s + prompt term) x
# 1.45 contention) — 43 to 122 s for these prompts — one to two orders
# below a real multi-turn review, so the wall-clock watchdog
# interrupts it every run; the remaining reviewers finalize the
# council and the scenario absorbs the failure. The executor's abort
# path leaves the child's last assistant message finish:"error" with
# no cost/tokens, which .eval/lib/assert-council-v2.sh asserts —
# failing the job loudly if this plant ever goes inert.
# Gated on EVAL_COUNCIL_V2_INTERRUPT so every other consumer of the
# variant — the v1 weekly reps and the nightly fixture that shares
# feature-defective — builds it unchanged: the interrupt semantics
# exist only on v2, and the nightly sessions_completed guard must keep
# watching for silent reviewer ends (unbound-force#1052).
set -euo pipefail
[ "${EVAL_COUNCIL_V2_INTERRUPT:-}" = "1" ] || exit 0
python3 -I - <<'PY'
import pathlib, sys

matrix = pathlib.Path(".uf/review-matrix.yaml")
text = matrix.read_text()
if "per_run_timeout_tiers" in text or "divisor-determinism: lightweight" in text:
    sys.exit("interrupt plant: .uf/review-matrix.yaml already carries it")

always_anchor = "  divisor-sre: lightweight\n"
if text.count(always_anchor) != 1:
    sys.exit("interrupt plant: the always map no longer has '  divisor-sre: lightweight'")
text = text.replace(always_anchor, always_anchor + "  divisor-determinism: lightweight\n")

limit_anchor = "  per_run_timeout_seconds: 1200\n"
if text.count(limit_anchor) != 1:
    sys.exit("interrupt plant: the limits block no longer has '  per_run_timeout_seconds: 1200'")
text = text.replace(limit_anchor, limit_anchor + "  per_run_timeout_tiers:\n    lightweight: 30\n")

matrix.write_text(text)
PY
