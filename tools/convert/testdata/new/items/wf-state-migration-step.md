# Exempt a mechanical rebase of approved rule text from FLOW-19's delta re-review, when wf check can prove it

Converted from the old loop's queue file `queue/wf-state-migration-step.yaml` by `tools/convert`. The brief holds the old source text as its problem; its other parts are not written yet.

## Design

The old loop's design is `docs/design/wf-state-migration-step.md` on `feat/wf-state-migration-step` of buildwarden/buildwarden: not written. It becomes `items/wf-state-migration-step.design.md` when the item resumes.

## Not carried over

- status queued, round process, phase 1, kind "process"
- areas [], seams [], declared at ""
- alters_relationships unset, design_review ""
- steps: x1-answer-q1 pending, x1-design pending

## History in the old loop

- 2026-11-18T19:51:49Z human/jeff: queued at position 6 (asked 99)
- 2026-11-20T20:05:00Z human/jeff: narrowed on Jeff's word (2026-11-20): the seeded state step moved into merge-confirm-attended; this item keeps the FLOW-19 mechanical-rebase exemption
- 2026-11-21T19:30:00Z human/jeff: kept queued on Jeff's word (2026-11-21), under the program-north-star bar for loop work during the program: it must either reduce the number of non-meaningful human interactions, or speed up the workflow enough to save more time than its implementation takes; its design shows which, with numbers
- 2026-11-28T18:38:48Z human/jeff: on hold (q1, resumes: program-end): Hold (Jeff, 2026-11-28): low payoff against the componentization program (a case that happened once, for a comparator of about 200-400 lines and new MUST wording); reconsidered when FLOW-20 retires.
