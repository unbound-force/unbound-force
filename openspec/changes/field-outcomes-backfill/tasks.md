## 1. Selection

- [x] 1.1 Parse the dispatch log: dispatch events to the
  dispatcher itself, in a given time zone (design D1)
- [x] 1.2 Parse run records: the dispatcher's own, auto only
  unless asked, mixed value types (design D1)
- [x] 1.3 Merge log and record runs, filter by window, resolve
  checkouts (design D1, D2)
- [x] 1.4 Match dispatch and feedback-triage artifacts to runs and
  count skips by reason (design D3)

## 2. Staging and CLI

- [x] 2.1 Stage kept artifacts and provenance files, append-only
  (design D4)
- [x] 2.2 Add `field-outcomes backfill` with the flags and summary
- [x] 2.3 Tests with fixture log and run records; coverage gate

## 3. Docs

- [x] 3.1 CHANGELOG and AGENTS.md entries
