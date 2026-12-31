---
tag: council-eval
author: jay-flowers
category: gotcha
created_at: 2026-12-31T20:31:21Z
identity: council-eval-20261231T203121-jay-flowers
tier: draft
as_of: "unbound-force@79eed85f8a3bd0e478bea14a40cd3a63ed123f95"
evidence:
  - "dewey:.eval/lib/pins.sh"
  - "dewey:.eval/run.sh"
  - "dewey:.github/workflows/ci_eval_council.yml"
  - "session: council-v2 task 2.2"
---

The council eval harness resolves a bare `opencode` through PATH in three places that take no binary-path override: .eval/run.sh's version gate (`opencode --version` compared to EVAL_OPENCODE_VERSION), the pinned eval-infra driver's opencode_version probe (run-eval.ts execSync), and the SDK's createOpencodeServer (@opencode-ai/sdk@1.18.11 cross-spawns `opencode serve` on the fixed port). To run the harness under the pinned OpenCode v2 (ci_eval_council.yml council-v2 job), the run step must prepend $RUNNER_TEMP/opencode-v2/node_modules/.bin to PATH (step-scoped, never a global install) and export EVAL_OPENCODE_VERSION with the v2 pin — pins.sh honors the env override with the v1 default unchanged. Version banners differ: v1 (opencode-ai@1.19.0) prints the bare `1.19.0`, v2 (@opencode/cli@2.6.6) prints `opencode v2.6.6`, so run.sh's gate strips the `opencode v` prefix before comparing. Local verification gotcha: run.sh sources ~/.config/shell/env.sh when present, which re-prepends mise shims over a PATH prepend — probe the gate with a neutral HOME so it sees what a CI runner sees.
