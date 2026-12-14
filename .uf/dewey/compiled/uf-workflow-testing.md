---
tier: draft
compiled_at: 2026-12-14T10:16:19Z
compiled_by: dewey-distill-auto
sources:
  - test-fixture-hygiene-20261011T013729-jay-flowers
  - typescript-plugin-testing-20261012T235625-jay-flowers
  - uf-workflow-testing-20261015T201843-jay-flowers
  - uf-workflow-testing-20261015T203359-jay-flowers
  - uf-workflow-testing-20261015T213217-jay-flowers
  - uf-workflow-testing-20261016T135623-jay-flowers
  - uf-workflow-testing-20261016T152656-jay-flowers
  - uf-workflow-testing-20261016T162810-jay-flowers
  - uf-workflow-testing-20261016T162816-jay-flowers
  - uf-workflow-testing-20261016T202420-jay-flowers
  - uf-workflow-testing-20261016T225128-jay-flowers
  - uf-workflow-testing-20261016T225130-jay-flowers
  - uf-workflow-testing-20261017T031909-jay-flowers
  - uf-workflow-testing-20261017T142218-jay-flowers
  - plugin-testing-20261022T121717-jay-flowers
  - issue-triage-20261102T031622-jay-flowers
  - plugin-tool-extraction-20261102T031612-jay-flowers
  - test-architecture-20261025T183504-jay-flowers
  - test-infrastructure-20261102T200850-jay-flowers
  - test-infrastructure-20261102T212357-jay-flowers
  - tolerant-gh-runner-20261102T230744-jay-flowers
  - uf-workflow-testing-20261030T212246-jay-flowers
  - uf-workflow-testing-20261031T024144-jay-flowers
  - drift-tests-20261110T212424-jay-flowers
  - instruction-quality-20261206T231411-jay-flowers
  - issue-triage-20261102T015039-jay-flowers
  - issue-triage-20261102T025936-jay-flowers
  - manifest-merge-20261110T152111-jay-flowers
  - plugin-testing-20261108T171713-jay-flowers
  - plugin-testing-20261108T181459-jay-flowers
  - plugin-testing-20261109T202732-jay-flowers
  - plugin-testing-20261110T165513-jay-flowers
  - preflight-20261102T212346-jay-flowers
  - preflight-environment-20261115T105852-jay-flowers
  - review-dispatch-20261105T145206-jay-flowers
  - review-dispatch-20261105T160433-jay-flowers
  - review-dispatch-20261115T221641-jay-flowers
  - scaffold-20261105T164529-jay-flowers
  - scaffold-testing-20261102T050001-jay-flowers
  - scaffold-testing-20261105T164533-jay-flowers
  - scaffold-testing-20261106T180914-jay-flowers
  - scaffold-testing-20261106T200305-jay-flowers
  - spec-traceability-20261105T164539-jay-flowers
  - test-architecture-20261125T063649-jay-flowers
  - test-maintenance-20261206T232929-jay-flowers
  - test-quality-20261104T200846-jay-flowers
  - test-quality-20261105T164549-jay-flowers
  - test-quality-20261107T161049-jay-flowers
  - test-quality-20261110T151958-jay-flowers
  - test-quality-20261110T202819-jay-flowers
  - test-quality-20261110T202840-jay-flowers
  - test-quality-20261125T040025-jay-flowers
  - uf-workflow-testing-20261103T213126-jay-flowers
  - uf-workflow-testing-20261105T144531-jay-flowers
  - uf-workflow-testing-20261105T183505-jay-flowers
  - uf-workflow-testing-20261106T235852-jay-flowers
  - uf-workflow-testing-20261107T171702-jay-flowers
  - uf-workflow-testing-20261107T175331-jay-flowers
topic: uf-workflow-testing
synthesis_model: gpt-6.2-sol
---

# UF Workflow Testing

Testing doctrine for the `.opencode/plugins/` uf-workflow tool family: drive real implementations through injected dependencies, pin
contracts structurally, and keep fixtures honest about branch, encoding, and scenario state.

## Current State (October 2026)

### Driving real implementations

- Tool factories accept injected dependencies — a `GitExec` function plus `cwd` (uf-finale precedent) or `DelegateCommandDependencies`
  `{client, readText, fileExists}` — so tests drive real tool logic rather than stubbing results. `executeAgentSession` runs via the
  `fakeClient` pattern (invoke-agent.test.ts): recording session.create/message/prompt/abort fakes, responses cast `as unknown as X`
  via an identity `fieldsResponse` helper.
- fakeClient mechanics: the parent-message fake reports role "assistant" plus a VariantSchema-valid variant (default "default") or host
  resolution fails; the child prompt fake echoes `request.body.model` so `model_mismatch` never trips; `hangPrompt:true` + `timeout:5`
  exercises real timeout propagation (DELEGATE_FAILED, retryable, one `session.abort`); `hangMessage:true` plus `controller.abort()`
  after a `setTimeout(0)` tick exercises host-resolution cancellation (DELEGATE_CANCELLED before any create).
- Filesystem-free checkpoint testing: `vi.mock("node:fs", importOriginal)` overriding
  existsSync/lstatSync/readFileSync/mkdirSync/writeFileSync. The first-checkpoint path defaults `lstatSync` to throw
  `Object.assign(new Error(msg), { code: "ENOENT" })` — `isEnoent` checks `err.code`, so a plain `new Error("ENOENT")` does NOT work.
  The existing-state path mocks `lstatSync` to `{ isSymbolicLink: () => false }` and `readFileSync` to prior ProgressState JSON.
  `node:fs/promises` is a separate specifier unaffected by the `node:fs` mock — stub via the `readText` dependency.
- Assert via recorded calls and parsed JSON arguments: `writeFileSync` once with
  `resolve(cwd, ".uf/progress/<sanitizeSlug(branch)>/uf.unleash.json")` mode 0o600 (parse the JSON string argument for the
  ProgressState shape); `mkdirSync` recursive+0o700; prompt composition via `calls.prompts[0].body.parts[0].text`; an empty GitExec
  calls array proves no-checkpoint-on-failure/omission (exec runs only for checkpoint_step on a verified-success run).
- Harness: an `invokeTool<T>` helper parses tool JSON output into a typed ToolResult discriminated union; separate Error vs non-Error
  throw-path cases; `vi.useFakeTimers` in try/finally for polling loops; the invocation context supplies all four fields the tool reads
  (sessionID, messageID, directory, abort) — cast the `tool()` return to `{execute: (args, ctx) => Promise<{output}>}` with a real
  AbortController signal for cancellation tests.
- Fakes distinguishing explicitly-passed `undefined` from an absent key use an `"in"` operator check
  (`"hostVariant" in options ? options.hostVariant : "default"`) — `??` or `||` defaults erase the distinction.
- Pin conditionally present executor identifiers with a failure-code × presence matrix through the real `executeAgentSession` and recording client fakes, not a stubbed executor result [uf-workflow-testing-20261030T212246-jay-flowers]. For both `DELEGATE_FAILED` and `DELEGATE_CANCELLED`, assert the exact `"child-session"` value when `session.create` returned it and assert omission with `toBeUndefined` when no child was created, covering `child_create_failed` and cancellation before creation [uf-workflow-testing-20261030T212246-jay-flowers].
- Check the type documentation’s presence condition against every failure return, including post-executor artifact verification and catch-alls such as `DELEGATE_ERROR`, and pin both presence and omission wherever applicable [uf-workflow-testing-20261031T024144-jay-flowers]. In PR #881, `EXPECTED_ARTIFACT_MISSING` told readers to check the agent output but omitted `child_session_id` even though `result.childSessionID` was in scope [uf-workflow-testing-20261031T024144-jay-flowers].
- For tool envelopes, assert the status first and the data fields separately, or make the narrowing guard fail explicitly in its `else`; an unguarded success-only assertion block can execute no assertions, and `expect(result.status === "ok" && result.data?.updated).toBe(false)` accepts an error envelope [uf-workflow-testing-20261105T183505-jay-flowers, uf-workflow-testing-20261106T235852-jay-flowers, uf-workflow-testing-20261107T171702-jay-flowers]. This left the PR #948 push tools’ up-to-date contract (`updated: false`) unpinned until review [uf-workflow-testing-20261105T183505-jay-flowers, uf-workflow-testing-20261106T235852-jay-flowers, uf-workflow-testing-20261107T171702-jay-flowers].
- For git/gh/filesystem choreography, share a mutable repository model across the executor fakes: an `onCheckout` hook can move HEAD, rename the branch, and rewrite branch config before re-verification, while fetch and worktree operations update the object store and worktree list [plugin-testing-20261109T202732-jay-flowers, test-architecture-20261125T063649-jay-flowers]. Make `removeDir` observable and `now()` and `randomId()` deterministic [test-architecture-20261125T063649-jay-flowers]. Assert exact argument arrays for shell-less invocation, counts for required re-verification, and absent calls to pin guard ordering, such as no merge-base or status after the equality short-circuit and no config reads before the branch charset gate [plugin-testing-20261109T202732-jay-flowers]. The `review_head_root` fakes likewise pin no checkout, switch, stash, or reset, no fetch or worktree creation before `UNTRUSTED_HEAD`, and no `FETCH_HEAD` read [test-architecture-20261125T063649-jay-flowers].
- Make fake executor route tables fail closed on unexpected calls so an accidental thread resolution, duplicate issue filing, or cached-reply repost fails the test; add explicit absence assertions for spec-critical prohibitions so readers need not infer the contract from missing routes [test-quality-20261110T151958-jay-flowers]. Put cross-cutting safety assertions in the fake itself: PR #1007’s `fakeGh` checks that every `--input` or `--body-file` call uses a 0o600 file in a 0o700 directory and that the directory is removed after the call [plugin-testing-20261110T165513-jay-flowers].

### Fixture discipline

- Every artifact fixture must carry the scenario's branch: dispatch filtering uses `rev-parse --abbrev-ref HEAD` and `artifactJson`
  defaults the envelope `context.branch`, so a fixture built for the default opsx branch while the fake GitExec reports a speckit
  branch is silently filtered with no error — masquerading as a derivation bug while being correct mode/branch filtering.
- Envelope timestamps are RFC3339 strings (`dependencies.now().toISOString()` in `envelopeFor`), so `Date.parse(string)` is correct;
  numeric epoch-ms would hit the epoch-0 fail-safe fallback (never produced in practice).
- Path-match mocks rather than counting calls: readState runs twice per invocation (reconcile, then recordAutoCheckpoint) and lstatSync
  three times (state file x2, progress dir before mkdirSync). Fake `fileExists` keys on absolute paths (`resolve(cwd, ...)` results),
  proving cwd confinement; after removals, grep tests for deleted identifiers to purge stale fixture metadata.
- In delegate tests, `resolveSkillReference` checks `fileExists(abs) && !isDirectory(abs)`, so faking existence but leaving the stat-backed directory check in place makes positive-path fixtures depend on the host filesystem [uf-workflow-testing-20261107T175331-jay-flowers]. Use a `mkdtemp` tree to exercise the real default, but for a bare-`..` traversal rejection inject `isDirectory` to report `resolve(cwd, '..')` as a non-directory; the actual scratch parent is a directory and would mask deletion of the traversal guard [uf-workflow-testing-20261107T175331-jay-flowers].
- Within one suite, two copies of fixture factories are LOW maintainability feedback, not a CS-004 violation; hoist one parameterized `provenance()`/`scratchRoot()` pair to shared scope and drop cosmetic directory prefixes when `randomUUID()` already ensures uniqueness [review-dispatch-20261105T145206-jay-flowers]. Move factories to cross-file helpers when a third suite needs them, rather than letting copies diverge as the aggregate-dispatch fixtures did after PR #794 [review-dispatch-20261105T145206-jay-flowers].

### Structural pinning

- Pins must be structural, not disciplinary: centralize CRLF normalization inside or directly beside the shared matcher
  (`matchTaskLine`) so one pin covers every current and future consumer; per-consumer normalization drifts (CS-004 pushes the same
  direction). Enumerate pin sites mechanically — grep `matchTaskLine` call sites — rather than trusting the fix's own test file.
- Assert computed counts, not absence of failure: `unchecked_count === N` and `step_statuses.implement === false` on a CRLF fixture
  with open tasks; a missing `\r` strip fails as a false implement-complete (count 0 is indistinguishable from genuinely complete —
  `null` is the missing-file signal), never an error. `countUncheckedCheckboxes` remains unexported by design; its only access path is
  `createUnleashDetectResumeTool` via the resume suite's `invokeDetectResume`/`fakeDeps` harness.
- Single-sourcing refactors (WORKFLOW_TIERS) must grep member literals before claiming "cannot drift": a sibling hand-maintained
  `z.enum` whose parsed value only feeds literal comparisons is invisible to derived-type protection; addition and rename drift
  silently.
- Command-prose pins: pin the tool name AND parameter block (`change_name`, `review_verdicts`, `learnings_stored` for
  write_unleash_summary vs the deprecated 3-argument persist_unleash_summary) — a bare tool-name Contains assertion passes a
  stale-signature call. Pin explicit spans ("Then persist the summary" to "## Guardrails") and mechanically checkable scenario counts
  (ceremony blockquotes 15 to 2); scaffold drift tests enforce byte-identity between `.opencode/commands/` and
  `internal/scaffold/assets/`, so one embedded assertion pins both.
- When one phase can create the precondition that suppresses a later phase, test the orchestrator and separately pin the configuration invariant [test-architecture-20261025T183504-jay-flowers]. In `uf init`, the embedded asset walk wrote `.specify/memory/constitution.md` before `initSubTools()` ran, satisfying the bare `.specify` sentinel and silently suppressing `specify init` on fresh non-force runs for about two months [test-architecture-20261025T183504-jay-flowers]. `TestInitSubTools_SpecifyInit` bypassed that scaffold phase, and no `TestRun_*` test stubbed `LookPath` for specify [test-architecture-20261025T183504-jay-flowers]. `TestRun_SpecifyDelegationOnFreshInit` pins delegation through a full `scaffold.Run()` on a fresh `t.TempDir()` with `LookPath` and `ExecCmd` stubbed, while `TestSimpleToolsSentinelsNotScaffolded` enumerates the real configuration table and asserts that no embedded asset maps under any sub-tool sentinel [test-architecture-20261025T183504-jay-flowers].
- Breaking tool migrations need consumer-side command-content pins in addition to schema, output, and executor tests; PR #948 changed `branch` to required, introduced structured `GitPushData`, and removed the raw bash fallback from `uf.rebase-pr.md` [uf-workflow-testing-20261103T213126-jay-flowers].
- Make command prose executable without inference: for every condition, specify the exact call, returned field, matching or pass rule, and failure behavior, or delegate the check to a tool [instruction-quality-20261206T231411-jay-flowers]. In PR #1402’s `uf.address-feedback` §4.6b, the command’s REST calls did not supply the GraphQL `threadId`, the unspecified `replyCreatedAt` lookup fell back to a Phase-1 fetch timestamp that could admit pre-reply approvals, and the compare call for the descendant check named neither the field nor the pass condition [instruction-quality-20261206T231411-jay-flowers].
- Pair regex parity sweeps with an explicit presence assertion on every required surface; a loop over matches passes when a pin is removed entirely [drift-tests-20261110T212424-jay-flowers]. For hand-maintained surface lists, also walk the enclosing directory and fail if guarded markers appear outside the list [drift-tests-20261110T212424-jay-flowers]. PR #1006 checked presence in both CI workflow copies but not the copyable recipe doc, and its hardcoded `osvTransitiveWorkflows` list could miss another workflow copy of the throwaway-lock scan, reopening issue #991’s gap [drift-tests-20261110T212424-jay-flowers].
- Derive parity expectations from the canonical source instead of hardcoding a third copy: `TestSCFR004_OfflineInstallFailure` extracts the Makefile’s `PLUGIN_TEST_NPM` pin and checks remediation output against it, while `TestRemediationConstants_CarryNpm11EscapeHatch` independently pins the literal remediation text [test-quality-20261110T202840-jay-flowers].
- When an artifact must not be created, assert its absence directly on the real production path; adding it to gitignore makes Git cleanliness checks blind to it [test-quality-20261104T200846-jay-flowers]. PR #957 pinned the no-lock behavior for `uf init` with exact-command fakes but had no absence assertion on the Makefile `plugin-test` path that ran real npm [test-quality-20261104T200846-jay-flowers].

### Family test-pattern sets

- A new member of a tool family sharing a mutation/failure primitive (recordAutoCheckpoint fail-closed catch-alls, corrupt-read outer
  catch-alls) must copy the family's complete test-pattern set: happy path, contract pins, fail-closed catch-all. The newest member is
  the one systematically skipped because existing family tests create a false impression of coverage — enumerate every member's
  catch-all error literal and grep the test tree for each before approving.
- For a documented closed failure set, iterate the exported code list on the emission side as well as the documentation side, mapping every code to a triggering fixture that asserts error status, exact code, retryability where defined, and message content [test-quality-20261125T040025-jay-flowers]. In PR #1211, the missing-args case asserted only status and no unexpected-error fixture drove the outer catch, leaving the catch-all `REVIEW_HEAD_ROOT_ERROR` unpinned despite the reported statement coverage [test-quality-20261125T040025-jay-flowers].

### CRLF and byte-offset discipline

- Shared line-grammar regexes with `$` anchors reject CRLF lines: in JavaScript `.` excludes `\r` and `$` without the `m` flag matches
  only end-of-input, so a line ending in `\r` never matches. Normalize at one point (inside the shared matcher).
- Keep byte-offset arithmetic on raw line lengths: `findTaskLine` strips the trailing `\r` for matching but accumulates `lineStart`
  from `rawLine.length + 1`, so the flip offset (`lineStart + 3`, covering `- [ ]`'s space byte) stays byte-correct — the flip point
  precedes any carriage return. Pin a single-byte flip: same total length, exactly one differing byte index.
- Derive CRLF fixtures from LF fixtures via `content.split("\n").join("\r\n")` (derivation guarantees content parity), complemented by
  a CRLF-complete fixture asserting count 0 / implement true to prove CRLF neither under- nor over-counts.

## Testing production adapters and deployed inputs

- Pair each documented process safety property—timeout cap, output bounding, and shell-less execution—with a real-process round trip, because an injected result bypasses the adapter behavior being tested [test-infrastructure-20261102T200850-jay-flowers]. In `uf_preflight_declared_checks`, tests that preset `ProcessResult.timed_out` did not cover `runProcessNoShell` converting an `execFile` killed/signal error to `timed_out` and exit code 124 [test-infrastructure-20261102T200850-jay-flowers]. Pin that conversion with a sleep script and `timeout_seconds: 1`, asserting `timed_out`, exit code 124, and the rendered annotation [test-infrastructure-20261102T200850-jay-flowers].
- Under Node, `withBun` in `helpers/bun-runtime.ts` shims `Bun.YAML.parse` with `JSON.parse`, so tests using that shim exercise only the JSON subset, not YAML comments, unquoted keys, or block lists [test-infrastructure-20261102T212357-jay-flowers]. In the preflight-declared change, `JSON.stringify` fixtures and injected `JSON.parse` left the comment-heavy, 19-line `.uf/preflight.yaml` template untested [test-infrastructure-20261102T212357-jay-flowers]. Parse the deployed template text in at least one test and exercise the production parse path with at least one hand-written YAML fixture containing comments [test-infrastructure-20261102T212357-jay-flowers]. For a deployed-file test, `model-matrix-tracked.test.ts` sets the precedent by reading the shipped matrix text, parsing it with the comment-aware `parseYamlSubset`, and validating it against the schema [test-infrastructure-20261102T212357-jay-flowers].
- Use three layers for git subprocess tools: pin the exposed argument schema and structured output, drive guards and parsing with a scripted executor, and round-trip through real git for behavior that mocks cannot establish [uf-workflow-testing-20261103T213126-jay-flowers, uf-workflow-testing-20261105T144531-jay-flowers, plugin-testing-20261108T181459-jay-flowers]. In PR #948, `pushExec` records probes and covers `BRANCH_MISMATCH`, `INVALID_INPUT`, `EXPECTED_SHA_UNKNOWN`, push porcelain variants, and no push on guarded failures; the real-git lease tests replay the #947 incident [uf-workflow-testing-20261105T144531-jay-flowers, uf-workflow-testing-20261103T213126-jay-flowers].
- Add a DE-007 Layer 3 scratch-repo round trip when adding a git command, especially when a pathspec can be unmatched in deployed consumers; assert the tool envelope and resulting index or worktree state, not just argv or registration [plugin-testing-20261108T171713-jay-flowers, plugin-testing-20261108T181459-jay-flowers]. For PR #993’s `uf_finale_stage`, use a repo with untracked-only `.uf/dewey/learnings/` to exercise `git reset -q -- .uf/dewey/learnings` where the pathspec matches nothing in the index, unlike the older tracked state in the source repo [plugin-testing-20261108T171713-jay-flowers]. A module-level `vi.mock("node:child_process")` blocks real git, so use `vi.importActual` or put the round trip in a dedicated file, following the preflight-declared, review-diff, or push precedents [plugin-testing-20261108T181459-jay-flowers].
- For shared-model choreography coverage, complement the fake-driven cases with one real-git test of the full seam: the `review_head_root` round trip exercises prepare → declared checks → release and verifies that the user’s HEAD, branch, status, untracked file, and `.git/config` remain unchanged [test-architecture-20261125T063649-jay-flowers].
- To distinguish branch-caused from pre-existing preflight failures, resolve the branch’s script in the primary checkout and run it with the merge-base worktree as cwd, so only the code under test changes [preflight-20261102T212346-jay-flowers]. Git-excluded `.uf/scripts/` trees are absent from the baseline worktree, so looking there for the script would misclassify failures; expose the primary root through `UF_PREFLIGHT_PROJECT_ROOT` for config discovery and round-trip both classifications [preflight-20261102T212346-jay-flowers].
- For a bounded-read guard, a static fixture only reaches the stat-size branch, and a concurrent append cannot reliably distinguish it from the cumulative-byte branch when both emit the same error [review-dispatch-20261105T160433-jay-flowers]. For `readDispatchArtifact` in PR #949 (RD-FR-057), script a `FileHandle` whose stat reports a small regular file but whose reads exceed the cumulative limit, either through an `importOriginal` partial mock of `node:fs/promises` open or through an extracted handle-parameterized helper [review-dispatch-20261105T160433-jay-flowers].
- Pin locale and line position when classifying subprocess errors by text: `env LC_ALL=C` stabilizes gettext output regardless of `LANGUAGE`, and a line-start signature with a word boundary prevents a target path containing “fatal: not a git repository” from impersonating the diagnostic [test-quality-20261110T202819-jay-flowers]. Test the locale prefix, a spoofed mid-line occurrence that takes the `Warn` path, and a genuine signature after a preamble that still takes the skip branch [test-quality-20261110T202819-jay-flowers].
- Treat known local preflight environmental failures as environmental, not as change-caused failures to send into the fix loop [preflight-environment-20261115T105852-jay-flowers]. On the recorded host, Node v26.12.0 breaks the stealth-init tests in `make test` and `make coverage` because the review-plugins sub-tool supports Node 20 through 24; use `PATH="$HOME/.nvm/versions/node/v24.11.1/bin:$PATH"` for the Go targets, while CI uses Node 22 [preflight-environment-20261115T105852-jay-flowers]. If a concurrent OpenCode host writes a gitignored `.opencode/package-lock.json` during `make plugin-test`, remove the stray lock per `AGENTS.md` and rerun without deleting `node_modules`; reaching the lock assertion means Vitest already exited successfully [preflight-environment-20261115T105852-jay-flowers].

## Scaffold acceptance, preservation, and asset parity

- Pair mechanism tests with one composed acceptance test for an observable scenario outcome, especially a promise that a foreign file is neither overwritten nor read [scaffold-20261105T164529-jay-flowers, scaffold-testing-20261105T164533-jay-flowers, spec-traceability-20261105T164539-jay-flowers, test-quality-20261105T164549-jay-flowers]. For PR #957’s SC-FR-003, pre-seed a foreign `.opencode/package-lock.json` in a `t.TempDir()`, run the real scaffold `Run()` through the injected-command seams, and assert byte-identical survival in the Go scaffold suite [scaffold-testing-20261105T164533-jay-flowers, spec-traceability-20261105T164539-jay-flowers, test-quality-20261105T164549-jay-flowers]. Because `reviewPluginRunOpts` fakes npm, the composed test observes survival directly but must also assert `--no-package-lock` on the install command to cover the no-read half at that seam [scaffold-20261105T164529-jay-flowers]. Ownership predicates, embed-absence checks, and command pins alone cannot catch a later cleanup or migration deleting the foreign file [scaffold-testing-20261105T164533-jay-flowers, test-quality-20261105T164549-jay-flowers].
- Test preservation wiring at the entry point as well as at the pure helper: stage the existing target that triggers the merge, call `Run()`, and assert the deployed bytes and reported disposition [scaffold-testing-20261106T180914-jay-flowers, scaffold-testing-20261106T200305-jay-flowers, test-quality-20261107T161049-jay-flowers]. For an existing `.opencode/package.json` with dev dependencies, the full-run test protects the path match, existence gate, ordering before the byte comparison, and write-group reporting that unit tests of `preservePluginDevDependencies` cannot reach [scaffold-testing-20261106T200305-jay-flowers, test-quality-20261107T161049-jay-flowers]. Follow the `TestRun_*PreservedOnRerun` pattern: when preservation makes a rewrite unnecessary, assert byte identity and `Skipped`, not `Updated` [scaffold-testing-20261106T180914-jay-flowers].
- For byte-stable manifest merges, parse both manifests to compute the merged map, then splice only the target block’s body between its structural anchor and closing line, sorting entries and encoding with the no-HTML-escape `jsonString`; full `json.Marshal` reformatting can defeat the tool-owned skip [manifest-merge-20261110T152111-jay-flowers]. Pin the anchor’s behavior with a shipped/repository round trip that reproduces the repository bytes, anchor-miss passthrough, and merge idempotence [manifest-merge-20261110T152111-jay-flowers]. `preservePluginDevDependencies` and `preservePluginRuntimeDependencies` are precedents; when adapting the sibling implementation, verify that the containment comment names the test file that actually covers the new splice [manifest-merge-20261110T152111-jay-flowers].
- Stealth `Run()` tests that assert non-deployment must control `LookPath`: a real OpenCode probe can itself write `.opencode/.gitignore`, but an empty `LookPath` can make activation fail and trigger stealth rollback [scaffold-testing-20261102T050001-jay-flowers]. Expose only node and npm, fake the version probes and npm install through `ExecCmdInDir`, and let activation take its error-free skipped path [scaffold-testing-20261102T050001-jay-flowers]. `runScaffoldWithoutExternalTools` preserves a pre-set `ExecCmd`, so tests can retain `stealthGitFake` while using the helper’s probe guards [scaffold-testing-20261102T050001-jay-flowers].
- For schema-registry changes, author the canonical schema with README and valid/invalid samples under `schemas/<name>/`, mirror the full directory under `.uf/schemas/<name>/`, and mirror the schema alone under `internal/scaffold/assets/uf/schemas/<name>/`; require identical schema blobs across all three [review-dispatch-20261115T221641-jay-flowers]. Register the canonical path in `handAuthoredSchemas` in `internal/schemas/ci_test.go` and the scaffold path in `task42CanonicalAssets` and `expectedAssetPaths` in `internal/scaffold/scaffold_test.go` [review-dispatch-20261115T221641-jay-flowers]. Update byte-identical review-dispatch plugin mirrors in the same change; drift tests check parity but do not synchronize the files [review-dispatch-20261115T221641-jay-flowers].
- Embedded additions have required a manual bump to the `uf init` file-count window in `cmd/unbound-force/main_test.go`, but the count can be derived from embedded assets minus one devcontainer and four activation-gated plugins [review-dispatch-20261115T221641-jay-flowers, test-maintenance-20261206T232929-jay-flowers]. Prefer deriving the base and controlling activation through the injected probes, as `runScaffoldWithoutExternalTools` does, or asserting that the count is either the derived base or the base plus four [test-maintenance-20261206T232929-jay-flowers]. The manual window lagged for RD-FR-066/a62fde4f, `progress-state.ts`, and `report-recovery.ts`, with failures showing up on activated developer machines while CI saw only the base count [test-maintenance-20261206T232929-jay-flowers].

## gh-backed tool extraction and CLI contracts

- Translate issue acceptance criteria into the repo’s actual harness at triage: #669’s “Tests added with mock BunShell” means mock-based gh tests with no live network, not a new BunShell mock [issue-triage-20261102T031622-jay-flowers]. As documented in `runGhCommand` in `.opencode/plugins/review-dispatch/index.ts`, the plugins use `Bun.spawn` argument arrays for shell-injection safety; reuse `.opencode/test/helpers/gh-spawn-mock.ts`, already used by the fetch-pr-review-context, fetch-pr-checks, and fetch-failed-run-logs suites [issue-triage-20261102T031622-jay-flowers]. The terminology mismatch is non-blocking, but the test criterion is a hard gate: `.opencode/vitest.config.ts` enforces a governance-controlled 94 percent statements / 85 percent branches floor over `plugins/**` and `lib/**` in `make plugin-test`, so tool-extraction issues under Constitution Principle VI / DE-001 are incompletable as written if they omit the criterion [issue-triage-20261102T031622-jay-flowers].
- For epic #659 Phase 2 gh-backed tools such as #669’s `ensure_labels` and `fetch_issue_comments`, plan shared execution extraction in the spec phase rather than duplicating the `runGhCommand` / `ghFailureError` core and its timeout, rate-limit, and `api_error` classification from `review-dispatch/index.ts` [plugin-tool-extraction-20261102T031612-jay-flowers]. Follow PR #745’s uf.unleash migration precedent to avoid a CS-004 DRY violation: put shared execution in `.opencode/lib/` modules imported by both plugins, mirror every new plugin and library asset under `internal/scaffold/assets/`, and extend the drift tests [plugin-tool-extraction-20261102T031612-jay-flowers].
- For CLI commands that can return useful JSON on nonzero exits, follow `runGhCommandTolerant` in review-dispatch and its `uf_finale_ci_poll` counterpart: use an argument-array `Bun.spawn` runner with a per-invocation `AbortSignal` timeout that resolves `{stdout, stderr, exitCode}` without throwing, and treat stdout that parses as a JSON array as authoritative on any exit code [tolerant-gh-runner-20261102T230744-jay-flowers]. Pin terminal stderr markers to the verified CLI version: gh’s “no checks reported” identifies checkless PRs and “could not resolve to a PullRequest” identifies unresolvable PRs [tolerant-gh-runner-20261102T230744-jay-flowers]. Do not match generic “not found” text, which can turn an unrelated HTTP 404 into non-retryable `PR_NOT_FOUND` and suppress poll-loop retries [tolerant-gh-runner-20261102T230744-jay-flowers].
- Classify check results from the CLI’s authoritative `bucket` field, treating unknown values as failed and surfacing them verbatim so vocabulary drift is visible instead of consuming the poll timeout [tolerant-gh-runner-20261102T230744-jay-flowers]. Preserve the existing output shape by mapping `state` to `conclusion` and `link` to `url`, leaving downstream consumers and golden-shape tests unchanged [tolerant-gh-runner-20261102T230744-jay-flowers]. Where tolerant helpers have module-local twins, give both reciprocal JSDoc pointers with the explicit trigger “a third consumer MUST trigger extraction into .opencode/lib/,” and verify with a diff that their scaffold counterparts under `internal/scaffold/assets/opencode/plugins/` are byte-identical [tolerant-gh-runner-20261102T230744-jay-flowers].

## Extraction and refactor triage

- Verify the cited mechanical prose by grepping choreography tokens rather than trusting line numbers: issue #675’s `uf.review-pr.md` citation drifted, but `checkout -b` and `fix/pr-` located the fix-branch workflow [issue-triage-20261102T025936-jay-flowers]. Verify that only mechanics move into the tool and that human confirmation and push decisions stay in the command under DE-006 [issue-triage-20261102T025936-jay-flowers]. Require the canonical and embedded uf-workflow copies, the `createXxxTool(exec: GitExec, cwd)` seam and tests in `.opencode/test/uf-workflow.test.ts`, and verification via `make plugin-test` with its 94% coverage floor [issue-triage-20261102T025936-jay-flowers]. Siblings under epic #659 Phase 2 are not duplicates if they extract different tools, and a minor optional-parameter ambiguity can wait for planning when intent and acceptance criteria are clear [issue-triage-20261102T025936-jay-flowers].
- Refactor follow-ups that name exact functions and cite a review-council dispatch correlation ID can be verified objectively by grepping the functions and inspecting the proposed extraction precedents [issue-triage-20261102T015039-jay-flowers]. For #741, that confirmed the task grammar and artifact readers in `.opencode/plugins/uf-workflow/index.ts` and shared modules such as `branch-classification.ts` and `review-dispatch-artifact.ts`; read `.opencode/lib/` directly if the hidden-directory glob returns nothing [issue-triage-20261102T015039-jay-flowers]. The index grew from 3,700+ lines at filing to 4,300+ at triage, and #769’s review-dispatch test-helper scope was related but not duplicate [issue-triage-20261102T015039-jay-flowers].

## History

- 2026-10-11/12: uf-finale establishes the DI plugin-testing pattern (GitExec/cwd injection, `node:child_process` partial mocks,
  invokeTool helper, security edge cases) — 572 tests across 23 files, 85%+ branch coverage.
- 2026-10-15: the `node:fs` mock surface extends the pattern to auto-checkpoint tools; unleash-delegate composes fakeClient with
  DelegateCommandDependencies to drive real delegation, timeout, and cancellation behavior.
- 2026-10-16: CRLF defect — parseTasksText and countUncheckedCheckboxes stripped a trailing `\r` but findTaskLine did not, so
  mark_task_complete returned TASK_NOT_FOUND on CRLF tasks.md files that parse_tasks and detect_resume accepted, violating the
  documented "the two tools cannot disagree about what counts as a task" invariant (round-2 council 6f909849, artifact 8601976b; HIGH).
- Pin decay: the round-2 fix pinned only the consumer it repaired (findTaskLine); the count consumer's pin was missed because the
  resume suite's fixtures happened to be LF-only, surfacing as maintainer feedback item 11 (MEDIUM, /uf.address-feedback on PR 745) — a
  discipline-dependent, per-consumer prescription. Resolved structurally: matchTaskLine centralization, computed-count pins through the
  resume harness, CRLF-from-LF fixture derivation.
- Contract evolution: the #707 write_unleash_summary → uf_finale_pr_context.unleashSummary field agreement
  (whatWasBuilt/howToVerify/testResults) was initially verified only by JSDoc inspection; two-sided pinning with unrelated fixtures
  leaves field-name agreement unguarded (a writer rename committed with its own test update keeps every suite green while downstream
  reads undefined). Closed with an executable connecting test in uf-finale.test.ts feeding the writer's actual output into the reader
  and asserting the consumed fields populate. Grammar-disagreement tests follow the same lesson: route every CRLF fixture through all
  consumers of the shared grammar (parse, count, mark).
- 2026-10-17: family catch-all enumeration, mechanical site enumeration, and enum single-sourcing generalize the structural lesson;
  2026-10-22 adds the "in"-operator refinement for presence/absence assertions in fakes.
