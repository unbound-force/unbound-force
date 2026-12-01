---
tier: draft
compiled_at: 2026-10-25T16:35:12Z
compiled_by: rits/zai-org/glm-5-3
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
topic: dependency-governance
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

## artifact-provenance-20261102T052135-jay-flowers

Value-drift failure mode of the unbound-force artifact envelope contract (issue #556; complements the #557 required-ness learnings schema-contracts-20261102T051816/17): the envelope's required `version` field — documented as "Hero version (semver)" in schemas/envelope/v1.0.0.schema.json, the envelope README, website docs, and Spec 002 — was populated from an exported package constant `const Version = "1.0.0"` in internal/artifacts/artifacts.go, so every envelope from every release reported 1.0.0 while passing all schema checks. Schema-valid is not provenance-correct: structural validation cannot catch a required field populated from a constant, so triage of metadata defects must verify the value's source, not just field presence. Wiring note for the fix: the release pipeline already injects the binary version via `-X main.version` (.goreleaser.yaml), but internal/ MUST NOT import cmd (go pack AP-007), so the convention-consistent fix is link-time `-X` injection directly into a package-level `var Version = "dev"` in internal/artifacts (const→var is read-compatible; no runtime mutation) or threading through an Options struct (go pack AP-001); a runtime SetVersion(v) mutator reintroduces the global mutable state that AGENTS.md and go pack CS-007 prohibit. Gaze demonstrates the intended pattern via gaze_version in gaze/internal/taxonomy/types.go Metadata.

## issue-triage-20261102T005719-jay-flowers

Spec-phase issues that plan a pinned dependency addition triage as VALID when they commit to the gatekeeping conditions at implementation time (documented rationale, verified target, rollback path, review + CI approval) and defer the exact pin version to work start rather than naming an unverified one — the gatekeeping rule binds pins at implementation, so spec-time deferral is compliant, not vague. Corroborate stated existing-pin versions against the enumerated record locations (package.json + scaffold/embedded mirror + AGENTS.md Technology Stack): stale figures propagate from unarchived spec MUST text — #714 carried "@opencode-ai/plugin 1.4.10" from the review-council-multi-model-fanout SC-FR-003 requirement after the pin moved to 1.19.0 — so an issue that explicitly corrects a stale figure against current manifests (as #799 does, citing both .opencode/package.json and internal/scaffold/assets/opencode/package.json) is evidence of verification, strengthening rather than weakening validity.

## issue-triage-20261102T005722-jay-flowers

Verifying dependency-version claims in unbound-force issues requires checking both manifests — the live `.opencode/package.json` and its scaffold mirror `internal/scaffold/assets/opencode/package.json` (byte parity is a tested drift-detection invariant) — plus AGENTS.md's Technology Stack. Version figures go stale silently when governance-mandated pins are updated: the "1.4.10" figure cited in issue #714 traces to spec requirement SC-FR-003 (review-council-multi-model-fanout), which mandated @opencode-ai/plugin 1.4.10 at authoring time, while both manifests and umbrella #797's verified-facts section now record 1.19.0. Issue #799 demonstrates correct practice: it names both manifest locations, cites the verified figure, and flags the older one as stale. Triage should treat a cited version verified in only one location, or inherited from an older spec FR whose pin has since been governance-updated, as unverified.

## issue-triage-20261102T005725-jay-flowers

Verifying dependency-version claims against repository manifests during issue triage catches stale figures before they propagate into specs. Issue #799 (OpenCode v2 migration strategic spec) self-corrected predecessor #714's stale "@opencode-ai/plugin 1.4.10" figure by verifying 1.19.0 in both .opencode/package.json and the scaffold mirror internal/scaffold/assets/opencode/package.json (the two manifests are byte-identical); triage independently confirmed both carry the 1.19.0 pin, matching umbrella #797's "Verified facts" section. In gatekept repos, the "verified target" condition for pinned dependency additions depends on this current-state verification — predecessor issues are not a reliable source for version figures, and specs that cite them without re-verification bake stale pins into governance artifacts.

## issue-triage-20261102T052232-jay-flowers

Unbound Force supply-chain pinning triage: classify by rule surface. Workflow `uses:` references fall under convention pack CI-001 [MUST] (full 40-char commit SHA, verified at authoring time per CI-002; the severity pack lists "unpinned CI action on mutable tag" as a HIGH Adversary example). Containerfile FROM statements fall under Constitution Principle V's content-hash MUST for dependencies downloaded outside package-manager verification — CI-001's docker:// carve-out (digest pinning as SHOULD) is scoped to workflow container references only and does not extend to Containerfiles, so a mutable-tag FROM (including :latest and version tags like :41, which registries can re-point) remains a MUST violation that cannot be downgraded via the carve-out. Issues reporting either class are objective compliance bugs, not enhancement requests. Precedent: the replicator ci-release-preflight OpenSpec change migrated @v4/@v5/@v6 tags to full SHAs, confirming this is an established remediation pattern. When an org-wide audit issue is filed against the meta repo but the offending files live in sibling repos (e.g., containerfile/, vibe-check), recommend splitting into per-repo issues so fixes are actionable where they land; note that portions citing a repo without file/line evidence (vibe-check in issue #560) need their own enumeration step.

## opencode-v2-migration-20261102T005709-jay-flowers

CI dual-runtime verification pattern for the OpenCode v2 migration (umbrella #797, surfaced triaging unbound-force#800 Phase 1): v1 and v2 cannot be installed side by side — both claim the `opencode` command (umbrella-verified fact, cf. learning opencode-v2-migration-20261102T003408-jay-flowers) — so continuous dual-compat verification must use separate matrix legs, each installing exactly one runtime in an isolated job; a single CI job cannot exercise both runtimes. Complementary constraints for the implementing spec: (1) the e2e /uf.review-council smoke depends on OPENCODE_CONFIG_CONTENT, which per the existing gaze-ai-report precedent (ci_local.yml push-to-main gating) is unavailable on fork PRs — "both legs green on main" is the achievable done-when framing, and fork-PR behavior needs explicit skip-with-notice handling (the gaze reusable-workflow pattern); (2) the exact @opencode/cli version pin matches the umbrella risk register's mitigation for v2 pin churn ("exact pin resolved at work start").

## supply-chain-20261102T024323-jay-flowers

Unpinned tool installs undermine regeneration-based upgrade plans. When an upgrade reconciles scaffolded artifacts by regenerating them with a version-sensitive generator — `openspec update` reads `generatedBy` markers and emits version-specific output — an unpinned install of that generator (`npm install -g @fission-ai/openspec@latest`) makes the reconciliation non-reproducible: contributors on different CLI versions produce different assets from the same plan, silently reintroducing the drift the upgrade exists to fix. Constitution Principle V treats name-addressed pins as insufficient and `@latest` as fully mutable. Triage rule: when an issue's current-state section flags an unpinned install, check whether any plan phase depends on that tool's version; if so, the issue should scope in pinning or content-integrity verification, or explicitly record the exclusion as a decision — as written, the reproducibility gap is an oversight, not a choice.

## supply-chain-pinning-20261102T052227-jay-flowers

Unbound Force supply-chain pinning rule scope (surfaced by issue #560 triage): Constitution Principle V covers two distinct pinning surfaces with different rule mappings. Workflow `uses:` references are governed directly by the MUST "CI pipelines MUST pin actions and reusable workflows by commit SHA, not mutable tags" and by convention-pack CI-001 [MUST] (full 40-char SHA). Containerfile `FROM` base images are governed by the constitution's broader clause "Dependencies MUST be verified by content hash (SHA256 or equivalent) when downloaded outside a package manager's built-in verification" — CI-001's `docker://` exclusion is workflow-container-scoped and does not extend to Containerfiles, so mutable FROM tags (`:latest`, `fedora:41`) are constitutional violations even though CI-001's text is silent on Containerfiles. When both gap types appear in one build pipeline (unpinned actions in the workflow that builds images from mutable FROM bases), the severity pack's compound escalation rule applies: assess them as a single supply-chain attack surface on the published images, not as independent findings. Triage corollary: an issue filed in the meta repo that names only sibling-repo files cannot be closed by fixes in this repo — split into per-repo issues and keep the meta issue as an org-level umbrella.

