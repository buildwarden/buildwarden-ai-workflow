# A VM image by name, prepared when it is missing: design

Two kinds of driver are meant below, and always told apart:

- **an old copy**: a driver buildwarden still builds from its own tree, compiled into `warden` (qemu,
  firecracker, hyperv) or beside it (container, vz). Its code does not change here;
- **a separate driver**: one from its own repository, as `buildwarden-driver-qemu` is.

## Decisions

1. **The brief's approach, unchanged.** A VM build takes an image by name, uses the copy prepared for
   it, or prepares it first and says so. It prepares nothing in the brief's six cases, and each stop
   says what to do. Only names of the driver's own list are fetched automatically.
2. **A driver states its list in `describe`** (`capabilities.images`). `warden` can then tell a name
   from a file, and refuse a vague or mistyped one with the names it could have been, for every driver
   alike. A driver with no list takes files only, as today.
3. **A name is an exact member of that list; any other value is a file.** Nothing depends on what the
   directory holds: a file that has a listed name is written `./ubuntu:24.04`.
4. **`warden` prepares, with the driver's `image-prepare`, before the build starts.** The build's time
   limit, lock and output directory begin after it, and the driver gets the path of a file, as it does
   today. A driver has one way to prepare, whoever asks for it.
5. **The host is checked before anything is downloaded.** `run` is probed first, told that its image is
   still to come, so that a missing program or a bad setting does not cost a download.
6. **The qemu driver's list is `alpine:3.21`, `debian:bookworm`, `ubuntu:22.04` and `ubuntu:24.04`**, for
   Linux guests, on both architectures. `ubuntu` and `ubuntu:latest` are not on it: what they mean
   changes with the driver's version, so a build refuses them as too vague. `warden image prepare`
   takes every source it takes today.
7. **A separate driver states a default image only where a build with none named needs one prepared.**
   qemu states none: a Linux guest is a direct boot, and a Windows guest needs the user's install ISO,
   which its present refusal says how to give.
8. **The old copies take no names**, and the refusal says so, with the two ways on. Their
   `image prepare` cannot say whether an image is already there without fetching it, and they go with K3b.
9. **An automatic update that cannot be checked stops the build.** Who turned it on asked for the newest
   image; building in an older one would be a silent substitute.
10. **Two builds that need the same missing image prepare it once.** The second waits, and says so.
    Today two downloads of one image write the same temporary file.
11. **A build boots the image it recorded.** An update puts a new file in place of the old one by a
    rename, never writing into it. When that happens between a build's record of its image and its VM's
    opening it, the build stops and says to run it again.
12. **When the connection to the relay ends, `warden` waits up to 10 seconds for the driver's own error**
    (Jeff, q1, 2026-12-28), for every driver, the old copies included. A driver that cannot go on stops its
    relay before it speaks, so decision 11's error would otherwise be hidden behind `lost the connection to
    the relay`. The driver's `failed` or `exited` then says why the build failed; with neither, the lost
    connection does, up to 10 s later than before. The contract's DRV-54 says so.

## How it works

```
image(selected driver, guest is a vm, input.image, settings):
    listed := the driver's images for the guest's system
    if input.image is in listed:                       source := it
    else if input.image is empty and listed has a default:   source := ""
    else:
        refuse a value with no path separator that names no existing file
        return input.image                             # a file, or none: as today
    ready := image-prepare{os, source, for_build, probe}         # a path, "", or a refusal
    refuse when ready is "" and preparing is off
    probe run with the path; or, when ready is "", with image_pending
    if ready is "" or auto-update is on:
        say so; ready := image-prepare{os, source, for_build, update}
    say which file; start.image := ready, or "" for a default
then the build starts as today: lock, output directory, run
```

A default's path is not sent as `start.image`: a driver keeps its own rules for the image it chose, as
hyperv's evaluation grace.

**buildwarden**, the contract's document first, version 1 changed in place:

- `capabilities.images`, optional: a list of `{"name", "os", "default"}`. `os` is one of `image_os` (a
  `darwin` guest's is `macos`); a name is given once; `default` is true for at most one entry of an `os`.
  Only a driver that lists `image-prepare` has it. Each name is also a `source` that `image-prepare` takes.
- `image-prepare` gains `for_build`, sent with a listed name as `source`, or with none for the default. The
  driver returns the prepared image's path at once, refreshing nothing, or prepares it. For the default,
  an image already prepared that a build would use comes before preparing one. The path is never empty: a
  driver that finds another preparation of that image running waits for it.
- Its probe answers what a build would meet, and changes nothing: the path when it is prepared, whatever
  rights the user has; no path when it can be prepared now; else a `fixable` error whose fix is the
  command to run or the file to give, as rights the user lacks. A driver never asks for rights itself.
- `update`, with `for_build`: the driver looks for newer media of that image and takes it when there is
  any. It fails when it cannot look.
- `image_pending`, in a probe of `run` alone: the build will boot an image that is not prepared yet, and
  `image` is empty. The driver makes every check but those that read it.
- `no-auto-prepare` and `auto-update` join the flags of `run` a driver may not declare.

The schema and its copies, the kit, the suite and its fake driver follow. `driver/linuxguest` holds the
list, the lookup without a download, the update and the wait, for the qemu driver now and firecracker's
later; what the old copies call there keeps its results.

**buildwarden-driver-qemu**: takes the kit; states the list; answers the three requests above; the direct
boot, the Windows layer and the judging of an image's chain do not change. A name's image is judged as
any file is. The UEFI firmware, looked for only once a build has begun today, is checked in the probe of a
build that boots an image, one to come included.

**The drivers that get their own items** fit the contract so, and nothing of theirs is built here:

| Separate driver | List | No image named |
|---|---|---|
| firecracker | the same Linux names; its path is the converted raw file | a direct boot; no default |
| hyperv | `windows-server-2025`, the default | the base already prepared, else that one is prepared |
| vz | its macOS image as the default | the active image, else the probe's refusal gives the `sudo` command |

Until then each takes files only, and works as today with no image.

**Merge order**: buildwarden, then buildwarden-driver-qemu. In between, the separate qemu driver has no
list and takes files only. The new one with an older `warden` takes files only as well: a name ends in
its `no such file` error, so its installation page names the `warden` that names need.

## What a user sees

**The image**, at every level the input has: `--image`, `WARDEN_IMAGE`, `image` in `warden.toml`. For a VM
guest it is a name the driver lists or a file; for a container guest it stays an image reference.

```toml
[build]
script = "build.sh"

[build.guest.linux]
script = "build.sh"
image = "ubuntu:24.04"
```

**Two settings**, for VM guests of `build` and `shell`. Neither has a variable.

| Flag | Key | Default | |
|---|---|---|---|
| `--no-auto-prepare` | `[vm] auto_prepare` | `true` | off: a build prepares nothing, and stops when its image is not prepared |
| `--auto-update` | `[vm] auto_update` | `false` | on: each build looks for newer media of its named or default image first |

A flag replaces its key; `--no-auto-prepare=false` and `--auto-update=false` do too. The two exclude each
other: both on the command line, or both in the file, is an error, and otherwise the command line's
stands. `--auto-update` with an image that is a file, or with none and no default, is an error; the key
is then not used. For a container guest both flags are refused as `--cpus` is.

**The image line**, on stderr after the `input:` line. The first build on a machine:

    $ warden build --driver qemu --guest linux
    [warden] driver: qemu for vm:linux/arm64 (driver: --driver; guest: --guest)
    [warden] input: script build.sh in ubuntu:24.04 ([build.guest.linux]; not used: [build])
    [warden] image: ubuntu:24.04 is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
    [warden] downloading https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img
    [warden] image cached (sha256:4f1c0e9a7b2d)
    [warden] image: ubuntu:24.04, prepared: /home/ana/.cache/warden/images/ubuntu_24_04.qcow2

Every later one:

    [warden] image: ubuntu:24.04, already prepared: /home/ana/.cache/warden/images/ubuntu_24_04.qcow2

With `--auto-update` the driver's own line comes between: `ubuntu:24.04 is the newest`, or `a newer
ubuntu:24.04 is there`, and the download. When `--no-auto-prepare` sets `auto_update` aside, the line ends
with `(not checked for a newer one: --no-auto-prepare)`. A default is named as `the qemu driver's default
image`, with the driver's name. An image that is a file, or none, has no image line.

**The errors**, all exit 1, before an output directory exists. The values are examples; each names the
flag, variable or table that set the value.

| When | ERROR | To fix |
|---|---|---|
| preparing is off | `the image ubuntu:24.04 ([build.guest.linux]) is not prepared on this machine, and --no-auto-prepare is set` | `run warden image prepare --driver qemu ubuntu:24.04, or drop --no-auto-prepare` |
| too vague | `the image "ubuntu" (--image) is not specific enough` | `name ubuntu:22.04 or ubuntu:24.04` |
| neither | `the image "ubunut:24.04" (--image) is not one the qemu driver prepares, and there is no such file` | `name alpine:3.21, debian:bookworm, ubuntu:22.04 or ubuntu:24.04, or correct the path` |
| no names for that guest | `the image "windows:11" (--image) is not one the qemu driver prepares for a windows guest, and there is no such file` | `name a file, or leave the image out to use the one prepared with warden image prepare --driver qemu --os windows` |
| a separate driver with no list | `the firecracker driver (<path>) takes an image as a file only, and there is no file ubuntu:24.04 (--image)` | `run warden image prepare --driver firecracker ubuntu:24.04, and name the file it prints` |
| an old copy | `the qemu driver compiled into warden, an old copy, takes an image as a file only, and there is no file ubuntu:24.04 (--image)` | `install the separate qemu driver, warden-driver-qemu (https://github.com/buildwarden/buildwarden-driver-qemu), which takes names; or run warden image prepare --driver qemu ubuntu:24.04, and name the file it prints` |
| rights or a file are missing | the driver's own words | the command to run, or the file to give |
| the download fails | `could not download ubuntu:24.04 from <url>: <reason>` | `check this machine's network and run the build again, or name a file with --image` |
| the update cannot look | `could not look for a newer ubuntu:24.04 at <url>: <reason>` | `drop --auto-update to build in the copy already prepared` |
| replaced under a build | `the image ubuntu:24.04 was replaced while this build was starting` | `run the build again` |
| both settings | `--no-auto-prepare and --auto-update are both set` | `keep one of them` |
| nothing to update | `--auto-update looks for a newer named image, and this build's image is a file` (or `this build names no image`) | `drop --auto-update, or name an image, such as ubuntu:24.04` |

- "Too vague" is a value that is the part before the `:` of a listed name, alone or with `:latest`.
- For the old copy of vz, beside `warden`, the text says `the vz driver beside warden, an old copy`. An old
  copy whose separate driver takes no names yet gets the second half of the fix alone; vz's and hyperv's
  is `name a file, or leave the image out to use the one the driver has prepared`.
- A prepared copy whose digest is no longer the recorded one counts as not prepared, and the driver first
  says `the prepared copy <path> is damaged: its digest is not the one recorded`.
- Ctrl-C while preparing exits 130 and leaves no partial image in use. `--timeout` counts from the build's
  start, so preparing takes nothing from it.

**The guide** says who sets this: whoever provides the build machines usually writes `warden.toml`, naming
the driver and image per guest system. To have no build download anything, they run `warden image prepare`
when a machine is set up and set `[vm] auto_prepare = false`. It also says that an updated image makes
`warden inspect --verify-disks` report the disk of an earlier build as changed.

Changed with it: the CLI, configuration, drivers, examples and first-build pages, the commands' help,
`overview.md`, and the registry design's "The build input"; in buildwarden-driver-qemu, its guide,
installation page and native cases. No form that works today stops working.

## Defaults and fallbacks

| Default | Overridden by |
|---|---|
| A missing named or default image is prepared | `--no-auto-prepare`, `[vm] auto_prepare = false` |
| A prepared image is used as it is, however old | `--auto-update`, `[vm] auto_update = true` |
| No image named: the driver's default where it states one, else as today | naming one |

One fallback, which the kit has today and says when it happens: a damaged prepared copy is downloaded
again. It is preparing, so `--no-auto-prepare` turns it off. No other: a failed download or update stops
the build, and a name that is refused is never taken for another.

## Security

- **A config file can now make `warden` download on the host.** A cloned repository's `warden.toml` can
  name an image, or turn `auto_update` on. It reaches only the fixed `https` addresses the driver holds for
  its own names: no part of the value goes into an address, as an exact match decides. What it can cost is
  those downloads and their disk space. `--no-auto-prepare` prevents it, and the guide's "Building a
  repository you do not control" says so.
- **The image runs in the build VM only**, and its digest is recorded in the ledger, as for any image. As
  with `warden image prepare` today, its publisher and TLS are what is trusted: no digest is pinned.
- **No rights are gained.** A build never prepares with `sudo` or an elevation prompt; it stops and gives
  the command.
- The build link, the relay and what a build VM reaches do not change. qemu judges a named image's chain
  as it does a file's.

## Tests

- **The rule**, as tables over given lists, guests and values: a listed name, a file of the same name, a
  path, each error, a default with and without an image named, an old copy and a separate driver with no
  list. A container guest's image is untouched.
- **The settings**: each level, both together at one level and at two, and each refused use.
- **The order**, with the suite's fake driver: `run` is probed before anything is prepared, and a refusal
  there prepares nothing; no output directory, lock or record exists while preparing; `image-prepare` is
  not run a second time when the image is ready; a default is not sent as `start.image`.
- **The contract and suite**: `describe` with and without a list, and each malformed one; every listed
  name's probe answers within 30 s and creates nothing; `image_pending` is accepted by a driver with a list.
- **`linuxguest`**, over a local server: each name's address; a ready copy with no request made; a damaged
  one; an update with older, same and newer media, and with the server gone; two at once, one download;
  an interrupted one leaving nothing in use. The old copies' own tests pass unchanged.
- **The build sequence**: after the connection to the relay ends, a `failed`, an `exited` of the relay and one
  of the environment are each the build's error; with none, the lost connection is, after 10 s.
- **qemu**: the probe with an image to come makes every other check; an image replaced between its record
  and its boot stops the build.

Native, on `macos-qemu` and `linux-kvm`, with the separate qemu driver at the item's heads and an image
cache of the case's own (a `HOME`, or on Linux an `XDG_CACHE_HOME`, made for it), so that the machine's is
not cleared:

1. One `warden.toml` with `image = "ubuntu:24.04"`: the first build downloads and passes; the second says
   `already prepared`, downloads nothing and passes; `warden inspect --verify-disks` passes on both.
2. `alpine:3.21` with `--no-auto-prepare`: refused, and nothing is made; the command of the fix is run as
   printed; the same build then passes.
3. `debian:bookworm` and `ubuntu:22.04` each build once.
4. `ubuntu`, a mistyped name, and a name with `--guest windows` are refused, with no QEMU started and nothing
   downloaded. A file given by path builds, with no image line.
5. `--auto-update` with a current image says it is the newest and builds; with the network's names not
   resolving (a proxy setting that leads nowhere) it stops, and the same build without it passes.
6. Two first builds at once: one download, and both pass.
7. A build of a missing image, with `qemu-img` or the firmware out of reach, is refused before any download.
8. With no `warden-driver-qemu` found: the refusal names the old copy compiled into `warden`. This is
   `macos-qemu`'s, as that copy does not run on x86-64.
