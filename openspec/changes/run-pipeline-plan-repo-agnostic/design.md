## Context

`uf.run-pipeline-plan.md` ships through `uf init`. The canonical
copy in `.opencode/commands/` and the embedded copy in
`internal/scaffold/assets/opencode/commands/` must match byte for
byte (`TestEmbeddedAssets_MatchSource`). Three guardrails only
make sense inside the uf repository.

## Goals / Non-Goals

### Goals
- No hardcoded repository or owner in the scaffolded command
- Keep the uf-only rules in force when working in uf itself
- Keep the two copies byte-identical

### Non-Goals
- Changing `/uf.finale`'s fork detection or target question
- Rewording any pinned or contract-tested prose

## Decisions

### D1: Condition, not divergent copies

Keep one shared text and put the uf-only rules behind a
condition, rather than letting uf's copy diverge from the
embedded one. A divergent copy would need a new drift-test
exception and two texts to maintain; the existing exceptions are
for files that are templates by nature (starter constitution,
sibling-repo list, custom packs), which this command is not.

### D2: Detect the uf repository by `internal/scaffold/assets/`

The condition is "the project root contains
`internal/scaffold/assets/`". That directory is what both rules
are about, it exists in uf and its forks, and checking it needs
no remote or network call.

### D3: Reuse `/uf.finale`'s fork detection for PR targeting

`/uf.finale` already computes `isFork` and `forkParent` through
`uf_finale_pr_context` and asks the human to confirm the target
on a fork. The guardrail defers to that, so the orchestrator and
the delegated command agree. For uf (origin = `jflowers` fork,
parent = `unbound-force/unbound-force`) the outcome is unchanged.

## Risks / Trade-offs

- A non-uf project that happens to have `internal/scaffold/assets/`
  would get the uf-only rules. The rules are harmless there
  (sync embedded copies, drop a stray untracked file).
