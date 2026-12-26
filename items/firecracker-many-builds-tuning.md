# Tune the firecracker driver for many builds at once

## What and why

Saved for scoping, to be done later (Jeff, 2026-12-26): "considering the firecracker driver from a
multi-build perspective (I.e. based on slot count, tuning and balancing capacity between relay and
guest vms)".

## Known so far

- Each busy slot has a relay VM (512 MiB and up to 4 CPUs by the shared defaults) and a build VM
  (4096 MiB and 4 CPUs). Setup makes 16 slots by default, 256 at most. Nothing relates these sizes
  to the slot count or to the host.
- 512 MiB is the size the relay image is tested with, not a measured minimum. The release's figure
  is the floor, so a lower one is a change to the relay release, for every VM driver.
- relay-throughput-tuning is the relay's own throughput. This is the host's capacity across builds.

## Known

- 2026-12-26, linux-amd64-tester1 (two CPUs), a one-line direct-boot build, mean of three: 6.56 s
  with the Go relay (2 CPUs, 256 MiB), 7.34 s with relay v1.0.0-dev.1 (1 CPU, 512 MiB, the shared
  defaults). Which of the two causes it was not tested. Evidence:
  `evidence/firecracker-relay-vm/linux-kvm-bfbcc0c9a769.md`.
