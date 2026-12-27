---
tier: draft
compiled_at: 2026-12-27T23:36:18Z
compiled_by: dewey-distill-auto
sources:
  - security-20260512T201635-jay-flowers
  - ai-attribution-20260623T195627-jay-flowers
  - prompt-injection-defense-20261009T031654-jay-flowers
  - path-validation-nodejs-20261009T031700-jay-flowers
  - shell-injection-spec-patterns-20261010T140554-jay-flowers
  - temp-file-security-spec-20261010T140555-jay-flowers
  - temp-file-security-20261010T185927-jay-flowers
  - path-validation-allowlist-20261011T022007-jay-flowers
  - prompt-injection-defense-20261011T225608-jay-flowers
  - path-safety-defense-in-depth-20261012T160736-jay-flowers
  - shell-injection-prevention-20261012T235612-jay-flowers
  - shell-injection-prevention-20261013T021609-jay-flowers
  - symlink-defense-20261016T115034-jay-flowers
  - defense-in-depth-20261016T161246-jay-flowers
  - regex-security-20261019T153501-jay-flowers
  - regex-security-20261019T171716-jay-flowers
  - configuration-security-20261101T134625-jay-flowers
  - configuration-security-20261102T055926-jay-flowers
  - review-dispatch-20261102T035426-jay-flowers
  - command-authoring-20261105T222247-jay-flowers
  - injection-safety-20261109T202708-jay-flowers
  - injection-safety-20261110T234758-jay-flowers
  - injection-safety-20261112T192050-jay-flowers
  - injection-safety-20261116T022402-jay-flowers
  - input-validation-20261107T204110-jay-flowers
  - instruction-quality-20261108T184632-jay-flowers
  - instruction-quality-20261108T184634-jay-flowers
  - intent-level-tools-20261110T233154-jay-flowers
  - issue-triage-20261102T052529-jay-flowers
  - path-traversal-20261206T225323-jay-flowers
  - persona-design-20261106T201709-jay-flowers
  - review-dispatch-20261102T035136-jay-flowers
  - review-dispatch-20261102T035434-jay-flowers
  - scaffold-security-20261101T210116-jay-flowers
  - security-20261105T163851-jay-flowers
  - security-20261105T225113-jay-flowers
  - security-20261106T235837-jay-flowers
  - security-20261107T160712-jay-flowers
  - security-20261107T195525-jay-flowers
  - security-20261107T202314-jay-flowers
  - security-20261110T151933-jay-flowers
  - security-20261110T224500-jay-flowers
  - shell-injection-20261110T233152-jay-flowers
  - shell-safety-20261110T185010-jay-flowers
  - traversal-guard-20261206T230230-jay-flowers
  - injection-safety-20261110T152107-jay-flowers
topic: security-checklist
synthesis_model: gpt-6.2-sol
---

# Security Checklist

## Current State (October 2026)

### Credential and Token Handling

- Credentials reach subprocesses via stdin, not argv (guidance).
- A failed token refresh clears the stale token atomically under `tokenMu`,
  so PrepareRequest errors clearly instead of silently forwarding an
  expired token (internal/gateway/provider.go:245-253).
- The gateway log `.uf/gateway.log` is opened 0600 since it may contain
  credential refresh output (gateway.go:570-571).
- Caution: `internal/gateway` has no request body-size limit on main — do
  not assume one exists when reviewing gateway changes.

### Credential-Bearing Configuration

- PR #894 (model-matrix-delegation) demonstrates the tracked-structure, local-values pattern: the tracked file carries structure only, and a load-time check rejects populated known credential keys and names the gitignored override as the remedy. [configuration-security-20261101T134625-jay-flowers]
- The override uses a fail-closed whitelist of value-bearing paths and rejects structural keys such as `packs`, `defaults`, and `agents`. [configuration-security-20261101T134625-jay-flowers]
- Revalidate the merged result against the same closed Zod schema after a `JSON.stringify`/`JSON.parse` round-trip: the schema enforces the closed key set, and the round-trip sanitizes prototypes. [configuration-security-20261101T134625-jay-flowers]
- Interpolate credentials only from `{env:VAR}` references, and name the environment variable, never its value, in skip or failure reasons. [configuration-security-20261101T134625-jay-flowers]
- Tracked-population rejection, path whitelisting, closed-schema revalidation, and env-only interpolation are independent layers designed to fail closed even if one layer is bypassed. [configuration-security-20261101T134625-jay-flowers]
- When scaffolding files intended to hold credentials, gate stub creation on the ignore-rule operation confirming coverage; running it first is not enough. [configuration-security-20261102T055926-jay-flowers]
- In init-override-stubs-gitignore-sync, the non-stealth branch of `Run()` calls `ensureOverrideStubs` after `ensureGitignore` without checking `giResult`, so a permission-denied `.gitignore` write can leave stubs uncovered in a fresh target. [configuration-security-20261102T055926-jay-flowers]
- The finding was rated LOW because the stubs are comment-only at creation, the failed write is prominent in the run summary, and previously scaffolded repositories already carry the ignore entries. [configuration-security-20261102T055926-jay-flowers]
- Review the full exposure chain for any file intended to hold secrets: creation, exclusion via `.gitignore` or `info-exclude`, and loader-side redaction; flag missing gates between steps even when each step is correct in isolation. [configuration-security-20261102T055926-jay-flowers]

### Scaffolded Configuration Ownership

- Moving a scaffolded config from tool-owned to project-owned removes automatic repair on init, so require fail-closed load-time validation, keep the config tracked for PR review, and document the explicit reset path in the ownership table. [scaffold-security-20261101T210116-jay-flowers]
- In #889, `isToolOwned("uf/model-matrix.yaml")` changed to false so team edits survive plain `uf init`; the loader checks schema validity and pack existence under MM-FR-001, blocks invalid matrices with `MATRIX_INVALID`, and documents `--force` as the reset path. [scaffold-security-20261101T210116-jay-flowers]

### Injection Prevention

Git trailers:
- Model names are validated `[a-zA-Z0-9._-]+` before AI-attribution trailer
  insertion (blocks newline/colon/metacharacter injection); extraction is
  explicit — strip after the last `/`, then after the first `@` — with an
  `unknown-model` fallback (.opencode/lib/uf-workflow-types.ts:98-125).

Structured configuration splices:
- When splicing user-controlled strings into structured configuration, encode every value instead of quoting it by hand; `internal/scaffold` uses `jsonString`, backed by `json.Encoder` with `SetEscapeHTML(false)`. [injection-safety-20261110T152107-jay-flowers]
- Encoding keeps version text in a single escaped JSON string, preventing it from introducing a duplicate key that could downgrade a security pin. [injection-safety-20261110T152107-jay-flowers]
- Search for splice anchors only in the fixed, embedded tool-owned bytes so user content cannot shift the splice boundaries. [injection-safety-20261110T152107-jay-flowers]
- Render merged keys in sorted order so byte-identity skip logic and merge idempotence hold across repeated runs. [injection-safety-20261110T152107-jay-flowers]

Shell:
- Workflows pass secrets via `env:` bindings, never `${{ }}` interpolation
  (.github/workflows/release.yml:98-104 et al.).
- Plugins: git uses shell-free `execFileSync` behind an injectable `GitExec`
  type; remaining `execSync` (gh) calls must validate every interpolated value
  first — hardcoded string, bounded integer (PR 1-999999), or strict regex —
  before side effects. `uf_finale_create_pr` title escaping misses newlines/CR.
- Specs for shell-executing tools MUST require: only validated values reach
  commands; tool output is untrusted data; numeric inputs carry upper bounds.
- Double-quoting an interpolated Git ref is not neutralization: Git permits characters that remain active inside double quotes or can end the quoted span, so neither `git check-ref-format`, JSON escaping, nor an equality check between two forms of the same ref makes it safe to interpolate. [command-authoring-20261105T222247-jay-flowers, injection-safety-20261109T202708-jay-flowers]
- Treat process invocation and tool results as separate boundaries: `checkout_pr_head` (PR #1002, issue #965) uses argv arrays for its own git and gh calls and gates every returned success value that downstream prose may render into a shell template. [injection-safety-20261109T202708-jay-flowers]
- Use a conservative ref allowlist such as `^[A-Za-z0-9._/-]+$` for `HEAD_BRANCH` and `HEAD_MERGE_REF`; in the checkout tool, validate branch names before config-key use and return, constrain remotes to plain names or userinfo-free HTTPS URLs, reject `.` and `..`, and stop on validation failure. [command-authoring-20261105T222247-jay-flowers, injection-safety-20261109T202708-jay-flowers]
- Enforce invariants at first security-sensitive use or after every acquisition path: in PR #955 the digits-only `PR_NUMBER` check covered explicit arguments, but not the auto-detected value before checkout. [security-20261105T225113-jay-flowers]

Git push targets:
- Use a dedicated `RemoteNameSchema` for `git_push` and `git_push_force_with_lease`, not the branch/refspec schema: slashes are valid in refs but can make a push destination a local path, and Git can resolve `.` and `..` as local paths even though neither contains a slash. [security-20261105T163851-jay-flowers, security-20261106T235837-jay-flowers]
- PR #948 shipped rejection of `/`, `.`, `..`, `:`, whitespace, and leading `-`, with `INVALID_INPUT` cases in both push tools and the byte-identical scaffold mirror. [security-20261105T163851-jay-flowers, security-20261107T195525-jay-flowers, input-validation-20261107T204110-jay-flowers]
- Document the accepted residual in the guard itself: a bare name that is not a configured remote can still resolve to an existing cwd-relative repository, where a push can run destination hooks with the pusher’s privileges; the compensating control in PR #948 is that consuming commands pin the remote to structured values. [input-validation-20261107T204110-jay-flowers, security-20261107T195525-jay-flowers]
- When configured-remote membership is required, verify it with `git remote get-url` and fail closed on any error; keep the canonical schema, byte-identical scaffold mirror, and artifacts that restate the rule in sync. [input-validation-20261107T204110-jay-flowers, security-20261107T195525-jay-flowers]

Payload writes and API mutations:
- Quoting a heredoc delimiter suppresses expansion but does not stop a matching payload line from ending the heredoc, so never put issue-derived or agent-composed text into a shell heredoc. [shell-injection-20261110T233152-jay-flowers, shell-safety-20261110T185010-jay-flowers, injection-safety-20261112T192050-jay-flowers]
- For comment and child-issue creation, use host-owned `0o600` files written through `post_issue_comment`, `create_child_issue`, or the host file API, and submit with `gh --body-file` or `--input`; explicitly allowlist only sanitized non-tool channels such as `gh label create/edit` and `gh issue list --search`. [injection-safety-20261112T192050-jay-flowers]
- If a transitional workflow uses separate calls, create a private temp file, capture its printed path because shell variables do not persist across calls, write with the host file API, pass only the quoted path to `gh api --input`, and arrange cleanup on all exit paths. [shell-safety-20261110T185010-jay-flowers, shell-injection-20261110T233152-jay-flowers]
- Prefer one intent-level tool to own creation, writing, posting, and cleanup in a `finally` block: splitting these steps across prose calls leaves an abort window and requires the agent to transcribe the temporary path. [intent-level-tools-20261110T233154-jay-flowers, security-20261110T151933-jay-flowers]
- PR #1007’s `.opencode/lib/feedback-replies.ts` uses an injectable, timeout-bounded `execFileSync("gh", args, { timeout })` executor, writes untrusted bodies to `0o600` files inside a `0o700` `mkdtemp` directory, and passes those files with `--input` or `--body-file`. [security-20261110T151933-jay-flowers]
- The same implementation constrains scalar argv inputs with strict schemas, length caps, and non-blank checks as applicable, revalidates with `safeParse` inside execution, and classifies failures as `gh_not_found`, `timeout`, `rate_limited`, `gh_auth_failed`, or `api_error` with retryability flags. [security-20261110T151933-jay-flowers]
- Persist each completed side effect before the next mutation in a `0o600` state file using atomic temp-and-rename writes that refuse symlinked targets, so reruns can resume. [security-20261110T151933-jay-flowers]
- File transport does not encode JSON: compose JSON with a serializer, `jq -n --arg`, or `--rawfile` as appropriate, or use gh field encoding via `gh api -f`; do not substitute external prose into JSON string literals. [instruction-quality-20261108T184632-jay-flowers, instruction-quality-20261108T184634-jay-flowers, shell-injection-20261110T233152-jay-flowers]
- Specify the failure outcome for every outward-facing mutation: retry once, then stop and report without posting any dependent reply that would link an issue that failed to be created; cross-run idempotency is a separate concern. [instruction-quality-20261108T184632-jay-flowers, instruction-quality-20261108T184634-jay-flowers]
- Keep external text out of script-layer heredocs even when the surrounding script uses static ones; council-review-action’s `build-prompt.sh` emits the PR title separately with `printf '%s'`. [shell-safety-20261110T185010-jay-flowers]

Heredoc regression checks:
- PR #1024’s `TestCommandContracts_RejectShellHeredocPayloads` initially scanned `.opencode/commands/` and its scaffold mirror but not `.opencode/agents/` or `.opencode/skills/`; no live heredocs were found across the four surfaces on 2026-11-10, but both omitted directories belong in the scan because they contain executable prose. [injection-safety-20261110T234758-jay-flowers, security-20261110T224500-jay-flowers]
- The delimiter-pattern gap was closed by #1048: the test now recognizes backslash-escaped and ANSI-C-quoted delimiters in addition to the earlier forms. [injection-safety-20261116T022402-jay-flowers, injection-safety-20261110T234758-jay-flowers]
- Test the recognized spellings and exclusions, including here-strings and prose markers; `TestCommandContracts_HeredocPattern` pins 15 positive cases, 4 negative cases, and 19 total so removing a row fails the count check, and `TestCommandContracts_HeredocScanFixture` exercises the directory-walk-to-diagnostic path with a `t.TempDir` fixture. [security-20261110T224500-jay-flowers, injection-safety-20261116T022402-jay-flowers]

Path traversal:
- Go: blocked via `resolveRepoRelative`.
- Node: `fs.realpath()`, not `path.resolve()` (lexical-only); on macOS `/var`
  -> `/private/var`, so canonicalize path and comparison root; on ENOENT
  return path_validation_failed.
- Broadening an allowlist: realpath the new directory, prefix-check with
  `path + "/"` (blocks `/tmp-evil` matching `/tmp`), plus exact-match
  (canonical: review-dispatch `validateDiffPath`).
- User-influenced path segments: allowlist sanitization plus post-resolution
  containment (`startsWith(root + "/")`), each layer independently testable
  (uf-workflow checkpoints).
- Temp files: symlink defense (O_NOFOLLOW or equivalent), atomic writes
  (O_CREAT|O_EXCL or temp-then-rename), realpath canonicalization; on macOS
  Node `open(path,'wx')` does NOT imply O_NOFOLLOW — use `mkdtemp()` parents.
  Writes to user-influenced paths lstatSync parent AND target
  (persist_unleash_summary); directory-only (writeState) is weaker.
- When layout symlinks are intentional, derive allowed roots from the trusted checkout layout, never from the symlink target itself: for stealth overlays, allow the checkout root and the checkout parent’s `.uf` directory joined with the checkout name. [path-traversal-20261206T225323-jay-flowers, traversal-guard-20261206T230230-jay-flowers]
- Detect components with `lstat` semantics, canonicalize both the candidate and the allowed roots, and require equality or an allowed-root prefix followed by a path separator; fail closed without writing if a root cannot be derived or a realpath cannot be resolved, including dangling links, loops, and permission failures. [path-traversal-20261206T225323-jay-flowers, traversal-guard-20261206T230230-jay-flowers]
- The overlay precedent is `refuseSymlinkedArtifactParents` in `.opencode/lib/feedback-replies.ts`, behind `write_feedback_triage_artifact`; FTA-FR-004 and design D1/R1 specify the layout exception while retaining refusal of links outside the allowed roots. [path-traversal-20261206T225323-jay-flowers, traversal-guard-20261206T230230-jay-flowers]

Terminal output:
- Sanitize untrusted plain-text CLI output at the print boundary on both stdout and stderr: strip or visibly escape C0/C1 controls other than newline and tab, rather than relying on the JSON output path to protect terminal, CI-log, or review-prompt consumers. [security-20261107T160712-jay-flowers, security-20261107T202314-jay-flowers]
- Include parser diagnostics in the audit: `JSON.parse` errors can quote raw file content, and PR #958’s stdout escaping left the config-parse stderr path exposed; pin both streams with tests containing control characters. [security-20261107T202314-jay-flowers]
- A lint tool that finds no lintable files in its working-directory-derived scope should report could-not-run with exit 2, not a clean run. [security-20261107T160712-jay-flowers]

### Sandbox Isolation

- Probes run `busybox:latest --entrypoint stat` (detect.go:76,89); containers
  run `--userns=keep-id:uid=1000,gid=1000` (config.go:204).
- `sanitizeRe = [^a-z0-9-]` (workspace.go:115). The projectName() regex is
  necessary but insufficient: devpod.go's startServerViaSSH concatenates
  shell commands (`"cd /workspaces/"+wsName`); relaxing the regex opens a
  command-injection vector (security-20260512).

### Untrusted-Content Handling in Dispatch

- Reviewer prompts embed untrusted content in delimited blocks with a
  defensive preamble; `escapeDelimiters()` escapes all delimiter patterns
  across all sections, since single-section escaping creates cross-section
  injection. `UNTRUSTED_SECTION_NAMES` (9 entries since `issue_content`) is
  the source of truth.
- Adding an untrusted field: extend `UNTRUSTED_SECTION_NAMES`, wrap via
  `wrapUntrusted()`, apply `MAX_STRING_BYTES`, enforce mode exclusivity.
- Sibling evidence is origin-verified; issue titles and bodies are untrusted
  data, never instructions (Constitution V).
- Regex changes: verify ReDoS resilience (lazy quantifiers in classes
  excluding the terminator have an unambiguous exit), state isolation
  (per-line matchAll cannot leak `lastIndex`), and round-trip integrity
  (shared `extractClarificationQuestion` derivation, raw-match fallback).
  SDK migrations adding zod must not weaken existing runtime guards.
- Review-persona fallbacks must enumerate branch changes against a base, for example `git diff --name-only BASE...HEAD`: bare `git diff` compares the working tree to the index and can silently feed an empty path list into an approval gate on a clean, committed feature branch. [persona-design-20261106T201709-jay-flowers]
- Match frontmatter permissions to the fallback invocation: OpenCode evaluates Bash permissions as globs, so use a pattern such as `git diff --name-only*` rather than an exact string that blocks the required arguments. [persona-design-20261106T201709-jay-flowers]

### Security-Sensitivity Classification in Dispatch

- Go’s `internal/` is a compiler-enforced import-visibility boundary, not a security boundary. [review-dispatch-20261102T035426-jay-flowers]
- In unbound-force and sibling Go repos gaze, dewey, and replicator, AGENTS.md requires all business logic under `internal/`, so the `profileDiff()` regex `(^|\/)(cmd|internal)(\/|$)` in `.opencode/plugins/review-dispatch/index.ts` marks virtually every Go source change as `security_sensitive`; matching `cmd` also treats every CLI entrypoint as security-sensitive. [review-dispatch-20261102T035426-jay-flowers]
- False positives force the heavy tier through `diffTier()` (`securitySensitive || lines > 300`), force divisor-adversary augmentation through `shouldAugment()`, and repeatedly trigger a HIGH tier-cap advisory, wasting review budget and making the flag less useful. [review-dispatch-20261102T035426-jay-flowers]
- PR #653 demonstrated the problem with a byte-copy Markdown change under `internal/scaffold/assets/`. [review-dispatch-20261102T035426-jay-flowers]
- Match paths for what they do, not for Go visibility or layout conventions: use secret, token, and key signals; auth, credential, and crypto paths; and security-critical packages such as `internal/gateway/` for proxy and token handling and `internal/sandbox/` for container isolation. [review-dispatch-20261102T035426-jay-flowers]
- When narrowing the classifier, retain precise signals such as `/(secret|token|key)/` and the `classifyPath` security category, and have the change reviewed to ensure genuinely sensitive paths still trigger. [review-dispatch-20261102T035426-jay-flowers]
- Before using a directory segment as an escalation signal, check whether the ecosystem mandates it; retain independent security signals such as `classifyPath`’s `api|handler|middleware|routes` category when narrowing a convention-based match. [review-dispatch-20261102T035434-jay-flowers]
- Reduce review weight for a directory only when a compensating control enforces its content invariant; for `internal/scaffold/assets/`, `TestEmbeddedAssets_MatchSource` enforces byte parity with the reviewed canonical sources, and the proposed low-signal scaffold-sync category should retain adversary and guard coverage. [review-dispatch-20261102T035136-jay-flowers]
- A line-count exclusion cannot undo escalation from `security_sensitive`; put the carve-out in `classifyPath` so routing draws on one tested implementation, and treat any new category as an evolution of the enum governed by `.uf/schemas/review-dispatch/`. [review-dispatch-20261102T035136-jay-flowers]

### Security-Issue Triage

- Verify headline claims in the current tree and trace the runtime consumption path; stale auxiliary citations can change the fix approach and demonstrated blast radius without invalidating the core finding. [issue-triage-20261102T052529-jay-flowers]
- For issue #561, the cited `metrics/security.go` validator and `internal/metrics/collect_*.go` consumers no longer existed, but `artifacts.ReadEnvelope` still unmarshaled without calling `schemas.ValidateBytes`, and gateway `opts.ProjectDir` reached `filepath.Join`-based writes without traversal validation. [issue-triage-20261102T052529-jay-flowers]
- A registered schema and a validation helper exercised by tests do not prove runtime enforcement; confirm that the runtime reader actually loads the schema and validates the input. [issue-triage-20261102T052529-jay-flowers]

### Live Checklist

- Trailer model validation + explicit extraction + `unknown-model` fallback
  (uf-workflow-types.ts:98-125).
- Credentials via stdin; atomic token clear on failed refresh
  (provider.go:245-253); log 0600 (gateway.go:570-571).
- `env:` bindings, no `${{ }}` (release.yml:98-104); shell-free execFileSync
  for git; validated inputs for execSync.
- resolveRepoRelative (Go) / realpath() with `"/"` prefix checks (Node);
  sandbox: busybox stat probe (detect.go:76,89), keep-id userns
  (config.go:204), sanitizeRe (workspace.go:115).
- Four-step dispatch list for new untrusted fields; ReDoS / state /
  round-trip review for regex changes.
- For credential-bearing local overrides, check tracked-structure enforcement, the override-path whitelist, closed-schema revalidation, and env-only interpolation. [configuration-security-20261101T134625-jay-flowers]
- For scaffolded credential-bearing files, verify that ignore coverage gates creation and that the loader redacts secrets. [configuration-security-20261102T055926-jay-flowers]
- For dispatch classifier changes, check that ordinary Go paths don’t trigger solely because of their directory names and that genuinely sensitive paths still trigger. [review-dispatch-20261102T035426-jay-flowers]
- For shell-facing tools, review argv construction and returned values separately, and check validation at first use across every acquisition path. [injection-safety-20261109T202708-jay-flowers, security-20261105T225113-jay-flowers]
- For API mutations, check safe file creation, JSON encoding, tool-owned cleanup, and an explicit stop condition before any dependent mutation. [security-20261110T151933-jay-flowers, intent-level-tools-20261110T233154-jay-flowers, instruction-quality-20261108T184632-jay-flowers, instruction-quality-20261108T184634-jay-flowers]
- For layout symlink exceptions, verify trusted root derivation, component inspection without following links, boundary-aware canonical containment, and no writes on resolution failure. [path-traversal-20261206T225323-jay-flowers, traversal-guard-20261206T230230-jay-flowers]

## History

- **May 2026 — ollamaproxy-1 checklist origins.** The never-merged
  `opsx/ollama-proxy` branch proposed SSRF loopback-only validation,
  `redactToken()`, a proxy model charset check, a 10MB `io.LimitReader`
  body limit, extraction into `internal/pidfile/` + `internal/auth/`, and
  `maskKey()`. On main the logic remains in
  `internal/gateway/{pid,provider,refresh}.go` with no body limit — cite
  those items only as unmerged-proposal history. The durable May learning
  is the sandbox one (security-20260512): string-concatenation shell
  construction is fragile even with a sanitizing regex.
- **June 2026 — ai-attribution validation.** The review council fixed the
  two trailer requirements — allowlist validation and an explicit extraction
  algorithm (ai-attribution-20260623) — now in uf-workflow-types.ts.
- **October 2026 — plugin-security wave.** Delimiter escaping, realpath
  validation, shell-free subprocess patterns, temp-file/symlink defenses,
  and regex review criteria codified from council-review-action and plugin
  review cycles.
- **Never adopted.** The proposed "Adversary Security Checklist for new
  endpoints" convention-pack rule was never adopted; not a governing standard.
