---
tag: instruction-clarity
author: jay-flowers
category: pattern
created_at: 2026-12-07T22:55:36Z
identity: instruction-clarity-20261207T225536-jay-flowers
tier: draft
as_of: "unbound-force@c1f8768753a30b66b8588be4874ed4f02447837b"
---

A command-template section's stated execution window must match its physical position, and a gated sub-flow belongs inside the sequence that owns it. In unbound-force PR #1402, uf.review-pr's new §5a said "Run this step after consolidate_dispatch succeeds and its artifact has been read, before lesson storage" but was appended after §5, whose Lesson storage sub-step ran ~50 lines earlier — an agent executing sections in reading order had already stored lessons by the time it read the window. The unsatisfiable window makes execution divergent (retro-interleave, proceed out-of-window, or skip), and the skip path silently drops the thread-resolution behavior (RTH-FR-001/003) the section implements on the council path. Place such a section at the position its window names — as the correctly placed light-check sibling (§3.12 item 4) already was — or reword the window to match the section's actual position, and apply the identical edit to the byte-identical scaffold mirror.
