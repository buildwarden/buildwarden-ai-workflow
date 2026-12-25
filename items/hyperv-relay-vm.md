# The hyperv driver moves to the released relay disk

## What and why

The hyperv driver's M6 adoption, with the build VM's clock fix in the same change. It takes the
place of the idea hyperv-build-vm-clock.
Briefs: https://claude.ai/artifact/9SWkcDfNHh3KNS8Zg4RDtx.

## Decided by Jeff

- 2026-12-23: hyperv goes straight to the released image.
- 2026-12-24 (card): the driver corrects the build VM's clock when the build starts.
- 2026-12-25 (card): "Approve both, at priority 4", this brief and relay-release-hyperv-disk's.

## For the designer

- The relay VM's size comes from `relay_memory_mb` and `relay_cpus` (relay-vm-footprint, Jeff
  2026-12-25), with its
  default CPUs (4, or half the host's rounded up, whichever is lower); this driver lists and honours both keys.
- It is after relay-ecdsa-ca-windows-curl, which gives the relay's authority an RSA key
  (Jeff, 2026-12-25). The `--write-out` build here is that item's check on Windows.
- The build also needs a relay release that carries the disk, which Jeff tags once both
  items it is after have merged.
- The clock: evidence/minimal-vm-hyperv/guest-clock.patch, and the two tests it changes,
  TestStageSeedDir and TestStageSeedDirConfiguredLink. It subtracts the host's offset. It
  assumes a guest in UTC, which `image prepare` sets; a disk given with `--image` may not be.
- The kit: v0.7.0-dev.7 leaves `upstream_ca_certs` out of the claim, which the Rust relay
  refuses; 84a205622f79 works (the round's evidence has the diff).
- The seed CD the driver writes (relayseed.go) is unchanged for the new disk.
- relaysource.Get names files by role, without `.vhdx`, and does not return `memory_mib`
  (qemu-relay-vm's q1 asks about the latter).
- `tools/build-link` expects today's reach through the relay; the Rust relay answers 502 for
  private, loopback and metadata addresses.
- Figures to compare with: evidence/minimal-vm-hyperv/windows-hyperv-a597e4e0d6f8.md.

## Decided without Jeff

- The default source is the first relay pre-release with a `hyperv-vm/v1` entry, which Jeff tags
  at or after 040b345 (it also has the RSA authority); the kit pin moves to his first kit tag at or
  after 88824a2, since `module-check.sh` takes only a tag. Both tags come before the build.
- `relay_shapes` accepts `hyperv-vm/v1` alone: Hyper-V boots only a disk, and the driver no longer
  builds one.
- The tests of the driver's own disk (its recipe, stamps and doctor rows) go with it: the brief
  removes that behaviour.
- `Get`'s copy is renamed to `relay-disk.vhdx` in the work directory, and the relay VM boots a
  differencing disk over it, as today: Hyper-V opens a disk by its extension, and the cache is
  never handed to Hyper-V.
- The relay VM's Time Synchronization is turned on and read back (HYPERVVM-10), and
  `relayVMScript`'s own 512 MiB and 2 CPUs go.
- The relay VM's limits: the host's physical memory and logical processors; memory that is not a
  multiple of 2 MiB is refused, since Hyper-V takes only that, the release's figure included.
- The relay's console is kept as `relay.log`, the token replaced, and a relay VM read off before
  its claim is reported with `exited` (DRV-48); a panic that halts the VM ends at the claim's
  deadline.
- The clock line corrects by the guest's offset minus the host's, which is the tested patch's for
  the prepared (UTC) image and right for an `--image` disk in another zone too.
- doctor's `Relay boot disk` row becomes a `Relay` row: the keys, the source and the size known
  without the release.
- build-link's relay-side lines are judged: refused addresses must answer 502 in the ledger; a
  public host address is expected carried and recorded.
- A host's own public address is documented as reached and not refused, as Jeff chose for qemu
  (qemu-relay-vm, q1.2): this departs from the brief's use case on such hosts, raised for his
  review.
