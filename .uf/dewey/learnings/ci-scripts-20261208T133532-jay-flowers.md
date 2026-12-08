---
tag: ci-scripts
author: jay-flowers
category: gotcha
created_at: 2026-12-08T13:35:32Z
identity: ci-scripts-20261208T133532-jay-flowers
tier: draft
as_of: "unbound-force@4cee9d770aac5ad1649c40416813f67f90380510"
---

opencode accepts JSONC (comments, trailing commas) and the OPENCODE_CONFIG_CONTENT org secret is written that way, but jq rejects it — normalize with Bun.JSONC.parse before piping to jq (the ci_eval.yml workflow already sets up bun before the extraction step). Route the parser's stderr to /dev/null: bun's parse errors quote the offending input, which can contain the secret. Ship an offline fake-key test suite that asserts every error path never echoes the config text, and wire it into the existing offline check target (make eval-scenarios) so CI runs it. Precedent: quick/jsonc-opencode-config (PR #1430), .eval/lib/key-from-opencode-config.sh + .eval/lib/key-from-opencode-config.test.sh.
