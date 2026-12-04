---
tag: instruction-quality
author: jay-flowers
category: pattern
created_at: 2026-12-04T15:29:51Z
identity: instruction-quality-20261204T152951-jay-flowers
tier: draft
as_of: "unbound-force@1b651b692d46c8c010d2f3b8c7a3d110fbd19ab6"
---

Code Review Mode scope check for the Linguist: a dependency-security override PR whose changed paths are only package.json manifests (canonical .opencode/package.json and the internal/scaffold/assets/opencode/package.json mirror), CHANGELOG.md, docs/, Go tests, and JSON testdata contains no instruction files — the instruction-file patterns match Markdown instruction paths (.opencode/agents|commands|skills|packs .md, AGENTS.md, internal/scaffold/assets/opencode/**/*.md), and the JSON manifests under those directories do not match. The correct Linguist outcome is a no-op APPROVE: skip the instruction-lint run and the IQ checks entirely, and leave pre-flight whole-repo instruction-lint warnings anchored at unchanged files unreported under the changed-line confinement rule. PR #1397 (cross-spawn 7.1.2 override) is the worked example.
