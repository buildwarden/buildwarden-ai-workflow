# The minimal Linux VM as a release shape

## What and why

M6 has the qemu, firecracker and hyperv drivers fetch the relay's image from a
release. A release can carry a shape only once the shape is specified.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: qemu, firecracker and hyperv go straight to the released image at M6;
  container and vz use the binary and can go first.
- 2026-12-23: one image per architecture, built once on Linux and tested on each
  platform; a platform's own variant only where the common one cannot serve.
- 2026-12-23: priority 4, since the vz driver now takes the image too and waits for it (vz-relay-vm).
- 2026-12-24 (q1): the release links the kernel's source and makes a written offer of it for
  three years; no source file is published. BuildWarden's core will not be a commercial
  product. He is asking other maintainers and a lawyer, so the wording may change.
- 2026-12-24: the VM images may get a repository of their own later (relay-vm-image-repository),
  not as part of this work.
- 2026-12-24 (q2, on a card): the document allows only machines that can power off (ACPI S5, or
  PSCI 0.2 or later); firecracker's rule for a reset is its own item's to add. A failed
  announcement does not stop a boot. This takes one new tag of `relay-shape-linux-vm`.

## Decided without Jeff

- The shape is `linux-vm/v1`, in `relay-shape-linux-vm/v1.md`, with the prefix `LINUXVM`:
  FORM-15 sets the directory name, and the shape is named after it.
- One shape serves qemu and vz, with relay-minimal-vm's files as they are. Firecracker's
  unpacked kernel and Hyper-V's disk are their own items' to add: as a role of this
  shape if they boot on its command line, or as a shape of their own if not.
- Roles: `kernel` and `initramfs` are required, and `contents` (the build's
  `manifest.json`) is optional and never read by a launcher. The release's files are
  flat, `linux-vm_<arch>_<role>`, because GitHub release assets cannot hold a `/`.
- The boot channel is the appliance's command line, unchanged. Its `warden.` words are
  RELAY-08's pre-claim values. The image fixes the mode, `eth0` and port 8301, and every
  other word belongs to the kernel and is the launcher's.
- The launcher must give a virtio entropy device and the wall-clock time at boot. The NICs
  are virtio over PCI. Another transport is added once a hypervisor's item shows the image
  booting on it.
- The entry states `memory_mib: 512`, the memory every relay target boots the image with
  today. The release's tests boot it with that value.
- `release manifest` refuses an image whose `sbin/relay` is not the binary beside it, so
  the image runs the binary the release describes.
- The release runs every pinned suite against the image it publishes, not the smoke set.
  This takes longer on the emulated arm64 runner.
- The shape's suite checks every entry statically, and boots the one for the harness's
  own architecture: a claim with a `build_link` succeeds, and a boot with no token powers
  off without serving.
- CI's `images` job assembles an operator's release from its own builds and runs
  `release check` on it, which covers the brief's second use case.
- Images are not made reproducible. The binaries hold the builder's cargo path, so
  making them identical would change the released binary's build, and that is not free.
- The offer is in the release notes and in `contents`, so a mirror's copy keeps it. Requests
  come as issues in buildwarden-relay. The releaser keeps a copy of the source files for the
  three years, since the offer must hold when a link does not.
- The links to Alpine's recipe are to Alpine's own GitHub mirror (alpinelinux/aports) at the
  release's tag: `appliance update` reads the recipe there too. The upstream files are kernel.org's.
- `pins.toml` also names the kernel's version. The design's check of a source pin against the
  Alpine release is made by `appliance build`, against the kernel in the pinned tarball: nothing
  in the pins alone says which kernel a release has. `check-pins --online` (weekly in CI)
  downloads the source files and checks them.
- `release manifest` also refuses a `contents` file that does not describe the kernel and
  initramfs beside it. A `contents` file may be left out, as the shape allows.
- `check-pins` holds the parity and throughput drivers to the harness of the relay's own five
  suites, no longer also to that of the two suites of a release. Otherwise a change to the harness
  for a release would need every specification tagged and re-pinned in the relay.
- q2's rule is a new requirement of the launcher, LINUXVM-25. It also covers the launcher's
  command line, which must not take the power-off away, as `acpi=off` does. A rule for a
  machine with no power-off is named as a compatible later addition.
- The no-token case now requires the kernel's line `reboot: Power down`, since qemu ends the
  same way on a reset (f7). The change is in the suite alone and needs no harness tag.
- The harness's release attachment boots the VM, so the harness changed, and by the specs
  repository's rule every specification there names its next development tag.

## Merge order

1. buildwarden-specs#25: merged, and Jeff pushed `conformance/v0.3.0-dev.6` and
   `relay-shape-linux-vm/v0.1.0-dev.1`. The other specifications need no new tag for this item.
2. buildwarden-specs#27, q2's correction. Then Jeff's tag `relay-shape-linux-vm/v0.1.0-dev.2`.
   buildwarden-specs#26, another item's, moves the same module to a new harness: when it merges
   before that tag, `conformance/v0.3.0-dev.7` is needed first.
3. buildwarden-relay#24, whose pin names #27's head commit until that tag exists. Moving the
   pin to the tag empties `INTERIM`; until then no relay release can be tagged. #24 stays a
   draft until then.
