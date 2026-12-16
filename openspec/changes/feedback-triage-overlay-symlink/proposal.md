<!-- `originating_issue: 1401` is set in .openspec.yaml so
     /uf.finale emits `Closes #1401` in the PR body. -->

## Why

In stealth-overlay checkouts `.uf` is a symlink by
design (for example
`fullsend-ai@poplar/fullsend/.uf -> ../.uf/fullsend/.uf`),
created alongside `.opencode` and `.specify` links.
`refuseSymlinkedArtifactParents` in
`.opencode/lib/feedback-replies.ts` (commit 923ef221)
lstats every path component between the repo root and
the artifact root and refuses any symlink, so
`write_feedback_triage_artifact` fails on every
overlay checkout with `artifact_error` carrying
"refusing to write through the symlinked parent". The
failure was observed on a dispatched feedback run against
fullsend-ai/fullsend#9420 on 2026-12-06: no artifact
was written and the command's progress state was left
uncleared (cleared only on success), with no recovery
path because every thread was already resolved.

The sibling path in the same file
(`.uf/feedback/pr-N/state.json`) only checks the leaf
component, so it writes through the same `.uf` link
without trouble. The two paths disagree on whether a
linked `.uf` is allowed, and the artifact path's
blanket refusal breaks the overlay layout while the
protection against attacker-controlled links must stay.

## What Changes

1. Relax `refuseSymlinkedArtifactParents` so an
   overlay-style `.uf` symlink is accepted when its
   realpath stays inside the repo root or the
   checkout's own overlay root
   (`<ghws root>/.uf/<repo>`), while links that
   escape both roots remain refused.
2. Add an overlay-style `.uf` symlink success test and
   keep the existing refusal tests for links that
   point outside both roots.
3. Sync the scaffold mirror
   `internal/scaffold/assets/opencode/lib/feedback-replies.ts`
   byte-identical with the fixed
   `.opencode/lib/feedback-replies.ts` (scaffold drift
   guard).

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `feedback-triage-artifact`: Symlink-aware artifact
  write that accepts the overlay layout while
  preserving the traversal protection.

### Removed Capabilities
- None.

## Impact

- **Code**: `.opencode/lib/feedback-replies.ts`
  (symlink acceptance rule) and its scaffold twin
  `internal/scaffold/assets/opencode/lib/feedback-replies.ts`
  (byte-identical sync).
- **Tests**: `.opencode/test/feedback-replies.test.ts`
  (overlay success case plus retained outside-roots
  refusal cases) via `make plugin-test`.
- **Consumers**: `/uf.address-feedback` via
  `write_feedback_triage_artifact` in overlay
  checkouts; no CLI or schema contract changes.
- **Behavior preserved**: attacker-controlled links
  that escape both allowed roots remain refused;
  existing feedback-cache behavior is unchanged; no
  quality or governance gate is weakened.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

The artifact write remains a self-describing,
file-based operation with provenance (hero, version,
timestamp, context). Overlay acceptance does not
introduce runtime coupling between heroes.

### II. Composability First

**Assessment**: PASS

The fix restores standalone artifact-write behavior
in overlay checkouts without adding a mandatory
dependency or requiring another hero.

### III. Observable Quality

**Assessment**: PASS

Machine-parseable artifact output and error codes
are unchanged. Tests add observable coverage for the
overlay and refusal paths.

### IV. Testability

**Assessment**: PASS

The symlink rule and its boundary cases are
exercised in isolation via the existing vitest suite
without external services.

### V. Security by Default

**Assessment**: PASS

Traversal protection is preserved: only links whose
realpath stays inside the repo root or the
checkout's overlay root are accepted. Links that
escape both roots remain refused. No new
dependencies or privilege changes.

### VI. Deterministic Execution

**Assessment**: PASS

The symlink acceptance check is a mechanical,
testable procedure in an executable tool. No new
procedural prose or output templates are added.

<!-- scaffolded by uf vdev -->
