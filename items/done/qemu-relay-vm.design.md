# qemu-relay-vm: design

Refs: driver = buildwarden-driver-qemu at `origin/program/componentization` (25bc70c),
kit = buildwarden at `origin/program/componentization` (88824a2, which has
relay-vm-footprint), relay release `v1.0.0-dev.1`, shape `relay-shape-linux-vm/v1.md` in
buildwarden-specs.

## Decisions

1. **The brief's approach, unchanged.** This is the driver's M6 adoption, with the released
   image. The driver gets it with the kit's relaysource.Get, honours relay_source,
   relay_shapes and relay_verify, accepts the linux-vm shape only, and defaults to a relay
   release pinned in the driver. It boots the image as the shape's document says, with the
   shared default CPUs of relay-vm-footprint, and until the claim watches the relay VM, so
   that a boot that stops ends the build with the console's reason. The direct-boot build VM
   gets a pinned kernel and modules of its own, in place of those of the Go relay VM's
   build. Both VMs take the machine type, CPU, console and firmware of an x86-64 host as
   well as an arm64 one, and make assets builds for either. The native build-link check
   expects the host's loopback, the LAN and the metadata address to be refused. The driver's
   guide, and buildwarden's configuration and bootstrap pages, follow.
2. **One default source, pinned in the driver**: the URL of release `v1.0.0-dev.1` (Jeff, q2;
   `v0.1.0-dev.3` until then), which carries the image, refuses private addresses, keeps the
   last exchange's end in the ledger and takes the trailing download timeout; a constant moved
   by an ordinary change. Why: the relay a build gets does not depend on the day.
3. **One compatible entry, `linux-vm/v1`**, which is also the default of `relay_shapes`, for
   the host's architecture (`Arch` is the host's `GOARCH`). Why: the relay VM runs the host's
   architecture, and a binary entry would need an image the driver builds itself.
4. **Nothing of the Go relay stays**: no relay VM is built by `make assets`, no Go relay is
   staged, and the per-build relay initrd (`relayvm.RelayInitrd`) goes. `go.mod` moves to a
   kit commit at or after 88824a2 and no longer names `cmd/relay` as a tool. Why: the
   driver no longer keeps the Go relay alive (the problem).
5. **The relay VM is booted as LINUXVM-7 to LINUXVM-12 and LINUXVM-25 say**: the entry's
   kernel and initramfs, unchanged, from the build's work directory where `Get` copied them;
   the memory and CPUs of Decision 6; the build link's socket-pair end as the first
   virtio-net-pci device and QEMU's user network, with the claim port forwarded to the
   host's loopback as today, as the second; a virtio-rng-pci device; `-no-reboot`. The
   kernel command line is exactly `console=<ttyS0|ttyAMA0> panic=-1
   warden.claim_token=<token>`: no `warden.net`, whose absence is `dhcp`, and no other
   `warden.` word. Why: `-no-reboot` with `panic=-1` makes a panic or a reset end the
   machine, which never boots twice with the same token.
6. **The relay VM's size is the kit's to decide**, from `relay_memory_mb` and `relay_cpus`,
   which the driver lists for `run` and `doctor` (DRV-72). `relaysource.CheckVMSize` is called
   in the preflight and `doctor` without a relay, and after `Get` with it, and the VM gets
   exactly what it returns: unset, the release's `memory_mib` (512 in the pinned release) and
   the kit's default CPUs (4, or half the host's, rounded up, whichever is lower). The driver
   has no default of its own. It gives the check two limits (DRV-86):
   - memory: the host's physical memory, `this host has`. Why: QEMU refuses more only once it
     is started;
   - CPUs: 32 on every host, `the qemu driver gives a relay VM`. Why: one number well below
     what QEMU's machines take (512 on `virt`; `q35` failed at 256, with TCG), with which the
     pinned image started its relay on both within the claim's 90 s. Throughput was not
     measured above 4. A count above the host's own is allowed: QEMU runs it.
7. **The relay VM's console is kept** (LINUXVM-21) as `relay.log` in the build's output
   directory (`Start.DiagnosticsDir`), and echoed to standard error under `-v`, with every
   occurrence of the claim token replaced by `<claim token>`. What that QEMU itself writes
   to standard error goes to the same places, so that a QEMU that refuses to start says why.
   Why: the kernel prints its command line, token included, among its first lines.
8. **Until `ClaimRelay` returns, the driver watches the relay's QEMU** and, when it exits,
   sends `exited` with `which: relay` (DRV-48), whose detail is the console's last lines;
   warden then cancels the claim at once. The watch ends when `ClaimRelay` returns.
   `capabilities.exited` stays false: watching the build VM is qemu-build-vm-exit-watch's.
9. **The machine follows the host**: `virt` on arm64 and `q35` on x86-64, for every VM the
   driver boots (the relay VM, the build VM, Windows' prepare and install too, which stay
   unvalidated on x86-64: qemu-windows-guests). The CPU is `host` under HVF and KVM; under
   TCG it is `cortex-a72` on arm64, as today, and `max` on x86-64, in place of `qemu64`. The
   console is `ttyAMA0` or `ttyS0`, as `consoleArg` has it.
10. **The UEFI firmware a disk-image build VM boots is found or refused**: the first file of
    a fixed list per architecture that exists, the list holding at least Homebrew's and
    QEMU's `edk2-<arch>-code.fd` and, for x86-64, Debian and Ubuntu's `/usr/share/ovmf/OVMF.fd`
    (the Linux machine runs Ubuntu 24.04, which has no `OVMF_CODE.fd`). None found is a
    fixable error before anything boots, in place of today's bare file name, which QEMU
    then fails to open. Direct boot and the relay VM need no firmware.
11. **KVM is used when `/dev/kvm` can be opened for reading and writing.** When it exists
    and cannot, the build is refused with the fix, in place of QEMU's own failure. When it is
    absent, the driver keeps today's fallback to TCG with its warning.
12. **The direct-boot build VM's kernel is Alpine 3.21's `linux-virt`, pinned** in
    `tools/build-vm/build-initramfs.sh` by version and by a SHA-256 per architecture, as
    busybox is, and its modules come from the same package. The script takes the
    architecture (`aarch64` or `x86_64`, from `make assets`' `ARCH`), and with it the Alpine
    mirror path, busybox's checksum and `warden-io`'s `GOARCH`. A pin Alpine no longer has
    fails as busybox's does, naming the two values to set.
13. **The build-link check expects the relay's 502** for `10.0.2.2`, `169.254.169.254` and
    each of the host's and its router's addresses that the relay refuses (the private and
    link-local ones) or cannot reach (every IPv6 one: the image has none), each recorded in
    the ledger. It adds one configuration with `[vm] upstream_allow = ["10.0.2.2"]` in which
    the host's loopback service is carried.
14. **A host's own public address is still reached, and is documented, not refused** (Jeff).
    The guide's "The build link" says that a build reaches, through its relay, what the host
    listens on at an address that is not private, from inside the host's firewall, and that it
    is recorded. The build-link check expects such an address to be carried and recorded, on
    a line that says so. Refusing it is the idea relay-reaches-host-public-address.

## How it works

buildwarden-driver-qemu:

```
probe, doctor:
    as today (host, knobs, image chain, qemu binaries, build link, resolvers)
    + the relay's five keys read and checked (the kit's; no download), the VM's size
      without a relay (Decision 6)
    + /dev/kvm openable when present (Decision 11)
    doctor no longer looks for relay VM assets

run:
    preflight; work dir
    resolve the build VM's config (direct boot: build-vm assets; disk: firmware, Decision 10)
    r := relaysource.Get(source, shapes, Compatible [linux-vm/v1], Arch GOARCH,
                         check, Dir work dir, CacheDir, Log -> "[warden] ...")
    size := relaysource.CheckVMSize(the two values, the two limits, r)   # before any VM
    describe the build environment; make the link
    start the relay QEMU (Decision 5), its console -> relay.log, token redacted (Decision 7)
    watch := driver.WatchExit(host, ExitedRelay, relay QEMU's exit, last console lines)
    host.ClaimRelay(...)             # claim_values unchanged; upstream_allow is warden's
    watch()                          # stop the watch, whatever ClaimRelay returned
    start the build VM; Started; Wait; stop both, as today
```

`make build` builds the driver, `warden`, and `warden-io` for Linux and Windows guests: no
relay. `make assets` builds only the build VM's kernel and initramfs for the host's
architecture, into `dist/build-vm-vmlinuz`, `dist/build-vm-initramfs.cpio.gz` and its
link-channel stamp. `loop-profile.yaml` gets `linux-kvm` under `native.check`
(`[qemu-system-x86_64, --version]`) and `native.unaffected`, as `macos-qemu` has; AGENTS.md,
"Tests", gets the Linux steps and names `linux-kvm` as the Linux host.

buildwarden, docs only: the pages that describe the qemu driver's relay, its requirements or
what a build reaches through it say what this driver now does and link its guide:
`configuration.md` (the relay's three keys and "The relay VM's size", which say that no
driver, or no VM driver, reads them; and `[vm] upstream_allow`'s "No driver's relay takes
this key yet"), `drivers.md` (requirements, setup, and the relay initramfs that needs
nothing), `output.md` (`relay.log`), `network-isolation.md`'s metadata row and
`bootstrap.md`'s qemu rows. The frozen copy and its pages' description of it are unchanged.

**Merge order**: the driver first, then buildwarden. No tag of Jeff's is needed: the relay
release is `v1.0.0-dev.1`, and the kit is pinned by its commit.

## What a user sees

- **`relay_source`, `relay_shapes`, `relay_verify`** under `[driver.qemu]` and `[driver]`,
  for `run` and `doctor`, as the driver contract has them. Defaults: the pinned release's
  URL, `["linux-vm/v1"]`, `none`. `describe` lists all three, and
  `capabilities.relay_shapes: ["linux-vm/v1"]`. The keys' help states each default.
- **`relay_memory_mb`, `relay_cpus`** in the same tables, for `run` and `doctor`, integers,
  with the defaults and floors of Decision 6; `describe` lists both. No flag and no variable.
  A `warden` older than the kit pin refuses the driver for them: the guide names the version
  it needs, and `make build` builds one.
- Lines: `[warden] Downloading relay 1.0.0-dev.1 from <source>` (the kit's, on a download
  only).
- **`relay.log`** in the build's output directory: the relay VM's console, the token
  replaced by `<claim token>`. With `-v` it is also on standard error, as today.
- **A relay VM that stops before its claim**, through warden's own prefix:
  `[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (<how>):
  <the console's last lines, joined by " / ">; its console is in <output>/relay.log`, where
  `<how>` is `it powered off` for QEMU's exit status 0 and `QEMU exit status <n>` otherwise.
- New refusals, each with `To fix:`:
  - `/dev/kvm is not usable by this user: <error>` / `add your user to the kvm group (sudo
    usermod -aG kvm $USER) and log in again`
  - `no UEFI firmware for <arch> found (looked for <paths>)` / `install it: brew install
    qemu` on macOS, `apt install ovmf` (x86-64) or `apt install qemu-efi-aarch64` (arm64)
    on Linux, `(or your distro's equivalent)`
  - the kit's refusals of the five keys, of the size and of the release, unchanged. With this
    driver's limits: `<place>: 128 is more than the 32 CPUs that the qemu driver gives a relay
    VM` / `set it to 32 or less`, and `<place>: 65536 is more than the 32768 MiB that this
    host has` / `set it to 32768 or less`.
- **Gone**: `make assets`' relay VM and `dist/relay-vm-vmlinuz`,
  `dist/relay-vm-initramfs.cpio.gz`, `dist/warden-relay-linux-<arch>`; the error `qemu relay
  VM assets (kernel + initramfs) not found` and the fixes naming `make assets` for them.
- **Requirements**: an arm64 Mac, or an x86-64 or arm64 Linux host, with
  `qemu-system-<host arch>` and `qemu-img`; on x86-64 Linux, OVMF for disk images. Intel Macs
  are not supported. Installation lines for `qemu-system-x86` and `ovmf` are added.
- **Docs in the same change**: the driver's guide (Requirements, Installation, Setup, the
  relay, its keys and its VM's size, "The build link"'s reach with Decision 14,
  `relay.log`), `docs/installation.md`, and AGENTS.md's native cases.

## Defaults and fallbacks

- The default source is the pinned release, the default entry `linux-vm/v1`, the default
  check none. A source that cannot be read is an error: nothing else is tried (the kit).
- The relay VM's memory: the release's figure, which is also the floor; a release that states
  none and no `relay_memory_mb` is refused (the kit).
- The relay VM's CPUs: the kit's default, so 1 on a host with 1 or 2 CPUs, the Linux machine
  included, where the driver gives 2 today; floor 1.
- The limits: the host's physical memory and 32 CPUs, with no override. Nothing is raised or
  lowered to fit, a default included.
- The build VM's defaults (4 CPUs, 4096 MiB) are unchanged.
- Acceleration: HVF on macOS; KVM on Linux when `/dev/kvm` exists, refused when it cannot
  be opened; TCG with today's warning when it is absent (kept). The CPU under TCG on x86-64
  becomes `max`.
- The machine type and firmware follow the host's architecture; neither has an override.
  No firmware found is an error (Decision 10): the bare-name fallback goes.
- `relay.log` goes to the output directory warden gives; none other.

## Security

- **What a build reaches** narrows: the relay refuses loopback, private, link-local and
  metadata addresses (GUEST-46), so `10.0.2.2` (the host's loopback through QEMU's user
  network), the host's LAN and `169.254.169.254` answer 502, except the addresses
  `[vm] upstream_allow` lists, which warden puts in the claim. The guide says to list a
  service's own address, and that `10.0.2.2` opens every service on the host's loopback. A
  host's own public address is not private and is still reached, from inside the host's
  firewall, as today: Jeff chose to document it and fix it later (Decision 14).
- **The relay**: no check by default, as the driver contract says; `relay_verify` turns one
  on. `Get` copies the files into the build's directory before it checks them, and QEMU
  boots the copies, so what was checked is what runs.
- **The claim token** stays on QEMU's command line, visible in the host's process list as
  today and as LINUXVM-12 says. It is kept out of `relay.log` and out of the error.
- **The relay VM's size** comes from the operator's file and release, never from the build.
- **The build link** is unchanged: the socket pair, the relay VM's first NIC.
- **The direct-boot kernel** is checked against its pinned SHA-256 when `make assets`
  downloads it; today's came unchecked from the relay VM's build cache.

## Tests

- **Unit**: the relay QEMU's arguments on arm64 and x86-64 (machine, CPU per acceleration,
  devices in order, `-no-reboot`, the command line's words exactly); the build QEMU's on
  both; the five keys from each place they can be set, and `describe`; the request given
  to `Get`; the size on QEMU's command line, unset and set, and what the check is given (both
  limits; no relay in the probe and `doctor`, the relay in `run`), with a refusal before any
  QEMU starts; the console's redaction, across lines; the watch: an exit before the claim sends
  one `exited` with the last lines, none after `ClaimRelay` returned; the firmware lookup and
  its refusal; the KVM refusal; `tools/build-vm`'s scripts as text for both architectures;
  `tools/build-link`'s verdicts for the refused targets, a public host address and the
  `upstream_allow` configuration. The contract's static tier covers the keys.
- **CI**: `make lint` for Linux, macOS and Windows, `make test`, `make build`, the static
  tier.
- **`macos-qemu`** and **`linux-kvm`** (Ubuntu 24.04, qemu 8.2, KVM, 2 vCPUs), each after
  `make test`, `make build` and `make assets`:
  1. AGENTS.md's cases 1 to 4 and 6 (doctor, setup, the builds, the ends, the suite, `make
     build-link`), and case 5's comparison on `macos-qemu` only, where the linked copy runs.
     That copy is run from a buildwarden checkout at the pin, whose own tools build its Go
     relay VM, since `make assets` no longer does; the new relay's lines, its `relay.log` and
     its refusals join the differences allowed;
  2. a default build twice: the first downloads the release, the second does not; `warden
     inspect` passes, and `relay.log` has `relay 1.0.0-dev.1 started: mode vm` and no token;
  3. `relay_source` as a local copy of the release with `relay_verify = "manifest"`, then
     `relay_verify` naming a wrong digest, which fails before any VM boots;
  4. `relay_source` as a release directory whose initramfs is an empty file: the build
     stops within seconds with the console's last lines and the path of `relay.log`;
  5. `make build-link`, its evidence kept, with the expectations of Decisions 13 and 14: on
     `linux-kvm`, whose host has a public address, that address is carried and recorded;
  6. the relay VM's size, read from its QEMU's command line while a build runs: with nothing
     set, 512 MiB and the default CPUs (1 on `linux-kvm`); with `relay_memory_mb = 1024` and
     `relay_cpus = 2`, those, and the build passes; `relay_memory_mb = 256` and `relay_cpus =
     33` each refused with no QEMU started, and `relay_cpus = 0` by `doctor`. On `macos-qemu`
     a build with `relay_cpus = 32` passes: HVF at the limit is untried, and a Mac that cannot
     run it is a fail, not a lower number chosen by the builder.
