# driver-suite-tiers

## What and why

The driver conformance suite sends only the first guest OS a driver lists,
runs one POSIX script, cannot tell which guest ran, and has one size. It gains
the relay's two tiers: a smoke tier for pull requests (the most common guest,
and a boot-free shape check of each other listed guest) and a qualification
tier that runs the full lifecycle for every guest a driver lists, before a
release. vz's guest list is corrected to `darwin` in the same change. What it
saves: a driver released with a listed guest it was never run against.

## Decided by Jeff

All 2026-12-11.

- The suite change is its own item, ahead of the Hyper-V conversion.
- Two tiers, as the relay's: cheap smoke tests on pull requests, limited to
  the most common guest (Windows for hyperv) with only rudimentary checking
  that another listed guest is in the right shape; an exhaustive run before a
  release. "I'd like to make sure the driver is tested against *all* guest
  OSes it states it supports before it is released."
- The tiers are named "smoke" and "qualification", the relay's words, to keep
  the wording of the suites consistent.
- Each driver lists only the guests it runs; no exemption by name. hyperv's
  list becomes `windows` alone in its conversion, in its own repository (the
  linked copy is frozen).
- vz's guest is named `darwin` in its list, what it already reports.
  Standardizing `macos`/`darwin` throughout is an internal detail of vz and
  is not filed.
- The vz list correction is part of this item, not a separate fix, so the
  sequencing is controlled in one change.
- The brief, including the two contract requirements and the `macos-vz` host.
