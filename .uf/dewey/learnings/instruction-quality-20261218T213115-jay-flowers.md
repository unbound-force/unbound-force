---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-18T21:31:15Z
identity: instruction-quality-20261218T213115-jay-flowers
tier: draft
as_of: "unbound-force@f2dbf82b852db71232b24d00d7600e7d8a7b10e8"
---

A change that introduces a run-mode dichotomy into an instruction file must cite one label pair verbatim at every site; the site-level restatements drift labels even within a single diff. fix-finale-timeout (unbound-force PR #1594) labeled the human-present mode "attended" at three restated sites (Description, Direct Human Gate Surfacing, paused-exits clause) but "Expected outcome, interactive:" at the fourth, because the file's pre-existing prose already used "interactively" / "interactive runs" — so the new model shipped with two names for one mode and neither name defined (only "unattended" got the parenthetical "(question gates answered automatically)"). An executing agent must infer interactive ≡ attended; a reader who splits them (direct-session interaction vs. a human reachable only through orchestrator pause-relay) loses the expected outcome for relay-attended runs. Extends instruction-clarity-20261214T211847 from applicability conditions to mode labels. Fix pattern: define the mode pair once at first use and cite the same labels verbatim at every site; when a pre-existing synonym coexists, either migrate it in the same change or explicitly equate it.
