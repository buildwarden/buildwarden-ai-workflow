# driver-selection: design

"The registry design" is buildwarden's `docs/design/driver-registry.md`, approved.

## Decisions

1. **`warden` selects as the registry design's "Guest specs" and "Selection" say**, over installed
   drivers only. `--guest` replaces `--guest-os`; the default guest is the host's own platform as a
   VM; the first driver of the preference list that fits is used; nothing falls through after that;
   a named driver is the only candidate. It is the brief's approach.
2. **The built-in list is `vz, hyperv, firecracker, qemu, container`**, on every host. `container`
   stands for `finch, podman, docker` until container-micro-drivers.
3. **The list is configurable now**, at the three places the registry design gives. A list nobody can
   change would leave naming a driver as the only override. `install`, `registries` and `dir` are not
   part of this item.
4. **A driver fits when four things hold**, checked in this order, the first that fails being the
   reason shown: it is installed and its `host` is `warden`'s own platform; the guest is one of its
   `guests`; it speaks a contract version `warden` speaks; every program of `external` is on `PATH`
   and every service is registered. A service is looked up, never started, and none is registered
   off Windows.
5. **Only a build and a shell ask a named driver to fit.** `doctor`, `setup`, `image prepare`,
   `clean` and `ext` on a named driver work as they do today, because `doctor` is what explains a
   missing program and `clean` must work after one is removed.
6. **With no driver named, those commands use the driver a build would select**, from
   `WARDEN_GUEST`, `[runtime] guest` or the default guest. One default serves every command.
   `image list` and `image verify` still ask every driver.
7. **A shell is selected as a build is.** It exists to look into the build's environment, so it does
   not move to another driver when the selected one has no shell: it stops and names the command that
   does. Today only the container driver has one.
8. **A candidate that is there but broken stops the command.** That is one whose `describe` fails or
   does not match the contract, or which a relative `PATH` entry reaches. Passing it over would be a
   fall-through on a failure. A driver that is absent, or only speaks other contract versions, is
   passed over.
9. **`warden` states what each linked copy needs**, in a table of its own beside the linked drivers'
   rows, since the frozen rows do not change and state no `external`. Without it a Linux host would
   select Hyper-V, every host would select Firecracker before qemu, and an x86-64 host would select
   a qemu copy that cannot boot there.

   | Linked copy | Hosts | Must be there |
   |---|---|---|
   | hyperv | `windows/amd64` | the service `vmms`, which Hyper-V itself registers |
   | firecracker | `linux/amd64` | `firecracker` |
   | qemu | `darwin/arm64`, `linux/arm64`, `windows/arm64` | `qemu-img` and `qemu-system-aarch64` |

   The linked qemu copy can only start QEMU's Arm machine, so it is stated for arm64 hosts alone. On
   x86-64 it is passed over with the ordinary reason of a driver for another host, and the qemu
   driver's own binary is used if installed.

   The linked Hyper-V copy also builds without `warden`'s own network service, so that is not on its
   line. The driver from its own repository states that service, and needs it.
10. **The linked Hyper-V copy states `vm:windows/amd64` alone.** It states Linux today, which the
    guide says it does not run, so `--guest linux` on Windows would select it before qemu.
11. **The driver contract's version 1 changes in place**, its document first: "Selection", DRV-5,
    DRV-11, DRV-12, DRV-38, the reserved flag `guest-os` (now `guest`), and the text of `guests`,
    `external` and `start.guest_os`. No message or schema changes: `start.guest_os` still carries
    the system alone, here the selected guest's.

## How it works

```
select(command, line, environment, config):
    guest := --guest, else WARDEN_GUEST, else [runtime] guest, else none
    named := --driver, else WARDEN_DRIVER, else [runtime] driver, else none
    if named:
        d := look it up and describe it, as today
        if command is build or shell:
            guest := guest, else the first of d.guests
            stop unless d fits guest
        return d
    guest := guest, else vm:<host platform>
    for each name of the preference list, in order:
        look it up; describe it; the first that fits is the driver
    if none fits: stop, with every candidate's reason
```

- This runs once, in the scan that finds the driver before the command line is parsed. The scan
  finds `--guest` as it finds `--driver`, on `build`, `shell` and `driver which`, and a line whose
  parsed `--guest` is not the scanned one is refused (DRV-12). Drivers after the selected one are
  neither looked up nor described.
- The rule is a pure function. The host, the statements, and whether a program or service is there
  are given to it, so that its tests cover every host from any host.
- The guest is known before the build's input is resolved. On a Windows guest that is `build.ps1`,
  as `--guest-os windows` is today.
- A guest or a list is checked where it is used (UX-08): a list only when no driver is named.

One PR, in buildwarden/buildwarden.

## What a user sees

**`--guest <spec>`** on `build`, `shell` and `driver which`; **`WARDEN_GUEST`**; **`[runtime]
guest`**. The spec is `[vm:|container:]<os>[/<arch>]`: with no kind it is `vm`, with no architecture
the host's. An empty `--guest` or a malformed spec at any of the three is an error that names the
place and shows the form. An unknown system is not malformed: no driver runs it, and the error for
that lists what each does run.

**`--guest-os` is removed**, and refused before anything else:

    ERROR: --guest-os is now --guest
    To fix: write --guest windows

**The preference list**, each place replacing the one before it whole:

    [drivers]
    prefer = ["qemu", "container"]

    [drivers.guest.windows]        # for guests of this system
    prefer = ["qemu"]

    WARDEN_DRIVER_PREFER=qemu,container

It holds names. An empty list, a path, a name no driver can have or one given twice is an error that
names the place.

**The selection line**, on stderr after the `config:` line, on every build and shell, and on
`setup`, `image prepare` and `clean` when no driver is named. `doctor` then has it in its report.

    [warden] driver: vz for vm:darwin/arm64 (driver: first that fits; guest: this machine's own)
    [warden] driver: qemu for vm:windows/amd64 (driver: --driver; guest: --guest)

The driver's source is `--driver`, `WARDEN_DRIVER`, `[runtime] driver` or `first that fits`. The
guest's is `--guest`, `WARDEN_GUEST`, `[runtime] guest`, `this machine's own` or `the driver's
first`. With `--verbose`, a line for each candidate passed over comes before it: `passed over
firecracker: firecracker is not on PATH`.

The reasons, the same wherever one is shown:

- `not installed`, with any file the lookup skipped and why
- `runs on windows/amd64, not linux/amd64`; for a copy linked into `warden`, `the copy linked into
  warden runs on ...` with every host it runs on, since the driver's own file may run on others
- `runs vm:linux/arm64, vm:windows/arm64, not vm:darwin/arm64`
- `speaks driver contract 2, and warden speaks 1`
- `qemu-img is not on PATH`; `the Windows service vmms is not registered`; every missing one is named

**Nothing fits**, exit 1:

    ERROR: no driver fits vm:darwin/arm64 (this machine's own):
      vz: not installed
      hyperv: the copy linked into warden runs on windows/amd64, not darwin/arm64
      ...
    To fix: install what one of them lacks, ask for another guest with --guest, or name a driver
    with --driver

In place of `what one of them lacks`, the fix names what to install on this machine for that guest,
where `warden` knows it: the missing programs, `Hyper-V, a Windows feature, with its management
tools` on Windows, and on x86-64 Linux the qemu driver's own file. There, without Firecracker:

    ERROR: no driver fits vm:linux/amd64 (this machine's own):
      vz: not installed
      hyperv: the copy linked into warden runs on windows/amd64, not linux/amd64
      firecracker: firecracker is not on PATH
      qemu: the copy linked into warden runs on darwin/arm64, linux/arm64, windows/arm64, not linux/amd64
      container: runs container:linux/amd64, not vm:linux/amd64
    To fix: install firecracker, or warden-driver-qemu
    (https://github.com/buildwarden/buildwarden-driver-qemu), ask for another guest with --guest, or
    name a driver with --driver; a container build is --guest container:linux

When the guest is the default one or a Linux VM, the fix ends with `; a container build is --guest
container:linux`.

**A named driver does not fit**, exit 1. The error is `driver "qemu"` and the reason. The fix for a
guest is to ask for one the driver runs, or to name another driver. For a
linked copy on a host it does not run on, it is to install the driver's own file where one is known
to run there and takes the guest, or to name another driver; elsewhere, to name another driver alone.
For a missing program or service
it is the driver's `external.instructions`, when it gives them, else to install what is named.

**`warden shell` on a driver with no shell**: today's refusal, with the fix `use warden build, or
warden shell --driver container --guest container:linux`.

**`warden driver which [--guest <spec>] [--json]`**, on stdout. It runs `describe` and nothing else.
It exits 0 when a build would have a driver; else it prints what it found, then the build's error,
and exits 1.

    driver: qemu for vm:linux/amd64 (driver: first that fits; guest: this machine's own)
      vz           not installed
      hyperv       the copy linked into warden runs on windows/amd64, not linux/amd64
      firecracker  firecracker is not on PATH
      qemu         fits (/home/ana/bin/warden-driver-qemu)
      container    not considered

A named driver is the one line. `--json` prints one object: `{"guest", "guest_source", "driver",
"driver_source", "candidates": [{"name", "path", "found", "state", "reason"}]}`. `state` is
`selected`, `passed-over` or `not-considered`; `driver` is null when none fits; `guest_source` and
`driver_source` are the words of the selection line.

**`warden driver list`** marks a driver with `*` only when one is named. It still runs no driver, so
without a name it cannot tell. A line under the table then points to `warden driver which`.

**What changes for someone who configured nothing:**

- A build runs in a VM of the machine's own system, not in a Linux container. Where no such driver is
  installed it stops, with the error above; a release has no vz driver, so that is every Mac with
  only a release on it. The old behaviour is `--guest container:linux`.
- `warden shell` needs `--guest container:linux`, or the container driver named.
- `warden clean` and `warden doctor` are the selected driver's: `warden clean --driver container`
  removes what container builds left.

The CLI, configuration, drivers, examples and getting-started pages, the README, the commands' help,
and `overview.md`'s pseudocode change with it. The drivers guide drops "there is no auto-detection".

## Defaults and fallbacks

| Default | Overridden by |
|---|---|
| Guest, no driver named: `vm:` and the platform `warden` is built for | `--guest`, `WARDEN_GUEST`, `[runtime] guest` |
| Guest, a driver named: the first it states | the same |
| A spec's missing kind: `vm`; its missing architecture: the host's | writing it |
| Driver: the first of the list that fits. It replaces `container` | `--driver`, `WARDEN_DRIVER`, `[runtime] driver` |
| List: the built-in one | `[drivers] prefer`, then `[drivers.guest.<os>] prefer`, then `WARDEN_DRIVER_PREFER` |

No fallback. The list is read once, before anything is made, and no failure moves the selection on.

## Security

- A build with nothing configured moves from a container to a virtual machine, the stronger
  isolation. The container is used only when a container guest is asked for, or its driver is named
  with no guest: no driver that states `vm:` guests is replaced by it.
- `describe` runs on candidates up to the selected one, where it ran on the selected one alone. They
  are files the lookup already trusts by name, and `image list` already runs all of them.
- A repository's `warden.toml` can now also give a guest and a list. Both hold names and never a
  file, and it can already name any installed driver. The selection line shows the result.

## Tests

- **The rule**, as tables over given hosts and statements: each reason and their order; each host of
  the built-in list with everything installed and with each need missing, and what the error then
  says to install; x86-64 Linux with the qemu driver's own binary; the list's three places;
  a named driver with and without a guest; a broken candidate stopping the selection; nothing after
  the selected driver described; a mixed set of a binary, a bundled copy and a linked one.
- **The guest spec**: every form, its default parts, and each malformed one at each place.
- **The commands**: the selection line, `--verbose`, both errors, `driver which` and its JSON,
  `driver list` with and without a name, `--guest-os` refused, `--guest` taken as another flag's
  value refused, `shell`'s refusal, and a named `doctor` and `clean` with the driver's program absent.
- **Existing tests** that relied on the container default name the container driver, in
  `test-integration.sh`, `integration.yml` and `cmd/warden`; what each protects does not change. The
  integration workflow gains one build with `--guest container:linux` and no driver named.
- **The contract**: the reserved flag in the kit, `warden` and the suite alike.

Native, at the item's head. Each round keeps the output of `warden driver which --json`, with
nothing configured, and each build's `driver.json`.

- `macos-vz`: `warden build` of a directory with a `build.sh`, nothing configured, uses vz and prints
  the line. `driver which --guest linux` gives qemu, or `qemu-img is not on PATH` where it is absent.
- `linux-kvm` (x86-64): the same build uses Firecracker. With a `PATH` that lacks both `firecracker`
  and `warden-driver-qemu`, `driver which` and a build exit 1, qemu's reason is its hosts, and the
  fix names `firecracker` and `warden-driver-qemu`; `driver which --guest windows` exits 1 and its
  fix names `warden-driver-qemu`. With `warden-driver-qemu`, built from its own repository, on that
  `PATH`, `driver which` gives it and a build uses it and passes, and `driver which --guest windows`
  gives it too. `--driver firecracker` on a `PATH` without `firecracker` stops with the reason, and
  `warden doctor --driver firecracker` still runs.
- `windows-hyperv`: `warden build --guest windows` of a directory with a `build.ps1` uses hyperv, and
  so does the same build with no `--guest`. `driver which --guest linux`, with no
  `warden-driver-qemu` installed, exits 1: it passes hyperv over for its guests and qemu for its
  hosts, and the fix ends with the container build.
