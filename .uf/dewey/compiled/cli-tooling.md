---
topic: cli-tooling
tier: draft
compiled_at: 2026-12-21T09:15:19Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - cli-tooling-20261106T182507-jay-flowers
  - cli-tooling-20261106T211240-jay-flowers
  - cli-tooling-20261108T180808-jay-flowers
  - cli-tooling-20261108T191035-jay-flowers
  - cli-tooling-20261108T213304-jay-flowers
  - cli-tooling-20261108T213305-jay-flowers
  - test-architecture-20261108T224033-jay-flowers
  - seam-testing-20261107T160715-jay-flowers
---

# cli-tooling

## CLI entry points and runtime compatibility

Use a shared `isMainModule()` helper beside `runMain` in every runnable CLI module, comparing `realpath(process.argv[1])` with `fileURLToPath(import.meta.url)` to distinguish direct execution from an import [cli-tooling-20261108T180808-jay-flowers, cli-tooling-20261108T191035-jay-flowers]. Node did not support `import.meta.main` before 24.2, so on Node 22 an entry guard based on it can silently skip execution and exit 0 without output [cli-tooling-20261108T180808-jay-flowers, cli-tooling-20261108T191035-jay-flowers].

Keep a subprocess smoke test for each CLI that runs `node <cli> --help` on the CI Node version and checks for non-empty stdout and the expected exit code; Vitest tests that import and call `main()` directly do not exercise the entry guard [cli-tooling-20261108T180808-jay-flowers, cli-tooling-20261108T191035-jay-flowers]. Migrate source-text discovery in the same change as the guard: tool-inventory’s `collectClis` regex matched `import.meta.main` literals even inside comments [cli-tooling-20261108T191035-jay-flowers].

Before flagging a runtime compatibility issue based on version recall, look for a seam test that executes the real entry file as a subprocess on the minimum supported runtime and asserts a specific non-zero exit code from the guarded path [seam-testing-20261107T160715-jay-flowers]. In unbound-force PR #958, the “exits 2 when the linter crashes” test in `instruction-lint.test.ts` runs `node .opencode/lib/instruction-lint.ts` directly and expects exit 2 from the catch handler inside the `import.meta.main` block [seam-testing-20261107T160715-jay-flowers]. A passing CI run of that test on the minimum supported Node version proves the block executes on that runtime [seam-testing-20261107T160715-jay-flowers]. The same subprocess pattern can verify type stripping for directly executed `.ts` entry files [seam-testing-20261107T160715-jay-flowers].

## Exit-code contracts

Put the catch-all at the shared entry point rather than relying on every I/O call site to catch its own errors [cli-tooling-20261106T211240-jay-flowers]. An uncaught Node exception exits with code 1, so a failed Git spawn or directory walk can be misclassified as “findings found” by consumers of a lint-style CLI [cli-tooling-20261106T211240-jay-flowers]. In `cli-common.ts`, have `runMain` catch errors from `main()`, report them through the injected `err` writer, and set `process.exitCode` to the documented usage or I/O error code, 2 [cli-tooling-20261106T211240-jay-flowers]. Keep call-site catches for better diagnostics or local recovery, not for enforcing the process-wide exit-code contract [cli-tooling-20261106T211240-jay-flowers].

## Filesystem discovery and enumeration

Treat `.opencode` as a directory-only repository-root marker: `existsSync(join(dir, '.opencode'))` accepts a regular file and stops the walk early, whereas a `statSync().isDirectory()` check lets the walk continue to the actual root [cli-tooling-20261106T182507-jay-flowers]. A false root can make listing `.opencode/plugins` return `[]`, leaving the CLI to exit 0 with an empty inventory rather than reporting an error [cli-tooling-20261106T182507-jay-flowers]. Add a unit test asserting that a regular file named `.opencode` does not terminate the upward walk [cli-tooling-20261106T182507-jay-flowers].

When enumerating files to read, apply the same type check at the enumeration site as in the file reader: `readdirSync` returns directories as well as files, so filter with `statSync(abs).isFile()` before calling `readFileSync`, mirroring `fsReader` [cli-tooling-20261108T213304-jay-flowers]. Handle skippable failures per entry, such as an unreadable entry, rather than letting `EISDIR` or `EACCES` reach `runMain` and turn a single entry into a code 2 failure with no inventory [cli-tooling-20261108T213304-jay-flowers].

## Wrapper-enforced flags

Prepending a flag in a wrapper, as in `exec node script --root "$PWD" "$@"`, supplies a default rather than enforcing a value when the parser lets later occurrences win [cli-tooling-20261108T213305-jay-flowers]. A caller can still pass `--root /other/tree` to redirect the scan or `--config /arbitrary.json` to disable rules the evidence is meant to report [cli-tooling-20261108T213305-jay-flowers]. To enforce the value, reject caller-supplied occurrences of the pinned flag in `"$@"` before `exec`, or make the wrapped CLI reject duplicate flags [cli-tooling-20261108T213305-jay-flowers]. Do not describe an advisory prepend as an enforced invariant in persona frontmatter comments, where reviewers and guard tests may rely on the claim [cli-tooling-20261108T213305-jay-flowers].

## Hermetic merge-base testing

For CLI behavior that depends on Git merge-base state, such as deltas or seam reports, create scratch Git repositories with `mkdtemp` and inject Reader and Git seams, as in the tool-inventory and instruction-lint suites in PR #959 [test-architecture-20261108T224033-jay-flowers]. Commit fixtures at the base with explicit `-c user.email` and `-c user.name` settings so the tests do not depend on global Git configuration, then mutate the working tree for head-side scenarios [test-architecture-20261108T224033-jay-flowers]. Explicitly test untracked paths returned by `git ls-files --others`: local pre-flight runs routinely encounter both uncommitted changes and untracked files [test-architecture-20261108T224033-jay-flowers].
