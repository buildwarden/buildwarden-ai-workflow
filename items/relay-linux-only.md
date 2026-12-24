## What and why

The relay becomes Linux only: its releases need no GitHub Mac runner, and the Mac binary, which no driver will use, goes with its code, tests and documents. The conformance tooling still runs on a Mac, to test the Linux-built image there.

## Decided by Jeff

- 2026-12-23, in his words: the relay is to be "linux only + minimal linux VMs for both architectures and remove mac support", ahead of the drivers' move to it.
- 2026-12-23, on a card: the brief is approved, with the Mac CI job removed first (relay-ci-no-mac) and the rest after relay PR 17.

## Decided without Jeff

- A Mac can still run `appliance build` and `unikernel build`: they build Linux and Hermit images, not a relay for the Mac. The brief's "without building a relay there" is read as the Mac's own binary.
- `conformance build` builds the relay only where a target of the system runs its binary, so a Mac builds the suites alone. `conformance run` with no `-target` then fails on a Mac and says how to name one.
- Off Linux the relay reads its launch values before it refuses to run, as on Windows today.
- `deny.toml` still checks the crates for a Mac, since xtask is built there.
- `conformance build` on Windows, which has no target, now builds the suites and says that it builds no relay; it was refused before. It follows from the design's rule.
- The relay's internal check that a mode has its own kind of build link, which no launch can reach, no longer says "on this system".

## For the design

- From the thread that built relay-minimal-vm: keep the Mac target `relay-appliance-aarch64-frames`. It is the only place where the arm64 image runs all five suites on real hardware until minimal-vm-vz.
- `cargo check -p xtask --target aarch64-apple-darwin` passed from Linux on 2026-12-23, so the guard is workable.
