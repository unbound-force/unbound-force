#!/usr/bin/env bash
# coexistence-audit.sh — OpenCode v2 repo-write audit harness
# (specs/038-opencode-v2-coexistence-check, FR-1..FR-4)
#
# Deterministic oracle for the #798 coexistence check: snapshot a
# throwaway checkout, let v2 run against it, then diff. Runs anywhere
# bash + coreutils + git exist; no other dependencies.
#
# Usage:
#   coexistence-audit.sh snapshot <repo-dir> <baseline.tsv>
#   coexistence-audit.sh diff     <repo-dir> <baseline.tsv> <delta.tsv>
#   coexistence-audit.sh classify <delta.tsv> <classified.tsv>
#
# Baseline/delta format (TSV): sha1<TAB>size<TAB>mode<TAB>path
set -euo pipefail

die() { echo "coexistence-audit: $*" >&2; exit 1; }

cmd_snapshot() {
  local dir="$1" out="$2"
  [ -d "$dir" ] || die "repo dir not found: $dir"
  ( cd "$dir" && find . -path ./.git -prune -o -type f -print0 \
      | xargs -0 shasum \
      | python3 -c '
import sys, os, stat
for line in sys.stdin:
    sha, path = line.rstrip("\n").split(None, 1)
    path = path[2:] if path.startswith("./") else path
    st = os.stat(path)
    print(f"{sha}\t{st.st_size}\t{stat.S_IMODE(st.st_mode):o}\t{path}")' \
      | LC_ALL=C sort -t $'\t' -k4 ) > "$out"
  echo "snapshot: $(wc -l < "$out" | tr -d ' ') files -> $out"
}

cmd_diff() {
  local dir="$1" base="$2" out="$3"
  [ -f "$base" ] || die "baseline not found: $base"
  local tmp; tmp="$(mktemp -t coex-snap.XXXXXX)"
  cmd_snapshot "$dir" "$tmp" >/dev/null
  python3 - "$base" "$tmp" > "$out" <<'PY'
import sys
def load(p):
    rows = {}
    with open(p) as fh:
        for line in fh:
            sha, size, mode, path = line.rstrip("\n").split("\t", 3)
            rows[path] = (sha, size, mode)
    return rows
old, new = load(sys.argv[1]), load(sys.argv[2])
for p in sorted(new.keys() - old.keys()):
    print(f"create\t{p}\t\t{new[p][0]}")
for p in sorted(old.keys() - new.keys()):
    print(f"delete\t{p}\t{old[p][0]}\t")
for p in sorted(old.keys() & new.keys()):
    if old[p][0] != new[p][0]:
        print(f"modify\t{p}\t{old[p][0]}\t{new[p][0]}")
PY
  rm -f "$tmp"
  echo "delta: $(wc -l < "$out" | tr -d ' ') changes -> $out"
}

cmd_classify() {
  local delta="$1" out="$2"
  [ -f "$delta" ] || die "delta not found: $delta"
  # v1-relevant: anything a v1 run could read or write in the same path.
  # v2-only: v2-side artifacts with no v1 counterpart (e.g. v2 node_modules).
  python3 - "$delta" > "$out" <<'PY'
import sys, re
V1 = re.compile(r"^(\.opencode/|opencode\.json|.*lockfile.*|package-lock\.json|yarn\.lock|pnpm-lock\.yaml)")
for line in open(sys.argv[1]):
    parts = line.rstrip("\n").split("\t")
    if not parts:
        continue
    kind, path = parts[0], parts[1]
    cls = "v1-relevant" if V1.match(path[2:] if path.startswith("./") else path) else "v2-only"
    print(f"{cls}\t{line.rstrip()}")
PY
  echo "classify: $(wc -l < "$out" | tr -d ' ') deltas -> $out"
}

case "${1:-}" in
  snapshot) cmd_snapshot "${2:?}" "${3:?}" ;;
  diff)     cmd_diff "${2:?}" "${3:?}" "${4:?}" ;;
  classify) cmd_classify "${2:?}" "${3:?}" ;;
  *) die "usage: $0 snapshot <dir> <baseline.tsv> | diff <dir> <baseline.tsv> <delta.tsv> | classify <delta.tsv> <classified.tsv>" ;;
esac
