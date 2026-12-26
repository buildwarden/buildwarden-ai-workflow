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
