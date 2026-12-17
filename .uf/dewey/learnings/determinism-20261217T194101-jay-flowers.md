---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-17T19:41:01Z
identity: determinism-20261217T194101-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

A `missing: ["round-trip"]` entry in `tool-inventory --seams` output is evidence, not a DE-007 verdict: the round-trip layer is needed only when the changed tool writes state that another tool or a later call reads back. A read-only context gatherer such as uf_finale_pr_context (reads files and git/gh state, returns data to the caller, writes nothing durable) legitimately reports round-trip missing; the needed layers for such a tool are registration (satisfied when genericRegistration is true) and output-shape (golden-output-shape.test.ts). Determinism reviewers should dismiss the missing round-trip layer per changed tool by naming the tool's write-free contract, not by rote or by treating every missing layer as a finding.
