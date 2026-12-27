# The Hyper-V driver's describe states what it is for

## What and why

The Hyper-V driver's part of driver-statement. Its `describe` states the host it is built for, the
guest it runs, the contract versions it speaks and the service it needs on the host, so that
`warden` can choose between drivers and a registry entry can be made from the driver itself. How
the driver builds does not change.
Brief: https://claude.ai/artifact/BVSemYn4MFuBVmXnVf2zJA.

What it states: guest `vm:windows/amd64`; external service `BuildWardenHyperVService`, with
docs/service.md on `main` as the instructions (the page is there once the program lands).

## Decided by Jeff

- 2026-12-26 (card): one item per machine's drivers; this one is Hyper-V's.
- 2026-12-26 (card, q1): Jeff pushed the kit tag v0.7.0-dev.9 at 00d479da; the driver pins it, and the
  check that refuses a pin at a commit stays as it is.
- 2026-12-26 (card, design review): approved the statement at 617d3d9, its security and surface changes.

## Decided without Jeff

- One guest, Windows: the driver lists no other. The copy in buildwarden states Linux too, which is
  what that copy runs.
- The guest's architecture is written `amd64`, not taken from the build: the guest executor the
  driver embeds is built for amd64 alone.
- PowerShell and Hyper-V itself are not stated: `external` holds program names on `PATH` and
  services, the brief names the service alone, and `doctor` checks the rest.
- docs/driver.md says which `warden` the driver needs: 0.7.0-dev.9 or later.

## The installed service

It needs no reinstall. Nothing the service is built from changes: no file under
`cmd/warden-hyperv-service/`, `internal/service/` or `specs/hyperv-service/`, and in `go.mod` only
the kit and klauspost/compress move, which the service does not link. The driver only reads the
service's name.

## Native round

`windows-hyperv`, unattended, against the installed service, after AGENTS.md's checks "Before the
round". With `make test`, `make build`, `make warden` and `make conformance` built at the head:

1. `dist\warden-driver-hyperv.exe describe`, its output kept: `host` is `windows/amd64`, `guests`
   and `external` are as above, and `sc.exe query BuildWardenHyperVService` finds the service by
   the name it states.
2. `dist\warden.exe driver list` shows hyperv as the file in `dist`, and `dist\warden.exe doctor
   --driver hyperv` ends ready.
3. `make conformance-static`.
4. `make conformance-smoke`: one build, since the pin also moves the kit and the guest executor.
5. The host is as the round found it: no VM, switch or build directory of the round's stays.

Not needed: the qualification tier, `make build-link`, `image prepare`, and any elevated step.
