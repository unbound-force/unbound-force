---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-22T22:25:01Z
identity: ci-cd-20261222T222501-jay-flowers
tier: draft
as_of: "unbound-force@7d71ed04f3b9b3ee22ee66c1deae9272553bc273"
---

A fixture timeout value is a documented fact with prose consumers: when raising or lowering a task/fixture timeout, grep the repo for every statement of the resulting duration range, not just the config file and the CI job that enforces it. In the eval-council-timeout change, timeout_seconds 5400 to 9000 correctly updated the CHANGELOG, the workflow comment, and the spec 037 contract, while .eval/council/README.md kept stating "each takes 30 to 90 minutes" — the range the old timeout defined. Duration figures in suite READMEs, quickstarts, and research notes are downstream consumers of the timeout constant.
