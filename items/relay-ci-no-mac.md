## What and why

The relay's CI runs no job on a GitHub-hosted Mac runner, which is often never given and holds up every pull request. The relay is to be Linux only; the Mac binary, its code and its release job go in relay-linux-only.

## Decided by Jeff

- 2026-12-23, in his words: the relay is to be "linux only + minimal linux VMs for both architectures and remove mac support", ahead of the drivers' move to it.
- 2026-12-23, on a card: the brief is approved, with the Mac CI job removed first (relay-ci-no-mac) and the rest after relay PR 17.
