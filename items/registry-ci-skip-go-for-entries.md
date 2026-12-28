# The registry's go CI job is skipped when a pull request changes only entries

## What and why

CI's `go` job tests the registry's tool, not its entries, yet it ran on a pull request that only adds
entries. It is now skipped when every file a pull request changes is under `drivers/`, and runs in
every other case.

## Decided by Jeff

- The job is skipped as long as it checks no entry's validity and makes no aggregate. It does neither:
  the `registry` job does both, and always runs.

## Decided without Jeff

- A new job, `changes`, compares the pull request with its merge base and gives an answer only when
  nothing outside `drivers/` changed. No file name leaves git, so none reaches the shell. A file moved
  into or out of `drivers/` counts as a change outside it.
- When git cannot compare, `go` runs, CI can still be green and git's error is in the job's log. When
  the `changes` job itself fails (its checkout, say), `go` runs and `ci-ok` is red.
- A push to a trunk always runs `go`: the brief skips it for pull requests only.
- A test takes the step's script from `ci.yml` and runs it, as is done for `publish.yml`: a wrong skip
  would let a change to the tool merge untested and green.
- Not seen on GitHub before the merge: the skip itself, and `go` on a push. The next pull request with
  only entries, and the push that merges this one, show them.
