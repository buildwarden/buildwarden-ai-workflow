## What and why

The relay becomes Linux only: its releases need no GitHub Mac runner, and the Mac binary, which no driver will use, goes with its code, tests and documents. The conformance tooling still runs on a Mac, to test the Linux-built image there.

## Decided by Jeff

- 2026-12-23, in his words: the relay is to be "linux only + minimal linux VMs for both architectures and remove mac support", ahead of the drivers' move to it.
- 2026-12-23, on a card: the brief is approved, with the Mac CI job removed first (relay-ci-no-mac) and the rest after relay PR 17.
