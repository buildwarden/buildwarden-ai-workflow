# native-merge-poller

## What and why

windows-desktop holds the program/componentization merges, but they ran only
at the start of native-tick.sh, every 6 hours, so a PR ready just after a run
waited up to 6 hours. A merge poller, a second Task Scheduler task running
`native-tick.sh <machine> merge` every 5 minutes from its own checkout, merges
it within a poll; native-tick.sh's own merge stage stays as the backstop.

## Decided by Jeff

- In the design review (2026-12-09): a merge retry that cannot merge must not
  push a claim and a release to queue at every poll; LOOP.md's "Program
  items" names the poller as a runner of a machine's merges.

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
  or not, or told of a merge of its machine's that waits.
- wf learns to say a merge waits, so the poller learns it without a claim:
  `wf next` names, to the worker that will make it, the merge of an item
  that lacks only pending CI, in an idle line `<item> merge: it waits for
  CI on <PR>`; and it offers no merge that is not Jeff's while GitHub does
  not report the PR mergeable (DESIGN.md, rules 2.6 and 7). A merge that
  cannot be made then pushes nothing while it waits. GitHub's "unknown"
  costs such a merge one poll (one tick on `merge: loop`).
- A merge that fails after its claim anyway (no required check, a GitHub
  error) is claimed again an hour later, not at every poll.
- Status in `machines/<machine>.merge.yaml`, its own file so the session's
  and the poller's outcomes do not overwrite each other; outcomes `merged`,
  `idle`, `waiting`, `failed`; pushed only when the outcome or the reason
  changes, with no daily refresh.
- The poll releases only its own leases, never `-stale`: that would free a
  running scheduled session's host leases. The other way round, a scheduled
  session holds the poller's lock from its stale release through its
  merges, waiting for a running poll (up to 10 minutes, then it stops and
  names the lock): a live poll's merge lease is never released as stale,
  and a dead poll's still is.
- No clone reset: wf fetches the clones it reads; the poller's checkout
  needs the clones `install check` names.
- `install-merge` checks no claude and no free disk, and refuses a checkout
  the other task runs from; `install` refuses the poller's checkout likewise.
