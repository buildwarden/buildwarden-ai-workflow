# Relay releases carry the Hyper-V disk

## What and why

Hyper-V boots only from a disk, and no relay release has one. minimal-vm-hyperv built it and
left its release to this item (its q3). The hyperv driver's move, hyperv-relay-vm, waits for it.
Briefs: https://claude.ai/artifact/9SWkcDfNHh3KNS8Zg4RDtx.

## Decided by Jeff

- 2026-12-25 (card): "Approve both, at priority 4", this brief and hyperv-relay-vm's.
- Design review, 2026-12-25 (card): "Approve" (seam, security, surface).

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

## Decided without Jeff

- The shape is `hyperv-vm/v1` (`relay-shape-hyperv-vm`, prefix `HYPERVVM`): it needs Hyper-V's
  own devices and boots nowhere else. `linux-vm/v1` and `relay-release-forms` are unchanged.
- Its roles are `disk`, required, the kit's provisional role for one boot disk, and
  `contents`, optional; `amd64` alone. The document notes that a launcher names its copy
  `.vhdx`, since Hyper-V opens a disk by its extension; the driver's handling is its own.
- The document holds the disk to what a launcher relies on (a fixed VHDX, GPT, an ESP with
  `\EFI\BOOT\BOOTX64.EFI` a PE32+ x86-64 application, Secure Boot off, the release's relay in
  it), not to the UKI, which is this release's own form.
- The boot channel is the driver's relay seed as `relayseed.go` writes it, and the image's
  requirements are `linux-vm/v1`'s, restated so that the document stands alone.
- The suite checks files and the disk read back, and boots nothing: no harness host has
  Hyper-V, and under qemu the image stops at its first VMBus module.
- The release carries the disk and its contents only (`hyperv-vm_amd64_disk.vhdx`,
  `hyperv-vm_amd64_contents.json`), not the UKI or the variant's initramfs.
- The disk is built in the amd64 build leg after the common files are copied, and tied to
  the tested binary by digest: `release manifest` refuses another relay or another disk.
- The stub's offer is a template of its own, `appliance/stub-source-offer.txt`, with its
  upstream files pinned as `efistub_source`; the build refuses a stub whose `.PKGINFO` origin
  or licence is not the one the text states.
- `memory_mib` is 512, the memory every test boots it with.
