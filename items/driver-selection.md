# warden picks the driver

## What and why

With nothing configured, `warden` picks the first installed driver that fits the guest and the
machine, and says which, in place of always using the container driver. Second part of K5.
Brief: https://claude.ai/artifact/BVSemYn4MFuBVmXnVf2zJA. Registry design: buildwarden's
docs/design/driver-registry.md, "Guest specs" and "Selection".

## Decided by Jeff

- 2026-12-26 (card): "Yes, file all four", at priority 4, as the briefs describe them.
- 2026-12-26 (card): the design is approved.
- 2026-12-27 (card, q1): the linked qemu copy is offered on arm64 hosts only, since it can't boot on
  x86-64. There the qemu driver from its own repository is used if installed; with no VM driver
  installed the build stops and says what to install. This corrects Decision 9's table.

## For the designer

- Until the explicit build input lands, a project with only a Containerfile goes to a VM driver by
  default, on the program trunk only. The brief told Jeff so.
- A linked or bundled copy counts as installed here; that ends with K5's `install = "auto"` step.
- DRV-5, DRV-11, DRV-38 and the reserved flag `guest-os` change, as the design's "Rules" lists.

## Decided without Jeff

- The configurable preference list (`[drivers] prefer`, `[drivers.guest.<os>] prefer`,
  `WARDEN_DRIVER_PREFER`) is in this item: the approved design lists it as the list's override. The
  variable's names are separated by commas.
- Only `build` and `shell` ask a named driver to fit, so that `doctor` can still explain a missing
  program and `clean` still works without it.
- With no driver named, `doctor`, `setup`, `image prepare` and `clean` use the driver a build would.
- `warden shell` does not move to the container driver by itself: it is selected as a build is, and
  the error names the command that opens a container shell.
- An installed candidate that is broken stops the command; it is not passed over.
- `warden` keeps the linked copies' hosts and needs in a table of its own, since the frozen rows
  state no `external`. The linked Hyper-V copy needs Hyper-V's own service, `vmms`, and not
  `warden`'s network service, which it can do without.
- The linked Hyper-V copy states Windows guests alone; driver-statement had it state Linux too,
  which the guide says it does not run.
- `warden driver which` has `--json` (UX-02), and `warden driver list` marks only a named driver,
  since it runs none.
- Built: a command with no `--guest` (`doctor`, `clean`, `setup`, `image prepare`) names
  `WARDEN_GUEST` in the "no driver fits" fix, where the design's text says `--guest`.
- Built: `driver which` on a broken candidate prints what it found, with that candidate's reason,
  and then the error; in JSON `driver` is null. Its `config:` line is on stderr, as elsewhere.
- Built: a driver that speaks only other contract versions is read loosely, its versions first, so
  that it is passed over whatever form the rest of its `describe` has. The contract says so (DRV-38).
- Built: an empty `WARDEN_GUEST` or `WARDEN_DRIVER_PREFER` counts as unset, as `WARDEN_DRIVER` does.
- Built: a `[drivers.guest.<os>]` whose name no guest's system can have, such as `Windows`, is
  refused when the lists of the file are used; the design's list of errors does not name it (f3).
- Built: a driver of another contract version is refused in the design's words on every command, so
  `doctor` and `clean` of a named one show them too, with its path.
- Built (q1): when nothing fits, the fix names what to install on this machine for that guest, where
  the design's text said "what one of them lacks". On x86-64 Linux it names `firecracker` and
  `warden-driver-qemu` with its repository; on Windows it names Hyper-V, also for a named `hyperv`.
  It does not name the qemu driver on Windows, which that driver refuses, or on an Intel Mac, which
  it does not support.
- Built (q1): the fix's container hint is shown for any Linux VM asked for, not only the default
  guest, since nothing runs a Linux VM on x86-64 Windows.
- Built (q1): `--driver qemu` with only the linked copy on x86-64 stops a build before it starts,
  with the same reason. `doctor` and `clean` of it work as before.
- Built (f4): a linked copy named on a host it does not run on is told to install the driver's own
  file only where that file runs and takes the guest, which is qemu on x86-64 Linux; elsewhere, only
  to name another driver.
- Built: a linked copy's reason for its host starts with `the copy linked into warden`, where the
  design said only `runs on ...`: read alone, qemu's could be taken for `warden-driver-qemu`'s,
  which runs on x86-64 Linux. The design's text is changed to match.
- Built (f5): the drivers guide says that on arm64 Windows `warden` picks the linked qemu copy, and
  that no qemu driver is supported on a Windows host.
- `image prepare --os` keeps its default per driver: it does not follow `WARDEN_GUEST`.
- Tier 1 asks for a schema change with every change to the contract's text (RELAY-05). The design
  has none, so a commit carries a `Tier1-Allow` trailer with that reason. It must reach the trunk:
  a squash merge has to keep the line.
- `tools/win-image-prep/README.md` still says `--guest-os`: the directory is frozen.

## Native cases owed

At aac3578 every host owes its whole round again, since `cmd/warden/` changed. None is carried.

- `linux-kvm` (x86-64), nothing configured: (1) a build uses Firecracker; (2) with neither
  `firecracker` nor `warden-driver-qemu` on `PATH`, `driver which` and a build exit 1 before anything
  is made, qemu's reason is `the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not linux/amd64`, and
  the fix names `firecracker` and `warden-driver-qemu`; (3) on that `PATH`, `driver which --guest
  windows` exits 1 and names `warden-driver-qemu`; (4) with `warden-driver-qemu`, built from
  buildwarden-driver-qemu, added to it, `driver which` gives qemu from `PATH`, and a build uses it and
  passes; (5) there, `driver which --guest windows` gives qemu; (6) without `firecracker`, a build with
  `--driver firecracker` stops with the reason, and (7) `doctor --driver firecracker` still runs.
- `windows-hyperv`: (1) `build --guest windows` and (2) a build with no `--guest` use hyperv; (3)
  `driver which --guest linux`, with no `warden-driver-qemu` installed, exits 1, passing hyperv over
  for its guests and qemu for its hosts, and the fix ends with `--guest container:linux`.
- `macos-vz`: (1) a build uses vz and says so; (2) `driver which --guest linux` gives the linked qemu,
  or names the missing programs. Neither expectation changed.
- `macos-any`: the commands of `testing.md`, "macOS". None changed.
