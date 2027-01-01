# Security Risk Register

Known risks for the council review pipeline. Items marked
**Accepted** have mitigations that reduce severity to an acceptable
level. Items marked **Tracked** have open issues for further
hardening.

## Tracked Risks (open issues)

### T1: Automatic invocation enables token exhaustion

**Risk**: Any PR triggers a review, consuming Vertex AI tokens.
A flood of PRs or rapid re-pushes could exhaust the token budget.

**Mitigations in place**: Org membership gate (non-members skipped),
concurrency dedup (cancel in-progress on new push).

**Tracked in**: complytime/org-infra#429 (comment trigger),
complytime/org-infra#430 (token consumption controls).

### T2: Network exfiltration via model tool use

**Risk**: A prompt injection could cause the model to exfiltrate
private repo data via shell commands, web fetches, or MCP servers.

**Mitigations in place**:
- `OPENCODE_CONFIG_CONTENT` permission config denies bash, edit,
  webfetch, websearch, skill at the OpenCode runtime level
  (hard enforcement via the permission system; on v2 the fused
  artifact's `permissions` array denies every tool by default
  instead — see A3)
- `--pure` flag prevents external MCP plugins from loading (v1;
  on v2 the sanitized scratch layout removes repo plugins and
  MCP servers from the run directory — see A3)
- Agent frontmatter (`permission: bash: deny, edit: deny,
  webfetch: deny`) provides defense-in-depth at the agent level
- Prompt instructions prohibit shell/network use (soft boundary)

**Tracked in**: complytime/org-infra#429 Phase 2 (harden-runner
egress block — network-level enforcement, independent of OpenCode).

### T3: Workflow file tampering

**Risk**: A PR could modify the council review workflow files to
weaken security controls.

**Mitigations in place**: `issue_comment` trigger (once implemented)
runs workflow code from `main`, not the PR branch.

**Tracked in**: complytime/org-infra#429 Phase 4 (CODEOWNERS), Phase
5 (workflow change detection).

## Accepted Risks

### A1: Output content injection

**Risk**: A successful prompt injection could craft the model's review
output to contain misleading security advice, phishing links, or
GitHub markdown that mimics trusted UI elements (e.g., fake approval
badges). The review output is posted directly to the PR with no
sanitization between model output and `gh pr comment`.

**Mitigations**: The prompt's defensive preamble instructs the model
to treat all diff content as untrusted and ignore override attempts.
The output is constrained to a fixed JSON schema (summary string +
inline comments array). The `filter-diff-lines.py` script validates
inline comments against diff hunks. Review comments are visibly
attributed to `github-actions[bot]`, not a human reviewer.

**Residual risk**: Low. The model would need to break out of its JSON
output contract AND the structured parsing. Even if successful, the
output is clearly bot-attributed. Reviewers should treat bot comments
with the same scrutiny as any automated tool output.

### A2: Existing review comments as injection vector

**Risk**: `prefetch.sh` passes full review bodies and inline comments
from human reviewers to the model as context. A malicious reviewer
(or compromised account) could plant prompt override instructions in
a review comment that the model then follows.

**Mitigations**: The prompt's defensive preamble applies to all input
including pre-fetched context. The org membership gate limits who can
open PRs that trigger reviews. Reviewer access requires org
membership or collaborator status.

**Residual risk**: Low. Requires a compromised org member account AND
a successful prompt injection through the defensive preamble. The
blast radius is limited to the review output — the model cannot
execute commands (the `OPENCODE_CONFIG_CONTENT` permission config
enforces this at the OpenCode runtime level).

### A3: Secrets in process environment

**Risk**: The OpenCode process runs with WIF credentials
(`GOOGLE_APPLICATION_CREDENTIALS`) and GCP project configuration
in its environment. If the model finds a way to read process
environment through a non-denied tool path, secrets could leak
into the review output posted publicly.

**Current state**: `GH_TOKEN` is unset before the `opencode run`
invocation (`run-review.sh`). `GOOGLE_APPLICATION_CREDENTIALS`
**cannot** be unset — the Vertex AI SDK reads this env var to
locate the WIF credential file for API authentication. Unsetting
it breaks auth entirely (discovered via complytime/org-infra run
#30445719456 where the review silently failed with "Non-JSON
output — comment fallback" in ~3s).

**Defense-in-depth options evaluated**:

| Approach | Security | Feasibility | Status |
|----------|----------|-------------|--------|
| Unset `GOOGLE_APPLICATION_CREDENTIALS` | Breaks auth | Not viable | Rejected |
| `OPENCODE_CONFIG_CONTENT` permission config | Denies bash/edit/webfetch/websearch/skill at runtime | Env var, merged with provider config | **Implemented** |
| `--pure` flag (no external plugins) | Reduces tool surface | CLI flag | **Implemented** (v1) |
| Sanitized scratch layout (v2) | Repo plugins/MCP/config never enter the run dir | `scripts/sanitize-layout.sh`, v2 runs only | **Implemented** |
| v2 `permissions` array (wildcard deny + read/glob/grep allows) | Denies every tool by default, including v2-only tools | Fused artifact `isolation/sanitized-opencode.json`, v2 runs only | **Implemented** |
| XDG home isolation (v2) | Runner-user config/plugins cannot influence the run | Env vars in `run-review.sh`, v2 runs only | **Implemented** |
| Agent frontmatter (`permission:`) | Denies edit/bash/webfetch per agent | Already in place | **Implemented** |
| Authenticated reverse proxy | Best — credentials never in OpenCode's process | Heavy to implement for CI | Deferred |
| Move credential file outside workspace | Marginal — SDK reads file on behalf of process | Fragile, doesn't change threat model | Not pursued |

**Mitigations in place**:
- `OPENCODE_CONFIG_CONTENT` permission config blocks shell-based
  access to process environment (`env`, `printenv`, arbitrary bash)
  at the OpenCode runtime level (bash: deny). The `read` tool
  remains allowed but `external_directory: deny` confines it to
  the project workspace; on GitHub-hosted runners the WIF
  credential file resides in `RUNNER_TEMP` outside the workspace
- `--pure` prevents external MCP plugins from bypassing permission
  restrictions (v1)
- On OpenCode v2 (opt-in via the `opencode-version` input) the
  review runs from the sanitized scratch layout built by
  `scripts/sanitize-layout.sh`: the workspace copy excludes
  `.opencode/` (whose `plugins/` auto-load even with
  `plugin: []`), the repo's `opencode.json`/`opencode.jsonc`/
  `.opencode.json`, and `.git`; only the staged agent, command,
  and pack files return. The fused, checksum-verified artifact
  (`isolation/sanitized-opencode.json`) becomes the scratch
  `opencode.json` and supplies the deny-by-default `permissions`
  array (wildcard deny + read/glob/grep allows), so the model has
  no tool path to process environment at all — every tool not
  explicitly allowed is denied, including v2-only tools the v1
  object never covered (`opencode_session_create`, `task`,
  `bash`, `webfetch`...). XDG homes point at a throwaway dir so
  a runner user's own opencode config/plugins cannot load
- `GH_TOKEN` is unset so GitHub API access is removed
- Vertex AI WIF tokens are short-lived (1 hour) and scoped to the
  specific project
- Prompt instructions prohibit shell and environment access
  (defense-in-depth, soft boundary)

**Residual risk**: Low. The model has no tool path to read process
environment — bash is denied at the runtime level, not just by
prompt instruction. A vulnerability in OpenCode's permission
enforcement could bypass this, but that would be an OpenCode bug.

### A4: Artifact integrity between workflows

**Risk**: The collect workflow uploads `pr-diff.patch` and
`pr-meta.json` as an artifact. The consumer downloads it. A
compromised or concurrent workflow could theoretically swap the
artifact contents.

**Mitigations**: GitHub scopes artifacts to the specific workflow run
ID. The consumer downloads using `run-id: ${{ inputs.triggering-run-id }}`
which is passed from the `workflow_run` event. Artifact substitution
would require compromising the GitHub Actions infrastructure itself.

**Residual risk**: Very low. GitHub's artifact isolation is a platform
guarantee.

### A5: Linked issue body injection

**Risk**: `prefetch.sh` fetches linked issue bodies (from
`Fixes #N` / `Closes #N` in the PR description). A malicious issue
body could contain prompt override instructions.

**Mitigations**: Same defensive preamble as A2. Issue creation in
the org repos is limited to members. The PR title (used to reference
issues) is truncated to 200 characters.

**Residual risk**: Low. Same reasoning as A2 — requires compromised
org member account plus successful prompt injection.

### A6: Log exposure of private repo content

**Risk**: Workflow logs are visible to anyone with repo read access.
The review output (including code snippets from private repos)
appears in logs via `echo` and `gh` commands.

**Mitigations**: For private repos, log access requires the same repo
read permission as code access — no escalation. For public repos,
the code is already public. The review output summarizes findings
rather than echoing full file contents.

**Residual risk**: Very low. No privilege escalation — log readers
already have code access.

### A7: npm supply chain for OpenCode CLI

**Risk**: The OpenCode CLI is installed via `npm install -g` —
`opencode-ai@1.15.13` by default (v1), or `@opencode/cli@<V>` when
the caller pins a 2.x `opencode-version`. npm verifies package
integrity via the registry's `integrity` field (SHA-512 shasum),
but that is name-addressed, not content-addressed — if the npm
registry were compromised or the package republished under the
same version, the install would succeed with different content.
The OpenCode CLI is the primary tool processing untrusted input.

**Mitigations**: The version is pinned to an exact semver (not a
range or `latest` tag; the input rejects non-exact forms by
convention and the install step fails closed when the installed
binary's major does not match the requested one). npm's built-in
integrity verification checks the SHA-512 shasum from the registry
on every install. GitHub-hosted runners use npm from the official
Node.js distribution. The OpenCode CLI runs with restricted
permissions (`OPENCODE_CONFIG_CONTENT` denies
bash/edit/webfetch/websearch/skill on v1; on v2 the fused
artifact denies every tool except read/glob/grep) limiting blast
radius even if the package were compromised. On v2 the isolation
config itself is checksum-verified against
`isolation/manifest.json` before every run.

**Residual risk**: Low. An npm registry compromise affecting a
specific pinned version is a supply chain event with broad ecosystem
impact, not specific to this action. The permission sandbox limits
what a compromised CLI could do.

### A8: OpenCode v2 isolation trade-offs

**Risk**: The v2 isolation model (issue #1707, FR-022) is stricter
than v1's and that strictness costs review capability and runtime
resources. These are deliberate, accepted trade-offs:

- **Read-only reviewer** — the wildcard deny leaves the model with
  read, glob, grep, question only. It can comment but never apply
  fixes, matching v1's `edit: deny` but with no escape hatches.
- **Single-agent reviews** — the wildcard deny removes the `task`
  tool, so Divisor subagent fan-out is gone on v2. The prompt's
  methodology files (`.opencode/agents/divisor-*.md`,
  `.opencode/commands/*.md`) are still staged into the scratch, and
  the single agent reads them as review methodology — the same
  degradation the v1 design explicitly avoided by keeping `task`
  allowed. Accepted for v2 because deny-by-default cannot
  distinguish "subagent spawn is fine" from "arbitrary tool use is
  not" without allow-listing `task`, which would also re-enable
  nested agent tool calls.
- **Every allow-list addition needs a test** — the fused artifact's
  allow list is asserted exactly in `test/test-pipeline.sh` (Test
  37/39) and the manifest checksum forces the artifact and its
  manifest to change together, so a new permission cannot ship
  silently.
- **Fail-closed errors** — an unparseable or unsupported OpenCode
  major, a missing scratch dir, or any drift between the fused
  artifact and its manifest hard-fails the run. A review never
  silently degrades to weaker isolation; the caller sees a failed
  step (their `continue-on-error` governs downstream behavior).
- **PR-tree duplication** — the sanitize step copies the workspace
  (minus `.git` and every opencode load path) into a scratch dir
  under `RUNNER_TEMP` on every v2 run, plus throwaway XDG homes.
  This roughly doubles the disk/IO of the review step on
  GitHub-hosted runners.

**Mitigations**: Tests 36–41 pin the exact allow list and the
fail-closed surfaces; `test/canary-v2.sh` verifies both layers
live against the hostile-repo fixture with a real v2 binary
(manual/opt-in — it needs a model).

**Residual risk**: Low. The capability losses are review-quality
degradations, not security holes; the resource cost is bounded by
runner disk. Revisit the `task` allow-list entry if v2 grows
scoped subagent permissions that cannot re-enable arbitrary tool
use.
