---
topic: instruction-clarity
tier: draft
compiled_at: 2026-12-14T09:44:14Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - instruction-clarity-20261115T003735-jay-flowers
  - instruction-clarity-20261115T012135-jay-flowers
  - instruction-clarity-20261115T060235-jay-flowers
  - instruction-clarity-20261115T170035-jay-flowers
  - instruction-clarity-20261115T170037-jay-flowers
  - instruction-clarity-20261125T040023-jay-flowers
  - instruction-clarity-20261207T174357-jay-flowers
  - instruction-clarity-20261207T225536-jay-flowers
---

# instruction-clarity

## Preserve branch meaning when extracting tool logic

Moving a branch qualifier into a tool filter can make a `null` result ambiguous: the tool may return no match because the underlying condition was not met or because a different condition was met [instruction-clarity-20261115T003735-jay-flowers]. Route each cause to the sibling branch that owns it rather than treating every `null` as permission to take the default action [instruction-clarity-20261115T003735-jay-flowers]. In `/uf.review-pr` Step 8a, `select_prior_review` returned `null` for a prior review with a different verdict, and the fallback sent the agent straight to posting in Step 8c instead of through the required different-verdict gate [instruction-clarity-20261115T003735-jay-flowers].

When branch headings restate a defined classification, make their predicates exact logical complements and preserve qualifiers such as “materially” [instruction-clarity-20261115T012135-jay-flowers]. Substituting “findings unchanged” for “findings have not materially changed” can leave findings that changed only immaterially without a matching branch, allowing agents to route the same state differently [instruction-clarity-20261115T012135-jay-flowers].

## Make tool calls and outcomes explicit

Write the complete positive invocation first, with its arguments and ordering requirements, then add any negative guard such as “do not write the call as text” [instruction-clarity-20261115T060235-jay-flowers]. When replacing “Present” with “Call,” re-anchor positional phrases rather than leaving them attached to the old wording [instruction-clarity-20261115T060235-jay-flowers]. In unbound-force PR #1092, inserting the guard between “Call the `question` tool” and its options left both the options and “below the printed text” ambiguously attached [instruction-clarity-20261115T060235-jay-flowers].

Give unconditional tool calls an explicit failure path as well as branches for successful outputs [instruction-clarity-20261115T170035-jay-flowers]. A direction to branch only on `gate_paused` does not say what to do when the tool errors, even if the tool never returns `gate_paused:false` on error [instruction-clarity-20261115T170035-jay-flowers]. Follow the surrounding command’s failure convention: emit the error and stop, or route to the blocked path [instruction-clarity-20261115T170035-jay-flowers].

Check refusal descriptions against the tool’s actual evaluation order, especially for mixed inputs [instruction-clarity-20261115T170037-jay-flowers]. Because `evaluateSpecReviewGate` checks pause before apply, a pause takes precedence in a set containing both; either state that precedence or describe only the single-kind outcomes the tool guarantees [instruction-clarity-20261115T170037-jay-flowers]. Routing on the refusal actually returned limits the damage, but inaccurate prose can still lead agents to plan for the wrong outcome or reshape the inputs [instruction-clarity-20261115T170037-jay-flowers].

## Scope summaries to the procedures they cover

Check each mode-specific summary rule against the phase bodies it covers, and apply it only to the commands those phases actually direct [instruction-clarity-20261125T040023-jay-flowers]. A blanket rule to run every command from `root` conflicts with a baseline procedure that changes into `/tmp/preflight-baseline-*`; running the baseline from the wrong root can make it mirror the branch, misclassify branch-caused failures as pre-existing, and let the soft gate pass [instruction-clarity-20261125T040023-jay-flowers]. Where the procedure differs, narrow the summary rule and defer explicitly to the phase, for example with “see Phase 4a,” rather than restating it [instruction-clarity-20261125T040023-jay-flowers].

## Match execution windows to document order

In a template executed in reading order, place a gated sub-flow inside the sequence that owns it, at the point where its stated prerequisites and timing are satisfied [instruction-clarity-20261207T174357-jay-flowers, instruction-clarity-20261207T225536-jay-flowers]. After inserting a lettered subsection or step, audit existing references to the parent number: “ends the run at Section 4.6” and “After Section 4.6” no longer identify a precise stopping point or transition once new subsections are added [instruction-clarity-20261207T174357-jay-flowers].

In unbound-force PR #1402, the new `uf.review-pr` §5a required the agent to run it after `consolidate_dispatch` succeeded and its artifact had been read, but before lesson storage; §5a appeared after §5, which had already directed the agent to store lessons [instruction-clarity-20261207T225536-jay-flowers]. An agent reading in order had to go back and interleave the steps, run the sub-flow outside its stated window, or skip it; skipping silently dropped council-path thread resolution (RTH-FR-001/003) [instruction-clarity-20261207T225536-jay-flowers]. Move the sub-flow to the point its timing names, as the light-check sibling in §3.12 item 4 does, or revise the stated window to match the actual position, and apply the same edit to the byte-identical scaffold mirror [instruction-clarity-20261207T225536-jay-flowers].
