## 1. Shipped files

- [ ] 1.1 Add the manifest type, the embedded `shipped/` directory and
  its validating loader (design D1)
- [ ] 1.2 Add `make ship-spec-files` on top of the existing staging
  and checks (design D7)
- [ ] 1.3 Generate the files for Speckit 1.5.1 and OpenSpec 1.14.1 and
  review the diff
- [ ] 1.4 Add the offline manifest, instructions and rule tests
  (design D8)

## 2. Init

- [ ] 2.1 Add `source` and `revision` to the lock (design D5)
- [ ] 2.2 Choose between shipped files and the model run, and print
  the versions before a model run (design D2)
- [ ] 2.3 Add the source and revision triggers, and keep files from a
  newer revision (design D3)
- [ ] 2.4 Install shipped files with the existing rollback and edit
  protection (design D4)
- [ ] 2.5 Add `--strict`, checked before scaffolding (design D6)

## 3. Setup, doctor and CI

- [ ] 3.1 [P] Install the supported versions in `uf setup` and report
  others (design D9)
- [ ] 3.2 [P] Add the doctor results (design D10)
- [ ] 3.3 [P] Add `make check-shipped` and its CI job, and add the job
  to the `needs` of `CI OK` (design D8)

## 4. Verify

- [ ] 4.1 Test every row of the tables in design D2 and D10, and that
  the shipped path never calls OpenCode
- [ ] 4.2 Test corrupt manifests, paths outside the repo, unreadable
  versions and each flag refused with `--strict`
- [ ] 4.3 Run `make check` and the Gaze thresholds from CI
- [ ] 4.4 On copies of two real repos, confirm identical locked files
  and record how long `uf init` takes
- [ ] 4.5 On one copy, confirm the fallback with another Speckit
  version, and that `--strict` refuses it
- [ ] 4.6 Update `docs/`, `CHANGELOG.md` and `AGENTS.md`, including
  the upgrade steps and rollout order
- [ ] 4.7 Confirm constitution alignment as stated in `proposal.md`
