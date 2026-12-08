---
tag: instruction-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-08T14:36:19Z
identity: instruction-quality-20261208T143619-jay-flowers
tier: draft
as_of: "unbound-force@c1f8768753a30b66b8588be4874ed4f02447837b"
---

Appending a step to a command template as a letter-suffixed section (e.g. "### 5a." after "### 5.") encodes after-placement: the new section physically executes after every sub-block of the numbered section, including its lesson-storage/bookkeeping tail. A temporal precondition in the new step's text ("Run this step ... before lesson storage") is therefore unsatisfiable at that position, because agents execute command templates in document order. Steps carrying a before-constraint must be inserted at their execution position — in uf.review-pr Section 5, as a bold sub-block between the consolidate_dispatch artifact read and the Lesson storage block, matching the internal style of "**Lesson storage.**" so the following sub-blocks stay visually bound to Section 5. Scaffolded commands additionally require the identical edit in the internal/scaffold/assets mirror, whose byte-identity the drift tests enforce (verify with git diff --no-index canonical mirror before and after).
