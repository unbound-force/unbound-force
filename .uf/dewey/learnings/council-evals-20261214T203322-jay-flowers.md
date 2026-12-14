---
tag: council-evals
author: jay-flowers
category: pattern
created_at: 2026-12-14T20:33:22Z
identity: council-evals-20261214T203322-jay-flowers
tier: draft
as_of: "unbound-force@4bb477bbc05e89d8136c47ae8ea4fb681e6e8e97"
---

Council eval answer-key match patterns are scoring data executed by the pinned eval driver (.eval/score.sh), not agent instruction: a change that tightens them touches no .opencode instruction file and no plugin/lib tool code, so the determinism review surface is empty (instruction-lint delta.files: [], tool-inventory seams: []) and the change is validated deterministically by make eval-scenarios in CI (key schema, presence probes, planting anchors). Tightening practice from specs/037 (S5 and U1/U2 precedents in uncovered-seeded): replace broad single-alternation patterns with conjunctive all-of groups keyed to the defect's distinct mechanism, and anchor substring-prone tokens with word boundaries — bare `race` matched "traceable", "each artifact" alone credited StampArtifacts untested-error-path findings to U1, and "glob" plus "swallow" credited them to U2; the tightened U1 key requires ref resolution, per-artifact loop, and commit drift conjunctively, and U2 requires Glob's discarded error plus a suppression verb.
