---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-19T22:58:50Z
identity: determinism-20261219T225850-jay-flowers
tier: draft
as_of: "unbound-force@e94d198c4b9dffbf0b4fdd6fc244c9e49f6e7c01"
---

A poll-based detector that reads only a target's latest message makes its verdict depend on where samples fall: work that completes between samples goes unseen unless a sample lands in the short window before the next message, and one logical event spanning several messages (a compaction's trigger, summary, and continuation prompt) counts once per message. Anchoring each sample on the previously observed message id and reading every message since — deterministic widening windows (1, 4, 16, 64), widening only while the previous anchor is out of reach, stopping at the session's whole history — makes the count a pure function of the message history: the uf#1576 compaction-storm replay pins identical counts in all 30 sampling phases where the pre-fix detector's counts ranged 1-9 by phase. The twice-test applied one level up: the detector, not just each step, must produce the same result every run.
