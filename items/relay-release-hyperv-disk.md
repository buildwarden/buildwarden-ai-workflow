# Relay releases carry the Hyper-V disk

## What and why

Hyper-V boots only from a disk, and no relay release has one. minimal-vm-hyperv built it and
left its release to this item (its q3). The hyperv driver's move, hyperv-relay-vm, waits for it.
Briefs: https://claude.ai/artifact/9SWkcDfNHh3KNS8Zg4RDtx.

## Decided by Jeff

- 2026-12-25 (card): "Approve both, at priority 4", this brief and hyperv-relay-vm's.
- Design review, 2026-12-25 (card): "Approve" (seam, security, surface).
- 2026-12-25 (q1, card): "The exact version the package names": the stub's offer links Alpine's
  recipe at the commit the pinned package's own metadata names, not at the release's tag, so
  that a rebuild between Alpine's releases never stops a relay release (f1).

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
- The document also requires that the disk's VHDX have no log to replay (HYPERVVM-3), since
  the file is shipped as built, and that the seed be the VM's only DVD drive (HYPERVVM-9),
  since the image reads the first CD it finds.
- The build and `appliance update` refuse a stub whose package names no whole commit of its
  recipe, and `update` one whose recipe at that commit is of another version: the offer would
  not link that stub's source.
- The stub's offer says the package is from Alpine's branch (`3.25`), not the point release,
  since a rebuild is newer than that; the kernel's still names the release and its tag.
- The commit is read at build from the pinned package, and is no new key of `pins.toml` or
  `manifest.json`; CONTRIBUTING.md's commands to keep the source read it from the offer's link.
- HYPERVVM-12 requires Joliet, with the file's exact name, and the label in the primary volume
  descriptor (f2): both as the hyperv driver writes the seed and the image reads it.
- `check-pins --online` downloads and checks the stub's source too, and CI's operator release
  has the Hyper-V disk on x86_64, so that a pull request runs the new suite on a real disk.
- The harness's own comments in buildwarden-specs still count eight specifications: a change
  under `conformance/` would need a new harness tag and every pin moved.

## Merge order

1. buildwarden-specs#29.
2. Jeff pushes `conformance/v0.3.0-dev.8` and `relay-shape-hyperv-vm/v0.1.0-dev.1`, both on
   #29's merge commit: the module requires that harness, which specs#28 moved and did not tag.
   #28's other tags go on the same commit.
3. buildwarden-relay#29, kept a draft (not published) until its last commit moves `conformance/relay-shape-hyperv-vm` from
   the specs branch's commit to that tag and empties `INTERIM`.
4. Jeff tags a relay pre-release, which hyperv-relay-vm adopts.
