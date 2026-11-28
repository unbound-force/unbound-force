---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - bash-permissions-20261102T050949-jay-flowers
  - command-design-20261029T132014-jay-flowers
  - gh-cli-20261102T230740-jay-flowers
  - path-safety-20261104T150131-jay-flowers
  - process-execution-20261102T200840-jay-flowers
  - review-dispatch-20261104T150134-jay-flowers
  - untrusted-output-rendering-20261103T191451-jay-flowers
  - untrusted-output-rendering-20261103T210012-jay-flowers
topic: security-checklist
---

## bash-permissions-20261102T050949-jay-flowers

Glob-based bash permission patterns that gate CLI mutation flags must not assume a space between a shorthand flag and its value. cobra/pflag CLIs — including gh — accept glued shorthand values, so `-ftitle=x` is equivalent to `-f title=x`; a pattern requiring the spaced literal ` -f ` silently misses the glued form, and under last-match-wins ordering the command falls through to the allow default and executes without prompting. Verified while triaging unbound-force issue #569: the refine-bash-permissions rule set covered glued method flags (`-XPOST*`) but gated the `-f`/`-F` data flags only in spaced form. Write flag-gate patterns as the flag prefix followed immediately by the wildcard (`-f*`, `-F*`, no space) so spaced, glued, and glued-with-equals forms all match.

## command-design-20261029T132014-jay-flowers

Every terminal exit in a checkpoint-backed command loop needs an explicit state disposition (clear, mark, or preserve). When writing or reviewing such a command, enumerate every STOP site and walk it against the state-clearing sites exactly like gate wiring — one clear site feeding three exhaustion exits is a dead end (a re-invocation recovers the exhausted counter and immediately re-stops, contradicting any fresh-budget promise). Prefer reusing the existing clear tool (clear_progress) over inventing new marker prose choreography; if continuation-with-fresh-budget semantics are genuinely required, a counter-reset checkpoint write is simpler and less error-prone than a novel marker shape that every reader and every exit path must parse correctly. Also enumerate success-terminal early exits (e.g., an early-green check): they clear state just like the completion path, or they leak a stale budget into the next invocation. Pattern observed in /uf.fix-ci iteration-budget exhaustion dead end (PR 868 feedback thread, opsx/uf-fix-ci).

## gh-cli-20261102T230740-jay-flowers

gh CLI's --json flag validates the requested field list against the installed version's schema and aborts the whole command (non-zero exit, no data emitted) when a requested field does not exist: gh 2.91.0 (2026-04-22) `gh pr checks --json` supports only bucket, completedAt, description, event, link, name, startedAt, state, and workflow — requesting conclusion or detailsUrl fails with `Unknown JSON field: "conclusion"`. Compounding this, gh's exit codes carry state, not just success: pending checks exit 8, failing checks exit 1, and a checkless PR exits 1 with EMPTY stdout and "no checks reported" on stderr (gh never emits `[]`), so a throwing execSync consumer breaks on any non-green PR even with correct field names. Any plugin that shells out to gh MUST pin its --json field list to the verified schema of the deployed CLI and pin the exact argv in golden tests, so future schema drift fails loudly in the suite instead of silently in production. Discovered fixing unbound-force issue #895 (uf_finale_ci_poll, branch opsx/fix-uf-finale-ci-poll-gh-schema, 2026-11-02).

## path-safety-20261104T150131-jay-flowers

Hardening a path-checked read into an atomic one in Node/Bun tooling (review-dispatch readDispatchArtifact and any similar reader): fs.constants.O_NOFOLLOW is POSIX-only — undefined on Windows, where `flags | undefined` coerces to `flags | 0` and silently drops the symlink guard. The .opencode plugin suite tests under vitest/Node while opencode hosts plugins under Bun, so a green test suite does not prove the flag is defined or honored in production; and the repo carried no live O_NOFOLLOW precedent, with the recorded temp-file-security learning simultaneously recommending "O_NOFOLLOW or equivalent" and claiming Node does not expose it directly. Safe shape: feature-detect O_NOFOLLOW, fall back to the existing lstat pre-check where it is unavailable, fstat the opened handle so the size bound and the read share one inode, map ELOOP to the same fail-closed error code the lstat path produced (the symlink test asserted the code, not the message), and use a bounded read (limit+1 bytes) to also close the append-growth race. Mirror the change into internal/scaffold/assets/ (byte-parity drift tests) and land any pending size-bound test against the post-fix reader, since fstat preserves the stat-before-read sparse-truncation test strategy.

## process-execution-20261102T200840-jay-flowers

In child_process.execFile, a timeout kill and a maxBuffer overflow have different callback-error shapes: a timeout kill sets killed=true, signal='SIGTERM', code=null; a maxBuffer overflow sets code='ERR_CHILD_PROCESS_STDIO_MAXBUFFER' and leaves killed/signal unset (observed on Node 24.11 and Bun 1.4.4). It is NOT 'ENOBUFS' -- a review-loop fix in uf-workflow's runProcessNoShell (uf_preflight_declared_checks) branched on err.code === 'ENOBUFS', which never matches; the original killed+signal timeout check was already correct for overflow. Verify error shapes empirically on every target runtime before encoding them, and classify overflow by ERR_CHILD_PROCESS_STDIO_MAXBUFFER (see processResultFromExecFile, pinned by a table test of observed shapes plus a real flood round trip with a small maxBuffer).

## review-dispatch-20261104T150134-jay-flowers

Hardening Node file readers against path-swap TOCTOU (PR 949, RD-FR-057 readDispatchArtifact): an lstat(path) guard followed by readFile(path) is two path resolutions — a rename or symlink swap between them bypasses both the regular-non-symlink and the size guards, so the fail-closed contract is enforced against a possibly different inode. Fix pattern: open with O_NOFOLLOW (ELOOP rejects a symlinked final component at open time), fstat the returned FileHandle (isFile + size on the opened inode), and read from the handle (fh.readFile) so guards and read share one inode. Gotcha: fs.constants.O_NOFOLLOW is POSIX-only — undefined on Windows — and `flags | undefined` silently coerces to 0, dropping the guard with no error; branch on flag availability and keep the lstat path where the flag is absent. Preserve errno mappings (ENOENT -> not_found, others -> invalid_artifact): the plugin-suite tests assert error codes via toMatchObject, not messages, so an ELOOP surfacing through the existing catch keeps them green. Any fix to a scaffolded plugin asset must land in both the .opencode/ original and its byte-identical internal/scaffold/assets/ mirror or drift detection fails.

## untrusted-output-rendering-20261103T191451-jay-flowers

Fence-safe markdown rendering of untrusted tool output is only half structural. A fence of max(3, longestBacktickRun + 1) backticks with a `text` info string and a newline-terminated body provably keeps output inside its CommonMark block (a closing fence must be at least as long as the opening one, so no output line can end it), but the surrounding LABEL — e.g. `#### <name> — <status> (exit N)` — is injection-safe only because of non-local invariants. Verified in unbound-force `.opencode/lib/preflight-declared.ts` renderer: the label template interpolates only enumerated values (tool names, exit codes), never free text.

## untrusted-output-rendering-20261103T210012-jay-flowers

When rendering untrusted output into a CommonMark fenced block, sizing the fence past the content's longest backtick run is necessary but not sufficient: the closing fence must start on its own line, so the renderer must normalize a trailing newline onto the body (output.endsWith("\n") ? output : output + "\n") before emitting the closer. Without it, output lacking a trailing newline glues the closing fence onto the last content line ("abc```"), which is not a valid closing-fence line — the block never closes and every following line renders as code.

