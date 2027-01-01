---
tier: draft
compiled_at: 2026-12-20T20:20:06Z
compiled_by: dewey-distill-auto
sources:
  - dewey-20260623T123108-yvonne-devlin
  - dewey-learning-pr-policy-20260930T021034-jay-flowers
  - dewey-learning-pr-policy-20260930T021037-jay-flowers
  - dewey-20261014T120910-jay-flowers
  - dewey-20261014T120914-jay-flowers
  - dewey-20261014T120918-jay-flowers
  - dewey-learnings-20261016T161248-jay-flowers
  - dewey-20261017T142212-jay-flowers
  - learning-systems-20261019T214834-jay-flowers
  - dewey-20261104T225833-jay-flowers
  - dewey-20261107T155016-jay-flowers
  - dewey-20261107T155018-jay-flowers
  - dewey-20261107T155021-jay-flowers
  - dewey-20261107T162454-jay-flowers
  - dewey-20261107T162501-jay-flowers
  - dewey-20261107T162516-jay-flowers
  - dewey-20261107T163526-jay-flowers
  - dewey-20261107T163532-jay-flowers
  - dewey-20261107T163535-jay-flowers
  - dewey-learnings-20261106T200258-jay-flowers
  - dewey-learnings-20261106T221458-jay-flowers
  - dewey-learnings-20261107T161044-jay-flowers
  - dewey-learnings-20261107T163529-jay-flowers
  - dewey-learnings-20261107T165622-jay-flowers
  - dewey-learnings-20261107T180023-jay-flowers
  - dewey-learnings-20261107T190515-jay-flowers
  - learning-capture-20261107T160208-jay-flowers
  - learning-capture-20261107T170957-jay-flowers
  - learning-capture-20261107T170959-jay-flowers
  - learning-capture-20261107T171002-jay-flowers
  - learning-harvest-20261105T222252-jay-flowers
  - learning-systems-20261105T222248-jay-flowers
  - uf-unleash-20261025T185032-jay-flowers
  - uf-unleash-20261028T214430-jay-flowers
  - issue-triage-20261102T013543-jay-flowers
  - learning-capture-20261106T184054-jay-flowers
  - learning-systems-20261105T222250-jay-flowers
  - opsxspawn-subtask-classification-params-20261026T023825-jay-flowers
topic: dewey
synthesis_model: gpt-6.2-sol
---

# Dewey

## Current State (October 2026)

Dewey is the knowledge-graph MCP server (sibling repo
`unbound-force/dewey`) backing the `.uf/dewey/` workspace in each
hero repo. Architecture: an obsidian-style vault of markdown files
plus a persistent SQLite store (`graph.db`) that carries pages,
blocks, links, and embeddings. Learnings are stored twice — as
durable markdown under `.uf/dewey/learnings/` and as store rows
with `source_id: "learning"` — which protects them from source
reindex purges and makes the files a recoverable backup.

### Server topology

In devcontainer environments, `startup.sh` runs
`dewey serve --http :3333`, which acquires the exclusive SQLite
lock on `graph.db`. OpenCode's MCP config must therefore use
`"type": "remote"` (`http://localhost:3333/mcp/`); a `"local"`
spawn creates a second server that cannot open the persistent
store and silently falls back to in-memory mode (0 pages).
Since `opencode.json` is committed, apply this fix locally with
`git update-index --assume-unchanged`.

### Learning lifecycle

- **Storage**: `dewey_store_learning` writes the markdown file
  and the store row. Identity is `{tag}-{YYYYMMDDTHHMMSS}-{author}`.
- **Deduplication is identity-scoped**: two learnings with
  near-identical content but different topic tags both persist
  and fragment semantic search — neither supersedes the other.
  Before committing a same-session batch, scan for overlapping
  content regardless of tag; consolidate or explicitly
  differentiate scopes so a later compile can merge cleanly.
- **Filing path discipline**: every learning file must land under
  the canonical `.uf/dewey/learnings/` directory. A misspelled
  directory (`.uf/dewley/`) silently defeats the learning —
  orphan re-ingestion only scans the correct path, and learnings
  are exempt from the drift tests that guard other tool-owned
  assets. Mechanical check after staging:
  `git diff --name-only --diff-filter=A | grep '^\.uf/dew'`.
- **Deletion**: learning pages are read-only to
  `dewey_delete_page` (they are store-backed, not vault-backed).
  The correct path is to remove the markdown file and delete the
  store rows (`pages` cascades `blocks`, `links`, `embeddings`);
  a vault reload reconciles in-memory state, and learnings
  re-load from `graph.db` at server startup via
  `reIngestLearnings`, which also recovers learnings whose store
  rows are missing.

### Batch capture: body integrity and recovery

A learning can have valid frontmatter and the same `+10/-0` diffstat as every other file in the batch while its single body line ends mid-word with no truncation marker. [dewey-20261104T225833-jay-flowers, dewey-20261107T155016-jay-flowers, dewey-20261107T162454-jay-flowers, learning-systems-20261105T222248-jay-flowers]
One cause was persisting the `consolidate_dispatch` tool-result preview, which capped each proposal at 512 characters, instead of reading the full artifact's `payload.proposals` via `read_dispatch_artifact`. [dewey-20261107T155018-jay-flowers, dewey-20261107T162454-jay-flowers, dewey-20261107T162501-jay-flowers]
Harvesting can also preserve child proposals that were already clipped upstream; longer, complete bodies in the same batch rule out a uniform file or display limit. [learning-harvest-20261105T222252-jay-flowers]

The defect clusters by capture session: in unbound-force PR #968, all seven files from the 2026-11-03 21:18 session and all eight from the 2026-11-04 22:58 session were clipped, while the other sessions' files were complete. [dewey-20261107T155018-jay-flowers]
Of that PR's 50 bodies, 14 were exactly 512 content characters and one was 511; one of the clipped bodies was itself the warning about PR #949, where three of seven sampled files from a 55-learning batch were cut. [dewey-20261107T155016-jay-flowers, dewey-20261107T155021-jay-flowers, dewey-20261107T162501-jay-flowers]
The same review signature caught 20 of 44 artifacts in PR #948 across three capture windows through 2026-11-05T14:45, all nine files from PR #957's 2026-11-04T22:49 batch, and five of 36 files in PR #955. [learning-capture-20261107T171002-jay-flowers, dewey-learnings-20261106T200258-jay-flowers, learning-systems-20261105T222248-jay-flowers]
In PR #955's council-iteration-1 harvest, the five affected bodies cut off mid-word at roughly 575 characters, dropping each learning's final rule. [learning-systems-20261105T222250-jay-flowers]

At capture time, persist the full proposal rather than the preview, and put an executable completeness guard on the write or commit path rather than relying on reviewers to remember the check. [dewey-20261107T155021-jay-flowers, dewey-20261107T162516-jay-flowers]
Write bodies as complete sentences and check every file before committing; `for f in .uf/dewey/learnings/*.md; do tail -1 "$f" | grep -qE '[.!?)"]$' || echo "$f"; done` flags suspicious endings. [learning-capture-20261107T160208-jay-flowers, learning-capture-20261107T170957-jay-flowers, learning-capture-20261107T170959-jay-flowers]
One complete body does not clear a harvested batch; restore any clipped proposal by editing the file or re-storing the full text via `dewey_store_learning` before committing. [learning-systems-20261105T222250-jay-flowers]
When auditing a diff, strip the leading `+` before measuring body length; a cluster near 512 content characters is a warning, and a byte-for-byte comparison with a verified full source is stronger than a punctuation check. [dewey-20261107T155016-jay-flowers, dewey-20261107T155021-jay-flowers]
Commit checked batches promptly so a captured warning reaches the repository before the same defect repeats. [dewey-20261107T162501-jay-flowers]

Query the index independently by learning identity or a distinctive tail fragment before assuming a bad diff or an available backup: PR #948's index returned the same clipped text as the files, while PR #968 had no store pages for the affected identities. [learning-capture-20261107T160208-jay-flowers, dewey-20261107T155021-jay-flowers, dewey-20261107T162516-jay-flowers]
If the store has no intact copy, look for full `payload.proposals` in the workspace that ran the original review, not just in the current fork, or recover the text from the authoring session if it is still available. [learning-capture-20261107T170957-jay-flowers, learning-capture-20261107T171002-jay-flowers, dewey-20261107T162454-jay-flowers]
The older artifacts from before PR #949 did not carry proposals, so when neither the full artifact nor the session is available, preserve the verified prefix verbatim, complete only the missing tail from the matching public review finding or cited PR or issue, and record the source grounding the completion, as in `cd603598`. [dewey-20261107T162454-jay-flowers, dewey-20261107T162516-jay-flowers, learning-capture-20261107T171002-jay-flowers]
After restoring the markdown, refresh the store or reload the index and verify that retrieval returns the restored clause; a file-only fix can leave the index serving the clipped text. [dewey-20261107T162501-jay-flowers, learning-capture-20261107T170957-jay-flowers, learning-capture-20261107T170959-jay-flowers]

### Batch capture: deduplication

The `duplicate_proposal_merged` check compares proposals across personas within one dispatch, without using tags; it does not compare separate capture sessions or check the existing graph, and file-based retrospective batches have no mechanical deduplication of their own. [dewey-20261107T163526-jay-flowers, dewey-20261107T163535-jay-flowers, dewey-learnings-20261107T163529-jay-flowers]
PR #968 carried seven near-duplicate clusters covering 22 of 50 files, including a re-capture of a draft learning from PR #815 that had not been compiled. [dewey-20261107T163532-jay-flowers, dewey-20261107T163535-jay-flowers]
Clipped bodies and duplicate persona proposals can both result from persisting capped, unmerged input, so finding either warrants checking for the other. [dewey-20261107T155018-jay-flowers, learning-harvest-20261105T222252-jay-flowers]

Before persisting or pushing a batch, compare bodies within it and search the existing graph for distinctive phrases and shared source references rather than relying on tags alone. [dewey-20261107T163535-jay-flowers, dewey-learnings-20261107T163529-jay-flowers]
Timestamps seconds apart plus distinctive shared tokens help identify clusters; use semantic search when embeddings are available, and inspect the files directly if semantic search is unavailable and keyword search misses an on-disk learning. [dewey-20261107T163526-jay-flowers, dewey-20261107T163532-jay-flowers]
Drop a pure re-capture once a complete prior statement is verified, or rewrite it as an explicit delta referencing the prior identity. [dewey-20261107T163526-jay-flowers, dewey-20261107T163535-jay-flowers]
For near-identicals worth collapsing, keep the fullest complete statement rather than the newest, restore any unique clipped material before or during the merge, and fold in distinct details and references; a redundant clipped copy with nothing unique can simply be deleted. [dewey-20261107T163526-jay-flowers, dewey-20261107T163532-jay-flowers, dewey-learnings-20261107T163529-jay-flowers]
Cross-tag variants can warrant retention because a learning has a single tag and collapsing them can narrow retrieval; absent a mandatory rule, collapsing draft-tier near-identicals is an author decision, not a merge blocker. [dewey-20261107T163532-jay-flowers, dewey-20261107T163535-jay-flowers]

### Compile lifecycle

`dewey_compile` (full rebuild) lists all learnings from the
store, clusters them by tag, wipes `.uf/dewey/compiled/`
(`os.RemoveAll`) and the compiled source pages, then either
synthesizes (when an LLM synthesizer is configured via
`.uf/dewey/config.yaml`) or returns clusters with synthesis
prompts for agent-performed synthesis. `dewey_store_compiled`
writes each article: frontmatter (`tier: draft`, `compiled_at`,
`compiled_by`, `sources`, `topic`) plus the content verbatim.
Incremental compiles re-compile only affected tags.

Compile is not automatic: draft duplicates can remain retrieval noise, and edits to dependencies or test names can leave compiled articles stale unless the sweep includes `.uf/dewey/compiled/` or an incremental `dewey_compile` refreshes the affected articles. [dewey-20261107T163532-jay-flowers, dewey-learnings-20261107T161044-jay-flowers]
When citing the size of the compiled corpus, enumerate the directory, exclude index or manifest entries from the article count, and check every restatement in the change for consistency under FA-002. [dewey-learnings-20261106T221458-jay-flowers]
PR #979 verified that the directory existed but still reported both 40 articles and “20-plus” when the directory held 39 articles plus `_index.md`. [dewey-learnings-20261106T221458-jay-flowers]

### Promotion discipline

Compiled articles are always written at `tier: draft`. The
`validated` tier is reachable only via explicit `dewey promote`
after human review — and **promote updates `graph.db` without
rewriting the durable markdown**. The machine-local graph can
report `validated` while the committed file still self-describes
as `draft`. Rules that follow:

- Specs and proposals citing a Dewey artifact's trust tier must
  verify the tier in the artifact's committed frontmatter (the
  durable, cross-machine source of truth), not the live graph.
- Calling a draft-tier article `validated` inflates evidence
  provenance and violates content-pack FA-001 (factual claims
  verified against actual state).
- When a promote has genuinely occurred, update the markdown
  frontmatter in the same change so the artifact remains
  self-describing (Observable Quality principle).

### Integration with repo governance

- Retrospective learnings (`.uf/dewey/learnings/*.md`,
  `.uf/dewey/compiled/*.md`) satisfy the AGENTS.md documentation
  assessment gate — but not the issue-filing gate.
- Learnings produced during a change's workflow are directly
  related to that change and MUST be included in the feature PR
  (inline clarification in the Commit scope rule, issue #570).
- A change's self-authored learnings that document defects in
  that same change are open fix obligations, not completed
  knowledge capture: reviewers must treat them as finding
  evidence and reconcile each one against the change's artifacts
  before approving. Storing the learning neither files the
  required issue nor fixes the defect.

In `/uf.unleash` review-council fix loops, learnings captured after the last fix commit can remain untracked outside the feature directory even when the council's scoped diff looks clean. [uf-unleash-20261025T185032-jay-flowers]
Check `git status` for `.uf/dewey/learnings/` before opening the PR and explicitly stage the change's learnings with each fix commit; `uf_finale_stage` is only a backstop. [uf-unleash-20261025T185032-jay-flowers]

During authoring, triage each same-change learning that names a live defect into a fix, a `tasks.md` item, or a tracked follow-up issue before merge, and record why any prescribed remedy is deferred. [dewey-learnings-20261107T165622-jay-flowers, dewey-learnings-20261107T180023-jay-flowers]
At first-round review, scan newly added learnings for phrases such as “Observed in” or “still asserts” and for named tests, paths, and refresh steps, then verify each remedy against the frozen head. [dewey-learnings-20261107T161044-jay-flowers, dewey-learnings-20261107T180023-jay-flowers, uf-unleash-20261028T214430-jay-flowers]
In a fix series ending in a `chore(dewey)` commit, the learnings may describe pre-fix state, so search the fix commits for the named test, documentation edit, or issue update before deciding whether the gap remains open. [dewey-learnings-20261107T190515-jay-flowers]

At thread resolution, verify claims that a deferral was “recorded in learning notes”: compare the learning filenames' timestamps with the reply timestamp, then search `.uf/dewey` for distinctive terms from the decision. [learning-capture-20261106T184054-jay-flowers]
A capture claim made after the batch timestamp needs its own durable record before the rationale counts as complete. [learning-capture-20261106T184054-jay-flowers]
In PR #948 (thread `PRRT_kwDORVoNbc60JEsN`), the 18:40:50Z reply said the CS-004 third-migration deferral trigger had been recorded, but the latest learning filename was timestamped 18:35:05Z and neither the learnings nor the compiled articles mentioned the trigger. [learning-capture-20261106T184054-jay-flowers]

PR #857 shipped unchanged CHANGELOG-format pins despite two learnings prescribing a pre-archive fix. [uf-unleash-20261028T214430-jay-flowers]
PR #957's learnings exposed an omitted orchestrator-level `Run()` test, stale compiled documentation, a scheduled scan without npm transitive coverage, clipped learning bodies, and a requirement broader than the implemented doctor check. [dewey-learnings-20261107T165622-jay-flowers, dewey-learnings-20261107T161044-jay-flowers, dewey-learnings-20261107T180023-jay-flowers]
A later audit of PR #957's fix series found that several prescribed tests had landed, while the SC-FR-004 scenario-named acceptance test and the #964/#382 documentation-issue scope extension had not. [dewey-learnings-20261107T190515-jay-flowers]

### Issue triage

Before treating a defect report as novel, query Dewey with both semantic and keyword search for the root-cause signature: GitHub title searches can miss related reports, while learnings and change proposals can surface the same failure and an in-flight fix. [issue-triage-20261102T013543-jay-flowers]
The GitHub duplicate check for unbound-force #760 returned only #760 itself, but Dewey surfaced five draft learnings from 2026-10-15 through 2026-10-23 about the same stale review-dispatch session metadata, sibling issue #746 (the per-item Tier 2 symptom in `uf.address-feedback`), and umbrella issue #794. [issue-triage-20261102T013543-jay-flowers]
Dewey also surfaced the in-flight OpenSpec change `fix-review-dispatch-correlation-release`, which implemented the report's proposed per-dispatch correlation keying. [issue-triage-20261102T013543-jay-flowers]
When an in-flight change already addresses the root cause, verify the fix, cross-link the records, and close the report when the fix lands rather than scheduling duplicate implementation work. [issue-triage-20261102T013543-jay-flowers]

### Governance markdown and scaffold mirrors

On 2026-10-26, a learning from branch `opsx/spawn-subtask-classification-params` was re-stored on behalf of Swarm workers whose Dewey instance was down. [opsxspawn-subtask-classification-params-20261026T023825-jay-flowers]
Governance markdown in this repo is hard-wrapped at about 72 columns and uses real em dashes; verify the em-dash bytes (U+2014, `e2 80 94`) with `od -tx1` before exact-match edits, and use `rg -Un` multiline patterns for phrases that span lines. [opsxspawn-subtask-classification-params-20261026T023825-jay-flowers]
The determinism pack (`.opencode/uf/packs/determinism.md`) and skill (`.opencode/skills/determinism-first/SKILL.md`) are repo-local `knownNonEmbeddedFiles` with no scaffold mirror, unlike commands and agents, which have byte-identical mirrors under `internal/scaffold/assets/`. [opsxspawn-subtask-classification-params-20261026T023825-jay-flowers]

### Embeddings

`granite-embedding:30m` via Ollama (Apache 2.0), overridable in
`.uf/config.yaml` under `embedding.model`. `dewey lint --fix`
repairs embedding gaps; coverage should be 1.0.

## History

- **2026-06-23**: devcontainer double-server discovery (local vs
  remote MCP config, exclusive SQLite lock).
- **2026-09-30**: commit-scope clarification for learnings in
  feature PRs (issue #570, inline-clause pattern); scaffold
  drift discipline for uf.unleash.md mirrors.
- **2026-10-14**: the promote-does-not-rewrite-markdown gotcha
  (three same-session learnings) — tier verification must read
  committed frontmatter, and promotion must sync frontmatter.
- **2026-10-16/17**: identity-scoped dedup fragmentation; the
  `.uf/dewley/` misspelling that silently dropped a learning
  from the graph (77 committed, 1 orphaned).
- **2026-10-19**: self-authored learnings as open-fix
  obligations (fix-review-dispatch-recovery review).
- **Compile cycles**: 2026-08-14 (131 learnings across 6 repos,
  18 articles, claude-opus-4-6 synthesis, all promoted same
  day); 2026-10-14 mini-cycle (plugin-architecture,
  token-reduction); 2026-10-25 full rebuild (639 learnings, 205
  clusters, this article set).
