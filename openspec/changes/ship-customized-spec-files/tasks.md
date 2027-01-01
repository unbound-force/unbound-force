## 1. Shipped files

- [x] 1.1 Add the manifest type, the embedded `shipped/` directory and
  its validating loader (design D1)
- [x] 1.2 Add `make ship-spec-files` on top of the existing staging
  and checks (design D7)
- [x] 1.3 Generate the files for Speckit 1.5.1 and OpenSpec 1.14.1 and
  review the diff
- [x] 1.4 Add the offline manifest, instructions and rule tests
  (design D8)

## 2. Init

- [x] 2.1 Add `source` and `revision` to the lock (design D5)
- [x] 2.2 Choose between shipped files and the model run, and print
  the versions before a model run (design D2)
- [x] 2.3 Add the source and revision triggers, and keep files from a
  newer revision (design D3)
- [x] 2.4 Install shipped files with the existing rollback and edit
  protection (design D4)
- [x] 2.5 Add `--strict`, checked before scaffolding (design D6)

## 3. Setup, doctor and CI

- [x] 3.1 [P] Install the supported versions in `uf setup` and report
  others (design D9)
- [x] 3.2 [P] Add the doctor results (design D10)
- [x] 3.3 [P] Add `make check-shipped` and its CI job, and add the job
  to the `needs` of `CI OK` (design D8)

## 4. Verify

- [x] 4.1 Test every row of the tables in design D2 and D10, and that
  the shipped path never calls OpenCode
- [x] 4.2 Test corrupt manifests, paths outside the repo, unreadable
  versions and each flag refused with `--strict`
- [x] 4.3 Run `make check` and the Gaze thresholds from CI (one plugin
  test fails on the author's Mac, as it does on `main`; it passes in
  CI)
- [x] 4.4 On copies of two real repos, confirm identical locked files
  and record how long `uf init` takes (gaze and website: identical,
  about 5 seconds each)
- [x] 4.5 On one copy, confirm the fallback with another Speckit
  version, and that `--strict` refuses it (gaze, with a wrapper that
  reports another version and a stand-in for the model; the real model
  ran the same code in 1.3)
- [x] 4.6 Update `docs/`, `CHANGELOG.md` and `AGENTS.md`, including
  the upgrade steps and rollout order
- [x] 4.7 Confirm constitution alignment as stated in `proposal.md`
