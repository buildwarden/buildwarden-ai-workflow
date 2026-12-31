# Land the componentization program: one squash merge per repository from program/componentization to its trunk, the final tags, and FLOW-20 retired (program-north-star Decision 12)

Converted from the old loop's queue file `queue/program-land.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet, so the item's next step is a scope sitting with Jeff.

## Design

The old loop's design is `docs/design/program-land.md` on `feat/program-land` of buildwarden/buildwarden: not written. No mark carries it over: on resume the design is owed again, as `items/program-land.design.md`, starting from that text.

## Not carried over

- status queued, round process, phase 1, kind "process"
- areas [], seams [], declared at ""
- alters_relationships unset, design_review ""
- steps: x1-answer-q1 pending, x1-design pending

## History in the old loop

- 2026-11-22T23:39:47Z human/jeff: queued at position 5 (asked 99)
- 2026-11-22T23:39:47Z human/jeff: on hold (q1, resumes: every program trunk has the program's last phase merged): Held until the program's end (program-north-star Decision 12): program-land lands the componentization program, so it starts only once every program trunk has the program's last phase merged. Resume then, or earlier on Jeff's word for an early landing.

The old loop's problem text, replaced by the brief on 2026-12-30: Filed by program-north-star's state step (x4-state, item 5) on Jeff's word, 2026-11-22: docs/design/program-north-star.md, Decision 12. The program ends with one human squash merge per repository; this process item closes it. Done-when: the loop's evidence in each landing PR (every component, built from its repository at its program trunk, passes its CI and conformance suites at the other components' -rc tags, and TEST-08 and the blocking native validations pass at those heads; no ledger working draft still marked unreleased; every program-sync item merged). Before the landing PRs open the loop tags each program trunk's head program/componentization-final, recorded. Its design names one PR per repository from program/componentization to its trunk, body from wf program-body; Jeff squash-merges each, specifications first, then this repository, the relay and the drivers. Its own PR retires FLOW-20 and every program-trunk clause (its design review is Jeff's, a5 (b)); its state step drops program_trunk from config.yaml; its Close resumes every item held until the program's end, each returning to Design, recorded. Estimate: the process size row, 4 steps + 1 state step.

## Decided by Jeff

- 2026-12-30 10:13 PT (card, "Take the program's landing on main off hold and plan it now?"): "Yes, bring me a landing plan".
- 2026-12-30 10:14 PT: "What I think I want to do is not just do the merge with domain as a part of it, but then also cut one
  final round of tags and linkages underneath the idea that it's a release candidate for the 1.0 release." (domain: main)
- 2026-12-30 11:28 PT (card, "Approve the landing plan, with its three recommendations?"): "Save the rc name for later": "The
  landing uses one more -dev round. rc.1 is cut once post-quantum certificates and the security items are in."
- 2026-12-30 15:38 PT (q2, card, "Release the Hyper-V network service for the first time in this round?"): "Yes, release service
  v0.1.0".

- 2026-12-30 16:02 PT (card, "Approve the detailed landing design, and file its twelve queue items?"): "Approve and file
  them". Filed the same day, with this item's nine entries.

## Decided without Jeff

In the design (`program-land.design.md`), 2026-12-30:

- `driver-release` accepts a pre-release on the program branch or `main` from the round's warden on: the drivers run
  it from their kit pin, and could not release from `main` otherwise.
- warden's release gains a Windows x86-64 file: use case 1 names Windows, and there is none today.
- Every specification is tagged again, and the ledger's ten documents for the first time: all changed, or have no tag.
- The chain is twelve items, proposed in the design and not filed; this one keeps the nine merges into `main`. The
  loop's own change is its own item, `program-end`, because no machine has the clones both would need.
- The title's "squash merge" is the old plan: the brief says a merge commit.
- The service is tagged on the program branch, before the driver and at its commit: its workflow checks no branch,
  and the driver's texts send the reader to its release.
- Its page has the reader compare the installed file's digest with the archive's, which never matches: `round-hyperv`
  corrects it.
- `round-hyperv` leaves out the build link's cases, which need Jeff there: the change does not touch the link.
- The registry's five entries are one pull request, not five, and Jeff's merge as before.
- `round-proof`'s cases are a script on its branch, and firecracker's `setup` gets the driver by its path: the native
  rules refuse the commands as they were written.
- The tags stay for Jeff to push: `LOOP.md` lets no agent make one, though past rounds were pushed by a session on his card.
