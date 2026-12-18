# loop-pr-ready-behind-trunk

## What and why

A PR that GitHub reports behind or conflicting with its trunk (`mergeable_state`
`behind` or `dirty`) waited for its merge forever: `wf` read that state only as
"not mergeable", so derive owed no build and `wf claim` refused one
(extract-container #188, extract-vz #192, 2026-12-18). Derive now carries the
state and owes a build for such a PR on every trunk, Jeff's included; the build
merges the trunk in, and the marks stand since trunk changes arriving by a merge
do not count.

## Decided without Jeff

- Such a PR also keeps the item from being PR ready (a line in what it lacks,
  as red CI does), added to LOOP.md's and DESIGN.md's PR-ready rule: otherwise
  the item would read `pr-ready` while a build is owed and no merge can happen.
- The state counts only once GitHub's PR head is the branch head: a PR that has
  not caught up may be behind a branch that already holds the trunk.
- The build agent's procedure says this merge may be the whole of the step.
- `TestMachineMerge`'s "waits for GitHub to report mergeable" case now uses
  `blocked` instead of `dirty`, which owes a build now; what it tests is kept.
