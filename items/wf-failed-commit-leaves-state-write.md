# wf-failed-commit-leaves-state-write

## What and why

A wf command whose state commit failed (wf apply, on an index.lock held by a
concurrent git process) said nothing was changed but left its write: discard
undid it with git reset and git checkout, which need the same lock, and
ignored their errors, so the rerun read the write as done and refused. Now
each path is restored from HEAD without the index (its blob written back, or
the file removed where HEAD has none), unstaging is a best effort, and
"nothing is changed" is said only when git status shows it true; otherwise
the error names what is left and the commands that clear it.

## Decided without Jeff

- A restored file is written with mode 0644, as every state file has; the
  restore reads HEAD with git cat-file HEAD:<path>, which needs no index.
- What is left is judged by git status with --no-optional-locks, so the
  check itself takes no index lock.
