# Relay: an exit code it cannot read is recorded as 0, success

Converted from the old loop's queue file `queue/relay-exit-code-unreadable.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/relay-exit-code-unreadable.md` on `feat/relay-exit-code-unreadable` of buildwarden/buildwarden: not written. No mark carries it over: on resume the design is owed again, as `items/relay-exit-code-unreadable.design.md`, starting from that text.

## Not carried over

- status queued, round feature, phase 0, kind ""
- areas [relay], seams [], declared at ""
- alters_relationships unset, design_review ""
- steps: f0-answer-q1 pending, f0-branch-setup pending

## History in the old loop

- 2026-11-16T17:02:25Z cloud/20261112T230554Z: queued at priority 79 (intake)
- 2026-11-16T17:02:25Z cloud/20261112T230554Z: on hold (q1): FLOW-20 freeze: not a program item and not exempt (not a fix for a regression on main under FLOW-09, nor a security fix). Resume when Jeff says, or when the freeze ends.
- 2026-11-17T18:41:04Z human/jeff: priority 79 -> 80 (renumbered by wf new: vm-from-host-path queued at 71)
- 2026-11-17T19:20:47Z human/jeff: priority 80 -> 81 (renumbered by wf new: skill-areas-yaml-lines queued at 63)
- 2026-11-17T20:47:40Z human/jeff: priority 81 -> 15 (renumbered to the item's 1-indexed queue position (Jeff, 2026-11-17; queue-positions))
- 2026-11-22T23:38:51Z human/jeff: hold q1 resumes: program-end (FLOW-20; program-north-star x4-state, on Jeff's word)
