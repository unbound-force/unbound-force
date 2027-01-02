## 1. Ref resolution

- [x] 1.1 Add `parseObjectName` and `gitEnv` to
  `internal/refs/lookup.go`, with table tests in
  `internal/refs/lookup_test.go` (RR-FR-002, RR-FR-004)
- [x] 1.2 Add `refs.Lookup` to `internal/refs/lookup.go` using
  argv-form git with `--end-of-options` (RR-FR-001, RR-FR-003,
  RR-FR-005)
- [x] 1.3 Test Lookup in `internal/refs/lookup_test.go` against
  temporary repositories for every scenario in
  `openspec/changes/ref-lookup/specs/ref-resolution/spec.md`
- [x] 1.4 Checkpoint: `go test -race -count=1 ./internal/refs/`

## 2. Provenance

- [x] 2.1 Change `provenance.Stamp` in
  `internal/provenance/provenance.go` to `(dir, ref) (Record,
  error)` and add `Record.Commit` (AP-FR-001, AP-FR-002)
- [x] 2.2 Test Stamp success, failure and JSON shape in
  `internal/provenance/provenance_test.go` (AP-FR-001 to
  AP-FR-003)
- [x] 2.3 Checkpoint: `go test -race -count=1 ./...`

## 3. Verification

- [x] 3.1 Run the checks in `.github/workflows/ci_local.yml`
  locally: `go vet ./...` and `go test -race -count=1 ./...`
- [x] 3.2 Verify constitution alignment against
  `openspec/changes/ref-lookup/proposal.md` (I-VI) and that no
  threshold in `coverage-gate.json` changed
- [x] 3.3 Documentation gate: `AGENTS.md` already lists
  `internal/refs` and `internal/provenance`; the change is an
  internal package change, so no documentation issue is needed
