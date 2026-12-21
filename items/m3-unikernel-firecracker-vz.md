# M3 part 2: the unikernel on firecracker and vz

## What and why

The unikernel of m3-relay-unikernel is to run on firecracker and vz too, and
the conformance harness can launch neither.

## Decided by Jeff

- 2026-12-21: split from m3-relay-unikernel, and after it.
- 2026-12-21: throughput is recorded for comparison, with no hard bar.
- 2026-12-21: no driver changes; the claim stays on TCP.
