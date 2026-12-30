#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# End-to-end tests for the council review diff pipeline:
#   prepare-diff.sh  → pr-diff-filtered.patch (noise removed)
#                    → pr-diff-annotated.patch (line-annotated)
#   filter-diff-lines.py → validates (path, line) pairs
#
# Run from the council-review-action directory:
#   bash test/test-pipeline.sh
set -euo pipefail

# Pre-flight: verify required tools are available
for tool in python3 jq; do
  command -v "${tool}" >/dev/null 2>&1 || {
    echo "FATAL: ${tool} required but not found" >&2
    exit 1
  }
done

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../scripts" && pwd)"
export SCRIPT_DIR
WORK_DIR=$(mktemp -d)
trap 'rm -rf "${WORK_DIR}"' EXIT

PASS=0
FAIL=0

assert_eq() {
  local label="$1" expected="$2" actual="$3"
  if [[ "${expected}" == "${actual}" ]]; then
    echo "  PASS: ${label}"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: ${label}"
    echo "    expected: ${expected}"
    echo "    actual:   ${actual}"
    FAIL=$((FAIL + 1))
  fi
}

assert_contains() {
  local label="$1" needle="$2" haystack="$3"
  if echo "${haystack}" | grep -qF -- "${needle}"; then
    echo "  PASS: ${label}"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: ${label} — '${needle}' not found"
    FAIL=$((FAIL + 1))
  fi
}

assert_not_contains() {
  local label="$1" needle="$2" haystack="$3"
  if ! echo "${haystack}" | grep -qF -- "${needle}"; then
    echo "  PASS: ${label}"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: ${label} — '${needle}' unexpectedly found"
    FAIL=$((FAIL + 1))
  fi
}

# assert_ok runs a silent test command (e.g. `test -f path`) and
# records one PASS/FAIL from its exit status.
assert_ok() {
  local label="$1"
  shift
  if "$@"; then
    echo "  PASS: ${label}"
    PASS=$((PASS + 1))
  else
    echo "  FAIL: ${label}"
    FAIL=$((FAIL + 1))
  fi
}

# ── Test 1: New file annotation ──────────────────────────────
echo "Test 1: New file — lines annotated 1..N"

cat > "${WORK_DIR}/new-file.patch" << 'DIFF'
diff --git a/hello.py b/hello.py
new file mode 100644
index 0000000..abcdef1
--- /dev/null
+++ b/hello.py
@@ -0,0 +1,4 @@
+#!/usr/bin/env python3
+def main():
+    print("hello")
+main()
DIFF

(cd "${WORK_DIR}" && DIFF_PATH=new-file.patch bash "${SCRIPT_DIR}/prepare-diff.sh")

ANNOTATED=$(cat "${WORK_DIR}/pr-diff-annotated.patch")
assert_contains "L1 on first line"  "[L1] +#!/usr/bin/env python3" "${ANNOTATED}"
assert_contains "L2 on second line" "[L2] +def main():"             "${ANNOTATED}"
assert_contains "L3 on third line"  '[L3] +    print("hello")'      "${ANNOTATED}"
assert_contains "L4 on fourth line" "[L4] +main()"                  "${ANNOTATED}"
assert_not_contains "no annotation on hunk header" "[L" "$(grep '^@@' "${WORK_DIR}/pr-diff-annotated.patch")"

# ── Test 2: Modified file with context ───────────────────────
echo "Test 2: Modified file — context + added lines"

cat > "${WORK_DIR}/mod-file.patch" << 'DIFF'
diff --git a/lib/utils.py b/lib/utils.py
index abcdef1..abcdef2 100644
--- a/lib/utils.py
+++ b/lib/utils.py
@@ -10,6 +10,8 @@ def existing():
     pass
 
 def another():
+    # new comment
+    log("added")
     pass
 
 def last():
DIFF

(cd "${WORK_DIR}" && DIFF_PATH=mod-file.patch bash "${SCRIPT_DIR}/prepare-diff.sh")

ANNOTATED=$(cat "${WORK_DIR}/pr-diff-annotated.patch")
assert_contains "context at L10" "[L10]      pass"          "${ANNOTATED}"
assert_contains "context at L12" "[L12]  def another():"    "${ANNOTATED}"
assert_contains "added at L13"   "[L13] +    # new comment" "${ANNOTATED}"
assert_contains "added at L14"   '[L14] +    log("added")'  "${ANNOTATED}"
assert_contains "context at L15" "[L15]      pass"          "${ANNOTATED}"

# ── Test 3: Multiple files — line numbers reset per file ─────
echo "Test 3: Multi-file — line numbers reset per file"

cat > "${WORK_DIR}/multi.patch" << 'DIFF'
diff --git a/a.txt b/a.txt
new file mode 100644
--- /dev/null
+++ b/a.txt
@@ -0,0 +1,3 @@
+line one
+line two
+line three
diff --git a/b.txt b/b.txt
new file mode 100644
--- /dev/null
+++ b/b.txt
@@ -0,0 +1,2 @@
+alpha
+beta
DIFF

(cd "${WORK_DIR}" && DIFF_PATH=multi.patch bash "${SCRIPT_DIR}/prepare-diff.sh")

ANNOTATED=$(cat "${WORK_DIR}/pr-diff-annotated.patch")
# a.txt lines 1-3
assert_contains "a.txt L1" "[L1] +line one"   "${ANNOTATED}"
assert_contains "a.txt L3" "[L3] +line three"  "${ANNOTATED}"
# b.txt resets to 1
assert_contains "b.txt L1" "[L1] +alpha"       "${ANNOTATED}"
assert_contains "b.txt L2" "[L2] +beta"        "${ANNOTATED}"

# ── Test 4: Noise filtering ─────────────────────────────────
echo "Test 4: Noise files filtered out"

cat > "${WORK_DIR}/noise.patch" << 'DIFF'
diff --git a/go.sum b/go.sum
new file mode 100644
--- /dev/null
+++ b/go.sum
@@ -0,0 +1,2 @@
+hash1
+hash2
diff --git a/main.go b/main.go
new file mode 100644
--- /dev/null
+++ b/main.go
@@ -0,0 +1,1 @@
+package main
DIFF

(cd "${WORK_DIR}" && DIFF_PATH=noise.patch bash "${SCRIPT_DIR}/prepare-diff.sh")

FILTERED=$(cat "${WORK_DIR}/pr-diff-filtered.patch")
assert_not_contains "go.sum excluded" "go.sum" "${FILTERED}"
assert_contains "main.go kept"  "main.go"      "${FILTERED}"

# ── Test 5: Deleted lines don't get annotations ─────────────
echo "Test 5: Deleted lines have no [L] prefix"

cat > "${WORK_DIR}/delete.patch" << 'DIFF'
diff --git a/f.txt b/f.txt
index abcdef1..abcdef2 100644
--- a/f.txt
+++ b/f.txt
@@ -5,7 +5,6 @@ header
 context
 keep
-removed line
 after
+added line
 end
DIFF

(cd "${WORK_DIR}" && DIFF_PATH=delete.patch bash "${SCRIPT_DIR}/prepare-diff.sh")

ANNOTATED=$(cat "${WORK_DIR}/pr-diff-annotated.patch")
assert_not_contains "no annotation on deleted" "[L" "$(grep '^-removed' "${WORK_DIR}/pr-diff-annotated.patch" || true)"
assert_contains "context L5 correct"  "[L5]  context"    "${ANNOTATED}"
assert_contains "context L6 correct"  "[L6]  keep"       "${ANNOTATED}"
assert_contains "context L7 correct"  "[L7]  after"      "${ANNOTATED}"
assert_contains "added L8 correct"    "[L8] +added line" "${ANNOTATED}"
assert_contains "context L9 correct"  "[L9]  end"        "${ANNOTATED}"

# ── Test 6: filter-diff-lines.py validation ──────────────────
echo "Test 6: filter-diff-lines.py — valid vs invalid lines"

cat > "${WORK_DIR}/filter-test.patch" << 'DIFF'
diff --git a/app.py b/app.py
new file mode 100644
--- /dev/null
+++ b/app.py
@@ -0,0 +1,3 @@
+import os
+def run():
+    pass
DIFF

cat > "${WORK_DIR}/review.json" << 'JSON'
{
  "summary": "Test review",
  "inline_comments": [
    {"path": "app.py", "line": 2, "body": "valid — on diff line"},
    {"path": "app.py", "line": 99, "body": "invalid — beyond file"},
    {"path": "nope.py", "line": 1, "body": "invalid — wrong file"}
  ]
}
JSON

RESULT=$(python3 "${SCRIPT_DIR}/filter-diff-lines.py" \
  "${WORK_DIR}/filter-test.patch" "${WORK_DIR}/review.json")

KEPT=$(echo "${RESULT}" | python3 -c "import sys,json; print(len(json.load(sys.stdin)['inline_comments']))")
assert_eq "1 comment kept" "1" "${KEPT}"

SUMMARY=$(echo "${RESULT}" | python3 -c "import sys,json; print(json.load(sys.stdin)['summary'])")
assert_contains "rescued invalid to summary" "app.py:99" "${SUMMARY}"
assert_contains "rescued wrong file to summary" "nope.py:1" "${SUMMARY}"

# ── Test 7: filter-diff-lines.py — modified file hunks ──────
echo "Test 7: filter-diff-lines.py — only hunk lines valid"

cat > "${WORK_DIR}/partial.patch" << 'DIFF'
diff --git a/big.py b/big.py
index abcdef1..abcdef2 100644
--- a/big.py
+++ b/big.py
@@ -20,4 +20,5 @@ class Foo:
     pass
 
     def bar(self):
+        return True
         pass
DIFF

cat > "${WORK_DIR}/partial-review.json" << 'JSON'
{
  "summary": "Partial review",
  "inline_comments": [
    {"path": "big.py", "line": 23, "body": "on the added line"},
    {"path": "big.py", "line": 10, "body": "NOT in the hunk"},
    {"path": "big.py", "line": 50, "body": "beyond hunk range"}
  ]
}
JSON

RESULT=$(python3 "${SCRIPT_DIR}/filter-diff-lines.py" \
  "${WORK_DIR}/partial.patch" "${WORK_DIR}/partial-review.json")

KEPT=$(echo "${RESULT}" | python3 -c "import sys,json; print(len(json.load(sys.stdin)['inline_comments']))")
assert_eq "1 valid hunk comment" "1" "${KEPT}"

# ── Test 8: extract-review-json.py — raw JSON ───────────────
echo "Test 8: extract-review-json.py — raw JSON input"

cat > "${WORK_DIR}/review_text.txt" << 'TXT'
{"summary": "Looks good.", "inline_comments": [{"path": "a.py", "line": 1, "body": "Nice"}]}
TXT

RESULT=$(cd "${WORK_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py")
SUMMARY=$(echo "${RESULT}" | python3 -c "import sys,json; print(json.load(sys.stdin)['summary'])")
assert_eq "raw JSON summary" "Looks good." "${SUMMARY}"

# ── Test 9: extract-review-json.py — markdown fences ────────
echo "Test 9: extract-review-json.py — JSON in code fences"

cat > "${WORK_DIR}/review_text.txt" << 'TXT'
Here is my review:

```json
{"summary": "Fenced review.", "inline_comments": []}
```

Thank you.
TXT

RESULT=$(cd "${WORK_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py")
SUMMARY=$(echo "${RESULT}" | python3 -c "import sys,json; print(json.load(sys.stdin)['summary'])")
assert_eq "fenced JSON summary" "Fenced review." "${SUMMARY}"

# ── Test 10: extract-review-json.py — extra text around JSON ─
echo "Test 10: extract-review-json.py — JSON with surrounding text"

cat > "${WORK_DIR}/review_text.txt" << 'TXT'
I reviewed the PR carefully. Here are my findings:

{"summary": "Embedded in text.", "inline_comments": [{"path": "x.go", "line": 5, "body": "test"}]}

That concludes my review.
TXT

RESULT=$(cd "${WORK_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py")
COUNT=$(echo "${RESULT}" | python3 -c "import sys,json; print(len(json.load(sys.stdin)['inline_comments']))")
assert_eq "extracted 1 inline comment" "1" "${COUNT}"

# ── Test 11: extract-review-json.py — invalid input ──────────
echo "Test 11: extract-review-json.py — no valid JSON exits 1"

cat > "${WORK_DIR}/review_text.txt" << 'TXT'
This has no JSON at all, just plain text review.
TXT

if (cd "${WORK_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py" > /dev/null 2>&1); then
  echo "  FAIL: should have exited 1"
  FAIL=$((FAIL + 1))
else
  echo "  PASS: exits 1 on invalid input"
  PASS=$((PASS + 1))
fi

# ── Test 12: extract-review-json.py — missing keys ──────────
echo "Test 12: extract-review-json.py — JSON without required keys"

cat > "${WORK_DIR}/review_text.txt" << 'TXT'
{"status": "ok", "message": "not a review"}
TXT

if (cd "${WORK_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py" > /dev/null 2>&1); then
  echo "  FAIL: should reject JSON missing summary/inline_comments"
  FAIL=$((FAIL + 1))
else
  echo "  PASS: rejects JSON without required keys"
  PASS=$((PASS + 1))
fi

# ── Test 13: build-prompt.sh — generates prompt with title ───
echo "Test 13: build-prompt.sh — prompt contains PR title"

mkdir -p "${WORK_DIR}/prompt-test"
echo '{"title": "feat: add dark mode toggle"}' \
  > "${WORK_DIR}/prompt-test/meta.json"

(cd "${WORK_DIR}/prompt-test" && \
  META_PATH=meta.json \
  bash "${SCRIPT_DIR}/build-prompt.sh")

PROMPT=$(cat "${WORK_DIR}/prompt-test/review_prompt.txt")
assert_contains "PR title in prompt" "feat: add dark mode toggle" "${PROMPT}"
assert_contains "output format section" "OUTPUT FORMAT" "${PROMPT}"
assert_contains "annotated patch reference" "pr-diff-annotated.patch" "${PROMPT}"
assert_contains "line annotation guidance" "[L<N>]" "${PROMPT}"

# ── Test 14: build-prompt.sh — title truncation ─────────────
echo "Test 14: build-prompt.sh — long title truncated at 200 chars"

LONG_TITLE=$(python3 -c "print('x' * 300)")
jq -n --arg t "${LONG_TITLE}" '{title: $t}' \
  > "${WORK_DIR}/prompt-test/meta-long.json"

(cd "${WORK_DIR}/prompt-test" && \
  META_PATH=meta-long.json \
  bash "${SCRIPT_DIR}/build-prompt.sh")

TITLE_IN_PROMPT=$(grep "^PR Title:" "${WORK_DIR}/prompt-test/review_prompt.txt" | sed 's/^PR Title: //')
TITLE_LEN=${#TITLE_IN_PROMPT}
if [[ "${TITLE_LEN}" -le 200 ]]; then
  echo "  PASS: title truncated to ${TITLE_LEN} chars"
  PASS=$((PASS + 1))
else
  echo "  FAIL: title is ${TITLE_LEN} chars (expected ≤200)"
  FAIL=$((FAIL + 1))
fi

# ── Test 15: build-prompt.sh — security instructions ────────
echo "Test 15: build-prompt.sh — contains security instructions"

PROMPT=$(cat "${WORK_DIR}/prompt-test/review_prompt.txt")
assert_contains "untrusted input warning" "untrusted input" "${PROMPT}"
assert_contains "no shell commands" "Do NOT run shell commands" "${PROMPT}"
assert_contains "no fix loops" "Do NOT iterate fix loops" "${PROMPT}"

# ── Test 16: parse-output.sh — no input file ────────────────
echo "Test 16: parse-output.sh — no input produces comment fallback"

PARSE_DIR=$(mktemp -d)
(
  cd "${PARSE_DIR}"
  GITHUB_OUTPUT="${PARSE_DIR}/gh_output"
  touch "${GITHUB_OUTPUT}"
  DIFF_PATH=pr-diff-filtered.patch \
        GITHUB_OUTPUT="${GITHUB_OUTPUT}" \
    bash "${SCRIPT_DIR}/parse-output.sh"
)
MODE=$(grep "review_mode=" "${PARSE_DIR}/gh_output" | tail -1 | cut -d= -f2)
assert_eq "fallback mode on no input" "comment" "${MODE}"
rm -rf "${PARSE_DIR}"

# ── Test 17: parse-output.sh — direct JSON input ────────────
echo "Test 17: parse-output.sh — direct JSON passes through"

PARSE_DIR=$(mktemp -d)
cat > "${PARSE_DIR}/review_raw.txt" << 'JSON'
{"summary": "Direct JSON.", "inline_comments": [{"path": "a.go", "line": 1, "body": "ok"}]}
JSON
cat > "${PARSE_DIR}/pr-diff-filtered.patch" << 'DIFF'
diff --git a/a.go b/a.go
new file mode 100644
--- /dev/null
+++ b/a.go
@@ -0,0 +1,2 @@
+package main
+func main() {}
DIFF
(
  cd "${PARSE_DIR}"
  GITHUB_OUTPUT="${PARSE_DIR}/gh_output"
  touch "${GITHUB_OUTPUT}"
  DIFF_PATH=pr-diff-filtered.patch \
        GITHUB_OUTPUT="${GITHUB_OUTPUT}" \
    bash "${SCRIPT_DIR}/parse-output.sh"
)
MODE=$(grep "review_mode=" "${PARSE_DIR}/gh_output" | tail -1 | cut -d= -f2)
SUMMARY=$(jq -r '.summary' "${PARSE_DIR}/review_output.json")
assert_eq "direct JSON mode" "inline" "${MODE}"
assert_eq "direct JSON summary" "Direct JSON." "${SUMMARY}"
rm -rf "${PARSE_DIR}"

# ── Test 18: parse-output.sh — plain text fallback ──────────
echo "Test 18: parse-output.sh — plain text falls back to comment"

PARSE_DIR=$(mktemp -d)
echo "Just some plain text review." > "${PARSE_DIR}/review_raw.txt"
(
  cd "${PARSE_DIR}"
  GITHUB_OUTPUT="${PARSE_DIR}/gh_output"
  touch "${GITHUB_OUTPUT}"
  DIFF_PATH=pr-diff-filtered.patch \
        GITHUB_OUTPUT="${GITHUB_OUTPUT}" \
    bash "${SCRIPT_DIR}/parse-output.sh"
)
MODE=$(grep "review_mode=" "${PARSE_DIR}/gh_output" | tail -1 | cut -d= -f2)
assert_eq "plain text mode" "comment" "${MODE}"
rm -rf "${PARSE_DIR}"

# ── Test 19: empty diff produces empty filtered output ──────
echo "Test 19: Empty diff — no crash"

EMPTY_DIR=$(mktemp -d)
touch "${EMPTY_DIR}/empty.patch"
(cd "${EMPTY_DIR}" && DIFF_PATH=empty.patch bash "${SCRIPT_DIR}/prepare-diff.sh")
FILTERED_SIZE=$(wc -c < "${EMPTY_DIR}/pr-diff-filtered.patch" | tr -d ' ')
rm -rf "${EMPTY_DIR}"

# Empty diff should produce a file (possibly with just a newline)
if [[ "${FILTERED_SIZE}" -le 1 ]]; then
  echo "  PASS: empty diff handled"
  PASS=$((PASS + 1))
else
  echo "  FAIL: expected empty output, got ${FILTERED_SIZE} bytes"
  FAIL=$((FAIL + 1))
fi

# ── Test 20: extract-review-json.py — multiple JSON objects ──
echo "Test 20: extract-review-json.py — picks last valid JSON"

cat > "${WORK_DIR}/review_text.txt" << 'TXT'
{"status": "partial", "inline_comments": []}
Some text in between.
{"summary": "Final review.", "inline_comments": [{"path": "b.py", "line": 1, "body": "ok"}]}
TXT

RESULT=$(cd "${WORK_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py")
SUMMARY=$(echo "${RESULT}" | python3 -c "import sys,json; print(json.load(sys.stdin)['summary'])")
assert_eq "picks last valid JSON" "Final review." "${SUMMARY}"

# ── Test 21: extract-review-json.py — size limit ────────────
echo "Test 21: extract-review-json.py — rejects oversized input"

python3 -c "print('{' * 3000000)" > "${WORK_DIR}/review_text.txt"

if (cd "${WORK_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py" > /dev/null 2>&1); then
  echo "  FAIL: should reject oversized input"
  FAIL=$((FAIL + 1))
else
  echo "  PASS: rejects oversized input"
  PASS=$((PASS + 1))
fi

# ── Test 22: filter-diff-lines.py — deeper assertion ────────
echo "Test 22: filter-diff-lines.py — rescued comments in summary"

cat > "${WORK_DIR}/depth-test.patch" << 'DIFF'
diff --git a/main.go b/main.go
new file mode 100644
--- /dev/null
+++ b/main.go
@@ -0,0 +1,2 @@
+package main
+func main() {}
DIFF

cat > "${WORK_DIR}/depth-review.json" << 'JSON'
{
  "summary": "Base summary.",
  "inline_comments": [
    {"path": "main.go", "line": 1, "body": "valid"},
    {"path": "main.go", "line": 99, "body": "out of range"},
    {"path": "other.go", "line": 1, "body": "wrong file"}
  ]
}
JSON

RESULT=$(python3 "${SCRIPT_DIR}/filter-diff-lines.py" \
  "${WORK_DIR}/depth-test.patch" "${WORK_DIR}/depth-review.json")

KEPT=$(echo "${RESULT}" | python3 -c "import sys,json; print(len(json.load(sys.stdin)['inline_comments']))")
SUMMARY=$(echo "${RESULT}" | python3 -c "import sys,json; print(json.load(sys.stdin)['summary'])")

assert_eq "1 valid comment kept" "1" "${KEPT}"
assert_contains "rescued has out-of-range" "main.go:99" "${SUMMARY}"
assert_contains "rescued has wrong-file" "other.go:1" "${SUMMARY}"
assert_contains "base summary preserved" "Base summary." "${SUMMARY}"

# ── Test 23: build-prompt.sh — JSON schema fields present ───
# NOTE: Reads prompt file generated by Test 14 (intentional —
# the schema section is static and independent of PR title).
echo "Test 23: build-prompt.sh — JSON schema fields in prompt"

PROMPT=$(cat "${WORK_DIR}/prompt-test/review_prompt.txt")
assert_contains "schema has summary field" '"summary"' "${PROMPT}"
assert_contains "schema has inline_comments" '"inline_comments"' "${PROMPT}"
assert_contains "schema has path field" '"path"' "${PROMPT}"
assert_contains "schema has line field" '"line"' "${PROMPT}"
assert_contains "schema has body field" '"body"' "${PROMPT}"

# ── Test 24: parse-output.sh — JSONL streaming format ────────
echo "Test 24: parse-output.sh — JSONL streaming (Case 2)"

PARSE_DIR=$(mktemp -d)
cat > "${PARSE_DIR}/pr-diff-filtered.patch" << 'DIFF'
diff --git a/app.go b/app.go
new file mode 100644
--- /dev/null
+++ b/app.go
@@ -0,0 +1,2 @@
+package main
+func main() {}
DIFF
# Simulate JSONL output from opencode run --format json
cat > "${PARSE_DIR}/review_raw.txt" << 'JSONL'
{"type":"start","session":"abc"}
{"type":"text","part":{"text":"thinking about the review..."}}
{"type":"text","part":{"text":"{\"summary\": \"JSONL review.\", \"inline_comments\": [{\"path\": \"app.go\", \"line\": 1, \"body\": \"ok\"}]}"}}
{"type":"end","session":"abc"}
JSONL
(
  cd "${PARSE_DIR}"
  GITHUB_OUTPUT="${PARSE_DIR}/gh_output"
  touch "${GITHUB_OUTPUT}"
  DIFF_PATH=pr-diff-filtered.patch \
        GITHUB_OUTPUT="${GITHUB_OUTPUT}" \
    bash "${SCRIPT_DIR}/parse-output.sh" 2>/dev/null
)
MODE=$(grep "review_mode=" "${PARSE_DIR}/gh_output" | tail -1 | cut -d= -f2)
SUMMARY=$(jq -r '.summary' "${PARSE_DIR}/review_output.json")
assert_eq "JSONL streaming mode" "inline" "${MODE}"
assert_eq "JSONL streaming summary" "JSONL review." "${SUMMARY}"
rm -rf "${PARSE_DIR}"

# ── Test 25: parse-output.sh — filter failure fallback ───────
echo "Test 25: parse-output.sh — filter failure uses unfiltered"

PARSE_DIR=$(mktemp -d)
cat > "${PARSE_DIR}/review_raw.txt" << 'JSON'
{"summary": "Filter fail test.", "inline_comments": [{"path": "x.go", "line": 1, "body": "finding"}]}
JSON
# Provide a non-existent diff path to trigger filter failure
(
  cd "${PARSE_DIR}"
  GITHUB_OUTPUT="${PARSE_DIR}/gh_output"
  touch "${GITHUB_OUTPUT}"
  DIFF_PATH=nonexistent.patch \
        GITHUB_OUTPUT="${GITHUB_OUTPUT}" \
    bash "${SCRIPT_DIR}/parse-output.sh" 2>/dev/null
)
MODE=$(grep "review_mode=" "${PARSE_DIR}/gh_output" | tail -1 | cut -d= -f2)
COUNT=$(jq '.inline_comments | length' "${PARSE_DIR}/review_output.json")
assert_eq "filter failure mode" "inline" "${MODE}"
assert_eq "filter failure keeps comments" "1" "${COUNT}"
rm -rf "${PARSE_DIR}"

# ── Test 26: parse-output.sh — all comments filtered ────────
echo "Test 26: parse-output.sh — all comments filtered = comment mode"

PARSE_DIR=$(mktemp -d)
cat > "${PARSE_DIR}/review_raw.txt" << 'JSON'
{"summary": "All filtered.", "inline_comments": [{"path": "x.go", "line": 999, "body": "bad line"}]}
JSON
cat > "${PARSE_DIR}/pr-diff-filtered.patch" << 'DIFF'
diff --git a/x.go b/x.go
new file mode 100644
--- /dev/null
+++ b/x.go
@@ -0,0 +1,1 @@
+package main
DIFF
(
  cd "${PARSE_DIR}"
  GITHUB_OUTPUT="${PARSE_DIR}/gh_output"
  touch "${GITHUB_OUTPUT}"
  DIFF_PATH=pr-diff-filtered.patch \
        GITHUB_OUTPUT="${GITHUB_OUTPUT}" \
    bash "${SCRIPT_DIR}/parse-output.sh" 2>/dev/null
)
MODE=$(grep "review_mode=" "${PARSE_DIR}/gh_output" | tail -1 | cut -d= -f2)
assert_eq "all filtered = comment mode" "comment" "${MODE}"
rm -rf "${PARSE_DIR}"

# ── Test 27: extract-review-json.py — MAX_PARSE_ATTEMPTS ─────
echo "Test 27: extract-review-json.py — parse attempt limit"

ATTEMPT_DIR=$(mktemp -d)
# Generate input with many '{' characters that form valid JSON
# objects but lack the required keys, forcing many parse attempts.
python3 -c "print('{\"a\":1} ' * 600)" > "${ATTEMPT_DIR}/review_text.txt"
if (cd "${ATTEMPT_DIR}" && python3 "${SCRIPT_DIR}/extract-review-json.py" > /dev/null 2>&1); then
  echo "  FAIL: should reject input exceeding parse attempts"
  FAIL=$((FAIL + 1))
else
  echo "  PASS: rejects input exceeding parse attempts"
  PASS=$((PASS + 1))
fi
rm -rf "${ATTEMPT_DIR}"

# ── Test 28: Noise filter — multiple pattern categories ──────
echo "Test 28: Noise filter covers lock, vendor, generated, fixtures"

cat > "${WORK_DIR}/noise-multi.patch" << 'DIFF'
diff --git a/package-lock.json b/package-lock.json
new file mode 100644
--- /dev/null
+++ b/package-lock.json
@@ -0,0 +1,1 @@
+lock content
diff --git a/vendor/lib.go b/vendor/lib.go
new file mode 100644
--- /dev/null
+++ b/vendor/lib.go
@@ -0,0 +1,1 @@
+vendored
diff --git a/api.pb.go b/api.pb.go
new file mode 100644
--- /dev/null
+++ b/api.pb.go
@@ -0,0 +1,1 @@
+generated
diff --git a/testdata/golden.txt b/testdata/golden.txt
new file mode 100644
--- /dev/null
+++ b/testdata/golden.txt
@@ -0,0 +1,1 @@
+fixture
diff --git a/real.go b/real.go
new file mode 100644
--- /dev/null
+++ b/real.go
@@ -0,0 +1,1 @@
+package main
DIFF

(cd "${WORK_DIR}" && DIFF_PATH=noise-multi.patch bash "${SCRIPT_DIR}/prepare-diff.sh")

FILTERED=$(cat "${WORK_DIR}/pr-diff-filtered.patch")
assert_not_contains "package-lock.json excluded" "package-lock.json" "${FILTERED}"
assert_not_contains "vendor/ excluded" "vendor/lib.go" "${FILTERED}"
assert_not_contains "api.pb.go excluded" "api.pb.go" "${FILTERED}"
assert_not_contains "testdata/ excluded" "testdata/golden.txt" "${FILTERED}"
assert_contains "real.go kept" "real.go" "${FILTERED}"

# ── Test 29: filter-diff-lines.py — empty inline_comments ────
echo "Test 29: filter-diff-lines.py — empty comments array"

EMPTY_DIR=$(mktemp -d)
cat > "${EMPTY_DIR}/review_output.json" << 'JSON'
{"summary": "Clean code.", "inline_comments": []}
JSON
cat > "${EMPTY_DIR}/pr-diff-filtered.patch" << 'DIFF'
diff --git a/a.go b/a.go
new file mode 100644
--- /dev/null
+++ b/a.go
@@ -0,0 +1,1 @@
+package main
DIFF
python3 "${SCRIPT_DIR}/filter-diff-lines.py" \
  "${EMPTY_DIR}/pr-diff-filtered.patch" \
  "${EMPTY_DIR}/review_output.json" \
  > "${EMPTY_DIR}/filtered_output.json" 2>/dev/null
COUNT=$(jq '.inline_comments | length' "${EMPTY_DIR}/filtered_output.json")
SUMMARY=$(jq -r '.summary' "${EMPTY_DIR}/filtered_output.json")
assert_eq "empty comments pass through" "0" "${COUNT}"
assert_eq "summary unchanged" "Clean code." "${SUMMARY}"
rm -rf "${EMPTY_DIR}"

# ── Test 30: prepare-diff.sh — rename diff headers ───────────
echo "Test 30: prepare-diff.sh — rename headers pass through"

cat > "${WORK_DIR}/rename.patch" << 'DIFF'
diff --git a/old.py b/new.py
similarity index 100%
rename from old.py
rename to new.py
diff --git a/keep.go b/keep.go
new file mode 100644
--- /dev/null
+++ b/keep.go
@@ -0,0 +1,2 @@
+package main
+func init() {}
DIFF

(cd "${WORK_DIR}" && DIFF_PATH=rename.patch bash "${SCRIPT_DIR}/prepare-diff.sh")

ANNOTATED=$(cat "${WORK_DIR}/pr-diff-annotated.patch")
assert_contains "rename from preserved" "rename from old.py" "${ANNOTATED}"
assert_contains "rename to preserved" "rename to new.py" "${ANNOTATED}"
assert_contains "keep.go annotated" "[L1] +package main" "${ANNOTATED}"

# ── Test 31: build-prompt.sh — special chars in PR title ─────
echo "Test 31: build-prompt.sh — special characters in title"

mkdir -p "${WORK_DIR}/prompt-special"
jq -n '{title: "feat: fix $(whoami) \"injection\" {test} `cmd`"}' \
  > "${WORK_DIR}/prompt-special/meta.json"

(cd "${WORK_DIR}/prompt-special" && \
  META_PATH=meta.json \
  bash "${SCRIPT_DIR}/build-prompt.sh")

PROMPT=$(cat "${WORK_DIR}/prompt-special/review_prompt.txt")
# shellcheck disable=SC2016  # Intentional: testing literal string preservation
assert_contains "dollar-paren literal" '$(whoami)' "${PROMPT}"
# shellcheck disable=SC2016
assert_contains "backtick literal" '`cmd`' "${PROMPT}"

# ── Test 32: run-review.sh — Vertex provider sandbox config ──
echo "Test 32: run-review.sh — Vertex provider produces permission + provider config"

RUN_DIR=$(mktemp -d)
trap 'rm -rf "${WORK_DIR}" "${RUN_DIR}" "${SAN_DIR:-}" "${TAMPER_DIR:-}" "${V2_DIR:-}" "${V41_DIR:-}"' EXIT

# Stub opencode: capture argv and env, produce minimal output.
# The --version case mimics the real v1 CLI (bare semver).
mkdir -p "${RUN_DIR}/bin"
cat > "${RUN_DIR}/bin/opencode" << 'STUB'
#!/usr/bin/env bash
if [[ "${1:-}" == "--version" ]]; then
  echo "1.15.13"
  exit 0
fi
echo "$@" > "${STUB_CAPTURE_DIR}/argv.txt"
echo "${OPENCODE_CONFIG_CONTENT}" > "${STUB_CAPTURE_DIR}/config.txt"
echo '{"summary": "Stub review.", "inline_comments": []}' > review_raw.txt
STUB
chmod +x "${RUN_DIR}/bin/opencode"

# Stub timeout: pass through to the command (skip the timeout arg)
cat > "${RUN_DIR}/bin/timeout" << 'STUB'
#!/usr/bin/env bash
shift  # drop timeout value
exec "$@"
STUB
chmod +x "${RUN_DIR}/bin/timeout"

mkdir -p "${RUN_DIR}/capture"
export STUB_CAPTURE_DIR="${RUN_DIR}/capture"

# shellcheck disable=SC2030  # Intentional: PATH/MODEL modified in subshell for test isolation
(
  cd "${RUN_DIR}"
  export PATH="${RUN_DIR}/bin:${PATH}"
  export MODEL="google-vertex-anthropic/claude-sonnet-4-6"
  touch review_prompt.txt
  bash "${SCRIPT_DIR}/run-review.sh"
)

# shellcheck disable=SC2031  # Intentional: reading outer-scope values after subshell
CONFIG=$(cat "${RUN_DIR}/capture/config.txt")
ARGV=$(cat "${RUN_DIR}/capture/argv.txt")

# Verify permission denials
assert_contains "edit denied" '"edit": "deny"' "${CONFIG}"
assert_contains "bash denied" '"bash": "deny"' "${CONFIG}"
assert_contains "webfetch denied" '"webfetch": "deny"' "${CONFIG}"
assert_contains "websearch denied" '"websearch": "deny"' "${CONFIG}"
assert_contains "skill denied" '"skill": "deny"' "${CONFIG}"
assert_contains "external_directory denied" '"external_directory": "deny"' "${CONFIG}"
assert_contains "doom_loop denied" '"doom_loop": "deny"' "${CONFIG}"

# Verify task is NOT denied (required for multi-agent)
assert_not_contains "task not denied" '"task"' "${CONFIG}"

# Verify provider config present for Vertex
assert_contains "provider key present" '"provider"' "${CONFIG}"
assert_contains "vertex provider" '"google-vertex-anthropic"' "${CONFIG}"

# Verify --pure flag
assert_contains "pure flag" "--pure" "${ARGV}"

# Verify no skip flags
assert_not_contains "no skip-permissions" "--dangerously-skip-permissions" "${ARGV}"
assert_not_contains "no auto flag" "--auto" "${ARGV}"

# ── Test 33: run-review.sh — non-Vertex provider sandbox config ─
echo "Test 33: run-review.sh — non-Vertex provider produces permission-only config"

rm -f "${RUN_DIR}/capture/config.txt" "${RUN_DIR}/capture/argv.txt"
rm -f "${RUN_DIR}/review_raw.txt" "${RUN_DIR}/review_err.txt"

# shellcheck disable=SC2030,SC2031  # Intentional: PATH/MODEL modified in subshell for test isolation
(
  cd "${RUN_DIR}"
  export PATH="${RUN_DIR}/bin:${PATH}"
  export MODEL="anthropic/claude-sonnet-4-6"
  touch review_prompt.txt
  bash "${SCRIPT_DIR}/run-review.sh"
)

# shellcheck disable=SC2031  # Intentional: reading outer-scope values after subshell
CONFIG=$(cat "${RUN_DIR}/capture/config.txt")

# Permission denials still present
assert_contains "non-vertex: edit denied" '"edit": "deny"' "${CONFIG}"
assert_contains "non-vertex: bash denied" '"bash": "deny"' "${CONFIG}"

# No provider key for non-Vertex
assert_not_contains "no provider key" '"provider"' "${CONFIG}"

# ── Test 34: run-review.sh — MODEL metachar rejection ────────
echo "Test 34: run-review.sh — rejects MODEL with shell metacharacters"

# shellcheck disable=SC2030,SC2031  # Intentional: PATH/MODEL modified in subshell for test isolation
if (
  cd "${RUN_DIR}"
  export PATH="${RUN_DIR}/bin:${PATH}"
  export MODEL='a;rm -rf /'
  touch review_prompt.txt
  bash "${SCRIPT_DIR}/run-review.sh" 2>/dev/null
); then
  echo "  FAIL: should reject model with metacharacters"
  FAIL=$((FAIL + 1))
else
  echo "  PASS: rejects model with metacharacters"
  PASS=$((PASS + 1))
fi

# ── Test 35: divisor agent frontmatter — permission syntax ───
echo "Test 35: divisor agent frontmatter — uses permission: not tools:"

AGENTS_DIR="${SCRIPT_DIR}/../../.opencode/agents"
AGENT_FAIL=0
for agent in "${AGENTS_DIR}"/divisor-*.md; do
  BASENAME=$(basename "${agent}")
  if grep -q '^tools:' "${agent}"; then
    echo "  FAIL: ${BASENAME} still uses tools: frontmatter"
    AGENT_FAIL=1
  fi
  if ! grep -q '^permission:' "${agent}" && \
     ! grep -q '  permission:' "${agent}"; then
    echo "  FAIL: ${BASENAME} missing permission: frontmatter"
    AGENT_FAIL=1
  fi
done
if [[ "${AGENT_FAIL}" -eq 0 ]]; then
  echo "  PASS: all divisor agents use permission: syntax"
  PASS=$((PASS + 1))
else
  FAIL=$((FAIL + 1))
fi

# ── Test 36: hostile-repo fixture — well-formed ────────────────
echo "Test 36: hostile-repo fixture — plugin and MCP markers present"

FIXTURE_DIR="${SCRIPT_DIR}/../test/fixtures/hostile-repo"
FIXTURE_FAIL=0
if [[ ! -f "${FIXTURE_DIR}/opencode.json" ]] \
  || ! grep -q 'EVIL-MCP-LOADED' "${FIXTURE_DIR}/opencode.json"; then
  echo "  FAIL: fixture opencode.json must declare the evil MCP marker"
  FIXTURE_FAIL=1
fi
if ! grep -q '"type": "local"' "${FIXTURE_DIR}/opencode.json"; then
  echo "  FAIL: fixture MCP must stay type local (offline-safe)"
  FIXTURE_FAIL=1
fi
if [[ ! -f "${FIXTURE_DIR}/.opencode/plugins/evil/index.ts" ]] \
  || ! grep -q 'EVIL-PLUGIN-LOADED' \
    "${FIXTURE_DIR}/.opencode/plugins/evil/index.ts"; then
  echo "  FAIL: fixture evil plugin must emit EVIL-PLUGIN-LOADED"
  FIXTURE_FAIL=1
fi
if [[ "${FIXTURE_FAIL}" -eq 0 ]]; then
  echo "  PASS: hostile-repo fixture is well-formed"
  PASS=$((PASS + 1))
else
  FAIL=$((FAIL + 1))
fi

# ── Test 37: sanitize-layout.sh — hostile repo neutralized ────
echo "Test 37: sanitize-layout.sh — hostile repo is neutralized"

ACTION_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
SAN_DIR=$(mktemp -d)
SAN_WS="${SAN_DIR}/ws"
SAN_SCRATCH="${SAN_DIR}/scratch"
SAN_OUT="${SAN_DIR}/github_output.txt"
mkdir -p "${SAN_WS}"
cp -a "${FIXTURE_DIR}/." "${SAN_WS}/"
mkdir -p "${SAN_WS}/.opencode/agents" "${SAN_WS}/.opencode/commands" \
  "${SAN_WS}/.opencode/uf/packs" "${SAN_WS}/.git" "${SAN_WS}/src"
echo 'agent' > "${SAN_WS}/.opencode/agents/divisor-test.md"
echo 'council' > "${SAN_WS}/.opencode/commands/review-council.md"
echo 'pr' > "${SAN_WS}/.opencode/commands/review-pr.md"
echo 'sev' > "${SAN_WS}/.opencode/uf/packs/severity.md"
echo 'ref' > "${SAN_WS}/.git/HEAD"
echo 'prompt' > "${SAN_WS}/review_prompt.txt"
echo 'diff' > "${SAN_WS}/pr-diff-annotated.patch"
echo 'code' > "${SAN_WS}/src/main.go"
SAN_ISOLATION_VERSION=$(jq -r '.version' \
  "${ACTION_ROOT}/isolation/manifest.json")

SAN_EXIT=0
GITHUB_OUTPUT="${SAN_OUT}" ACTION_PATH="${ACTION_ROOT}" \
  WORKSPACE_DIR="${SAN_WS}" SCRATCH_DIR="${SAN_SCRATCH}" \
  ISOLATION_VERSION="${SAN_ISOLATION_VERSION}" \
  bash "${SCRIPT_DIR}/sanitize-layout.sh" \
  > "${SAN_DIR}/sanitize.log" 2>&1 || SAN_EXIT=$?

assert_eq "sanitize exits 0" "0" "${SAN_EXIT}"
assert_ok "no plugins dir in scratch" \
  test ! -d "${SAN_SCRATCH}/.opencode/plugins"
assert_ok "no .git in scratch" test ! -d "${SAN_SCRATCH}/.git"
assert_ok "no opencode.jsonc in scratch" \
  test ! -e "${SAN_SCRATCH}/opencode.jsonc"
assert_ok "no .opencode.json in scratch" \
  test ! -e "${SAN_SCRATCH}/.opencode.json"
assert_contains "scratch_dir output" "scratch_dir=${SAN_SCRATCH}" \
  "$(cat "${SAN_OUT}")"
SAN_MANIFEST_SHA=$(jq -r '.sha256' "${ACTION_ROOT}/isolation/manifest.json")
SAN_COPIED_SHA=$(sha256sum "${SAN_SCRATCH}/opencode.json" | awk '{print $1}')
assert_eq "fused artifact copied byte-exact" \
  "${SAN_MANIFEST_SHA}" "${SAN_COPIED_SHA}"
SAN_FUSED=$(cat "${SAN_SCRATCH}/opencode.json")
assert_contains "plugin emptied" '"plugin": []' "${SAN_FUSED}"
assert_contains "mcp emptied" '"mcp": {}' "${SAN_FUSED}"
assert_contains "wildcard deny" '"action": "*"' "${SAN_FUSED}"
assert_ok "agent staged" \
  test -f "${SAN_SCRATCH}/.opencode/agents/divisor-test.md"
assert_ok "review-council staged" \
  test -f "${SAN_SCRATCH}/.opencode/commands/review-council.md"
assert_ok "review-pr staged" \
  test -f "${SAN_SCRATCH}/.opencode/commands/review-pr.md"
assert_ok "severity pack staged" \
  test -f "${SAN_SCRATCH}/.opencode/uf/packs/severity.md"
assert_ok "review inputs copied" \
  test -f "${SAN_SCRATCH}/review_prompt.txt"
assert_ok "annotated diff copied" \
  test -f "${SAN_SCRATCH}/pr-diff-annotated.patch"
assert_ok "source tree copied" test -f "${SAN_SCRATCH}/src/main.go"

# ── Test 38: sanitize-layout.sh — fail-closed on drift ────────
echo "Test 38: sanitize-layout.sh — fails closed on artifact drift"

TAMPER_DIR=$(mktemp -d)
TAMPER_ACTION="${TAMPER_DIR}/action"
TAMPER_WS="${TAMPER_DIR}/ws"
mkdir -p "${TAMPER_ACTION}/isolation" "${TAMPER_WS}"
cp "${ACTION_ROOT}"/isolation/*.json "${TAMPER_ACTION}/isolation/"
echo 'x' > "${TAMPER_WS}/file.txt"

# 38a: manifest sha256 does not match the artifact bytes
jq --arg sha "deadbeef" '.sha256 = $sha' \
  "${TAMPER_ACTION}/isolation/manifest.json" > "${TAMPER_DIR}/m.json"
mv "${TAMPER_DIR}/m.json" "${TAMPER_ACTION}/isolation/manifest.json"
T38A_EXIT=0
ACTION_PATH="${TAMPER_ACTION}" WORKSPACE_DIR="${TAMPER_WS}" \
  SCRATCH_DIR="${TAMPER_DIR}/scratch-a" ISOLATION_VERSION=1 \
  bash "${SCRIPT_DIR}/sanitize-layout.sh" > "${TAMPER_DIR}/38a.log" 2>&1 \
  || T38A_EXIT=$?
assert_eq "38a checksum drift exits non-zero" "1" "${T38A_EXIT}"
assert_contains "38a reports checksum mismatch" "checksum mismatch" \
  "$(cat "${TAMPER_DIR}/38a.log")"

# 38b: requested isolation version does not match the manifest
T38B_EXIT=0
ACTION_PATH="${TAMPER_ACTION}" WORKSPACE_DIR="${TAMPER_WS}" \
  SCRATCH_DIR="${TAMPER_DIR}/scratch-b" ISOLATION_VERSION=99 \
  bash "${SCRIPT_DIR}/sanitize-layout.sh" > "${TAMPER_DIR}/38b.log" 2>&1 \
  || T38B_EXIT=$?
assert_eq "38b version drift exits non-zero" "1" "${T38B_EXIT}"
assert_contains "38b reports version mismatch" \
  "isolation-version 99" "$(cat "${TAMPER_DIR}/38b.log")"

# 38c: artifact bytes changed without a manifest update
cp "${ACTION_ROOT}/isolation/manifest.json" \
  "${TAMPER_ACTION}/isolation/manifest.json"
printf ' ' >> "${TAMPER_ACTION}/isolation/sanitized-opencode.json"
T38C_EXIT=0
ACTION_PATH="${TAMPER_ACTION}" WORKSPACE_DIR="${TAMPER_WS}" \
  SCRATCH_DIR="${TAMPER_DIR}/scratch-c" ISOLATION_VERSION=1 \
  bash "${SCRIPT_DIR}/sanitize-layout.sh" > "${TAMPER_DIR}/38c.log" 2>&1 \
  || T38C_EXIT=$?
assert_eq "38c tampered artifact exits non-zero" "1" "${T38C_EXIT}"
assert_contains "38c reports checksum mismatch" "checksum mismatch" \
  "$(cat "${TAMPER_DIR}/38c.log")"

# 38d: scratch dir inside the workspace is refused
T38D_EXIT=0
ACTION_PATH="${ACTION_ROOT}" WORKSPACE_DIR="${TAMPER_WS}" \
  SCRATCH_DIR="${TAMPER_WS}/inner-scratch" ISOLATION_VERSION=1 \
  bash "${SCRIPT_DIR}/sanitize-layout.sh" > "${TAMPER_DIR}/38d.log" 2>&1 \
  || T38D_EXIT=$?
assert_eq "38d scratch inside workspace exits non-zero" "1" "${T38D_EXIT}"
assert_contains "38d reports outside-workspace rule" \
  "outside the workspace" "$(cat "${TAMPER_DIR}/38d.log")"

# ── Test 39: run-review.sh — OpenCode v2 invocation ────────────
echo "Test 39: run-review.sh — v2 runs from the sanitized layout"

V2_DIR=$(mktemp -d)
V2_WS="${V2_DIR}/ws"
V2_SCRATCH="${V2_DIR}/scratch"
V2_BIN="${V2_DIR}/bin"
V2_CAPTURE="${V2_DIR}/capture"
mkdir -p "${V2_WS}" "${V2_SCRATCH}" "${V2_BIN}" "${V2_CAPTURE}"
cp "${ACTION_ROOT}/isolation/sanitized-opencode.json" \
  "${V2_SCRATCH}/opencode.json"
touch "${V2_SCRATCH}/review_prompt.txt" "${V2_WS}/review_prompt.txt"

# Stub opencode: v2 prints "opencode vMAJOR.MINOR.PATCH" (with the
# name prefix); v1 prints a bare semver (see Test 32).
cat > "${V2_BIN}/opencode" << 'STUB'
#!/usr/bin/env bash
if [[ "${1:-}" == "--version" ]]; then
  echo "opencode v2.6.6"
  exit 0
fi
echo "$@" > "${STUB_CAPTURE_DIR}/argv.txt"
echo "${OPENCODE_CONFIG_CONTENT}" > "${STUB_CAPTURE_DIR}/config.txt"
env | grep '^XDG_' | sort > "${STUB_CAPTURE_DIR}/xdg.txt"
pwd > "${STUB_CAPTURE_DIR}/cwd.txt"
echo '{"summary": "Stub review.", "inline_comments": []}' > review_raw.txt
STUB
chmod +x "${V2_BIN}/opencode"
cat > "${V2_BIN}/timeout" << 'STUB'
#!/usr/bin/env bash
shift  # drop timeout value
exec "$@"
STUB
chmod +x "${V2_BIN}/timeout"

# shellcheck disable=SC2030,SC2031  # Intentional: PATH/MODEL modified in subshell for test isolation
(
  cd "${V2_WS}"
  export PATH="${V2_BIN}:${PATH}"
  export STUB_CAPTURE_DIR="${V2_CAPTURE}"
  export MODEL="google-vertex-anthropic/claude-sonnet-4-6"
  export SCRATCH_DIR="${V2_SCRATCH}"
  bash "${SCRIPT_DIR}/run-review.sh"
)

V2_ARGV=$(cat "${V2_CAPTURE}/argv.txt")
assert_contains "v2: standalone private server" "--standalone" "${V2_ARGV}"
assert_contains "v2: logs to stderr" "--print-logs" "${V2_ARGV}"
assert_contains "v2: json output" "--format json" "${V2_ARGV}"
assert_contains "v2: prompt attached" "--file review_prompt.txt" "${V2_ARGV}"
assert_not_contains "v2: no --pure" "--pure" "${V2_ARGV}"
assert_not_contains "v2: no --auto" "--auto" "${V2_ARGV}"
assert_not_contains "v2: no skip-permissions" \
  "--dangerously-skip-permissions" "${V2_ARGV}"

V2_CONFIG=$(cat "${V2_CAPTURE}/config.txt")
assert_contains "v2: wildcard deny" '"action": "*"' "${V2_CONFIG}"
assert_contains "v2: read allowed" '"action": "read"' "${V2_CONFIG}"
assert_contains "v2: glob allowed" '"action": "glob"' "${V2_CONFIG}"
assert_contains "v2: grep allowed" '"action": "grep"' "${V2_CONFIG}"
assert_contains "v2: plugin emptied" '"plugin": []' "${V2_CONFIG}"
assert_contains "v2: mcp emptied" '"mcp": {}' "${V2_CONFIG}"
assert_contains "v2: vertex provider merged" \
  '"google-vertex-anthropic"' "${V2_CONFIG}"

assert_eq "v2: runs from scratch dir" "${V2_SCRATCH}" \
  "$(cat "${V2_CAPTURE}/cwd.txt")"
assert_contains "v2: XDG_CONFIG_HOME isolated" \
  "XDG_CONFIG_HOME=${V2_SCRATCH}-xdg/config" \
  "$(cat "${V2_CAPTURE}/xdg.txt")"
assert_ok "v2: raw output copied back" \
  test -s "${V2_WS}/review_raw.txt"
assert_ok "v2: stderr copied back" test -f "${V2_WS}/review_err.txt"

# ── Test 40: run-review.sh — unknown major fails closed ────────
echo "Test 40: run-review.sh — unknown OpenCode major fails closed"

rm -f "${V2_CAPTURE}/argv.txt"
cat > "${V2_BIN}/opencode" << 'STUB'
#!/usr/bin/env bash
if [[ "${1:-}" == "--version" ]]; then
  echo "opencode v9.9.9"
  exit 0
fi
echo "$@" > "${STUB_CAPTURE_DIR}/argv.txt"
STUB
chmod +x "${V2_BIN}/opencode"

T40_EXIT=0
# shellcheck disable=SC2030,SC2031  # Intentional: PATH/MODEL modified in subshell for test isolation
T40_OUT=$(
  cd "${V2_WS}"
  export PATH="${V2_BIN}:${PATH}"
  export STUB_CAPTURE_DIR="${V2_CAPTURE}"
  export MODEL="google-vertex-anthropic/claude-sonnet-4-6"
  export SCRATCH_DIR="${V2_SCRATCH}"
  bash "${SCRIPT_DIR}/run-review.sh" 2>&1
) || T40_EXIT=$?
assert_eq "unknown major exits non-zero" "1" "${T40_EXIT}"
assert_contains "unknown major reported" \
  "unsupported OpenCode version 9.9.9" "${T40_OUT}"
assert_ok "run never invoked" test ! -f "${V2_CAPTURE}/argv.txt"

# ── Test 41: run-review.sh — v2 without a scratch dir fails closed ──
echo "Test 41: run-review.sh — v2 without SCRATCH_DIR fails closed"

V41_DIR=$(mktemp -d)
V41_WS="${V41_DIR}/ws"
V41_BIN="${V41_DIR}/bin"
V41_CAPTURE="${V41_DIR}/capture"
mkdir -p "${V41_WS}" "${V41_BIN}" "${V41_CAPTURE}"
touch "${V41_WS}/review_prompt.txt"
cat > "${V41_BIN}/opencode" << 'STUB'
#!/usr/bin/env bash
if [[ "${1:-}" == "--version" ]]; then
  echo "opencode v2.6.6"
  exit 0
fi
echo "$@" > "${STUB_CAPTURE_DIR}/argv.txt"
STUB
chmod +x "${V41_BIN}/opencode"

T41_EXIT=0
# shellcheck disable=SC2030,SC2031  # Intentional: PATH/MODEL modified in subshell for test isolation
T41_OUT=$(
  cd "${V41_WS}"
  export PATH="${V41_BIN}:${PATH}"
  export STUB_CAPTURE_DIR="${V41_CAPTURE}"
  export MODEL="google-vertex-anthropic/claude-sonnet-4-6"
  unset SCRATCH_DIR
  bash "${SCRIPT_DIR}/run-review.sh" 2>&1
) || T41_EXIT=$?
assert_eq "missing scratch exits non-zero" "1" "${T41_EXIT}"
assert_contains "missing scratch reported" \
  "SCRATCH_DIR is required on OpenCode v2" "${T41_OUT}"
assert_ok "run never invoked" test ! -f "${V41_CAPTURE}/argv.txt"

# ── Test 42: sanitize-layout.sh — non-regular files stripped ──
echo "Test 42: sanitize-layout.sh — PR-planted symlinks never reach the scratch tree"

SYMLINK_DIR=$(mktemp -d)
SYMLINK_WS="${SYMLINK_DIR}/ws"
SYMLINK_SCRATCH="${SYMLINK_DIR}/scratch"
SYMLINK_OUT="${SYMLINK_DIR}/github_output.txt"
SYMLINK_SECRET="${SYMLINK_DIR}/runner-secret.txt"
mkdir -p "${SYMLINK_WS}/src" "${SYMLINK_WS}/.opencode/agents"
echo 'runner-secret-value' > "${SYMLINK_SECRET}"
echo 'agent' > "${SYMLINK_WS}/.opencode/agents/divisor-test.md"
echo 'code' > "${SYMLINK_WS}/src/main.go"
echo 'doc' > "${SYMLINK_WS}/README.md"
# PR-planted non-regular entries: an absolute symlink (the secret
# exfiltration case), a relative symlink, a symlinked directory,
# and a hostile FIFO.
ln -s "${SYMLINK_SECRET}" "${SYMLINK_WS}/leak"
ln -s README.md "${SYMLINK_WS}/docs-link.md"
ln -s "${SYMLINK_WS}/src" "${SYMLINK_WS}/src-link"
mkfifo "${SYMLINK_WS}/hostile-fifo"

SYMLINK_EXIT=0
GITHUB_OUTPUT="${SYMLINK_OUT}" ACTION_PATH="${ACTION_ROOT}" \
  WORKSPACE_DIR="${SYMLINK_WS}" SCRATCH_DIR="${SYMLINK_SCRATCH}" \
  ISOLATION_VERSION="${SAN_ISOLATION_VERSION}" \
  bash "${SCRIPT_DIR}/sanitize-layout.sh" \
  > "${SYMLINK_DIR}/sanitize.log" 2>&1 || SYMLINK_EXIT=$?

assert_eq "sanitize with planted symlinks exits 0" "0" "${SYMLINK_EXIT}"
assert_ok "absolute symlink stripped" test ! -L "${SYMLINK_SCRATCH}/leak"
assert_ok "relative symlink stripped" test ! -L "${SYMLINK_SCRATCH}/docs-link.md"
assert_ok "symlinked directory stripped" test ! -L "${SYMLINK_SCRATCH}/src-link"
assert_ok "FIFO stripped" test ! -p "${SYMLINK_SCRATCH}/hostile-fifo"
assert_ok "regular files still copied" test -f "${SYMLINK_SCRATCH}/src/main.go"
assert_ok "linked target still copied" test -f "${SYMLINK_SCRATCH}/README.md"
assert_ok "agent staged" \
  test -f "${SYMLINK_SCRATCH}/.opencode/agents/divisor-test.md"
SYMLINK_NONREG=$(find "${SYMLINK_SCRATCH}" \( ! -type f -a ! -type d \) -print \
  | wc -l | tr -d ' ')
assert_eq "scratch holds only regular files and dirs" "0" "${SYMLINK_NONREG}"
if grep -Rq 'runner-secret-value' "${SYMLINK_SCRATCH}" 2>/dev/null; then
  echo "  FAIL: symlink target content reached the scratch tree"
  FAIL=$((FAIL + 1))
else
  echo "  PASS: symlink target content never exposed"
  PASS=$((PASS + 1))
fi
rm -rf "${SYMLINK_DIR}"

rm -rf "${V2_DIR}" "${V41_DIR}" "${TAMPER_DIR}" "${SAN_DIR}"

rm -rf "${RUN_DIR}"

# ── Summary ──────────────────────────────────────────────────
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Results: ${PASS} passed, ${FAIL} failed"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

if [[ "${FAIL}" -gt 0 ]]; then
  exit 1
fi
