# Quickstart: Merge Shipped Reviewers into Review Matrix

**Branch**: `038-merge-shipped-reviewers-into-matrix` | **Spec**: [spec.md](./spec.md) | **Plan**: [plan.md](./plan.md)

## Prerequisites

- Go 1.25+, Node 22+ (`node --version` ≥22.22.2), `make`, `golangci-lint`
- Clean checkout on `038-merge-shipped-reviewers-into-matrix` (no uncommitted `--force` target drift)

## Verify scaffolding (doctor & schema)

```bash
go vet ./...
go test -race -count=1 ./internal/scaffold -run TestReviewMatrix -count=1
go test -race -count=1 ./internal/schemas -count=1
# schema contract
python3 -c "import json, jsonschema; jsonschema.Draft202012Validator(json.load(open('internal/scaffold/assets/uf/schemas/review-matrix/v3.schema.json'))).check_schema(json.load(open('internal/scaffold/assets/uf/schemas/review-matrix/v3.schema.json')))"
```

## Exercise 1 — Automatic adoption (P1)

1. In `t.TempDir()` repo, seed matrix missing `divisor-testing` in one mode (use sample below).
2. Run `uf init` (plain, no `--force`).
3. Assert `advisor[mode]` now contains `divisor-testing` in every mode and `Result.Updated` includes `uf/review-matrix.yaml` with detail naming `divisor-testing`.
4. Superseding pairs (FR-020): seed a repo whose matrix lists `divisor-gaze-testing` in `code` but lacks `divisor-testing` everywhere; plain `uf init` MUST NOT add `divisor-testing` to `code`, MUST add it to the other modes, and the report names only those.

Flat-list sample before:

```yaml
version: 3
profiles: { lightweight: {}, standard: {}, heavy: {} }
defaults: { code: standard, spec: standard, triage: standard, feedback: standard }
advisor:
  code: [divisor-adversary]
  spec: [divisor-adversary]
  triage: [divisor-adversary]
  feedback: [divisor-adversary]
runs: {}
```

## Exercise 2 — Opt-out (P1)

```yaml
disabled: [divisor-curator]              # flat: all modes
# or
disabled: { code: [divisor-curator] }    # per-mode
```

- Plain `uf init` MUST NOT re-add disabled agent for
  suppressed modes; its `updated` report names the reviewer
  as skipped-disabled for those modes (FR-016).
- Dispatch (`plan_review_dispatch` with `mode=code`) MUST
  emit `skip reason=disabled` in both normal and `--full`
  modes; `runs.code.divisor-curator` MUST still be
  suppressed; the plan output and summary counts MUST show
  the skips (FR-015).

Invalid shape (should reject before merge/dispatch):

```yaml
disabled: { code: "not-a-list" }
disabled: [unknown-agent]
```

Expected: validation error.

## Exercise 3 — Doctor advisory (P2)

Seed matrix missing `divisor-testing` with no `disabled` entry, run:

```bash
go run ./cmd/unbound-force doctor --format json | jq '.groups[] | select(.name == "Review Matrix") | .results[] | select(.severity == "warn")'
```

Advisory names `divisor-testing` + mode + suggestion `re-run
uf init` or `explicitly disable`. With `disabled:
[divisor-testing]`, no advisory. With `disabled:
[divisor-adversary]`, the security-class disabled warning is
emitted (FR-017). With `divisor-gaze-testing` listed in a
mode and `divisor-testing` missing there, no advisory for
that mode (FR-020).

## Regression fence

```bash
make check  # build + vet + golangci-lint + coverage-gate + plugin-test (94% floor) + instruction lint
make lint-instructions
```

SC-006 check: matrix with inline comments `# keep me` + custom `always`/`runs`/`limits` byte-diff before/after merge differs only by added advisor lines.
