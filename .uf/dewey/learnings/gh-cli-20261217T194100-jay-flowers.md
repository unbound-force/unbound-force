---
tag: gh-cli
author: jay-flowers
category: gotcha
created_at: 2026-12-17T19:41:00Z
identity: gh-cli-20261217T194100-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

gh resolves a repository implicitly from git remotes when a command carries no repo argument, preferring a remote named `upstream` over `origin` — so a tool that shells out to a no-argument `gh repo view` on a fork checkout answers about the parent repository, not the one the checkout pushes to. Any tool whose question is about the repository `git push origin` reaches must resolve the target explicitly: read `git remote get-url --push origin` through injectable git plumbing, parse the owner/name slug from GitHub SSH, ssh://, and HTTPS URL forms (trim, length/control-char bounds, userinfo discarded before host/path are examined), validate both segments against strict allow-lists before interpolating into a command string, and keep the no-argument call only as the unresolvable-slug fallback. Shipped fix: uf_finale_pr_context fork detection (openspec/changes/fix-finale-fork-detection/, #1583); sibling precedent: /uf.fix-ci derives BASE_REPOSITORY from the PR url because gh pr view exposes no baseRepository field.
