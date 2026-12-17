<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the same group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Plugin implementation (scaffold asset, then mirror)

- [x] 1.1 In
      `internal/scaffold/assets/opencode/plugins/uf-finale/index.ts`,
      replace the fork-detection block of
      `createUfFinalePrContextTool` (the
      `gh repo view --json isFork --jq` call and the
      conditional `--json parent` call) with push-remote-first
      resolution per design.md D1-D4: resolve the push remote
      via `exec(["remote", "get-url", "--push", "origin"],
      cwd)` inside try/catch; parse an `owner/name` slug from
      GitHub SSH (`git@github.com:owner/name.git`),
      `ssh://git@github.com/owner/name.git`, and HTTPS
      (`https://github.com/owner/name.git`) forms, ignoring a
      trailing `.git` or `/`; first trim surrounding
      whitespace and newlines from the resolved URL, treat
      values over 2048 characters or containing control
      characters (including null bytes) as unparseable,
      discard userinfo from any parsed URL form — HTTPS or
      `ssh://` (`scheme://user:password@host/...`) — before
      the host and path are examined, and never
      write the raw remote URL to logs, artifacts, or error
      messages; validate the owner segment
      against `^[A-Za-z0-9](?:[A-Za-z0-9]|-(?=[A-Za-z0-9])){0,38}$`
      and the name segment against
      `^[A-Za-z0-9][A-Za-z0-9._-]*$` before any command
      interpolation; with a validated slug issue exactly one
      `execSync("gh repo view <owner/name> --json
      isFork,parent", ...)` call, otherwise fall back to one
      `execSync("gh repo view --json isFork,parent", ...)`
      call with no repository argument; derive `isFork` from
      the parsed boolean and `forkParent` from
      `parent.owner.login` + `parent.name` when `isFork` is
      true, validating both fields against the step-3
      allow-lists (a failing `parent` counts as malformed
      output and fails soft); keep the enclosing fail-soft catch (`isFork:
      false`, `forkParent: null` on gh failure or on output
      that cannot be parsed as the expected shape: invalid
      JSON, a missing or mistyped `isFork`, or `isFork: true`
      with a null or malformed parent). Typescript
      pack: JSDoc on any new exported helper (DR-001), no
      `any` (CS-003), explicit return types (CS-005), `const`
      (CS-008), no new dependency (SC-006 dependency
      necessity).
- [x] 1.2 Mirror the exact edit into
      `.opencode/plugins/uf-finale/index.ts` and verify
      byte-identity:
      `cmp .opencode/plugins/uf-finale/index.ts
      internal/scaffold/assets/opencode/plugins/uf-finale/index.ts`
      (empty diff; the scaffold parity test also enforces
      this).

## 2. Tests (both depend on group 1; different files)

- [x] 2.1 [P] In `.opencode/test/uf-finale.test.ts`, update
      the `uf_finale_pr_context` fork-detection tests from the
      two-call mock substrings (`--json isFork --jq`,
      `--json parent`) to the combined `--json isFork,parent`
      form, teach the injected `GitExec` mocks to answer
      `["remote", "get-url", "--push", "origin"]`, and add the
      design.md D5 regression cases: two-remote fork layout
      (SSH origin URL `git@github.com:jflowers/
      unbound-force.git`; asserts the gh call carries the
      explicit `jflowers/unbound-force` slug and returns
      `isFork: true` with `forkParent` set — this test MUST
      fail without the fix, TC-001), origin-only non-fork over
      HTTPS with slug assertion, non-GitHub origin URL falling
      back to the no-argument call, a whitespace-padded or
      over-length origin URL taking the same fallback, a
      credential-bearing HTTPS origin URL
      (`https://oauth2:secret-token@github.com/jflowers/
      unbound-force.git`) deriving the
      `jflowers/unbound-force` slug from host and path alone
      with the credential never reaching a `gh` command
      string or log, metacharacter-bearing slug rejected by
      validation and never interpolated
      (TC-003 error paths), malformed successful `gh`
      output (invalid JSON, a missing or mistyped `isFork`,
      `isFork: true` with a null or malformed parent)
      leaving `isFork: false`/`forkParent: null`, and `gh`
      failure leaving
      `isFork: false`/`forkParent: null`. Tests stay
      mock-only: no network, no real `gh`, no real repository
      (TC-002, TC-005, TC-006).
- [x] 2.2 [P] In `.opencode/test/golden-output-shape.test.ts`,
      update the `uf_finale_pr_context` execSync mock (currently
      `/^gh repo view --json isFork --jq '\.isFork'$/`) to the
      combined `--json isFork,parent` form; field-level
      assertions are unchanged because the return shape is
      unchanged.

## 3. Spec record

- [x] 3.1 Add a light inline supersession annotation at the
      `isFork`/`forkParent` return fields of the
      `uf_finale_pr_context tool` requirement in
      `openspec/changes/finale-token-reduction/specs/
      plugin-tools.md` (fix-tui-git-output-leak annotation
      precedent): fork detection is superseded by
      `fix-finale-fork-detection` (push-remote-first
      resolution), which MUST archive after this change's
      own delta records.
- [x] 3.2 Run `openspec validate --strict
      fix-finale-fork-detection`: the change MUST report
      valid with zero errors; exactly two known non-blocking
      notices are expected and acceptable — the
      `.openspec.yaml` unrecognized-key warning for
      `originating_issue` (inherent to every change that
      threads an issue; checkout-pr-head precedent, read
      directly by the uf-finale plugin) and the plugin-tools
      archive-refusal INFO for the MODIFIED delta (the
      mis-pathed finale-token-reduction precondition recorded
      in this delta's header, retroactive-push-skill-contracts
      precedent).

## 4. Documentation

- [x] 4.1 Add a `fix-finale-fork-detection` entry under
      `## Unreleased` → `### Fixed` in `CHANGELOG.md` in the
      established `- <summary>` format with
      `(Spec: openspec/changes/fix-finale-fork-detection/,
      Refs: #1583)`.
- [x] 4.2 Assess the documentation gate: the fix changes
      `/uf.finale`'s observable PR-targeting behavior on fork
      checkouts, so file a documentation issue per the
      AGENTS.md documentation gate unless the
      internal-plumbing exemption is judged to apply — record
      the assessment either way.
  - Judgment: user-facing, so the exemption does not apply.
    `uf_finale_pr_context`'s return contract is unchanged
    (same field names and types), but AGENTS.md's exemption
    list ("internal refactoring, test-only, CI-only, spec
    artifacts") covers changes with no user-observable
    behavior difference, and this change has one: on a fork
    checkout with an `upstream` remote, `isFork`/`forkParent`
    are now accurate, so `/uf.finale`'s fork confirmation
    gate (step 6a) and `uf_finale_create_pr`'s `targetRepo`
    (`--repo`) parent-repo targeting engage where they
    previously silently mis-fired. The proposal's Impact
    section classifies it as a user-visible correction.
  - Docs survey: no text in `docs/` describes `/uf.finale`'s
    fork behavior, so nothing goes stale; the corrected
    behavior is undocumented. `docs/usage.md`'s `/uf.finale`
    prose covers commit, sync, push, PR, CI, and the
    behind-base rebase gate but not fork checkouts;
    `docs/architecture.md` mentions `/uf.finale` only in
    pipeline diagrams.
  - Filed: unbound-force/unbound-force#1588 (in-repo),
    labeled `docs` — what to document (fork detection, the
    where-to-target question, parent-repo PR targeting) and
    where (`docs/usage.md`); cross-links #1583 (the fixed
    bug) and #710 (broader uf-finale plugin docs).

## 5. Verification

- [x] 5.1 Run `make plugin-test` — full TypeScript suite
      (unit, integration, smoke, coverage) must pass including
      the new fork-detection tests; the 94% plugin coverage
      floor is untouched and must hold.
- [x] 5.2 Run `go test -race -count=1 ./internal/scaffold/...`
      — embedded-asset drift tests must pass after the mirror
      sync.
- [x] 5.3 Run `make check` for CI parity (lint, test, build,
      coverage gate, plugin tests) — must pass end to end.
- [x] 5.4 Verify constitution alignment per the proposal: all
      six principles PASS — artifact-envelope collaboration
      with no runtime coupling (I), standalone uf-finale
      usability with no new dependency (II), unchanged
      machine-parseable return contract plus a
      regression-test-backed claim (III), GitExec-injected and
      mock-only testability (IV), allow-list validation before
      shell interpolation with fail-soft fallback (V),
      detection procedure extracted into a tested tool with no
      gate changes (VI).
