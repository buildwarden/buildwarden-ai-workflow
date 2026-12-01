# Configuration bugfixes: two documented keys that are never read, doctor reporting ok for a runtime it never ran, a file in the working directory hiding an installed runtime, and load-time checks skipped for a key in another letter case

Converted from the old loop's queue file `queue/configuration-bugfixes.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/configuration-bugfixes.md` on `feat/configuration-bugfixes` of buildwarden/buildwarden: not written. No mark carries it over: on resume the design is owed again, as `items/configuration-bugfixes.design.md`, starting from that text.

## Not carried over

- status queued, round feature, phase 0, kind ""
- areas [], seams [], declared at ""
- alters_relationships unset, design_review ""
- steps: f0-answer-q1 pending, f0-branch-setup pending

## History in the old loop

- 2026-11-15T20:14:52Z human/jeff: queued at priority 70 (intake)
- 2026-11-15T20:14:52Z human/jeff: on hold (q1): FLOW-20 freeze: not a program item and not exempt. Resume when Jeff says, or when the freeze ends.
- 2026-11-15T21:57:17Z human/jeff: priority 70 -> 71 (renumbered by wf new: prebuilt-artifacts queued at 66)
- 2026-11-15T21:57:17Z human/jeff: priority 71 -> 72 (renumbered by wf new: workdir-in-context queued at 67)
- 2026-11-15T23:22:53Z human/jeff: priority 72 -> 73 (renumbered by wf new: vz-nocgo-build queued at 64)
- 2026-11-16T01:16:03Z cloud/20261112T230554Z: priority 73 -> 74 (renumbered by wf new: loop-parallel-rule-wording queued at 62)
- 2026-11-16T05:27:02Z host:windows-hyperv/20261116T051002Z: priority 74 -> 75 (renumbered by wf new: detached-prepare-windows-exe queued at 68)
- 2026-11-17T18:41:04Z human/jeff: priority 75 -> 76 (renumbered by wf new: vm-from-host-path queued at 71)
- 2026-11-17T19:20:47Z human/jeff: priority 76 -> 77 (renumbered by wf new: skill-areas-yaml-lines queued at 63)
- 2026-11-17T20:47:40Z human/jeff: priority 77 -> 12 (renumbered to the item's 1-indexed queue position (Jeff, 2026-11-17; queue-positions))
- 2026-11-22T23:38:51Z human/jeff: hold q1 resumes: program-end (FLOW-20; program-north-star x4-state, on Jeff's word)
