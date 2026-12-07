---
tag: instruction-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-07T03:47:11Z
identity: instruction-quality-20261207T034711-jay-flowers
tier: draft
as_of: "unbound-force@bf1b77c27694f3800da0435618dfc9c1b1628339"
---

Cross-file and cross-section references in instruction prose dangle silently: the instruction linter validates command-path references but not section numbers. In unbound-force PR 1402, added prose cited "Section 4.8" and "Section 7" in a command whose sections end at 4.7 + Guardrails, "Step 3.12" inside a different command's file (unnamed), and "Step 3.10" for a field (prior_review) that Step 3.11 actually returns. When reviewing changed instruction files, grep each cited "Section N" / "Step N.M" against the named file's heading list, and require cross-file citations to name the file. A clean linter run (0 errors) does not establish referent validity.
