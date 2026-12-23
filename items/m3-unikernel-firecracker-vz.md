# M3 part 2: the unikernel on firecracker and vz

## What and why

The unikernel of m3-relay-unikernel is to run on firecracker and vz too, and
the conformance harness can launch neither.

## Decided by Jeff

- 2026-12-21: split from m3-relay-unikernel, and after it.
- 2026-12-21: throughput is recorded for comparison, with no hard bar.
- 2026-12-21: no driver changes; the claim stays on TCP.
- 2026-12-23 (q1): firecracker runs the unikernel on its default devices, MMIO,
  and Hermit is fixed for them: the kernel fork gets the MMIO changes and KVM's
  clock, the loader fork upstream's fix, and firecracker an image of its own. He
  makes the tags v0.13.2-bw.4 and v0.5.7-bw.2 once linux-kvm has passed.
- 2026-12-23: on hold until the prototype of a minimal Linux image for the
  relay reports, since that route would not use these Hermit changes. The
  design is finished and has not had his review. The trial patches and the
  test rig are in the project's files, patches/unikernel-firecracker/.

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
- On x86_64 the kernel does not start without a date: KVM's clock, then the
  RTC, then it stops and says so. Upstream would start in 1970. The qemu image
  under KVM reads KVM's clock too, since both are built from one kernel source.
- One small kernel commit more than q1 names: `pci=off`, which firecracker adds
  to every command line, no longer prints an error.
- firecracker is pinned at v1.17.0, the oldest our driver takes, fetched by hash
  by `conformance build`, so a run does not depend on the machine's own.
- firecracker's log goes to standard error, apart from the guest's console, and
  the claim token into a file that only root reads, not on a command line.
- `conformance run -smoke` on x86_64 boots firecracker too, so CI does at each
  PR. It therefore needs `/dev/kvm`, where it fell back to emulation before.
- firecracker reports status 1 whenever the guest ends itself; the relay's own
  status is on the console alone. That is firecracker's, and is documented.

## Merge order

1. buildwarden-specs (the harness's two launchers), with a merge commit.
2. buildwarden-relay, whose pins name that change's head commit.

The Hermit forks' commits are pushed before either; Jeff tags them after
linux-kvm has passed.
