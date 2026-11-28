---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - acceptance-criteria-review-20260929T223348-jay-flowers
  - code-review-20261029T115041-jay-flowers
  - code-review-20261102T133015-jay-flowers
  - doctor-architecture-20261027T182837-jay-flowers
  - review-council-20261016T191154-jay-flowers
  - review-dispatch-20261030T211012-jay-flowers
  - review-dispatch-20261031T025130-jay-flowers
  - review-dispatch-20261102T035141-jay-flowers
  - review-dispatch-20261102T035435-jay-flowers
  - review-dispatch-20261102T043556-jay-flowers
  - review-dispatch-20261104T143125-jay-flowers
  - review-dispatch-20261104T144148-jay-flowers
  - review-verdict-20261102T043550-jay-flowers
topic: review-council
---

## acceptance-criteria-review-20260929T223348-jay-flowers

The review pipeline's acceptance-criteria evaluation uses prompt-based logic (agent instructions in markdown), not compiled Go code. Testing this logic requires prompt-based test fixtures rather than Go unit tests. The council-review-action pipeline test (test-pipeline.sh) validates shell-script behavior (build-prompt.sh, run-review.sh) with grep -qF assertions directly against files, not via piped echo commands which race under set -o pipefail.

## code-review-20261029T115041-jay-flowers

Review meta-pattern: when a PR ships its own retrospective learnings (`.uf/dewey/learnings/*.md` authored within the same change), treat them as a pre-registered gap inventory rather than noise. Cross-check each learning's 'observed in <this change>' entry against the artifacts it describes — the author has already located the known weaknesses, so the reviewer's job becomes verifying whether each self-identified gap was actually mitigated in the shipped code. Observed in PR #868 (opsx/uf-fix-ci): 3 of the Guard's 4 findings matched the PR's own learnings — spec-review-20261029T060640 flagged the design D3 baseRepository error, command-design-20261029T060637 flagged the R4 fresh-budget dead end, and command-contract-tests-20261029T060642 flagged the incomplete pin-test coverage. In each case the artifact still carried the flaw and the learning was the fastest pointer to it; the fourth finding (residual determinism deviation) was the one gap the learnings had already fully adjudicated as a documented trade-off.

## code-review-20261102T133015-jay-flowers

When a PR's diff includes retrospective learning artifacts (.uf/dewey/learnings/*.md captured during the change's workflow), read them before deriving code-review findings: they function as a self-reported advisory registry. In the init-override-stubs-gitignore-sync council review (2026-11-02), the change's 18 learning files documented every candidate finding the reviewer re-derived from source — the ungated ensureOverrideStubs ordering after a failed .gitignore write (LOW, mitigations listed), the err-field convention split across subToolResult failure literals (LOW), the tautological exact-content stub test (LOW), the real-LookPath machine dependence in stealth tests (LOW), and the unlabelled doc-gate issue #916 — each with evidence, severity rationale, and a prescribed fix. Reading them first let the reviewer corroborate the known-advisory set and reserve findings for genuinely new issues (none found), satisfying the deduplicate-don't-re-report mandate without re-deriving each advisory. Technique: grep the diff's learning files for the changed function names and gate names, then treat each hit as a known-advisory candidate to corroborate rather than a novel finding.

## doctor-architecture-20261027T182837-jay-flowers

internal/doctor/checks.go accretes per-tool version vocabularies: parseGoVersion/checkGoVersion, parseVersionParts, parseNodeVersion/checkNodeVersion, parsePodmanVersion/checkPodmanVersion, parseDevPodVersion/checkDevPodVersionMin, and the strict three-part parseExactSemver/parseSemverComponent used by review-plugin runtime checks. When a design doc justifies adding (or rejecting reuse of) a version parser for this package, survey ALL of these vocabularies and name the closest existing implementation in the alternatives analysis — not just the most visible one. The replicator-version-floor change (design D4) rejected reuse by characterizing the package's vocabulary as "major.minor-only" via parseVersionParts, missing the strict three-part parser in the same file, and consequently shipped a second strict three-part parser (parseVersionTriple) with undocumented semantic divergence (leading-zero acceptance, int vs uint32).

## review-council-20261016T191154-jay-flowers

A retrospective learning that documents an unpinned test gap does not discharge the regression-protection requirement. Observed on the opsx/unleash-deterministic-tools review (PR #745): the change stored four learnings each prescribing a test fix for a gap in that same change — none of the tests landed, and none of the learnings cited a tracking issue. Rule: when a learning says 'add a test that…', the test must land in the same change, or the deferral must be recorded in a verified-open tracking issue cited from the learning. Reviewer check: for every learning prescribing a test, grep the diff for that test; if it is absent and no issue is cited, raise a finding.

## review-dispatch-20261030T211012-jay-flowers

When a spec claims a tool-side read is "bounded by existing caps", verify which code path enforces each cap before accepting the claim: in the review-dispatch plugin the 8 MiB diff cap is a captureReviewDiff write cap on the local-capture path only (.opencode/lib/review-diff.ts), while fetch_pr_review_context persists the complete PR diff with no size cap (base FR-005). Requirements spanning both delivery paths must state the PR-path bound explicitly instead of citing capture-side caps.

## review-dispatch-20261031T025130-jay-flowers

When two code paths must agree on a threshold, hoist both the constant AND the measurement function into one shared pure module. In review-diff-manifest, defining DIFF_THRESHOLD and countDiffLines together in .opencode/lib/review-diff-manifest.ts and importing both into the plugin made the capture-path exceeds_threshold warning fire exactly when manifest delivery engages, eliminating divergence from the legacy split("\n").length count (which counted the trailing empty segment). Boundary tests at exactly 1500/1501 lines pin the shared boundary from both sides. The pattern should extend to MAX_CHUNK_BYTES: interpolate the value into rendered prose (renderDiffManifestSection, tool descriptions) instead of hardcoding "256 KiB" literals so recalibration cannot cause documentation drift.

## review-dispatch-20261102T035141-jay-flowers

Mechanically-verified byte-copies carry zero marginal review signal. In unbound-force, files under internal/scaffold/assets/ are byte-copies of canonical .opencode/ sources, and TestEmbeddedAssets_MatchSource enforces byte-identical parity as a CI gate (a MUST per openspec/changes/fix-ci-embedded-drift). A diff that only syncs these copies is fully verified by the drift gate plus canonical-source review, yet review-dispatch classifies them "standard" and counts their lines toward tier — routine syncs then inflate the review tier (PR #653: 1083 of 1337 diff lines were scaffold syncs, pushing a ~20-meaningful-line change to heavy). When a deterministic test already proves file content, agent re-review of that content is redundant (Constitution Principle VI); classify such mirrors low-signal, and make the change in the single canonical classifier (per the single-classifier principle, see issue #673's extraction direction) rather than a parallel rule.

## review-dispatch-20261102T035435-jay-flowers

Classification rules that feed tier or severity routing need per-rule regression tests: one fixture where the rule fires and one near-miss fixture where it must not. In unbound-force's review-dispatch plugin, the security_sensitive term /(^|\/)(cmd|internal)(\/|$)/ flags virtually every Go PR (all business logic lives under internal/), making the flag effectively always-true and the lightweight/standard tiers unreachable — yet the plugin suite never failed, because its only security_sensitive fixture (api/auth.ts) exercises the category route, not the path-segment regex. An over-broad term in a boolean classifier is invisible to line coverage and to outcome assertions that happen to expect true; only a near-miss fixture (e.g. internal/scaffold/assets/x.md must NOT set the flag) makes narrowing or broadening the rule detectable. When triaging or reviewing classifier changes, verify every rule term has a dedicated true-case and false-case fixture before considering the classifier tested.

## review-dispatch-20261102T043556-jay-flowers

Schema-layer drift from instruction-layer intent: convention-pack rule IDs were designed (specs/005-the-divisor-architecture research R3) for machine-traceable findings citation and trend analysis, and review-pr-command SC-004 requires findings to cite pack rules — but the review-verdict schema's finding object (both v1.0.0 and v2.0.0: severity/category/description/file/line, additionalProperties:false) never gained a rule reference field, so citation compliance stayed prompt-dependent and unauditable (verified via repo-wide grep: rule_id appears nowhere). Generalizable rule: when a capability is added to reviewer instruction (packs, prompts, commands), mirror it in the artifact schema in the same change, or the capability silently degrades to prose. Design note for the fix: the field must be optional — a required rule_id on LLM-generated findings induces fabricated citations for findings with no rule basis, corrupting the traceability data the field exists to provide; optionality keeps the grounded subset honest and makes absence itself auditable signal. Note also that the top-level convention_pack_used string cannot carry this provenance: directory auto-discovery co-loads every pack into each review prompt, so only the per-finding rule ID (whose prefix maps into the global prefix namespace) identifies which co-loaded pack motivated a finding.

## review-dispatch-20261104T143125-jay-flowers

In the review-dispatch plugin, spec requirement bodies enumerate more fail-closed conditions than their scenario blocks repeat: RD-FR-057's body requires rejection of artifacts over 64 MiB (ARTIFACT_MAX_FILE_BYTES, plugins/review-dispatch/index.ts), but its 'Reader fails closed' scenario lists only no-artifact / unparseable / symlink / schema-failure — so the scenario-first suite added in PR #949 (.opencode/test/read-dispatch-artifact.test.ts) covered every scenario condition and still left the size branch unexercised. Aggregate coverage floors (94% statements, 85% branches in .opencode/vitest.config.ts) cannot surface a single uncovered branch. When testing a bounded reader, derive the test list from the requirement body's full condition enumeration, not from the scenarios. Size-limit branches are cheap to test because the bound is checked on lstat size before readFile: fs.truncate the artifact to bound+1 bytes (sparse) and assert the fail-closed error shape. Recurrence of learning/review-dispatch-coverage-20261009T031707-jay-flowers (build_review_prompts MAX_PROMPT_BYTES), which shows the prior lesson alone did not prevent the pattern.

## review-dispatch-20261104T144148-jay-flowers

Capped-collection regression tests must pin the retention policy, not just cardinality. When a spec FR mandates WHICH N entries survive a cap (e.g., first-512 in collection order), `toHaveLength(N)` plus warning-count assertions cannot distinguish first-N from last-N (`slice(-N)`) or offset-N (`slice(k)`) retention — all keep length N and identical overflow warnings. Pin the policy with boundary content spot checks on the first and last kept entries (`arr[0]` carries the earliest fixture marker, `arr[N-1]` the Nth), on both the retrieval result and the persisted artifact. Give fixtures unique per-index markers so the spot checks are unambiguous. Precedent: .opencode/test/consolidate-dispatch.test.ts run_findings_overflow and consolidated_findings_overflow pin keep-first via `findings[511].description === "Finding 511"` plus first-dropped-absent checks; the RD-FR-054 proposals-overflow test initially omitted them (PR 949 review feedback, thread PRRT_kwDORVoNbc6zVoG8).

## review-verdict-20261102T043550-jay-flowers

Issue #571 triage (Architect persona): the review-verdict schema registry carries TWO versions — schemas/review-verdict/v1.0.0.schema.json and v2.0.0.schema.json — and v2.0.0 is the canonical active one (finalize_review_dispatch emits version-2 decision data; v2 adds INCONCLUSIVE/UNAVAILABLE council verdicts, maxItems bounds, and a shared $defs/finding). Proposals that change the finding shape must target v2.0.0's $defs/finding, where one edit covers both persona_verdicts[].findings and unresolved_findings (v1.0.0 instead duplicates the finding object in two places). Both schema versions set additionalProperties:false on findings, and the same shape is enforced in plugin-side finding contracts (submit_review_findings Zod validation, dispatch finalize payload), so an optional rule_id field must be added at every finding definition in the pipeline or child reviewers cannot emit it end-to-end. Verified supporting fact: every convention-pack rule prefix in the ecosystem is exactly 2 uppercase letters + 3 digits (CS, AP, SC, TC, DR, CP, CI, VB, TD, BA, PR, FA, FT, MP, DE, RV, TA, CR), so the pattern ^[A-Z]{2,3}-[0-9]{3}$ proposed in issue #571 accepts all existing rule IDs.

