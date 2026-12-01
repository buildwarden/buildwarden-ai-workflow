# Relay: a collector failure on build-script, bootstrap or cwd is served as 404, so exclusive trust becomes append (fails open)

Converted from the old loop's queue file `queue/relay-collector-failure-fails-open.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/relay-collector-failure-fails-open.md` on `feat/relay-collector-failure-fails-open` of buildwarden/buildwarden: written on 2026-11-17, not reviewed. No mark carries it over: on resume the design is owed again, as `items/relay-collector-failure-fails-open.design.md`, starting from that text.

Its trigger's kind, seam, is the converter's guess from the old file.

## Not carried over

- status in_progress, round feature, phase 2, kind ""
- areas [relay executor specs book designs], seams [relay-guest-api bootstrap-config], declared at "9cdd32b"
- alters_relationships false, design_review "required"
- steps: f2-answer-q1 pending, f0-branch-setup done, f1-design done, f2-design-review pending, f2-plan pending

## History in the old loop

- 2026-11-16T17:02:18Z cloud/20261112T230554Z: queued at priority 78 (intake)
- 2026-11-17T13:41:50Z cloud/20261117T105743Z: started (FLOW-05)
- 2026-11-17T13:41:50Z cloud/20261117T105743Z: claimed f0-branch-setup until 2026-11-17T15:41:50Z
- 2026-11-17T13:41:56Z cloud/20261117T105743Z: done f0-branch-setup
- 2026-11-17T13:41:56Z cloud/20261117T105743Z: entered phase 1 (design)
- 2026-11-17T13:41:56Z cloud/20261117T105743Z: claimed f1-design until 2026-11-17T15:41:56Z
- 2026-11-17T13:50:25Z cloud/20261117T105743Z: declared at 9cdd32b: repos +buildwarden/buildwarden-specs; areas +specs +book +designs; seams +relay-guest-api +bootstrap-config; alters_relationships unset -> false; design_review unset -> required
- 2026-11-17T13:51:43Z cloud/20261117T105743Z: done f1-design
- 2026-11-17T13:51:43Z cloud/20261117T105743Z: entered phase 2 (plan)
- 2026-11-17T18:41:04Z human/jeff: priority 78 -> 79 (renumbered by wf new: vm-from-host-path queued at 71)
- 2026-11-17T19:20:47Z human/jeff: priority 79 -> 80 (renumbered by wf new: skill-areas-yaml-lines queued at 63)
- 2026-11-17T20:47:40Z human/jeff: priority 80 -> 10 (renumbered to the item's 1-indexed queue position (Jeff, 2026-11-17; queue-positions))
- 2026-11-21T19:20:00Z human/jeff: held on Jeff's word (2026-11-21): q1, a follow-up of the relay's component separation; f2-answer-q1 added, and f2-design-review waits on it
- 2026-11-22T23:38:51Z human/jeff: hold q1 resumes: the relay's separation (M1 onward) has merged (FLOW-20; program-north-star x4-state, on Jeff's word)
