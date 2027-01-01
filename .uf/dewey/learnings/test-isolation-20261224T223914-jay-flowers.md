---
tag: test-isolation
author: jay-flowers
category: gotcha
created_at: 2026-12-24T22:39:14Z
identity: test-isolation-20261224T223914-jay-flowers
tier: draft
as_of: "unbound-force@c4bbb4d9fc69d97e1d0b5e7e1e52041bec8b9687"
---

When scaffold sub-tool inits run via opts.ExecCmd in the working directory (not targetDir), tests that pass t.TempDir() as targetDir still leak gitignored dirs into the package directory; t.Chdir(dir) keeps the working-directory side effect isolated, matching production where uf init always targets the working directory.
