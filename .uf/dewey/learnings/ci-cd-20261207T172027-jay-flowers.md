---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-07T17:20:27Z
identity: ci-cd-20261207T172027-jay-flowers
tier: draft
as_of: "unbound-force@6f20f0b5c8929ed6777ff8311733b668338683c1"
---

GitHub automatically disables `schedule:` triggered workflows after 60 days of repository inactivity, and the disablement is silent — no failed run appears in the Actions tab. Unattended scheduled automations should document this failure mode and the re-enable path, or pair the schedule with a workflow_dispatch fallback and a liveness cue, otherwise a quiet period ends the feature without any signal.
