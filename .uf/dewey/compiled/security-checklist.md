---
tier: draft
compiled_at: 2026-10-25T16:35:49Z
compiled_by: rits/zai-org/glm-5-3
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
topic: security-checklist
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

### Injection Prevention

Git trailers:
- Model names are validated `[a-zA-Z0-9._-]+` before AI-attribution trailer
  insertion (blocks newline/colon/metacharacter injection); extraction is
  explicit — strip after the last `/`, then after the first `@` — with an
  `unknown-model` fallback (.opencode/lib/uf-workflow-types.ts:98-125).

Shell:
- Workflows pass secrets via `env:` bindings, never `${{ }}` interpolation
  (.github/workflows/release.yml:98-104 et al.).
- Plugins: git uses shell-free `execFileSync` behind an injectable `GitExec`
  type; remaining `execSync` (gh) calls must validate every interpolated value
  first — hardcoded string, bounded integer (PR 1-999999), or strict regex —
  before side effects. `uf_finale_create_pr` title escaping misses newlines/CR.
- Specs for shell-executing tools MUST require: only validated values reach
  commands; tool output is untrusted data; numeric inputs carry upper bounds.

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

## configuration-security-20261101T134625-jay-flowers

PR #894 (model-matrix-delegation) demonstrates a reusable config-security pattern for developer-specific credential-bearing overrides: a tracked file carries structure only (enforced by a load-time population check on known credential keys that names the override as remediation), a gitignored override carries values, and the override admits only value-bearing paths via a fail-closed whitelist (structural keys like packs/defaults/agents rejected). The merged result is re-validated against the identical closed Zod schema via a JSON.stringify/JSON.parse round-trip, which simultaneously enforces the closed key set and sanitizes prototypes. Credentials are interpolated only from {env:VAR} references, and all skip/failure reasons name the env variable — never the value. Four independent layers (tracked-population rejection, path whitelist, closed-schema re-validation, env-only interpolation) mean any single-layer bypass still fails closed.

## configuration-security-20261102T055926-jay-flowers

When a scaffold seeds per-developer files that are designed to later carry credentials (override files, local config), ordering the seeding after the ignore-rule deployment is not sufficient — the seeding must be gated on the ignore-rule write's disposition. Observed in init-override-stubs-gitignore-sync (2026-11-02): ensureOverrideStubs runs unconditionally after ensureGitignore in Run()'s non-stealth branch, so a failed .gitignore write (permission denied) in a fresh target still creates the override stubs without their gitignore coverage; the comment "Seed the per-developer override stubs ... after .gitignore" documents ordering but the code never checks giResult before proceeding. Mitigations that made this LOW rather than higher: the seeded stubs are comment-only (credential-free at creation), the failed disposition is loudly reported in the run summary, and any previously scaffolded repo already carried the entries. The general rule for reviewers: for any file whose documented purpose includes carrying secrets, trace the full exposure chain at review time — creation, exclusion (gitignore/info-exclude), and loader-side redaction — and flag missing gates between chain links even when each link is individually correct. The configuration-security-20261101 layered-validation pattern (tracked-structure / override-values / whitelist / env-only) is the authoring-side counterpart: this is its review-side mirror.

## review-dispatch-20261102T035426-jay-flowers

Go's `internal/` directory is a compiler-enforced import-visibility (encapsulation) boundary, not a security boundary — conflating the two breaks security-sensitivity heuristics. In unbound-force (and sibling Go hero repos gaze/dewey/replicator), AGENTS.md mandates ALL business logic under `internal/`, so the review-dispatch `profileDiff()` regex `(^|\/)(cmd|internal)(\/|$)` (`.opencode/plugins/review-dispatch/index.ts`) makes `security_sensitive` true for virtually every Go source change. Downstream effects: `diffTier()` forces the heavy tier (`securitySensitive || lines > 300`), `shouldAugment()` force-augments divisor-adversary, and a HIGH tier-cap advisory fires constantly — destroying the flag's discriminating signal and wasting heavy-tier review budget on trivial diffs (observed: PR #653, byte-copy markdown under `internal/scaffold/assets/`). The `cmd` path segment has the same false-positive problem (every CLI entrypoint is "security-sensitive"). Path-based security heuristics must match security-relevant semantics — secrets/tokens/keys keywords, auth/credential/crypto paths, or genuinely security-critical packages like `internal/gateway/` (LLM proxy, tokens) and `internal/sandbox/` (container isolation) — rather than language visibility conventions. When narrowing such a classifier, keep the precise signals (`/(secret|token|key)/`, `classifyPath`'s security category) and have the change reviewed so it does not under-trigger on genuinely sensitive paths.

