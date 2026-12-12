# program-doc-hyperv-pilot

## What and why

`docs/program/componentization.md` says drivers become binaries in
buildwarden/buildwarden, then in-tree Go modules, then separate repositories,
and that K2 ends with `warden` linking no driver. Jeff decided otherwise for
the Hyper-V pilot, so the Hyper-V items would be built against a stale plan.
This rewords the document, for Hyper-V only, to what was decided. What it
saves: each Hyper-V item recording a departure from the program.

## Decided by Jeff

All 2026-12-11.

- Drivers are standalone binaries, not importable Go modules, built only for
  the operating systems they can run on (the Hyper-V driver: Windows only).
- The Hyper-V driver's conversion to a binary happens in
  buildwarden/buildwarden-driver-hyperv, converting and moving in one step.
- Its privileged Windows service is a package and its own binary in that
  repository's tree, with a release process separated from the driver's in
  versioning.
- Driver behaviour changes only in driver repositories; buildwarden/buildwarden
  records at most the migration instructions for existing consumption.
- Removing the linked Hyper-V driver from buildwarden/buildwarden is a
  separate, later item: the linked driver stays frozen until the standalone
  binary passes native validation, and the removal is scoped then, with the
  driver-management interfaces.
- The document is reworded now for Hyper-V only. The path for qemu and
  firecracker, and what becomes of the in-tree vz binary, is decided after the
  pilot.
- The shape of the rewording as the brief states it, including wave 3's exit
  becoming "VM drivers run as binaries".

## What changed

One file, `docs/program/componentization.md`: Decision 4, the K2 and K3 rows,
a new K3b row (the removal from `buildwarden/buildwarden`), wave 3's gate, the
closing paragraph of **Order**, **Cross-driver impact** and its hyperv row,
and an **Amendments** entry that keeps the wording each had.

## Decided without Jeff

- The removal step is named K3b and given no wave: the brief asks for a
  distinct step and says it is scoped once the standalone binary passes
  native validation, so it has no place in the wave table yet.
- K2's done-when now names vz, qemu and firecracker, and the tier-1 check
  only for drivers still in-tree. K3b's is "`warden` links no Hyper-V driver,
  and the standalone one is installed as that design says".
- **Order** now says K3 does not wait for K2. The wave table still puts K2
  (wave 3) before K3 (wave 4), though the path for qemu and firecracker is
  decided after the pilot: the waves were left as the brief gave them.
- Wave 4's gate, "Pilot driver released", and the **Archive summary** are
  not reworded: the brief names neither, and the summary records Decision 4
  as approved. The amendment entry says so of the summary.
