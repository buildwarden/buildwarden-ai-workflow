# qemu-relay-vm: design

Refs: driver = buildwarden-driver-qemu at `origin/program/componentization` (25bc70c),
kit = buildwarden at `origin/program/componentization` (84a20562), relay release
`v0.1.0-dev.3`, shape `relay-shape-linux-vm/v1.md` in buildwarden-specs.

## Decisions

1. **The brief's approach, unchanged.** This is the driver's M6 adoption, with the released
   image. The driver gets it with the kit's relaysource.Get, honours relay_source,
   relay_shapes and relay_verify, accepts the linux-vm shape only, and defaults to a relay
   release pinned in the driver. It boots the image as the shape's document says, with 2
   CPUs, and until the claim watches the relay VM, so that a boot that stops ends the build
   with the console's reason. The direct-boot build VM gets a pinned kernel and modules of
   its own, in place of those of the Go relay VM's build. Both VMs take the machine type,
   CPU, console and firmware of an x86-64 host as well as an arm64 one, and make assets
   builds for either. The native build-link check expects the host's loopback, the LAN and
   the metadata address to be refused. The driver's guide, and buildwarden's configuration
   and bootstrap pages, follow.
2. **One default source, pinned in the driver**: the URL of release `v0.1.0-dev.3`, the first
   that carries the image and refuses private addresses, a constant moved by an ordinary
   change. Why: the relay a build gets does not depend on the day.
3. **One compatible entry, `linux-vm/v1`**, which is also the default of `relay_shapes`, for
   the host's architecture (`Arch` is the host's `GOARCH`). Why: the relay VM runs the host's
   architecture, and a binary entry would need an image the driver builds itself.
4. **Nothing of the Go relay stays**: no relay VM is built by `make assets`, no Go relay is
   staged, and the per-build relay initrd (`relayvm.RelayInitrd`) goes. `go.mod` moves to a
   kit commit at or after 84a20562 and no longer names `cmd/relay` as a tool. Why: the
   driver no longer keeps the Go relay alive (the problem).
5. **The relay VM is booted as LINUXVM-7 to LINUXVM-12 and LINUXVM-25 say**: the entry's
   kernel and initramfs, unchanged, from the build's work directory where `Get` copied them;
   2 CPUs; the build link's socket-pair end as the first virtio-net-pci device and QEMU's
   user network, with the claim port forwarded to the host's loopback as today, as the
   second; a virtio-rng-pci device; `-no-reboot`. The kernel command line is exactly
   `console=<ttyS0|ttyAMA0> panic=-1 warden.claim_token=<token>`: no `warden.net`, whose
   absence is `dhcp`, and no other `warden.` word. Why: `-no-reboot` with `panic=-1` makes a
   panic or a reset end the machine, which never boots twice with the same token.
6. **The relay VM's memory is (asked, q1.1)** the entry's `memory_mib`, which the kit returns
   with the relay once the kit item q1.1 recommends has merged.
7. **The relay VM's console is kept** (LINUXVM-21) as `relay.log` in the build's output
   directory (`Start.DiagnosticsDir`), and echoed to standard error under `-v`, with every
   occurrence of the claim token replaced by `<claim token>`. Why: the kernel prints its
   command line, token included, among its first lines.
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
13. **The build-link check expects the relay's 502** for `10.0.2.2`, the host's LAN address
    and `169.254.169.254`, each recorded in the ledger, and adds one configuration with
    `[vm] upstream_allow = ["10.0.2.2"]` in which the host's loopback service is carried.
    The host's public address is expected as q1.2 settles (asked).

## How it works

buildwarden-driver-qemu:

```
probe, doctor:
    as today (host, knobs, image chain, qemu binaries, build link, resolvers)
    + the three keys read and checked (the kit's; no download)
    + /dev/kvm openable when present (Decision 11)
    doctor no longer looks for relay VM assets

run:
    preflight; work dir
    resolve the build VM's config (direct boot: build-vm assets; disk: firmware, Decision 10)
    r := relaysource.Get(source, shapes, Compatible [linux-vm/v1], Arch GOARCH,
                         check, Dir work dir, CacheDir, Log -> "[warden] ...")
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

buildwarden, docs only: the pages that describe the qemu driver's relay, its requirements
or what a build reaches through it say what this driver now does and link its guide:
`configuration.md` (the relay's keys, and `[vm] upstream_allow`'s "until a driver has"),
`drivers.md` (requirements, setup, and the relay initramfs that needs nothing),
`output.md` (`relay.log`), `network-isolation.md`'s metadata row and `bootstrap.md`'s qemu
rows. The frozen copy and its pages' description of it are unchanged.

**Merge order**: the driver first, then buildwarden. No tag of Jeff's is needed: the relay
release is `v0.1.0-dev.3`, and the kit is pinned by its commit.

## What a user sees

- **`relay_source`, `relay_shapes`, `relay_verify`** under `[driver.qemu]` and `[driver]`,
  for `run` and `doctor`, as the driver contract has them. Defaults: the pinned release's
  URL, `["linux-vm/v1"]`, `none`. `describe` lists all three, and
  `capabilities.relay_shapes: ["linux-vm/v1"]`. The keys' help states each default.
- Lines: `[warden] Downloading relay 0.1.0-dev.3 from <source>` (the kit's, on a download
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
  - the kit's refusals of the three keys and of the release, unchanged.
- **Gone**: `make assets`' relay VM and `dist/relay-vm-vmlinuz`,
  `dist/relay-vm-initramfs.cpio.gz`, `dist/warden-relay-linux-<arch>`; the error `qemu relay
  VM assets (kernel + initramfs) not found` and the fixes naming `make assets` for them.
- **Requirements**: an arm64 Mac, or an x86-64 or arm64 Linux host, with
  `qemu-system-<host arch>` and `qemu-img`; on x86-64 Linux, OVMF for disk images. Intel Macs
  are not supported. Installation lines for `qemu-system-x86` and `ovmf` are added.
- **Docs in the same change**: the driver's guide (Requirements, Installation, Setup, the
  relay and its keys, "The build link"'s reach, `relay.log`), `docs/installation.md`, and
  AGENTS.md's native cases.

## Defaults and fallbacks

- The default source is the pinned release, the default entry `linux-vm/v1`, the default
  check none. A source that cannot be read is an error: nothing else is tried (the kit).
- The relay VM: 2 CPUs; its memory as q1.1 settles (asked). The build VM's defaults (4 CPUs,
  4096 MiB) are unchanged.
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
  host's own public address is not private, and is reached as q1.2 settles (asked).
- **The relay**: no check by default, as the driver contract says; `relay_verify` turns one
  on. `Get` copies the files into the build's directory before it checks them, and QEMU
  boots the copies, so what was checked is what runs.
- **The claim token** stays on QEMU's command line, visible in the host's process list as
  today and as LINUXVM-12 says. It is kept out of `relay.log` and out of the error.
- **The build link** is unchanged: the socket pair, the relay VM's first NIC.
- **The direct-boot kernel** is checked against its pinned SHA-256 when `make assets`
  downloads it; today's came unchecked from the relay VM's build cache.

## Tests

- **Unit**: the relay QEMU's arguments on arm64 and x86-64 (machine, CPU per acceleration,
  devices in order, `-no-reboot`, the command line's words exactly); the build QEMU's on
  both; the three keys from each place they can be set, and `describe`; the request given
  to `Get`; the console's redaction, across lines; the watch: an exit before the claim sends
  one `exited` with the last lines, none after `ClaimRelay` returned; the firmware lookup and
  its refusal; the KVM refusal; `tools/build-vm`'s scripts as text for both architectures;
  `tools/build-link`'s verdicts for the refused targets and the `upstream_allow`
  configuration. The contract's static tier covers the keys.
- **CI**: `make lint` for Linux, macOS and Windows, `make test`, `make build`, the static
  tier.
- **`macos-qemu`** and **`linux-kvm`** (Ubuntu 24.04, qemu 8.2, KVM, 2 vCPUs), each after
  `make test`, `make build` and `make assets`:
  1. AGENTS.md's cases 1 to 4 and 6 (doctor, setup, the builds, the ends, the suite, `make
     build-link`), and case 5's comparison on `macos-qemu` only, where the linked copy runs;
  2. a default build twice: the first downloads the release, the second does not; `warden
     inspect` passes, and `relay.log` has `relay 0.1.0-dev.3 started: mode vm` and no token;
  3. `relay_source` as a local copy of the release with `relay_verify = "manifest"`, then
     `relay_verify` naming a wrong digest, which fails before any VM boots;
  4. `relay_source` as a release directory whose initramfs is an empty file: the build
     stops within seconds with the console's last lines and the path of `relay.log`;
  5. `make build-link`, its evidence kept, with Decision 13's expectations.
