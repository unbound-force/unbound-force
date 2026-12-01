---
tier: draft
compiled_at: 2026-12-01T21:35:08Z
compiled_by: dewey-distill-auto
sources:
  - golden-tests-20261020T165718-jay-flowers
  - golden-tests-20261020T192357-jay-flowers
  - structural-pinning-20261022T225033-jay-flowers
  - seam-verification-20261023T162201-jay-flowers
  - seam-verification-20261023T182909-jay-flowers
  - seam-verification-20261023T202056-jay-flowers
  - seam-verification-20261023T202104-jay-flowers
  - seam-verification-20261023T204416-jay-flowers
  - seam-verification-20261023T211820-jay-flowers
  - seam-verification-20261024T150855-jay-flowers
  - bug-patterns-20261101T213520-jay-flowers
  - gh-cli-20261101T213517-jay-flowers
  - gh-cli-20261102T194540-jay-flowers
  - golden-tests-20261031T133104-jay-flowers
  - golden-tests-20261101T234042-jay-flowers
  - issue-triage-20261102T031744-jay-flowers
  - review-process-20261025T203426-jay-flowers
  - seam-verification-20261025T195213-jay-flowers
  - seam-verification-20261025T203423-jay-flowers
  - seam-verification-20261101T234033-jay-flowers
  - seam-verification-20261101T234039-jay-flowers
  - seam-verification-20261102T045333-jay-flowers
  - seam-verification-20261104T151636-jay-flowers
  - seam-verification-20261104T151639-jay-flowers
  - seam-verification-20261104T151642-jay-flowers
  - tolerant-gh-runner-20261103T105809-jay-flowers
  - workflow-state-management-20261025T164514-jay-flowers
topic: seam-verification
synthesis_model: gpt-6.2-sol
---

# Seam Verification

## DE-007: Verify all three layers

Scope seam-verification tasks from DE-007’s three named layers, not from an assertion surface such as “with tests.” A checked task does not prove that all three layers are covered. For each affected plugin, name the concrete suite or audit for each layer. [issue-triage-20261102T031744-jay-flowers, seam-verification-20261104T151636-jay-flowers, seam-verification-20261104T151639-jay-flowers]

1. **Registration surface.** Use `registration-surface.test.ts` and verify parity between the canonical `.opencode/plugins/uf-workflow/` copy and the embedded `internal/scaffold/assets/opencode/plugins/uf-workflow/index.ts` copy. The live-registry iteration covers new tools without a per-tool enumeration; mirror parity still needs to be checked. [issue-triage-20261102T031744-jay-flowers]
2. **Documented output shape.** Use `golden-output-shape.test.ts` to pin both success and failure envelopes, including the error status and retryable flag. Pin conditional behavior as well: for example, `generate_pr_body` emits `Closes #N` only when `originating_issue` is provided. [issue-triage-20261102T031744-jay-flowers]
3. **Round-trips.** Exercise the real write→read or producer→consumer path, such as `uf.finale.md` consuming the body returned by `generate_pr_body`. For a read-only tool with no applicable round-trip, record an explicit N/A; a new reader over an existing persisted artifact is not N/A just because it does not write. [issue-triage-20261102T031744-jay-flowers, seam-verification-20261104T151639-jay-flowers]

For plugin-tool extractions under Constitution Principle VI / DE-001, “Tests added” and “`make plugin-test` passes” can satisfy the governance-controlled 94% statements floor while leaving failure envelopes and conditional behavior unverified. Use the three layers shipped in PR #745 as test-task extension points rather than treating the floor as contract coverage. [issue-triage-20261102T031744-jay-flowers]

Registry-driven suites auto-cover new tools; enumeration-driven suites for terminal-write hygiene, terminal-output pinning, and per-tool error codes can stay green while omitting them. Grep the test directory for a sibling tool: any suite naming the sibling but not the new tool is a gap.

For multi-variant rendered output such as `format_unleash_exit` and its eight exit variants, parametrize the **expected output**, not just the inputs, and assert at least one variant-specific marker per case. Skeleton-only assertions leave variant selection unpinned even when registration, envelope, and library tests pass. When auditing a coverage claim, first compare it with what the covering suite says it exercises: divergence between independently authored records already corroborates a finding.

## Census discipline and current drift

Adding a documented tool-call site is a census event. In the same commit, refresh anchors and counts in all three known locations: `.opencode/test/golden-output-shape.test.ts`, sibling suites such as `.opencode/test/dispatch-review-runs.test.ts`, and `openspec/changes/seam-verification/metrics.md`, which the golden suite names as its fixture source. Reconcile the fixture inventory, exclusion record, per-command totals, task-2.2 and per-plugin attribution, discovered/pinned/uncovered totals, suite header, census comments, and describe titles. [golden-tests-20261031T133104-jay-flowers, seam-verification-20261101T234033-jay-flowers, seam-verification-20261102T045333-jay-flowers]

After any command-file insertion or deletion, derive the refresh scope from a fresh repo-wide search, not a remembered file list. For example, run `rg 'uf\.[a-z-]+\.md:[0-9]' .opencode openspec/ docs/ .uf/`, or search for the specific `<command-file>.md:` prefix. Verify each anchor against the actual call site in the command file, not against another label. The `address-feedback-diff-path-producer` change updated test labels to 339/363/541/801 while the census retained 314/338/473/733; `forward-aggregate-correlation-id` repeated the omission across all five edited commands. [golden-tests-20261031T133104-jay-flowers, seam-verification-20261025T195213-jay-flowers]

Treat the census header and its anchors as one unit. Test-name annotations and banners are display labels, not assertions, so partial refreshes pass CI. The proposed durable fix is an executable consistency check that parses census-comment pairs and `[command.md:NNN]` test-name labels and verifies them against the actual documented sites. Until that check exists, review every shifted reference explicitly. When a PR also records a defect in the present tense, use the diff’s changed-line accounting to check whether the fix actually landed. [seam-verification-20261025T203423-jay-flowers, golden-tests-20261031T133104-jay-flowers, review-process-20261025T203426-jay-flowers]

For a count disagreement, enumerate the sites behind each number and count executable site tests, not prose banners. Use the command files and the task-2.1 inclusion rule to establish the inventory, including sites none of the records counted. A describe label can correctly describe the tests in its block without proving that the whole inventory is complete. [golden-tests-20261101T234042-jay-flowers, seam-verification-20261101T234033-jay-flowers, seam-verification-20261101T234039-jay-flowers, seam-verification-20261102T045333-jay-flowers]

### Open census reconciliation: issue #823

- The review-dispatch block actually exercises **15** sites: seven `plan_review_dispatch`, three `consolidate_dispatch`, two `finalize_review_dispatch`, and one each for `acquire_sibling_evidence`, `prepare_lesson_learning`, and `capture_review_diff`. The describe title at line 1112 is correct; the line 1036 banner and the file-header attribution at line 60 omit `capture_review_diff` (`uf.unleash.md:620`, tested at line 1386). [golden-tests-20261101T234042-jay-flowers, seam-verification-20261101T234033-jay-flowers, seam-verification-20261102T045333-jay-flowers]
- The `metrics.md` inventory reports 47 sites and counts 18 for `uf.unleash.md` without `capture_review_diff`. Its finale attribution is still eight versus the suite’s nine, and its baseline says the golden suite “covers the other 43” versus the golden header’s “44 of the 48.” The registry’s 47-site count also predates `uf_finale_base_state` (`uf.finale.md:132`) and `fetch_pr_review_context` (`uf.address-feedback.md:172`). [golden-tests-20261101T234042-jay-flowers, seam-verification-20261101T234033-jay-flowers, seam-verification-20261101T234039-jay-flowers]
- Neither printed total is a reconciled census. The November triage identified **49 as likely**, not verified; resolve `capture_review_diff` under the task-2.1 inclusion rule, rebuild the totals from the command files, and update all three locations in one commit. [golden-tests-20261101T234042-jay-flowers, seam-verification-20261101T234033-jay-flowers, seam-verification-20261101T234039-jay-flowers]

## Persistence and consumption seams

A new reader over a persisted artifact needs a connecting test even when the producer and reader share a payload schema. Write through the production tool with provenance into a scratch root, read back through the production reader, and assert the sections consumers depend on. Hand-built envelopes test the reader in isolation; assertions through `readFile` and bare `JSON.parse` test the write path but bypass strict reader validation. Neither pins the persisted envelope, `artifact_type`, or `<correlation_id>.json` filename convention across both sides. [seam-verification-20261104T151636-jay-flowers, seam-verification-20261104T151639-jay-flowers, seam-verification-20261104T151642-jay-flowers]

PR #949’s `read_dispatch_artifact` shared the finalizer’s Zod payload schema, but its reader fixtures omitted production envelope fields such as `version`, `timestamp`, `schema_version`, and `context`. The existing `finalize_review_dispatch` → `parseReviewDispatchArtifact` scenario was a shipped round-trip precedent, but it covered the resume consumer’s lenient subset, not the new strict reader or its section service. Review caught DE-007 Layer 3 missing while the other two layers were covered. [seam-verification-20261104T151636-jay-flowers, seam-verification-20261104T151639-jay-flowers, seam-verification-20261104T151642-jay-flowers]

When a command template starts passing a field inside an existing structured parameter, inspect the schema, `execute()` reconstruction, and persistence helper. PR #815 placed `iteration` inside checkpoint `phase`: Zod’s default strip mode removed keys outside `number`/`verdict`/`inventory`, `execute()` reconstructed only those declared fields, and `upsertCheckpointStep` persisted only `{verdict, inventory, recorded_at}`. The call still succeeded, and scaffold `strings.Contains` pins verified the instruction rather than persistence. The quick-gate `data.iteration` and Step 6 `code-review-preflight` wiring worked because free-form `data` is JSON-parsed and merged into `state.data` with `Object.assign`. Use a supported parameter or extend the structured path, and pin the real write→read behavior rather than the template text. [workflow-state-management-20261025T164514-jay-flowers]

Failure-envelope hardening must wire the consuming command branch, scaffold mirror, and spec scenario in the same increment. An emitted-but-unconsumed code is an incomplete fix. `BASE_SYNC_COUNT` is now consumed in `uf.finale.md` section 4. Grep the consuming command and spec for the tool’s existing failure codes and extend every relevant branch list in the same edit.

## External CLI contracts

Separate the tool’s normalized output contract from the installed CLI’s request and response schema. In issue #895, the finale-token-reduction spec’s `failedChecks: [{name, conclusion, url}]` was transcribed into `gh pr checks --json name,state,conclusion,detailsUrl`. GitHub CLI 2.91.0 exposes `name,state,bucket,link` for that command and rejects unsupported requested fields before emitting JSON. The poller also classified REST-style conclusions (`SUCCESS`/`NEUTRAL`/`SKIPPED`), while the host-side `fetch_pr_checks` already parsed `bucket`/`state` and failed closed on unknown buckets. The original `GH_CLI_ERROR` taxonomy anticipated CLI absence or auth failure, not a valid CLI rejecting an invalid field. [bug-patterns-20261101T213520-jay-flowers, gh-cli-20261101T213517-jay-flowers]

Map the verified external fields explicitly into the tool’s public shape; a normalized `conclusion` field need not be renamed just because `gh` does not accept it as a request field. Reconcile plugin code, the spec contract, command docs, and golden tests. Pin the real CLI assumption so incompatible releases fail CI: a mock that returns the invented schema, or a golden test that asserts the invalid invocation, only preserves the mistake. Prefer a shared parser when host and plugin tools consume the same CLI output. [bug-patterns-20261101T213520-jay-flowers, gh-cli-20261101T213517-jay-flowers]

Verify **both** the field list and the runner at every `gh pr checks` call site. Pending checks exit 8 and failing checks exit 1 while still returning authoritative JSON on stdout. Treat stdout that parses as a JSON array as data on **any** exit code, using a tolerant runner rather than losing the output through `execSync` or a throwing `runGhCommand` path. The review-dispatch advisory `ci_checks` sub-call initially degraded to empty on the invalid field and still degraded on non-green PRs after a field-only swap, even though the finale poller got both fixes. Write acceptance scenarios for pending and failing checks; a green-only scenario misses precisely the cases where the signal matters. [gh-cli-20261101T213517-jay-flowers, gh-cli-20261102T194540-jay-flowers]

If tolerant-runner logic is duplicated, compare the full guard around each marker, including scaffold copies—not just the marker regex. In PR #927, review-dispatch required empty stdout before recognizing the no-checks stderr marker (FPR-FR-017), while the finale poller honored it on any non-array stdout. The twins behaved identically on verified `gh` shapes, so the mismatch stayed LOW, but the looser guard was on the path that gates the finale’s CI watch. Keep the verified conjunction of stdout shape, exit code, and marker regex symmetric unless the design explicitly records why it differs. [tolerant-gh-runner-20261103T105809-jay-flowers]

## Open value-invariant gap

Validate a documented value invariant through the full production chain: exec throws, parsing, coercion, and defaults. If `behindBy` decides the sync gate and must not silently read as zero, a successful exec with unparseable output must not turn into that sentinel.

- Still open (LOW): `parseInt(x, 10) || 0` at `uf-finale/index.ts:312/314` and `379/385` can suppress the gate the `BASE_SYNC_COUNT` envelope protects. Real `git rev-list --count` always emits an integer, making the path near-impossible with real Git. Fix shape: check `Number.isFinite` and route parse failures to the same failure code.

## History

- **2026-10-20:** The golden-suite depth audit found eight of 43 sites pinned only at skeleton depth. In PR #783, `metrics.md` claimed 47/47/0 while the golden header said “43 of the 47 documented sites.” The four `dispatch_review_runs` sites were deferred to one #735 golden test that exercised only triage mode.
- **2026-10-22 — issue #777, `spec-review-per-finding-gate`:** Derive structural pins scenario by scenario from the spec’s MUST sentences and THEN clauses, not from the design’s feature inventory. FR-001’s requirement to print the finding above the question tool went unpinned; anything unmapped is a coverage gap by construction.
- **2026-10-23 — PR #812, `rebase-upstream-before-push`:** `uf_finale_base_state` shipped documented at `uf.finale.md:132` and unit-tested, but task 3.2 was checked off against nine-tool registration lists while the golden census stayed at eight finale sites. Factory unit tests skipped the `loadRegistry` + `mockGit` execution path that Layer 2 verifies. Iteration 2 added the golden test; council iteration 3 found the terminal-write regression suite still covering eight of nine tools, leaving the `plugin-terminal-hygiene` invariant unpinned for the new tool’s five exec calls. The follow-up closed finale coverage to nine of nine.
- **PR #812 anchor follow-up:** The refresh left three test-name anchors off by seven and a stale eight-site banner above a describe renamed to nine. [seam-verification-20261025T203423-jay-flowers] Roughly 42 lines of label drift had accumulated in test labels and registry references before `address-feedback-diff-path-producer` updated only the tests.
- **PR #812 failure-envelope follow-up:** Commit `8359baa` added the retryable `BASE_SYNC_COUNT` envelope with unit tests, but `/uf.finale` step 4 branched only on `BASE_SYNC_FETCH` and the finale-base-sync spec covered only “Fetch fails offline.” The new code fell through to the generic “if any step fails, stop” guardrail, blocking the finale on a freshness check that step 4 says must never block.
- **2026-10-24:** The value-invariant audit found that `|| 0` converts a `NaN` parse result into `behindBy: 0`. Zero-exit garbage output could therefore skip the gate, producing the exact silent zero the code comment forbids.
- **2026-10-25 audit:** `BASE_SYNC_COUNT` was consumed in `uf.finale.md` section 4. The recorded census was 44 of 48 golden sites, with the four `dispatch_review_runs` sites pinned per input variant in `dispatch-review-runs.test.ts` and nine finale sites in the golden registry. The coercion gap and residual census drift remained open.
- **2026-10-25 — PR #829, `quick/fix-push-state-catch-to-zero`:** An eight-line `PUSH_SYNC_COUNT` insertion at `uf.finale.md:174` shifted four anchors. The refresh moved `pr_context` 204→212, `create_pr` 262→270, and `ci_poll` 270→278, but left `uf_finale_return_to_main` labeled `[uf.finale.md:349]` at golden test line 1020 while the census comment and source said 357. The golden file’s `+5/-5` accounted for the comment and three changed test-name annotations; the same PR’s learning recorded the fourth defect, but the diff did not fix it. [seam-verification-20261025T195213-jay-flowers, seam-verification-20261025T203423-jay-flowers, review-process-20261025T203426-jay-flowers]
