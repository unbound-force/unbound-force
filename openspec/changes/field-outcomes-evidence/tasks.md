## 1. Evidence core

- [x] 1.1 Add the `evidence` row object and make `Merge` prefer a
  row with evidence (design D1)
- [x] 1.2 Match findings to root review comments, then to the
  summary review of their head (design D2)
- [x] 1.3 Classify first replies and check `addressed` commits
  against the PR's commits (design D3)
- [x] 1.4 Parse compare patches and compute the diff signal
  (design D4)

## 2. Lookups and CLI

- [x] 2.1 REST lookups through `gh api` for PR, comments, commits,
  reviews and compare, with rate-limit detection (design D6)
- [x] 2.2 On-disk cache keyed by repo, PR and heads; reuse closed
  PRs' answers (design D6)
- [x] 2.3 `collect -evidence`, `-evidence-cache` and repeatable
  `-council-login` flags; no calls without `-evidence` (design
  D6, D7)

## 3. Report

- [x] 3.1 Evidence section: validation counts against triaged
  outcomes (design D5)
- [x] 3.2 Inferred section for untriaged and unmatched findings;
  rates unchanged

## 4. Tests and docs

- [x] 4.1 Fixture REST answers under `testdata/evidence/`; tests
  for every scenario in the spec; coverage gate
- [x] 4.2 CHANGELOG and AGENTS.md (Field outcomes bullet)

## 5. Rebased PRs

- [x] 5.1 Match an addressed reply's commit to a PR commit with
  the same message when a rebase rewrote its SHA; cache the
  commit lookup; refetch closed PRs cached without messages
  (design D3)
