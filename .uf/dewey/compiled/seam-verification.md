---
tier: draft
compiled_at: 2026-12-21T09:33:58Z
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
  - address-feedback-20261105T154011-jay-flowers
  - address-feedback-20261110T221600-jay-flowers
  - convention-enforcement-20261107T180011-jay-flowers
  - determinism-20261106T211230-jay-flowers
  - determinism-20261110T195030-jay-flowers
  - determinism-20261110T203024-jay-flowers
  - determinism-20261115T053020-jay-flowers
  - determinism-20261115T060853-jay-flowers
  - determinism-20261115T095123-jay-flowers
  - determinism-20261115T110013-jay-flowers
  - determinism-20261115T155303-jay-flowers
  - determinism-20261115T155305-jay-flowers
  - determinism-20261115T162641-jay-flowers
  - determinism-20261115T193017-jay-flowers
  - determinism-20261115T221552-jay-flowers
  - determinism-20261115T230227-jay-flowers
  - determinism-20261115T231102-jay-flowers
  - determinism-20261116T071219-jay-flowers
  - determinism-20261116T125129-jay-flowers
  - determinism-20261116T140935-jay-flowers
  - determinism-20261207T001233-jay-flowers
  - determinism-20261207T001240-jay-flowers
  - determinism-20261207T002446-jay-flowers
  - determinism-20261207T002802-jay-flowers
  - determinism-20261207T005422-jay-flowers
  - determinism-20261207T014716-jay-flowers
  - determinism-20261208T141404-jay-flowers
  - determinism-20261210T212804-jay-flowers
  - dewey-learnings-20261107T195656-jay-flowers
  - eval-harness-20261115T043235-jay-flowers
  - feedback-triage-20261105T154017-jay-flowers
  - feedback-triage-20261107T204112-jay-flowers
  - instruction-lint-20261210T200246-jay-flowers
  - instruction-lint-20261211T171751-jay-flowers
  - issue-triage-20261102T022009-jay-flowers
  - review-dispatch-20261104T155625-jay-flowers
  - review-dispatch-20261104T155630-jay-flowers
  - review-dispatch-20261105T150354-jay-flowers
  - review-dispatch-20261110T151936-jay-flowers
  - review-dispatch-20261115T105849-jay-flowers
  - determinism-20261115T101859-jay-flowers
  - determinism-20261116T081926-jay-flowers
  - determinism-20261116T084236-jay-flowers
  - determinism-20261116T142811-jay-flowers
  - determinism-20261125T002206-jay-flowers
  - determinism-20261125T010358-jay-flowers
  - determinism-20261214T211841-jay-flowers
  - determinism-20261215T205559-jay-flowers
  - seam-verification-20261106T211243-jay-flowers
  - seam-verification-20261108T180833-jay-flowers
  - seam-verification-20261108T181502-jay-flowers
  - seam-verification-20261108T192444-jay-flowers
  - seam-verification-20261108T192446-jay-flowers
  - seam-verification-20261108T192449-jay-flowers
  - seam-verification-20261108T213325-jay-flowers
  - seam-verification-20261115T003732-jay-flowers
  - seam-verification-20261115T170033-jay-flowers
  - seam-verification-20261115T171734-jay-flowers
  - seam-verification-20261116T075017-jay-flowers
  - seam-verification-20261206T231407-jay-flowers
  - seam-verification-20261207T012907-jay-flowers
  - seam-verification-20261207T043423-jay-flowers
  - seam-verification-20261207T043424-jay-flowers
  - seam-verification-20261207T132751-jay-flowers
  - seam-verification-20261207T223809-jay-flowers
  - seam-verification-20261215T142556-jay-flowers
  - seam-verification-20261217T160555-jay-flowers
  - test-infrastructure-20261109T202733-jay-flowers
  - determinism-20261217T181718-jay-flowers
  - determinism-20261217T194101-jay-flowers
  - determinism-20261219T222046-jay-flowers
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

The mandatory named seam task applies to prose→tool migrations that create or change a registration seam; for a behavior-only refinement with unchanged registration, verify the affected sample or output shape, documented envelope, and write→read path through the normal test tasks rather than requiring an unchanged registration test to be edited. [determinism-20261115T231102-jay-flowers]
For migrations and widened tool contracts, explicitly account for registration and input-schema parity, documented output shape, and write→read in `tasks.md`; requirement-by-requirement behavior tasks can pass while omitting registration, and new result-field contract tests can leave persisted fields untested through a later reader such as `get_progress`. [determinism-20261115T193017-jay-flowers, determinism-20261115T053020-jay-flowers]
Map each layer to what actually pins the changed contract: generic `registration-surface.test.ts` enumeration and `scratch-smoke.test.ts` name lists need not change for an output key or enum extension they do not pin, while parameter-specific locks, `summary-retrieval.test.ts` compact-result key order and `SUMMARY_LIMITS` literals, and `golden-output-shape.test.ts` documented call-site pins may need targeted updates. [determinism-20261115T162641-jay-flowers]
Make completion falsifiable under Principle IV and MP-019 by naming test files, the unit/integration/e2e split, and applicable targets or floors such as the 94% plugin-suite statements floor; an omitted round-trip task is a MEDIUM auto-fix at spec review, whereas shipping an applicable unverified round-trip is a CRITICAL seam failure. [determinism-20261207T002446-jay-flowers, determinism-20261115T053020-jay-flowers]

At spec review, fixing or extending an existing tool’s internal procedure is a tool→tool modification, not a prose→tool migration, so the three DE-007 layers are not triggered as a unit. [determinism-20261217T181718-jay-flowers]
Task behavioral regression tests for the new procedure and update the golden test if it pins the changed command form or envelope, including a mock regex for a changed gh call shape; leave unchanged registration under the generic registration test and omit a round-trip task if the tool writes no state a later call reads back. [determinism-20261217T181718-jay-flowers]
The fix-finale-fork-detection tasks 2.1/2.2 scoped verification to the touched seams of `uf_finale_pr_context`, whose registration at uf-finale/index.ts:1247 and return contract stayed unchanged. [determinism-20261217T181718-jay-flowers]
Before implementation begins, an empty seam list is expected; the plan’s test tasks are the evidence of record at spec review. [determinism-20261217T181718-jay-flowers]

Treat a checked task as a completion claim that resume detection, phase gates, and audits rely on; under MP-019, check it off only after mapping each layer the task names to a shipped test that can fail if the contract breaks. [seam-verification-20261207T043423-jay-flowers, seam-verification-20261207T043424-jay-flowers]

For plugin-tool extraction, the governance-controlled 94% statements floor behind `make plugin-test` can be met by happy-path tests that leave the error status, retryable flag, and conditional output unverified, such as `generate_pr_body` emitting `Closes #N` only when `originating_issue` is provided. [issue-triage-20261102T031744-jay-flowers]
Use the suites shipped in PR #745 as extension points: pin registration and canonical/embedded scaffold parity, cover both success and failure envelopes in the golden suite, and verify that the calling command consumes the returned value. [issue-triage-20261102T031744-jay-flowers]

For a DE-001 prose→tool extraction, override the mock harness defaults in separate tests for authentication failure, an empty lookup, and each endpoint’s read failure; otherwise the default fixtures can send every test past those branches. [seam-verification-20261115T171734-jay-flowers]
In PR #1077, `assess-prior-review-staleness.test.ts` never overrode `auth status` or returned a URL-less `pr view`, leaving the `gh_auth_failed` and empty-repository envelopes unpinned even though other errors were tested. [seam-verification-20261115T171734-jay-flowers]
Pin documented mappings at the handler, not just in the library: a library test for a `null` count cannot verify the handler’s `{count: "unknown", warning}` output. [seam-verification-20261207T043423-jay-flowers]

For every new reader of a persisted artifact, drive the production writer into a scratch root, read back through the production reader, and assert the sections consumers depend on. [seam-verification-20261104T151636-jay-flowers, seam-verification-20261104T151639-jay-flowers, seam-verification-20261104T151642-jay-flowers]
Hand-built reader fixtures and raw `JSON.parse` assertions on the writer side can both pass while the production seam is broken: raw parsing bypasses strict validation, and a shared payload schema does not pin the envelope keys, artifact type, or filename convention. [seam-verification-20261104T151636-jay-flowers, seam-verification-20261104T151639-jay-flowers, seam-verification-20261104T151642-jay-flowers]
In PR #949, the existing finalize → `parseReviewDispatchArtifact` round-trip exercised the resume consumer’s lenient field subset, not the new `read_dispatch_artifact` tool’s strict validation and section reads over real writer output. [seam-verification-20261104T151639-jay-flowers]

When a tool newly reads a field stamped by another tool, separate writer and reader assertions pin the seam only compositionally: the writer can rename the key and update its own tests while the reader’s hand-seeded fixtures still pass with the old key. [determinism-20261219T222046-jay-flowers]
If the field discharges a pause, that mismatch can fail closed and repeatedly pause the workflow or re-ask the human without failing a test. [determinism-20261219T222046-jay-flowers]
Close the gap with one continuous test that produces the field through the writer tool and asserts the reader’s behavior, reusing the writer setup from a sibling suite when available. [determinism-20261219T222046-jay-flowers]
In PR #1619, `spec-review-advisory-discharge.test.ts` hand-seeded `data.human_decision_ref`, while `spec-review-escalated-advisory.test.ts` at lines 489-527 already wired `createCheckpointTool` to stamp it; a single checkpoint→relay test would pin the two sides to each other. [determinism-20261219T222046-jay-flowers]

When a round-trip substitutes a fake for an external service, make the fake stateful: have the mutation update a thread-ID-to-resolved map and derive the subsequent count from that same map, rather than returning a canned count that would pass even if the mutation did nothing. [seam-verification-20261207T043423-jay-flowers, seam-verification-20261207T043424-jay-flowers]

For enumerated selectors, modes, or error codes, derive cases from the production branches and full requirement domain, not just the scenario list; for each section selector, require an in-bounds request with distinctive nonempty entries and assert the reader’s own contract, such as full findings with `run_ids` rather than compact summary projections. [review-dispatch-20261104T155625-jay-flowers, review-dispatch-20261104T155630-jay-flowers]
In PR #949 all three RD-FR-057 scenarios passed, but none requested `advisories`, and `findings` was requested only beyond the end, where another equal-length section would also return an empty page; seed entries when the sample itself has none. [review-dispatch-20261104T155625-jay-flowers, review-dispatch-20261104T155630-jay-flowers]
Schema validation of a source payload does not pin a hand-built projection: assert every documented field and deterministic value with `toMatchObject` and assert the exact key set with `Object.keys` to catch additions as well as omissions. [review-dispatch-20261105T150354-jay-flowers]
The initial PR #949 summary test pinned 6 of 11 fields, leaving `mode`, `verdict_reason`, `run_counts`, `coverage`, and `workflow_result` unverified. [review-dispatch-20261105T150354-jay-flowers]

### Census discipline

Adding a documented tool-call site is a census event: refresh census counts/anchors in ALL THREE
label locations -- golden suite, sibling suites (dispatch-review-runs.test.ts), and the metrics.md
site registry (fixture inventory, exclusion record, per-command counts, task-2.2 attribution) --
in the same commit. Hard-coded `uf.*.md:<line>` labels live in all three; grep the repo for
`<command-file>.md:` after any line-shifting edit. A census header and the anchors beneath it are
one unit; anchors are labels, not assertions, so off-by-7 refresh errors pass the full suite.

When a feature PR adds a site outside the existing census and editing another change’s metrics file would violate commit scope, use the checkout-pr-head precedent: put the golden block in a separate `describe` with a comment explaining the placement, then fold the site into `openspec/changes/seam-verification/metrics.md` when that change is finalized or next extended. [test-infrastructure-20261109T202733-jay-flowers]
The checkout-pr-head learning records a “45 of the 49 documented sites” tracking baseline; a separately placed block is outside that count until it is incorporated. [test-infrastructure-20261109T202733-jay-flowers]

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

A registry-driven suite cannot catch a factory that never enters the registry: when a checked-off task claims seam coverage, run `node .opencode/lib/tool-inventory.ts --seams --base <merge-base> --json`, grep for registration call sites, and search `.opencode/test` for the new factory and library export names. [determinism-20261207T001240-jay-flowers, determinism-20261207T002446-jay-flowers]
Also grep for importers of the helper the plan calls the single path; in PR #1402, `internal/reviewthreads/resolve.go` had tests but no outside importers, the TypeScript factories had no registry call sites or TypeScript test references, and live command prose prescribed tools that were absent at runtime despite green CI and checked tasks. [determinism-20261207T014716-jay-flowers, determinism-20261207T001240-jay-flowers, determinism-20261207T002446-jay-flowers]
Tests of a mirror implementation are not evidence for the runtime path that commands actually invoke. [determinism-20261207T001240-jay-flowers]

In the same increment as a new factory, explicitly assert that the live registry contains the tool’s name and documented argument set, following the `correlation_id` lock in `registration-surface.test.ts`. [seam-verification-20261206T231407-jay-flowers]
The 94% statements floor does not detect a production module the test run never loads; grep for test references to new library modules and cross-check an empty inventory against the factories added in the diff and the actual suites named by the seam task. [seam-verification-20261207T012907-jay-flowers]

### Reading seam-inventory evidence

An empty seam list is evidence only within the inventory’s scope: it scans registered plugin tools through registration-file lines and factory ranges, not repo-local CLI changes or library-only changes behind an unchanged registration. [determinism-20261106T211230-jay-flowers, determinism-20261207T001233-jay-flowers, determinism-20261207T005422-jay-flowers]
Cross-check the caller’s changed-file manifest and read the relevant tests: for a repo-local CLI, look for imports in `.opencode/test/*.test.ts`; for a library-only plugin change, verify that registration and documented shape remain pinned and that tests for the changed behavior landed in the increment, then state the evidence scope in the review summary. [determinism-20261106T211230-jay-flowers, determinism-20261207T001233-jay-flowers, determinism-20261207T002802-jay-flowers, determinism-20261207T005422-jay-flowers]
For issue #1401, `.opencode/lib/feedback-replies.ts` changed behavior behind `write_feedback_triage_artifact` with no registry diff; `golden-output-shape.test.ts` still pinned the shape and `feedback-replies.test.ts` verified overlay success with realpath assertions, outside-root refusals, and dangling-link fail-closed behavior. [determinism-20261207T001233-jay-flowers, determinism-20261207T002802-jay-flowers, determinism-20261207T005422-jay-flowers]

In PR #1408, the library-only symlink-policy change correctly returned no seams: `registration-surface.test.ts` still covered registration, `golden-output-shape.test.ts` still pinned the envelope at `uf.address-feedback.md` §4.7, and the retained write→read→next-round test and new overlay test verified persistence, including readback after writing through the accepted link. [seam-verification-20261207T132751-jay-flowers]
For handler-only changes, once the diff confirms registration and input schema are unchanged, audit the arguments for caller-precomputed routing under DE-006 and pin new envelope fields in the same increment, including where they must be absent. [determinism-20261125T010358-jay-flowers]
In PR #1206, `uf_delegate_command` derived `MessageAbortedError` retryability inside the tool from durable state via `readDelegateResumeState` and the `REPORT_RECOVERY_CODES` set, while `unleash-delegate.test.ts` pinned `final_text`, `final_text_source`, `report_diagnostics`, and `resume` on recovery and their absence on non-recovery failures. [determinism-20261125T010358-jay-flowers]

Check the checkout before trusting a delta: if the PR review checkout sits at the base, the inventory diffs the base against itself; if an uncommitted-local review has equal frozen head and base SHAs, working-tree changes are not in the committed delta. [determinism-20261115T230227-jay-flowers, determinism-20261207T002802-jay-flowers]
In either case, an empty list is not a clean result; corroborate against the caller’s manifest, inspect the changed tools and their tests for applicable layers, and state the degraded scope in the review. [determinism-20261115T230227-jay-flowers, determinism-20261207T002802-jay-flowers]

A nonempty report’s `missing` list is also evidence, not a verdict: the inventory recognizes registration and output-shape suites by filename patterns (`/registration-surface/`, `/golden|output-shape/`), and recognizes round-trips by `/round-?trip/` or a qualifying title line pairing the tool name with “round trip”; a behavior-named file may land in `other`, and a round-trip inside a golden suite may still be credited only as output shape. [determinism-20261110T195030-jay-flowers, determinism-20261115T095123-jay-flowers, determinism-20261115T110013-jay-flowers, determinism-20261116T071219-jay-flowers, determinism-20261115T221552-jay-flowers]
Before filing a missing-layer finding, read the referenced test bodies, including dedicated, stateful integration, and golden suites; look for execution through the registered surface, exact documented-field pins, and persistence through the real writer or recording primitive followed by the real reader. [determinism-20261110T195030-jay-flowers, determinism-20261115T155303-jay-flowers, determinism-20261115T221552-jay-flowers, determinism-20261208T141404-jay-flowers, determinism-20261210T212804-jay-flowers]
For example, `read-dispatch-artifact.test.ts` pinned the errors-section return field-by-field and checked the exact key set despite an output-shape flag, while `consolidate-dispatch.test.ts` supplied the writer→reader test; in PR #1442, `review-pr-headless.test.ts` supplied registered executions, documented-field pins, and render→parse and file write→read checks despite the missing-layer report. [determinism-20261115T221552-jay-flowers, determinism-20261210T212804-jay-flowers]
Where coverage exists, name both writer and reader in the round-trip title, place the test in a recognized suite, or extend the classifier or golden site registry; distinguish a LOW title-visibility fix or MEDIUM placement or branch-depth debt from a CRITICAL missing seam. [determinism-20261110T195030-jay-flowers, determinism-20261110T203024-jay-flowers, determinism-20261115T110013-jay-flowers, determinism-20261208T141404-jay-flowers, determinism-20261210T212804-jay-flowers]

Filename matching takes precedence over titles, so a round-trip title in `golden-output-shape.test.ts` cannot override the output-shape classification; grep that suite as well as files classified as `other`. [determinism-20261116T081926-jay-flowers, seam-verification-20261116T075017-jay-flowers, determinism-20261115T101859-jay-flowers]
For title-based credit, put each tool’s literal name and “round-trip” in the same `describe`, `it`, or `test` title; aliases such as “the relay” and labels such as “DE-007 layer 3” do not qualify, and naming only the reader does not credit the writer. [seam-verification-20261115T170033-jay-flowers]
The RD-CF-001 block in `dispatch-review-runs.test.ts` executes `dispatch_review_runs` and uses `consolidate_dispatch` to read the persisted session from a different tool session by forwarded `correlation_id`, despite the missing round-trip flag. [determinism-20261115T101859-jay-flowers]
Likewise, `intent-satisfaction.test.ts` verified registration, input-schema parity, documented output shape, and persistence through `session-metadata.json`, reviewer prompts, the artifact, and the consolidation result, but its write-to-artifact wording left `acquire_intent_context`, `dispatch_review_runs`, and `finalize_review_dispatch` flagged. [determinism-20261125T002206-jay-flowers]
The golden suite’s `record_human_decision` write through checkpoint reference validation and `get_progress`, and its orchestrator-relay envelope check, are examples of substantive evidence hidden by filename precedence. [determinism-20261116T081926-jay-flowers, seam-verification-20261116T075017-jay-flowers]

A dedicated per-tool suite can verify output shape in substance through the plugin dispatch path even when its filename cannot earn that credit, as with the full-envelope and schema-rejection tests for `resolve_review_mode` and `select_prior_review`. [seam-verification-20261115T003732-jay-flowers]
In PR #1534, `uf-workflow.test.ts` asserted exactly `{scaffoldAssets, applyUFOnlyRules}` for both branches of the read-only `uf_workflow_project_context` probe; the missing output-shape flag was a discoverability gap filed as #1551, not a CRITICAL seam failure. [determinism-20261215T205559-jay-flowers, seam-verification-20261215T142556-jay-flowers]
Use `golden-output-shape.test.ts` entries citing the instruction sites as the discoverable Layer 2 inventory, or extend the classifier to recognize documented-envelope assertions in dedicated suites. [seam-verification-20261215T142556-jay-flowers]
Adjudicate the report at Step-2 rather than escalating mechanically: a read-only applicability probe does not owe a persistence round-trip, even if a filesystem test was added for it. [determinism-20261215T205559-jay-flowers]

When `tool-inventory --seams` reports `missing: ["round-trip"]` for a read-only tool, explain why the layer is inapplicable by naming that tool’s write-free contract. [determinism-20261217T194101-jay-flowers]
For example, `uf_finale_pr_context` reads files and git/gh state and returns context to the caller without writing durable state; its applicable layers are registration, satisfied when `genericRegistration` is true, and documented output shape, pinned in `golden-output-shape.test.ts`. [determinism-20261217T194101-jay-flowers]

Check whether the changed behavior actually writes or reads persisted state before interpreting round-trip flags: response-only fields such as the all-failed `dispatch_review_runs` message introduce no new persistence seam, and read-only guards, relays, and resume probes can be verified against state written elsewhere. [determinism-20261115T095123-jay-flowers, determinism-20261115T060853-jay-flowers]
In PR #1094, `spec-review-gate.test.ts` exercised the real dispatch guard against recorded state and pinned `iteration_already_recorded` before correlation minting, the consolidated record was read back through `get_progress`, checkpoint, and the relay, and `unleash-resume.test.ts` drove the real resume reader after writing gate state. [determinism-20261115T060853-jay-flowers, determinism-20261115T155303-jay-flowers]
The documented-output layer is triggered by output fields documented in instruction files; distinguish newly changed fields from unchanged fields already pinned in a dedicated suite. [determinism-20261115T221552-jay-flowers]

### Evidence-tool discoverability

When coverage credit depends on a hardcoded path or entry shape, test the production extractor against the real repository in the same increment and ship the convention-named artifact or derive the convention from what already exists. [seam-verification-20261106T211243-jay-flowers, seam-verification-20261108T180833-jay-flowers, seam-verification-20261108T192449-jay-flowers]
Scratch fixtures verify the parser but cannot catch a real suite being renamed, retired, or reshaped; export and call the production extractor rather than duplicating its regex in the test, and use the extractor directly or a historical base when the current delta has no seams. [seam-verification-20261108T180833-jay-flowers, seam-verification-20261108T192449-jay-flowers]
In PR #959, the real `.opencode/test/registration-surface.test.ts` used `{ id: "..." }` entries and credited all four plugins (`uf-workflow`, `uf-finale`, `review-dispatch`, and `invoke-agent`); the tuple-shaped list was in `tool-inventory.test.ts`, not the file the extractor reads. [seam-verification-20261106T211243-jay-flowers, seam-verification-20261108T192444-jay-flowers, seam-verification-20261108T192446-jay-flowers, seam-verification-20261108T192449-jay-flowers]
The initial evidence relied on scratch fixtures, and the round-three real-repo pin checked only file existence and a nonempty result, so reshaping one entry could still silently remove that plugin’s credit. [seam-verification-20261108T180833-jay-flowers, seam-verification-20261108T213325-jay-flowers]
Assert that each known-good ID is in the extracted set, using `expect.arrayContaining` or per-ID membership checks, so additions are allowed but partial credit loss fails the test. [seam-verification-20261108T192449-jay-flowers, seam-verification-20261108T213325-jay-flowers]

### Consumption-side wiring

Failure-envelope hardening must wire the consumption side -- command branch + scaffold mirror +
spec scenario -- in the same increment; an emitted-but-unconsumed code is an incomplete fix, not
a defensive improvement. BASE_SYNC_COUNT is now consumed in uf.finale.md section 4. Grep the
consuming command file and spec for the tool's existing failure codes and extend every branch
list in the same edit.

When a tool adds an output field, update the instruction at the consuming decision point in the same increment; registered-argument and golden-shape tests do not verify the prose or whether the caller uses the signal. [determinism-20261115T155305-jay-flowers]
In PR #1094, `uf_unleash_detect_resume` gained the tested `spec_review_gate_holds` field under HARDEN-006, but `uf.unleash.md:303` still described the five-field return and left resumed runs to discover the hold via dispatch refusal. [determinism-20261115T155305-jay-flowers]
If a review fix moves mechanical prose into a tool mid-PR, update the proposal and seam-verification task alongside the code and tests; PR #1157 moved DE-005 retry routing and DE-001 `remaining_ms` filling into `executePerTaskDelegation` and checkpoint while the change record still described caller-relayed retry. [determinism-20261116T140935-jay-flowers]

For each new parameter in a prose→tool migration, apply DE-006: distinguish judgment products such as triage records, composed text, and human decisions from routing or environment values the tool can derive. [determinism-20261116T084236-jay-flowers]
A prose guard against reusing a frozen `head_sha` after fixes is a sign that `write_feedback_triage_artifact` could derive `commit` from current HEAD at call time, just as `write_unleash_summary` derives `branch` internally. [determinism-20261116T084236-jay-flowers]
Under DE-001, a repository-applicability check such as whether the root contains `internal/scaffold/assets/` belongs in a tool-returned boolean, not in repeated prose that alternates between a directory check and “in the uf repository itself” and leaves forks ambiguous. [determinism-20261214T211841-jay-flowers]
Use the same tool result at every consuming site, as `uf.run-pipeline-plan` does for PR targeting with `uf_finale_pr_context` and `isFork`/`forkParent`; keep one DE-002 output example at the decision point and land the DE-007 task with named suites and a negative test showing that a root without the directory returns `applyUFOnlyRules` false. [determinism-20261214T211841-jay-flowers]

A command template that writes a new structured field must verify that the field survives schema parsing, execution, and persistence; a text pin only proves the instruction exists. [workflow-state-management-20261025T164514-jay-flowers]
In PR 815, the checkpoint tool silently dropped `phase.iteration` at three points: the Zod schema stripped it, `execute()` reconstructed the record without it, and `upsertCheckpointStep` did not persist it. [workflow-state-management-20261025T164514-jay-flowers]
The free-form `data` parameter did preserve the quick-gate `data.iteration` through its merge path; inspect both the schema and record reconstruction before choosing a parameter, and pin new persisted fields with a real write→read test rather than a scaffold string assertion. [workflow-state-management-20261025T164514-jay-flowers]

For byte-identical canonical and embedded scaffold pairs, compare the diff’s `index <old>..<new>` blob hashes rather than rereading each mirror; PR #1007 used this evidence for `uf-workflow/index.ts` and `uf.address-feedback.md`, with `task42CanonicalAssets` and `TestEmbeddedAssets_MatchSource` enforcing parity. [review-dispatch-20261110T151936-jay-flowers]
Before acting on a docs issue that names a tool, verify the name in the current plugin map and scaffold drift tests, and use the changelog to trace supersession. [issue-triage-20261102T022009-jay-flowers]
Issue #736 still named `persist_unleash_summary` after PR #745 absorbed it into `write_unleash_summary` and later hardening removed the alias; update the issue rather than closing a real docs gap, and reconcile ownership with #739 and #743 so the persisted artifact contract between `write_unleash_summary` and `uf_finale_pr_context` is documented once. [issue-triage-20261102T022009-jay-flowers]

### External CLI contracts

Keep normalized tool output separate from the external CLI’s request and response schema, and map between them explicitly. [bug-patterns-20261101T213520-jay-flowers]
In issue #895, `uf_finale_ci_poll` copied the spec’s normalized `conclusion` field into the `gh pr checks --json` request, but gh 2.91.0 rejected it before emitting JSON because the subcommand exposes `bucket` and `state` instead. [bug-patterns-20261101T213520-jay-flowers, gh-cli-20261101T213517-jay-flowers]
The finale call failed while review-dispatch’s advisory `ci_checks` silently became empty; mocks and a golden invocation assertion stayed green because they encoded the same invalid request. [gh-cli-20261101T213517-jay-flowers]
Pin the real CLI schema in tests, prefer a shared parser for plugin and host consumers such as `fetch_pr_checks`, and carry the mapping through code, spec, command docs, and golden tests without requiring the public output field to match the CLI field name. [bug-patterns-20261101T213520-jay-flowers, gh-cli-20261101T213517-jay-flowers]
The spec’s `GH_CLI_ERROR` taxonomy covered CLI absence and authentication failure, but not a valid CLI rejecting an invalid field. [bug-patterns-20261101T213520-jay-flowers]

For `gh api graphql`, pin the exact known-valid query selection alongside the output-shape tests: a stubbed response can verify parsing but does not validate the outbound query against the server schema. [seam-verification-20261217T160555-jay-flowers]
In issue #1575, the invalid `PullRequestReviewThread.author` selection passed the stubbed `review-threads.test.ts` suite but failed against GitHub, so thread-state fetching failed closed and no review threads were auto-resolved. [seam-verification-20261217T160555-jay-flowers]

A mocked argv assertion proves the command sequence, not the external command’s behavior; for a new Git subcommand at a tool seam, run the real executor in a scratch repository initialized with `git init` and assert the success envelope and actual index state. [seam-verification-20261108T181502-jay-flowers]
For PR #993’s `git reset -q -- <pathspec>`, the matrix includes an absent path, untracked-only files, and pre-staged entries; `preflight-declared-roundtrip.test.ts` supplies the real-executor precedent, while `scratch-smoke.test.ts` covers registration and `golden-output-shape.test.ts` mocks Git even on scratch directories. [seam-verification-20261108T181502-jay-flowers]

Audit every `gh pr checks` call site for both the verified field list (`name,state,bucket,link`) and exit handling: pending checks exit 8 and failing checks exit 1, yet a JSON array on stdout remains authoritative on any exit code. [gh-cli-20261102T194540-jay-flowers]
Use a tolerant runner that preserves and parses that stdout, and test the non-green states explicitly: the schema fix corrected both layers in the finale poller but initially changed only the field list in review-dispatch, a gap the green-only acceptance scenario could not expose. [gh-cli-20261102T194540-jay-flowers]
When tolerant runners are duplicated, including in scaffolds, compare the full marker guards rather than just the regex, and document any intentional asymmetry. [tolerant-gh-runner-20261103T105809-jay-flowers]
In PR #927, review-dispatch required empty stdout before honoring the no-checks stderr marker, while the finale poller honored it on any non-array stdout; the guards behaved identically on verified gh outputs, so the discrepancy stayed LOW. [tolerant-gh-runner-20261103T105809-jay-flowers]

Consolidating existing code into a shared pure module is not a prose→tool migration: when two plugins disagreed about whether gh exit code 4 was retryable, the `gh-error.ts` consolidation called for same-input adapter-parity tests through `classifyGhError` and the `fetch_pr_checks` public surface, plus scaffold staging checks for `isToolOwned`, `isDivisorAsset`, and `stageReviewPluginSources`; an empty inventory scan supported unchanged registration but did not replace those tests. [determinism-20261116T125129-jay-flowers]
For that code-to-code consolidation, `gh-error.test.ts` pins the decision-table rows of `classifyGhFailure` and sends identical signals through `classifyGhError` and `fetch_pr_checks` to assert identical error codes and retryability; adapter parity is the seam of record when no registered contract changes. [determinism-20261116T142811-jay-flowers]
Before replacing a deliberately syntactic guard with live verification such as `git remote get-url`, check the recorded design direction; for the retroactive push-tool spec, the faithful closure was to document the accepted residual and the structured caller’s mitigation in both canonical and byte-identical scaffold copies, not change the shipped behavior. [feedback-triage-20261107T204112-jay-flowers]

### Value-invariant validation

A documented value invariant ("behindBy decides the gate and MUST NOT silently read as 0") must
be validated across the full production chain -- exec throw, parse, coercion, default; coercion
fallbacks convert unparseable-but-successful output into the sentinel value, silently
suppressing the gate the envelope protects.

### Filesystem and fixture seams

In a check family with an injected reader such as doctor’s `Options.ReadFile`, route every new helper through it and reserve `os.ReadFile` for the fallback; real `t.TempDir` tests can pass while a direct read bypasses the injected missing, malformed, or unreadable manifest cases, so grep new helpers for direct calls. [convention-enforcement-20261107T180011-jay-flowers]
For eval fixtures, commit tracked config patches such as `.uf/review-matrix.yaml` onto the mini-repo base and rebase the feature branch onto it: `capture_review_diff` in base mode compares the working tree with the base ref, so uncommitted tracked setup changes contaminate the review, while the gitignored root `opencode.json` provider patch stays outside the diff. [eval-harness-20261115T043235-jay-flowers]
Dry-run `git diff --numstat` against the base in `setup.sh`; the empty-reviewer fixture otherwise included a 19-line review-matrix patch alongside the 9 intended feature files. [eval-harness-20261115T043235-jay-flowers]

### Review evidence and feedback

Re-verify every carried-forward feedback premise at the frozen head rather than trusting “re-confirmed”: check the diff manifest and grep for each supposedly deleted identifier or file. [address-feedback-20261105T154011-jay-flowers, feedback-triage-20261105T154017-jay-flowers]
In PR #957 at `60ca3d0`, `TestPluginPackageInputs_RollbackPrerequisites` and `internal/scaffold/testdata/plugin-package-rollback.json` both remained, the cited old and new lines were the retained test’s positions, and design D5 kept them as a historical record that “nothing deploys or verifies”; the adjacent deletion was the lock-assertion portion of `TestPluginPackageInputs_ExactVersionsAndLockIntegrity` and its helpers. [address-feedback-20261105T154011-jay-flowers, feedback-triage-20261105T154017-jay-flowers]
For disputed provenance, verify the mechanism-of-record file at head, grep for the flagged value, and compare with upstream base before failing the gate; in PR #1026 at `ddef2cb`, the shipped provenance record, scaffold test, and tracker #1034 all carried `dff25449`, while `ec94bd69` appeared only on the removed reviewed commit `efc07f0` and not in the head tree. [address-feedback-20261110T221600-jay-flowers]
Route any residual tracker-text staleness to the tracker instead of treating an outdated review thread as a current PR defect. [address-feedback-20261110T221600-jay-flowers]

When a fix ships with its retrospective learning, compare the learning’s proposed remedy with the actual code, comments, and any explicit deferral. [dewey-learnings-20261107T195656-jay-flowers]
In PR #957, `checkTrackedPluginLock` claimed its full-phrase match prevented a `TargetDir` path from masquerading as a skip, but the co-shipped learning said the risk was only narrowed; either describe the residual accurately or implement a stronger check such as a line-anchored prefix or exit-code plus first-stderr-line classification. [dewey-learnings-20261107T195656-jay-flowers]

Before labeling a learning a “verified instance,” run the tool against the real artifact and cite the command and observed result, or cite the failing test that reproduces the claim; a green scratch-fixture suite and a plausible reading of a similar file are not observations of repository behavior. [seam-verification-20261108T192444-jay-flowers, seam-verification-20261108T192446-jay-flowers, seam-verification-20261108T192449-jay-flowers]

In PR-mode review, an empty `instruction-lint --base <ref> --changed` delta from a child persona on the base checkout is not a clean result; use the caller’s whole-repo pre-flight lint result from the head worktree and compare it with an unfiltered base run, checking token changes separately for growth in existing IL-030/IL-031 budget warnings. [determinism-20261115T230227-jay-flowers, instruction-lint-20261210T200246-jay-flowers]
PR #1442 had matching base and head totals of 0 errors, 17 warnings, and 23 info. [instruction-lint-20261210T200246-jay-flowers]
If rerunning, prepare `review_head_root` and run the wrapper from that root; a fresh detached worktree can lack the gitignored `.opencode/node_modules`, in which case read the changed instruction files and record one LOW lint-evidence gap, while `tool-inventory --seams` remains runnable there without those dependencies. [instruction-lint-20261211T171751-jay-flowers]

When an issue’s fix already landed, start a quick-tier verification branch from current main, confirm ancestry with `git merge-base --is-ancestor <sha> HEAD`, and map acceptance criteria to named regression tests before closing it with a docs-only `CHANGELOG.md` entry under Unreleased/Fixed carrying Spec and Fixes references. [review-dispatch-20261115T105849-jay-flowers]
For #1010, the finalize-error-boundaries, consolidate-dispatch, and dispatch-agent-run suites passed 171/171 tests; the verification PR qualified for a lightweight documentation review and `make coverage-gate` reported zero changed packages. [review-dispatch-20261115T105849-jay-flowers]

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

## Open Conflicts

- One account of PR #1402 reports that `createResolveAcceptedReviewThreadsTool`, `createFetchUnresolvedThreadCountTool`, and `createResolveReviewThreadTool` were exported but not registered in `server()`, with no TypeScript tests referencing them or the 439-line `.opencode/lib/review-threads.ts` module; the seam inventory returned empty and plugin CI stayed green despite roughly 530 new untested in-scope lines. [seam-verification-20261206T231407-jay-flowers, seam-verification-20261207T012907-jay-flowers]
- Another account of PR #1402 reports that all three layers were substantively verified for four new tools, with handler-envelope assertions and a stateful resolve→count test in `.opencode/test/review-threads.test.ts`; it attributes the missing output-shape and round-trip flags to that suite being classified as `other`. [seam-verification-20261207T223809-jay-flowers]
