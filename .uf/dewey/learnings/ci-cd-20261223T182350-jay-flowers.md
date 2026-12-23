---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-23T18:23:50Z
identity: ci-cd-20261223T182350-jay-flowers
tier: draft
as_of: "unbound-force@2fa2489fde0eab83cd5840fa60b0ca344a6baf55"
---

An OpenSpec archive PR that syncs a change's delta into the live spec re-publishes the change's constants as the spec of record, so the prose-consumer sweep from the implementing change must re-run at archive time. Archiving eval-council-timeout fixed the two path references (the ci_eval_council.yml comment and the CHANGELOG spec link) but left .eval/council/README.md stating "each takes 30 to 90 minutes" against the now-canonical 9000s (150-minute) limit — the same line the implementing change missed, surviving a second pass over the change's documentation surface. When sweeping duration claims, disambiguate same-named fixture families first: the .eval/fixtures/ council-exercising fixtures (timeout_seconds 5400, run by make eval) legitimately keep the 90-minute claim in AGENTS.md and the Makefile, while the .eval/council/ scored scenarios carry the 9000s limit — a blanket "90 minutes" grep would over-correct accurate lines.
