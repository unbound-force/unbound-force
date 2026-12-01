---
tier: draft
compiled_at: 2026-12-01T21:40:16Z
compiled_by: dewey-distill-auto
sources:
  - openspec-workflow-20260623T195615-jay-flowers
  - specify-cli-20260811T174019-jay-flowers
  - openspec-conventions-20261010T140556-jay-flowers
  - openspec-parallel-markers-20261012T000228-jay-flowers
  - spec-workflow-20261015T182731-jay-flowers
  - spec-workflow-20261022T192854-jay-flowers
  - spec-workflow-20261031T133102-jay-flowers
topic: spec-workflow
synthesis_model: gpt-6.2-sol
---

# Spec Workflow

## Current State (October 2026)

### Three Tiers

All non-trivial changes route into one of three spec tiers:

| Tier | Tool | Scope | Artifacts | Branch |
|------|------|-------|-----------|--------|
| Strategic | Speckit | >= 3 stories or cross-repo | `specs/NNN-*/` | `NNN-<name>` |
| Tactical | OpenSpec | < 3 stories, single-repo | `openspec/changes/*` | `opsx/<name>` |
| Quick | `/uf.unleash` routing | trivial fixes, chores, docs | none | `quick/<name>` |

Quick-tier changes carry no spec artifacts but run full quality gates.  
Speckit pipeline: constitution → specify → clarify → plan → tasks → analyze → checklist → implement.

### Ordering and Phase Boundaries

- Constitution before specs; spec before plan; plan before tasks; tasks before implementation.
- Spec artifacts MUST be committed and pushed before implementation begins. `opsx-propose` never commits artifacts by design, so the `/uf.unleash` implement phase can land commits on `opsx/<name>` while `openspec/changes/<name>/` stays untracked. Guard reviewers flag this mixed state (the review context's working-tree note shows the committed/uncommitted/untracked split). To remediate, commit and push the spec artifacts together with the implementation edit before `/uf.finale` creates the PR.
- Before closing a mid-workflow amendment task, grep the entire change directory for restatements of the amended fact and update every affected occurrence, not just the artifact being amended. In unbound-force's `forward-aggregate-correlation-id` change, `tasks.md` task 5.4 added constitution principles V and VI after council review and updated `proposal.md`'s assessment to six principles, but `design.md`'s Context still said “all four principles PASS.” Searches such as `principles PASS` and `four principles` would surface the stale wording. [spec-workflow-20261031T133102-jay-flowers]
- Before merge, reconcile review-phase learnings that contradict `design.md` decisions or proposal claims. On PR #733, the design rationale claimed enforcement that a same-PR learning disproved. Either act on the learning or amend the rationale to cite it as a tracked follow-up. Shipping both leaves an inconsistent change record; future contributors trust the design doc over the learning.

### Tier Routing and Risk Floors

`/uf.unleash` routes changes via the tier-routing skill (Oct 19–20, 2026):

- Scope signals select quick vs. spec tier.
- Escalate-only risk floors forbid quick for security-sensitive, auth, data-loss, and public-API-breaking changes.
- Issue references (`#NNN` or URL) resolve via `gh`.
- `ON_MAIN` and `UNRECOGNIZED_BRANCH` states trigger routing.

### Task Bookkeeping

- Mark checkboxes `[x]` immediately on completion.
- `[P]` marks parallel-eligible tasks; verify independence first. `[P]` is validated at the file level, not by logical task independence: two logically independent tasks editing the same file still violate the contract because parallel workers conflict on that file. This is documented in the `tasks.md` template header and is easy to overlook.
- When new tasks supersede completed ones, annotate the completed task with a supersession note (“superseded by tasks X.Y”) instead of unchecking it, preserving the audit trail. Conversely, uncheck a completed scaffold-sync task when later tasks modify the same file, preventing stale scaffold copies.
- Review-dispatch plugin tool specs follow a standing four-phase task structure: (1) Tool Implementation, (2) Dual-Copy Sync, (3) Tests, and (4) Verification. The FR-009 dual-copy sync requirement is repeated verbatim across `build-review-prompts`, `dispatch-review-runs`, and `fetch-pr-review-context`, making these specs a template for future tool additions.

### What Requires a Spec

Requires a spec: new features, signature-changing refactors, multi-function test additions, agent changes, CI changes, and data-model changes. Exempt: constitution amendments, typo fixes, and emergency hotfixes (retroactively documented). When in doubt, start with OpenSpec; escalate to Speckit if scope grows past 3 stories or crosses repos.

## History

- The two-tier model (Speckit strategic / OpenSpec tactical) became three-tier when quick routing was added Oct 19–20, 2026: `/uf.unleash` gained the tier-routing skill with scope signals, escalate-only risk floors, `gh`-based issue-reference resolution, and `ON_MAIN` / `UNRECOGNIZED_BRANCH` triggers.
- `specify-cli` (Speckit) changed its CLI contract around v0.9.4+: bare `specify init` requires `--here` or a project name; `--ai` was replaced by `--integration`; non-interactive sessions default to `copilot`, not `opencode`; `--offline` uses bundled wheel assets instead of GitHub Releases downloads. The pinned `uf init` invocation is `specify init --here --integration opencode --offline`, passed via `simpleTools` `extraArgs` (`scaffold.go:1854`) and asserted in tests.
