---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-16T18:54:34Z
identity: instruction-quality-20261216T185434-jay-flowers
tier: draft
as_of: "unbound-force@0d3eeda9e3c57dfc6f9bcd0b3a1d02fc7e12c84e"
---

When a tool input changes from caller-supplied to config-resolved (input ?? config.enabled), every prose statement of the parameter's override semantics must state the asymmetric truth table, because a fail-closed config gate makes an explicit `true` a silent no-op. The tell is a test pinning the config-off + explicit-true cell while sibling prose says "pass a boolean to override": on unbound-force PR #1562, the dispatch-advisor skill's input table promised bidirectional per-plan override of the review matrix's `risk_augmentation` while the same file's plan-contract paragraph and the `addAugmentation` guard (`matrix.risk_augmentation?.enabled !== true`) implement suppress-only, leaving `augmentation_requested: true` with zero augmented runs. State the contract once with the explicit carve-out ("pass `false` to suppress matrix-enabled augmentation for one plan; an explicit `true` does not enable it while the matrix disables it") and align every copy — including code comments — in the same change. Extends learning/instruction-clarity-20261214T211847-jay-flowers from applicability conditions to parameter-override contracts.
