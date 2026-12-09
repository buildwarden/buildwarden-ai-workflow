# A work directory inside the build context is served to the build; a Dockerfile FROM value reaches the container runtime's command line unchecked (security fix)

Converted from the old loop's queue file `queue/workdir-in-context.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/workdir-in-context.md` on `feat/workdir-in-context` of buildwarden/buildwarden: written, and reviewed by Jeff in the old loop on 2026-11-17. No mark carries it over: on resume the design is owed again, as `items/workdir-in-context.design.md`, starting from that text.

Its trigger's kind, surface, is the converter's guess from the old file.

## Decided by Jeff

- q2, 2026-11-17: (b) this item waits for driver-contract's PR to merge and is built on K1's structure, with one return to Design for that delta; against the recommendation (Jeff, 2026-11-17; folded in at 26f6066)
- q3, 2026-11-17: (a) out of this item: vm-from-host-path filed through intake as its own security item for the VM drivers (Jeff, 2026-11-17)
- q4, 2026-11-17: (a) unchanged and out of this item, recorded under What this item does not do (Jeff, 2026-11-17)

## Not carried over

- status in_progress, round feature, phase 2, kind ""
- areas [driver-core cli book designs], seams [], declared at "a2a80e5"
- alters_relationships false, design_review "required"
- steps: f0-branch-setup done, f1-design done, f2-design-review done, f2-answer-q1 pending, f2-plan pending

## History in the old loop

- 2026-11-15T21:57:17Z human/jeff: queued at priority 67 (intake)
- 2026-11-15T23:22:53Z human/jeff: priority 67 -> 68 (renumbered by wf new: vz-nocgo-build queued at 64)
- 2026-11-16T01:16:03Z cloud/20261112T230554Z: priority 68 -> 69 (renumbered by wf new: loop-parallel-rule-wording queued at 62)
- 2026-11-16T05:27:02Z host:windows-hyperv/20261116T051002Z: priority 69 -> 70 (renumbered by wf new: detached-prepare-windows-exe queued at 68)
- 2026-11-17T13:29:09Z cloud/20261117T105743Z: started (FLOW-05)
- 2026-11-17T13:29:09Z cloud/20261117T105743Z: claimed f0-branch-setup until 2026-11-17T15:29:09Z
- 2026-11-17T13:29:14Z cloud/20261117T105743Z: done f0-branch-setup
- 2026-11-17T13:29:14Z cloud/20261117T105743Z: entered phase 1 (design)
- 2026-11-17T13:29:22Z cloud/20261117T105743Z: claimed f1-design until 2026-11-17T15:29:22Z
- 2026-11-17T13:40:36Z cloud/20261117T105743Z: declared at a2a80e5: areas declared: driver-core, cli, book, designs; alters_relationships unset -> false; design_review unset -> required
- 2026-11-17T13:41:32Z cloud/20261117T105743Z: done f1-design
- 2026-11-17T13:41:32Z cloud/20261117T105743Z: entered phase 2 (plan)
- 2026-11-17T18:38:22Z human/jeff: assumed question a1 confirmed: (b) this item waits for driver-contract's PR to merge and is built on K1's structure, with one return to Design for that delta; against the recommendation (Jeff, 2026-11-17; folded in at 26f6066)
- 2026-11-17T18:38:22Z human/jeff: assumed question a2 confirmed: (a) out of this item: vm-from-host-path filed through intake as its own security item for the VM drivers (Jeff, 2026-11-17)
- 2026-11-17T18:38:22Z human/jeff: assumed question a3 confirmed: (a) unchanged and out of this item, recorded under What this item does not do (Jeff, 2026-11-17)
- 2026-11-17T18:38:23Z human/jeff: claimed f2-design-review until 2026-11-17T20:38:23Z
- 2026-11-17T18:38:23Z human/jeff: done f2-design-review
- 2026-11-17T19:20:47Z human/jeff: priority 70 -> 71 (renumbered by wf new: skill-areas-yaml-lines queued at 63)
- 2026-11-17T20:47:40Z human/jeff: priority 71 -> 8 (renumbered to the item's 1-indexed queue position (Jeff, 2026-11-17; queue-positions))
- 2026-11-21T19:20:00Z human/jeff: hold widened on Jeff's word (2026-11-21): q1 now holds the item until the componentization program completes, not only until K1 merges
- 2026-11-22T23:38:51Z human/jeff: hold q1 resumes: program-end (FLOW-20; program-north-star x4-state, on Jeff's word)

## From the old loop's native gaps (2026-12-09)

`workdir-in-context-windows` and `workdir-in-context-macos` (open): `--tmpdir .\tmp .`, and
`--tmpdir` with the context's path in another letter case, each refused before an output
directory is made, on the Windows desktop (TEMP default; case-insensitive file identity)
and on the Mac with finch (TMPDIR default; `FROM --platform`). The item names no hosts, so
on resume it gets no native validation. At re-scope Jeff chooses: hosts windows-any (or
container-any) and macos-finch, which make these cases blocking, or none, as the design's
"none blocking" implies.
