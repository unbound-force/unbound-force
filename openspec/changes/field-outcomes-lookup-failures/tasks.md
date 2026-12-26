## 1. Lookup errors

- [ ] 1.1 Add `ErrRateLimited` to `internal/fieldoutcomes`.
- [ ] 1.2 Make `ghLookup` keep gh's stderr and GraphQL
  `errors[].message`, and wrap `ErrRateLimited` for rate limits
  (design D1).

## 2. Join, merge and report

- [ ] 2.1 Add the `lookup-failed` outcome and `Row.LookupError`
  (design D2).
- [ ] 2.2 Make `Join` label failed lookups instead of returning
  an error, stop lookups after a rate limit, and return
  `LookupStats` (design D3, D4).
- [ ] 2.3 Carry `LookupStats` in `Result`; make `collect` print
  the failure count and exit 1 only when every lookup failed
  (design D4).
- [ ] 2.4 Add the report's "Issue lookups" section and keep
  `lookup-failed` out of rate denominators (design D2, D4).
- [ ] 2.5 Make `Merge` replace a `lookup-failed` row with a
  looked-up row of the same key (design D5).

## 3. Tests

- [ ] 3.1 [P] Join tests with fake lookups: rate limit part way,
  other error keeps going, failures cached.
- [ ] 3.2 [P] gh error parsing tests on recorded bodies and
  stderr.
- [ ] 3.3 [P] `collect` exit tests: partial failure exits 0 and
  writes the report; all failed exits 1 and still writes.
- [ ] 3.4 [P] Merge and report tests for `lookup-failed`.

## 4. Docs and verification

- [ ] 4.1 Record the change in `CHANGELOG.md` and the field
  outcomes convention in `AGENTS.md`.
- [ ] 4.2 Run `openspec validate field-outcomes-lookup-failures`.
- [ ] 4.3 Run `make check`.
