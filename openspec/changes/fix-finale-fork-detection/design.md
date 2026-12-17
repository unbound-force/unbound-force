# Design: fix-finale-fork-detection

## Context

`uf_finale_pr_context` (canonical copy
`.opencode/plugins/uf-finale/index.ts`, scaffold-asset twin
`internal/scaffold/assets/opencode/plugins/uf-finale/index.ts`,
currently byte-identical) computes `isFork` and `forkParent`
with:

    execSync("gh repo view --json isFork --jq '.isFork'")

No repository argument is passed, so `gh` resolves a default
repository from the git remotes — preferring a remote named
`upstream` over `origin`. In the standard fork layout (origin =
fork, upstream = parent) the tool therefore asks about the
parent, gets `isFork: false`, and returns `forkParent: null`
(issue #1583). When `isFork` is true a second
`gh repo view --json parent` call fetches the parent.

Consumers: `/uf.finale` (fork confirmation gate, PR targeting
via `targetRepo: forkParent` and head `<fork-owner>:<branch>`)
and, by deferral, `/uf.run-pipeline-plan` (its design D3 reuses
`/uf.finale`'s fork detection for PR targeting). The tool's git
plumbing (merge-base, log) already flows through the injectable
`GitExec` (`(args: string[], cwd: string) => string`); only the
`gh` calls use `execSync` with shell strings. The return
contract is pinned by `finale-token-reduction`'s
`uf_finale_pr_context tool` requirement and by
`.opencode/test/golden-output-shape.test.ts`.

Constitution alignment for this change is assessed in
proposal.md (all six principles PASS); this design references
it where a decision depends on a principle.

## Goals / Non-Goals

### Goals

- A fork checkout with an `upstream` remote reports
  `isFork: true` and a populated `forkParent` (issue #1583
  done-when #1).
- A checkout whose only `origin` points at a non-fork still
  reports `isFork: false` (done-when #2).
- A regression test covers the two-remote fork layout and
  fails without the fix (done-when #3; typescript pack TC-001).
- One `gh` call per invocation instead of the current one-or-two
  call dance.
- Both plugin copies stay byte-identical; scaffold drift tests
  stay green.
- Spec record consistent with the unarchived stack: MODIFIED
  delta, supersession annotation, archive-order constraint.

### Non-Goals

- Surfacing detection *uncertainty* in the tool's return value
  (the issue's "consider reporting" clause). The return contract
  is pinned (`isFork: boolean`, `forkParent: {owner, repo} |
  null`) by the `finale-token-reduction` requirement and the
  golden-output-shape test; the fallback path preserves today's
  fail-soft answer exactly. A provenance field (e.g.
  `forkDetection: "push-remote" | "default" | "unavailable"`)
  would be a consumer-visible contract change and can ride a
  future change if a consumer needs it.
- Resolving the branch's *configured* push remote chain
  (`branch.<name>.pushRemote` → `remote.pushDefault` →
  `branch.<name>.remote`). `/uf.finale` pushes through
  `git_push`, whose `remote` parameter defaults to `origin`; a
  different push target only arises from the human "Push to
  remote" question gate, which runs after `uf_finale_pr_context`
  anyway. `origin` answers the question the flow asks.
- Migrating the `gh` calls from `execSync` to `execFileSync`
  argv form. That is a wider refactor of the plugin's gh
  surface; the strict allow-list (D3) closes the injection risk
  the interpolation introduces.
- Re-pathing `finale-token-reduction`'s mis-pathed delta
  (`specs/plugin-tools.md`). That precondition belongs to that
  change's archive, as recorded by
  `retroactive-push-skill-contracts`; this change only carries
  the constraint forward.

## Decisions

### D1: Answer about `origin`'s push URL, resolved through `GitExec`

The tool asks `exec(["remote", "get-url", "--push", "origin"],
cwd)` — the effective push URL (git returns the push URL, or
the fetch URL when no push URL is configured, with
`insteadOf`/`pushInsteadOf` rewrites expanded). Rationale:

- The question `isFork` answers is "is the repository this
  branch pushes to a fork?" — `git push origin` is exactly the
  operation `/uf.finale` performs via `git_push` (default
  remote `origin`).
- `--push` over the plain fetch URL honors a configured
  `pushurl` override: if pushes land in a mirror fork, that
  mirror is the PR head repository, which is what fork
  targeting needs.
- Routing through the injected `GitExec` matches the tool's
  existing git plumbing pattern, keeps the operation testable
  without a real repository (Constitution IV; AP-002 factory
  injection), and leaves `execSync` as a gh-only surface.
- The resolved URL is external, potentially
  credential-bearing input: it is trimmed of surrounding
  whitespace and newlines, values longer than 2048
  characters or containing control characters (including
  null bytes) are treated as unparseable (fallback),
  userinfo from any parsed URL form — HTTPS or `ssh://` —
  is discarded before the host and path are examined, and
  the raw URL is never written to logs, artifacts, or
  error messages (SC-001, SC-002; Constitution V).

### D2: One combined `gh` call on both primary and fallback paths

With a validated slug: `gh repo view <owner/name> --json
isFork,parent`. Without one: the same combined call with no
repository argument — today's resolution semantics, minus the
second round trip. Requesting `parent` unconditionally is
harmless (`gh` returns `null` for non-forks) and removes the
conditional second call. Net: fork checkouts drop from two `gh`
invocations to one; non-forks stay at one. Fields taken from
the response (`parent.owner.login`, `parent.name`) are
validated with the same segment allow-lists as the local slug
before `forkParent` is set — defense in depth at the second
trust boundary (gh JSON → PR targeting), where `/uf.finale`
interpolates them into `gh pr create`.

### D3: Strict allow-list validation before interpolation

The remote URL is external input reaching a shell command
string (typescript pack SC-002; Constitution V). Pre-parse
input hygiene — trimming, the 2048-character and
control-character bounds, and userinfo discard — is specified
in D1 and precedes this validation. After parsing
`owner/name`, `owner` MUST match
`^[A-Za-z0-9](?:[A-Za-z0-9]|-(?=[A-Za-z0-9])){0,38}$`
(GitHub owner rules: alphanumeric, single interior hyphens,
at most 39 characters) and `name` MUST match
`^[A-Za-z0-9][A-Za-z0-9._-]*$` (repo names allow `.`,
`_`, `-`) before either is placed in the
`gh repo view <slug>` command. This rejects spaces,
`;`, backticks, `$`, slashes-in-segment, and leading-dot
(`..`) traversal. A rejected slug falls back to the
no-argument call rather than executing. Alternative (rejected
for scope): `execFileSync` argv form would remove the
interpolation risk structurally but refactors the plugin's gh
call pattern beyond this fix.

### D4: Fallback preserves current semantics, fail-soft preserved

Slug resolution can fail three ways: git error (no `origin`
remote), non-GitHub host, validation failure. All three fall
back to the no-argument combined call — byte-for-byte today's
behavior for those layouts (gh's own default resolution),
per the issue's instruction. A failing `gh` on either path
leaves `isFork: false`, `forkParent: null` inside the same
try/catch fail-soft boundary the tool already uses; no new
error envelope, no contract change (see Non-Goals for the
uncertainty trade-off). A successful `gh` call whose output
cannot be parsed as the expected shape (invalid JSON, a
missing or mistyped `isFork`, `isFork: true` with a null or
malformed parent) fails soft the same way. That last limb is
a behavior change from the current two-call parsing, where
`isFork: true` with a malformed parent yields
`isFork: true`, `forkParent: null`; the regression test
(D5) pins the new contract.

### D5: Test strategy — mocks move to the combined form, plus the regression

`.opencode/test/uf-finale.test.ts` mocks `execSync` by command
substring (`--json isFork --jq`, `--json parent`); those
matchers move to the combined `--json isFork,parent` form and
the injected `GitExec` mock answers
`["remote", "get-url", "--push", "origin"]`. New cases
(typescript pack TC-001/TC-002/TC-003):

- Two-remote fork layout: `origin` returns the fork SSH URL;
  the test asserts the `gh` call carries the explicit
  `jflowers/unbound-force` slug and the tool returns
  `isFork: true` + parent — the test that fails without the
  fix.
- Origin-only non-fork over HTTPS (done-when #2) with the
  slug asserted.
- Non-GitHub URL → no-argument fallback call.
- Credential-bearing URL
  (`https://oauth2:secret-token@github.com/jflowers/
  unbound-force.git`) → slug derived from host and path
  alone (`jflowers/unbound-force`), the credential never
  reaching a command string, log, or artifact.
- Whitespace-padded or over-length URL (including control
  characters) → treated as unparseable, no-argument
  fallback call.
- Metacharacter-bearing slug → validation rejection, fallback,
  never interpolated.
- Malformed successful `gh` output (invalid JSON, missing or
  mistyped `isFork`, `isFork: true` with a null or malformed
  parent) → `isFork: false`, `forkParent: null`.
- `gh` throws → `isFork: false`, `forkParent: null`.

`.opencode/test/golden-output-shape.test.ts`'s execSync mock
regex (`/^gh repo view --json isFork --jq '\.isFork'$/`) is
updated to the combined form; its field-level assertions are
unchanged because the return shape is unchanged.

### D6: Spec record — MODIFIED restatement with supersession annotation

Following the `retroactive-push-skill-contracts` precedent for
the same capability: a MODIFIED delta restates the
`uf_finale_pr_context tool` requirement (name addressing kept,
no new FR ids, `Previously:` paragraph per MP-013), the
capability header records archive ordering (after
`finale-token-reduction`) and the mis-pathed-file
precondition, and `finale-token-reduction`'s delta gains a
light inline annotation at the fork-detection fields so the
supersession record travels with the text when it archives.
The return-contract portion and the two original scenarios
carry forward verbatim — this change alters only how
`isFork`/`forkParent` are derived.

### D7: Mirror sync and gate posture

The scaffold asset is edited first, then mirrored to
`.opencode/plugins/uf-finale/index.ts` (byte-identical, `cmp`),
keeping the embedded-asset parity test green. No quality or
governance gate is touched: the 94% plugin coverage floor,
CI flags, and review limits are untouched (Gatekeeping rule);
the new tests add coverage, they do not relax anything.

## Risks / Trade-offs

- **Fallback path inherits gh's upstream preference.** When
  `origin` is unresolvable, the no-argument call can still
  answer about `upstream`. Accepted: that layout excludes the
  standard fork checkout (which has a resolvable `origin`),
  and the issue explicitly mandates this fallback. No worse
  than today for those layouts.
- **Mock churn from the command-shape change.** Existing
  tests matching the two-call forms break; they are updated
  in the same change as the code (test-first where practical).
  The golden-output-shape regex is the only cross-file mock.
- **`pushurl`/`pushInsteadOf` rewrites can disagree with the
  branch's tracking remote.** The effective push URL is the
  honest answer to "where does `git push origin` land", which
  is the PR head repo; a disagreement with tracking config is
  an operator misconfiguration, out of scope.
- **isFork computed before the push-remote question gate.** If
  a human overrides the push remote at `/uf.finale`'s question
  gate, the earlier fork answer may describe `origin` rather
  than the override. Accepted: the answer is correct for the
  default flow, and the gate itself re-asks the human.
- **Archive-order coupling.** This change cannot archive
  before `finale-token-reduction` (its restated requirement
  would be overwritten by the older delta's archive). The
  constraint is recorded in the delta header, proposal, and
  here; the archiver fails safely on the mis-pathed file, as
  already established by the precedent change.
