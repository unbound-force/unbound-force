---
tag: github-actions
author: jay-flowers
category: gotcha
created_at: 2026-12-11T19:29:35Z
identity: github-actions-20261211T192935-jay-flowers
tier: draft
as_of: "unbound-force@79f76f7023714a8578a36d1c760358e8d884fa62"
---

In a GitHub Actions workflow, `${{ inputs.name || default }}` treats a numeric input value of `0` as falsy and silently substitutes the default, so a value the downstream validator documents as invalid (for example a repetition count of 0) never reaches the validator to be refused. Default only absent inputs, not falsy ones, when 0 is a meaningful invalid value.
