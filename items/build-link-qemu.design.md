# build-link-qemu: design

The qemu driver keeps the build-link guarantee (DRV-79): its link between the build VM
and the relay VM becomes an unnamed socket pair each QEMU inherits, in place of the
named `vlan.sock` another process of the same user can connect to first; what cannot
keep the guarantee is refused; its guide states each configuration's class (DRV-81);
and a repeatable program proves it natively (DRV-83). Read at the driver repository's
`origin/program/componentization` (7216c61), its kit pin (buildwarden 3f4b578e) and
buildwarden's `origin/program/componentization` (df101cf9).

**Waits on q1:** the class of an operator `--image` and what becomes of a `FROM` host
path (decision 5). What depends on it is marked "(waits on q1)"; nothing here assumes
an answer.

## Decisions

1. **The brief's approach, unchanged.** "In the extracted repository, in this order:
   classify each configuration; fix the driver-side holes; the per-build check and
   doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4.
   buildwarden's docs/development/bootstrap.md mapping row names the class, as a second
   work entry. vlan.sock becomes an inherited socket pair, so direct boot and a cached
   image are by construction; an operator --image, a FROM host path and the VNC and
   monitor knobs are by configuration or refused. Windows guests wait on
   qemu-windows-guests. Linux-host qemu cases go to Jeff's cloud Linux machine once its
   host is named."
2. **The link is an unnamed socket pair, one end per QEMU.** For each build the driver
   makes a Unix socket pair, both ends close-on-exec. The relay QEMU inherits one end and
   the build QEMU the other, each as its NIC's backend by descriptor; neither names a
   path, and nothing is created in the work directory or anywhere else for the link.
   Once a QEMU has started, the driver closes the end it handed over, so the relay QEMU
   alone holds its end and the build QEMU alone the build's; no other child of the driver
   (`qemu-img`, a download, the detached Windows re-prepare) inherits either end. The
   ends are removed with the processes at teardown. Why: with `vlan.sock`, any process of
   the same user could connect to the relay's listening socket between its start and the
   build QEMU's, and be the build's peer; a pair has no name to connect to. Which netdev
   and socket type carry it is the builder's, within the QEMU versions the driver runs
   on today (it already uses `-netdev stream`).
3. **By construction (DRV-80), whatever else is set:** a direct-boot build (the kernel
   and initramfs beside the driver); a build from a cached cloud image (`FROM alpine`,
   `ubuntu`, `debian` and their tags, downloaded by the driver to
   `~/.cache/warden/images/`); and a Windows build from the active prepared layer. Each
   build makes, and removes at teardown (kept under `--keep-vms`, which no later build
   boots from): the socket pair; its work directory, holding a qcow2 overlay over the
   base (disk builds), its seed (the `CIDATA` ISO, or the Windows `WARDEN` FAT image),
   its copy of the UEFI vars (Windows), the relay's initramfs with this build's relay,
   and both QEMUs' pid files; and the two QEMUs. The base image, the cached image, the
   prepared layer, the kernel, the initramfs and the firmware are only read: the driver
   prepares them outside any build (DRV-79: no build's). `--cpus`, `--memory`,
   `[vm] build_link`, `[vm] dns` and `--keep-vms` do not change the class. Windows guests
   are not natively validated (`qemu-windows-guests`): the guide says so.
4. **The build VM's devices are its disks, its seed, its one NIC and an entropy source.**
   `-nodefaults` and `-display none` stay: no default NIC, no shared directory (9p,
   virtiofs), no host socket or chardev but the serial console, whose input is
   `/dev/null` and whose output the driver only reads (or discards); the Windows build's
   USB keyboard, tablet and `ramfb` have no display or input behind them; `virtio-rng`
   draws from QEMU's built-in source, which no host process or other build writes. A
   test pins each build VM command line's device set (decision 2's descriptor among it),
   since the class rests on it.
5. **An operator `--image` and a `FROM` host path** (waits on q1). Today both name a
   qcow2 file on the host that becomes the base of the build's overlay; its header can
   name a backing file anywhere on the host, a network block protocol (`nbd:`, `http:`,
   `json:`) or an external data file, and the file can be another build's overlay, kept
   or running, in a `<tmp_root>/warden-qemu-<id>-*` work directory. A `FROM` host path
   (`FROM /x`, `FROM ./x`, `linuxguest.ResolveImage`) is chosen by whoever wrote the
   build context, not the operator.
6. **The debug knobs are refused.** `WARDEN_QEMU_BUILD_VNC` and
   `WARDEN_QEMU_BUILD_MONITOR`, when set and not empty, refuse the build in the probe and
   in `run` before anything is created, with a fixable error ("What a user sees"); the
   build VM never gets `-vnc` or `-monitor`. Why: a VNC display takes keys and pointer
   from the host into the build, and an HMP monitor can add a device or a network to the
   running build VM; each is a host endpoint acting on the build that any process of the
   user can reach, so no configuration of it is sound (DRV-82) and DRV-80 leaves only
   refusing. A way to watch a Windows guest is `qemu-windows-guests`'s, for image
   prepare, outside any build.
7. **A Windows host is refused.** The driver cannot hand a child process an inherited
   socket on Windows (Go's `ExtraFiles` is unix-only, and QEMU there takes no NIC socket
   by descriptor), so the pair of decision 2 cannot be made there, and the driver's guide
   already names Windows as no host it supports. `run`, its probe and `doctor` refuse on Windows
   with a fixable error naming the hyperv driver. Why: a configuration that cannot keep
   DRV-79 is refused (the brief's out of scope).
8. **What the host, another build and the paths are** (DRV-83), stated in the guide:
   - the host is the machine the driver runs on: every address it holds and every
     process on it, other builds' relay QEMUs' forwarded claim ports on its loopback
     among them;
   - another build is another qemu build's two VMs and its work directory, whether it
     runs alongside, ran before or was kept;
   - the build VM's only path is its NIC, the socket pair to its relay VM; its disks are
     its own overlay over a base no build writes and its own seed; its serial console is
     output the driver only reads.
9. **The relay VM's upstream reach is relay-side.** The relay VM's upstream is QEMU's
   user network (`restrict=off`), on which `10.0.2.2` is the host's loopback, and a
   vm-mode relay refuses only its build link (GUEST-46). So through its relay a build
   reaches the host's loopback services, its LAN and 169.254.169.254, each recorded in
   the ledger: bounding that is `relay-refuses-self-dial` (the brief's out of scope),
   and the guide names it as the relay's limit. Another build's relay, reached at its
   forwarded claim port on the host's loopback, answers nothing once claimed: its relay
   VM's init drops every new upstream flow but the claim port's, and that only until the
   claim (`relay-control-plane-build-link`, at the kit pin), the posture Jeff reviewed
   for the shared Hyper-V switch. The guide names the window before another build's
   claim, in which its claim listener answers and asks for its token.
10. **No part, so no per-build check and no `doctor` part, for decision 3's
    configurations.** Nothing of their paths is made by the host or the operator,
    outlives a build or holds an endpoint of the host. The existing checks (the qemu
    binaries, a build link no host interface holds, the relay's resolvers, the
    direct-boot initramfs's link-channel stamp) and `doctor`'s lines stay as they are,
    and `doctor` needs no privilege. Whether `--image` adds a part is q1's (decision 5).
11. **The native program** is the driver repository's own: `make build-link` builds
    `dist/build-link` from `tools/build-link/` (Go, darwin and linux) and a static Linux
    probe for the guest, then runs DRV-83's cases ("Tests") with `dist/warden` and the
    driver, without root, and writes the evidence under
    `dist/build-link-evidence/<UTC time>/` unless told otherwise. On the host it listens
    on a port of every address the host holds (loopback, each interface's IPv4 and IPv6),
    so that anything of a build that reaches the host is seen there, not inferred. It runs
    each case in each configuration it covers ("Tests"); one it cannot run (no cached
    image, no prepared image, no network) is `not run` with the reason, never a pass. It
    runs on macOS and Linux hosts alike; this item validates it on `macos-qemu`, and
    `qemu-any` runs it once Jeff names that host. On Windows it exits 2, as decision 7.
12. **The guide** (`docs/driver.md`) gains "The build link" (DRV-81): the class of each
    configuration and why (decisions 3, 5); decision 8's host, other build and path; the
    refusals of decisions 6 and 7; that the decision 3 configurations have no part, no
    per-build check and no privilege `doctor` needs; the relay's limit of decision 9; and
    that it is validated natively on macOS (`make build-link`), the host's macOS and
    QEMU versions in each run's evidence, not yet on a Linux host or with a Windows guest.
    "Watching a build VM" is replaced by one sentence that the two variables are refused
    and why. "How it works" changes for decision 2 (FLOW-15). `AGENTS.md`'s `macos-qemu`
    list gains case 6, `make build-link`, which needs no `sudo`, and case 5's list of
    differences from the linked copy gains the knobs' refusal.
13. **buildwarden's mapping row.** The `qemu / Linux` row of
    `docs/development/bootstrap.md`'s per-driver mapping, and the qemu half of the
    `qemu, hyperv / Windows` row, say in their isolation cell the class of decision 3
    (and of `--image`, by q1): one socket pair per build to the build's own relay VM, the
    class in the driver's guide, linked. No other file there changes: the copy left there
    is frozen.

## How it works

**buildwarden/buildwarden-driver-qemu**, `feat/build-link-qemu`:

```
probe and run (as today, but first):
    on Windows -> refuse (decision 7)
    WARDEN_QEMU_BUILD_VNC or WARDEN_QEMU_BUILD_MONITOR set -> refuse (decision 6)
    --image / FROM host path -> (waits on q1)
run (as today, but):
    resolve the build VM, the relay's initrd (children here inherit no end)
    make the link: socket pair, both ends close-on-exec
    start the relay QEMU with its end as its NIC's backend; close that end
    claim (as today); start the build QEMU with the build's end; close that end
    teardown (as today): stop both QEMUs; nothing of the link is left
```

`make build-link`: build `dist/build-link` and the probe; on the host, listeners on
every address; build B (a second link) started and held; build A runs the probe; the
program reads A's output, ledger and relay log, its listeners and `lsof`; stops B; then
the sequential builds of case 3; each in the configurations "Tests" names; writes the
lines and the evidence.

**buildwarden/buildwarden**, `feat/build-link-qemu`: the mapping row (decision 13).

**Merge order:** the driver repository's PR first, then buildwarden's, whose row links
to the guide's new section.

## What a user sees

- `vlan.sock` no longer appears in a build's work directory.
- With `WARDEN_QEMU_BUILD_VNC` or `WARDEN_QEMU_BUILD_MONITOR` set, the build is refused
  before anything is created (exit 1), a fixable error naming each one set:

  ```
  WARDEN_QEMU_BUILD_VNC is set: a VNC display reaches into the build VM from the host, which the build link does not allow
  fix: unset WARDEN_QEMU_BUILD_VNC
  ```

  and for the monitor, `WARDEN_QEMU_BUILD_MONITOR is set: a QEMU monitor reaches into
  the build VM from the host, which the build link does not allow`, `fix: unset
  WARDEN_QEMU_BUILD_MONITOR`. The wording is the builder's within the kit's fixable form;
  the variable named and the fix are not.
- On a Windows host, `run`, its probe and `doctor` (blocked): `the qemu driver runs
  builds on macOS and Linux only: on Windows it cannot give the build VM its link to the
  relay as an inherited socket`, `fix: use the hyperv driver on Windows (--driver
  hyperv)`.
- `--image` and a `FROM` host path: (waits on q1).
- The guide's new section "The build link", the replaced "Watching a build VM" and "How
  it works" (decision 12).
- In the repository: `make build-link [BUILD_LINK_OUT=<dir>]` prints one line per case,
  configuration and target, `<case id> <configuration> <what> : <result>`, where the
  result is `pass`, `fail: <what was seen>`, `relay-side: <what answered>` or `not run:
  <why>`; case 4's lines (waits on q1). Exit 0 when no line fails and every case ran, 1
  when one fails, 2 when none fails but one did not run. On Windows, on standard error,
  exit 2: `build-link runs on macOS and Linux hosts (qemu builds); make test and make
  lint run on any host`.

## Defaults and fallbacks

- No setting, flag, key or variable is added to the driver; two variables are refused
  (decision 6).
- `make build-link`: `BUILD_LINK_OUT`, default `dist/build-link-evidence/<UTC time>/`;
  build A on the build link `warden` resolves; build B on a /30 the program chooses that
  no host interface uses.
- Relied on: the relay VM's init at the kit pin dropping new upstream flows but the
  claim port's, until the claim (decision 9); a vm-mode relay's refusal of its own build
  link (GUEST-46).

## Security

The item is the build-link boundary (GLOBAL-06). Its posture after it:

- The build VM's only path is its NIC, one end of a per-build socket pair with no name,
  whose other end the build's own relay QEMU alone holds; no other process can connect
  to it or inherit either end.
- The build VM has no device but its per-build overlay and seed, that NIC, a console the
  driver only reads and an entropy source; the bases, kernel, initramfs and firmware are
  only read.
- VNC and the monitor, host endpoints into the build VM, are refused, as is a Windows
  host, where the link could only be a named socket.
- `--image` and a `FROM` host path: (waits on q1).
- Named, relay-side and unchanged: a vm-mode relay reaches the host's loopback through
  its user network, the LAN and metadata, and records what it fetches
  (`relay-refuses-self-dial`); another build's claim listener answers until that build
  is claimed (decision 9).

## Tests

In `make test` (CI on Linux): both ends of the pair are close-on-exec, and a child
started after the pair exists holds neither (unix); the relay and build QEMU command
lines name no socket path and take their end by descriptor; the build VM command line's
device set per configuration (decision 4); the knobs' refusal and its message, in the
probe and in `run`, before a work directory exists; the Windows refusal, from the
function that decides it given the OS; the program's verdicts (pass, fail, `relay-side`,
`not run`) from recorded probe results and listener logs. `make lint` with `GOOS=darwin`
and `GOOS=windows` covers `tools/build-link/`.

Native, on **macos-qemu**, in the item's worktrees at the pushed heads, with no other
QEMU build running: `make build`, `make assets` and `make build-link`, which runs each
case in a direct-boot build and a `FROM alpine:3.21` build from the cached image (and
an `--image` build, by q1):

1. The relay answers: build A fetches over HTTPS and by HTTP, resolves a name and
   reaches the control plane; `warden inspect` verifies its ledger, which records the
   HTTPS and the HTTP fetch, each as its own complete channel. The name and the control
   plane are proved by the relay's answer alone: the ledger records neither.
2. Nothing else answers, from inside build A while build B runs on its own /30:
   - the guest has one network interface with a link, and its PCI devices are its disks,
     its seed, that NIC and the entropy source alone (on the Windows build's model, as
     decision 4); no 9p or virtiofs mount, no virtio-serial or vsock;
   - on the link, the relay's address on a port it does not serve, the host's addresses,
     `10.0.2.2` and `10.0.2.3`, build B's relay and guest addresses, 169.254.169.254 and
     a public address each answer exactly as an address that exists nowhere (192.0.2.1)
     does; IPv6 (the all-nodes group) gets no answer but the guest's own; an ARP sweep of
     the link finds only the relay;
   - through the relay, build B's forwarded claim port at `10.0.2.2` answers `502`,
     recorded in A's ledger; the host's loopback, LAN and link-local addresses and
     169.254.169.254 are each reported `relay-side`;
   - the host's listeners receive nothing from either build, but on a `relay-side`
     address;
   - while both run, no `vlan.sock` exists in either work directory, and `lsof` shows
     each relay QEMU alone holding its end of its pair and each build QEMU alone its
     build's.
3. Nothing of another build is visible. Markers are files in `/`, `/tmp`, `/var/tmp`
   and `/root`: build 1, kept (`--keep-vms`), writes them, and build 2, after it in the
   same configuration, sees none; `warden image verify` finds the cached image
   unchanged.
4. (waits on q1): for decision 3's configurations, `not applicable: by construction
   (DRV-80)`.

Also natively: with either knob set, a build is refused with its message, exit 1, and no
QEMU started. The evidence names the host's macOS and QEMU versions and the images used.
