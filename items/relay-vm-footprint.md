# The relay VM's memory and CPUs, for every VM driver

## What and why

One shape for the settings that the qemu, vz, hyperv and firecracker moves to the Rust relay reuse,
so that each does not invent its own. It holds the kit change that qemu-relay-vm's q1.1 and
vz-relay-vm's q1.1 ask for.

## Decided by Jeff

- 2026-12-25, in words: "For the relay vm's memory and vcpu footprint, let's have it be configurable
  with sane defaults and minimum floors". Read as every driver that runs the relay in a VM.

## Decided without Jeff

For his design review; each is easily changed.

- The release's `memory_mib` is both the default and the floor.
- The CPU floor is 1. The defaults are 2, and 4 for vz, as its approved brief has.
- The names `relay_memory_mb` and `relay_cpus`, after `[vm] memory_mb` and `cpus`.

## For the designer

- 512 MiB is what every test boots the image with, not a measured minimum. The amd64 image also booted
  and opened its claim port in 256 MiB under Firecracker; no build was run at that size. LINUXVM-11
  makes the stated figure a MUST, so a lower floor needs a relay release that states it.
- firecracker gives today's Go relay 256 MiB, so its move doubles its relay's memory.
- Measured, HTTPS MiB/s at 1, 2 and 4 CPUs. qemu, i7-13700KF: 8 connections 186, 364, 424; 32
  connections 184, 360, 377; small requests a second 3685, 3591, 3194
  (evidence/relay-throughput-tuning/notes-2026-12-23.md). vz, 8 connections at 1 and 4: 257, 718; 2
  was not measured (vz-relay-vm.md).
- Settle: a value the host cannot give (more CPUs than it has, or a vz or Firecracker limit); a
  default above the host's CPU count; whether 0 means unset as in `[vm] cpus`, or is below the floor
  (the brief reads it as below); whether the Hyper-V disk's entry states `memory_mib` as the
  linux-vm shape's does; flags or variables, which the brief does not ask for.
- The contract change touches DRV-72 and DRV-C15, the kit's readers of common keys, `warden doctor`'s
  list, the driver suite and its fake driver.
- A driver lists the keys only once it honours them, so the moves adopt them with their kit pin.
