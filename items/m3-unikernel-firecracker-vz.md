# M3 part 2: the unikernel on firecracker and vz

## What and why

The unikernel of m3-relay-unikernel is to run on firecracker and vz too, and
the conformance harness can launch neither.

## Decided by Jeff

- 2026-12-21: split from m3-relay-unikernel, and after it.
- 2026-12-21: throughput is recorded for comparison, with no hard bar.
- 2026-12-21: no driver changes; the claim stays on TCP.

## Decided without Jeff

- vz needs no fork commit: the carried loader has its boot target, and the
  aarch64 kernel gains Hermit's own `virtio-console` feature, since vz has no
  serial port. qemu's console does not change.
- The vz launcher is one small Swift program, `vzrun`, that the harness starts
  as it starts qemu. The harness itself stays free of cgo and signing. The
  program is built and signed ad hoc on the Mac, by `conformance build`.
- Both NICs of the vz guest are socket pairs to the harness, as qemu's are on
  the Mac: no root, no NAT and no Local Network permission.
- The Mac gets a throughput table of its own: the unikernel on vz, on qemu, and
  the Rust relay in host mode. Mac and Linux numbers compare only as ratios to
  host mode, never as MiB/s. `cargo xtask bench` therefore runs on the Mac too.
