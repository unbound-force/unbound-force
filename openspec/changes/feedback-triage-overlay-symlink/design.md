<!-- change: feedback-triage-overlay-symlink
     originating_issue: 1401 -->

## Context

`write_feedback_triage_artifact` gained traversal hardening
in commit 923ef221: `refuseSymlinkedArtifactParents` lstats
every path component between the repo root (`cwd`) and the
artifact root's parent (`.uf/artifacts/feedback-triage/..`)
and refuses any symlink, so an attacker-controlled link cannot
pull the artifact outside the repository. The feedback cache
(`.uf/feedback/pr-N/state.json`) in the same file only checks
the leaf, so it already writes through the same `.uf` link.

Stealth-overlay checkouts (agent dispatcher/ghws) create `.uf` as a
symlink by design
(`<checkout>/.uf -> ../.uf/<repo>`, e.g.
`fullsend-ai@poplar/fullsend/.uf -> ../.uf/fullsend/.uf`)
alongside `.opencode` and `.specify` links. The blanket
refusal breaks every artifact write in that layout. Observed
on 2026-12-06 on a dispatched feedback run against
fullsend-ai/fullsend#9420: `artifact_error` with "refusing
to write through the symlinked parent", no artifact, and
uncleared progress state (cleared only on success) with no
recovery once threads are resolved. The source file is also
a scaffold asset
(`internal/scaffold/assets/opencode/lib/feedback-replies.ts`),
so the fix must land byte-identical in both copies.

## Goals / Non-Goals

### Goals

- Accept an overlay-style `.uf` symlink when its realpath
  stays inside the repo root or the checkout's own overlay
  root (`<ghws root>/.uf/<repo>`).
- Keep refusing links that escape both roots (attacker
  protection preserved).
- Add an overlay-style success test and retain the
  outside-roots refusal tests.
- Sync the scaffold mirror byte-identical (drift guard).

### Non-Goals

- Changing the feedback-cache leaf check, the artifact
  envelope, the round scan, or the progress-clear
  behavior.
- Reworking overlay layout detection beyond the two
  allowed roots (repo root and the checkout's overlay
  root).
- Any Go code change (TypeScript plugin only;
  `make plugin-test` / `make check`).

Operator recovery note (out of code scope): a checkout
already stranded by the old refusal — replies posted,
threads resolved, progress state uncleared — recovers
by deleting the stale `.uf/feedback/pr-N/state.json`
so a re-run starts a fresh round.

## Decisions

### D1: Allowlist by realpath containment

A symlinked component is accepted only when its realpath
is contained by the repo root or by the checkout's
overlay root; otherwise it is refused. The overlay root
is derived from the checkout layout — the checkout's
parent directory joined with the checkout's own name
under that parent's `.uf` directory
(`<parent-of-checkout>/.uf/<checkout-name>`) — never
from the symlink's own target (deriving it from the
link's realpath would make the check self-referential
and let any attacker-chosen target pass) and never from
caller input. Containment is boundary-aware: both paths
canonicalized (absolute, realpath-resolved), and a path
is contained only when it equals the allowed root or
begins with the allowed root followed by a path
separator (a plain prefix match would treat `/repo-evil`
as contained by `/repo`). This matches
option (a) from the issue and is the narrowest fix that
keeps the protection: a link that points inside the repo
or inside the checkout's own overlay allocation cannot
escape to an attacker-chosen location, while a link that
escapes both roots remains blocked. Options (b) (resolve
`.uf` once then walk below) and (c) (start the walk below
`.uf`) are equivalent special cases of (a) when the
overlay root is the repo-adjacent `.uf` directory; (a)
is preferred because it names the two allowed roots
explicitly and leaves no implicit "skip the first
component" rule.

### D2: Keep the per-component walk, narrow the refusal

The existing `relative(cwd, root)` + lstat-per-segment
walk stays; only the refusal condition changes from
"any symlink" to "symlink whose realpath is outside both
allowed roots". The walk boundary extends through the
artifact root directory
(`.uf/artifacts/feedback-triage`, inclusive): the leaf
check covers only the artifact file, so a directory
symlink at the artifact root would otherwise bypass the
guard. This preserves the audit trail and the
ENOENT handling (missing components end the walk) and
avoids introducing a separate `.uf`-special path that
could diverge from the general traversal check.

### D3: Mirror sync is byte-identical

`.opencode/lib/feedback-replies.ts` is the source of
truth; `internal/scaffold/assets/opencode/lib/feedback-replies.ts`
is overwritten byte-identical after the fix. The scaffold
drift guard test enforces this; a separate commit or
manual copy would be caught in CI.

### Constitution alignment (from proposal)

- **I. Autonomous Collaboration**: PASS — artifact
  remains a self-describing file with provenance; no
  runtime coupling added.
- **II. Composability First**: PASS — artifact write
  works standalone in overlay and non-overlay layouts.
- **III. Observable Quality**: PASS — machine-parseable
  outputs and error codes unchanged; new tests cover
  the overlay and refusal boundaries.
- **IV. Testability**: PASS — all logic exercised via
  vitest in isolation.
- **V. Security by Default**: PASS — traversal
  protection preserved; only the two allowed roots are
  whitelisted.
- **VI. Deterministic Execution**: PASS — symlink
  check is mechanical, tool-owned, and tested.

## Risks / Trade-offs

- **R1: Overlay root derivation.** The checkout's overlay
  root (`<ghws root>/.uf/<repo>`) must be derived from
  the checkout layout (checkout parent directory plus
  checkout name), never from the symlink's own target
  or user input — deriving it from the link's realpath
  would make the containment check self-referential. If
  derivation is wrong the fix either over-allows or
  still refuses overlays. Mitigated by deriving from
  the filesystem layout and by the paired tests (overlay
  success + outside-roots refusal).
- **R2: Over-broad allowlist.** Accepting any in-repo
  realpath could hide a malicious in-repo link. Accepted:
  an in-repo realpath cannot escape the repo, and the
  artifact path is still validated to stay under the
  artifact root; the outside-roots refusal remains the
  security boundary.
- **R3: Scaffold drift.** Forgetting the mirror sync
  breaks the drift guard. Mitigated by a dedicated task
  and by running `make check` before marking complete.
- **R4: Symlink vs. missing component.** Missing path
  components still end the walk (nothing can exist below
  them), matching today's ENOENT handling. No change in
  semantics for non-existent subtrees.
- **R5: Residual TOCTOU window.** The lstat/realpath
  walk and the atomic temp-file+rename are sequential
  steps, so a local attacker racing the write could swap
  a directory symlink between the walk and the write.
  This window is inherited from the original hardening
  (commit 923ef221) and is accepted as a limitation:
  Node's `fs` exposes no dirfd-based (`openat`-style)
  writes, so eliminating the race would require native
  code outside this change's scope. The atomic rename
  already prevents partial writes, and the realpath
  containment run immediately before the write keeps
  the window to a single filesystem round-trip.
