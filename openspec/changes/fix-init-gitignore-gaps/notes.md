# Wrap-up notes: fix-init-gitignore-gaps

## Documentation issues

Filed per task 4.2 for the PR body:

- unbound-force/unbound-force#1466 -- repo documentation issue
  per the AGENTS.md documentation gate: tracks the user-facing
  docs for this change (`uf init` re-init repair of the
  `.opencode/.gitignore` self-ignore, the three new managed-block
  runtime paths, the `uf doctor` visibility advisory), referencing
  originating issue #1465. The issue records the documentation
  assessment: the `CHANGELOG.md` Fixed entry (task 4.1, carrying
  `Docs: #1466`), `AGENTS.md` and `README.md` assessed with no
  change required, `docs/cli-reference.md`'s `uf doctor` section
  covered by its generic check-family description, and one
  tracked `docs/architecture.md` managed-files refinement (the
  subverting-line removal and the new runtime paths) kept open in
  the issue itself.

PR body: `/uf.finale` emits `Closes #1465` from
`.openspec.yaml`'s `originating_issue`; the body must carry the
documentation-gate reference beside that line:

    Documentation gate tracked in unbound-force/unbound-force#1466.

The `tracked in` wording is the PR #918 / #916 precedent: a plain
reference beside the `Closes` lines, not a closing keyword -- the
documentation issue stays open as the gate's tracker (issue #916
remains open after its feature PR merged).
