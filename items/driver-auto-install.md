# warden downloads the driver a build needs

## What and why

A fresh machine with only `warden` builds: the driver it picks is downloaded from BuildWarden's
registry. Last step of K5; K3b, which removes the frozen copies, follows it.
Brief: https://claude.ai/artifact/77sExxJZeumjHCQow55is5. Registry design: buildwarden's
docs/design/driver-registry.md, "Install".

## Decided by Jeff

- 2026-12-26 (card): "Yes to both", at priority 4: no config file sets the registries or the driver
  folder (driver-install's note has the reason).
- 2026-12-26 (card on container-micro-drivers): `--driver container` runs its copy until K3b.

## For the designer

- The native checks need entries in the published registry: each driver's first tag, vz's release
  from Jeff's Mac, and the merged pull requests that add them.
- Native check: `warden` alone in an empty folder downloads a driver and builds; a second build runs
  with the registry unreachable.

## Decided without Jeff

"An old copy" is a driver built from buildwarden's own frozen source; a "separate driver" is one from its
own repository, which `warden` downloads.

- Installed drivers are tried first, in the preference order, and the registry only when none of them fits.
  So a build never contacts a registry when an installed driver will do. This departs from the registry
  design Jeff approved on 2026-12-14, which goes through the list once: with qemu installed and Firecracker
  only listed, that text would download Firecracker, and this design stays on qemu.
- When a build does need the registry it reads it, not `warden`'s copy, which could hide a new driver. This
  departs from the same design's "A build reads the copy".
- `build`, `shell`, `setup` and `image prepare` download. `doctor`, `clean`, `driver which` and `--help`
  never do.
- What a driver needs (QEMU, the Hyper-V service) is checked from its registry entry, before a download.
- `WARDEN_REGISTRIES` set and empty means no registry, not the default one.
- `WARDEN_DRIVER_INSTALL` outranks `warden.toml`, so a cloned repository cannot turn downloads on.
- `sudo warden` downloads nothing: it stops with the command to run without `sudo`. Otherwise root's files
  would be left in the user's folder, for which `warden driver install` refuses already.
- `--driver <name>@<version>` is in this item, as driver-install's design said: that version or an error.
- No old copy but `container` can be run at all: the three compiled into `warden` are not looked up, and
  `make build` on a Mac puts the old vz copy in `dist/old/`. Their code goes with old-drivers-removal.
- `firecracker.yml` keeps its cases and runs the separate Firecracker driver at a pinned version. The old
  copy's own run in CI ends, since nothing can run that copy.
- The rename that failed once on Windows (idea driver-upgrade-windows-rename-denied) is fixed here, as it
  could fail a first build. That idea can then be closed.

## Before it can finish

- `linux-kvm`'s round and `firecracker.yml` need Firecracker's entry in the published registry, and that
  round podman's too.
- A `warden` released without a pre-release in its version takes no `-dev` driver: each driver needs such a
  release first. program-land has to check it.
