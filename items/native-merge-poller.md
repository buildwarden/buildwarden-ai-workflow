# native-merge-poller

## What and why

windows-desktop holds the program/componentization merges, but they ran only
at the start of native-tick.sh, every 6 hours, so a PR ready just after a run
waited up to 6 hours. A merge poller, a second Task Scheduler task running
`native-tick.sh <machine> merge` every 5 minutes from its own checkout, merges
it within a poll; native-tick.sh's own merge stage stays as the backstop.

## Decided without Jeff

- A mode of native-tick.sh, not a sibling script: the merge stage and its
  helpers are shared as they stand, and the tests read one file.
- Its state directory is `$BW_STATE_DIR/merge` (default
  `~/.local/state/buildwarden-native/merge`), so one `BW_STATE_DIR` keeps the
  two locks and logs apart.
- A quiet poll writes nothing at all, no log either: a log every 5 minutes
  would be 8,600 files a month. A failed `git ls-remote` is not quiet: the
  poll goes on and logs its fetch.
- The next poll looks again after any poll that was offered a merge, made
  or not (held for CI, refused, or merged with more PRs of the item to go),
  not only after one held for CI.
- Status in `machines/<machine>.merge.yaml`, its own file so the session's
  and the poller's outcomes do not overwrite each other; outcomes `merged`,
  `idle`, `waiting`, `failed`; pushed only when the outcome or the reason
  changes, with no daily refresh.
- The poll releases only its own leases, never `-stale`: that would free a
  running scheduled session's host leases.
- No clone reset: wf fetches the clones it reads; the poller's checkout
  needs the clones `install check` names.
- `install-merge` checks no claude and no free disk, and refuses a checkout
  the other task runs from; `install` refuses the poller's checkout likewise.
