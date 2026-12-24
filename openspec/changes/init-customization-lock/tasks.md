## 1. Lock and checks

- [x] 1.1 Add the lock file: read, validate, write (design D3)
- [x] 1.2 Add the rule table and the result checks (design D4)
- [x] 1.3 Add the status shared by `uf init` and `uf doctor`

## 2. Refresh

- [x] 2.1 Generate and customize in staging (design D1, D7)
- [x] 2.2 Copy into the repo with rollback, lock last (design D2)
- [x] 2.3 Stop `--force` from running `specify` and `openspec` in
  the repo
- [x] 2.4 Run the refresh from `uf init`; add `--accept` (design D5,
  D6)
- [x] 2.5 Add the headless rules to `/uf.init` and its scaffold copy

## 3. Doctor

- [x] 3.1 Add the `Customizations` group (design D8)

## 4. Verify

- [x] 4.1 Test with a fake runner: good, incomplete and wrong output
- [x] 4.2 Run `make check` and the Gaze thresholds from CI
- [x] 4.3 Run it once on a copy of a real repo with a real model
- [x] 4.4 Update `docs/`, `CHANGELOG.md` and `AGENTS.md`
- [x] 4.5 Confirm constitution alignment as stated in `proposal.md`
