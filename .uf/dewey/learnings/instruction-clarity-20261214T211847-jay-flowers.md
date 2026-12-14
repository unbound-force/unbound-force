---
tag: instruction-clarity
author: jay-flowers
category: pattern
created_at: 2026-12-14T21:18:47Z
identity: instruction-clarity-20261214T211847-jay-flowers
tier: draft
as_of: "unbound-force@7e51a9aab9f4b7b0fae7fb6fbcc47c2379f0b793"
---

An applicability condition stated in prose gets re-derived in different words at every site that needs it, and the phrasings diverge exactly at the boundary cases. In the run-pipeline-plan-repo-agnostic change one condition received two wordings in a single diff: the guardrail block gated two rules on "the project root contains internal/scaffold/assets/ (the unbound-force/unbound-force repository and its forks)" while the disk-handoff row restated it as "in the uf repository itself" — which resolve oppositely for fork checkouts, the primary working configuration of the very repo that authored them (and uf_finale_stage stages everything except learnings, so a skipped stray-file check commits the file the rule says never to commit). When a condition gates more than one instruction site, extract it to a tool-returned boolean and cite the single predicate name at every site; every prose restatement is a synchronized copy that is wrong the day it is written. Extends instruction-quality-20261211T192935 from trigger enumerations to applicability conditions.
