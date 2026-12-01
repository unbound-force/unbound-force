---
tier: draft
compiled_at: 2026-12-01T21:44:34Z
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
topic: uf-workflow-testing
synthesis_model: gpt-6.2-sol
---

# UF Workflow Testing

Testing doctrine for the `.opencode/plugins/` uf-workflow tool family: drive real implementations through injected dependencies, pin contracts structurally, and keep fixtures honest about branch, encoding, and scenario state.

## Driving real implementations

- Tool factories accept injected dependencies—a `GitExec` function plus `cwd` (uf-finale precedent) or `DelegateCommandDependencies` `{client, readText, fileExists}`—so tests drive real tool logic rather than stubbing results. `executeAgentSession` runs via the `fakeClient` pattern (`invoke-agent.test.ts`): recording `session.create`/`message`/`prompt`/`abort` fakes, with responses cast `as unknown as X` via an identity `fieldsResponse` helper.
- The parent-message fake reports role `"assistant"` plus a `VariantSchema`-valid variant (default `"default"`) or host resolution fails. The child prompt fake echoes `request.body.model` so `model_mismatch` never trips. `hangPrompt: true` with `timeout: 5` exercises real timeout propagation (`DELEGATE_FAILED`, retryable, one `session.abort`); `hangMessage: true` plus `controller.abort()` after a `setTimeout(0)` tick exercises host-resolution cancellation (`DELEGATE_CANCELLED` before any create).
- Filesystem-free checkpoint tests use `vi.mock("node:fs", importOriginal)` to override `existsSync`, `lstatSync`, `readFileSync`, `mkdirSync`, and `writeFileSync`. The first-checkpoint path defaults `lstatSync` to throw `Object.assign(new Error(msg), { code: "ENOENT" })`: `isEnoent` checks `err.code`, so a plain `new Error("ENOENT")` does not work. The existing-state path mocks `lstatSync` to `{ isSymbolicLink: () => false }` and `readFileSync` to prior `ProgressState` JSON. `node:fs/promises` is a separate specifier unaffected by the `node:fs` mock; stub reads through the `readText` dependency.
- Assert via recorded calls and parsed JSON arguments: `writeFileSync` once at `resolve(cwd, ".uf/progress/<sanitizeSlug(branch)>/uf.unleash.json")` with mode `0o600` (parse the JSON string argument for the `ProgressState` shape); `mkdirSync` with recursive creation and mode `0o700`; prompt composition via `calls.prompts[0].body.parts[0].text`. An empty `GitExec` calls array proves no checkpoint on failure or omission: exec runs only for `checkpoint_step` on a verified-success run.
- An `invokeTool<T>` helper parses tool JSON output into a typed `ToolResult` discriminated union. Test `Error` and non-`Error` throws separately; use `vi.useFakeTimers` in `try/finally` for polling loops. The invocation context supplies all four fields the tool reads (`sessionID`, `messageID`, `directory`, `abort`); cast the `tool()` return to `{execute: (args, ctx) => Promise<{output}>}` and use a real `AbortController` signal for cancellation tests.
- Fakes that distinguish explicitly passed `undefined` from an absent key use an `"in"` check (`"hostVariant" in options ? options.hostVariant : "default"`); `??` and `||` defaults erase the distinction.

## Test the boundary that implements the behavior

- For cross-phase interactions, test the orchestrator as well as the sub-component. In `uf init`, the embedded asset walk created `.specify/memory/constitution.md` before `initSubTools()` ran, satisfying the bare `.specify` sentinel and suppressing `specify init` on every fresh non-force run for about two months. `TestInitSubTools_SpecifyInit` bypassed scaffolding by calling `initSubTools` directly, and no `TestRun_*` test stubbed `LookPath` for `specify`, so CI stayed green [test-architecture-20261025T183504-jay-flowers].
- Pin both delegation and the invariant that makes it possible: `TestRun_SpecifyDelegationOnFreshInit` drives the full `scaffold.Run()` on a fresh `t.TempDir()` with `LookPath` and `ExecCmd` stubbed; `TestSimpleToolsSentinelsNotScaffolded` enumerates the real configuration table and asserts that no embedded asset maps under any sub-tool sentinel [test-architecture-20261025T183504-jay-flowers].
- Pair each documented subprocess safety property—timeout cap, output bounding, shell-less execution—with a real-process round trip. In `uf_preflight_declared_checks`, every timeout test preset `ProcessResult.timed_out`, bypassing `runProcessNoShell`'s conversion of an `execFile` killed/signal error to `timed_out` and exit code `124`. Cover the conversion with a sleep script and `timeout_seconds: 1`, asserting `timed_out`, exit code `124`, and the rendered annotation [test-infrastructure-20261102T200850-jay-flowers].

## Fixture discipline

- Every artifact fixture must carry the scenario's branch. Dispatch filtering uses `rev-parse --abbrev-ref HEAD`, and `artifactJson` defaults the envelope's `context.branch`. A fixture built for the default opsx branch while the fake `GitExec` reports a speckit branch is silently filtered, making correct mode/branch filtering look like a derivation bug.
- Envelope timestamps are RFC3339 strings (`dependencies.now().toISOString()` in `envelopeFor`), so `Date.parse(string)` is correct. Numeric epoch-ms would hit the epoch-0 fail-safe fallback and are never produced in practice.
- Match mock paths rather than count calls: `readState` runs twice per invocation (reconcile, then `recordAutoCheckpoint`) and `lstatSync` three times (state file twice, progress directory before `mkdirSync`). Fake `fileExists` keys on absolute paths (`resolve(cwd, ...)` results), proving cwd confinement. After removals, grep tests for deleted identifiers to purge stale fixture metadata.
- For YAML consumers, parse the deployed template text in at least one test, and put at least one handwritten YAML fixture with comments through the production parse path. `withBun` (`helpers/bun-runtime.ts`) shims `Bun.YAML.parse` with `JSON.parse` under Node, so JSON-only fixtures don't exercise YAML comments, unquoted keys, or block-list syntax. In the preflight-declared change, `JSON.stringify` fixtures or injected `JSON.parse` left the deployed 19-line, comment-heavy `.uf/preflight.yaml` template untested. `model-matrix-tracked.test.ts` provides a precedent for testing deployed text with a comment-aware parser: it reads the matrix and runs `parseYamlSubset` plus schema validation [test-infrastructure-20261102T212357-jay-flowers].

## Structural pinning

- Centralize CRLF normalization inside or directly beside the shared matcher (`matchTaskLine`) so one pin covers every current and future consumer. Per-consumer normalization drifts (CS-004 pushes in the same direction). Enumerate pin sites mechanically—grep `matchTaskLine` call sites rather than relying on the fix's own test file.
- Assert computed counts, not absence of failure: `unchecked_count === N` and `step_statuses.implement === false` on a CRLF fixture with open tasks. A missing `\r` strip produces a false implement-complete, not an error: count `0` is indistinguishable from genuinely complete, while `null` signals a missing file. `countUncheckedCheckboxes` remains unexported by design; its only access path is `createUnleashDetectResumeTool` via the resume suite's `invokeDetectResume`/`fakeDeps` harness.
- For single-sourcing refactors such as `WORKFLOW_TIERS`, grep member literals before claiming they cannot drift. A sibling hand-maintained `z.enum` whose parsed value only feeds literal comparisons is invisible to derived-type protection; additions and renames drift silently.
- For command prose, pin the tool name **and** parameter block (`change_name`, `review_verdicts`, `learnings_stored` for `write_unleash_summary` versus the deprecated three-argument `persist_unleash_summary`). A bare tool-name `Contains` assertion passes a stale-signature call. Pin explicit spans (“Then persist the summary” to “## Guardrails”) and mechanically checkable scenario counts (ceremony blockquotes 15 to 2). Scaffold drift tests enforce byte identity between `.opencode/commands/` and `internal/scaffold/assets/`, so one embedded assertion pins both.

## Family test patterns and failure envelopes

- A new member of a tool family sharing a mutation/failure primitive (`recordAutoCheckpoint` fail-closed catch-alls, corrupt-read outer catch-alls) must copy the family's complete test-pattern set: happy path, contract pins, and fail-closed catch-all. The newest member is systematically skipped because existing family tests create a false impression of coverage. Enumerate every member's catch-all error literal and grep the test tree for each before approving.
- For a conditional executor-produced identifier such as `child_session_id`, enumerate **every** failure return site against the type documentation's presence condition, not just the executor-failure branch. Post-executor failures such as `EXPECTED_ARTIFACT_MISSING` and catch-alls such as `DELEGATE_ERROR` can occur after a child exists. On `quick/sibling-evidence-agent-guidance` (PR #881), the tool threaded the ID into `DELEGATE_FAILED` and `DELEGATE_CANCELLED` but omitted it from `EXPECTED_ARTIFACT_MISSING` even though `result.childSessionID` was in scope and the STOP message said “Check the agent output for errors” [uf-workflow-testing-20261031T024144-jay-flowers].
- Pin the failure-code × identifier-presence matrix through the real executor with recording `session.create`/`message`/`prompt`/`abort` fakes, using `hangPrompt: true` for timeout propagation. For both `DELEGATE_FAILED` and `DELEGATE_CANCELLED`, assert the exact `"child-session"` ID when `session.create` returned it and assert omission (`toBeUndefined`) when no child was created (`child_create_failed` and cancellation before child creation, respectively). Extend presence and omission coverage to the other failure codes as applicable: presence catches dropped threading; omission catches regressions that always include the field [uf-workflow-testing-20261030T212246-jay-flowers, uf-workflow-testing-20261031T024144-jay-flowers].

## CRLF and byte-offset discipline

- Shared line-grammar regexes with `$` anchors reject CRLF lines: in JavaScript `.` excludes `\r` and `$` without the `m` flag matches only end-of-input, so a line ending in `\r` never matches. Normalize at one point, inside the shared matcher.
- Keep byte-offset arithmetic on raw line lengths: `findTaskLine` strips the trailing `\r` for matching but accumulates `lineStart` from `rawLine.length + 1`, so the flip offset (`lineStart + 3`, covering the space byte in `- [ ]`) stays byte-correct. The flip point precedes any carriage return. Pin a single-byte flip: same total length, exactly one differing byte index.
- Derive CRLF fixtures from LF fixtures with `content.split("\n").join("\r\n")` to guarantee content parity. Add a CRLF-complete fixture asserting count `0` and implement `true` to prove CRLF neither undercounts nor overcounts.

## GitHub CLI tools: harness, extraction, and wire contracts

- At triage, map the issue's proposed test mechanism to the actual harness. Unbound-force issue #669 says “Tests added with mock BunShell,” but the plugins deliberately use `Bun.spawn` argument arrays, not BunShell, for shell-injection safety, as documented at `runGhCommand` in `.opencode/plugins/review-dispatch/index.ts`. The wording is non-blocking because the intent is clear: mock `gh`, with no live network. Note the mapping and reuse `.opencode/test/helpers/gh-spawn-mock.ts`, as the `fetch-pr-review-context`, `fetch-pr-checks`, and `fetch-failed-run-logs` suites do, rather than introducing a BunShell mock [issue-triage-20261102T031622-jay-flowers].
- Treat mock-based tests as a completion gate, not polish. The governance-controlled floors in `.opencode/vitest.config.ts` are 94% statements and 85% branches over `plugins/**` and `lib/**`, enforced by `make plugin-test`. Under Constitution Principle VI / DE-001, tool-extraction issues that omit the test criterion are incompletable as written [issue-triage-20261102T031622-jay-flowers].
- For epic #659 Phase 2 GitHub API tools such as #669's `ensure_labels` and `fetch_issue_comments`, plan shared execution extraction in the spec. The `runGhCommand`/`ghFailureError` core, including timeout, rate-limit, and `api_error` classification, lives in `review-dispatch/index.ts`. Follow PR #745's `uf.unleash` migration precedent: move shared logic into `.opencode/lib/` for both plugins to import instead of duplicating it (CS-004), reuse the shared `Bun.spawn` harness, and mirror every new plugin or library asset under `internal/scaffold/assets/` with extended drift tests [plugin-tool-extraction-20261102T031612-jay-flowers].
- For tolerant external-CLI JSON reads, follow `review-dispatch`'s `runGhCommandTolerant` and its `uf_finale_ci_poll` counterpart (`opsx/fix-uf-finale-ci-poll-gh-schema`, 2026-11-02): use an argument-array `Bun.spawn` runner with a per-invocation `AbortSignal` timeout, resolve `{stdout, stderr, exitCode}` without throwing, and treat stdout that parses as a JSON array as authoritative on **any** exit code [tolerant-gh-runner-20261102T230744-jay-flowers].
- Detect terminal cases with narrow stderr markers pinned to the verified `gh` version: `"no checks reported"` for checkless PRs and `"could not resolve to a PullRequest"` for unresolvable PRs. Avoid broad alternations such as `/not found|no pull request|could not find|.../`: they can misclassify unrelated errors such as HTTP 404s as non-retryable `PR_NOT_FOUND` and suppress poll-loop retries [tolerant-gh-runner-20261102T230744-jay-flowers].
- Classify checks from the authoritative `bucket` field. Treat unknown buckets as failed and surface the raw value verbatim so vocabulary drift is visible rather than consuming a poll timeout. Preserve downstream and golden-shape contracts by mapping wire `state` to `conclusion` and wire `link` to `url` [tolerant-gh-runner-20261102T230744-jay-flowers].
- Where the tolerant helper has two module-local copies, both carry reciprocal JSDoc pointers with the rule that a third consumer must trigger extraction into `.opencode/lib/`. Keep their scaffold twins under `internal/scaffold/assets/opencode/plugins/` byte-identical and verify with `diff` [tolerant-gh-runner-20261102T230744-jay-flowers].

## History

- 2026-10-11/12: uf-finale establishes the DI plugin-testing pattern (`GitExec`/`cwd` injection, `node:child_process` partial mocks, `invokeTool` helper, security edge cases)—572 tests across 23 files, 85%+ branch coverage.
- 2026-10-15: the `node:fs` mock surface extends the pattern to auto-checkpoint tools; unleash-delegate composes `fakeClient` with `DelegateCommandDependencies` to drive real delegation, timeout, and cancellation behavior.
- 2026-10-16: `parseTasksText` and `countUncheckedCheckboxes` stripped a trailing `\r` but `findTaskLine` did not, so `mark_task_complete` returned `TASK_NOT_FOUND` on CRLF `tasks.md` files that `parse_tasks` and `detect_resume` accepted. This violated the documented “the two tools cannot disagree about what counts as a task” invariant (round-2 council 6f909849, artifact 8601976b; HIGH).
- Pin decay: the round-2 fix pinned only the consumer it repaired (`findTaskLine`). The count consumer's pin was missed because the resume suite's fixtures happened to be LF-only, surfacing as maintainer feedback item 11 (MEDIUM, `/uf.address-feedback` on PR 745). The per-consumer prescription depended on discipline; the structural fix centralized `matchTaskLine`, added computed-count pins through the resume harness, and derived CRLF fixtures from LF fixtures.
- Contract evolution: the #707 `write_unleash_summary` → `uf_finale_pr_context.unleashSummary` field agreement (`whatWasBuilt`/`howToVerify`/`testResults`) was initially verified only by JSDoc inspection. Two-sided pinning with unrelated fixtures leaves field-name agreement unguarded: renaming a writer field and updating its own test can keep every suite green while downstream reads `undefined`. An executable connecting test in `uf-finale.test.ts` closed the gap by feeding the writer's actual output into the reader and asserting that the consumed fields populate. Grammar-disagreement tests follow the same lesson: route every CRLF fixture through all consumers of the shared grammar (parse, count, mark).
- 2026-10-17: family catch-all enumeration, mechanical site enumeration, and enum single-sourcing generalize the structural lesson; 2026-10-22 adds the `"in"`-operator refinement for presence/absence assertions in fakes.
