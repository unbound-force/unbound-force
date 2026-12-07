---
tag: instruction-clarity
author: jay-flowers
category: gotcha
created_at: 2026-12-07T17:43:57Z
identity: instruction-clarity-20261207T174357-jay-flowers
tier: draft
as_of: "unbound-force@6f20f0b5c8929ed6777ff8311733b668338683c1"
---

Inserting lettered subsections (§4.6b, §4.6c) or an after-numbered step (§5a placed after §5) into a linearly-executed command template silently re-sounds every pre-existing anchor that references the parent number or relies on document order: "ends the run at Section 4.6" no longer pins where the run stops, "After Section 4.6" no longer names a reached point, and a new section whose stated window is non-linear ("before lesson storage", when that sub-step sits inside the step the new section follows) contradicts its own document position. When inserting sub-steps into a command template, audit every unchanged reference to the parent number, and make each new section's stated timing match its position in the document.
