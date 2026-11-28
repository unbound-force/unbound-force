---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - issue-triage-20261102T003354-jay-flowers
  - issue-triage-20261102T005719-jay-flowers
  - issue-triage-20261102T005722-jay-flowers
  - issue-triage-20261102T005725-jay-flowers
  - opencode-v2-migration-20261102T023542-jay-flowers
  - plugin-sdk-migration-security-20261016T172843-jay-flowers
  - plugin-tooling-20261030T010344-jay-flowers
  - review-dispatch-20261103T164611-jay-flowers
  - scaffold-pin-tests-20261025T171526-jay-flowers
  - supply-chain-pinning-20261102T052227-jay-flowers
  - test-quality-20261025T131750-jay-flowers
topic: dependency-governance
---

## issue-triage-20261102T003354-jay-flowers

Triage of migration issues should verify that security-relevant motivations have matching security-relevant scope. unbound-force issue #801 (OpenCode v2 migration, Phase 2, triaged 2026-11-01) cites "internal/setup/setup.go currently installs latest opencode unpinned" as the reason dual-runtime support must land first, yet its proposed v2 install path (opt-in flag until the Phase 5 default flip) does not specify whether the new path pins a version — the unpinned supply-chain posture would silently carry into the replacement path unless pinning becomes an explicit acceptance criterion in the spec. When an issue body names an unpinned or unverified download as a problem, the fix scope should name the pinning or integrity verification that replaces it.

## issue-triage-20261102T005719-jay-flowers

Spec-phase issues that plan a pinned dependency addition triage as VALID when they commit to the gatekeeping conditions at implementation time (documented rationale, verified target, rollback path, review + CI approval) and defer the exact pin version to work start rather than naming an unverified one — the gatekeeping rule binds pins at implementation, so spec-time deferral is compliant, not vague. Corroborate stated existing-pin versions against the enumerated record locations (package.json + scaffold/embedded mirror + AGENTS.md Technology Stack): stale figures propagate from unarchived spec MUST text — #714 carried "@opencode-ai/plugin 1.4.10" from the review-council-multi-model-fanout SC-FR-003 requirement after the pin moved to 1.19.0 — so an issue that explicitly corrects a stale figure against current manifests (as #799 does, citing both .opencode/package.json and internal/scaffold/assets/opencode/package.json) is evidence of verification, strengthening rather than weakening validity.

## issue-triage-20261102T005722-jay-flowers

Verifying dependency-version claims in unbound-force issues requires checking both manifests — the live `.opencode/package.json` and its scaffold mirror `internal/scaffold/assets/opencode/package.json` (byte parity is a tested drift-detection invariant) — plus AGENTS.md's Technology Stack. Version figures go stale silently when governance-mandated pins are updated: the "1.4.10" figure cited in issue #714 traces to spec requirement SC-FR-003 (review-council-multi-model-fanout), which mandated @opencode-ai/plugin 1.4.10 at authoring time, while both manifests and umbrella #797's verified-facts section now record 1.19.0. Issue #799 demonstrates correct practice: it names both manifest locations, cites the verified figure, and flags the older one as stale. Triage should treat a cited version verified in only one location, or inherited from an older spec FR whose pin has since been governance-updated, as unverified.

## issue-triage-20261102T005725-jay-flowers

Verifying dependency-version claims against repository manifests during issue triage catches stale figures before they propagate into specs. Issue #799 (OpenCode v2 migration strategic spec) self-corrected predecessor #714's stale "@opencode-ai/plugin 1.4.10" figure by verifying 1.19.0 in both .opencode/package.json and the scaffold mirror internal/scaffold/assets/opencode/package.json (the two manifests are byte-identical); triage independently confirmed both carry the 1.19.0 pin, matching umbrella #797's "Verified facts" section. In gatekept repos, the "verified target" condition for pinned dependency additions depends on this current-state verification — predecessor issues are not a reliable source for version figures, and specs that cite them without re-verification bake stale pins into governance artifacts.

## opencode-v2-migration-20261102T023542-jay-flowers

When a distribution channel installs a platform's new major version unpinned (e.g., `uf setup` installing latest opencode, delivering v2 binaries to hero repos while v1 plugin implementations cannot run there) and the two majors cannot coexist on one machine (v1/v2 both use the `opencode` command), a forced-cutover migration is avoidable via dual-entry plugin packaging: one package exporting `{ ...Plugin.define({id, setup}), server() }` loads on v2 (reads define+setup) and on v1 >= 1.18.29 (reads server()), making rollout order irrelevant across the fleet. Verified during #714 triage (umbrella #797 verified facts): `@opencode-ai/plugin` is pinned at 1.19.0 in both `.opencode/package.json` and `internal/scaffold/assets/opencode/package.json`, satisfying the v1 floor, so the dual form works on v1 as-is. Operational prerequisites for the accompanying gatekept pin change: keep zod as the single source of truth for tool args and emit v2 JSON Schema via `z.toJSONSchema()`; capture `ctx.location.directory` at setup (v2 removes `directory` from tool context); document rollback as plain revert — `server()` keeps working, so reverting restores v1-only behavior without stranded state; and re-resolve the exact v2.0.x pin at work start rather than trusting the version quoted when the tracking issue was filed.

## plugin-sdk-migration-security-20261016T172843-jay-flowers

When a plugin SDK silently ignores an unrecognized declaration key (e.g., @opencode-ai/plugin ignoring `parameters:` in favor of `args:`), the migration to the correct key adds a new validation layer (zod schema validation) without removing any existing runtime guards. Security reviewers should verify three conditions: (1) execute bodies are byte-identical in the diff (no guard removal), (2) zod type/optionality matches the execute type annotations exactly (no widening or narrowing), and (3) no `.default()` values are introduced that could change runtime semantics for direct execute callers. When all three hold, the migration strictly improves the security posture by adding defense-in-depth.

## plugin-tooling-20261030T010344-jay-flowers

When adding sibling tools to an OpenCode plugin, a comment reading "Mirrors X's prologue" marks DRY debt, not an exemption from it. In extend-fetch-pr-review-context, the gh availability/auth prologue (~30 lines: `which gh` Bun.spawn with 5s AbortSignal + `gh auth status` via runGhCommand) was copied verbatim into fetch_pr_checks and fetch_failed_run_logs, producing three near-identical copies in the same change that extracted a shared test harness citing CS-004's more-than-two-locations rule. The copying also tripled the blast radius of a pre-existing classification quirk: any `gh auth status` failure, including a transient timeout, is rebranded gh_auth_failed (retryable: false) by the prologue's catch, while the main fetch path correctly classifies timeouts as retryable. Extract shared prologues into a validateGhCli()-style helper at the second copy, and classify failures by the thrown error's ghCode annotation rather than rebranding in the catch.

## review-dispatch-20261103T164611-jay-flowers

When a strict `.strict()` zod schema guards a persisted artifact shape but the same schema also validates host-assembled finalization input, provenance fields the plugin itself emits (e.g., `read_only` on dispatch runs) leak into inputs and hard-reject payloads (unbound-force/unbound-force#931: 54 rejections across 39 sessions). Fix this at the input boundary with a `z.preprocess` that strips exactly the known plugin-emitted key before the strict schema, rather than widening the canonical schema: the persisted artifact contract stays strict and the input boundary stays explicit.

## scaffold-pin-tests-20261025T171526-jay-flowers

Pin suites for a new multi-gate loop feature reliably cover the entry half of the contract (gate-entry wiring phrases, delegation shapes, budget store keys) because those are what the tasks enumerate first; the exit half routinely ships unpinned: the fail-closed/fallback classification rule, each gate's exhaustion-exit sentence, the green-supersession sentence at the checkpoint recording site, and summary restatements in the Guardrails exit list. Audit procedure: after drafting the pin tables, extract every sentence the diff adds to the command asset and sort it into entry / body / exit / summary; any sentence that changes gate behavior on deletion needs one contiguous phrase unique to its site. Two traps observed on PR 815 iteration 3: (1) a bare-word pin like "superseding" is site-ambiguous when the loop block restates the gate sites' semantics -- deleting the recording-site sentence still passes the pin; (2) spans that terminate at "## Guardrails" leave the guardrails section itself uncovered, so exit-list edits shipped in the same diff have zero coverage.

## supply-chain-pinning-20261102T052227-jay-flowers

Unbound Force supply-chain pinning rule scope (surfaced by issue #560 triage): Constitution Principle V covers two distinct pinning surfaces with different rule mappings. Workflow `uses:` references are governed directly by the MUST "CI pipelines MUST pin actions and reusable workflows by commit SHA, not mutable tags" and by convention-pack CI-001 [MUST] (full 40-char SHA). Containerfile `FROM` base images are governed by the constitution's broader clause "Dependencies MUST be verified by content hash (SHA256 or equivalent) when downloaded outside a package manager's built-in verification" — CI-001's `docker://` exclusion is workflow-container-scoped and does not extend to Containerfiles, so mutable FROM tags (`:latest`, `fedora:41`) are constitutional violations even though CI-001's text is silent on Containerfiles. When both gap types appear in one build pipeline (unpinned actions in the workflow that builds images from mutable FROM bases), the severity pack's compound escalation rule applies: assess them as a single supply-chain attack surface on the published images, not as independent findings. Triage corollary: an issue filed in the meta repo that names only sibling-repo files cannot be closed by fixes in this repo — split into per-repo issues and keep the meta issue as an org-level umbrella.

## test-quality-20261025T131750-jay-flowers

Refinement to the delegation-shape pin pattern (learnings test-quality-20261024T160650, scaffold-pin-tests-20261025T124632): step-span pins in internal/scaffold/scaffold_test.go behave differently by assertion kind, and drift-mode audits must check each kind separately. Positive span pins (uf_delegate_command / "prompt:" present over the whole Step 5 span) are satisfied by ANY sibling call site — a dropped loop-specific delegation escapes undetected. Negative span pins ("command_path:" absent over the whole Step 5 span, scaffold_test.go:486-488) are span-GLOBAL: a template-notation command_path: addition to any call site in the step fails the suite, but the error message misattributes the failure to per-task delegation, and colon-less prose drift (e.g. "pass command_path when a repo command applies") escapes because the pin is punctuation-dependent. Only a loop-scoped span (precedent scaffold_test.go:430-444) attributes failures to the correct call site and supports precise positive-plus-negative delegation-shape assertions including task_classification:, which no other pin in the file covers.

