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
- Decided while building:
  - Under `never` no registry is read, so the driver that its fix names comes from a small table in `warden`:
    the first of the list that runs the guest on this machine. Nothing is selected by it.
  - An unknown flag before the command word (`warden --foo build`) hides the command from the first pass over
    the line, which then installs nothing; the command installs the driver itself, once the line is parsed.
  - `warden driver uninstall container` still works, so that such a file can be removed. `install`, `upgrade`
    and `warden container ...` are refused.
  - `image list` and `image verify` ask installed separate drivers only, so an image that only an old copy
    prepared is not listed until the separate driver of that name is installed.
  - `warden hyperv service` manages the old copy's service, `WardenHyperV`, which nothing uses now. The
    command stays, to `uninstall` it; its help says so. The separate driver's `BuildWardenHyperVService` has
    its own program.
  - architecture.md and network-isolation.md still describe the old copies' source, and now say that
    `warden` does not run it. They go with old-drivers-removal.

  - Whether a line asks for help or the version is read with cobra's and pflag's own parse before a download, so
    every spelling counts (`-vh`, `--help=true`, `--version build`). `--help` as another flag's value does not
    (`--output --help` names a directory). Behind a flag that may be the driver's it counts, and nothing is installed.

## Checked in the cloud

The built `warden`, alone in a directory, with the published registry's own entries compiled into a local
directory, since this container's proxy refuses buildwarden.github.io:

- `warden build` downloaded the separate qemu driver 1.0.0-dev.1 from its release on github.com; its SHA-256
  was the entry's, and a Linux VM build passed (emulated). The next build, with an unreachable registry,
  passed and named none.
- Two builds at once made one download, and both passed. One digit of the digest changed: refused, and
  nothing was left but the lock file.
- With `--guest container:linux` it chose and downloaded the separate docker driver. The build then stopped at
  the driver's helper image on ghcr.io, whose storage the proxy refuses. So no container build passed here.
- `test-integration.sh` with the old container copy: every case before the first real build passes. That
  build stops here at the relay image's `apk add`. The `integration` workflow passed on 8492d3bf, which the head
  changes by one test only.

The default registry at its address was read only by the `firecracker` workflow's `warden driver install`, which it
answered: it has no firecracker. The live test that reads it was not run.

## Native cases

"Alone" is `dist/warden` copied to an empty directory `$A`, a `PATH` with no `warden-driver-*`, and
`WARDEN_DRIVER_DIR=$D`, an empty directory of the round; `WARDEN_REGISTRIES` and `WARDEN_DRIVER_INSTALL` unset.
`<build>` is `$A/warden build --script <the host's script> -o <new directory>`. No case publishes anything.

On `macos-vz`, `linux-kvm` and `windows-hyperv`, with nothing else configured:

1. `$A/warden driver which` says `fits (would download 1.0.0-dev.1 from https://buildwarden.github.io/...)`;
   `$A/warden doctor` exits 1 with the `warden driver install` line; `$A/warden clean` exits 0. `$D` is empty
   after each. Then `<build>` prints `<driver> is not installed: downloading it`, `registry:`, `downloading` and
   `installed`, and passes. The file's SHA-256 is the entry's, and `driver.json` has `installed_from`.
2. `<build>` with `WARDEN_REGISTRIES=https://registry.invalid`: passes, prints no `registry:` line, and its
   `driver.json` has no `installed_from`.
3. `$D` emptied, `[drivers]` `install = "never"` in the working directory's `warden.toml`: `<build>` exits 1 with a
   `warden driver install <name>` line, and `$D` stays empty. Run that line; `<build>` then passes.
4. `$D` emptied, no `warden.toml`, the registry of case 2: `<build>` exits 1 with the registry's address and the
   fix; `$D` is empty.
5. `$D` emptied, `WARDEN_REGISTRIES` a directory with the published `drivers/<name>.json`, one digit of its
   digest changed: `<build>` exits 1 with both digests, and `$D` holds no driver and no scratch directory.
6. `$D` emptied, two `<build>`s started at once: one `downloading` line between them, and both pass.

`macos-vz` also:

7. The driver picked is vz, and its build ran a VM: the signature and entitlement survived the download.
8. After `make build`, `dist/old/warden-driver-vz` is there and `dist/warden-driver-vz` is not, and
   `WARDEN_DRIVER_INSTALL=never dist/warden driver which --driver vz` exits 1: vz is not installed.

`linux-kvm` also:

9. The driver picked is Firecracker. The slots are made first: `warden driver install firecracker`, then `sudo
   warden setup --driver firecracker`.
10. The user's default folder, moved by `XDG_DATA_HOME` to an empty directory that `sudo` is given too, `HOME`
    kept: `sudo warden doctor --driver firecracker` exits 1 and says that nothing is downloaded under `sudo`,
    and nothing owned by root is left. After `warden driver install firecracker` it runs that file.
11. `<build> --driver qemu` downloads the separate qemu driver and passes. `$A/warden build --guest
    container:linux --script <script> --image alpine:3.20` downloads podman's and passes.
12. `dist/warden build --driver container ...` from `make build`'s `dist/` exits 1 and names finch, podman and
    docker; the drivers' folder is unchanged.

`windows-hyperv` also, with `BuildWardenHyperVService` installed (where `warden setup` made a durable network, every
build of the round names it, as `--network warden-dev`):

13. The driver picked is Hyper-V, from a file whose rename into place followed its `describe`.
14. `$A\warden.exe driver which --guest linux` exits 1 with a reason for each of the seven drivers.

**What the change after `c4e6d25` can reach** (review findings f1 to f5, head `7a06e589`): the scan that decides
whether a command downloads. That is every case that starts with `$D` empty: 1 and 3 to 6 on each host, 7 on
`macos-vz`, 9 to 11 on `linux-kvm`, 13 on `windows-hyperv`. Cases 2, 8, 12 and 14 download nothing and cannot change.
In case 1, also with `$D` empty: `$A/warden build -vh`, `$A/warden build --help=true` and `$A/warden --version build`
print the help or the version, and `$D` stays empty. `macos-any` runs whole, as `cmd/warden`'s tests changed.

## Firecracker's entry

Merged and served since 2026-12-28 22:58Z (registry PR 8, `v1.0.0-dev.1`): the `firecracker` workflow is green at
`c4e6d25` with the driver it downloads, and `linux-kvm` can run every case. `firecracker.yml` pins that version
and no digest: `warden` takes the entry's.

A `warden` released without a pre-release in its version takes no `-dev` driver: each driver needs such a
release first. program-land has to check it.
