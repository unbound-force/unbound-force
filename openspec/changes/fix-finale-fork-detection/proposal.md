# Proposal: fix-finale-fork-detection

## Why

Issue #1583: `uf_finale_pr_context` reports `isFork: false` in a
fork checkout that has an `upstream` remote. The tool runs
`gh repo view --json isFork` with no repo argument
(`.opencode/plugins/uf-finale/index.ts`, scaffold-asset twin at
`internal/scaffold/assets/opencode/plugins/uf-finale/index.ts`,
around line 515). With no argument, `gh` resolves the repository
from the git remotes and prefers a remote named `upstream` over
`origin`. In the usual fork layout:

    origin    git@github.com:jflowers/unbound-force.git
    upstream  git@github.com:unbound-force/unbound-force.git

the tool asks about the parent, gets `isFork: false`, and returns
`forkParent: null`. The question the tool answers ("is the repo
we push to a fork?") and the question `gh` answers ("is `gh`'s
default-resolved repo a fork?") diverge whenever `upstream`
exists.

Downstream, `/uf.finale` consumes `isFork`/`forkParent` for its
fork confirmation gate and PR targeting (`targetRepo` =
`forkParent`, head `<fork-owner>:<branch>`). A false negative
skips both, so PR creation falls back to `gh`'s own default
resolution — wrong by accident instead of right by design.
`run-pipeline-plan-repo-agnostic` (design.md D3) explicitly
relies on `/uf.finale`'s fork detection for PR targeting, so the
wrong answer propagates to the pipeline orchestrator too. This
repository's own checkout (origin = `jflowers` fork, upstream =
`unbound-force/unbound-force`) is the canonical reproduction.

## What Changes

- `uf_finale_pr_context` resolves the push remote's
  `owner/name` slug from git before asking `gh`: read
  `git remote get-url --push origin` through the injected
  `GitExec`, parse GitHub SSH and HTTPS URL forms, and validate
  the slug against a strict allow-list pattern before use.
- The tool then runs one `gh repo view <owner/name> --json
  isFork,parent` call, replacing the current two-call dance
  (`--json isFork --jq '.isFork'` then `--json parent`).
- When the slug cannot be resolved or validated (no `origin`
  remote, non-GitHub URL, hostile input), the tool falls back
  to the current behavior: `gh repo view --json isFork,parent`
  with no repo argument. Fail-soft semantics (`gh` unavailable
  implies `isFork: false`) are preserved.
- The return contract is unchanged: `isFork: boolean`,
  `forkParent: {owner, repo} | null`, all other fields as
  specified by `finale-token-reduction` and pinned by
  `golden-output-shape.test.ts`.
- Both copies of the plugin stay byte-identical:
  `.opencode/plugins/uf-finale/index.ts` and the scaffold asset.
- Regression tests cover the two-remote fork layout (asserting
  the `gh` call carries the explicit `origin` slug), the
  origin-only non-fork layout, HTTPS parsing, the fallback,
  hostile-URL rejection, credential-bearing URL leak
  prevention (slug derived from host and path alone),
  whitespace/over-length input hygiene, and malformed
  successful `gh` output failing soft; existing `execSync`
  mock matchers are updated to the single-call form.
- Spec record: a MODIFIED `plugin-tools` delta restates the
  `uf_finale_pr_context tool` requirement with the fork-detection
  contract; `finale-token-reduction`'s delta carries a light
  inline supersession annotation (fix-tui-git-output-leak
  precedent) and an archive-order constraint.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plugin-tools` — `uf_finale_pr_context` fork detection:
  push-remote-first slug resolution, one combined `gh` call,
  strict slug validation, no-argument fallback.

### Removed Capabilities

None.

## Impact

- **Files**:
  `internal/scaffold/assets/opencode/plugins/uf-finale/index.ts`,
  `.opencode/plugins/uf-finale/index.ts` (mirror),
  `.opencode/test/uf-finale.test.ts`,
  `.opencode/test/golden-output-shape.test.ts`,
  `openspec/changes/finale-token-reduction/specs/plugin-tools.md`
  (annotation only), `CHANGELOG.md`.
- **Consumers**: `/uf.finale` and `/uf.run-pipeline-plan` read
  `isFork`/`forkParent` unchanged; no consumer edits. The
  behavior correction makes the fork PR-targeting gate engage
  where it previously silently did not.
- **Tests**: existing fork-detection mocks match
  `--json isFork --jq` / `--json parent` substrings and move to
  the combined `--json isFork,parent` form; golden-output-shape
  field expectations still hold (same return shape).
- **Scaffold drift**: the embedded-asset parity test stays green
  because both copies are edited together.
- **Tier**: OpenSpec tactical (one story, bounded blast radius,
  single repo). The change touches a data-flow decision feeding
  PR creation, so it stays above the Quick tier.
- **CHANGELOG**: fix entry required (user-visible correction on
  fork checkouts).

## Constitution Alignment

Assessed against the Unbound Force org constitution (v1.4.0).

### I. Autonomous Collaboration

**Assessment**: PASS

The fix lives entirely inside one tool of the `uf-finale`
plugin. The tool's JSON result envelope stays self-describing
and machine-parseable with unchanged field semantics, so
`/uf.finale`, `/uf.run-pipeline-plan`, and the golden-shape
contract consume it asynchronously without coordination or new
exchange formats.

### II. Composability First

**Assessment**: PASS

`uf-finale` remains independently installable and usable alone;
no new dependency is introduced and no hero-to-hero prerequisite
appears. The fix uses git plumbing already available in every
checkout the plugin supports. Scaffolds deployed to other hero
repositories receive the corrected behavior through the
scaffold-asset sync, not through patching.

### III. Observable Quality

**Assessment**: PASS

The return contract (`isFork`, `forkParent`) is a stable,
machine-parseable surface and stays byte-shape compatible. The
behavioral claim ("fork checkouts report `isFork: true`") becomes
backed by an automated regression test that fails without the
fix, satisfying the reproducible-evidence rule.

### IV. Testability

**Assessment**: PASS

Remote resolution goes through the injectable `GitExec`
(argument arrays), and `gh` stays behind the vitest-mocked
`execSync`, so every new scenario — fork layout, non-fork
layout, HTTPS form, fallback, hostile URL — is tested in
isolation with no network, no `gh` binary, and no real git
repository (typescript pack TC-001, TC-002, TC-003).

### V. Security by Default

**Assessment**: PASS

The remote URL is external input reaching a shell-command
interpolation point. The parsed slug MUST pass a strict
allow-list (alphanumeric start, restricted character set, no
`..`) before it is placed in the `gh repo view <slug>` command
string; anything else falls back rather than executing
(SC-002). No secrets, no new trust boundaries, no gate changes;
fail-soft behavior on `gh` absence is preserved.

### VI. Deterministic Execution

**Assessment**: PASS

The mechanical procedure (remote lookup, URL parsing, slug
validation, single `gh` call, fallback) moves into the
tool's code with tests instead of living as re-reasoned prose
in the `/uf.finale` command. No quality or governance gate is
touched; the command prose keeps only the judgment step
(fork confirmation question) it already owns.
