# M3 part 1: the relay's frame path and host mode

## What and why

The Rust relay runs only on the kernel path. Host mode (Ethernet frames from a
file descriptor, the relay's own TCP/IP stack on smoltcp) is what vz needs to
adopt the Rust relay in M6, and the frame stack is what the Hermit unikernel
(M3 part 2) reuses. Linux and macOS; not Windows.

## Decided by Jeff

- 2026-12-19: M3 is split in two; this is part 1, part 2 (the unikernel on
  qemu, firecracker and vz, with throughput) is scoped once this works.
- 2026-12-19: Linux stays in, though no Linux driver needs host mode: it is
  near-free and the cheap test of the frame path.
- 2026-12-19: no host mode on Windows: no frame transport exists there, and the
  Hyper-V driver's relay VM does not need one.
- 2026-12-19: S4 is left out of the program: a non-TCP claim endpoint is scoped
  only when a supported driver needs it or a feature request is filed. The
  program design's S4 removal rides with M3 part 2.
- 2026-12-19: priority 5; buildwarden-specs added to the macbook's
  repositories so macos-vz can validate this item.
