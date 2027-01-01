---
tier: draft
compiled_at: 2026-12-20T20:16:30Z
compiled_by: dewey-distill-auto
sources:
  - dependency-governance-20261019T022428-jay-flowers
  - dependency-governance-20261019T022438-jay-flowers
  - dependency-management-20261019T022501-jay-flowers
  - dependency-governance-20261019T111053-jay-flowers
  - dependency-governance-20261019T111059-jay-flowers
  - dependency-governance-20261019T111106-jay-flowers
  - dependency-governance-20261019T111108-jay-flowers
  - dependency-management-20261019T125106-jay-flowers
  - dependency-governance-20261019T171727-jay-flowers
  - dependency-management-20261019T182352-jay-flowers
  - dependency-pins-20261019T182358-jay-flowers
  - dependency-management-20261019T211511-jay-flowers
  - dependency-management-20261019T211518-jay-flowers
  - dependency-management-20261019T211521-jay-flowers
  - artifact-provenance-20261102T052135-jay-flowers
  - issue-triage-20261102T005719-jay-flowers
  - issue-triage-20261102T005722-jay-flowers
  - issue-triage-20261102T005725-jay-flowers
  - issue-triage-20261102T052232-jay-flowers
  - opencode-v2-migration-20261102T005709-jay-flowers
  - supply-chain-20261102T024323-jay-flowers
  - supply-chain-pinning-20261102T052227-jay-flowers
  - address-feedback-20261107T170622-jay-flowers
  - asset-governance-20261106T201655-jay-flowers
  - asset-governance-20261106T211223-jay-flowers
  - asset-governance-20261106T211234-jay-flowers
  - change-records-20261110T202832-jay-flowers
  - ci-20261128T174513-jay-flowers
  - ci-cd-20261106T180910-jay-flowers
  - ci-cd-20261106T180917-jay-flowers
  - ci-cd-20261106T194040-jay-flowers
  - ci-cd-20261107T190526-jay-flowers
  - ci-cd-20261124T044459-jay-flowers
  - ci-cd-20261128T005103-jay-flowers
  - ci-supply-chain-20261126T043627-jay-flowers
  - ci-supply-chain-20261211T185321-jay-flowers
  - cli-tooling-20261106T201657-jay-flowers
  - commit-scope-20261110T212417-jay-flowers
  - content-pipeline-20261107T173331-jay-flowers
  - content-portability-20261106T144801-jay-flowers
  - convention-enforcement-20261105T143712-jay-flowers
  - convention-enforcement-20261107T184048-jay-flowers
  - convention-enforcement-20261107T195658-jay-flowers
  - dependencies-20261106T201654-jay-flowers
  - dependencies-20261106T202500-jay-flowers
  - dependencies-20261106T211220-jay-flowers
  - dependencies-20261106T211225-jay-flowers
  - dependencies-20261106T211238-jay-flowers
  - dependencies-20261109T194237-jay-flowers
  - dependencies-20261110T185012-jay-flowers
  - dependencies-20261110T195024-jay-flowers
  - dependencies-20261110T200528-jay-flowers
  - dependencies-20261110T202836-jay-flowers
  - dependencies-20261110T204333-jay-flowers
  - dependencies-20261110T212612-jay-flowers
  - dependency-governance-20261107T173754-jay-flowers
  - dependency-governance-20261107T205042-jay-flowers
  - dependency-governance-20261110T212615-jay-flowers
  - dependency-management-20261105T141957-jay-flowers
  - dependency-management-20261105T145807-jay-flowers
  - dependency-management-20261105T191452-jay-flowers
  - dependency-management-20261106T180908-jay-flowers
  - dependency-management-20261110T190800-jay-flowers
  - dependency-management-20261110T200520-jay-flowers
  - dependency-pins-20261110T200522-jay-flowers
  - governance-20261110T233200-jay-flowers
topic: dependency-governance
synthesis_model: gpt-6.2-sol
---

# Dependency Governance

## Current State (October 2026)

### The pin-update exception path

Pinned dependencies (e.g., `.opencode/package.json` plugin-suite pins, currently `@opencode-ai/plugin`
1.19.0) are triple-protected governance — AGENTS.md Gatekeeping, spec MUSTs, and the Commit Scope rule
— not convenience metadata. A pin MAY be updated only for a documented security or CI-reliability
fix, and only when all hold: verified upstream immutable target commit SHA; existing gates remain
enforced; documented rollback to the previous SHA; reproducible validation evidence; normal review
and CI approval. Pins MUST NOT become mutable tags or other name-addressed refs. The exception is
never satisfied by bundling manifest changes into an unrelated feature branch: undeclared changes
to `package.json` or `go.mod` are gatekeeping violations even when the
declared spec work is clean. Reviewers always diff a proposal's declared impact list against the
actual working-tree diff; spec review mode does not exempt dependency changes from scrutiny.

Spec-phase issues proposing a pinned dependency addition triage as VALID when they commit to documenting the rationale, verifying the target, recording a rollback path, and obtaining review and CI approval at implementation [issue-triage-20261102T005719-jay-flowers]. Deferring the exact pin to work start is compliant because the gate binds at implementation; naming an unverified version in the spec is not a substitute [issue-triage-20261102T005719-jay-flowers].

If a security fix found by a branch’s own CI scan stays on that branch, disclose it before review in the active proposal’s Impact and What Changes sections, add a task, amend any unarchived requirement enumerating the affected pins, and update the PR body; otherwise split it into its own quick-tier PR [change-records-20261110T202832-jay-flowers, commit-scope-20261110T212417-jay-flowers]. Judge “no pins changed” against the entire branch, and include the advisory, provenance, and rollback in the change record rather than relying on a separate CHANGELOG entry to disclose the fix [change-records-20261110T202832-jay-flowers, commit-scope-20261110T212417-jay-flowers]. PR #1006’s late `effect` override for GHSA-chp3-j5qr-2vfr had provenance and rollback but still left the carrying proposal, task list, and PR body silent [change-records-20261110T202832-jay-flowers, commit-scope-20261110T212417-jay-flowers].

### Lockstep record sets

A pin is a multi-record lockstep set: manifest; scaffold/embedded mirror copies
(inherited by `uf init`); the provenance records (plugin-package-provenance.json); test constants;
AGENTS.md Technology Stack; and the mandating spec requirement text. The tracked lockfile left the
set when stop-shipping-plugin-lock stopped shipping it. A bump that migrates manifest, tests, and
docs but not the
spec record archives a governance MUST contradicting the shipped pin — reconcile the spec
requirement in the same change via a MODIFIED requirement or explicit supersession. Enumeration
claims and upstream-verification lists derive from the throwaway lock the CI scan generates
(`npx -y npm@11.6.2 install --package-lock-only`): newly added transitive
packages plus major-version changes of already-present ones are the supply-chain delta, not just
visible major bumps; license claims come from that generated lock's license field so evidence
cannot contradict the records it certifies. The same lockstep rule governs value corrections
inside a
set (e.g., an engines value): enumerate every surface repeating the value — canonical manifest,
scaffold mirror, README, AGENTS.md, CHANGELOG, in-flight spec delta text, value-pinning tests —
grep the repo for the value string, diff every hit against the authoritative source (the
manifest pin, cross-checked against the generated lock's entry for the binding transitive) and
every other hit, then land all corrections in
one lockstep commit staged by explicit path. Values have no independent pin: `MirrorsMatchCanonical`
enforces only canonical/mirror byte parity, so the same wrong value in both files passes
`make check` — value and assertion must land atomically.

During issue triage, verify any claimed current pin against the live `.opencode/package.json`, the scaffold mirror `internal/scaffold/assets/opencode/package.json`, and the AGENTS.md Technology Stack [issue-triage-20261102T005719-jay-flowers, issue-triage-20261102T005722-jay-flowers]. Under D2a, the shipped scaffold manifest matches the canonical manifest minus `devDependencies` [dependencies-20261110T185012-jay-flowers, dependency-management-20261106T180908-jay-flowers]. Treat a figure checked in only one location or inherited from an older spec requirement as unverified; checking the current records keeps stale pins out of new specs and supports the verified-target condition for additions [issue-triage-20261102T005722-jay-flowers, issue-triage-20261102T005725-jay-flowers]. Issue #714 inherited `@opencode-ai/plugin` 1.4.10 from SC-FR-003, while issue #799 explicitly corrected the stale figure to 1.19.0 by citing both manifests, consistent with umbrella #797's verified facts [issue-triage-20261102T005719-jay-flowers, issue-triage-20261102T005722-jay-flowers, issue-triage-20261102T005725-jay-flowers]. An explicit correction backed by the current manifests strengthens the issue's validity [issue-triage-20261102T005719-jay-flowers].

When reviewing a MODIFIED requirement, distinguish carried-forward scenarios from new text before flagging an external repo reference: compare the “Previously” paragraph and scenarios with the live spec, then verify the referenced repo against the actual `uses:` pins [content-portability-20261106T144801-jay-flowers]. In PR #972, `complytime/org-infra` matched both the live spec verbatim and the workflow caller in `.github/workflows/ci_crapload.yml`, so the reference was not a portability finding [content-portability-20261106T144801-jay-flowers].

### Provenance gates and security overrides

A static provenance record compared only with test constants proves copy consistency, not that the record describes the live input; join it to the live manifest for declared values, and use live resolved metadata for claims such as license that a manifest pin alone cannot establish [dependency-management-20261105T191452-jay-flowers, dependency-management-20261105T145807-jay-flowers]. For a current tracked artifact, hash the actual canonical file rather than a mirror, and retain the separate expected-hash constant: the hash check proves correspondence, while the constant pins a particular known-good state and makes a bump visible in test source [dependency-governance-20261107T173754-jay-flowers, dependency-governance-20261107T205042-jay-flowers]. PR 948’s `TestPluginPackageInputs_RollbackPrerequisites` used both checks for `baseline_lock_sha256` while the lock was tracked; historical rollback hashes with no in-tree artifact can remain declarative [dependency-governance-20261107T173754-jay-flowers, dependency-governance-20261107T205042-jay-flowers].

A root pin bump does not displace a vulnerable nested copy that a direct dependency pins exactly; an npm `overrides` entry forces all resolutions to the fixed version, as with `effect` 4.0.0-beta.103 for GHSA-chp3-j5qr-2vfr [dependencies-20261110T185012-jay-flowers]. Move the canonical manifest, scaffold mirror, provenance JSON, and scaffold test expectations together, including the expected override map, upstream git head, registry `sha512` integrity, and matching `verified_at` date [dependencies-20261110T185012-jay-flowers, dependencies-20261110T200528-jay-flowers]. Check map cardinality and per-key equality for the manifest overrides and cardinality for the provenance records: checking only that each provenance entry exists in the manifest misses ungoverned additions [dependency-governance-20261110T212615-jay-flowers].

Give even a feature-branch hotfix its own CHANGELOG entry with the advisory, old and new versions, verified provenance date, validation evidence, and rollback; check for the advisory ID before concluding that provenance and tests satisfy the documentation gate [dependencies-20261110T185012-jay-flowers, dependencies-20261110T195024-jay-flowers]. Keep the adopter guide’s rollback instructions current as overrides accumulate: identify the introducing commit for each override, or tell operators to revert the commit that introduced it rather than pointing every rollback at the original PR [dependencies-20261110T204333-jay-flowers]. Record when to retire the override, since it can silently force a downgrade once the direct dependency declares a newer fixed version and an advisory scan need not flag that skew [dependencies-20261110T202836-jay-flowers]. Where `uf doctor` does not inspect overrides, the manual `npm ls` check and expected-version list must cover every security override in scope, including `uuid` 13.0.1 when the guide lists it alongside `zod` and `toml` [dependencies-20261109T194237-jay-flowers, dependencies-20261110T202836-jay-flowers]. On refresh, `uf init` replaces the target’s `overrides` block wholesale while preserving user-added dependencies and devDependencies, so a shipped override reaches hero repos on their next refresh without a separate migration [dependencies-20261110T212612-jay-flowers].

Treat `docs/osv-transitive-scan.md` as part of the same lockstep change: the manifests, provenance JSON, and scaffold expectations are machine-checked, but the runbook has no drift test [dependency-pins-20261110T200522-jay-flowers]. When adding or bumping an override, grep the runbook for every enumeration of the existing override set and update the section heading, pin table, fenced `npm ls` command, and expected-version sentence, not just the surrounding prose [dependency-management-20261110T190800-jay-flowers, dependency-pins-20261110T200522-jay-flowers]. PR #1026 updated the runbook prose and provenance wording for the `effect` 4.0.0-beta.103 override for GHSA-chp3-j5qr-2vfr, but the heading, table, command, and expected-version sentence still omitted the new override; the runbook’s only verification recipe could not confirm the fix, and `uf doctor` checked only direct pins [dependency-management-20261110T190800-jay-flowers, dependency-pins-20261110T200522-jay-flowers].

A scaffold test can make the recipe drift fail the build: parse the fenced `npm ls` command in `docs/osv-transitive-scan.md` and assert that its package list equals the keys of the `overrides` block in `.opencode/package.json` (effect, toml, uuid, and zod at the time) [dependency-management-20261110T200520-jay-flowers]. Use `TestPluginTestNpmPin_TwinsCISecurityPin` as the cross-file test precedent: it compares the Makefile’s `PLUGIN_TEST_NPM` pin with every `npx -y npm@` occurrence in `ci_security.yml` [dependency-management-20261110T200520-jay-flowers].

### Deferred determinism extractions

When a security fix must ship before its procedural prose can be extracted into a tool, document the decision to sequence Principle V ahead of Principle VI under the constitution’s conflict-resolution rule [governance-20261110T233200-jay-flowers]. File a tracked GitHub issue naming the extraction and its DE-007 seam layers: registration surface, documented output shape, and write→read round-trips [governance-20261110T233200-jay-flowers]. Link the tracker from the CHANGELOG so the change record identifies the prose as interim; mentioning a follow-up in a review thread or changelog without a tracker leaves the work unactionable and the gate debt untracked [governance-20261110T233200-jay-flowers]. Weigh downstream cost before deferring: command templates are mirrored byte-for-byte into `internal/scaffold/assets/`, so `uf init` ships the interim choreography to every hero repo [governance-20261110T233200-jay-flowers].

### Install paths after lockfile removal

Before removing a verification artifact, account separately for every assertion it supported: carry each version, integrity, or license check forward, replace it with a live check, or explicitly document its removal in the spec delta and design [dependency-management-20261105T145807-jay-flowers]. PR 957 initially carried manifest version pins forward but silently lost the MIT license check with the lock-bound assertions; a static provenance fixture did not replace that live check [dependency-management-20261105T145807-jay-flowers]. Grep Make targets, workflows, Go exec sites, and remediation strings for `npm ci` and `npm install`, and explicitly apply or scope the design’s mitigations for each path; PR 957 preserved `--ignore-scripts` on the narrow activation path but initially missed the wider `make plugin-test` install [dependency-management-20261105T141957-jay-flowers].

If the same change ignores a path and establishes that an operation must not produce it, assert absence in the producing recipe instead of relying on `git status` or the install flag alone [convention-enforcement-20261105T143712-jay-flowers]. For `make plugin-test`, put the lockfile absence assertion on its own recipe line: after `cd .opencode` in the same shell, the repo-relative check can look for `.opencode/.opencode/package-lock.json` and pass vacuously [convention-enforcement-20261105T143712-jay-flowers].

`npm install --omit=dev` still resolves the full ideal tree and only omits dev packages when writing `node_modules`; npm 10.9.9 could therefore fail activation while resolving the vitest 5 dev peer graph, even with that flag [dependency-management-20261106T180908-jay-flowers]. Ship a runtime-only scaffold manifest, preserve the target’s existing dev dependencies on refresh, and run the source repository’s full test install with the newer pinned `PLUGIN_TEST_NPM` [dependency-management-20261106T180908-jay-flowers].

### Direct imports and dependency placement

A bare import in plugin-suite code is a dependency declaration in practice: check it against the consuming manifest, even for TypeScript executed by plain Node with type stripping [cli-tooling-20261106T201657-jay-flowers, dependencies-20261106T201654-jay-flowers, dependencies-20261106T211238-jay-flowers]. The instruction linter’s `yaml` import depended on hoisting through `effect` and `vite`, so a routine upstream bump could break the Make target, preflight, and reviewer evidence commands at startup without any manifest-level review signal [dependencies-20261106T201654-jay-flowers, dependencies-20261106T211238-jay-flowers]. Declare direct imports through the pin-governance path rather than documenting the hoist in a comment; put tools used only in full source-repo installs in `devDependencies` rather than shipping an unused runtime package to generated repos [dependencies-20261106T201654-jay-flowers, dependencies-20261106T202500-jay-flowers, dependency-management-20261106T180908-jay-flowers]. In the older tracked-lock setup, this also meant regenerating the lock and updating its assertions; the license helper’s MIT default needed parameterization for an ISC package such as `yaml` [dependencies-20261106T202500-jay-flowers].

If the declaration cannot land in the same increment, add a temporary resolution guard using `createRequire` from the importing module and `require.resolve`, with a failure that names the package and changed transitive hoisting; a general round-trip test is only incidental coverage [cli-tooling-20261106T201657-jay-flowers, dependencies-20261106T211225-jay-flowers]. For code that must run in production-only installs, guard an independent `--omit=dev` install: the combined graph can pass on the dev-only path after the runtime path disappears [dependencies-20261106T211220-jay-flowers]. The guard diagnoses the problem rather than fixing it; the structural alternatives are a governed direct declaration or a vendored minimal parser [dependencies-20261106T211225-jay-flowers].

### CI scanner pins and downstream rollout

Treat the Makefile’s `PLUGIN_TEST_NPM` and the `osv_plugin_transitive` workflow’s npm pin as one invariant: “keep in sync” comments do not prevent CI from scanning a different graph than the one the tests install [ci-cd-20261106T180917-jay-flowers, ci-cd-20261106T194040-jay-flowers]. The lower-friction remedy is a small cross-file Go test using the repo-root lookup pattern in `TestPluginPackageInputs_ApprovedMaintenanceProvenance`; routing CI through a Make target removes the duplicate outright but restructures the workflow [address-feedback-20261107T170622-jay-flowers]. No SC-FR-003 amendment is needed for that test because its provenance clauses cover manifest pins, not the npm runner [address-feedback-20261107T170622-jay-flowers]. Decide separately whether to record `dist.integrity` under accepted-risk class A7: because `npx` resolves the name and version at runtime, a recorded digest is audit documentation, not an enforced check [address-feedback-20261107T170622-jay-flowers]. If recording it, put the result of `npm view npm@11.6.2 dist.integrity` beside the pin along with the command and the obligation to re-resolve it on every bump [address-feedback-20261107T170622-jay-flowers].

Enumerate every duplicated surface—including copyable docs, spec examples, scaffold and doctor remediation constants, and scheduled jobs—and give each enforceable pair a parity check or a single source [convention-enforcement-20261107T184048-jay-flowers, convention-enforcement-20261107T195658-jay-flowers]. After extending a guard, grep the full diff again and place every new hit inside a check or record why it is excluded [convention-enforcement-20261107T195658-jay-flowers]. PR #957 added tests for the recipe and remediation constants but introduced a second scan job in `ci_scheduled.yml` with npm, Go, and scanner pins outside the new checks [convention-enforcement-20261107T195658-jay-flowers].

`actions/setup-go` v7 sets `GOTOOLCHAIN=local` to the version resolved from `go.mod`, so installing `osv-scanner` v2.7.0 can fail when the repo pins Go 1.25.0 and the scanner requires Go 1.27.0 [ci-cd-20261106T180910-jay-flowers]. The scan-step fix in 24df5a68 exported `GOTOOLCHAIN=auto` inside that step’s run block so the tool release’s declared toolchain could be fetched without changing other Go invocations; keep the comment naming the tool and version alongside the export [ci-cd-20261106T180910-jay-flowers]. With an explicit `GOTOOLCHAIN=go1.27.0` pin, a raised scanner floor fails closed at install time, but a newly released Go security patch leaves the stale pin green; add a scheduled patch-currency check or record the accepted staleness window [ci-cd-20261107T190526-jay-flowers].

`uf init` ships manifests and sources, not repository-local workflow jobs, so dropping the tracked lock can leave adopters without the `osv_plugin_transitive` compensating scan [content-pipeline-20261107T173331-jay-flowers]. Publish a copyable full-job recipe in durable docs linked from the CHANGELOG, not inline in its append-only entry, and include the npm twin-pin and step-scoped Go toolchain notes [content-pipeline-20261107T173331-jay-flowers]. Before opening a new docs issue, check whether the existing documentation-gate issue already covers the rollout and only needs the recipe added to its scope [content-pipeline-20261107T173331-jay-flowers].

### Reproducible scaffold regeneration

An upgrade plan that reconciles scaffolded assets by regeneration must account for the generator version: `openspec update` reads `generatedBy` markers and emits version-specific output, so `npm install -g @fission-ai/openspec@latest` can make contributors produce different assets from the same plan and reintroduce drift [supply-chain-20261102T024323-jay-flowers]. Constitution Principle V treats name-addressed pins as insufficient, and `@latest` is fully mutable [supply-chain-20261102T024323-jay-flowers]. When an issue flags an unpinned install, check whether any plan phase depends on that tool's version; if so, scope in pinning or content-integrity verification, or explicitly record the decision to exclude it [supply-chain-20261102T024323-jay-flowers].

### Project-owned scaffold policy mirrors

Exempt only files that actually diverge from canonical assets, and replace byte equality with a containment check that protects the canonical values the old check protected; schema validation checks shape, not values [asset-governance-20261106T201655-jay-flowers]. PR 959’s exemption for the still-identical `.uf/review-matrix.yaml` left review limits, always overrides, and advisor membership without a value guard, unlike the containment test for `.uf/reviewer-capabilities.yaml` [asset-governance-20261106T201655-jay-flowers].

For a deliberate extension, keep every canonical entry unchanged and in canonical order, validate that each extra entry resolves to a real definition, and check the reverse direction so every `divisor-*` definition has a manifest enrollment [asset-governance-20261106T211223-jay-flowers, asset-governance-20261106T211234-jay-flowers]. Name the exempt set in the drift tests, document each intentional divergence and its compensating check in AGENTS.md, and validate canonical assets separately from repository copies [asset-governance-20261106T211223-jay-flowers, asset-governance-20261106T211234-jay-flowers]. PR #959 illustrates the pattern with `projectOwnedPolicyMirrors`, the reviewer enrollment test, and the preflight declared-check shape test [asset-governance-20261106T211223-jay-flowers, asset-governance-20261106T211234-jay-flowers].

### Staged override posture

When a maintainer overrides a gatekeeping rule with an honestly declared bump, review posture is
staged: HIGH (not CRITICAL) at spec-review time pre-disposition — transparent declaration plus
maintained gates distinguish it from a silent bypass — then MEDIUM after the human override;
standing overrides make re-review loops waste. The council verdict is the remaining gate. Reviewer
duties: (1) transitive surface fully enumerated in the design, (2) rollback documented, (3) all
pin-enforcement gates (drift tests, exact-version assertions, baseline SHA, AGENTS.md Technology
Stack) moved to the new pin by tasks.

### Engine floors

Transitive engine floors are part of the bump. Declare at the manifest level — an `engines` field
mirrored to scaffold assets so `uf init` consumers inherit it — not documentation-only: npm
surfaces engines violations as warnings naming the deep transitive (ini@7.0.0), not the repo's
requirement, giving contributors an unactionable signal.
- The binding constraint is the transitive's disjunctive range (`^22.22.2 || ^24.15.0 || >=26.0.0`
  for ini 7.0.0), declared verbatim in manifest and mirror; a single-value `>=min` floor is a
  strict superset admitting rejected bands (Node 23.x, 25.x, 24.0-24.14).
- Verify the local runtime against the transitive's declared range, never a self-authored manifest
  floor (circular; npm's advisory enforcement catches neither).
- CI `node-version: 22` resolves to v22.23.3 (in range, verified 2026-10-19); older Node sees
  EBADENGINE warnings, not hard failures.
- The engines value requires an exact-value assertion in
  `TestPluginPackageInputs_ExactVersions` (internal/scaffold), the same way
  dependency versions are pinned; no lockfile ships anymore (stop-shipping-plugin-lock),
  so the floor is verified against the live runtime, not a lock.

### Workflow SHA discipline

Workflow SHA bumps are constitutional gate modifications: API-verified SHA, documented rollback,
validation evidence — or a separate CI-reliability change. The retained actions/upload-artifact
v7.0.2 bump is now properly SHA-pinned in `ci_local.yml`.

Constitution Principle V requires workflow `uses:` references to actions and reusable workflows to be pinned by commit SHA, not mutable tags; CI-001 requires a full 40-character SHA, and CI-002 requires verification at authoring time [supply-chain-pinning-20261102T052227-jay-flowers, issue-triage-20261102T052232-jay-flowers]. The severity pack lists an unpinned CI action on a mutable tag as a HIGH Adversary example [issue-triage-20261102T052232-jay-flowers]. The replicator `ci-release-preflight` OpenSpec change established the remediation pattern by replacing `@v4`, `@v5`, and `@v6` tags with full SHAs [issue-triage-20261102T052232-jay-flowers].

A fullsend-managed workflow’s do-not-edit header governs hand edits, not the sanctioned Dependabot update of its pinned `uses:` SHA under the Reusable Workflow Pinning spec [ci-cd-20261124T044459-jay-flowers]. Review grouped bumps for leftover old SHAs and split validation by trigger: same-repo `pull_request` callers such as `deps-automerge.yml` exercise the new pin from the PR merge ref, while `workflow_dispatch`-only callers such as `go-release.yml` are not exercised until the next dispatch [ci-supply-chain-20261126T043627-jay-flowers]. For dispatch-only callers, state that evidence gap explicitly and check unchanged `with:` inputs, secret mappings, permissions, and the local prefix-and-40-character-SHA guard [ci-supply-chain-20261126T043627-jay-flowers].

The `fix-pinact-gaze-pin` decision rejected a `.pinact.yaml` ignore for an untagged SHA because it weakened the pinning gate; wait for a tagged release containing the workflow or explicitly amend the decision with verification and rollback evidence [ci-cd-20261128T005103-jay-flowers]. A SHA-keyed ignore is also brittle: the next bump no longer matches the exemption and fails pinact again [ci-cd-20261128T005103-jay-flowers].

A SHA-pinned external PR-scope classifier makes the implementation immutable, not the classification correct: an aggregate that expects skipped jobs for `code=false` can turn green when a code PR is misclassified as skip [ci-20261128T174513-jay-flowers]. Limit skip predicates to non-executable paths, such as learnings or Markdown, or add a backstop that tests both classification directions [ci-20261128T174513-jay-flowers].

Treat OpenSSF Scorecard’s Pinned-Dependencies finding on a fixed-version npm command that preserves workflow parity as a LOW advisory for the author to decide, not an automatic fix: npm applies registry integrity verification, Constitution V scopes its content-hash rule to downloads outside package-manager verification, and CI-001/CI-002 govern `uses:` rather than npm `run:` commands [ci-supply-chain-20261211T185321-jay-flowers]. For example, `opencode-ai@1.19.0` from `.eval/lib/pins.sh`, mirroring `ci_eval.yml`, leaves explicit digest pinning as optional hardening with a per-bump maintenance cost [ci-supply-chain-20261211T185321-jay-flowers].

### Container base-image pinning and audit triage

Containerfile `FROM` statements fall under Constitution Principle V's separate MUST to verify dependencies by content hash (SHA256 or equivalent) when they are downloaded outside a package manager's built-in verification [supply-chain-pinning-20261102T052227-jay-flowers]. CI-001's `docker://` carve-out makes digest pinning a SHOULD only for workflow container references; it does not cover Containerfiles, where mutable tags such as `:latest` and `fedora:41` remain MUST violations because registries can repoint them [issue-triage-20261102T052232-jay-flowers, supply-chain-pinning-20261102T052227-jay-flowers]. Triage both mutable workflow references and mutable Containerfile bases as compliance bugs, not enhancement requests [issue-triage-20261102T052232-jay-flowers]. When unpinned workflow actions build and publish images from mutable bases, apply the severity pack's compound escalation rule and assess the two gaps as one supply-chain attack surface for the published images [supply-chain-pinning-20261102T052227-jay-flowers].

If an org-wide audit is filed in the meta repo but the offending files live in sibling repos, keep the meta issue as an umbrella and split remediation into per-repo issues where the fixes can land [issue-triage-20261102T052232-jay-flowers, supply-chain-pinning-20261102T052227-jay-flowers]. Enumerate the offending files and lines separately for any repo named without that evidence, as with vibe-check in issue #560 [issue-triage-20261102T052232-jay-flowers].

## OpenCode v2 migration verification

For Phase 1 issue #800 under umbrella #797, use separate CI matrix legs that each install exactly one runtime in an isolated job: v1 and v2 both claim the `opencode` command, so they cannot be installed side by side in a single job [opencode-v2-migration-20261102T005709-jay-flowers]. The end-to-end `/uf.review-council` smoke test needs `OPENCODE_CONFIG_CONTENT`, which is unavailable on fork PRs; use “both legs green on main” as the completion criterion and explicitly skip the smoke test with a notice on fork PRs, following the gaze reusable-workflow pattern and the `gaze-ai-report` push-to-main precedent in `ci_local.yml` [opencode-v2-migration-20261102T005709-jay-flowers]. Resolve the exact `@opencode/cli` version at work start, as specified by the umbrella risk register's mitigation for v2 pin churn [opencode-v2-migration-20261102T005709-jay-flowers].

## Artifact version provenance

Schema validity does not establish provenance: a required version field can pass structural validation while reporting the wrong release, so triage must trace the value to its source rather than merely check that it is present [artifact-provenance-20261102T052135-jay-flowers]. In issue #556, the envelope's required `version` field was documented as “Hero version (semver)” in `schemas/envelope/v1.0.0.schema.json`, the envelope README, the website docs, and Spec 002, but `const Version = "1.0.0"` in `internal/artifacts/artifacts.go` made envelopes from every release report 1.0.0 while passing schema checks [artifact-provenance-20261102T052135-jay-flowers]. This value drift is distinct from the field's requiredness tracked in issue #557 [artifact-provenance-20261102T052135-jay-flowers].

The release pipeline already injects the binary version with `-X main.version` in `.goreleaser.yaml`, but Go pack AP-007 prohibits `internal/` from importing `cmd` [artifact-provenance-20261102T052135-jay-flowers]. Use link-time `-X` injection directly into a package-level `var Version = "dev"` in `internal/artifacts`, which preserves read compatibility without runtime mutation, or pass the version through an `Options` struct under Go pack AP-001 [artifact-provenance-20261102T052135-jay-flowers]. Avoid a runtime `SetVersion(v)` mutator, which would reintroduce the global mutable state prohibited by AGENTS.md and Go pack CS-007 [artifact-provenance-20261102T052135-jay-flowers]. Gaze shows the intended provenance pattern through `gaze_version` in `Metadata` in `gaze/internal/taxonomy/types.go` [artifact-provenance-20261102T052135-jay-flowers].

## History

### The 1.19.0 adoption case

The @opencode-ai/plugin 1.4.10 -> 1.19.0 bump (opsx/clarification-marker-superset, 2026-10-19)
began as a flagged violation: a diff bundling dependency changes with unrelated spec artifacts was
flagged as commit-scope violation, and the pin was known risky — this toolchain broke consumers on
unvalidated jumps before (council-review-action pins opencode-ai because 1.16.0+ removed the
`part.text` JSONL field its parser depends on), and the bump drags the effect beta channel and
ini 6->7. It was then maintainer-authorized (design D7) and honestly declared: staged override
posture applied (HIGH at spec-review time), council verdict the remaining gate. Reconciliation
completed: SC-FR-003 ("Reproducible Plugin Dependencies", which had pinned 1.4.10 with a recorded
baseline lock SHA256) carries a SUPERSEDED-BY note attributing the update; dedicated commit
02b593e2; manifests, tests, and AGENTS.md all at 1.19.0. Review of the declared enumeration caught
a false claim: D7 named only ini/msgpackr/effect while the lock diff also introduced
@ai-sdk/provider 3.0.8 and json-schema 0.4.0 and refreshed @opencode-ai/sdk, fast-check,
msgpackr-extract, multipasta, pure-rand, and yaml — establishing the derive-enumeration-from-
lock-diff rule.

### Engines-field landing

Initial handling documented the ini 7 floor in AGENTS.md only — an engine watch-item with no owning
task is an unmitigated environment regression. The manifest `engines` field then went through
approximation cycles: `>=22.22.2` was a superset of ini 7's range, appearing on five-plus surfaces
with three different values for one constraint inside a single change (PR 761,
fix-triage-issue-dispatch-docs), while the same PR's AGENTS.md edit claimed the full disjunctive
range was declared. The final state declares the verbatim OR-range in manifest and scaffold mirror,
with the exact-value test assertion landing in the same lockstep commit as the corrected value.

### upload-artifact retention

The actions/upload-artifact v7.0.2 bump in ci_local.yml was retained and is now properly
SHA-pinned, satisfying the constitutional requirement for API-verified SHAs with documented
rollback and validation evidence.
