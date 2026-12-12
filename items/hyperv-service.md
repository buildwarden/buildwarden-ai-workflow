# hyperv-service

## What and why

The Hyper-V driver's privileged helper is part of `warden.exe` today and
trusts the names it is sent. It becomes its own package and binary in
buildwarden/buildwarden-driver-hyperv, with a new interface in which it takes
a validated build ID and derives every name itself, on its own release line.
The item also adopts that repository for the loop. What it saves: a privileged
interface that has to be re-examined whenever the driver changes.

## Decided by Jeff

2026-12-11, except where dated.

- The service is its own scope, ahead of the driver's conversion: its own
  package, its own binary, its interface settled at a new protocol version.
  His reason: it is tightly scoped to interfaces the driver cannot execute
  outside privileged spaces, and should change rarely once those are settled.
- The service allocates names and responds with them, instead of being sent
  them.
- It is a package in the Hyper-V driver's tree, with a release process
  separated from the driver's in versioning.
- It is built in buildwarden/buildwarden-driver-hyperv now: driver behaviour
  changes only in driver repositories, and buildwarden/buildwarden records at
  most migration instructions.
- Drivers are standalone binaries, not importable Go modules, built only for
  the operating systems they can run on.
- Teardown refuses a switch that still has a VM attached; the service keeps
  no state about users.
- Its own service name and pipe, beside the old service; the removal item
  later tells users to uninstall the old one.
- An earlier-installed old service is left alone; uninstall then install,
  from an elevated shell, is one documented step.
- What the interface replaces is recorded here only as: the service takes a
  validated build ID and derives every name itself.
- 2026-12-12: the brief, with the names `BuildWardenHyperVService`,
  `\\.\pipe\buildwarden-hyperv-service` and `warden-hyperv-service.exe`, the
  tag prefix `service/v*`, and a small command in the service binary that
  sends one request, for the native round.
