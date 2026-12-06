---
tag: ci-workflow
author: jay-flowers
category: pattern
created_at: 2026-12-06T23:13:42Z
identity: ci-workflow-20261206T231342-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

Adding a job to a workflow's required aggregate (e.g. `CI OK`) turns it into a required check; update the documented local aggregate (`make check` or a dedicated `make check-*`) and the CI Workflow Structure table in the same change, and state the change types that trigger it. Otherwise contributors pass local checks and fail required CI on changes the docs never told them to verify.
