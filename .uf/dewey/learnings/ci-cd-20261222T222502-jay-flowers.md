---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-22T22:25:02Z
identity: ci-cd-20261222T222502-jay-flowers
tier: draft
as_of: "unbound-force@7d71ed04f3b9b3ee22ee66c1deae9272553bc273"
---

A spec requirement that MUSTs an exact config value across several files needs a mechanical check or it drifts silently. The eval-council-timeout delta requires timeout_seconds 9000 in every .eval/council scenario task.yaml and timeout-minutes 180 in ci_eval_council.yml, but .eval/check-scenarios.sh — the suite's offline validator, already run by make eval-scenarios and CI — never reads timeout_seconds. A future scenario added at the old 5400, or a value raised above the job's upload margin, passes every gate while violating the requirement, and the margin breach only surfaces as a job killed before artifact upload (an excluded run in the score report) after three runner-hours are spent. Assert pinned cross-file values inside the validator the suite already runs.
