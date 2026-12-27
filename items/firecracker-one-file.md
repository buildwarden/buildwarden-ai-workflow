# The firecracker driver is one file

## What and why

The registry installs one executable per driver, so each driver must work with nothing beside it.
This is the firecracker driver's part of kit-lookups-outside-warden-tree, after qemu's: it embeds
warden-io and the kernel, initramfs and link-channel stamp of its build VM, and looks nowhere else.
Brief: https://claude.ai/artifact/PGjjeRVVgfHdGNNJbWibGL.

**Size**: from 13.0 MB to 64.8 MB, as CI's `make build` made it. Embedded are 51.8 MB: the kernel
44.8, warden-io 6.3, the initramfs 0.6.

## Decided by Jeff

- 2026-12-26 (card): the brief.
- 2026-12-27 (card, design review): approved: the driver embeds its guest files and refuses to run
  without them.

## Decided without Jeff

What the approved design of kit-lookups-outside-warden-tree decided for qemu is done the same way
here: the `guestfiles` build tag and package, `make build` making the files itself, one refusal in
the same words for a driver without them, copies in the build's work directory and none in the layer
cache, and the test that no file names a lookup of the kit's. Its own:

- The kernel serves every build, not only direct boot, so `warden inspect --verify-disks` shows it as
  `[missing]` after a disk-image build too, unless that ran with `--keep-vms`. That is no failure,
  and the guide says so.
- The kernel is embedded uncompressed, as Firecracker boots it and as qemu's files are embedded as
  they are. Unlike qemu's it would compress well; packing it would make the driver smaller and add an
  unpacking to each build.
- `make build` now compiles the guest kernel: about eight minutes on CI's four CPUs the first time,
  then only a link. It needs what `make assets` needed, and an x86-64 Linux host, which the kernel's
  script now says itself on another.
- CI compiles the kernel once: the contract's static tier moved from its own job into `build`.
  Nothing it checks changed.
- `build-kernel.sh` writes the resolved config into its `output/`, not over the tracked
  `kernel.config`, which every `make build` would else change by the host's gcc.
- A driver without its guest files refuses a build before it looks at KVM or Firecracker. `doctor`
  still prints all its lines, and its line `boot assets` is now `guest files`.
- `TestAssetsBesideTheDriver` went with the lookup it tested. What it protected, a refusal with its
  fix when the files or a current stamp are missing, is tested on the embedded files.
- The kit pin is buildwarden's trunk at 529d25b2.

## Not run by the builder

The builder's session cannot reach cdn.kernel.org, so it built no kernel: `make build` and
`make test-assets` with the real one ran in CI alone. No KVM host has booted a build yet.

`linux-kvm` owes the whole suite of AGENTS.md. New is case 11, "One file", with the brief's check:

- the driver alone in an empty directory, with no source tree and no `go`: `doctor`, a direct-boot
  build and an Ubuntu 24.04 build pass, with the digests of the embedded files in their records;
- the same with junk files of the old names beside it;
- `warden image verify` then names no build's work directory;
- a plain `go build` driver is refused by a build and fails `doctor`.

Cases 5 and 10 now take the old driver's files from `internal/firecracker/guestfiles/`.

## For the release workflows' item

The driver file now contains a Linux 6.1.191 kernel and Alpine's busybox, both GPL-2.0. Whoever
publishes it owes their licence texts and corresponding source, for the versions the scripts in
`tools/firecracker-vm` pin. CI keeps no artifact.
