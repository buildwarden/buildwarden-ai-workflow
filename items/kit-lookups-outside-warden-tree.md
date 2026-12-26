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

## For the designer

- The pattern to follow is the Hyper-V driver's: its Makefile's `executor` target, the build tag, and
  internal/hyperv/executor, whose error says "built without the guest executor".
- The lookups are `driver.GuestBinary` (driver/hostutil.go) and `relayvm.Find`. The frozen copies in
  buildwarden still use them.
- Say how much larger the qemu driver gets. Its kernel brings source obligations, which the release
  workflows' item has to meet.
- Native check: the driver alone in an empty directory, with no source tree around it, runs a build.
