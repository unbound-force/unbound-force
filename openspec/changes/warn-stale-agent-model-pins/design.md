## Context

Agent files (`.opencode/agents/*.md`) are user-owned by design:
`isToolOwned` in `internal/scaffold/scaffold.go` returns `false`
for them so a repo's persona edits survive every `uf init`. A
consequence is that a fix to an agent template's frontmatter —
in this case dropping `model:` in `ba55b8eb` (2026-04-24) — never
reaches repos scaffolded before the fix. Those repos keep
`model: google-vertex-anthropic/claude-opus-4-6@default` in a
deployed file whose template no longer sets one, and on a machine
without that provider the pinned agent fails with
`Model not found`. No output tells the owner the pin exists or
that it is stale (issue #1286).

Constitution alignment: PASS across all six principles (see
proposal.md). This change adds an observation only; it does not
alter ownership, file writes, or inter-hero contracts.

## Goals / Non-Goals

### Goals

- `uf init` warns when a deployed agent file pins `model:` in
  its frontmatter while the corresponding embedded template does
  not, naming the file and the pinned model.
- The warning prints nothing when there are no pins, or when the
  template for that agent still sets `model:` (intentional pin
  is not flagged).
- The check is read-only: it never modifies agent files, matching
  the existing `warnStaleCommandRefs` warning path.
- `uf doctor` surfaces the same drift as a Warn-severity
  advisory check in its existing "Scaffolded Files" check
  group (never Fail).

### Non-Goals

- Changing `isToolOwned` or making agent files tool-owned.
- Auto-removing or rewriting `model:` in deployed agent files.
- Flagging `model:` in non-agent files or outside frontmatter.
- Changing agent run-time model resolution or model-matrix
  behavior.
- Re-scaffolding agent files on `uf init` or adding a new flag.

## Decisions

1. **Read-only warning path in `internal/scaffold`** — A new
   function alongside `warnStaleCommandRefs` (called near it at
   end of `Run()`). It globs `.opencode/agents/*.md` in the
   target dir, parses each file's YAML frontmatter, and compares
   the presence of `model:` against the embedded template for the
   same basename. Only the deployed-vs-template mismatch is
   warned. The detection core is exported as a single helper
   (e.g. `FindStaleAgentModelPins`) reused by both `uf init`
   and `uf doctor`, so the two surfaces cannot drift. The glob
   is built with `filepath.Join` (direct children only); the
   template lookup key is the `filepath.Base` of a glob match
   resolved against the embedded asset set, never
   raw-concatenated into a filesystem path. Rationale: reuse
   of a proven pattern, minimal blast radius, no ownership
   change.

2. **Template as the source of truth** — Whether a `model:` is
   stale is determined by whether the embedded template asset for
   that agent filename contains `model:` in its frontmatter, not
   by a hard-coded allowlist. A deployed file whose basename has
   no matching template asset is skipped: staleness is undefined
   for user-created custom agents, and skipping avoids false
   positives. Rationale: the warning stays
   correct as templates evolve — if a future template
   intentionally restores `model:`, the warning for that agent
   disappears automatically.

3. **Frontmatter-only detection** — The scan parses the YAML
   frontmatter delimited by `---` fences. The spec defines
   fence matching normatively: the first line must be exactly
   `---`, the frontmatter ends at the next line that is exactly
   `---`, CRLF is normalized before matching, and a file with
   no closing fence has no frontmatter. A `model:` string in
   body prose is not flagged. Rationale: the failure mode is a
   frontmatter pin; body mentions are not model pins.

4. **Doctor as advisory, not gate** — The doctor check uses
   Warn severity in the existing "Scaffolded Files" check
   group, reports Pass when clean, and reuses the shared
   detection helper. Stale pins do not fail `uf doctor`.
   Rationale: the pin may be intentional for a provider-specific
   deployment; the doctor should surface drift, not block.

5. **No new flags or config** — The warning is unconditional
   when stale pins exist, exactly as `warnStaleCommandRefs` is.
   Rationale: discoverability; opt-in warnings for stale state
   are missed.

## Risks / Trade-offs

- **False positives if detection is substring-based** — Mitigated
  by frontmatter parsing rather than substring search.
- **Noise for intentionally pinned repos** — Accepted; the
  warning states the file is user-owned and the pin may be
  kept on purpose, and does not repeat on every sub-tool call.
  A future per-repo suppression is out of scope for this change.
- **Template lookup cost** — One embedded asset read per
  deployed agent file (small fixed set). Negligible.
- **Doctor file I/O** — Same glob as scaffold; no network.
<!-- scaffolded by uf vdev -->
