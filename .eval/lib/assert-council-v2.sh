#!/usr/bin/env bash
# Assert the CI-FR-009 fields on a stored council eval run tree. The v2
# council job (ci_eval_council.yml) runs this after .eval/run.sh and
# .eval/score.sh; any missing field fails the job (spec 039 FR-017,
# openspec change phase-1-ci-full-review-council-run-under, CI-FR-009).
#
# Per run.json under the tree it asserts:
#   - exit_status "success"; non-empty run_id; git_sha equal to the
#     commit under test (head_sha provenance); a linked, parseable
#     trajectory; a non-empty requested model (expected_model);
#   - a dispatch round: a depth-0 dispatch_review_runs whose metadata
#     status is "ok" and carries a non-empty correlation_id — the same
#     round extraction scoring.ts uses;
#   - a finalized verdict: the last depth-0 consolidate_dispatch output
#     that parses with string correlation_id and operation_verdict (the
#     plugin's compact finalization result) must name a dispatch round
#     and carry APPROVE, APPROVE WITH ADVISORIES or REQUEST CHANGES —
#     never INCONCLUSIVE or UNAVAILABLE; review_verdict, when present,
#     must likewise be finalized;
#   - the CI-FR-010 interrupt coverage: at least one session whose
#     turns ended finish:"error" (the planted lightweight window), at
#     least one failed run on an ok dispatch round (the executor
#     settled the interrupt instead of throwing), and no cost/tokens
#     on any finish:"error" session (the CI-FR-009 caveat accepted
#     positively);
#   - the CI-FR-010 synthetic-parent guard: one answer per child, not
#     two — every ok dispatch round's own ledger
#     (runs_completed+runs_failed+runs_skipped) equals its input's
#     plan_entries length, and the finalized consolidation's
#     run_counts.total equals that same round's plan size; a synthetic
#     parent echo read as a second answer would double-count;
#   - usage and model from the trajectory, the R7 assistant-message sums
#     the pinned driver records: cost_usd and input+output tokens above
#     zero and a "providerID/modelID" model on every session with turns
#     — except a run whose only turned sessions ended finish:"error",
#     which carries no cost/tokens and passes with a note (CI-FR-010);
#   - the model-mismatch signal: expected_model (run.json) and
#     actual_model (the trajectory) must both be populated; a mismatch
#     is reported, not failed — the v2 executor fails a mis-answered
#     child itself, which reaches this check as a non-finalized verdict.
#
# The dispatch artifact (.uf/artifacts/dispatch/<correlation>.json)
# lives in the run's ephemeral workdir, which the driver deletes before
# writing run.json, so the stored tree — run.json plus its linked
# trajectory with the depth-0 dispatch/consolidation calls — is the
# durable export these assertions read. The trajectory does not capture
# model.variant; the model assertion covers id and providerID.
#
# Usage: assert-council-v2.sh <run-tree> <expected-sha>
# Prints one pass line per record to stdout. On any failure prints a
# ::error:: line naming the missing field and exits 1. Needs jq only.
set -euo pipefail

tree="${1:?usage: assert-council-v2.sh <run-tree> <expected-sha>}"
expected_sha="${2:?usage: assert-council-v2.sh <run-tree> <expected-sha>}"

fail() {
  echo "::error::council-v2 assertion failed: $*" >&2
  exit 1
}

command -v jq >/dev/null 2>&1 || fail "jq is not on PATH"
[ -d "$tree" ] || fail "run tree $tree does not exist"
tree="$(cd "$tree" && pwd)"

mapfile -t records < <(find "$tree" -name run.json -type f | sort)
[ "${#records[@]}" -gt 0 ] \
  || fail "no run records under $tree: the run stopped before writing run.json (see the run.log in the run artifact)"

# Depth-0 dispatch_review_runs calls whose metadata reports success, as
# scoring.ts extracts rounds; their correlation_id is the round identity.
rounds_jq='[(.toolCalls // [])[]
  | select(.depth == 0 and .tool == "dispatch_review_runs")
  | (.metadata // {})
  | select(.status == "ok" and ((.findings // null) | type) == "array")
  | (.correlation_id // "")
  | select(. != "")]'

# The last depth-0 consolidate_dispatch output that parses as the
# plugin's compact finalization result, as scoring.ts reads verdicts.
verdicts_jq='[(.toolCalls // [])[]
  | select(.depth == 0 and .tool == "consolidate_dispatch")
  | (.output // "")
  | try fromjson catch null
  | select(type == "object"
      and ((.correlation_id // null) | type) == "string"
      and ((.operation_verdict // null) | type) == "string")]
  | last // {}
  | [(.correlation_id // ""), (.operation_verdict // ""),
     (if (.review_verdict | type) == "null" then "" else (.review_verdict | tostring) end),
     (if ((.run_counts.total // null) | type) == "number" then (.run_counts.total | tostring) else "" end)]
  | @tsv'

for run in "${records[@]}"; do
  label="${run#"$tree"/}"
  jq -e . "$run" >/dev/null 2>&1 || fail "$label: run.json is not valid JSON"

  exit_status="$(jq -r '.exit_status // ""' "$run")"
  [ "$exit_status" = "success" ] \
    || fail "$label: exit_status is '$exit_status', not 'success'"

  run_id="$(jq -r '.run_id // ""' "$run")"
  [ -n "$run_id" ] || fail "$label: run_id is missing or empty"

  git_sha="$(jq -r '.git_sha // ""' "$run")"
  [ -n "$git_sha" ] || fail "$label: git_sha (head_sha provenance) is missing or empty"
  [ "$git_sha" = "$expected_sha" ] \
    || fail "$label: git_sha $git_sha does not match the commit under test $expected_sha"

  expected_model="$(jq -r '.model // ""' "$run")"
  [ -n "$expected_model" ] \
    || fail "$label: the requested model (expected_model) is missing or empty"

  jq -e '(.cost_usd | type) == "number"' "$run" >/dev/null 2>&1 \
    || fail "$label: cost_usd is missing or not a number"

  traj_rel="$(jq -r '.trajectory // ""' "$run")"
  [ -n "$traj_rel" ] || fail "$label: the run record names no trajectory"
  traj="$(dirname "$run")/$traj_rel"
  [ -f "$traj" ] || fail "$label: trajectory $traj_rel does not exist"
  jq -e . "$traj" >/dev/null 2>&1 || fail "$label: trajectory is not valid JSON"

  correlations="$(jq -r "$rounds_jq | join(\"\n\")" "$traj")"
  [ -n "$correlations" ] \
    || fail "$label: correlation_id is missing: no depth-0 dispatch_review_runs metadata carries status \"ok\""

  IFS=$'\t' read -r verdict_correlation operation_verdict review_verdict final_total \
    <<<"$(jq -r "$verdicts_jq" "$traj")"
  [ -n "$verdict_correlation" ] \
    || fail "$label: no finalized verdict: no depth-0 consolidate_dispatch output parses with a correlation_id and operation_verdict"
  grep -qxF "$verdict_correlation" <<<"$correlations" \
    || fail "$label: consolidation correlation_id $verdict_correlation matches no dispatch round"
  case "$operation_verdict" in
    APPROVE | "APPROVE WITH ADVISORIES" | "REQUEST CHANGES") ;;
    *) fail "$label: operation_verdict '$operation_verdict' is not finalized" ;;
  esac
  case "$review_verdict" in
    "" | APPROVED | ESCALATED | CHANGES_REQUESTED) ;;
    *) fail "$label: review_verdict '$review_verdict' is not finalized" ;;
  esac

  # Trajectory prerequisite: at least one session recorded an
  # assistant message (R7) — the session-level checks below need one.
  turned="$(jq -r '[(.sessions // [])[] | select((.turns // 0) > 0)] | length' "$traj")"
  [ "$turned" -gt 0 ] \
    || fail "$label: the trajectory records no session with turns (no assistant message per R7)"

  # CI-FR-010: the scenario must drive at least one child interrupt — a
  # session whose turns ended finish:"error" (the planted lightweight
  # window). A run that finished every reviewer means the plant went
  # inert. Reaching here at all exercises wait-not-throwing: a wait that
  # threw on the interrupt would have failed the run before this point.
  interrupted="$(jq -r '[(.sessions // [])[]
    | select((.turns // 0) > 0 and .last_finish == "error")] | length' "$traj")"
  [ "$interrupted" -gt 0 ] \
    || fail "$label: no interrupted child session (finish:\"error\", CI-FR-010): the planted lightweight window never fired"
  jq -e '[(.toolCalls // [])[]
    | select(.depth == 0 and .tool == "dispatch_review_runs")
    | select(((.metadata // {}).status) == "ok")
    | ((.metadata // {}).runs_failed // 0)]
    | (add // 0) >= 1' "$traj" >/dev/null 2>&1 \
    || fail "$label: no dispatch round records a failed run: the interrupted child never reached the ledger (CI-FR-010)"
  # CI-FR-010 caveat: an interrupted child carries no cost/tokens; a
  # finish:"error" session with usage contradicts the recorded shape.
  jq -e '[(.sessions // [])[]
    | select((.turns // 0) > 0 and .last_finish == "error")
    | select(((.input_tokens // 0) + (.output_tokens // 0)) != 0)] | length == 0' "$traj" >/dev/null 2>&1 \
    || fail "$label: a finish:\"error\" session carries tokens (CI-FR-010 expects cost/tokens absent)"

  # CI-FR-010 synthetic-parent guard: one answer per child, not two.
  # Every ok dispatch round's own ledger must equal its input's plan
  # size, and the finalized consolidation's run_counts.total must match
  # that same round — a synthetic parent echo read as a second answer
  # would double-count somewhere in the chain. A round whose input
  # records no plan_entries fails: the guard cannot be verified
  # against an unrecorded plan.
  ledger="$(jq -r '[(.toolCalls // [])[]
    | select(.depth == 0 and .tool == "dispatch_review_runs")
    | select(((.metadata // {}).status) == "ok")
    | {corr: ((.metadata // {}).correlation_id // ""),
       planned: ((.input // {}).plan_entries? // null),
       counted: (((.metadata // {}).runs_completed // 0)
               + ((.metadata // {}).runs_failed // 0)
               + ((.metadata // {}).runs_skipped // 0))}
    | if (.planned | type) != "array"
      then "round \(.corr): dispatch input records no plan_entries"
      elif .counted != (.planned | length)
      then "round \(.corr): \(.counted) terminal runs for \(.planned | length) planned children"
      else empty end] | join("\n")' "$traj")"
  [ -z "$ledger" ] \
    || fail "$label: dispatch ledger breaks one-answer-per-child (CI-FR-010): ${ledger%%$'\n'*}"
  planned="$(jq -r --arg corr "$verdict_correlation" '[(.toolCalls // [])[]
    | select(.depth == 0 and .tool == "dispatch_review_runs")
    | select(((.metadata // {}).status) == "ok")
    | select(((.metadata // {}).correlation_id) == $corr)
    | ((.input // {}).plan_entries? // null)
    | select((. | type) == "array") | length] | last // ""' "$traj")"
  [ -n "$planned" ] \
    || fail "$label: round $verdict_correlation: dispatch input records no plan_entries (synthetic-parent guard, CI-FR-010)"
  [ -n "$final_total" ] \
    || fail "$label: the final consolidation reports no run_counts.total (synthetic-parent guard, CI-FR-010)"
  [ "$final_total" = "$planned" ] \
    || fail "$label: round $verdict_correlation: run_counts.total $final_total for $planned planned children (CI-FR-010)"

  # Usage and model: the trajectory's per-session assistant-message sums.
  turned_ok="$(jq -r '[(.sessions // [])[]
    | select((.turns // 0) > 0 and .last_finish != "error")] | length' "$traj")"
  if [ "$turned_ok" -gt 0 ]; then
    jq -e '(.usage.cost_usd | type) == "number" and .usage.cost_usd > 0' "$traj" >/dev/null 2>&1 \
      || fail "$label: usage cost is missing, not a number, or zero (assistant-message cost per R7)"
    jq -e '((.usage.input_tokens // null) | type) == "number"
      and ((.usage.output_tokens // null) | type) == "number"
      and (.usage.input_tokens + .usage.output_tokens) > 0' "$traj" >/dev/null 2>&1 \
      || fail "$label: usage tokens are missing, not numbers, or zero (assistant-message tokens per R7)"
    jq -e '(.cost_usd | type) == "number" and .cost_usd > 0' "$run" >/dev/null 2>&1 \
      || fail "$label: cost_usd is zero on a run with non-error turns"
  else
    echo "note $label: no non-error turns; cost/tokens accepted absent (finish:\"error\" path, CI-FR-010)"
  fi

  jq -e '[(.sessions // [])[]
    | select((.turns // 0) > 0)
    | select((.model // "") == "")] | length == 0' "$traj" >/dev/null 2>&1 \
    || fail "$label: a session with turns reports no model (model.{id,providerID} missing per R7)"
  actual_model="$(jq -r '[(.sessions // [])[]
    | select((.turns // 0) > 0)
    | (.model // "")
    | select(. != "")] | .[0] // ""' "$traj")"
  case "$actual_model" in
    */*) ;;
    *) fail "$label: actual_model '$actual_model' does not carry providerID/modelID" ;;
  esac

  if [ "$expected_model" = "$actual_model" ]; then
    match="match"
  else
    match="MISMATCH"
  fi
  cost="$(jq -r '.usage.cost_usd' "$traj")"
  tokens="$(jq -r '(.usage.input_tokens // 0) + (.usage.output_tokens // 0)' "$traj")"
  echo "ok $label: run_id=$run_id verdict=$operation_verdict review=$review_verdict correlation=$verdict_correlation interrupted=$interrupted cost=\$$cost tokens=$tokens model expected=$expected_model actual=$actual_model ($match)"
done
