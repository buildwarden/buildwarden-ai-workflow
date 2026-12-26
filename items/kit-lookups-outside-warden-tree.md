# A driver is one file

## What and why

The registry installs one executable per driver, so each driver must work with nothing beside it.
Row 5 of K5's plan. This item is the kit's part and qemu's; container-one-file, vz-one-file and
firecracker-one-file follow it.
Brief: https://claude.ai/artifact/PGjjeRVVgfHdGNNJbWibGL. Registry design: buildwarden's
docs/design/driver-registry.md.

## Decided by Jeff

- 2026-12-26 (card): "Yes, file all four", at priority 4, embedding included. For drivers in their
  own repositories this replaces the lookup he approved on 2026-11-15 in `prebuilt-artifacts` (PATH,
  then beside the program). That item stays held until the program ends; its design is revised then.
- 2026-12-26 (card): the design is approved.

## For the designer

- The pattern to follow is the Hyper-V driver's: its Makefile's `executor` target, the build tag, and
  internal/hyperv/executor, whose error says "built without the guest executor".
- The lookups are `driver.GuestBinary` (driver/hostutil.go) and `relayvm.Find`. The frozen copies in
  buildwarden still use them.
- Say how much larger the qemu driver gets. Its kernel brings source obligations, which the release
  workflows' item has to meet.
- Native check: the driver alone in an empty directory, with no source tree around it, runs a build.

## Decided without Jeff

- The kit's lookups stay for the frozen copies and for the drivers whose items follow, with a comment
  that says so, not Go's `Deprecated:` marker, which would fail those drivers' lint.
- `make build` in the driver's repository makes the guest files too, so it now needs `curl`, `cpio`
  and, the first time, the network. A separate step could be forgotten, and the driver would then
  refuse every build.
- A driver built without its guest files refuses every build and `doctor`, also a build that would
  need only one of them: one rule.
- The kernel and initramfs are written into each build's work directory, not into a cache. They stay
  out of the layer cache, or every direct-boot build would make `warden image verify` fail. After the
  build, `inspect --verify-disks` shows those two as `[missing]`, which is no failure.
- The initramfs keeps its own warden-io, so that program is in the driver twice: 2.6 MB of 43.
- The files are not compressed, and the kit gets no shared type for them: each driver has its own few
  lines, as Hyper-V does.
- The qemu repository gains `make test-assets`, the check of the embedded files that CI runs after
  `make build`.
- `buildlink.CheckStamp` takes the channel it wants, and `buildlink.StampState` the check's result,
  so that a stamp in a file and an embedded one are judged by the same code. Only the kit called them.

## Merge order

buildwarden, then buildwarden-driver-qemu.
The driver's `go.mod` names a commit of this item's buildwarden branch, which its merge keeps.
