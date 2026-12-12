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
- In the design sitting, each as the design gives it:
  - DRV-84 as drafted, with three things past the brief's sentence: it binds
    a build as well as a probe, an unlisted guest is refused before any check
    of the host, and the error names the value; a fixable error.
  - `warden` checks `--guest-os` by one rule for every driver, its own list;
    the fixed rule for the bundled drivers goes. "For now": once the drivers
    are fully split out, the check is delegated to the drivers.
  - Every fixable refusal of a guest's probe is "not run", shown with the
    driver's message; the built command exits 3 when nothing failed and a
    selected guest was not run.
  - Only the suite checks that the reported guest is the one asked for;
    `warden` keeps trusting the driver's report, as today.
  - `--guest` (repeatable) and `--smoke`; smoke takes the first listed guest,
    a full run every listed guest; a partial full run is "full", a guest left
    out "not selected".
  - The smoke set: probe, sequence, success, stop, kill.
  - The static `guests` check accepts success or a fixable refusal for a
    listed guest, on any host.
  - A listed guest that is not linux, darwin or windows has its lifecycle
    refused by name, exit 2.
  - No built-in `exited` script for a windows guest; hyperv's conversion
    brings the one it proves.
  - `integration.yml` gains a smoke step for the container driver before the
    full run; the builder reports both steps' times.
  - `--tier static|lifecycle|all` keeps its name; smoke and qualification
    are the two tiers of a run.

## Decided without Jeff

- The contract change is an edit of v1 in place, not a version 2: v1 declares
  itself unstable and GLOBAL-08 lets the specification and suite change
  together.
- DRV-44's exact sentence, and the reworded `capabilities.guest_os` and
  not-machine-checked rows that follow from it.
- The kit makes DRV-84's list check once for every driver that runs through
  it, with the message `guest_os "<value>" is not one this driver runs
  (<list>)`; an empty `guest_os` is refused like any unlisted value.
- The suite refuses, exit 2: `--smoke` or `--guest` with `--tier static`;
  `--image`, `--base-image` or `--exit-script` with more than one guest.
  `--config-file` and `--driver-arg` apply to every guest.
- A `--tier lifecycle` run is labelled `lifecycle only` (or `lifecycle only,
  smoke set`): the two tier names need the static tier to have run.
- The refusal for a listed guest with no script is of the whole run, and only
  when the lifecycle tier runs; such a driver is run with `--guest` naming
  the others.
- The `--guest-os` usage text; it was shown to Jeff with the one-rule answer
  and not asked alone.
- The output format (the `run:` line, `lifecycle[<guest>]` lines, one verdict
  line per listed guest), and that the static tier has no smoke subset.
- The fake driver lists a second guest only under a variable and gains faults
  for the new checks, so they have tier-0 tests.
- TEST-05's paragraph in `docs/development/testing.md` is edited to name the
  two tiers of a run.
- The `macos-vz` cases are unattended, with no `sudo`.
- In the build: a guest not run prints its probe as a `skip` line with the
  driver's message, and no line for its other cases, so that no check has
  failed and the exit code can be 3.
- The verdict of a guest not run joins the driver's message and its fix with
  "; "; the kit's refusal of an unlisted guest carries a fix line ("ask for a
  guest the driver lists in capabilities.guest_os") beside the design's
  message.
- The run's line says `guest` for a smoke run of one guest and `guests`
  otherwise, as the design's examples do; `--guest` runs guests in the listed
  order, each once.
- The fake's variables are `WARDEN_FAKE_SECOND_GUEST` and
  `WARDEN_FAKE_CANNOT_RUN`.
- The tier-1 `schema-doc` finding on `v1.md` is suppressed with a
  `Tier1-Allow` trailer, as for DRV-79 to DRV-83: the schema does not change.
