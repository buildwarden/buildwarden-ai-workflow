# The vz driver's describe gives its statement

## What and why

The vz driver's part of driver-statement. Its `describe` says which host it is built for, that its
guest is `vm:darwin/arm64`, and, by stating no `external`, that it needs no other program, so that
`warden` can choose between drivers and a registry entry can be made from the driver itself. How it
builds does not change.
Brief: https://claude.ai/artifact/BVSemYn4MFuBVmXnVf2zJA.

## Decided by Jeff

- 2026-12-26 (card): the briefs, and one item per machine's drivers.

## Decided without Jeff

- The guest is always `vm:darwin/arm64`, not the build's own architecture as in the qemu driver:
  the driver runs only on Apple Silicon, and the build with stand-ins that the tests use on other
  hosts states the same guest.
- The guide says which `warden` the driver needs: one later than 0.7.0-dev.8.
- The kit pin is the head of buildwarden's program trunk. Since v0.7.0-dev.8 the kit's code gained
  only the statement; `klauspost/compress` moves to 1.20.2 with it.

## Native round, macos-vz

No code that a build, reap, doctor or image command runs has changed here, so the round is
driver-statement's own, not the whole list of `AGENTS.md`. It needs an image already prepared and
no `sudo`:

1. `AGENTS.md`'s case 1: `make build`, `make test`, `make lint`, the entitlement, and `dist/warden
   driver list`, which shows `vz` beside warden. With it `dist/warden-driver-vz describe`, its
   output kept as evidence: `host` is `darwin/arm64`, `guests` is `["vm:darwin/arm64"]`, and there
   is no `external`.
2. Case 2: one build, `warden inspect` and `driver.json`.
3. Case 5: `make driver-conformance`, both tiers, about two minutes on the last round.

Cases 3, 4 and 6 to 12 are not run: they are image prepare, a build's ends, the build link and the
relay, none of which this change reaches.
