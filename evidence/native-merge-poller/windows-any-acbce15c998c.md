# native-merge-poller: windows-any at acbce15c998c

Machine windows-desktop (Windows 11 Pro 10.0.26300, Git Bash, Windows PowerShell 5.1.26100), attended session
windows-desktop.attended-20261209T180224Z, 2026-12-09. Branch feat/native-merge-poller at
acbce15c998ce45424b4e1e67ea749b58fbe7308, PR buildwarden/buildwarden-ai-workflow#20.

## Setup

Every poll resets its checkout to origin/main, and main has no merge mode yet, so the installed task cannot run the
branch before it merges. The pushed head was run as the task would run it, under Git Bash, from a dedicated checkout
whose origin is a local mirror of buildwarden-ai-workflow with refs/heads/main set to acbce15c (queue as on GitHub),
the nine product clones under .dev/checkouts, BW_STATE_DIR in a scratch directory. Before any poll, with views:
`dist/wf next -all -worker machine:windows-desktop/windows-desktop.probe` -> exit 3, no merge offered (no PR of
this machine's is ready), so no poll could merge anything on GitHub.

## Cases

Each poll: `BW_STATE_DIR=<scratch>/state native/native-tick.sh windows-desktop merge`.

| Case | Exit | Seen |
|---|---|---|
| 1. first poll | 0 | log: `go build -o dist/wf ./cmd/wf`, `idle: no merge owed`, `status: pushed idle`; one queue commit `windows-desktop: merge status idle` (machines/windows-desktop.merge.yaml) |
| 2. next poll (queue moved by its own status push) | 0 | log: `wf: built at acbce15c... already`, `idle: no merge owed`, `status: idle, unchanged since 2026-12-09T19:02:28Z; not pushed`; queue unchanged |
| 3. nothing changed | 0 | 222 ms, no output, no log, queue unchanged |
| 4. queue moved (an empty commit pushed to the mirror's queue) | 0 | woke, logged, `idle: no merge owed`, `not pushed` |
| 5. remote unreachable (mirror renamed) | 1 | logged `status: cannot fetch the queue branch` (not a quiet exit) |
| 6. poller lock held by a live pid | 0 | log: `skip: another native session holds <state>/merge/lock` |
| A. full poll, with the nine clones (views built) | 0 | 6296 ms, `idle: no merge owed`, `not pushed`, queue unchanged |
| B. nothing changed, with clones | 0 | 211 ms, no output, no log, queue unchanged |
| 7. installer parse under PowerShell 5.1 | - | `[Parser]::ParseFile`: 0 errors; ValidateSet has install-merge, uninstall-merge |
| 8. `install-windows.ps1 install-merge -Machine windows-desktop` on a checkout it must refuse | 1 | the check under 5.1 ran through wf native -check (In-Bash with Continue held), reported origin and missing clones as FAIL, `ok task 'BuildWarden native tick' runs from another checkout`, `Fix the problems above first.`; Get-ScheduledTask afterwards lists only `BuildWarden native tick` |

## Not run here

- A merge made by a poll, and a merge that waits for CI: no PR of this machine's was ready or waiting, and none can be
  made for a test without a real program-trunk merge. Covered by TestTickMerge (waits for CI, re-poll after an offered
  merge, the hourly re-claim) and TestMachineMerge; the bash Tick tests skip on Windows (fakes need a POSIX PATH).
- The installed task itself (install-merge registering and Task Scheduler running it every 5 minutes): only from a
  checkout of main, after the merge.
