---
topic: supply-chain
tier: draft
compiled_at: 2026-12-20T20:51:32Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - supply-chain-20261104T200834-jay-flowers
  - supply-chain-20261106T180858-jay-flowers
  - supply-chain-20261107T161027-jay-flowers
  - supply-chain-20261107T203228-jay-flowers
  - supply-chain-20261107T205040-jay-flowers
  - supply-chain-20261110T190755-jay-flowers
  - dependency-management-20261106T184856-jay-flowers
  - dependency-management-20261106T194037-jay-flowers
  - dependency-management-20261107T161046-jay-flowers
  - dependency-management-20261107T163901-jay-flowers
  - dependency-management-20261107T163909-jay-flowers
  - dependency-management-20261107T180027-jay-flowers
  - dependency-management-20261110T190757-jay-flowers
  - dependency-management-20261110T195002-jay-flowers
  - dependency-management-20261110T195036-jay-flowers
  - dependency-management-20261110T204325-jay-flowers
  - dependency-management-20261204T152954-jay-flowers
  - dependency-pins-20261110T211147-jay-flowers
  - dependency-pins-20261204T152949-jay-flowers
  - dependency-pins-20261204T152955-jay-flowers
  - dependency-security-20261110T194956-jay-flowers
  - dependency-security-20261110T204330-jay-flowers
  - documentation-consistency-20261105T142010-jay-flowers
  - drift-detection-20261110T204335-jay-flowers
  - openspec-governance-20261107T202530-jay-flowers
  - openspec-governance-20261107T203234-jay-flowers
  - risk-assessment-20261104T224937-jay-flowers
  - spec-governance-20261106T184854-jay-flowers
  - supply-chain-20261104T200835-jay-flowers
  - supply-chain-20261104T224929-jay-flowers
  - supply-chain-20261105T141954-jay-flowers
  - supply-chain-20261105T142013-jay-flowers
  - supply-chain-20261105T143708-jay-flowers
  - supply-chain-20261105T160937-jay-flowers
  - supply-chain-20261105T160947-jay-flowers
  - supply-chain-20261105T162112-jay-flowers
  - supply-chain-20261105T162122-jay-flowers
  - supply-chain-20261105T183447-jay-flowers
  - supply-chain-20261105T191447-jay-flowers
  - supply-chain-20261105T195328-jay-flowers
  - supply-chain-20261106T184852-jay-flowers
  - supply-chain-20261106T194033-jay-flowers
  - supply-chain-20261106T194045-jay-flowers
  - supply-chain-20261106T235850-jay-flowers
  - supply-chain-20261107T161029-jay-flowers
  - supply-chain-20261107T170614-jay-flowers
---

# supply-chain

## Lockfile Removal: Install Paths and Scan Triggers

When removing a lockfile from an install pipeline, audit every install path for the safeguards used with the lockfile, not just the primary path. [supply-chain-20261104T200834-jay-flowers]
In PR #957, the `uf init` activation path retained `--ignore-scripts`, and `design.md` listed it as the mitigation for transitive drift, but `make plugin-test` switched to lockless `npm install` without that safeguard. [supply-chain-20261104T200834-jay-flowers]
The test path resolved the widest transitive dependency tree through vitest's development dependencies, and CI ran it on every PR. [supply-chain-20261104T200834-jay-flowers]

Removing the tracked lock to stop competing writers trades away transitive version pinning and lock-based scanner input; adding `--no-audit` separately removes npm's install-time advisory report, which does not depend on a lockfile. [supply-chain-20261104T224929-jay-flowers, supply-chain-20261105T160937-jay-flowers]
Inventory the mitigation flags for every rewritten command in activation, Makefiles, CI, docs, and remediation messages, and require a design decision for any exception. [documentation-consistency-20261105T142010-jay-flowers, risk-assessment-20261104T224937-jay-flowers, supply-chain-20261105T141954-jay-flowers, supply-chain-20261105T142013-jay-flowers]
List those commands explicitly in the spec delta: a recipe can match its task text exactly and still omit a design safeguard if the task itself is underspecified. [supply-chain-20261105T141954-jay-flowers, supply-chain-20261105T142013-jay-flowers]
If the absence of a lockfile is a requirement, add a post-run absence assertion to the recipe that owns it; ignoring the file hides regressions from status checks but does not prevent its creation. [supply-chain-20261105T143708-jay-flowers]

When replacing a scanned, tracked lockfile with one generated at scan time, carry over the old scan's triggers, especially its schedule. [supply-chain-20261106T180858-jay-flowers]
In PR #957, the temporary-lockfile OSV scan went into `ci_security.yml`, which ran only on pushes and PRs targeting main, while the daily `ci_scheduled.yml` workflow checked out a default branch that no longer contained an npm lockfile. [supply-chain-20261106T180858-jay-flowers]
Without a scheduled replacement, newly disclosed CVEs in plugin transitive dependencies could go undetected until the next commit-triggered scan rather than being caught the next day. [supply-chain-20261106T180858-jay-flowers]

Inventory PR-time scans, scheduled scans, dependency-graph alert feeds, and install-time audit separately; a scannable manifest covers direct pins, not the resolved transitive tree. [supply-chain-20261105T160937-jay-flowers, supply-chain-20261105T160947-jay-flowers]
To restore transitive visibility without tracking a lock, run `npm install --package-lock-only --ignore-scripts` in CI, scan the generated lock with `osv-scanner`, and discard it; the lockfile ignore rule keeps it out of ordinary commits. [supply-chain-20261104T200835-jay-flowers, supply-chain-20261105T160937-jay-flowers]
Use the same pinned npm version for the scan and the installs it represents, because different npm majors can resolve different trees; use an executable drift check for duplicated installer pins rather than a keep-in-sync comment. [supply-chain-20261107T161029-jay-flowers, supply-chain-20261107T170614-jay-flowers]
Lock generation still builds the Arborist ideal tree: in Node 22 CI, the vitest 5 peer graph that crashed bundled npm 10.9.9 also required the working `npx -y npm@11.6.2` pin for scan generation. [supply-chain-20261105T160947-jay-flowers]

Audit resolution constraints and vulnerability monitoring separately for the source repository and for every scaffolded repository. [supply-chain-20261105T195328-jay-flowers]
PR #957 added the replacement OSV job only to the source repository's `ci_security.yml`, so adopters lost lock-based transitive coverage unless they acted on the CHANGELOG rollout note, and `uf doctor` did not flag the missing CI control. [dependency-management-20261107T180027-jay-flowers]
Make distribution of the replacement a completion criterion: ship it in the scaffold or as a copyable recipe with tracked migration work per adopter, or add a diagnostic that detects its absence. [dependency-management-20261107T180027-jay-flowers]

## Lockless Upgrades and Installer Pins

Test each supported runtime against fresh and upgraded manifest shapes before replacing a deterministic install with resolution at install time, and record resolver interactions with preserved fields in the design's risk register. [dependency-management-20261107T163901-jay-flowers, dependency-management-20261107T163909-jay-flowers]
In PR #957, fresh scaffolds dropped the vitest 5 development dependencies, but SC-FR-003 preserved existing `devDependencies`; npm still resolved those fields under `--omit=dev`, triggering the npm 10.9.9 Arborist `edgesOut` crash on upgrades. [dependency-management-20261107T163901-jay-flowers, dependency-management-20261107T163909-jay-flowers, dependency-management-20261107T161046-jay-flowers]
The npm 10–11 gate accepted the crashing installer, while install remediation gave only the lockless command and runtime remediation still recommended npm 10; the working npm 11 escape hatch, `npx -y npm@11.6.2`, was visible only in maintainer-facing surfaces. [dependency-management-20261107T161046-jay-flowers, dependency-management-20261107T163909-jay-flowers]
Carry the working installer version into every affected consumer-facing remediation string, version-gate message, and upgrade note. [dependency-management-20261107T161046-jay-flowers]

Treat pin synchronization and artifact integrity as separate review decisions: enforce equality between the Makefile installer pin and the scan workflow pin even if recording an extra registry hash is left to the author. [supply-chain-20261107T170614-jay-flowers]
An exact npm version resolved through npm already gets tarball verification against registry-served `dist.integrity`; the rule for content hashes on downloads outside package-manager verification therefore did not apply to this pin. [supply-chain-20261105T162112-jay-flowers, supply-chain-20261107T170614-jay-flowers]
A hash in a comment is an audit record, not an enforced check, and can silently go stale; for a documentation-only addition, record the `npm view <pkg>@<version> dist.integrity` lookup and refresh it on each bump, or cite the accepted lockless-integrity trade-off when declining it. [supply-chain-20261105T162122-jay-flowers]
Prefer an executable comparison with the recorded integrity when independent verification is the goal; a generated lock also records what was resolved and its integrity for the scanned tree. [supply-chain-20261105T162112-jay-flowers, supply-chain-20261107T170614-jay-flowers]

## Transitive CVE Fixes and Verification

A root dependency bump does not fix a CVE if another direct dependency still pins an exact vulnerable version in its own subtree. [supply-chain-20261107T161027-jay-flowers]
In PR #957, bumping the root `zod` pin to 4.6.6 for GHSA-mrhx-c7xc-m3w5 would have left a nested copy at 4.1.8 because `@opencode-ai/plugin` 1.19.0 pinned that exact version. [supply-chain-20261107T161027-jay-flowers]
Check for nested exact pins and, when a root bump would leave one vulnerable, add a matching npm `overrides` entry to force the nested dependency onto the fixed version. [supply-chain-20261107T161027-jay-flowers]

Use the same spec for the override and the direct pin, because npm rejects a conflicting override on a direct dependency. [supply-chain-20261106T184852-jay-flowers]
Confirm remediation across the resolved tree: a throwaway-lock OSV scan can catch a remaining nested copy affected by the known advisory, and `npm ls <pkg>` can show whether nested duplicates remain. [dependency-management-20261106T184856-jay-flowers, supply-chain-20261106T194033-jay-flowers]
A green vulnerability scan is not compatibility evidence: forcing `effect` from 4.0.0-beta.83 to 4.0.0-beta.103 changes code loaded by the parent package, so run the consuming plugin suite with `make plugin-test` before merging. [dependency-management-20261110T190757-jay-flowers]
Give each override a removal condition and a scheduled check of the version the upstream dependency itself declares; scans and locks resolved with the override in place cannot show that upstream no longer needs it. [dependency-management-20261110T195002-jay-flowers]

Whenever a security override is added, update every post-install verification procedure that checks the overridden set in the same change. [supply-chain-20261110T190755-jay-flowers]
The `manifest-install` check in `uf doctor` inspects only direct pins and does not read `overrides`, so the runbook's manual `npm ls` recipe was the only documented way to confirm override resolution. [supply-chain-20261110T190755-jay-flowers]
Adding the `effect` override for GHSA-chp3-j5qr-2vfr without extending `npm ls zod toml` left the new fix outside the documented verification procedure. [supply-chain-20261110T190755-jay-flowers]

A direct-pin comparison and a CI advisory scan answer different questions; neither asserts that the installed override versions match the manifest. [supply-chain-20261105T183447-jay-flowers, supply-chain-20261105T191447-jay-flowers]
A network-free local check can compare each override with the installed version at `.opencode/node_modules/<name>/package.json` to catch a mismatch in the root copy early; keep resolved-tree verification for nested copies that a root-only check cannot see. [dependency-pins-20261204T152955-jay-flowers, supply-chain-20261106T184852-jay-flowers]
Reconcile the runbook command and expected versions against the entire manifest override set, not just the change's additions: the cross-spawn update extended the recipe to `npm ls zod toml effect cross-spawn` but still omitted `uuid`. [dependency-management-20261204T152954-jay-flowers]
Generate the verification command from the provenance record's `security_overrides` keys once those keys are checked against the manifests, and sweep per-repository commands, doctor-check caveats, and rollback text whenever the set grows. [dependency-management-20261110T204325-jay-flowers, dependency-security-20261110T194956-jay-flowers]

## Pin Changes: Provenance, Tests, and Documentation

Change the canonical `.opencode/package.json`, scaffold mirror `internal/scaffold/assets/opencode/package.json`, provenance record, pinning tests, and scan runbook together, and add a CHANGELOG entry with its own rollback clause. [dependency-pins-20261110T211147-jay-flowers, dependency-pins-20261204T152949-jay-flowers]
Record the forced version, upstream `git_head`, and registry `dist.integrity` under `security_overrides`; the ordinary `packages` entries do not have an integrity field for this evidence. [dependency-management-20261106T184856-jay-flowers]
Pin the provenance verification date along with the exact versions, and manually review the runbook heading, table, verification command, expected versions, provenance enumeration, and rollback language because the manifest and provenance gates do not enforce that prose. [dependency-pins-20261204T152949-jay-flowers, dependency-pins-20261110T211147-jay-flowers]

The exact-version, embedded-asset, and manifest-merge tests constrain the canonical and scaffold inputs independently; comparing provenance only to inline test expectations leaves room for coordinated partial updates. [drift-detection-20261110T204335-jay-flowers]
Check provenance in both directions: each recorded override must match both manifests, and each override in either manifest must have a matching provenance entry even if the exact-version test's expected map was updated. [dependency-security-20261110T194956-jay-flowers]

Sweep the proposal's What Changes, Impact, and Constitution Alignment enumerations and the design's Risks prose in the same fix-loop commit as the gated surfaces; those narratives can silently lag even when all pinning tests pass. [dependency-management-20261106T194037-jay-flowers]
In an unarchived spec delta, update scenario examples and required-override enumerations as well as the pin sentence, so the override that actually fixes nested copies is itself governed. [spec-governance-20261106T184854-jay-flowers]
Search the tracked tree for the retired literal after the update, including compiled knowledge artifacts that refresh on a separate cycle and will not fail pinning tests. [supply-chain-20261106T194045-jay-flowers, spec-governance-20261106T184854-jay-flowers]

Even a security pin added as a fix-CI commit on a feature branch needs a CHANGELOG entry naming the advisory, the version transition, why the override is required, the verification date, and the rollback. [dependency-management-20261110T195036-jay-flowers]
Document rollback per override: name the pin commit to revert and the version it restores, rather than pointing every rollback at the original migration PR. [dependency-pins-20261110T211147-jay-flowers, dependency-security-20261110T204330-jay-flowers]
The initial PR #1031 documentation still pointed at PR #957, whose reversal would not undo the later `effect` override and would reintroduce the earlier advisories; the fix described reverting the pin commit for the override in question and listed what each PR's reversal restores. [dependency-pins-20261110T211147-jay-flowers]
For a security bump that still uses a tracked lockfile, the PR #948 evidence set paired provenance whose registry integrity matched the lock entries with rollback testdata for the baseline lockfile SHA256 and prior gitignore state, a CHANGELOG explaining the advisory and revert, and tests for versions, integrity, override presence, and the verification date. [supply-chain-20261106T235850-jay-flowers]

## Superseded Pins and Rollback Records

For a retroactive supersession sweep, derive the scope from the values the diff replaces, not from the review thread's list of affected specifications. [supply-chain-20261107T203228-jay-flowers]
In PR #948, annotating the five deltas named in review missed `clarification-marker-superset` SC-FR-003, which still carried the superseded dependency-pin and rollback-baseline values after the `zod` bump from 4.1.8 to 4.6.6. [supply-chain-20261107T203228-jay-flowers]
Search the unarchived `openspec/changes/` stack for each old version string and whole-file digest the diff replaces, and use that inventory to substantiate the count in the supersession record. [supply-chain-20261107T203228-jay-flowers]

Count occurrences, not just files or the examples named in review: older ADDED deltas and newer MODIFIED deltas can both carry the same contradicted span. [openspec-governance-20261107T202530-jay-flowers]
In PR #948, a manual census found newer copies of two contradicted spans but missed their older counterparts in `delegation-skill-enforcement`, invalidating the claim that every contradicted span was annotated. [openspec-governance-20261107T202530-jay-flowers]
Classify each hit: annotate blocking requirement text on the latest carrier because a MODIFIED restatement replaces that text at archive; treat an already annotated predecessor as covered once the successor carries the annotation; and explicitly exclude historical design or task rationale from the mandate sweep. [openspec-governance-20261107T203234-jay-flowers]
Use the CHANGELOG's advisory wording verbatim in supersession annotations rather than relying on review-thread shorthand, which can misstate identifiers or omit advisories. [openspec-governance-20261107T203234-jay-flowers]

When a reviewer says a superseded digest is recorded nowhere in-tree, search for the exact digest and establish which historical state it identifies before accepting or rejecting the claim. [supply-chain-20261107T205040-jay-flowers]
In PR #948, both the `baseline_lock_sha256` test fixture and the enforcing test constant were updated to the post-bump digest, leaving no in-tree record of the pre-bump canonical digest (`1ac9cdf1…`). [supply-chain-20261107T205040-jay-flowers]
The retained `security_override_rollback.lock_sha256` digest (`fef6f7f1…`) identified the older pre-HARDENING state, so it did not refute the claim. [supply-chain-20261107T205040-jay-flowers]
Git history and a CHANGELOG revert note can preserve enough information to perform a rollback; to preserve the audit trail at the point of change, record the superseded digest and revert commit beside the updated value. [supply-chain-20261107T205040-jay-flowers]
