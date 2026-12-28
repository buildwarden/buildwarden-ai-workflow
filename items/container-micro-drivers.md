# The container driver is three drivers

## What and why

One driver is one set of prerequisites, so the container driver becomes `finch`, `podman` and
`docker` from one file, and `warden` alone picks between them. Row 4 of K5's plan.
Brief: https://claude.ai/artifact/NCNoiTS6tkGfp1specmUd1. Registry design: buildwarden's
docs/design/driver-registry.md, "Micro-drivers" and "Breaks".

## Decided by Jeff

- 2026-12-26 (card): "Yes, with the recommendation", at priority 4: the name `container` keeps
  running buildwarden's frozen copy until K3b removes it, and is never picked by itself. K3b then
  retires the name, with the error the design's "Breaks" gives.
- 2026-12-28 (card, q1, f8): yes, the driver conformance suite's own `clean` also names every held build
  lock, whatever its driver, as `warden clean` does.

## For the designer

- The approved selection rests on what is installed, not on what runs: with Podman installed but
  stopped and Docker running, `podman` is picked and stops with an error that says how to start it
  or choose `docker`. The brief told Jeff so. finch still starts its stopped VM.
- The kit derives a multi-call driver's name from its file name (`.exe` on Windows).
- The container driver's CI runs Docker only: add Podman. buildwarden's integration.yml runs on the
  frozen copy, with `--runtime`, and stays as it is.
- q2 (card, 2026-12-28): no Docker round on the Linux machine; finch and podman are enough.

## Decided without Jeff

"The old copy" is the container driver buildwarden still builds from its own frozen source; it alone keeps
the name `container`.

- `warden`, not the drivers, gives the errors for the old settings, since the contract has a driver ignore
  every table but its own. They are refused whenever finch, podman or docker runs, even beside the new key:
  one file cannot serve the old copy's settings and the three.
- `[build.driver.container]` is refused the same way when the build's input would come from it. The brief
  does not name it; without the error it would be passed over in silence.
- `container` still works in a preference list someone wrote, as they named it.
- With only the old copy installed, as a release has it, `--guest container:linux` with no driver named now
  stops. That follows from the brief; the error names the three files and `--driver container`.
- `warden clean` passes every build this user has running, not only those of the driver it cleans: the old
  copy and a new driver can share a runtime, and each would otherwise remove the other's live build. This
  changes the driver contract (DRV-58).
- The old copy's `clean` can still remove another user's running build of the three on a shared runtime: it
  knows only its own process name, and is frozen. The guide says so.
- A stopped runtime is met at the build's first call to it, as a named one is today, so the output directory
  is left.
- `WARDEN_RELAY_IMAGE` stays, for whichever of the three runs.
- `integration.yml` stays on the old copy, but its two builds that name no driver must now name it.

Taken while building:

- `warden driver which` shows the choice even where an old setting is set: the design has only `build`,
  `shell`, `doctor` and `clean` refuse them.
- An old key counts as set when it is written, even as `""`; an empty `WARDEN_CTR_CLI` does not.
- `start_finch_vm` is answered with `[driver.finch] start_vm` for all three drivers, as only finch has it.
- `driver list` puts any other driver it finds between the three and `container`, which stays last.
- The fixes for finch's VM also end with the other two drivers and `doctor`, as a stopped podman's or docker's
  do. In `doctor` itself they leave out "warden doctor checks it".
- A driver with no guest files says `this container driver was built without its guest files`: the old text named a
  file that is no longer built.
- The driver's CI runs both suites with podman as rootless, as the runner has it.
- The error for a user config file that is no longer read (`~/.config/warden/config.toml`) no longer offers
  `WARDEN_CTR_CLI`, which only the old copy still reads.
- An old key in another letter case, such as `[Driver.Container] cli`, is not refused for the three: the old copy
  refuses that spelling itself, so no file that worked has one.

## Merge order

buildwarden first, then buildwarden-driver-container, which moves its kit pin to it.
