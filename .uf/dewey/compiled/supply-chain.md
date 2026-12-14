---
topic: supply-chain
tier: draft
compiled_at: 2026-12-14T10:09:02Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - supply-chain-20261104T200834-jay-flowers
  - supply-chain-20261106T180858-jay-flowers
  - supply-chain-20261107T161027-jay-flowers
  - supply-chain-20261107T203228-jay-flowers
  - supply-chain-20261107T205040-jay-flowers
  - supply-chain-20261110T190755-jay-flowers
---

# supply-chain

## Lockfile Removal: Install Paths and Scan Triggers

When removing a lockfile from an install pipeline, audit every install path for the safeguards used with the lockfile, not just the primary path. [supply-chain-20261104T200834-jay-flowers]
In PR #957, the `uf init` activation path retained `--ignore-scripts`, and `design.md` listed it as the mitigation for transitive drift, but `make plugin-test` switched to lockless `npm install` without that safeguard. [supply-chain-20261104T200834-jay-flowers]
The test path resolved the widest transitive dependency tree through vitest's development dependencies, and CI ran it on every PR. [supply-chain-20261104T200834-jay-flowers]

When replacing a scanned, tracked lockfile with one generated at scan time, carry over the old scan's triggers, especially its schedule. [supply-chain-20261106T180858-jay-flowers]
In PR #957, the temporary-lockfile OSV scan went into `ci_security.yml`, which ran only on pushes and PRs targeting main, while the daily `ci_scheduled.yml` workflow checked out a default branch that no longer contained an npm lockfile. [supply-chain-20261106T180858-jay-flowers]
Without a scheduled replacement, newly disclosed CVEs in plugin transitive dependencies could go undetected until the next commit-triggered scan rather than being caught the next day. [supply-chain-20261106T180858-jay-flowers]

## Transitive CVE Fixes and Verification

A root dependency bump does not fix a CVE if another direct dependency still pins an exact vulnerable version in its own subtree. [supply-chain-20261107T161027-jay-flowers]
In PR #957, bumping the root `zod` pin to 4.6.6 for GHSA-mrhx-c7xc-m3w5 would have left a nested copy at 4.1.8 because `@opencode-ai/plugin` 1.19.0 pinned that exact version. [supply-chain-20261107T161027-jay-flowers]
Check for nested exact pins and, when a root bump would leave one vulnerable, add a matching npm `overrides` entry to force the nested dependency onto the fixed version. [supply-chain-20261107T161027-jay-flowers]

Whenever a security override is added, update every post-install verification procedure that checks the overridden set in the same change. [supply-chain-20261110T190755-jay-flowers]
The `manifest-install` check in `uf doctor` inspects only direct pins and does not read `overrides`, so the runbook's manual `npm ls` recipe was the only documented way to confirm override resolution. [supply-chain-20261110T190755-jay-flowers]
Adding the `effect` override for GHSA-chp3-j5qr-2vfr without extending `npm ls zod toml` left the new fix outside the documented verification procedure. [supply-chain-20261110T190755-jay-flowers]

## Superseded Pins and Rollback Records

For a retroactive supersession sweep, derive the scope from the values the diff replaces, not from the review thread's list of affected specifications. [supply-chain-20261107T203228-jay-flowers]
In PR #948, annotating the five deltas named in review missed `clarification-marker-superset` SC-FR-003, which still carried the superseded dependency-pin and rollback-baseline values after the `zod` bump from 4.1.8 to 4.6.6. [supply-chain-20261107T203228-jay-flowers]
Search the unarchived `openspec/changes/` stack for each old version string and whole-file digest the diff replaces, and use that inventory to substantiate the count in the supersession record. [supply-chain-20261107T203228-jay-flowers]

When a reviewer says a superseded digest is recorded nowhere in-tree, search for the exact digest and establish which historical state it identifies before accepting or rejecting the claim. [supply-chain-20261107T205040-jay-flowers]
In PR #948, both the `baseline_lock_sha256` test fixture and the enforcing test constant were updated to the post-bump digest, leaving no in-tree record of the pre-bump canonical digest (`1ac9cdf1…`). [supply-chain-20261107T205040-jay-flowers]
The retained `security_override_rollback.lock_sha256` digest (`fef6f7f1…`) identified the older pre-HARDENING state, so it did not refute the claim. [supply-chain-20261107T205040-jay-flowers]
Git history and a CHANGELOG revert note can preserve enough information to perform a rollback; to preserve the audit trail at the point of change, record the superseded digest and revert commit beside the updated value. [supply-chain-20261107T205040-jay-flowers]
