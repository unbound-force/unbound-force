---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-24T04:41:30Z
identity: ci-cd-20261224T044130-jay-flowers
tier: draft
as_of: "unbound-force@c766838edb1e47ca629043b07685a62a75b5adb6"
---

Dependabot bump PRs quote upstream commit subjects verbatim in the PR body. When the upstream history between the old and new tag contains a name a consuming repo forbids in PR titles or bodies (the unbound-force and zero-dot-force orgs forbid the automated dispatcher's name), the generated body trips the repo's Name guard even though the tracked files and the code diff are clean — the guard's tracked-file and file-path scans find nothing and only the PR-text leg fails. Remedy: edit the PR body to paraphrase the commit subject (no code change); the guard re-runs on PR edit. Avoid Dependabot rebase/recreate commands after the edit, because they regenerate the body from upstream commit subjects and re-trip the check, and reviewer or automation prose that quotes the subject would trip the same guard.
