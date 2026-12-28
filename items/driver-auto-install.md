# warden downloads the driver a build needs

## What and why

A fresh machine with only `warden` builds: the driver it picks is downloaded from BuildWarden's
registry. Last step of K5; K3b, which removes the frozen copies, follows it.
Brief: https://claude.ai/artifact/77sExxJZeumjHCQow55is5. Registry design: buildwarden's
docs/design/driver-registry.md, "Install".

## Decided by Jeff

- 2026-12-26 (card): "Yes to both", at priority 4: no config file sets the registries or the driver
  folder (driver-install's note has the reason).
- 2026-12-28 12:56 PT, reviewing the design: "So even the container driver shouldn't need to be run as
  that's going to be published to the registry shortly and should be accounted for." So the old copy behind
  `--driver container` stops running in this item, and the separate finch, podman and docker drivers take
  its place. This replaces his answer of 2026-12-26 on container-micro-drivers, that it runs until K3b.
- The same message: "I think the change to installed drivers first does make sense if we have new drivers
  that are considered new defaults but want to preserve a consistent experience for those already running
  builds through it." So installed drivers are tried first, and the registry only when none of them fits.
  This departs from the registry design he approved on 2026-12-14, which goes through the list once: with
  qemu installed and Firecracker only listed, that text would download Firecracker; this stays on qemu.

## For the designer

- The native checks need entries in the published registry: each driver's first tag, vz's release
  from Jeff's Mac, and the merged pull requests that add them.
- Native check: `warden` alone in an empty folder downloads a driver and builds; a second build runs
  with the registry unreachable.

## Decided without Jeff

"An old copy" is a driver built from buildwarden's own frozen source; a "separate driver" is one from its
own repository, which `warden` downloads.

- When a build does need the registry it reads it, not `warden`'s copy, which could hide a new driver. This
  departs from the registry design's "A build reads the copy".
- `build`, `shell`, `setup` and `image prepare` download. `doctor`, `clean`, `driver which` and `--help`
  never do.
- What a driver needs (QEMU, the Hyper-V service) is checked from its registry entry, before a download.
- `WARDEN_REGISTRIES` set and empty means no registry, not the default one.
- `WARDEN_DRIVER_INSTALL` outranks `warden.toml`, so a cloned repository cannot turn downloads on.
- `sudo warden` downloads nothing: it stops with the command to run without `sudo`. Otherwise root's files
  would be left in the user's folder, for which `warden driver install` refuses already.
- `--driver <name>@<version>` is in this item, as driver-install's design said: that version or an error.
- No old copy is looked up: not the three compiled into `warden`, and `make build` puts the files of
  `container` and, on a Mac, vz in `dist/old/`. Their code goes with old-drivers-removal.
- `container` is an error that names finch, podman and docker, not an alias for one of them: which runtime
  to use is the user's to say. A preference list that holds the name is refused too.
- A release and `install.sh` stop shipping the old container copy, and the release stops pushing its two
  support images. A file an earlier install left is ignored, not deleted.
- This repository's integration tests keep running the old container copy, named by its file in
  `dist/old/`. Moving them to the released Docker driver stays in old-drivers-removal, as its brief has it.
- `warden clean` with finch, podman or docker also removes `warden`'s own files of dead `container` builds,
  which nothing would clean any more.
- `firecracker.yml` keeps its cases and runs the separate Firecracker driver at a pinned version. The old
  copy's own run in CI ends, since nothing can run that copy.
- The rename that failed once on Windows (idea driver-upgrade-windows-rename-denied) is fixed here, as it
  could fail a first build. That idea can then be closed.

## Before it can finish

- `linux-kvm`'s round and `firecracker.yml` need Firecracker's entry in the published registry, and that
  round podman's too.
- A `warden` released without a pre-release in its version takes no `-dev` driver: each driver needs such a
  release first. program-land has to check it.
