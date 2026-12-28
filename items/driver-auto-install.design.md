# driver-auto-install: design

One repository, `buildwarden/buildwarden`, one PR to `program/componentization`. "The registry design" is
its `docs/design/driver-registry.md`. Two kinds of driver share a name, and this text keeps them apart:

- a **separate driver**: the program `warden-driver-<name>` from the driver's own repository, which a
  registry lists and `warden` downloads;
- an **old copy**: what this repository still builds from frozen source. `qemu`, `hyperv` and
  `firecracker` are compiled into `warden`; `container` and, on a Mac, `vz` are files beside it.

## Decisions

1. **The brief's approach, with Jeff's word of 2026-12-28 on `container`.** `install = "auto"` is the
   default: `warden` picks a driver as before and, when it is not installed, says so and downloads it.
   `never` turns that off. BuildWarden's registry is the default. No old copy counts as installed, that of
   `container` included: the separate `finch`, `podman` and `docker` drivers take its place.
2. **Installed drivers first, then the registry.** `warden` picks among the installed drivers as today;
   only when none fits does it ask the registry, in the same preference order. So a build that an
   installed driver can run contacts no registry, on any machine and after any `clean --cache`; and when a
   new driver becomes the default, someone who already builds with an installed one keeps it (Jeff,
   2026-12-28). The price: with qemu installed and the `firecracker` program there, a build stays on
   qemu, though Firecracker is earlier in the list. This differs from the registry design's "Selection",
   which goes through the list once and counts a driver that is only listed like an installed one; that
   text changes.
3. **A build that needs the registry reads it, not `warden`'s copy** of what it said. By Decision 2 this
   happens only when a download comes next, or nothing fits. A copy would hide a newer driver, or one
   published since, for ever. The copies stay for `outdated` and `upgrade`. This too changes the registry
   design ("A build reads the copy").
4. **Only commands that put a driver to work download one**: `build`, `shell`, `setup` and `image
   prepare`. `doctor`, `clean`, `driver which`, `driver list`, `image list`, `image verify`, `warden
   <driver> ...` and any `--help` never do: looking at a machine does not change it.
5. **A driver is checked against its registry entry before it is downloaded.** For a build that is the
   same rule as for an installed one: host, guest, contract version, and what must be on the machine. So
   nobody downloads the qemu driver to be told that QEMU is missing.
6. **`WARDEN_REGISTRIES` replaces the default whole, also when it is set and empty**: then there is no
   registry, and what needs one stops. An empty value taken for "unset" would send a company whose variable
   came out empty to the public registry without a word.
7. **`WARDEN_DRIVER_INSTALL` replaces `[drivers] install`**, as the registry design has it. So whoever runs
   `warden` decides last: a repository's `warden.toml` cannot turn downloads on where the environment says
   `never`.
8. **Under `sudo` nothing is downloaded.** `sudo warden` runs the driver that the user who called `sudo`
   installed, as today. When there is none it stops and gives the command to run without `sudo`:
   downloading would leave root's files in the user's folder, for which `warden driver install` already
   refuses. Root logged in as itself, and `sudo` with `WARDEN_DRIVER_DIR` given to it, download as anyone.
9. **No old copy is looked up, so none runs, is listed or is fallen back to.** Those compiled into
   `warden` stay as code, reached by their own unit tests only, until old-drivers-removal. `make build`
   writes the old `container` copy, and on a Mac the old vz one, to `dist/old/`, no longer beside `warden`,
   and removes the ones an earlier build left there. Any other file beside `warden` or on `PATH` counts as
   installed, as now.
10. **The name `container` is retired.** Wherever a driver is named by name, `warden` refuses it, before
    any lookup and whatever file has that name, with an error that names finch, podman and docker. It picks
    none of the three for the user: they may differ, and which runtime to use is theirs to say. A
    preference list that holds the name is refused too, not passed over. A *path* is used as given, as for
    any driver (DRV-4); that is how this repository's own tests reach the old copy, and no message or
    guide page offers it.
11. **A release no longer carries the old copy**: `.goreleaser.yaml`, `install.sh`, `make release-build`,
    and `release.yml`'s job that pushes the copy's two support images, which nothing else uses, with the
    variables that name them there and in `main.yml`. The other files of the archive stay for
    old-drivers-removal. `install.sh` does not delete a `warden-driver-container` that an earlier install
    left: the file does nothing, and the upgrade note says it can be deleted.
12. **`--driver <name>@<version>`**, which driver-install left to this item: that version or an error.
    `WARDEN_DRIVER` and `[runtime] driver` take it too; preference lists take names alone.
13. **Installing is `warden driver install`'s own code**: its lock, digest check, `describe` check, rename
    and messages. A build adds when to call it, and no second way to install.

## How it works

```
choose(command, configuration):
    refuse what needs no driver to refuse: [drivers] registries or dir, a bad install value,
        the name container, as the driver or in the preference list in effect,
        the old container settings for a driver named finch, podman or docker
    if a driver is named:
        look it up: PATH, the drivers' folder, beside warden; a path is used as given
        found: use it as today; if a version was asked for and its describe gives another, stop
        not found: entry := the registry's, of that version, or the newest that qualifies
                   for build and shell, stop unless the entry fits
    else:
        go through the preference list over the installed drivers; the first that fits
        none fits: through the list again, reading for each name that is not installed
                   its registry entry (the newest that qualifies); the first that fits
        still none: stop, with every name's reason
    if the driver is only an entry:
        build, shell, setup, image prepare: install it, then look it up again and go on
        driver which: say what would be downloaded
        doctor: stop, and say how to install it
```

- "The registry" above is read only when `install` is `auto` and this is not `sudo`. Otherwise a driver
  that is not installed is just that, and the error says how to get it.
- `clean` and `--help` never read it.
- "Qualifies" is `driver install`'s rule: for this host, not withdrawn, a contract version `warden`
  speaks, and no pre-release unless `warden` is itself one or built from source. A registry that has the
  name and nothing that qualifies, or no registry that has it, passes the name over with that reason.
- A registry that fails stops the command. The next name, the next registry or an old copy is never tried
  in its place. The same holds for a failed download, digest or `describe` check.
- All of this happens in the scan before the command line is parsed, since only the driver knows its own
  flags. It installs only once the scan has found one of the four commands, and `--help` or `-h` is not on
  the line. A mistyped flag is thus reported after the download; the driver stays installed.
- The build's ID, lock, record and output directory come after, so a stopped download leaves none.
  `--timeout` does not count it. Ctrl-C ends it with exit code 130 and removes what was fetched.
- **Two builds at once** that need the same driver: the second waits at the folder's lock, finds the
  driver there, and uses it without a download. The folder's lock is not held while a build runs.
- On Windows the rename into place is tried again for a few seconds when access is denied, since the file
  was run a moment before. This is the saved idea driver-upgrade-windows-rename-denied, which would
  otherwise fail first builds.
- **`clean`** with no driver installed that fits, and none named, has no driver to call: it says so, still
  does `--cache`, and exits 0. A named one that is not installed is an error. What a build of an old copy
  left is cleaned by the separate driver of that name, once installed, as today when both are there. For
  the old `container` copy that is the driver of the runtime it used: its `clean` already removes such a
  build's containers, networks and work directory. `warden` itself, when it cleans with any of the three,
  also removes the stage directory, record and lock of each dead `container` build, and calls no `reap`
  for it, as the file its record names may be the old copy.
- **`driver.json`**, on the build that downloaded, records where from. No record is kept in the folder,
  so later builds have the version and digest alone, as today.

Texts that change with it: `specs/driver-contract/v1.md` (Selection, the first condition of "fits"; DRV-4,
5, 6, 11 and 38; no message and no schema, so the commit carries the `Tier1-Allow` trailer for RELAY-05, as
driver-selection's did), the registry design ("Selection", "The cache", "Install", its tables), the guide
(installation, `cli.md`, `configuration.md`, `drivers.md`, `output.md`, corporate networks), `overview.md`,
README, CONTRIBUTING (its quick check names the old copy by path), `testing.md`, the commands' help, and
the profile's `macos-vz` check, whose file moved. In the contract, Selection says that `warden` refuses the
name `container`, and the paragraph on that driver's old names says it is no longer run by name. In the
registry design, "Micro-drivers" and the "Breaks" rows on `container` lose their "until the old copy is
removed". The guide no longer describes old copies as something that runs: "Settings of the old container
driver" keeps what to write in place of each setting, and the rest about `--driver container` goes, but for
the upgrade note. It does not assume that a project's author wrote `warden.toml`: that is often who runs
the build machines.

## What a user sees

| Setting | Values |
|---|---|
| `[drivers] install` | `"auto"` (default) or `"never"` |
| `WARDEN_DRIVER_INSTALL` | the same, in place of the key; empty counts as unset |
| `WARDEN_REGISTRIES` | in place of `https://buildwarden.github.io/buildwarden-registry`; set and empty, no registry |
| `--driver`, `WARDEN_DRIVER`, `[runtime] driver` | also `<name>@<version>`, the version in full |

The default registry also serves `warden driver install`, `refresh`, `outdated` and `upgrade`.
`install = "never"` does not limit those commands: someone typed them.

**A first build**, all on stderr. The next one has only the first two lines and its own.

    [warden] config: none
    [warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
    [warden] vz is not installed: downloading it ([drivers] install = "never" turns this off)
    [warden] registry: https://buildwarden.github.io/buildwarden-registry
    [warden] downloading vz 1.0.0-dev.1 for darwin/arm64 from https://github.com/buildwarden/buildwarden-driver-vz/releases/download/v1.0.0-dev.1/warden-driver-vz-darwin-arm64
    [warden] installed vz 1.0.0-dev.1: /Users/ana/Library/Application Support/warden/drivers/warden-driver-vz

The `config:` line is today's. The three install lines are `driver install`'s. They are printed with
`--quiet` too, which is about the build's output.

**`driver.json`** gains, on that build only, `"installed_from": {"registry": "...", "location": "...",
"digest": "sha256:..."}`, the first two as the messages show them and `digest` empty when the entry has
none. `found` is `installed`. `linked` is no longer written.

**`warden driver which`** shows a driver that is only listed as `fits (would download 1.0.0-dev.1 from
<registry>)` and exits 0. In `--json` its candidate has `found` `"registry"`, an empty `path`, and the new
members `version` and `registry`, which are empty for every other candidate.

**`warden driver list`** never reads a registry. The row of `container` goes, and a file of that name is
shown only when it is named by path; with the name selected, the line under the table says it cannot be
used, with the error below. The rows of `qemu`, `hyperv` and `firecracker` say `not found` where none is
installed; the words "compiled into warden" and `linked` go, there and from `install` and `uninstall`.

**`container`**, exit 1 on every command that selects a driver, with nothing looked up, downloaded or made:

    [warden] ERROR: --driver is "container", which warden no longer runs: it is now three drivers, finch, podman and docker, each named for its container runtime
      To fix: name the runtime you have, as --driver docker; or name no driver and ask for a Linux container with --guest container:linux

The other places change only the start of the error and the example: `WARDEN_DRIVER is "container"`, as
`WARDEN_DRIVER=docker`; `[runtime] driver in <file> is "container"`, as `driver = "docker"`. A command
without `--guest` says `WARDEN_GUEST=container:linux`. A list, `[drivers] prefer`,
`[drivers.guest.<os>] prefer` or `WARDEN_DRIVER_PREFER`, says `<place> names "container", which ...`, and
its fix is `write the ones you have of finch, podman and docker in its place`. `container@<version>`, and
`warden driver install container`, get the same error. It comes before the one for `--runtime`, which none
of the three has.

**The old container settings** (`WARDEN_CTR_CLI`, `[driver.container]`, `[runtime] cli` and `relay_image`,
`[build.driver.container]`) are refused as today when finch, podman or docker runs, each with what to write;
other drivers pass them over, as today. The fix loses its second half, `or run the old copy with --driver
container`, and so does the error when nothing fits a container guest.

**Errors**, exit 1, nothing downloaded unless said:

| When | Error | Fix |
|---|---|---|
| Nothing fits | today's list; for a name that is not installed the reason is its entry's, as `firecracker is not on PATH`, `runs on darwin/arm64, not linux/amd64`, `no registry has it`, or `<registry> has none this warden can install here` | today's: what to install, with the entry's instructions |
| A named driver's entry does not fit | `driver "qemu": qemu-img is not on PATH` | the entry's instructions |
| `never`, named | `driver "qemu" is not installed, and [drivers] install is "never" in <file>` (or `WARDEN_DRIVER_INSTALL is "never"`), then where it looked | `warden driver install qemu` |
| `never`, not named | `no installed driver fits <guest>`, each reason, and the same words on `never` | `warden driver install <name>`, for a driver that runs that guest |
| `sudo`, named | `driver "firecracker" is not installed for ana, and warden downloads no driver under sudo` | `warden driver install firecracker`, without `sudo`, then this command again |
| `sudo`, not named | `no installed driver fits <guest>`, each reason, and the same words on `sudo` | `warden driver which`, without `sudo`, says which to install |
| No network, or a registry that does not answer or is not valid | `no installed driver fits <guest>` or `driver "qemu" is not installed`, then the registry file's address and what happened, as `no such host` | connect this machine, set `WARDEN_REGISTRIES` to a registry it can reach, which can be a directory, or install the driver ahead of time |
| `WARDEN_REGISTRIES` is set and empty | `no driver registry is configured` | today's, or unset it to use BuildWarden's |
| Only pre-releases, for a released `warden` | each version, and `a pre-release, which is installed only by its number` | `warden driver install qemu@1.0.0-dev.1` |
| The digest or `describe` differs from the entry | `driver install`'s errors; the download is deleted | tell the registry's operator |
| Another version than asked for | `--driver qemu@1.0.0: <file> is qemu 1.0.0-dev.1` | `warden driver install qemu@1.0.0` replaces it; for a file on `PATH`, beside `warden` or given by path, remove it or leave out the version |
| `doctor`, and the driver is not installed | `doctor checks an installed driver, and vz is not installed: a build here would download vz 1.0.0-dev.1` | `warden driver install vz`, then `warden doctor` |
| `clean --driver qemu`, not installed | `driver "qemu" is not installed` | `warden driver install qemu`, then clean again |
| Another value of `install` | the place and the value | `auto` or `never` |

A driver's flags in `--help`, when none is installed: `Flags of the driver: not shown: vz is not
installed`.

**What changes for someone who configured nothing**, which the guide's upgrade note says:

- `qemu`, `hyperv` and `firecracker` mean the separate drivers. The first build downloads one.
- `container`, for those who named it, stops with the error above. A `warden-driver-container` that an
  earlier install left beside `warden` is not used, and can be deleted.
- On Windows the separate Hyper-V driver needs its service, `BuildWardenHyperVService`, which someone
  installs once, elevated. The old copy built without it. Until then a build stops with its instructions.
- On Windows for Arm nothing fits: only the old qemu copy ran there.

## Defaults and fallbacks

| Default | Overridden by |
|---|---|
| `install`: `auto` | `[drivers] install`, then `WARDEN_DRIVER_INSTALL` |
| Registry: `https://buildwarden.github.io/buildwarden-registry` | `WARDEN_REGISTRIES`, whole, also when empty |
| Which driver: the first installed one that fits, else the first listed one that fits | `--driver`, `WARDEN_DRIVER`, `[runtime] driver` |
| Which version: the installed one, else the newest that qualifies | `<name>@<version>` |
| Pre-releases qualify only for a `warden` that is one, or is built from source | `<name>@<version>` |

Asking the registry after no installed driver fits is part of the selection, made before anything runs; it
answers "not installed", never a failure. No fallback, and no alias for `container`: no old copy, other
registry or other driver stands in for one that failed.

**`warden`'s own version.** Every published driver is a `1.0.0-dev.1` today. The program's `warden` is a
`-dev` build and takes them. A released `warden` does not, and would find nothing: each driver needs a
release without a pre-release before `warden` has one. That is program-land's to check.

## Security

A command now downloads a program and runs it with the user's rights without anyone naming it. The
boundaries between the host, the relay and the build do not change.

- **Who chooses the program**: the operator of the registry, which is BuildWarden's unless the environment
  names another. No config file names a registry, the folder or a file. A cloned repository's
  `warden.toml` can choose which driver of that registry runs, and which version, a withdrawn one included,
  whose reason is then shown. It can also set `install = "auto"`; `WARDEN_DRIVER_INSTALL=never` outranks it.
- **What is checked**: a digest, when the entry has one, at install only and before the file is run; a
  mismatch deletes the download. BuildWarden's registry refuses an entry without one. An entry of another
  registry without one is installed unchecked and `warden` says nothing of it (REG-27, Jeff 2026-12-14).
  Nothing is signed: the digest shows the file is the one listed, not who made it.
- **`sudo`** downloads nothing. `sudo warden` still runs a file from a folder its user can write to, as
  Jeff accepted on 2026-12-27.
- The separate drivers replace old copies that no longer get security fixes.

## Tests

- **The selection**, as tables over given hosts, installed drivers and registries: an installed one that
  fits with a registry that must not be asked; an installed one later in the list than a listed one; a
  listed one that does not fit passed over; a registry that fails at each name; a named one, with and
  without a version; each reason.
- **`container` is refused** at each place that can name it and by each command, with a file of that name on
  `PATH`, installed and beside `warden`: the exact error, nothing run, no registry read. `clean` with
  `podman` removes the files of a dead `container` build and keeps those of a live one.
- **The commands**, with stand-in drivers in a directory registry and over `https`: every line and error
  above; the four commands download and each other one leaves the folder as it was; `--help` reads nothing;
  a second build reads nothing; a digest that differs leaves nothing; two builds at once make one download;
  Ctrl-C; `never` and `sudo` at each place; the environment against the file; `driver.json`.
- **No old copy runs**: with nothing installed, `--driver qemu` under `never` stops, on every system; so
  does `--driver vz` beside what `make build` leaves on a Mac.
- **The old container copy in this repository's tests** is named by its file,
  `dist/old/warden-driver-container`, and its cases keep what they check: `test-integration.sh` (one
  variable at the top; its F9 case copies the file and names the copy), `integration.yml`, the default
  `DRIVER` of `make driver-conformance`, and `cmd/warden`'s tests that run it. A test that only needs some
  driver by name, in a config file or a list, uses a stand-in. So the Go relay and the contract's suite
  keep a real container run while their code is here, and old-drivers-removal, whose brief moves these
  tests to the released Docker driver, changes the same few places.
- **Nothing here downloads by accident.** `cmd/warden`'s tests, `test-integration.sh` and the workflows
  that run `warden` set `WARDEN_DRIVER_INSTALL=never`; a test of `auto` names its own registry. The
  conformance suites run a driver's file or a client with its own registries, and need no change; a
  driver's repository names its file by path, which never downloads. One live test (`WARDEN_LIVE_TESTS=1`)
  reads the default registry and finds a valid `qemu` file there; it fetches no driver.
- **`firecracker.yml`** tested the old copy compiled into `warden`, which nothing can run any more. Its
  cases stay as they are and run the separate driver, installed by one step, `warden driver install
  firecracker@<version>`, a version the workflow pins. The steps that build the old copy's boot files go.
- `test-integration.sh`'s cases that name `qemu` or `hyperv`, to show that a project's program is not run,
  keep that check; what they expect of the exit code follows from the driver not being installed.

**Native.** Each host needs its driver in the published registry: vz, Hyper-V and qemu are there;
Firecracker's and podman's entries must be merged before `linux-kvm`'s round. "Alone" is `dist/warden`
copied into an empty directory, a `PATH` with no `warden-driver-*`, and `WARDEN_DRIVER_DIR` an empty
directory of the round. Each build names its script. On every host, with nothing else configured:

1. Alone: `warden driver which`, `warden doctor` and `warden clean` each leave the folder empty; then
   `warden build` prints the lines above, downloads from the default registry and passes. The file's digest
   is the entry's, and `driver.json` has `installed_from`.
2. The same build with `WARDEN_REGISTRIES=https://registry.invalid`: it passes and names no registry.
3. An empty folder and `install = "never"` in `warden.toml`: the build stops with the `driver install`
   line and the folder stays empty. That line is run, and the build then passes.
4. An empty folder and that unreachable registry: the error and its fix; nothing is left.
5. A directory registry with the published entry and one digit of its digest changed: the build stops, and
   the folder holds no driver and no scratch directory.
6. Two builds started at once on an empty folder: one download, and both pass.

- `macos-vz`: vz is picked; the downloaded file runs a VM, so its signature and entitlement held. From
  `make build`'s own `dist/`, `warden driver which` does not give the old vz copy.
- `linux-kvm`: Firecracker is picked. Also `sudo warden doctor --driver firecracker`, with the user's
  default folder (moved by `XDG_DATA_HOME`, `HOME` kept): refused when empty, nothing left by root; after
  `warden driver install firecracker` it runs that file. `--driver qemu` downloads the separate driver and
  a build passes; `--guest container:linux` downloads podman's and passes; from `make build`'s `dist/`,
  `--driver container` stops with its error and leaves the folder empty.
- `windows-hyperv`: Hyper-V is picked, with its service registered. `warden driver which --guest linux`
  exits 1 with every reason.
