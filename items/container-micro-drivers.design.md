# The container driver is three drivers: design

"The registry design" is buildwarden's `docs/design/driver-registry.md`, approved ("Micro-drivers",
"Breaks"). Two things were both called the container driver, and this text keeps them apart:

- **the three drivers**: `finch`, `podman` and `docker`, built in `buildwarden-driver-container`;
- **the old copy**: `warden-driver-container`, which buildwarden still builds from its own frozen source
  and puts beside `warden`. It alone keeps the name `container`, until K3b removes it.

## Decisions

1. **The brief's approach, unchanged.** One file is the three drivers and takes its name, and so its
   runtime, from its file name. The built-in preference list ends `finch, podman, docker` in place of
   `container`. The three have no detection and no setting for the runtime. `--driver container` runs
   the old copy with its own settings, and `warden` never picks it by itself.
2. **`warden` gives the errors for the old settings**, not the drivers. The driver contract has a driver
   ignore every table but its own (DRV-C5), so a driver cannot refuse `[driver.container]`.
3. **An old setting is refused whenever one of the three runs**, even where the new key is also set. One
   rule is easier to explain than which of two keys wins.
4. **A driver's runtime is its name, and nothing else is asked.** `reap` and `attach` use it too, so the
   driver's state file goes. A stopped engine is met where a *named* runtime's is met today: at the
   build's first call to it, or in `doctor`. How the build runs after that does not change.
5. **`warden clean` tells the driver of every build this user has running, whatever its driver**
   (`keep_ids`, DRV-58). Two names can now share one runtime: the old copy and `podman`, for example.
   Today `clean` lists only the builds of the driver it runs, and would remove the other's live build.
   The driver conformance suite's own `clean` does the same (Jeff, 2026-12-28, q1).
6. **Another user's live builds are still seen by their processes.** The three look for a waiter under
   `warden-driver-finch`, `-podman`, `-docker` or `-container`. The old copy looks for its own name only
   and cannot change, so its `clean` can remove another user's running build of the three on a shared
   runtime. The guide says so.
7. **`container` in a preference list someone wrote is still used.** They named it; "by itself" is about
   the built-in list. Examples no longer show it there.
8. **The common multi-call part is the kit's**: a `main` that takes the names a file may have and gives
   the driver for the one it has. An unknown name is refused for every command.
9. **The contract's version 1 changes in place**, its document first ("How it works").

## How it works

**The driver's file**

```
name := base name of the path it was started as, less "warden-driver-" and, on Windows, ".exe"
name not finch, podman or docker -> refuse every command, exit 1, listing the three
describe: name; guests container:linux/<arch>; external.executables [name];
          external.instructions, the guide's "Requirements"
runtime := name
probe, doctor: name not on PATH -> refused. The guest files, the relay's settings and the engine's
          place (this machine) are checked as today
build:    first engine call, the runtime's check, 10 s; finch's stopped VM is started as today
clean, reap, attach: on that runtime; finch's VM is never started
```

A link named `warden-driver-podman` is `podman`, whatever file it leads to. Detection, its timeouts and
"too slow" messages, and `runtime_former.go` with its words for old values, go with the setting.

`make build` writes `dist/warden-driver-finch`, `-podman` and `-docker`, the same bytes, and no
`dist/warden-driver-container`; it removes one an earlier build left, which `warden` would find.

**warden**, once the driver is selected and before it is probed:

```
build, shell, doctor, clean with finch, podman or docker:
    any old setting of the table below is set -> refuse, naming each
build, shell: at the input's driver level, [build.driver.<name>] not set
    and [build.driver.container] set -> refuse
```

`WARDEN_RELAY_IMAGE` stays one variable: it is `relay_image` of whichever of the three runs, and of the
old copy.

**The contract and the kit** (buildwarden): the built-in list; DRV-58 as Decision 5; DRV-C9 and "Old
names": `WARDEN_RELAY_IMAGE` sets `driver.<name>.relay_image` for `finch`, `podman`, `docker` and
`container`, and `WARDEN_CTR_CLI` and the two old names are the old copy's alone; the worked example. No
message or schema changes. The kit and `warden` hold the same.

**Merge order**: buildwarden, then buildwarden-driver-container, whose kit pin moves to it. In between,
that repository's driver still works at its own pin, as `container`.

**Overlaps, for whoever merges second**: driver-install edits the contract, `driver list`, the drivers
and CLI pages; its not-found error, with `warden driver install <name>`, then serves the three names.
container-release makes one registry entry per name from this one file, as driver-release has it.

## What a user sees

**Which driver runs.** `warden build --guest container:linux` uses the first of `finch`, `podman` and
`docker` whose driver and program are both installed, and says so:

    [warden] driver: finch for container:linux/arm64 (driver: first that fits; guest: --guest)

It looks at what is installed, not at what runs. With Podman installed but stopped and Docker running, it
picks `podman` and stops:

    [warden] ERROR: container runtime podman is installed but not running (`podman version --format '{{.Server.Version}}'` failed)
      To fix: start its machine: podman machine start (or podman machine init the first time), or choose another of finch, podman and docker with --driver; warden doctor --driver podman checks it

finch and docker get the same ending. finch's stopped VM is still started.

**A named driver whose program is missing**:

    ERROR: driver "podman": podman is not on PATH
    To fix: see https://github.com/buildwarden/buildwarden-driver-container/blob/main/docs/guide.md#requirements

**Nothing fits a Linux container.** `warden` as installed today has only the old copy, so a build that
asks for a container and names no driver now stops. Its error lists the candidates, the three as `not
installed`. The fix names, once, what to install, and the old copy when it is there:

    To fix: install the driver of the runtime you have: warden-driver-finch, warden-driver-podman or
    warden-driver-docker (https://github.com/buildwarden/buildwarden-driver-container), ask for another
    guest with --guest, or name a driver with --driver; --driver container runs the old copy that came
    with warden

Where one of the three is installed and its program is not, the program and its page are named as well,
as for any driver.

**The settings**

| Old | With finch, podman or docker | With `--driver container` |
|---|---|---|
| `--runtime <r>` | an error: `--driver <r>` | as today |
| `WARDEN_CTR_CLI`, `[driver.container] cli`, `[runtime] cli` | an error: `--driver <r>` | as today |
| `[driver.container] relay_image`, `[runtime] relay_image` | an error: `[driver.<name>] relay_image` | as today |
| `[driver.container] start_finch_vm` | an error: `[driver.finch] start_vm` | as today |
| `[driver.container] relay_source`, `relay_shapes`, `relay_verify` | an error: the key in `[driver.<name>]` | not read, as today |
| `[build.driver.container]` | an error: `[build.driver.<name>]`, when the build's input would come from there or a lower level | as today |
| `WARDEN_RELAY_IMAGE`; `[driver]`'s common keys | read, unchanged | as today |

`cli` and `start_finch_vm` written in the driver's own table, as `[driver.finch] start_finch_vm`, are
refused the same way. `start_vm` is finch's alone. The errors, exit 1, before anything is made:

    ERROR: podman does not read the settings of the old container driver:
      WARDEN_CTR_CLI: unset it, and name the runtime as the driver, as --driver docker
      [driver.container] relay_image in /src/app/warden.toml: write it as [driver.podman] relay_image
    To fix: change each as its line says, or run the old copy with --driver container

    ERROR: unknown flag --runtime for driver "finch"
    To fix: name the runtime as the driver: --driver docker

    ERROR: [build.driver.container] in /src/app/warden.toml is the input of the old container driver, and this build uses podman
    To fix: write it as [build.driver.podman], or as [build] for every driver

The runtime in a fix is the value that was set when it is one of the three, else `finch, podman or
docker`; no other value is repeated. A file that has to serve the old copy and the three needs a second
file, given with `--config`.

**A file under another name**, `warden-driver-container` included. `warden` shows it as the driver's last
output:

    [warden] driver: this file is the driver finch, podman or docker, by its name, and it is named warden-driver-container
      To fix: name it warden-driver-finch, warden-driver-podman or warden-driver-docker

**`warden driver list`** has a row for each of the three, and `container` last, with a line beneath it when
it is found: `the old container driver, used only when named: finch, podman and docker replace it`.
`--json` gains nothing. `warden driver which` lists the three and never `container` unless it is named or
in a configured list.

**`warden doctor --driver <name>`** prints `container runtime: <name>` and the rest as today; finch's note
names `[driver.finch] start_vm`. **`warden shell`**'s refusal gives `warden shell --guest container:linux`.
**`warden clean`** cleans one runtime: `--driver podman` what container builds left in Podman.

**The driver's repository**: `make driver-conformance` and `make build-link` take `RUNTIME=finch|podman|
docker` and stop without it (`DRIVER=<file>` still names a file for the first).

**Pages.** buildwarden: CLI, configuration, drivers, output, first build, installation, the README,
`overview.md`, the registry design's "Breaks" and the commands' help. Each says "the old copy" where it
means `--driver container`, and installation says how to get the three. The driver's repository: its
guide, `how-it-works.md`, README and AGENTS.md.

## Defaults and fallbacks

| Default | Overridden by |
|---|---|
| The built-in list: `vz, hyperv, firecracker, qemu, finch, podman, docker` | `[drivers] prefer`, `[drivers.guest.<os>] prefer`, `WARDEN_DRIVER_PREFER`, as today |
| `[driver.finch] start_vm`: true, as `start_finch_vm` was | the key |
| The relay: the pinned release, as today | `relay_source`, `relay_image`, `WARDEN_RELAY_IMAGE` |

Removed: the driver's own choice of the first runtime that answers. No fallback: a driver whose runtime is
stopped is not replaced by another, and the old copy never stands in for the three.

## Security

The boundaries do not move: the namespaces, the rules, the privileged sidecar, the relay and the build
link's checks are the same code for the same runtimes. What changes near them:

- The runtime's program is one of three fixed names from the file's own name. No flag, variable or file
  reaches that choice any more, so a repository's `warden.toml` can choose among them only by naming a
  driver, which the selection line shows.
- `clean` removes containers by force. Decision 5 keeps it off this user's live builds, and Decision 6
  states the one case left open, which ends with the old copy.

## Tests

- **The kit**: each name, with `.exe` and through a link; another name refused by every command, listing the
  three; `describe`, and the statement of a release, for each name.
- **The driver**: each runs its own program with the other two on `PATH` and running; program absent, engine
  stopped, finch's VM in each state with `start_vm` true, false and unset; `podman` declares no `start_vm`;
  a live waiter under each of the four driver names is kept. The static tier runs on all three names. The
  tests of detection, of the setting's levels and of its old values go with what they test.
- **warden**: the built-in list on each host; `container` never picked with only it installed, and picked when
  named or in a configured list; each row of the settings table for each of the three, for `container`,
  and for `qemu`, which reads none of them; each error's text; `keep_ids` with live builds of two drivers.
- **buildwarden's CI**: `integration.yml` stays on the old copy. Its two builds that name no driver now
  name it. That a container guest picks the driver by itself moves to the driver's CI; here `driver
  which --guest container:linux` exits 1 with only the old copy there.
- **The driver's CI**: the conformance and build-link jobs run with `docker` and with `podman`, and one build
  names no driver and must use `podman`, both being installed.

Native, with buildwarden's `warden` and old copy at its head, and the three files first on `PATH`. The
evidence keeps `driver list`, `driver which --guest container:linux --json` and each `driver.json`.

- `macos-finch`: a build with `--guest container:linux` and no driver named uses finch and says so. With
  finch's VM stopped: `start_vm` unset starts it, false stops with the error, and `doctor --driver finch`
  starts nothing.
- `container-any`, for each runtime the machine has, by its driver's name: a build, its `inspect`, `doctor`,
  `clean`, and `make driver-conformance` and `make build-link` with `RUNTIME`. On Windows the files are
  `.exe`.
- Both, once: `--driver` with a runtime that is not installed, where there is one, else with a `PATH` that
  lacks it; the two old settings `WARDEN_CTR_CLI` and `[driver.container] relay_image` refused, and
  `--runtime`; the file as `warden-driver-container` refused; an installed runtime stopped, where the
  session may stop it, gives the error above.
- Both, once: `--driver container` still builds with the old copy and its `--runtime`. With a build of it
  and one of the new driver running on one runtime, `clean` of each driver leaves both to finish.
- The driver's own cases of its AGENTS.md run by driver name, and are rewritten there for it. The
  comparison with the old copy keeps the outcome and drops the wording.
