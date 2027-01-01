# round-hyperv

## What and why

The driver pinned warden's kit at v0.7.0-dev.10 and ran relay v1.0.0-dev.1, and
its guide had the user build `warden` and the network service with Go. It now
pins v0.7.0-dev.11 and runs v1.0.0-dev.2 by default. The guide, the service's page
and the release's notes download `warden` and the service `service/v0.1.0`, each
checked before it is opened. No source of the service changes, so the round on
`windows-hyperv` is unattended.

## Decided by Jeff

- q1: warden v0.7.0-dev.11 is released, at buildwarden
  `0eb38684c79a2889260d8792d2af1798e3d34b3b`. Jeff approved the tag on a card
  (2027-01-01 04:45 PT, "Approve both"). It is the first with a file for Windows,
  `buildwarden_0.7.0-dev.11_windows_amd64.zip`, which the guide names.
- 2027-01-01 10:38 PT (card, "Approve the five separate drivers' move to the new versions, and their tags?"):
  "Approve all, with the tags".

## Decided without Jeff

- `release-service.yml`'s first step did not refuse a wrong tag, as its header says
  it does: the refusal was inside `echo`'s argument, so the step passed, and the run
  stopped two steps later for want of a version. Nothing could be published either
  way. The design names no change of this file; its first run is this round's.
- `ci`'s job `release-build` also runs, in PowerShell, the service page's comparison
  with the `.sha256` and its unpacking, on the archive it makes: those lines cannot be
  tried on the release before its tag.
- The guide asks for warden v0.7.0-dev.11 or later, where it asked for dev.10. dev.10
  still accepts the driver, but has no file for Windows.
- The guide no longer says that a build with an older relay release stops at the
  claim (round-warden's f2): this kit refuses the manifest of a release before
  1.0.0-dev.1 in every build.

## Cases on windows-hyperv

Unattended, with `warden-dev`, as the design's "Tests" says: AGENTS.md's checks before
the round; `make conformance-static` and `make conformance-smoke`; `dist\warden.exe
doctor --driver hyperv --network warden-dev`; and "A release's file", with the dry
run's artifact. Not the build link's cases. Besides, in a new directory outside `dist`,
`docs/driver.md`'s "Get warden" as written, whose last line prints `warden version
0.7.0-dev.11`.

## After the merge

Tag the merge commit once its `ci` is green: `service/v0.1.0` first, and
`v1.0.0-dev.2` when the service's release is published.
