# kit-lookups-outside-warden-tree: design

Refs: kit = buildwarden at `origin/program/componentization` (00d479da), driver =
buildwarden-driver-qemu at `origin/program/componentization`, pattern =
buildwarden-driver-hyperv's `internal/hyperv/executor` and its Makefile's `executor` target.

## Decisions

1. **The brief's approach, unchanged.** A driver embeds its guest files when it is built, as
   the Hyper-V driver does today, and the kit takes those files from the driver instead of
   searching for them. A driver built without its files says so and names the fix, and looks
   nowhere else. qemu embeds warden-io for Linux and Windows guests, and the kernel, initramfs
   and link-channel stamp of its direct-boot build VM.

**The kit (buildwarden)**

2. **The kit gains three ways to be handed bytes or a build's own file**, and no lookup:
   - `driver/linuxguest`: a second seed function that takes warden-io's bytes in place of the
     architecture. `Seed` becomes the lookup followed by a call to it, so the seed has one
     writer. The seed's `warden-io` has mode 0755 whatever wrote it.
   - `driver.LauncherStamp`: the stamp's content, for an asset the driver embeds, in place of
     its path. `Check`, `Report` and `Blocks` judge it by the same rules and with the same
     words; a message names the embedded stamp where it would name a path.
   - `driver.DiskChain`: a call that adds a boot file this build wrote. It is hashed on every
     build and never enters the layer cache. Why: the cache is keyed by path, so each
     direct-boot build would leave entries for files that are gone, and `warden image verify`
     would then report them missing and fail.
3. **The lookups stay as they are, for the frozen copies**: `driver.GuestBinary`,
   `driver.ModuleRoot`, `linuxguest.Seed`, `relayvm.Find` and `relaysource.Bundled` keep their
   signatures and behaviour. The comment of each says that it serves the frozen copies, goes
   with them, and is not for a driver in its own repository, which embeds its files. It is a
   plain comment, not Go's `Deprecated:` marker. Why: the firecracker and vz drivers call them
   until their own items, and the marker would fail their lint.
4. **Nothing more is added for the items that follow.** Firecracker's
   `relayvm.AppendFileCPIO` takes paths, which it can write in its work directory first. Each
   driver holds its own embedded files and its own refusal, as Hyper-V does. Why: the shared
   part would be a few lines, and what each embeds differs.

**The qemu driver**

5. **One package holds the guest files and nothing else finds them**: warden-io for Linux and
   for Windows, the build VM's kernel, its initramfs and the stamp, all for the architecture
   the driver is built for. They are embedded under one build tag, `guestfiles`. With the tag
   and a file absent, the Go build stops. Without the tag (`go build`, `go vet`, `make test`,
   `make lint`) the package has none, and its one accessor returns the refusal below. All five
   are there or none is.
6. **`make build` alone makes a working driver.** It runs `make assets` first, which now makes
   all five files, warden-io from the kit pin among them, and puts them in that package's
   directory, untracked, always rewritten and never reused from an earlier run; then it builds
   the driver with the tag. `dist/` no longer gets `warden-io-*` or `build-vm-*`. So
   `make build` needs `curl`, `cpio`, `gzip` and `tar`, and the network the first time.
   Why: a separate step that can be forgotten would build a driver that refuses every build.
7. **A driver without its guest files refuses every build and `doctor`, before any work
   directory or QEMU**, also a build that would need only one of them. It is the first check
   of `checkHost`. `describe`, `setup`, `image` commands and `reap` work without them, as they
   use none. Why: one rule, and the driver is not one to use.
8. **The kernel and initramfs are written into the build's work directory**, readable by the
   user alone, and QEMU boots those copies, as it does the relay's. They go when the work
   directory goes. No cache keeps them. Why: a cached copy would be one more place to look and
   to check, to save 15 MB of writing.
9. **The initramfs keeps the warden-io it has today**, so that program is in the driver twice.
   Appending it per build, as firecracker does, would save about 2.6 MB of 43; it is a change to
   how direct boot starts, which this item does not need.
10. **A test holds the driver to it**: no Go file of the repository but that test, other tests
    included, names a lookup of Decision 3. `SetModuleRootForTests` goes from the package's tests, which are
    given small stand-in bytes.

## How it works

buildwarden: Decisions 2 and 3, and the pages: `guide/drivers.md` (what a driver on the kit
does with its guest files, one or two sentences; qemu's Setup no longer names `make assets`),
`getting-started/installation.md` (the same for qemu) and `contributing/structure.md` (the
packages' lines). The pages on the frozen copies, and those on firecracker, do not change.
No specification changes: the contract does not say where a driver's own files come from, and
the registry's says already that a driver is one executable.

buildwarden-driver-qemu:

```
make assets (the host's architecture, or GOARCH's):
    warden-io linux/<arch>, windows/<arch>  <- the kit pin, -trimpath, stripped
    tools/build-vm/build-initramfs.sh       -> kernel, initramfs, link-channel stamp
    all five -> the guest-files package's directory
make build: make assets; the driver with -tags guestfiles; dist/warden from the pin

doctor, probe, run:
    no guest files -> refuse (Decision 7)
run, direct boot:
    the embedded stamp is this kit's channel, else refuse, as today
    kernel, initramfs -> <work dir>/build-vm-vmlinuz, build-vm-initramfs.cpio.gz
    describe them with the kit's new call (Decision 2); boot them
run, a Linux disk image:  the seed is written from the embedded Linux warden-io
run, a Windows image:     the seed is written from the embedded Windows warden-io
```

`tools/build-link` no longer asks for the two `dist/build-vm-*` files. The driver's guide,
installation page, README and AGENTS.md say `make build` where they say `make assets`, or both,
and that the driver is one file. `go.mod` moves to a kit commit that has Decision 2.

**Size**, from builds at this item's start; the driver is what a user downloads:

| | Before | Embedded | After |
|---|---|---|---|
| linux/amd64 | 15.1 MB | 28.3 MB: kernel 11.8, warden-io 6.3 and 6.5, initramfs 3.7 | about 43 MB |
| darwin/arm64 | 14.5 MB | 24.9 MB: kernel 9.7, warden-io 5.9 and 5.9, initramfs 3.4 | about 39 MB |

The files are embedded as they are, not compressed: the kernel and initramfs already are, and
packing the two warden-io files would save some 7 MB on disk and little in a compressed download.

**What the release workflows' item must meet**: the driver file now contains Alpine's
`linux-virt` kernel and modules and its busybox, all GPL-2.0. Whoever publishes the file owes
their licence texts and corresponding source, for the exact versions `build-initramfs.sh` pins.
Nothing is published here, and CI keeps no artifact.

**Merge order**: buildwarden, then buildwarden-driver-qemu. The kit is pinned by its commit; no
tag is needed.

## What a user sees

- **Installing**: `warden-driver-qemu` may be copied anywhere by itself. Before, five files had
  to be beside it.
- **A driver built without its files** (a plain `go build`), from a build and from `doctor`:
  - error: `this warden-driver-qemu was built without its guest files`
  - fix: `build it with 'make build' in buildwarden-driver-qemu, which embeds them`

  It replaces `qemu build VM boot assets (kernel + initramfs) not found` and its fix, and
  `warden-io-<os>-<arch> not found next to warden, ...`. `doctor`'s line `qemu direct-boot
  initramfs: not found` stands above it, as today. The exit codes are those of today's
  refusals.
- **A stamp of another channel**: the message of today, naming the embedded stamp in place of a
  path; its fix is `make build in buildwarden-driver-qemu`, in place of `make assets in ...`.
- **`warden inspect --verify-disks` after a direct-boot build** shows the kernel and initrd as
  `[missing]`, where it showed `[ok]` while the files in `dist/` were unchanged: the build's copies are
  gone, unless it was run with `--keep-vms`. That is no failure: inspect passes as before, and
  the ledger holds both digests as before. The driver's guide says so.
- **`warden image verify`** no longer lists the direct-boot files. After an upgrade, whoever
  deletes the old files from `dist/` sees each named `missing` once; the guide's "Upgrading"
  says so, and that `build-vm-*` and `warden-io-*` in `dist/` are no longer read.
- **`make build`** and `make assets` as Decision 6 says.

No flag, configuration key, exit code or `describe` field changes, and no output of `warden`
itself.

## Defaults and fallbacks

- Removed from the driver: looking beside itself, in the per-user cache, and in a source tree,
  and compiling warden-io. Nothing replaces them.
- Kept, for the frozen copies alone: the kit's lookups (Decision 3).
- None is added. The guests' architecture is the driver's own, as today.

## Security

The boundary is what the host puts in the build environment outside the relay (BOOT-02): the
launcher and warden-io. It holds, and gets narrower: both come only from the driver's own file,
so nothing beside the driver, in a cache or in a source tree can replace them, no Go code is compiled
at a build, and the digest a registry entry gives for the driver covers them. warden-io is always
the one the driver was built with. QEMU boots copies in the build's work directory, which is
private to the user (mode 0700). The build link, the claim and the relay do not change; the relay
is still a release the driver downloads, checked as `relay_verify` says.

## Tests

Unit tests, in `make test`:

- kit: the seed from bytes equals the seed from a file, the existing golden files unchanged; an
  embedded stamp that is current, stale, malformed or empty, in `Check`, `Report` and
  `Blocks`; the new `DiskChain` call records role, name, path, digest and size, and leaves the
  layer cache unwritten. The lookups' existing tests stay.
- driver: without the tag, `doctor` and a direct-boot, a Linux disk and a Windows build are each
  refused with the message and fix above, with no work directory made and no QEMU started, while
  `describe` and the image commands work; with stand-in files, direct boot writes both into the work
  directory and boots them, and leaves the layer cache alone; each seed holds the bytes given; a
  stale stamp is refused; junk files of the old names beside the driver change nothing; Decision
  10's check of names.

CI's `build` job, which now downloads the two pinned Alpine packages, also runs the package's test
with the tag: all five files are there, both warden-io are built from the kit pin for the
right system and architecture, and the stamp is this kit's channel. This is the only check
of the Windows file: no host validates Windows guests under qemu (`qemu-windows-guests`).

Native, on `macos-qemu` and on `linux-kvm`: AGENTS.md's cases, and one it gains, "One file":

1. After `make build` alone, copy the driver into an empty directory, and `warden` into another,
   neither with a source tree above it. With the driver's directory first on `PATH`, and no
   `go` there: `doctor` ends with `ok`; a direct-boot build and a `FROM alpine:3.21` build pass,
   with `warden inspect`. Each `driver.json` names that copy, and its directory still holds one
   file. The kernel and initrd digests in the direct-boot record, and `warden-io`'s in the other's
   seed, are those of the files `make assets` made.
2. The same direct-boot and `FROM` builds, with junk files beside the driver named
   `build-vm-vmlinuz`, `build-vm-initramfs.cpio.gz`, its `.link-channel`, and `warden-io-linux-<arch>`, and a
   `go.mod` above it that declares buildwarden's module: both pass, with the same digests.
3. After these, `warden image verify --driver qemu` names no build's work directory.
4. A driver made by plain `go build` is refused by `doctor` and by a build, with the message and
   fix above, and no QEMU starts.
