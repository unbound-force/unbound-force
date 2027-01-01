---
tag: unbound-force
author: jay-flowers
category: gotcha
created_at: 2026-12-20T22:02:26Z
identity: unbound-force-20261220T220226-jay-flowers
tier: draft
as_of: "unbound-force@ad6f11e89cf4684c9ebe585e01879653f37736d0"
evidence:
  - "dewey:.golangci.yml"
  - "dewey:internal/schemas/types.go"
  - "session:t048-superseding-pairs"
---

In unbound-force/unbound-force, `gofmt -l internal/schemas/` is NOT empty even at a clean HEAD: `internal/schemas/types.go` ends with two trailing blank lines (present since a pre-038 chore commit), and `.golangci.yml` enables only errcheck/govet/staticcheck/ineffassign/unused/misspell — the gofmt linter is deliberately off, so CI stays green. When a task's definition of done demands "gofmt -l empty" on that package, verify the flagged files are ones the task actually touched before assuming your change broke formatting; fixing the pre-existing file on a feature branch would violate the commit-scope rule (unrelated file changes must not ride a feature PR).
