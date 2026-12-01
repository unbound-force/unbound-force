---
tier: draft
compiled_at: 2026-10-25T16:36:45Z
compiled_by: rits/zai-org/glm-5-3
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

### Census discipline

Adding a documented tool-call site is a census event: refresh census counts/anchors in ALL THREE
label locations -- golden suite, sibling suites (dispatch-review-runs.test.ts), and the metrics.md
site registry (fixture inventory, exclusion record, per-command counts, task-2.2 attribution) --
in the same commit. Hard-coded `uf.*.md:<line>` labels live in all three; grep the repo for
`<command-file>.md:` after any line-shifting edit. A census header and the anchors beneath it are
one unit; anchors are labels, not assertions, so off-by-7 refresh errors pass the full suite.

Golden sites must pin variant-specific depth: for multi-variant rendered-output tools
(format_unleash_exit, eight exit variants), parametrize the EXPECTED output, not just the inputs,
and assert at least one variant-specific marker per case; skeleton-only assertions leave the
variant-selection seam unpinned while registration, envelope, and lib-level tests stay green. To
check a coverage claim, diff it against the covering suite's self-reported coverage first -- two
independently authored records; divergence already corroborates the finding.

Current census: the golden suite covers 44 of 48 documented sites; the 4 dispatch_review_runs
sites are instead pinned per-input-variant in dispatch-review-runs.test.ts; the uf-finale
registry counts 9 documented sites.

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

## bug-patterns-20261101T213520-jay-flowers

Triage of unbound-force/unbound-force#895 (uf_finale_ci_poll failing with `Unknown JSON field: \"conclusion\"`) surfaced an external-contract transcription failure pattern. The finale-token-reduction origin spec mandates the tool return `failedChecks: [{name, conclusion, url}]`, and the implementation transcribed that field name into its `gh pr checks --json` request — but the installed gh CLI (2.91.0) exposes `bucket`/`state`, not `conclusion`, so gh rejects the field request outright. Meanwhile the host-side fetch_pr_checks repair-lane tool parses `bucket`/`state` correctly: two consumers of the same gh contract drifted to different schema assumptions, and the spec's error taxonomy (GH_CLI_ERROR covering only gh absence/auth failure) never anticipated a valid-gh/invalid-field failure mode. Pattern for triage and review of tools that shell out to external CLIs: distinguish the tool's own output contract (which may keep normalized field names like `conclusion`) from the external CLI's input schema (which must use real field names like `state`/`bucket`); map between them explicitly; pin the external schema assumption in tests so an upstream CLI release breaks CI instead of a production workflow like /uf.finale; and when both a plugin tool and a host tool consume the same external CLI output, prefer one shared parser over two independent field lists.

## gh-cli-20261101T213517-jay-flowers

gh validates requested `--json` field names against each subcommand's supported field set and fails with `Unknown JSON field` at invocation time, before emitting output — so a plugin whose expected schema drifts from the installed gh breaks at command time, not parse time. Concrete case (issue #895): `uf_finale_ci_poll` requests `gh pr checks --json name,state,conclusion,detailsUrl` and classifies pass/fail on REST-API-style conclusion values (SUCCESS/NEUTRAL/SKIPPED), but `gh pr checks` exposes `bucket`/`state`/`link` — the field set the host-side `fetch_pr_checks` tool already parses with fail-closed unknown-bucket handling. The vitest suite stays green because fixtures stub the exec with the drifted schema (golden-output-shape.test.ts even pins the wrong command string as its expected invocation), making the mismatch invisible until a live /uf.finale run. A second call site — review-dispatch's advisory ci_checks sub-call — requests the same nonexistent `conclusion` field but degrades silently to empty instead of failing. Fixes must thread the correction through every artifact layer that asserts the field: plugin code, the finale-token-reduction spec contract (`failedChecks: {name, conclusion, url}`), command docs, and golden output-shape tests — per learning/spec-review-20261029T060640-jay-flowers.

## gh-cli-20261102T194540-jay-flowers

A field-list fix alone does not stop `gh pr checks` degradation at call sites that use a throwing runner (execSync or runGhCommand): gh exits 8 for pending and 1 for failing checks with the authoritative JSON array still on stdout, and throwing runners discard that stdout and treat the non-zero exit as failure. Every `gh pr checks` call site needs BOTH layers fixed — the verified field list (name,state,bucket,link) AND exit-code tolerance (stdout that parses as a JSON array is data on ANY exit code, per runGhCommandTolerant / the extend-fetch-pr-review-context pattern). In fix-uf-finale-ci-poll-gh-schema, the uf_finale_ci_poll poller got both layers (design D2) but the review-dispatch ci_checks sub-call got only the field swap, so every non-green PR would still degrade to empty ci_checks despite the design goal claiming full restoration — caught at spec review only because the delta's sole positive scenario was the green PR. When writing or reviewing a gh-schema fix: enumerate every call site and check its runner's exit-code behavior, not just its --json field list; and write the acceptance scenario for the non-green (exit 8/1) states, which is where the signal actually matters.

## golden-tests-20261031T133104-jay-flowers

Golden-label refresh tasks must derive their location set from a fresh repo-wide grep, not from a remembered file list of the test files. In unbound-force, uf.*.md:<line> site labels live in three locations — .opencode/test/golden-output-shape.test.ts, .opencode/test/dispatch-review-runs.test.ts, and openspec/changes/seam-verification/metrics.md (the census that golden-output-shape.test.ts:29-30 declares as its fixture source) — and no CI gate asserts census freshness. The address-feedback-diff-path-producer change refreshed only the test files (test labels 339/363/541/801 vs census 314/338/473/733), and forward-aggregate-correlation-id repeated the miss across all five edited commands, diverging every refreshed row from the census. Refresh scope: rg 'uf\.[a-z-]+\.md:[0-9]' across .opencode, openspec/, docs/, and .uf/, then reconcile every location against the command files themselves (the source of truth), not against the other label files.

## golden-tests-20261101T234042-jay-flowers

Census-drift verification in the golden-output-shape suite must count executable test content, not prose banners, and must check for sites the registry itself never counted. Triaging issue #823 (2026-11-01) showed the drift runs one site deeper than reported: the review-dispatch describe title ("15 documented sites", .opencode/test/golden-output-shape.test.ts:1112) matches the block's actual 15 site tests — 7 plan_review_dispatch, 3 consolidate_dispatch, 2 finalize_review_dispatch, acquire_sibling_evidence, prepare_lesson_learning, plus capture_review_diff [uf.unleash.md:620] — so the "14" section banner (line 1036) and the file-header attribution (line 60, whose tool enumeration omits capture_review_diff) are the stale labels. capture_review_diff is also absent from metrics.md's 47-site fixture inventory (uf.unleash.md is counted at 18 sites without it), so the mechanically recounted total is likely 49, not the golden header's 48: the fix cannot land on either 47 or 48 and must decide capture_review_diff's census status under the task-2.1 inclusion rule, refreshing the per-command counts in the same commit.

## issue-triage-20261102T031744-jay-flowers

For unbound-force plugin-tool extraction issues (Constitution Principle VI / DE-001), the acceptance criteria "Tests added" + "make plugin-test passes" are enforceable via the governance-controlled 94% statements coverage floor — but the floor only guarantees statement coverage. Happy-path-only tests satisfy it while leaving the tool's failure envelope (status error + retryable flag) and conditional behaviors (e.g. generate_pr_body's "Closes #N" emitted only when originating_issue is provided) contract-unverified. Triage should route DE-007's three seam layers into the spec's test tasks rather than relying on the floor: (1) registration surface — extend .opencode/test/registration-surface.test.ts and verify dual-copy mirror parity (.opencode/plugins/uf-workflow/ canonical + internal/scaffold/assets/opencode/plugins/uf-workflow/index.ts embedded, drift-detected); (2) documented output shape — extend golden-output-shape.test.ts covering BOTH success and failure envelopes; (3) write→read round-trips — the calling command (uf.finale.md) consuming the returned body. These Layer 1-3 test files are the shipped DE-007 precedent from PR #745 and are the natural extension points for each new uf-workflow tool.

## review-process-20261025T203426-jay-flowers

A learning shipped inside the same PR that describes a defect in the present tense ("still reads", "missed") is evidence the documented fix was never applied — cross-check such learnings against the PR's diff line accounting before treating the knowledge as captured-and-remediated. Verified on PR 829 (unbound-force/unbound-force, quick/fix-push-state-catch-to-zero, 2026-10-25): the seam-verification learning stated golden-output-shape.test.ts:1020 still read [uf.finale.md:349] while the updated census comment said 357, and the diff's +5/-5 for that file accounted for exactly the comment plus three of the four shifted test-name annotations — the one-line annotation fix was captured as knowledge but skipped as code. Recipe: when a PR both adds learnings and shifts numbered annotations, sum the diff's changed-line count and compare it against the full set of references that must move; a present-tense defect description plus an exhausted diff budget means the fix was recorded but not applied.

## seam-verification-20261025T195213-jay-flowers

Insertions in a command markdown file shift every [command.md:NNN] documented-site annotation in the golden-output-shape registry for sites after the edit point, and a partial rename pass leaves the registry internally inconsistent while the suite stays green — the census comment and the nearby shifted test names get updated, but enumeration-driven test names further down silently keep the pre-shift line number, because the annotations are display labels, not assertions. Verified on fix-push-state-catch-to-zero (unbound-force/unbound-force quick branch, council iteration 2, 2026-10-25): an 8-line PUSH_SYNC_COUNT section inserted at uf.finale.md:174 shifted four documented sites by +8; the rename pass updated pr_context (204→212), create_pr (262→270), and ci_poll (270→278) but missed return_to_main — golden-output-shape.test.ts:1020 still reads [uf.finale.md:349] while the registry comment (line 59) and the actual command file both say 357. Extends seam-verification-20261023T211820 (enumeration-driven suites silently miss new tools) to line-shift renames: partially-updated enumerations pass. Recipe: after any command-file line insertion or deletion, grep the golden test file for that command's `.md:` annotations and verify each against the grep-verified actual line of its documented site in the command file; a comment/test-name disagreement is the tell.

## seam-verification-20261025T203423-jay-flowers

Golden-output-shape documented-site annotations — the census comment's command:line pairs and the [command.md:NNN] segments inside test names — are display labels, not assertions, so partial rename passes stay green. This failure mode has now recurred twice: PR 812 (census header corrected, three test-name anchors off by 7, stale site-count banner) and PR 829 fix-push-state-catch-to-zero (an 8-line uf.finale.md insertion shifted four sites; the pass updated three labels plus the census comment but missed uf_finale_return_to_main, leaving test label [uf.finale.md:349] contradicting the comment's 357 and the actual file). Manual grep recipes are enumeration-fragile — the recipe recorded after PR 812 was not applied on PR 829. Deterministic fix per Constitution Principle VI: extract an executable consistency check — a test that parses the census comment's command:line pairs and every [command.md:NNN] label in the suite's test names, then asserts each cited line against the grep-verified actual line of the documented site in the command file (census header and the anchors beneath it treated as one unit that must agree). That converts label drift from a silently-passing manual-pass dependency into a CI failure.

## seam-verification-20261101T234033-jay-flowers

Census-drift triage (unbound-force issue #823): when the three documented-site census records disagree — golden census comment 14 vs describe label 15 vs metrics.md registry 47 vs suite header 48 — arbitrate from the command files, never from any of the disagreeing records. The describe label matched reality: the golden review-dispatch section tests 15 sites because capture_review_diff [uf.unleash.md:620] has a golden test (golden-output-shape.test.ts line 1386) that neither the census comment's 14-site enumeration nor the metrics.md registry (47 total; uf.unleash.md counted at 18, excluding capture_review_diff) records — coverage ran ahead of the census of record. The drift also exceeded the issue's two cited numbers: metrics.md's registered-tool attribution says uf-finale 8 sites vs the suite's 9-site uf-finale section, and its drift baseline says the suite "covers the other 43" vs the header's "44 of the 48". A census recount must therefore sweep every count in all three locations (per-plugin attribution, per-command-file totals, discovered/pinned/uncovered line, suite header, census comments, describe labels), not just the pair a report cites, and land them in one commit per the census discipline.

## seam-verification-20261101T234039-jay-flowers

A census-count disagreement between two records is resolved by enumerating the sites each count was computed against, never by choosing between the printed numbers — disagreeing counts usually reflect different site sets, not typos. Verified while triaging unbound-force issue #823 (2026-11-01): golden-output-shape.test.ts:1036 says "review-dispatch registry -- 14 documented sites" while the describe at :1112 says "(15 documented sites)"; enumerating the registry's site labels yields exactly 15 — the header-listed 14 plus capture_review_diff [uf.unleash.md:620], a site absent from the per-plugin header comment, from the "44 of the 48" coverage arithmetic, and from the metrics.md census entirely. The 47-vs-48 drift has the same shape: metrics.md's 47 predates uf_finale_base_state (uf.finale.md:132) and fetch_pr_review_context (uf.address-feedback.md:172), both documented after the task-2.1 census without a census event. When sites ship without census events, the recounted total exceeds both printed numbers — rebuild counts from grep-enumerated ground truth (sites and label anchors across golden suite, sibling suites, and the registry) and land all corrections in one commit.

## seam-verification-20261102T045333-jay-flowers

When refreshing a documented-site inventory in a golden test (e.g., .opencode/test/golden-output-shape.test.ts), reconcile every count in the file — the top-level coverage claim, the per-plugin enumeration, and the describe-block title — against what the suite actually exercises, not just the lines naming changed sites. Partial refreshes leave pre-existing omissions surviving beneath a task completion that claims the inventory "stays exhaustive": in review-pr-consolidate-dispatch, the review-dispatch describe block exercises 15 sites (including capture_review_diff at uf.unleash.md:620, tested at line 1386) while the header enumerates 14 and the top-level claim says 44 of 48, an internally inconsistent state no failing test surfaces because the describe title (15) and the header (14) never get cross-checked.

## seam-verification-20261104T151636-jay-flowers

A strict-schema reader verified only against hand-built fixture envelopes is not pinned to the production writer: two green suites — reader tests on hand-built envelopes plus writer tests asserting persisted fields through a raw JSON.parse helper — can coexist with a broken writer→reader contract, because the raw-parse helper bypasses the reader's strict validation and the hand-built envelope is a subset of the writer's real envelope. Verified on unbound-force PR 949 (read-dispatch-artifact.test.ts vs consolidate-dispatch.test.ts, reviewer feedback thread PRRT_kwDORVoNbc6zVoHJ): DE-007's write→read round-trip was the only one of the three seam layers absent from the increment. Recipe: for every new consumer of a persisted artifact, add one test that goes through the production writer (e.g., the consolidate/finalize tool with provenance into a scratch root) and then the production reader, asserting the sections consumers depend on. Field-level assertions through a raw-parse helper are write-path verification, not round-trip verification — and a tasks.md seam-verification task scoped by assertion surface ('with tests') instead of DE-007's three named layers lets the checkbox read [x] while the round-trip layer stays missing.

## seam-verification-20261104T151639-jay-flowers

A new consumer-reader tool over a producer-persisted artifact needs its own write→read round-trip test even when the payload contract is compile-time shared. PR 949's read_dispatch_artifact (unbound-force/unbound-force) validated payloads with the same zod schema its finalizer uses, yet shipped with only compositional coverage: reader tests hand-built minimal envelopes (omitting the production envelope's version/timestamp/schema_version/context) and writer tests parsed persisted bytes with a bare JSON.parse helper, while the only existing round-trip (finalize → parseReviewDispatchArtifact) pinned the resume consumer's lenient field subset — so persisted-bytes → strict-schema validation, the section service over real writer output, and the duplicated `<correlation_id>.json` filename convention had zero connecting coverage. Recipe: for every new reader over a persisted artifact, add one connecting test that drives the production writer (consolidate/finalize with provenance into a scratch root) and reads back through the production reader, asserting the served sections; and derive the increment's tasks.md seam-verification task from DE-007's three named layers (registration surface, documented output shape, round-trips) so a checked checkbox cannot mask an unverified layer.

## seam-verification-20261104T151642-jay-flowers

A reader tool added over an existing persisted artifact format needs a production writer→reader round-trip test (determinism pack DE-007 layer 3); compositional fixtures on each side do not close the seam. Hand-built envelope fixtures in the reader's tests plus a raw readFile+JSON.parse helper in the writer's tests both stay green when the envelope contract between production writer and production reader drifts (artifact_type value, filename convention, envelope keys only the writer emits) — payload-level drift is caught only when both sides share the payload schema, which masks the envelope-wrapper gap. The pattern: persist through the production writer in a scratch root, read back through the production reader, and assert the sections consumers depend on. The seam-verification change's "Dispatch artifact parse round-trip" scenario (finalize_review_dispatch → consumer parser) is the shipped precedent; PR 949's read_dispatch_artifact initially shipped with only compositional coverage, caught as review feedback.

## tolerant-gh-runner-20261103T105809-jay-flowers

When one PR lands module-local twins of a tolerant-CLI runner (duplicate implementations of the same external-contract detection logic), enforce conjunctive-guard symmetry across the twins: every marker recognition implemented as a conjunction of verified-shape facts (empty stdout + exit code + marker regex) in one twin should appear identically in the other, unless the design record documents the asymmetry as deliberate. In unbound-force PR #927 (fix-uf-finale-ci-poll-gh-schema), the review-dispatch twin required stdout === "" before honoring the no-checks stderr marker (per FPR-FR-017) while the uf-finale poller honored the marker on any non-array stdout — identical external gh contract, unequal defense-in-depth, with the looser twin being the one whose output gates the finale's CI-watch decision. The asymmetry was self-declared and behavior-identical on all verified gh shapes, so it stayed LOW, but unifying the guard (or recording the asymmetry in the design decision) costs far less than the review noise the divergence generates. Review heuristic: when a diff contains two or more copies of the same marker constant (including scaffold twins), diff the guard conditions around each copy, not just the regex.

## workflow-state-management-20261025T164514-jay-flowers

When a command template instructs recording a new field inside a structured tool parameter (e.g., the checkpoint tool's `phase` object), verify the field survives the tool's full persistence path before shipping the instruction — and pin the seam, not just the text. Observed on PR 815 (unleash-build-test-fix-loop): the phase-checkpoint template records `iteration` inside the `phase:` object, but the unchanged checkpoint tool drops it at three independent layers — the zod phase schema declares only number/verdict/inventory and zod's default strip mode silently removes unknown keys; execute() explicitly reconstructs the record from the three declared fields; upsertCheckpointStep persists only {verdict, inventory, recorded_at}. The call succeeds and returns state, so the loss is silent, and scaffold pins (strings.Contains on the template) verify the instruction rather than the seam. By contrast, fields riding the free-form `data` parameter (JSON-parsed, Object.assign-merged into state.data) persist fine — which is why the same PR's quick-gate `data.iteration` and Step 6 `code-review-preflight` data wiring work while the phase wiring does not. Rule: a new write→read field on an existing tool requires either a round-trip test through the real persistence path (DE-007) or routing through a schema-supported parameter; grep the tool's zod schema AND its execute/upsert reconstruction before instructing a field placement, because explicit record reconstruction drops fields even where schema parsing would pass them through.

