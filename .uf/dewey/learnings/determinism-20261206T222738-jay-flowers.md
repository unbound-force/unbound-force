---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-06T22:27:38Z
identity: determinism-20261206T222738-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

Scaffold-mirror sync tasks ("Sync internal/scaffold/assets/... byte-identical with .opencode/...") are not DE-001 mechanical prose and should not be flagged in determinism reviews: the owner lookup (tool-inventory --match "scaffold mirror sync") returns no tool and no scaffold make target exists, a byte-identical file copy is a single operation outside DE-001's mechanical class (parsing, existence checks, git choreography, template rendering, enumeration loops), and the correctness verification is tool-owned — the scaffold drift-guard test inside make check fails CI on any drift. This is the established repo pattern across dozens of openspec/changes tasks (extract-feedback-triage-artifact-tool 2.3, review-head-preflight 4.4, derive-per-run-timeout 9.1, review-dispatch-errors-cap-loses-unrecov 5.4). Flag such a task only when a sync tool actually exists and the task bypasses it.
