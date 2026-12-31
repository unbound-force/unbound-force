#!/usr/bin/env bash
# Tests for assert-council-v2.sh, with synthetic run trees only — no
# model calls, no real dispatch artifacts. Run by
# .eval/check-scenarios.sh (make eval-scenarios); needs jq.
set -uo pipefail

script="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/assert-council-v2.sh"
failed=0
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

sha="0123456789abcdef0123456789abcdef01234567"

base_run='{
  "version": "1.0.0",
  "run_id": "run-test-0001",
  "variant": "baseline",
  "scenario": "defective-seeded",
  "rep": 1,
  "exit_status": "success",
  "error_message": null,
  "model": "enmaas/rits/zai-org/glm-5-3",
  "git_sha": "@SHA@",
  "git_branch": "main",
  "cost_usd": 1.25,
  "duration_s": 42.5,
  "trajectory": "../../../trajectories/defective-seeded-run-test-0001.json"
}'

# The consolidation output as the trajectory stores it: a JSON string,
# exactly the shape the plugin's compact finalization prints at depth 0.
# The round's ledger carries the planted interrupt: 4 completed, 1
# failed (the determinism child the CI-FR-010 plant interrupts), 5
# planned children.
consolidation='{\"status\":\"ok\",\"operation_verdict\":\"REQUEST CHANGES\",\"correlation_id\":\"corr-1\",\"review_verdict\":\"CHANGES_REQUESTED\",\"run_counts\":{\"total\":5,\"success\":4,\"failed\":1,\"skipped\":0,\"budget_skipped\":0,\"limit_skipped\":0,\"cancelled\":0}}'

plan='{"plan_entries": [{"agent": "divisor-adversary", "decision": "include"}, {"agent": "divisor-architect", "decision": "include"}, {"agent": "divisor-guard", "decision": "include"}, {"agent": "divisor-determinism", "decision": "include"}, {"agent": "divisor-testing", "decision": "include"}]}'

base_traj='{
  "toolCalls": [
    {"sessionID": "ses-parent", "depth": 0, "tool": "dispatch_review_runs",
     "status": "ok", "input": @PLAN@, "output": "",
     "metadata": {"status": "ok", "correlation_id": "corr-1",
                  "runs_completed": 4, "runs_failed": 1, "runs_skipped": 0,
                  "findings": [], "proposals": [], "warnings": []}},
    {"sessionID": "ses-parent", "depth": 0, "tool": "consolidate_dispatch",
     "status": "ok", "input": "",
     "output": "@CONSOLIDATION@",
     "metadata": null}
  ],
  "usage": {"input_tokens": 900, "output_tokens": 120, "reasoning_tokens": 0,
            "cache_read_tokens": 0, "cache_creation_tokens": 0,
            "cost_usd": 1.25, "turns": 6, "tool_calls_count": 2},
  "sessions": [
    {"sessionID": "ses-parent", "depth": 0, "agent": "main",
     "model": "enmaas/rits/zai-org/glm-5-3", "turns": 6,
     "input_tokens": 900, "output_tokens": 120, "reasoning_tokens": 0,
     "cache_read_tokens": 0, "last_finish": "stop", "text_chars": 900,
     "started": null, "finished": null},
    {"sessionID": "ses-det", "depth": 1, "agent": "divisor-determinism",
     "model": "enmaas/rits/zai-org/glm-5-3", "turns": 1,
     "input_tokens": 0, "output_tokens": 0, "reasoning_tokens": 0,
     "cache_read_tokens": 0, "last_finish": "error", "text_chars": 0,
     "started": null, "finished": null}
  ],
  "sessionCount": 2,
  "text": "review text"
}'

# tree NAME [RUN_JQ_EDIT] [TRAJ_JQ_EDIT]: build a synthetic run tree from
# the canonical good pair, applying the optional jq edits, and echo its
# path (empty edit = untouched).
tree() {
  local name="$1" run_edit="${2:-}" traj_edit="${3:-}" t run_json traj_json
  t="$work/$name"
  rm -rf "$t"
  mkdir -p "$t/baseline/defective-seeded/rep1" "$t/trajectories"
  run_json="${base_run//@SHA@/$sha}"
  traj_json="${base_traj//@CONSOLIDATION@/$consolidation}"
  traj_json="${traj_json//@PLAN@/$plan}"
  [ -z "$run_edit" ] || run_json="$(jq "$run_edit" <<<"$run_json")"
  [ -z "$traj_edit" ] || traj_json="$(jq "$traj_edit" <<<"$traj_json")"
  printf '%s\n' "$run_json" > "$t/baseline/defective-seeded/rep1/run.json"
  printf '%s\n' "$traj_json" > "$t/trajectories/defective-seeded-run-test-0001.json"
  printf '%s\n' "$t"
}

# expect NAME WANT_RC TREE [WANT_STDERR_SUBSTRING] [WANT_STDOUT_SUBSTRING]
# (empty substring = unchecked). Failure substrings must appear in stderr,
# so the ::error:: line names the missing field.
expect() {
  local name="$1" want_rc="$2" t="$3" want_err="${4:-}" want_out="${5:-}" out err rc
  out="$(mktemp)"
  err="$(mktemp)"
  bash "$script" "$t" "$sha" >"$out" 2>"$err"
  rc=$?
  if [ "$rc" != "$want_rc" ] \
     || { [ -n "$want_err" ] && ! grep -qF "$want_err" "$err"; } \
     || { [ -n "$want_out" ] && ! grep -qF "$want_out" "$out"; }; then
    echo "FAIL assert-council-v2: $name (rc=$rc stdout=[$(cat "$out")] stderr=[$(cat "$err")])" >&2
    failed=1
  fi
  rm -f "$out" "$err"
}

# A second dispatch round appended to the trajectory: the last
# consolidation is the verdict the assertions must read. Derived from
# round 1's calls so the round carries the same recorded plan input;
# its reviewer completed this time (no failed run, all five succeeded).
round2='.toolCalls += [
  (.toolCalls[0] | .metadata.correlation_id = "corr-2" | .metadata.runs_failed = 0 | .metadata.runs_completed = 5),
  (.toolCalls[1] | .output = "{\"status\":\"ok\",\"operation_verdict\":\"APPROVE\",\"correlation_id\":\"corr-2\",\"review_verdict\":\"APPROVED\",\"run_counts\":{\"total\":5,\"success\":5,\"failed\":0,\"skipped\":0,\"budget_skipped\":0,\"limit_skipped\":0,\"cancelled\":0}}")
]'

# Passing shapes.
expect "intact run passes" 0 "$(tree intact)" "" "verdict=REQUEST CHANGES"
expect "passing round after an earlier one" 0 "$(tree two-rounds "" "$round2")" "" "verdict=APPROVE"
expect "approve with advisories passes" 0 \
  "$(tree advisories "" '.toolCalls[1].output |= (fromjson | .operation_verdict = "APPROVE WITH ADVISORIES" | .review_verdict = "ESCALATED" | tojson)')" \
  "" "verdict=APPROVE WITH ADVISORIES"
expect "reported model mismatch passes" 0 \
  "$(tree mismatch "" '.sessions[0].model = "enmaas/other-model-1"')" \
  "" "(MISMATCH)"
expect "finish:error cost-free run passes" 0 \
  "$(tree errored '.cost_usd = 0' '.sessions[0].last_finish = "error" | .sessions[0].input_tokens = 0 | .sessions[0].output_tokens = 0 | .usage.cost_usd = 0 | .usage.input_tokens = 0 | .usage.output_tokens = 0')" \
  "" 'finish:"error"'

# Provenance and record shape.
expect "missing tree fails" 1 "$work/absent" "does not exist"
expect "no run records fails" 1 "$(mkdir -p "$work/empty-tree" && printf '%s\n' "$work/empty-tree")" "no run records"
expect "failed exit_status fails" 1 "$(tree timed-out '.exit_status = "timeout"')" "exit_status"
expect "missing run_id fails" 1 "$(tree no-runid 'del(.run_id)')" "run_id"
expect "missing git_sha fails" 1 "$(tree no-sha 'del(.git_sha)')" "git_sha"
expect "wrong git_sha fails" 1 \
  "$(tree other-sha '.git_sha = "ffffffffffffffffffffffffffffffffffffffff"')" \
  "does not match the commit under test"
expect "missing requested model fails" 1 "$(tree no-model '.model = ""')" "expected_model"
expect "missing cost_usd fails" 1 "$(tree no-cost 'del(.cost_usd)')" "cost_usd"

t="$(tree bad-json)"
echo 'not json' > "$t/baseline/defective-seeded/rep1/run.json"
expect "invalid run.json fails" 1 "$t" "not valid JSON"

expect "missing trajectory link fails" 1 "$(tree no-traj '.trajectory = null')" "names no trajectory"

t="$(tree missing-traj)"
rm "$t/trajectories/defective-seeded-run-test-0001.json"
expect "missing trajectory file fails" 1 "$t" "does not exist"

t="$(tree bad-traj)"
echo 'not json' > "$t/trajectories/defective-seeded-run-test-0001.json"
expect "invalid trajectory fails" 1 "$t" "not valid JSON"

# Verdict, correlation and mismatch reporting.
expect "missing correlation_id fails" 1 \
  "$(tree no-corr "" 'del(.toolCalls[0].metadata.correlation_id)')" "correlation_id"
expect "errored dispatch fails" 1 \
  "$(tree err-dispatch "" '.toolCalls[0].metadata.status = "error"')" "correlation_id"
expect "no consolidation fails" 1 "$(tree no-cons "" 'del(.toolCalls[1])')" "consolidate_dispatch"
expect "unparseable consolidation fails" 1 \
  "$(tree bad-cons "" '.toolCalls[1].output = "not json"')" "consolidate_dispatch"
expect "inconclusive verdict fails" 1 \
  "$(tree inconclusive "" '.toolCalls[1].output |= (fromjson | .operation_verdict = "INCONCLUSIVE" | tojson)')" \
  "not finalized"
expect "unavailable review_verdict fails" 1 \
  "$(tree unavail-review "" '.toolCalls[1].output |= (fromjson | .review_verdict = "UNAVAILABLE" | tojson)')" \
  "review_verdict"
expect "consolidation correlation mismatch fails" 1 \
  "$(tree wrong-corr "" '.toolCalls[1].output |= (fromjson | .correlation_id = "corr-other" | tojson)')" \
  "matches no dispatch round"
expect "last round not finalized fails" 1 \
  "$(tree two-rounds-bad "" "$round2"' | .toolCalls[3].output |= (fromjson | .operation_verdict = "INCONCLUSIVE" | tojson)')" \
  "not finalized"

# Usage and model, including the finish:"error" exemption boundaries.
expect "zero cost on live turns fails" 1 "$(tree zero-cost "" '.usage.cost_usd = 0')" "usage cost"
expect "zero tokens on live turns fails" 1 \
  "$(tree zero-tokens "" '.usage.input_tokens = 0 | .usage.output_tokens = 0')" "usage tokens"
expect "zero run record cost on live turns fails" 1 \
  "$(tree zero-run-cost '.cost_usd = 0')" "cost_usd is zero"
expect "no turned sessions fails" 1 "$(tree no-turns "" '.sessions = []')" "no session with turns"
expect "session without model fails" 1 \
  "$(tree no-sess-model "" '.sessions[0].model = ""')" "reports no model"
expect "model without provider fails" 1 \
  "$(tree bare-model "" '.sessions[0].model = "glm-5-3"')" "does not carry providerID/modelID"

# CI-FR-010: the interrupted child and the one-answer-per-child ledger.
expect "no interrupted child fails" 1 \
  "$(tree no-interrupt "" '.sessions[1].last_finish = "stop"
     | .toolCalls[0].metadata.runs_failed = 0 | .toolCalls[0].metadata.runs_completed = 5
     | .toolCalls[1].output |= (fromjson | .run_counts.failed = 0 | .run_counts.success = 5 | tojson)')" \
  "no interrupted child session"
expect "interrupted child with tokens fails" 1 \
  "$(tree err-tokens "" '.sessions[1].input_tokens = 100')" \
  'finish:"error" session carries tokens'
expect "interrupt without a failed ledger run fails" 1 \
  "$(tree no-failed-run "" '.toolCalls[0].metadata.runs_failed = 0 | .toolCalls[0].metadata.runs_completed = 5')" \
  "never reached the ledger"
expect "dispatch ledger double-count fails" 1 \
  "$(tree double-count "" '.toolCalls[0].metadata.runs_completed = 6')" \
  "one-answer-per-child"
expect "final run_counts total mismatch fails" 1 \
  "$(tree total-mismatch "" '.toolCalls[1].output |= (fromjson | .run_counts.total = 6 | tojson)')" \
  "run_counts.total"
expect "dispatch input without plan_entries fails" 1 \
  "$(tree no-plan "" '.toolCalls[0].input = ""')" \
  "records no plan_entries"
expect "consolidation without run_counts fails" 1 \
  "$(tree no-run-counts "" '.toolCalls[1].output |= (fromjson | del(.run_counts) | tojson)')" \
  "no run_counts.total"

[ "$failed" -eq 0 ] && echo "ok assert-council-v2"
exit "$failed"
