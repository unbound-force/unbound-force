---
tag: config
author: jay-flowers
category: gotcha
created_at: 2026-12-07T23:08:40Z
identity: config-20261207T230840-jay-flowers
tier: draft
as_of: "unbound-force@2cf5cf24bc752cb333cb2713510508feb25d4cac"
---

In unbound-force internal/config/init.go, updateExisting's section-removal skip-scanner terminates a removal only at lines lineSectionName recognizes as known or retired section names (commented or uncommented, at trimmed column 0) or at '# ───' header lines. Any other content following a removed section — user comments, unknown top-level keys — is silently deleted from .uf/config.yaml; the .bak backup is the only surviving copy. The removal path was unreachable before the retiredSections list activated it (detectSections matched only template sections, so the `removed` set was always empty), so any test for section removal must include a case with content following the retired section to lock the skip-termination behavior; testing only end-of-file placement leaves both termination branches unexercised.
