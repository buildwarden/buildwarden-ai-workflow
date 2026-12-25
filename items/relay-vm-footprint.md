# The relay VM's memory and CPUs, for every VM driver

## What and why

One shape for the settings that the qemu, vz, hyperv and firecracker moves to the Rust relay reuse,
so that each does not invent its own. It holds the kit change that qemu-relay-vm's q1.1 and
vz-relay-vm's q1.1 ask for.

## Decided by Jeff

- 2026-12-25, in words: "For the relay vm's memory and vcpu footprint, let's have it be configurable
  with sane defaults and minimum floors". Read as every driver that runs the relay in a VM.
- 2026-12-25, in words: "I might state that the default on cpus maybe should be 4 or half the detected
  CPUs rounded up, whichever is lower". Read as one rule for every VM driver, vz included, in place
  of the fixed 2 and 4.

## Decided without Jeff

For his design review; each is easily changed.

- The release's `memory_mib` is both the default and the floor.
- The CPU floor is 1.
- The host's "detected CPUs" are the logical processors its system reports to the driver's process
  (Go's `runtime.NumCPU`): on Linux those its affinity mask allows, on macOS `hw.ncpu`, on Windows
  those of its affinity mask. Where they cannot be counted the count is 1, so the default is 1.
- The names `relay_memory_mb` and `relay_cpus`, after `[vm] memory_mb` and `cpus`.
- 0 and negative values are below the floor and refused; unset is the key's absence (the brief).
- A size the host or the hypervisor cannot give is refused, a default included, never
  lowered. The kit's check takes the limits from the driver; each adopting item sets its own.
- A release that states no memory for the entry that runs gives no default: `relay_memory_mb` must
  be set. Both VM shapes require the figure, `hyperv-vm/v1` included.
- The kit reads `memory_mib` the same way in every shape and in a binary's entry, and refuses a
  malformed one only in the entry it runs.
- No flag and no variable.
- The release's floor is checked in the build, after the release was read; `doctor` checks only what
  needs no download.
- The suite holds a driver to listing both keys or neither: it cannot see where a relay runs.

In the build:

- The design says the kit already refuses a string for a whole number. It did not: it took a quoted
  number in the file (`relay_cpus = "4"`) as the number, as it does a flag's text. It now refuses one
  for every integer key. No driver has had such a key.
- The design ignores a malformed `memory_mib` in an entry that does not run. That holds for shapes. In a
  binary's entry the manifest's own schema (relay-release-forms) types it, so the whole manifest is
  refused, as before this change.
- A `memory_mib` that is whole but over 2147483647 is refused as one that "cannot be read", as a file's
  size too long to read is: the design's message would be untrue of it.
- The driver contract's schema does not change, since it already takes the keys' names and type. Tier 1
  wants the two files changed together, so the commit carries a `Tier1-Allow` trailer saying why, as
  DRV-79 to DRV-84 did.
- The suite's file of keys a driver does not list now gives each a value of the wrong type for that key:
  its `5` was a right value for an integer key, and would not have shown that one was read.

## For the adopting items

- 512 MiB is what every test boots the image with, not a measured minimum. The amd64 image also booted
  and opened its claim port in 256 MiB under Firecracker; no build was run at that size. LINUXVM-11
  makes the stated figure a MUST, so a lower floor needs a relay release that states it.
- firecracker gives today's Go relay 256 MiB, so its move doubles its relay's memory.
- Measured, HTTPS MiB/s at 1, 2 and 4 CPUs. qemu, i7-13700KF: 8 connections 186, 364, 424; 32
  connections 184, 360, 377; small requests a second 3685, 3591, 3194
  (evidence/relay-throughput-tuning/notes-2026-12-23.md). vz, 8 connections at 1 and 4: 257, 718; 2
  was not measured (vz-relay-vm.md).
- The CPU default is the kit's: a driver passes none. On a host with 1 or 2 CPUs it is 1, where
  qemu, hyperv and firecracker give 2 today; qemu-relay-vm's Linux machine has 2, so its native
  cases run the relay with 1 unless they set the key. By the qemu figures above, 1 CPU has about
  half the HTTPS throughput of 2.
- A driver lists the keys only once it honours them, with a kit pin that has this change; an older
  warden refuses its `describe`.
