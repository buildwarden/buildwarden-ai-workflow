# Relay releases carry the Hyper-V disk

## What and why

Hyper-V boots only from a disk, and no relay release has one. minimal-vm-hyperv built it and
left its release to this item (its q3). The hyperv driver's move, hyperv-relay-vm, waits for it.
Briefs: https://claude.ai/artifact/9SWkcDfNHh3KNS8Zg4RDtx.

## Decided by Jeff

- 2026-12-25 (card): "Approve both, at priority 4", this brief and hyperv-relay-vm's.

## For the designer

- What the disk is: items/done/minimal-vm-hyperv.design.md. `appliance build` and `check`
  `-platform hyperv` exist; the disk is x86_64 only, at `target/appliance/x86_64-hyperv/`.
- linux-vm/v1's "Outside this document" gives the rule that makes this a shape of its own.
  Its boot channel is the relay seed: a CD labelled WARDENRELAY with `warden-relay.conf`.
- `manifest.json` gives a licence and source offer for the kernel only. The stub, Alpine's
  `systemd-efistub`, needs its own (minimal-vm-hyperv, f7).
- The kit names a downloaded file by its role, and Hyper-V wants a `.vhdx` extension: the
  role's name and the driver's handling of it meet here.
- docs/running.md says that no release carries the variant: it changes with this.
- relay-shape-oci-image and relay-simplify change release.yml and the specs too: whichever
  merges later takes the trunk in.
- The relay pins a specs tag, which Jeff makes, as he does the relay's release tag.
