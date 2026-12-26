---
tag: opencode-sessions
author: jay-flowers
category: pattern
created_at: 2026-12-26T23:20:38Z
identity: opencode-sessions-20261226T232038-jay-flowers
tier: draft
as_of: "unbound-force@de43e231261a991570a24785bb977d7db2be6bb3"
evidence:
  - "session:ses_d4b8a93f1ffepSieFpzxr9iNXp"
  - "session:ses_d4b863e5cffeCNGT6G2BnQ113e"
  - "session:ses_d4b88651effetYZeKMYrsg6ryu"
---

When unexplained working-tree edits appear during an orchestrated pipeline run, attribute them through the opencode session database before touching git forensics. Walk the session tree with list_sessions(parent_session_id=<current>) — dispatchers spawn reviewer child sessions, and reviewers can spawn their own children — then db_search a suspect session for "uf_delegate_command" plus the changed file names to surface the exact delegation calls, their timestamps, and the triggering prompt. On this run, file mtimes falling inside the spec-review dispatch window plus a checkpoint record naming an opsx-apply delegation pointed at the reviewer; two list_sessions calls and one db_search pinned the edits to the reviewer's child delegations within minutes, including the synthetic continue prompt that set it off. Checkpoint state data (delegation records with session ids, selection provenance) cross-checks the finding without any code changes.
