---
tag: review-council
author: jay-flowers
category: pattern
created_at: 2026-12-30T16:13:38Z
identity: review-council-20261230T161338-jay-flowers
tier: draft
as_of: "unbound-force@6a6c57ddc88c44a6ff596fc5386175d714731ad5"
---

On branch opsx/scaffold-v2-dual-emission (2026-12-30), the /uf.unleash Step 6 code review council returned APPROVE WITH ADVISORIES with one act-now MEDIUM finding claiming CS-002 import grouping was broken in internal/doctor/checks.go (internal/runtimeversion import allegedly appended without a blank line after gopkg.in/yaml.v3). Verifying the finding against the actual head showed it was false: the import block already separates third-party and internal groups with a blank line, and golangci-lint/goimports pass. The durable pattern: when a consolidated council verdict is approving, verify any act-now advisory against the real file before acting — a fix commit at an approved head invalidates the approval (AGENTS.md: code changes after APPROVE must be approved again), and the approving dispatch artifact is bound to the head SHA it reviewed. Single-reviewer stylistic findings are worth a 30-second grep before spending an S-effort fix plus a full re-review on them.
