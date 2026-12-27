# driver-install: design

One repository, `buildwarden/buildwarden`, one PR to `program/componentization`. "The registry design"
is its `docs/design/driver-registry.md`, approved; "the specification" is `driver-registry/v1.md` in
buildwarden-specs, at `driver-registry/v0.1.0-dev.1`.

Two kinds of driver share a name today, and this text keeps them apart:

- a **driver**: the program `warden-driver-<name>` built in the driver's own repository. Registries
  list these, and `warden driver install` installs them;
- an **old copy**: what this repository still builds from its frozen source. `qemu`, `hyperv` and
  `firecracker` are compiled into `warden`; `container` and `vz` are files beside it. No registry
  lists them, and nothing here installs, upgrades or removes one.

## Decisions

1. **The brief's approach, unchanged.** `install`, `uninstall`, `refresh`, `outdated` and `upgrade`
   join `warden driver`. Drivers go into a per-user folder, which lookup reads after `PATH` and before
   `warden`'s own folder. The environment names the registries and can move the folder; no config file
   does either. There is no default registry. An entry's digest must match; an entry without one is
   installed unchecked, with no warning (REG-27).
2. **The folder holds one file for each name**, `warden-driver-<name>` (`.exe` on Windows), so one
   version of a driver at a time. No record is kept beside it: the driver's own `describe` says its
   version, and a second record could disagree.
3. **`install <name>` never replaces an installed driver.** It says which version is there and exits
   0. A version asked for by number, or `upgrade`, replaces it (REG-34).
4. **`install` reads the registry each time; `outdated` and `upgrade` read `warden`'s copy** of its
   files, and say how old it is. Someone who installs wants what the registry has now. `refresh` reads
   the files again.
5. **A pre-release `warden`, or one built from source, counts pre-release drivers when it looks for the
   newest; a released one does not** (REG-32, Jeff 2026-12-26). Every first driver release is a
   `-dev.1`, so the program's `warden` finds them.
6. **Nothing replaces or removes a driver that a build still needs.** `install`, `upgrade` and
   `uninstall` stop when the record of a build names that file: the build may be running, or `warden
   clean` may need the driver to clean up after it. On Windows a running program's file cannot be
   replaced in any case. Only the builds of the user who runs the command are seen. In a folder that
   several users share, those of the others are not checked, in both directions: root's command does
   not see a user's build, nor a user's command root's or another user's. The guide and the help of the
   three commands say so; none prints it or refuses for it (Jeff, 2026-12-27, q1 and q2).
7. **Under `sudo`, the folder is the one of the user who ran `sudo`.** `sudo warden setup --driver
   firecracker` and `sudo warden image prepare --driver vz` must run the driver that user's builds run.
   With root's own folder they would use the old copies without a word. This item's five commands refuse
   `sudo` (below).
8. **Registries and the folder are named by absolute paths**, or for a registry an `https` address. A
   relative one would mean another directory in each repository someone enters, and so let a cloned
   repository supply a driver. That is the reason Jeff gave for keeping both out of config files.
9. **`warden driver list` shows versions, so it runs `describe`** of the file it shows for each name.
   Today it runs nothing.
10. **`warden` is held to the specification by its suite**, run by `make conformance` on Linux, macOS
    and Windows.
11. **The driver contract's lookup changes in place**, its document first (DRV-5, 6, 8 and 10; "How it
    works"). `warden` has one definition of a registry entry and of version order, shared with
    `cmd/driver-release` when that has merged.

## How it works

### Lookup

```
warden-driver-<name>:
    1. PATH, in order                 a file put there by hand still wins
    2. the drivers' folder            new
    3. warden's own directory         where the old copies of container and vz are
    4. compiled into warden           the old copies of qemu, hyperv and firecracker
```

A folder that does not exist holds no driver. The rest of the lookup's rules hold for step 2 as for the
others: a file that cannot be run is passed over and shown, and one file met twice is one candidate.

The folder is `WARDEN_DRIVER_DIR`, else:

| System | Default |
|---|---|
| Linux | `$XDG_DATA_HOME/warden/drivers`, else `~/.local/share/warden/drivers` |
| macOS | `~/Library/Application Support/warden/drivers` |
| Windows | `%LOCALAPPDATA%\warden\drivers` |

Where no default can be formed (no home directory, or an `XDG_DATA_HOME` that is not absolute), lookup
has no step 2, and a command that installs stops and asks for `WARDEN_DRIVER_DIR`.

**Under `sudo`** (root, with `SUDO_USER` naming another user) the default is that user's. `~` is their
home, and `XDG_DATA_HOME` counts only when `HOME` is still theirs, as the firecracker driver does for
its locks. `install`, `uninstall`, `upgrade`, `outdated` and `refresh` then stop: they would leave
root's files in the user's folder and cache. With `WARDEN_DRIVER_DIR` given to `sudo`, all of them run,
which is how to keep one folder for a whole machine; the builds of its other users are then not
checked (Decision 6). Root logged in as itself uses root's folder.

### Installing

```
install <name>[@<version>]..., each in turn; the first that fails stops, those before it stay:
    installed already, and no version or this version asked for: say so; next
    entry := the registries, in order; the first that has the name owns it
                 its file is read whole and checked whole (REG-38)
                 a registry that fails, or has the name and no entry that qualifies, is the end
             the entry of that version, or the newest that qualifies (REG-32)
    stop if the entry's spec_version shares nothing with warden's
    stop if a build of this user still needs the installed file (Decision 6)
    say the registry, and the address the driver comes from
    fetch it into a scratch directory inside the folder, as warden-driver-<name>
    compare its digest, when the entry has one
    run its describe: warden's own rules for one, then each member of the entry's statement
    rename it into place
    say what is installed, what it runs in place of, and what the machine still lacks
```

- Nothing is run before its digest is compared. After any failure the folder is as it was, and the
  scratch directory is gone. One left by a killed `warden` goes at the next install.
- One command at a time changes a folder; another waits. The rename makes a driver appear whole, so
  concurrent builds never see part of one.
- `relay` is checked for form and not compared: `describe` does not give it. Lists are compared in
  order. An absent `external` equals an empty one.
- A driver's needs (QEMU, a Windows service) do not stop an install. They are named at the end.
- `upgrade` is the same from "stop if the entry's", for each driver of the folder whose newest
  qualifying entry is newer than what is installed.
- `uninstall` runs no driver unless a version is given, so that a broken one can be removed.

### Reading a registry

- Over `https`: `GET`, a redirect only to `https` and at most ten of them, the machine's CA
  certificates and its `HTTPS_PROXY`. `SSL_CERT_FILE` and `SSL_CERT_DIR`, when set, replace the
  machine's certificates on every system. Go does this on Linux today, and on macOS and Windows from
  1.27; `warden` is built with 1.26, so it does it itself there until it moves.
- A registry's file has 30 seconds in all and 4 MiB. A driver's file has a minute without a byte, and
  an hour in all. Nothing is retried: the command can be run again.
- A base with a query or a fragment is refused. A user and password in a base are used. No message
  shows a password, or the address a redirect led to.
- **An `@` in a base, plain or escaped, other than the one after its user.** An `https` base with one is
  accepted (REG-1): hosts serve `name@version` paths. It is never shown, as it can also be a password
  with a `/` in it (Jeff, 2026-12-27, q3). Every output names the registry by its place, "registry 2", and a
  file under it as "files/qemu of registry 2"; its copies are kept without the address. The errors of a request
  over `https`, for every registry, say what kind of failure it was, and never repeat Go's text, which
  can hold the host. A directory with an `@` is accepted when it is there. A refused base is shown only when
  the whole list has no `@`; else the error gives its place.
- **The copy.** Each driver file that was read and is valid is kept in `warden`'s cache directory,
  for each registry apart, with when it was read; so is a registry's not having a name. A relative
  location still resolves against the registry, not the copy. `outdated` and `upgrade` read the
  registry for a name they have no copy of. A failed read leaves the copy that was there. `warden clean
  --cache` removes the copies, never an installed driver.

### The other texts and files

- `specs/driver-contract/v1.md`: DRV-6 gains the step "*the directory the orchestrator installs drivers
  in*, when it has one: an absolute path that no config file may set". DRV-5, DRV-8 and DRV-10 name it
  where they list places. No message or schema changes.
- `docs/design/driver-registry.md`: "Install", the cache and "Defaults and overrides" change to this
  text. `[drivers] registries` and `dir` go.
- `tools/conformance/driver-registry/go.mod` pins the suite, with `seams.md`'s row, `pin-specs.sh`,
  `check-pins.sh` and their counts. The new target `warden-client` is a `warden` built as version
  1.0.0, which the suite holds to a released client's rule. It runs with the `driver-registry` suite
  alone: the older suites do not know a client target. Its cache and home are the run's own directory.
  `conformance.yml` runs it on Linux and Windows for a change that reaches the client, and
  `testing.md`, "macOS", adds it to what `macos-any` runs.
- The guide: `cli.md`, `configuration.md`, `drivers.md`, `output.md`, installation, corporate networks;
  and `overview.md`'s `find`. `drivers.md`, "Where a driver comes from", starts with the two kinds of
  driver above.

Not here: `install = "auto" | "never"`, a build that reads a registry, and `--driver
<name>@<version>`. They are driver-auto-install's.

## What a user sees

**Environment**

| Variable | Is |
|---|---|
| `WARDEN_REGISTRIES` | The registries, in order, separated by commas: each an `https` address or an absolute directory |
| `WARDEN_DRIVER_DIR` | The folder drivers are installed in: an absolute directory. Default above |

**Commands.** Each prints the `config:` line, as every command that reads the config file does. They
exit 0, or 1 when anything stopped them. `--driver` with any of them is refused: `give the driver's name
as an argument`.

| Command | Does |
|---|---|
| `warden driver install <name>[@<version>]...` | Installs each |
| `warden driver uninstall <name>[@<version>]` | Removes it. With a version, only if that is the one installed |
| `warden driver refresh` | Reads again each file it has a copy of, and those of the installed drivers. One that fails is named, the rest go on, and it exits 1 |
| `warden driver outdated [--json]` | Lists the installed drivers with a newer entry |
| `warden driver upgrade [<name>...]` | Installs those: the named ones, or all |

**Installing**, on stderr:

    [warden] registry: https://registry.example.com/drivers
    [warden] downloading qemu 1.0.0 for linux/amd64 from https://example.com/qemu/1.0.0/warden-driver-qemu-linux-amd64
    [warden] installed qemu 1.0.0: /home/ana/.local/share/warden/drivers/warden-driver-qemu
    [warden] builds now use it in place of the old copy of qemu compiled into warden
    [warden] qemu-system-x86_64 is not on PATH, and qemu needs it: see https://example.com/qemu/installation

From a directory the second line says `copying`. The fourth appears when an old copy or a file beside
`warden` was used before, and names it. When a file on `PATH` comes first, it is instead: `builds still
use /home/ana/bin/warden-driver-qemu, which is on PATH`. A withdrawn version asked for by number adds
`qemu 1.0.0 is withdrawn: <reason>`. An installed driver:

    [warden] qemu 1.0.0 is already installed: warden driver upgrade qemu installs a newer one

**`uninstall`** says what builds use now: `removed qemu 1.0.0`, then `builds now use the old copy of
qemu compiled into warden`, or the file by its path, or `no driver qemu is left`.

**`outdated`**, on stdout:

    NAME   INSTALLED    NEWEST  REGISTRY
    qemu   1.0.0-dev.1  1.0.0   https://registry.example.com/drivers
    as read on 2026-12-27 09:14: warden driver refresh reads the registries again

With none, `every installed driver is the newest its registry has`, and the last line. `--json` prints
`{"drivers": [{"name", "installed", "newest", "registry", "read_at"}]}`. It covers the folder alone,
and names each driver it cannot compare: one whose version is not a semantic version, such as `dev`, or
that no registry has. `upgrade` leaves those as they are and says so.

**`warden driver list`** gains `VERSION`, and `installed` in `FOUND`:

    NAME       VERSION      RUNS                                                      FOUND
    container  0.7.0-dev.9  /usr/local/bin/warden-driver-container                    beside warden
    qemu       1.0.0        /home/ana/.local/share/warden/drivers/warden-driver-qemu  installed
                            shadows the old copy compiled into warden
    hyperv     0.7.0-dev.9  (the old copy compiled into warden)                       linked

A driver that does not answer has `-` as its version and its reason in a line below; the list goes on.
A line under the table names the folder. `--json` gains `version`, empty when it was not given, and
`error`; `found` gains `installed`, there and in `driver.json`.

**Errors**, each before anything is changed:

| When | Error | Fix |
|---|---|---|
| No registry is named | `no driver registry is configured` | set `WARDEN_REGISTRIES` to a registry's https address or directory, such as `WARDEN_REGISTRIES=/srv/warden-registry`; separate several by commas |
| A registry that is neither form, or a part that is empty or given twice | `WARDEN_REGISTRIES: "http://..." is not an https address or an absolute directory`; with an `@` in the list, `registry 2 (not shown, as the list has an @ in it)` in place of the value, and which characters to escape. An `https` address with an `@` in its path is not refused | the two forms |
| A relative `WARDEN_DRIVER_DIR`, on any command that looks up a driver | `WARDEN_DRIVER_DIR: "drivers" is not an absolute path` | make it absolute |
| `[drivers] registries` in a config file | `[drivers] registries in <file>: a config file does not say where drivers come from` | set `WARDEN_REGISTRIES` in the environment, and remove the key |
| `[drivers] dir` in a config file | `[drivers] dir in <file>: a config file does not say where drivers are kept` | set `WARDEN_DRIVER_DIR` in the environment, and remove the key |
| No registry has the name | `no registry has a driver "qmeu" (read: <each>)` | check the name and `WARDEN_REGISTRIES` |
| No entry qualifies | `<registry> has no qemu that this warden can install on linux/amd64:` and what it has: other hosts, other contract versions, pre-releases, withdrawn ones | name a version, or update `warden`, whichever applies |
| The version is not there | `<registry> has no qemu 1.2.0 for linux/amd64` and the versions it has for it | name one of them |
| A registry fails, or its file is not valid | the file's place and what is wrong | try again later, or tell the registry's operator |
| The digest differs | the entry, the address and both digests | tell the registry's operator; nothing was installed |
| `describe` differs from the entry | the member, and both values | the same |
| A running build of the same user uses the driver | `build k3v9x2ab is running with qemu 1.0.0` | wait for it, or stop it |
| Windows holds the file for another program | `<file> is in use` | end the program that runs it |
| An ended build of the same user left its record | `build k3v9x2ab, which ended early or was kept, still needs qemu 1.0.0` | `warden clean --driver qemu` |
| Under `sudo` | `drivers are installed for one user, and this is sudo` | run it without `sudo`: `sudo warden` finds your drivers; for a folder of the whole machine give `sudo` `WARDEN_DRIVER_DIR=<directory>` |
| `upgrade` or `uninstall` of a name not in the folder | `qemu is not installed in <folder>`, and, when there is one, the file or old copy builds use, which `warden driver` does not manage | `warden driver install qemu`, for `upgrade` |

The two config-file errors stop every command that looks up a driver or reads a registry, `warden build`
included; `warden driver list` says them in a line, as it does any error of the config file. The
not-found error of a driver names the folder among the places searched, and `warden driver install
<name>` first in its fix.

## Defaults and fallbacks

| Default | Overridden by |
|---|---|
| Registries: none, an error | `WARDEN_REGISTRIES` |
| The folder: the table under "Lookup"; under `sudo`, that of the user who ran it | `WARDEN_DRIVER_DIR` |
| The version: the installed one, else the newest that qualifies | `<name>@<version>`, `upgrade` |
| Pre-releases count: only for a `warden` whose own version has one, or is not a release | `<name>@<version>` |
| CA certificates: the machine's | `SSL_CERT_FILE`, `SSL_CERT_DIR` |
| The limits of "Reading a registry" | nothing |

Removing an installed driver brings back what lookup finds next, which can be an old copy: that is
lookup's order, and `uninstall` says it. No fallback: a registry, address, version or check that fails
is never replaced by another (REG-36, REG-41).

## Security

`warden` now downloads a program and runs it on the host with the user's rights. The boundaries between
the host, the relay and the build do not change.

- **Who chooses the program.** Whoever sets `WARDEN_REGISTRIES`, and that registry's operator. No file
  of a repository can: no config file sets a registry or the folder, and a relative path is refused for
  both. No build reads a registry in this item; only the commands above do, when someone runs them.
- **What is checked.** An entry with a digest is held to it before the file is run. **An entry without
  one is installed unchecked, and `warden` says nothing of it**: the specification has it so (REG-27),
  and Jeff approved it on 2026-12-14. Then the protection is `https` to the address, or the directory's
  permissions. A digest shows that the file is the one the registry lists, not who made it. Nothing is
  signed.
- **What a registry cannot do.** Over the network it cannot name a file of this machine (REG-24) or a
  plain `http` address, nor supply a name that an earlier registry has.
- **`describe` runs the downloaded file** before it is installed, so installing a driver is trusting it.
- **`sudo`.** `sudo warden` runs a program from a folder its user can write to. Whoever can change files
  as that user can thus have a program run as root the next time that user runs `sudo warden`. The same
  holds today for a `warden` kept in the home directory, and `sudo warden --driver <path>` runs any
  file. Someone who does not accept it puts the driver, as root, beside a root-owned `warden` and
  installs none.

## Tests

- **The specification**: the suite's 25 client cases against `warden`, both forms of base, with the
  separator, the 30 second bound and a release's version. Unit tests hold the pre-release rule for
  `1.0.0`, `1.0.0-dev.1` and `dev`, and version order.
- **Install and use**: with a stand-in driver, install from a directory and over `https`; the next
  build runs it and `driver.json` says `installed`; a registry copied elsewhere whole still installs;
  each line of output above, an old copy and a `PATH` file present and not; two installs at once; a
  failure at each step leaves the folder as it was.
- **Lookup**: the four places in order, each hiding the next; the folder absent, unset, relative and
  the same as `warden`'s own; under `sudo`, with `HOME` root's and the user's, with `WARDEN_DRIVER_DIR`,
  and as root logged in.
- **Not replaced**: `install <name>` over an older one; a live build and a dead one, for each command.
- **`outdated`, `upgrade`, `refresh`**: a newer entry, none, a `dev` driver, a withdrawn entry, a name
  only the second registry has, no copy yet, a registry that is down after a copy was made.
- **Errors**: each row above, the two config keys on `build` and on `driver list`; no output holds the
  password of a base.

Native. Every host: `make conformance TARGETS=warden-client`; then, with a directory registry of two
versions of a stand-in driver, install, `list`, a build, `outdated`, `upgrade` and `uninstall`; and an
`upgrade` and an `uninstall` during a build of that driver, both of which stop and leave the build to
finish. The evidence keeps each command's output.

Every build of these cases names its input, as explicit-build-input requires and nothing is found: the
stand-in runs in a container guest, so `--dockerfile <file>`, or `--script <file> --image alpine:3.21`;
qemu is a VM, so `--script <file>`, with `--image` only for a prepared disk image.

- `macos-any` and `linux-any`: the driver from buildwarden-driver-qemu, stamped `1.0.0-dev.1` at link
  time, installed from a directory registry; `driver which` gives it, a `--driver qemu` build passes, and
  `driver.json` has its digest. After `uninstall`, `driver which` no longer gives that file. Both machines
  have QEMU. That macOS runs an ad-hoc signed file which `warden` downloaded over `https`, the suite's
  cases show there.
- `linux-any`: `sudo warden driver list` shows the user's driver, and `sudo warden driver install` is
  refused and leaves nothing.
- `windows-any`: the installed file is also started by hand, with no build. An `upgrade` and an
  `uninstall` then stop, the error says that the file is in use, and it is still there and runs.
