# The firecracker driver's describe gives its statement

## What and why

The firecracker driver's part of driver-statement. Its `describe` says which host it is built for,
that its guest is `vm:linux/amd64`, and that it needs the program `firecracker`, so that `warden`
can choose between drivers and a registry entry can be made from the driver itself. How it builds
does not change.
Brief: https://claude.ai/artifact/BVSemYn4MFuBVmXnVf2zJA.

## Decided by Jeff

- 2026-12-26 (card): the briefs, and one item per machine's drivers.

## Decided without Jeff

- The guest is always `vm:linux/amd64`, not the build's own architecture as in the qemu driver: the
  kernel, relay and guest binary this driver boots are x86-64 alone.
- `external.executables` is `firecracker` alone, as the brief and the registry design have it. The
  other tools it runs (`nft`, `iptables`, `ip`, and `qemu-img` and an ISO tool for disk images) stay
  in the guide, and `doctor` and the build still check for them.
- `external.instructions` is this repository's installation page on `main`, as in the qemu driver:
  the page is there once the program lands.
- The guide says which `warden` the driver needs: one later than 0.7.0-dev.8.
- The kit pin is the head of buildwarden's program trunk. Since v0.7.0-dev.8 the kit's code gained
  only the statement; `klauspost/compress` moves to 1.20.2 with it.

## Native round, linux-kvm

No code that a build, setup, doctor or clean runs has changed here, so the round is
driver-statement's own, not the whole list of `AGENTS.md`. After `make build` and `make assets`, on
the host's slots:

1. `dist/warden-driver-firecracker describe`, its output kept as evidence, and `dist/warden driver
   list`, which shows the driver beside warden.
2. `make driver-conformance` with both tiers (`AGENTS.md`, case 4).
3. One direct-boot build and `dist/warden inspect` of it.
