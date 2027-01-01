## Context

Agent files under `.opencode/agents/` are today all
user-owned: `isToolOwned` in
`internal/scaffold/scaffold.go` returns `false` for
them, so `uf init` creates each agent file once and
never overwrites it. That ownership rule is correct
for repo-owned personas, but it also covers the nine
shipped Divisor personas
(`internal/scaffold/assets/opencode/agents/divisor-*.md`)
which are `uf`'s, not the repo's. A fix to a shipped
persona therefore never reaches repos scaffolded
before it.

The current `isToolOwned` comment even declares this
intent ("Agent files (including Divisor personas) are
user-owned and fall through to the default return
false"), so the stale-asset behavior looks intentional
to a reader. The concrete instance is `cfd5b68c`
(2026-06-05): it stopped `divisor-curator`
hard-coding `unbound-force/website` as the `gh issue
create` target, but repos scaffolded earlier kept the
old file through every later `uf init` and, in one
case, filed 26 issues on the wrong repository.

Issue #1286 patched the same root cause for a
single frontmatter key (`model:`) by adding a
read-only stale-model-pin advisory. The whole file
has the same problem and wants the same file-ownership
remedy: make the shipped personas tool-owned so their
content is refreshed whenever it differs.

Constitution alignment: PASS across all six principles
(see proposal.md). The change is a narrow ownership
reclassification executed in an existing tool, not a
new cross-hero contract or prose-based procedure.

## Goals / Non-Goals

### Goals

- `uf init` in a repo with an outdated shipped
  `divisor-*.md` rewrites it and lists it under
  "updated".
- A current shipped persona (already byte-identical
  to the embedded asset after marker insertion) stays
  "skipped".
- A non-shipped agent file in `.opencode/agents/` is
  never touched by the ownership change.
- The `isToolOwned` comment is corrected to match the
  new rule.
- The stale-model-pin advisory from #1286 is kept or
  narrowed for the agents that remain user-owned;
  once shipped personas are refreshed, it no longer
  needs to cover them.
- Tests cover all three done-when cases.

### Non-Goals

- Turning a persona off. That is review-matrix
  configuration (see #1616), not editing or deleting
  the agent file.
- Changing ownership for non-Divisor shipped agents
  (e.g. `cobalt-crush-dev.md`,
  `model-matrix-classifier.md`, `constitution-check.md`);
  they remain user-owned.
- Auto-deleting or renaming any existing file.
- Adding a new flag or deprecation path: the current
  `skipped` / `updated` contract already distinguishes
  the two outcomes.
- Adding drift enforcement of template-vs-canonical
  beyond the existing scaffold walk (out of scope).

## Decisions

1. **Shipped Divisor personas become tool-owned in
   `isToolOwned`** -- Add an explicit branch that
   returns `true` for the embedded asset prefix
   `opencode/agents/divisor-` (the nine shipped
   persona names). The natural placement is alongside
   the existing `isConventionPack` and `isDivisorAsset`
   branching, but the logic belongs in `isToolOwned`
   itself: the scaffold walk already calls that
   predicate to decide between the overwrite-on-diff
   and skip paths, and no new call site is needed.
   Rationale: one predicate, one file, one test seam;
   the fix is a reclassification, not a new subsystem.

   Alternative considered: embedding a separate
   "persona is tool-owned" list in a different package.
   Rejected -- the ownership predicate is the single
   source of truth for the walk, and duplicating it
   elsewhere would drift.

2. **Prefix match, not enumerated list** -- Match
   `opencode/agents/divisor-` as a prefix rather than
   hard-coding nine filenames. The set is today nine
   files and may grow; a rename or new shipped persona
   under the same prefix should be tool-owned without
   a second ownership patch. Non-Divisor agents
   (`cobalt-crush-dev.md`, etc.) are outside the
   prefix and stay user-owned. Rationale: forward-proof
   without broadening the rule to all of
   `opencode/agents/`.

   Edge: a repo that created its own
   `divisor-my-custom.md` with no matching embedded
   asset is unaffected -- `isToolOwned` is only called
   with embedded asset paths during the walk, so that
   file is never evaluated.

3. **Fix the `isToolOwned` comment in the same change**
   -- The comment currently says agent files including
   Divisor personas are user-owned. Update it to name
   the two ownership classes: shipped Divisor personas
   are tool-owned, all other agent files are
   user-owned. Rationale: the comment is the in-code
   contract; leaving it stale would be a defect.

4. **Narrow the stale-model-pin advisory for the
   personas that stay user-owned** -- Once shipped
   personas are refreshed on every `uf init`, warning
   about a stale `model:` in them is redundant. The
   scan (`FindStaleAgentModelPins` and
   `warnStaleAgentModelPins`) should exclude the
   `divisor-*` set so its output is not noise, while
   keeping coverage for `cobalt-crush-dev.md`,
   `constitution-check.md`, `model-matrix-classifier.md`,
   and any custom agent whose template still exists.
   Rationale: the advisory was a compensating control
   for user-owned ownership; when the compensating
   control is no longer needed for a subset, narrow
   rather than widen it.

   Alternative considered: keeping the advisory
   unchanged. Valid but noisy -- a file just refreshed
   as tool-owned would still be warned about a
   just-fixed pin. Narrowing is cleaner.

5. **Re-use the existing overwrite-on-diff path** --
   No new disposition, no new flag, no new summary
   line. A tool-owned persona whose on-disk content
   differs from the embedded asset (after marker
   insertion) is written and reported as "updated";
   byte-identical stays "skipped". Rationale: the
   existing contract already distinguishes the two
   outcomes and is what users see for commands, packs,
   and skills.

6. **Out of scope: deactivation** -- Disabling a
   persona is review-matrix configuration per #1616
   (e.g. review profile membership, reviewer roster),
   not file deletion or ownership. This change does not
   add a file-level off switch.

## Risks / Trade-offs

- **Custom edits to a shipped persona are overwritten**
  -- Accepted and intentional. The shipped personas
  are `uf`'s: repos are not meant to customize them,
  and the deactivation mechanism, when needed, is the
  review matrix (see #1616). A repo that did customize
  one will see its edits overwritten on the next
  `uf init`; the trade-off is made explicit in the
  proposal impact and will be documented via the
  required documentation issue.

- **Noise in release notes** -- Repos that kept a
  stale persona will see one extra "updated" line on
  their next init. One-time; the next init will show
  the file as current.

- **Future shipped personas** -- The prefix rule
  covers future Divisor personas automatically. If a
  shipped non-Divisor agent ever wants tool-owned
  status, the predicate will need a separate decision;
  this change does not pre-decide it.

- **No behavior change for `isDivisorAsset`** --
  `isDivisorAsset` governs `--divisor` filtering, not
  ownership. It already returns `true` for
  `opencode/agents/divisor-*`. Do not conflate the
  two; ownership lives in `isToolOwned`.

- **Implementation scope fits one change** -- The
  ownership predicate fix and the advisory narrowing
  are tightly coupled (one enables the other). Splitting
  them across two changes would leave an interval
  where refreshed personas are still warned as stale.
<!-- scaffolded by uf vdev -->
