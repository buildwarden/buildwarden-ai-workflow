# A build's input is named, never found: design

"The registry design" is buildwarden's `docs/design/driver-registry.md`, approved. Two kinds of driver
are meant below, and always told apart:

- **an old copy**: the drivers buildwarden still builds from its own tree. qemu, firecracker and
  hyperv are compiled into `warden`; container and vz are files beside it. All but hyperv's are
  frozen: their code does not change until K3b removes them;
- **a driver from its own repository**: `buildwarden-driver-container`, `-qemu` and the others.

## Decisions

1. **The brief's approach, unchanged.** The input is a Containerfile, or a script with an optional
   image; a Containerfile is for container guests only; the highest of five levels that sets anything
   is used alone; nothing is looked for. `WARDEN_IMAGE` becomes the build's image, the container
   driver's relay image takes `WARDEN_RELAY_IMAGE`, and `warden build` takes a directory only.
2. **`warden` alone resolves the input**, once the driver and guest are known, and before the driver's
   probe or anything is made. The rules are then the same for every driver, old copies included.
3. **A script in a container needs an image.** The registry design gives a script alone "the driver's
   default" image; VM drivers have one, and the container driver, old or new, has none. `warden`
   refuses it early, and a `FROM scratch` with it.
4. **An image alone, or an image beside a Containerfile, is an error.** Levels are not mixed, so an
   image alone has no script; and a Containerfile's image is its `FROM`.
5. **Every build prints which input it uses, and names any lower level it leaves unused.** Otherwise a
   level that is passed over whole, such as an old `WARDEN_IMAGE`, would be ignored in silence.
6. **The driver contract keeps both of its image fields, one per kind of guest**, and no message
   changes form. `start.image` is a VM guest's image, `start.base_image` a container guest's: the
   image named, or the Containerfile's `FROM`. The old container copy reads that field already, so it
   runs a script in an image without being changed.
7. **`capabilities.containerfile` leaves the contract.** `warden` reads it from no driver. The kit still
   prints it for a driver that sets it, because the frozen copies do; DRV-20 has it ignored.
8. **`warden` hands drivers the relay variable under its old name too, until K3b.** It never passes on
   the user's `WARDEN_IMAGE`. When `WARDEN_RELAY_IMAGE` is set, the driver's environment also has
   `WARDEN_IMAGE` with that value. The old container copy, and any container driver built before this
   item, reads only the old name; without this it would take the build's image for a relay, or ignore
   the new variable in silence.
9. **`--image` still takes for a VM what each driver takes today**: a file (vz: or a URL). A catalog
   name such as `ubuntu:24.04` is only a source for `warden image prepare`, which prints the file.

## How it works

```
resolve(selected driver, guest, command line, environment, config file):
    refuse a [path] that is a file
    levels := command line, environment, [build.driver.<driver>], [build.guest.<os>], [build]
    level  := the first that sets dockerfile, script or image; none -> refuse, naming the levels
    refuse, at that level only: dockerfile with script; dockerfile with image; image alone
    refuse dockerfile when the guest is a vm:
    refuse a file that is missing or is a directory
    image := the level's image, or the Containerfile's FROM
    container guest: refuse no image, scratch, or a value that is not an image reference
    print the input line
staging:
    a Containerfile is translated, and both forms recorded under inputs/, as today
    a script is staged as given; with neither, staging fails: no lookup, no empty script
start:
    vm: guest         image = the image or "",  base_image = ""
    container: guest  image = "",               base_image = the image
```

- A lower level is not checked (UX-08). A `[build.guest.<name>]` that is no guest's system, or a
  `[build.driver.<name>]` no driver can have, is refused when the file's levels are reached.
- `warden shell` has the same input as a build: it shows the environment of that build.

**buildwarden**: the above; the contract's text, schema and suite; the kit (`WARDEN_RELAY_IMAGE` beside
the old name, which the frozen copy declares; `containerfile` optional); `driver.StageBuildScript`
without its lookup. `linuxguest.RequestImage` stays for the old copies alone, and goes with them.

**buildwarden-driver-container**: takes the kit; reads `WARDEN_RELAY_IMAGE` and not `WARDEN_IMAGE`;
drops the capability. It needs nothing more to run a script in an image.

**buildwarden-driver-qemu**: takes the kit; the image is `start.image` or none: `FROM`'s catalog name
and `FROM`'s host path both go, and with none the build is a direct boot, or the prepared Windows
layer, as today; drops the capability.

**The old copies**, with none of their code changed:

| Old copy | With the new input |
|---|---|
| qemu, firecracker, compiled into `warden` | They run a script, with `--image` or their default. Their `FROM` lookup is still there and never reached, since `warden` sends a VM no `FROM` |
| container, beside `warden` | Runs a Containerfile as before, and now a script in an image. Takes `WARDEN_RELAY_IMAGE` by Decision 8; its own errors still call it `WARDEN_IMAGE` |
| vz, beside `warden` | Runs a script, as before |
| hyperv, compiled into `warden`, not frozen | Runs a script, as before; its row drops the capability |

**Merge order**: buildwarden, then the two drivers in either order. In between, a driver from its own
repository at its old kit works with the new `warden`; a new driver with an older `warden` is refused
by its schema, so both drivers' pages name the `warden` they need.

**Overlaps, for whoever merges second**: driver-release (buildwarden 218, driver-qemu 7) also edits the
kit's `describe` and driver-qemu's guide, and its native cases build `FROM alpine:3.21` with qemu: they
become a script with a prepared image. driver-install edits the same guide pages and registry design.
container-micro-drivers decides what `[build.driver.container]` and `WARDEN_RELAY_IMAGE` become for
its three names.

## What a user sees

**`warden build [directory]`**, and `shell`: the build context, by default the working directory.

| Level | Where |
|---|---|
| command line | `--dockerfile <file>`, `--script <file>`, `--image <image>` |
| environment | `WARDEN_DOCKERFILE`, `WARDEN_SCRIPT`, `WARDEN_IMAGE` |
| driver, guest system, project | `dockerfile`, `script`, `image` in `[build.driver.<name>]`, `[build.guest.<os>]`, `[build]` |

```toml
[build]
script = "build.sh"            # Linux and macOS guests

[build.guest.windows]
script = "build.ps1"

[build.driver.container]       # warden build --guest container:linux
dockerfile = "Dockerfile"
```

An empty variable or key is unset; an empty flag is an error. A relative path is taken from the
directory `warden` runs in, as every path in the file is, not from `[directory]`. The config file is
still the working directory's: `warden build ./project` does not read `./project/warden.toml`.

**The input line**, on stderr after the `driver:` line:

    [warden] input: Dockerfile (--dockerfile; not used: WARDEN_IMAGE, [build])
    [warden] input: script build.ps1 ([build.guest.windows]; not used: [build])
    [warden] input: script build.sh in alpine:3.21 (--script, --image)

**The errors**, all exit 1, before an output directory exists:

| When | ERROR | To fix |
|---|---|---|
| no input, VM | `nothing names what to build in vm:linux/amd64` | `name a script with --script, WARDEN_SCRIPT, or script in [build], [build.guest.linux] or [build.driver.qemu] of warden.toml; to build a Dockerfile, use --guest container:linux --dockerfile Dockerfile` |
| no input, container | `nothing names what to build in container:linux/amd64` | `name a Containerfile with --dockerfile, WARDEN_DOCKERFILE, or dockerfile in [build], [build.guest.linux] or [build.driver.container] of warden.toml; or a script and its image, as --script build.sh --image alpine:3.21` |
| both | `[build] in <file> sets both dockerfile and script` | `keep one of them` |
| image with a Containerfile | `--image does not go with --dockerfile: a Containerfile's image is its FROM` | `drop --image, or name a script with --script in place of --dockerfile` |
| image alone | `WARDEN_IMAGE names an image, and WARDEN_SCRIPT names no script to run in it` | `set WARDEN_SCRIPT too, or unset WARDEN_IMAGE; for the container driver's relay image, use WARDEN_RELAY_IMAGE`. For a flag or a table, the first half, in its terms |
| Containerfile, VM | `Dockerfile (--dockerfile) is a Containerfile, which builds only in a container, and this build runs in vm:linux/amd64 (this machine's own)` | `use --guest container:linux, or name a script with --script or in [build.driver.qemu] of warden.toml` |
| script alone, container | `build.sh (--script) needs an image to run in container:linux/amd64` | `name one with it, as --image alpine:3.21` |
| `FROM scratch` or none, container | `Dockerfile (--dockerfile) names no image to run its steps in` | `give it a FROM image` |
| not a reference, container | `the image "--platform=x" (Dockerfile's FROM) is not an image reference` | `name an image, such as alpine:3.21` |
| missing file | `the script build.sh ([build]) does not exist: <absolute path>` | `correct the path: a relative one is taken from the directory warden runs in` |
| `[directory]` is a file | `sub/Dockerfile is a file, and warden build takes a directory` | `give the directory, and name the file with --dockerfile or --script` |

Each names the flag, variable or table that set the value; the values above are examples. When a VM
driver was named, a fix that gives `--guest container:linux` also says to drop that driver's name.

**The qemu driver from its own repository**: `FROM` names no image any more. To build in Ubuntu:

    warden image prepare --driver qemu ubuntu:24.04      # prints the file
    warden build --driver qemu --script build.sh --image <that file>

Its refusals of an image lose the `(--image)` after the path, since a variable or the file may have
named it. The refusals about a `FROM` go.

**The container driver from its own repository**: `WARDEN_RELAY_IMAGE` where it said `WARDEN_IMAGE`,
messages included. `--script` and `--image` are no longer refused for a container.

**Breaks**, in the guide and the registry design:

| Before | Now |
|---|---|
| A `Dockerfile`, `Containerfile`, `build.sh` or `build.ps1` found in the directory | the "nothing names" error |
| `warden build <file>` | the directory error |
| A Containerfile in a VM, `FROM ubuntu:24.04` or a host path | the Containerfile error; `image prepare`, `--script` and `--image` |
| `WARDEN_IMAGE` as the relay's image | `WARDEN_RELAY_IMAGE` |

The guide says how someone with the old `WARDEN_IMAGE` finds out. With the input in `warden.toml`, the
build stops with the "image alone" error. With it on the command line, or in the environment with a
script, the build runs: the input line shows `not used: WARDEN_IMAGE` or the image in use, and the
driver's own line shows which relay runs. `warden doctor` does not notice.

Changed with it: the CLI, configuration, drivers, output, examples and getting-started pages, the
commands' help, `overview.md`, `architecture.md`, the README, and the registry design ("The build
input", "Breaks"); in the driver repositories, their guides and native cases. In `examples/`, the two
Windows directories' READMEs name `--script <dir>/build.ps1`, and the Containerfiles `--dockerfile`.

## Defaults and fallbacks

| Default | Overridden by |
|---|---|
| Input: none, and the build stops | the five levels |
| Image of a script in a VM: the driver's own, as today | `image` at the same level |
| Image of a script in a container: none, and the build stops | the same |
| `[directory]`: the working directory, as today | naming it |

No fallback: a level that is wrong stops the build, and no lower one is tried. Decision 8 is not one: it
gives the same value under both names.

## Security

- **A repository's `warden.toml` can now name the script, the Containerfile and the image**, when
  `warden` runs in it without `--config`. The file named may be any the user can read, and the build
  receives it. That is no new reach: a `build.sh` that is a link does the same today, as does a
  host-path `FROM` in qemu. The guide's "Building a repository you do not control" says it, and that
  a `--config` file, or flags, now fix the input as well.
- **An image name reaches the container runtime's command line**, now also from a key and a variable.
  `warden` refuses one that starts with `-` or holds a space or an unprintable character, the rule the
  relay image has. It covers `FROM` too, which is the second half of the held item workdir-in-context.
- **qemu keeps its check of an image's backing chain** for every image; it has one source fewer.
- The build link, the relay, and what a driver may do on the host do not change.

## Tests

- **The rule**, as tables over given levels, guests and drivers: each level winning whole; each error;
  a lower level that is wrong and not reported; the input line and its unused levels; a driver named
  by path using its own name's table.
- **No lookup**: directories holding each of the four file names, with nothing set, are refused for
  every guest, and no output directory is made.
- **Staging**: `TestStageBuildScriptPrecedence` protected the lookup's order and the empty script; both
  are removed by the brief, and it becomes the two forms and the refusal of neither.
- **What a driver is sent**: `image` and `base_image` per kind of guest; its environment with each of
  the two variables set, unset and both. The old copies' own tests pass unchanged.
- **The contract and suite**: a `describe` with and without `containerfile` is accepted. The suite sends
  `--base-image` to container guests and `--image` to VM guests, and refuses the other pairing.
- **CI on the old copies** names its inputs: `test-integration.sh` and `integration.yml` for container,
  which gains a script in an image; `firecracker.yml`'s Ubuntu build becomes `image prepare`, `--script`
  and `--image`, and still fetches a file of the context and an HTTPS page.
- **qemu's `make build-link`**: `direct`, `cached` and `image` stay, with every case; `cached` names the
  file `image prepare` cached with `--image`. The configuration `from-path` goes, as the form does, and
  so do its refusals: the external data file is refused with `--image` already, and the missing file
  is now asked of `--image`.

Native, at the item's heads. A "no-input check" is a build with nothing set in a directory that holds a
`Dockerfile` and a `build.sh`: it exits 1 with the error, and nothing is made.

- `macos-vz`, with buildwarden's `warden` and its old vz copy: one `warden.toml` with `[build]` and
  `[build.guest.windows]` scripts builds `build.sh` and prints the line; `--dockerfile` is refused; the
  no-input check.
- `macos-qemu`: with the driver from its own repository, a direct-boot build, then `image prepare
  alpine:3.21` and a build with `--script` and `--image` that fetches a file of the context, `warden
  inspect --verify-disks` on it, and `make build-link`; `--dockerfile` is refused, with no QEMU
  started. The first two builds again with the old copy compiled into `warden`.
- `linux-kvm`: the same with the qemu driver from its own repository; and with the old firecracker copy,
  a direct boot and a build with `--script` and `--image` of the file `image prepare ubuntu:24.04` gave.
- `container-any`: with the driver from its own repository, and again with the old copy: a build with
  `--dockerfile`; one with `--script` and `--image` and no Containerfile anywhere; the project of "What
  a user sees", which builds its `Dockerfile` with `--guest container:linux`; `WARDEN_RELAY_IMAGE`
  naming an image that does not exist stops at the relay; with `WARDEN_IMAGE` set and
  `--dockerfile`, the line says `not used` and the default relay runs. Once: a script alone and an
  image alone are refused, and the no-input check. With the new driver, `make build-link`.
