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

- It is after relay-ecdsa-ca-windows-curl, whose remedy Jeff has not chosen yet (asked
  2026-12-25). If his choice is only to document the failure, the brief's `--write-out` build
  is his to change.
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
