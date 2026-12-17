<!-- capability: plugin-tools
     change: fix-finale-fork-detection
     Archive ordering: this change MUST archive after
     finale-token-reduction (whose "uf_finale_pr_context tool"
     text it restates and corrects). Precondition carried from
     retroactive-push-skill-contracts (same target file):
     finale-token-reduction's delta file is mis-pathed
     (specs/plugin-tools.md instead of specs/plugin-tools/
     spec.md) and is ignored at apply/archive as-is; it must be
     re-pathed before or at its archive, or this delta's
     MODIFIED has no target spec to modify and the archive
     fails safely.
     Supersession strategy: this MODIFIED delta restates the
     "uf_finale_pr_context tool" requirement from
     finale-token-reduction's text with the fork-detection
     contract corrected to push-remote-first resolution
     (#1583). The finale-token-reduction delta itself gains a
     light inline annotation at the fork-detection return
     fields. Design rationale: design.md D1-D4 in this change.

Requirement numbering: this delta allocates no new
requirement ids. The plugin-tools capability's requirements in
the unarchived stack (finale-token-reduction/specs/
plugin-tools.md) use requirement-name addressing with no FR
ids; this delta keeps that addressing unchanged, matching the
retroactive-push-skill-contracts numbering decision for the
same capability. The "uf_finale_pr_context tool" requirement is
restated below with the corrected fork-detection contract.
Sibling capabilities' requirements live in their own change
directories (unleash-summary under persist-unleash-summary,
git-push contracts under retroactive-push-skill-contracts in
this same capability).

## MODIFIED Requirements

### Requirement: uf_finale_pr_context tool

The `uf-finale` plugin MUST provide `uf_finale_pr_context`
that gathers PR creation context.

The tool MUST return:
- `existingPr`: `{number, url, title}` or `null`
- `isFork`: boolean
- `forkParent`: `{owner, repo}` or `null`
- `templateSections`: array of section names from
  `.github/PULL_REQUEST_TEMPLATE.md`
- `commitLog`: array of `{sha, subject}`
- `diffStat`: output of diff stat against base
- `originatingIssue`: number or `null` (from
  `.openspec.yaml` `originating_issue` field)
- `unleashSummary`: `{whatWasBuilt, howToVerify,
  testResults}` or `null` (from
  `.uf/artifacts/unleash-summary/<branch>.json`)

Fork detection MUST answer about the repository the branch
pushes to, never about `gh`'s default-resolved repository.
The tool MUST implement the following resolution order:

1. Resolve the push remote's URL through the injected
   `GitExec` with `git remote get-url --push origin`
   (git returns the push URL, falling back to the fetch URL
   when no push URL is configured, so the answer always names
   the repository `git push origin` would reach). The raw
   remote URL MAY embed credentials and MUST NOT be written
   to logs, artifacts, or error messages.
2. Parse an `owner/name` slug from GitHub SSH
   (`git@github.com:owner/name.git`) and HTTPS
   (`https://github.com/owner/name.git`) URL forms,
   accepting an `ssh://git@github.com/owner/name.git`
   prefix form and ignoring a trailing `.git` or `/`.
   Before parsing, the resolved URL MUST be trimmed of
   surrounding whitespace and newlines; a value longer
   than 2048 characters or containing control
   characters (including null bytes) MUST be treated
   as unparseable and take the fallback. Any userinfo
   component of any parsed URL form, HTTPS or `ssh://`
   (`scheme://user:password@host/...`), MUST be
   discarded before the host and path are examined;
   only the host and path feed slug parsing, so
   credentials can never reach the slug or a
   command string.
3. Validate the slug before any command interpolation:
   `owner` MUST match
   `^[A-Za-z0-9](?:[A-Za-z0-9]|-(?=[A-Za-z0-9])){0,38}$`
   (GitHub owner rules: alphanumeric, single interior
   hyphens, at most 39 characters) and `name` MUST match
   `^[A-Za-z0-9][A-Za-z0-9._-]*$`. A slug that fails
   validation MUST NOT reach a `gh` command string.
4. With a validated slug, the tool MUST issue exactly one
   `gh repo view <owner/name> --json isFork,parent` call,
   set `isFork` from the parsed boolean, and set
   `forkParent` from `parent.owner.login` and
   `parent.name` when `isFork` is true, validating both
   fields against the same segment allow-lists as
   step 3 — a `parent` whose fields fail validation is
   malformed output and takes step 6's fail-soft.
5. Without a validated slug (no `origin` remote, git
   failure, non-GitHub URL, failed validation), the tool
   MUST fall back to one `gh repo view --json isFork,parent`
   call with no repository argument, deriving the same
   fields from its response.
6. When the `gh` call fails (not installed, not
   authenticated, network error) or its output cannot be
   parsed as the expected shape (invalid JSON, a missing
   or mistyped `isFork`, or `isFork: true` with a null or
   malformed `parent`) on either path, the tool MUST
   return `isFork: false` and `forkParent: null`
   (fail-soft).

#### Scenario: Fork checkout with upstream remote

- **GIVEN** remotes `origin` pointing at
  `git@github.com:jflowers/unbound-force.git` (a fork) and
  `upstream` pointing at
  `git@github.com:unbound-force/unbound-force.git`
- **WHEN** `uf_finale_pr_context` is called
- **THEN** the tool issues
  `gh repo view jflowers/unbound-force --json isFork,parent`
  (never a no-argument form)
- **AND** returns `isFork: true` and `forkParent:
  {owner: "unbound-force", repo: "unbound-force"}`

#### Scenario: Single non-fork origin over HTTPS

- **GIVEN** the only remote is `origin` pointing at
  `https://github.com/unbound-force/unbound-force.git`
  (not a fork)
- **WHEN** `uf_finale_pr_context` is called
- **THEN** the tool issues
  `gh repo view unbound-force/unbound-force --json
  isFork,parent`
- **AND** returns `isFork: false` and `forkParent: null`

#### Scenario: Unparseable remote falls back

- **GIVEN** `git remote get-url --push origin` returns a
  non-GitHub URL such as `https://gitlab.com/owner/name.git`
- **WHEN** `uf_finale_pr_context` is called
- **THEN** the tool issues `gh repo view --json isFork,parent`
  with no repository argument and derives `isFork` and
  `forkParent` from that response

#### Scenario: Hostile remote URL is never interpolated

- **GIVEN** the resolved origin URL yields a slug whose
  segments contain shell metacharacters (spaces, `;`,
  backticks, `$`, or a leading `.`)
- **WHEN** fork detection runs
- **THEN** the slug fails allow-list validation and the tool
  falls back to the no-argument `gh` call
- **AND** no metacharacter ever reaches a command string

#### Scenario: Credential-bearing remote URL is not leaked

- **GIVEN** `git remote get-url --push origin` returns
  `https://oauth2:secret-token@github.com/jflowers/
  unbound-force.git`
- **WHEN** fork detection runs
- **THEN** the tool derives the slug `jflowers/unbound-force`
  from the host and path alone and issues
  `gh repo view jflowers/unbound-force --json isFork,parent`
- **AND** the embedded credential never reaches a `gh`
  command string, log line, artifact, or error message,
  for HTTPS and `ssh://` URL forms alike

#### Scenario: gh unavailable fails soft

- **GIVEN** the `gh` CLI is not installed or not
  authenticated
- **WHEN** `uf_finale_pr_context` is called
- **THEN** the tool returns `isFork: false` and
  `forkParent: null` alongside the remaining context fields

#### Scenario: Malformed gh output fails soft

- **GIVEN** the `gh repo view --json isFork,parent` call
  succeeds but returns output that is not the expected
  shape (invalid JSON, a missing or mistyped `isFork`, or
  `isFork: true` with a null or malformed `parent`)
- **WHEN** `uf_finale_pr_context` is called
- **THEN** the tool returns `isFork: false` and
  `forkParent: null` alongside the remaining context
  fields, without throwing

#### Scenario: New PR with unleash-summary

- **GIVEN** no existing PR for the branch and an
  unleash-summary artifact exists
- **WHEN** `uf_finale_pr_context` is called
- **THEN** the tool returns `{existingPr: null, ...,
  unleashSummary: {whatWasBuilt: "...",
  howToVerify: "...", testResults: "..."}}`

#### Scenario: Existing PR

- **GIVEN** an open PR #42 exists for the branch
- **WHEN** `uf_finale_pr_context` is called
- **THEN** the tool returns
  `{existingPr: {number: 42, url: "...", title: "..."},
  ...}`

Previously: the requirement (as added by
finale-token-reduction) specified the fork fields
`isFork`/`forkParent` but left the detection mechanism
unspecified. The shipped implementation ran
`gh repo view --json isFork --jq '.isFork'` with no
repository argument and a second `gh repo view --json parent`
call when `isFork` was true; because `gh` prefers the
`upstream` remote when resolving a default repository, a fork
checkout with an `upstream` remote answered about the parent
and returned `isFork: false` with `forkParent: null` (#1583).
This delta keeps the return contract and the two carry-over
scenarios verbatim and adds the push-remote-first
fork-detection contract above.

## REMOVED Requirements

None.
