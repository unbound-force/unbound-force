---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-11T17:17:52Z
identity: instruction-quality-20261211T171752-jay-flowers
tier: draft
as_of: "unbound-force@f4404fe4f7ac669eaa7a58bdcea57de1ab586713"
---

Instruction prose that cites a governance criterion by its stable id (e.g., AGENTS.md: "the defect catalog meets SC-005") and names the executable check that lists and enforces it (".eval/check-scenarios.sh --catalog") is complete as written: the enforcing tool is the mechanism of record, and restating the numeric threshold in prose would create a synchronized copy that drifts from the tool's constants (IL-050-class duplication). Bare rule-id references (MP-014, SC-005, FR-018) are AGENTS.md's established idiom; instruction reviewers should read them as resolvable references, not missing definitions, when the same file ties the domain to the owning spec or names the enforcing command.
