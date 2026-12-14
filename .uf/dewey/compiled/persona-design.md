---
topic: persona-design
tier: draft
compiled_at: 2026-12-14T09:50:04Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - persona-design-20261106T175259-jay-flowers
  - persona-design-20261106T201705-jay-flowers
  - persona-design-20261108T194947-jay-flowers
  - persona-design-20261108T213316-jay-flowers
---

# persona-design

## Treat permissions and command prose as one contract

Update a persona’s bash allowlist and its command instructions together: if the prose tells the agent to run a command the frontmatter denies, the resulting permission prompt can leave a parented child session stuck until timeout because it cannot answer [persona-design-20261106T175259-jay-flowers]. When removing an allowance such as bare `git diff`, update or remove the fallback in the same change, or use a deny rule that takes precedence while keeping the documented fallback permitted [persona-design-20261106T175259-jay-flowers].

When a persona reuses a tool step, check the underlying design decision and copy the sanctioned invocation verbatim from the persona that owns the doctrine, including the command string, bash allow rule, and any deny rules that enforce it [persona-design-20261108T194947-jay-flowers]. A design decision about how “the persona” runs a tool applies to personas added later, even if the guard test checks only the original persona’s file [persona-design-20261108T194947-jay-flowers].

In PR #959, `divisor-determinism` prescribed and allowed `node .opencode/lib/instruction-lint.ts`, while the same change directed `divisor-linguist` to use the sanctioned `.uf/scripts/instruction-lint` wrapper and prohibited running the library directly [persona-design-20261108T194947-jay-flowers]. Static ESM imports can fail before `main()` can catch them, and Node without type stripping can exit with status 1, making a runtime failure look like lint findings; the wrapper’s pre-checks turn these failures into a distinct exit status of 2 [persona-design-20261108T194947-jay-flowers].

## Check exclusive rule ownership across personas

When moving a rule domain to an exclusive owner, search all of `.opencode/agents/` for the affected rule IDs or prefixes, such as `DE-0`, rather than checking only the files named in the PR [persona-design-20261106T201705-jay-flowers]. Remove overlapping enforcement instructions or add explicit deferral language in every affected sibling in the same change; an exclusivity claim does not hold if another persona still enforces the same rules [persona-design-20261106T201705-jay-flowers].

In unbound-force PR #959, ownership of `DE-001`–`DE-008` moved from `divisor-linguist` to `divisor-determinism`, and the linguist was told to defer, but `divisor-guard.md` retained its `DE-008` “Deterministic Delegation Discipline” checklist [persona-design-20261106T201705-jay-flowers]. A council dispatching both the guard and the new owner would therefore get duplicate `DE-008` findings, the very overlap the split was meant to eliminate [persona-design-20261106T201705-jay-flowers].

## Distinguish session permissions from the branch under review

A review session enforces the bash permissions loaded from its persona file at startup; later commits on the branch do not change that session’s permissions [persona-design-20261108T213316-jay-flowers]. In one session started before `divisor-determinism` was hardened, the enforced profile denied the newly prescribed `.uf/scripts/instruction-lint` wrapper but still allowed `node .opencode/lib/instruction-lint.ts`, which the updated persona no longer prescribed [persona-design-20261108T213316-jay-flowers]. If this drift occurs, collect evidence through the invocation the session still permits, note the mismatch as an environmental limitation in the review summary, and do not count the denial as a defect in the change under review [persona-design-20261108T213316-jay-flowers].
