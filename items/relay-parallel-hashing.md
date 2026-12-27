# Hash a payload in parallel in the relay

## What and why

The relay runs its four ledger hashes one after another, so one connection cannot pass one
core's hashing speed. Hashing in parallel when CPUs are spare lifts that. The Go relay does not
hash in parallel either; its parallel hasher is used only by its own benchmark.

Spike: `evidence/research/relay-parallel-hashing-20261227.md`.

## Decided by Jeff

- 2026-12-27: file it as a scoped item, and spike it on one CPU and on several.
- 2026-12-27: md5 stays in the default hashes.

## Decided without Jeff

- Priority 32, after the two other items of that day, and held until the program ends.
- The brief's approach is the spike's best variant; he has not yet seen it as a brief.
- Left to the design: the size at which a body fans out (256 KiB in the spike) and how the spare
  CPUs are counted (half of them in the spike).
