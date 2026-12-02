# A Dockerfile FROM naming a host path boots that host file as the VM disk (qemu, firecracker), and a FROM that does not translate silently boots the default image (security fix)

Converted from the old loop's queue file `queue/vm-from-host-path.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/vm-from-host-path.md` on `feat/vm-from-host-path` of buildwarden/buildwarden: not written. No mark carries it over: on resume the design is owed again, as `items/vm-from-host-path.design.md`, starting from that text.

## Not carried over

- status queued, round feature, phase 0, kind ""
- areas [], seams [], declared at ""
- alters_relationships unset, design_review ""
- steps: f0-answer-q1 pending, f0-branch-setup pending

## History in the old loop

- 2026-11-17T18:41:04Z human/jeff: queued at priority 71 (intake)
- 2026-11-17T19:20:47Z human/jeff: priority 71 -> 72 (renumbered by wf new: skill-areas-yaml-lines queued at 63)
- 2026-11-17T20:47:40Z human/jeff: priority 72 -> 11 (renumbered to the item's 1-indexed queue position (Jeff, 2026-11-17; queue-positions))
- 2026-11-21T19:00:08Z human/jeff: marked urgent (FLOW-05)
- 2026-11-21T19:25:24Z human/jeff: urgent cleared
- 2026-11-21T19:20:00Z human/jeff: held on Jeff's word (2026-11-21): q1, until the componentization program completes; the urgent mark is cleared
- 2026-11-22T23:38:51Z human/jeff: hold q1 resumes: program-end (FLOW-20; program-north-star x4-state, on Jeff's word)
