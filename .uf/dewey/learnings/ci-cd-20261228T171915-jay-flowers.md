---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-28T17:19:15Z
identity: ci-cd-20261228T171915-jay-flowers
tier: draft
as_of: "unbound-force@3e2e4954057ecf3c0795eab6585d44556036d4bb"
---

actions/upload-artifact silently excludes hidden files and dot-directories from an artifact by default: an upload whose path contains .gaze/baseline.json (or any dotfile) succeeds, but the dotfile is missing from the downloaded artifact, and if-no-files-found: error does not catch the loss because non-hidden files are present. Any workflow that round-trips dotfiles through artifacts must set include-hidden-files: true on the upload step. unbound-force's base-coverage job pins this with a drift test in internal/coveragegate/crap_gate_workflow_test.go.
