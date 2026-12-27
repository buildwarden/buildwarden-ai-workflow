# Hash a payload in parallel in the relay

## What and why

The relay runs its four ledger hashes one after another, so one connection cannot pass one
core's hashing speed. Hashing in parallel when CPUs are spare lifts that. The Go relay does not
hash in parallel either; its parallel hasher is used only by its own benchmark.

Spike: `evidence/research/relay-parallel-hashing-20261227.md`.

## Decided by Jeff

- 2026-12-27: file it as a scoped item, and spike it on one CPU and on several.
- 2026-12-27: md5 stays in the default hashes.
- 2026-12-27: a fix, with no design phase, since the patch is small and no specification
  changes. It is built after the other fixes and after the move to aws-lc-rs.

## Decided without Jeff

- Priority 9, behind the fixes at 3 to 8.
- The shape is the spike's capped variant: a body fans out past 256 KiB, for as many bodies at
  once as half the relay's CPUs.
- One new unit test: the existing ones hash only bodies too small to fan out, so nothing would
  notice a wrong hash on a large one. It compares a large body's hash block with the
  sequential one's.
