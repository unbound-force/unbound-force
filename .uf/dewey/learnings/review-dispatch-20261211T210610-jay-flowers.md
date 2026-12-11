---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-11T21:06:10Z
identity: review-dispatch-20261211T210610-jay-flowers
tier: draft
as_of: "unbound-force@6dc88bba3b8754ed3f2d2bb1cb8d41e37bbebc1f"
---

PR-mode dispatched determinism reviews can run in the base checkout by accident: when the session cwd is `main` whose instruction files match the PR base, `.uf/scripts/instruction-lint --base <base> --changed` succeeds but returns delta.files: [] and no IL-040-IL-042 hints even though the caller's diff names changed instruction files — silently voiding DE-004 delta evidence and hint scoping. Symptom check: empty delta vs a caller diff that lists instruction files; confirm with .git/HEAD against the frozen head SHA. Recovery: call review_head_root (action=prepare, pr_number, base_sha, head_sha) to recreate the head worktree under .uf/review-head/<id> — changed files are readable there and `node .opencode/lib/tool-inventory.ts` (plain node, no deps) runs for seam evidence (seams: [] confirmed at head for PR 1462). But the instruction-lint wrapper copy inside a fresh worktree fails its dependency check ("dependencies not installed") because the checkout has no .opencode/node_modules, and the persona bash allowlist permits neither npm install nor an absolute-path invocation of the deps-installed main-tree wrapper (the pre-flight harness runs the script from the plugin directory, which child personas cannot). So head-side tool-inventory, seam evidence, and file reads are recoverable; the head-side instruction-lint delta is not — report the degradation as a LOW finding and point the author at the command that renders the paste-ready delta rows.
