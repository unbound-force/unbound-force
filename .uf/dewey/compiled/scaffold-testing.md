---
topic: scaffold-testing
tier: draft
compiled_at: 2026-12-14T09:58:39Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-testing-20261101T220853-jay-flowers
  - scaffold-testing-20261101T220859-jay-flowers
  - scaffold-testing-20261105T191455-jay-flowers
  - scaffold-testing-20261107T161032-jay-flowers
---

# scaffold-testing

## Embedded asset paths

In `internal/scaffold` tests, paths passed to `embed.FS` are unrooted, forward-slash `io/fs` keys, not OS filesystem paths [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].
The `filepath.Join` rule in `go.md` (SC-003) applies to OS filesystem paths; using it for embedded asset keys produces backslashes on Windows and breaks lookups [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].
The expression `"opencode/uf/packs/" + key + ".md"` in `TestSCFR009_DeploymentCompletenessGuard` is Windows-safe and follows the same slash-separated convention as `expectedAssetPaths`, the embed directives, and the production `assetContent` seam’s `"assets/" + relPath` [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].
Before flagging path concatenation, verify which filesystem receives the path, and independently recheck prior review advisories rather than carrying them forward from a PR body [scaffold-testing-20261101T220853-jay-flowers, scaffold-testing-20261101T220859-jay-flowers].

## Regression tests for files the scaffold no longer touches

To guard a file the tool should neither read nor overwrite, prewrite realistic foreign content at the target path, run the real entry point through the command-fake seam, and use `bytes.Equal` to assert that the file survives byte for byte [scaffold-testing-20261105T191455-jay-flowers].
This checks preservation rather than merely checking that the command does not crash [scaffold-testing-20261105T191455-jay-flowers].

## Drift tests for intentional asset differences

When an embedded mirror intentionally omits a block from its canonical source, such as `devDependencies`, a generic copy command in the drift-test failure message would restore the omitted block and break the invariant [scaffold-testing-20261107T161032-jay-flowers].
Derive the remediation text for each asset alongside its `expectedEmbedded` transformation so the failure message tells maintainers how to update the mirror without undoing the intended difference [scaffold-testing-20261107T161032-jay-flowers].
