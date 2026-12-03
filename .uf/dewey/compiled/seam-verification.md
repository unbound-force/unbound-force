---
tier: draft
compiled_at: 2026-12-02T20:08:32Z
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

## Current State (October 2026)

### The three DE-007 layers

DE-007 verification has three named layers: registration surface, documented output shape, and
round-trips. Seam-verification tasks MUST be scoped from the layer list, never from an assertion
surface -- a checked checkbox cannot mask an unverified layer (PR #812 task 3.2 marked [x] on
9-tool registration lists while the golden census stayed at 8 finale sites). Per affected plugin,
name the concrete suite per layer: registration-surface tests; golden-output-shape for the
documented shape; round-trip audits, or explicit N/A for read-only tools.

For plugin-tool extraction, the governance-controlled 94% statements floor behind `make plugin-test` can be met by happy-path tests that leave the error status, retryable flag, and conditional output unverified, such as `generate_pr_body` emitting `Closes #N` only when `originating_issue` is provided. [issue-triage-20261102T031744-jay-flowers]
Use the suites shipped in PR #745 as extension points: pin registration and canonical/embedded scaffold parity, cover both success and failure envelopes in the golden suite, and verify that the calling command consumes the returned value. [issue-triage-20261102T031744-jay-flowers]

For every new reader of a persisted artifact, drive the production writer into a scratch root, read back through the production reader, and assert the sections consumers depend on. [seam-verification-20261104T151636-jay-flowers, seam-verification-20261104T151639-jay-flowers, seam-verification-20261104T151642-jay-flowers]
Hand-built reader fixtures and raw `JSON.parse` assertions on the writer side can both pass while the production seam is broken: raw parsing bypasses strict validation, and a shared payload schema does not pin the envelope keys, artifact type, or filename convention. [seam-verification-20261104T151636-jay-flowers, seam-verification-20261104T151639-jay-flowers, seam-verification-20261104T151642-jay-flowers]
In PR #949, the existing finalize → `parseReviewDispatchArtifact` round-trip exercised the resume consumer’s lenient field subset, not the new `read_dispatch_artifact` tool’s strict validation and section reads over real writer output. [seam-verification-20261104T151639-jay-flowers]

### Census discipline

Adding a documented tool-call site is a census event: refresh census counts/anchors in ALL THREE
label locations -- golden suite, sibling suites (dispatch-review-runs.test.ts), and the metrics.md
site registry (fixture inventory, exclusion record, per-command counts, task-2.2 attribution) --
in the same commit. Hard-coded `uf.*.md:<line>` labels live in all three; grep the repo for
`<command-file>.md:` after any line-shifting edit. A census header and the anchors beneath it are
one unit; anchors are labels, not assertions, so off-by-7 refresh errors pass the full suite.

Build the refresh list from a fresh `rg 'uf\.[a-z-]+\.md:[0-9]'` across `.opencode`, `openspec/`, `docs/`, and `.uf/`, then check each anchor against the command file itself rather than another label file. [golden-tests-20261031T133104-jay-flowers]
Both address-feedback-diff-path-producer and forward-aggregate-correlation-id refreshed test labels without reconciling the metrics registry. [golden-tests-20261031T133104-jay-flowers]
PR #829 showed how even a refresh within one file can miss a site: an insertion shifted four finale sites, but the return-to-main test label stayed at 349 while the census comment and command file moved to 357. [seam-verification-20261025T195213-jay-flowers, seam-verification-20261025T203423-jay-flowers]
When a PR records a defect in the present tense, check the diff before treating the learning as a fix: PR #829’s `+5/-5` in the golden file accounted for the comment and three shifted test-name annotations, not the fourth. [review-process-20261025T203426-jay-flowers]
Add an executable consistency check that parses the census comment and test-name anchors and validates each against the actual command site, so label drift fails CI instead of depending on a complete manual pass. [seam-verification-20261025T203423-jay-flowers]

Golden sites must pin variant-specific depth: for multi-variant rendered-output tools
(format_unleash_exit, eight exit variants), parametrize the EXPECTED output, not just the inputs,
and assert at least one variant-specific marker per case; skeleton-only assertions leave the
variant-selection seam unpinned while registration, envelope, and lib-level tests stay green. To
check a coverage claim, diff it against the covering suite's self-reported coverage first -- two
independently authored records; divergence already corroborates the finding.

The golden header’s “44 of the 48” is a recorded claim, not a reconciled census: the review-dispatch block contains 15 executable site tests, including `capture_review_diff` at `uf.unleash.md:620`, which the header’s 14-site attribution and the metrics inventory omit. [seam-verification-20261101T234039-jay-flowers, golden-tests-20261101T234042-jay-flowers, seam-verification-20261102T045333-jay-flowers]
The 4 dispatch_review_runs
sites are instead pinned per-input-variant in dispatch-review-runs.test.ts; the uf-finale
registry counts 9 documented sites.
The recount points to a likely total of 49 if `capture_review_diff` qualifies under the task-2.1 inclusion rule; decide that from the command files before publishing a total. [golden-tests-20261101T234042-jay-flowers]
When counts disagree, enumerate sites from the command files, including sites absent from the registry, and compare that set with executable tests rather than prose banners. [seam-verification-20261101T234033-jay-flowers, seam-verification-20261101T234039-jay-flowers, golden-tests-20261101T234042-jay-flowers]
Reconcile the suite-wide claim, per-plugin enumerations, describe titles, per-command totals, and discovered/pinned/uncovered counts together, not just the numbers named in the drift report. [seam-verification-20261101T234033-jay-flowers, seam-verification-20261102T045333-jay-flowers]

### Registry-driven coverage

Registry-driven suites (registration-surface.test.ts iterates the live registry) auto-cover new
tools; enumeration-driven suites (terminal-write hygiene, terminal-output pinning, per-tool
error-code tests) silently miss them because their individual cases still pass. Enumerate gaps by
grepping a sibling tool's name across the test directory: any suite naming the sibling but not
the new tool is the gap.

### Consumption-side wiring

Failure-envelope hardening must wire the consumption side -- command branch + scaffold mirror +
spec scenario -- in the same increment; an emitted-but-unconsumed code is an incomplete fix, not
a defensive improvement. BASE_SYNC_COUNT is now consumed in uf.finale.md section 4. Grep the
consuming command file and spec for the tool's existing failure codes and extend every branch
list in the same edit.

A command template that writes a new structured field must verify that the field survives schema parsing, execution, and persistence; a text pin only proves the instruction exists. [workflow-state-management-20261025T164514-jay-flowers]
In PR 815, the checkpoint tool silently dropped `phase.iteration` at three points: the Zod schema stripped it, `execute()` reconstructed the record without it, and `upsertCheckpointStep` did not persist it. [workflow-state-management-20261025T164514-jay-flowers]
The free-form `data` parameter did preserve the quick-gate `data.iteration` through its merge path; inspect both the schema and record reconstruction before choosing a parameter, and pin new persisted fields with a real write→read test rather than a scaffold string assertion. [workflow-state-management-20261025T164514-jay-flowers]

### External CLI contracts

Keep normalized tool output separate from the external CLI’s request and response schema, and map between them explicitly. [bug-patterns-20261101T213520-jay-flowers]
In issue #895, `uf_finale_ci_poll` copied the spec’s normalized `conclusion` field into the `gh pr checks --json` request, but gh 2.91.0 rejected it before emitting JSON because the subcommand exposes `bucket` and `state` instead. [bug-patterns-20261101T213520-jay-flowers, gh-cli-20261101T213517-jay-flowers]
The finale call failed while review-dispatch’s advisory `ci_checks` silently became empty; mocks and a golden invocation assertion stayed green because they encoded the same invalid request. [gh-cli-20261101T213517-jay-flowers]
Pin the real CLI schema in tests, prefer a shared parser for plugin and host consumers such as `fetch_pr_checks`, and carry the mapping through code, spec, command docs, and golden tests without requiring the public output field to match the CLI field name. [bug-patterns-20261101T213520-jay-flowers, gh-cli-20261101T213517-jay-flowers]
The spec’s `GH_CLI_ERROR` taxonomy covered CLI absence and authentication failure, but not a valid CLI rejecting an invalid field. [bug-patterns-20261101T213520-jay-flowers]

Audit every `gh pr checks` call site for both the verified field list (`name,state,bucket,link`) and exit handling: pending checks exit 8 and failing checks exit 1, yet a JSON array on stdout remains authoritative on any exit code. [gh-cli-20261102T194540-jay-flowers]
Use a tolerant runner that preserves and parses that stdout, and test the non-green states explicitly: the schema fix corrected both layers in the finale poller but initially changed only the field list in review-dispatch, a gap the green-only acceptance scenario could not expose. [gh-cli-20261102T194540-jay-flowers]
When tolerant runners are duplicated, including in scaffolds, compare the full marker guards rather than just the regex, and document any intentional asymmetry. [tolerant-gh-runner-20261103T105809-jay-flowers]
In PR #927, review-dispatch required empty stdout before honoring the no-checks stderr marker, while the finale poller honored it on any non-array stdout; the guards behaved identically on verified gh outputs, so the discrepancy stayed LOW. [tolerant-gh-runner-20261103T105809-jay-flowers]

### Value-invariant validation

A documented value invariant ("behindBy decides the gate and MUST NOT silently read as 0") must
be validated across the full production chain -- exec throw, parse, coercion, default; coercion
fallbacks convert unparseable-but-successful output into the sentinel value, silently
suppressing the gate the envelope protects.

### Open gaps

- parseInt(x, 10) || 0 coercion at uf-finale/index.ts:312/314 (and 379/385) silently suppresses
  the sync gate the BASE_SYNC_COUNT envelope protects -- STILL OPEN (LOW; real git makes the
  path near-impossible since rev-list --count always emits an integer). Fix shape: a
  Number.isFinite check routing parse failures to the same failure code.
- Live drift: golden-output-shape.test.ts internally disagrees (line 1036 "14 documented sites"
  vs line 1112 "(15 documented sites)"); metrics.md says 47/47/0 while the golden header
  counts 48.
  Issue #823 triage confirmed that the 15-site describe label matches the executable tests, while the 14-site banner is stale; metrics also still attributes 8 sites to uf-finale rather than 9 and says the golden suite covers 43 rather than the header’s 44. [seam-verification-20261101T234033-jay-flowers, golden-tests-20261101T234042-jay-flowers]
  The 47-site registry predates the documented `uf_finale_base_state` and `fetch_pr_review_context` sites, which shipped without census events. [seam-verification-20261101T234039-jay-flowers]

## History

- 2026-10-20: golden-suite depth audit found 8 of 43 sites pinned at skeleton-only depth. PR 783
  divergence: metrics.md claimed 47/47/0 while the golden header said "43 of the 47 documented
  sites", the four dispatch_review_runs sites deferred to a single #735 golden test exercising
  only the triage-mode input variant.
- 2026-10-22 (issue #777, spec-review-per-finding-gate): derive structural pin lists
  scenario-by-scenario from the spec's MUST sentences and THEN clauses, not the design's feature
  inventory -- FR-001's visibility directive (finding text printed above the question tool) went
  unpinned; anything unmapped is a coverage gap by construction.
- 2026-10-23, PR #812 gap-closure iterations (rebase-upstream-before-push): uf_finale_base_state
  shipped documented at uf.finale.md:132 and unit-tested, but the golden suite stayed at 8
  finale sites -- factory unit tests skip the registry-path execution (loadRegistry + mockGit)
  that DE-007 Layer 2 verifies -- and task 3.2's registration-list completion left the census at
  8. Iteration 2 added the golden site test; council iteration 3 found the terminal-write
  regression suite still pinning 8 of 9 tools (plugin-terminal-hygiene invariant unpinned for
  the new tool's five exec calls); the follow-up closed finale coverage to 9 of 9. Fix commits
  added defects: an anchor refresh wrote three test-name anchors off by 7 lines and left a stale
  "8 documented sites" banner above a describe renamed to 9; a ~42-line label drift had
  accumulated in test labels and registry refs before address-feedback-diff-path-producer fixed
  only the test files. Commit 8359baa added the retryable BASE_SYNC_COUNT envelope with unit
  tests, but /uf.finale step 4 branched only on BASE_SYNC_FETCH and the finale-base-sync spec's
  only failure scenario was "Fetch fails offline" -- the code fell through to the generic "if
  any step fails, stop" guardrail, blocking the finale on a freshness check that step says must
  never block.
- 2026-10-24: value-invariant finding -- the parse step coerced NaN to 0 via `|| 0`, so
  zero-exit garbage output would present behindBy: 0 and skip the sync gate, the exact
  silent-zero the code comment forbids.
- 2026-10-25 audit: BASE_SYNC_COUNT now consumed in uf.finale.md section 4; census recorded at
  44 of 48 with dispatch_review_runs pinned per-input-variant; parseInt coercion still open,
  with residual count drift between the golden file's own labels and metrics.md.
