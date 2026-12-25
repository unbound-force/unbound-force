# Feature Specification: OpenCode v2 coexistence check (spike)

**Feature Branch**: `speckit/038-opencode-v2-coexistence-check`
**Created**: 2026-12-20
**Status**: Draft
**Input**: Phase 0 spike issue
[unbound-force/unbound-force#798](https://github.com/unbound-force/unbound-force/issues/798)
("Coexistence check" box, amended 2026-12-19 by jflowers) plus the
wrapper proposal in [#797](https://github.com/unbound-force/unbound-force/issues/797).
**Repositories**: unbound-force/unbound-force (this change); the
v2 `opencode-dev` container from unbound-force/containerfile#14
(run-time only, not modified)

## Background

v1 and v2 share the `opencode` binary name on PATH and the default
XDG config/data/cache/state directories. The umbrella plan (#797)
therefore proposes a pinned `opencode-v2` wrapper (`mise exec` with
its own `XDG_*` dirs) for local A/B runs against v1 — **gated on this
check passing**. jflowers' 2026-12-19 comment on #798 adds the missing
half of the gate: XDG overrides only isolate `$HOME`; both majors
read the repo's `opencode.json` and `.opencode/`, and v2 may write
there (plugin dependencies, lockfiles). If v2 writes anything a v1
run reads, v2 A/B runs need their own worktree (or a mount-namespace
overlay on Linux). Even on a write-free pass, the wrapper should
default to a separate worktree.

## Scope

### In scope

- **FR-1 (XDG path audit)**: run `opencode debug paths` under v2 with
  `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_CACHE_HOME`, and
  `XDG_STATE_HOME` overridden to scratch directories; record every
  path v2 resolves and confirm each follows its override.
- **FR-2 (repo-write audit)**: against a throwaway worktree of this
  repo (never the main checkout), snapshot `.opencode/`, `opencode.json`,
  lockfiles, and plugin-adjacent files, run v2, and enumerate every
  created, modified, or deleted file. Classify each as **v1-relevant**
  (v1 would read or write the same path) or **v2-only**.
- **FR-3 (fixed paths and ports)**: enumerate fixed ports and fixed
  shared paths (especially under `/tmp`) that v2 uses; confirm no
  collision with a concurrent v1 run.
- **FR-4 (isolation decision)**: if FR-2 finds any v1-relevant write,
  A/B runs MUST use a dedicated worktree (or an overlay on Linux).
  Otherwise, the wrapper still defaults to a separate worktree.
- **FR-5 (hub confirmation)**: after the container check passes, run
  the wrapper once on the macOS hub and confirm the same XDG path
  behavior there (macOS default paths are not XDG-shaped).
- **FR-6 (record and gate)**: post findings on #798 (closing the
  "Coexistence check" box) and adjust the wrapper option 4 in #797
  to name the worktree requirement and the 714/1177 dependency.

### Out of scope

- Installing v2 into any v1 user environment (explicitly forbidden by
  #797/#798; v2 runs only inside the container, then inside the
  wrapper sandbox).
- The full plugin port (#714/#1177) — findings feed it; this change
  does not implement it.
- The container image itself (containerfile repo is read-only here).
- Merging or tagging anything; spike outputs feed the #799 strategic
  spec.

## User stories

### As a maintainer triaging v2 coexistence risk
I need an evidence table of every path v2 resolves and every byte it
touches in a repo, so the wrapper decision rests on observation, not
vibes.

### As a dual-port plugin author (#714/#1177)
I need to know whether my A/B loop (v1 binary vs v2 binary against
the same checkout) is safe as-is, or whether each side needs its own
worktree.

## Acceptance criteria

- **SC-001** The audit produces a path table: every `opencode debug
  paths` entry, marked XDG-followed or not-followed, for the
  container run and the hub run.
- **SC-002** The audit produces a write manifest: complete
  create/modify/delete list for `.opencode/` and the repo root,
  classified v1-relevant / v2-only, reproducible from the committed
  harness script.
- **SC-003** A documented isolation decision (shared checkout unsafe
  for A/B, or worktree-mandatory-by-default) with the evidence
  inline.
- **SC-004** Findings posted to #798; #797 option 4 updated to name
  the worktree requirement, the hub-confirmation gate, and the
  714/1177 dependency.
- **SC-005** No mutation of any v1 environment, no install of v2 on
  the host until the container passes and the hub run is approved.
