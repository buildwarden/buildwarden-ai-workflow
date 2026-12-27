# warden picks the driver

## What and why

With nothing configured, `warden` picks the first installed driver that fits the guest and the
machine, and says which, in place of always using the container driver. Second part of K5.
Brief: https://claude.ai/artifact/BVSemYn4MFuBVmXnVf2zJA. Registry design: buildwarden's
docs/design/driver-registry.md, "Guest specs" and "Selection".

## Decided by Jeff

- 2026-12-26 (card): "Yes, file all four", at priority 4, as the briefs describe them.
- 2026-12-26 (card): the design is approved.
- 2026-12-27 (card, q1): the linked qemu copy is offered on arm64 hosts only, since it can't boot on
  x86-64. There the qemu driver from its own repository is used if installed; with no VM driver
  installed the build stops and says what to install. This corrects Decision 9's table.

## For the designer

- Until the explicit build input lands, a project with only a Containerfile goes to a VM driver by
  default, on the program trunk only. The brief told Jeff so.
- A linked or bundled copy counts as installed here; that ends with K5's `install = "auto"` step.
- DRV-5, DRV-11, DRV-38 and the reserved flag `guest-os` change, as the design's "Rules" lists.

## Decided without Jeff

- The configurable preference list (`[drivers] prefer`, `[drivers.guest.<os>] prefer`,
  `WARDEN_DRIVER_PREFER`) is in this item: the approved design lists it as the list's override. The
  variable's names are separated by commas.
- Only `build` and `shell` ask a named driver to fit, so that `doctor` can still explain a missing
  program and `clean` still works without it.
- With no driver named, `doctor`, `setup`, `image prepare` and `clean` use the driver a build would.
- `warden shell` does not move to the container driver by itself: it is selected as a build is, and
  the error names the command that opens a container shell.
- An installed candidate that is broken stops the command; it is not passed over.
- `warden` keeps the linked copies' hosts and needs in a table of its own, since the frozen rows
  state no `external`. The linked Hyper-V copy needs Hyper-V's own service, `vmms`, and not
  `warden`'s network service, which it can do without.
- The linked Hyper-V copy states Windows guests alone; driver-statement had it state Linux too,
  which the guide says it does not run.
- `warden driver which` has `--json` (UX-02), and `warden driver list` marks only a named driver,
  since it runs none.
- Built: a command with no `--guest` (`doctor`, `clean`, `setup`, `image prepare`) names
  `WARDEN_GUEST` in the "no driver fits" fix, where the design's text says `--guest`.
- Built: `driver which` on a broken candidate prints what it found, with that candidate's reason,
  and then the error; in JSON `driver` is null. Its `config:` line is on stderr, as elsewhere.
- Built: a driver that speaks only other contract versions is read loosely, its versions first, so
  that it is passed over whatever form the rest of its `describe` has. The contract says so (DRV-38).
- Built: an empty `WARDEN_GUEST` or `WARDEN_DRIVER_PREFER` counts as unset, as `WARDEN_DRIVER` does.
- Built: a `[drivers.guest.<os>]` whose name no guest's system can have, such as `Windows`, is
  refused when the lists of the file are used; the design's list of errors does not name it (f3).
- Built: a driver of another contract version is refused in the design's words on every command, so
  `doctor` and `clean` of a named one show them too, with its path.
- `image prepare --os` keeps its default per driver: it does not follow `WARDEN_GUEST`.
- Tier 1 asks for a schema change with every change to the contract's text (RELAY-05). The design
  has none, so a commit carries a `Tier1-Allow` trailer with that reason. It must reach the trunk:
  a squash merge has to keep the line.
- `tools/win-image-prep/README.md` still says `--guest-os`: the directory is frozen.
