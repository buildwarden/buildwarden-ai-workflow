# minimal-vm-hyperv: design

Refs: relay = buildwarden-relay@b7975e6, specs = buildwarden-specs@7a2ad21 (each
`origin/program/componentization`); the hyperv driver's `tools/relay-disk/` and
`internal/hyperv/{provision,relayseed}.go` at driver@395504a; Alpine 3.25.0's x86_64
netboot (`linux-virt 7.3.7-1-virt`) and v3.25/main's `systemd-efistub 262.2-r0`.

**Stopped at q1** (how the harness reaches a Hyper-V VM). The image, its build, its boot
interface and its CI checks are written; what the harness does on windows-hyperv, the
buildwarden-specs entry, the round's cases and the merge order wait for the answer.

## Decisions

1. **The brief's approach, unchanged.** The kernel, the initramfs and the command line go
   into one UEFI file on a small VHDX, as the hyperv driver's `tools/relay-disk` builds its
   own today, and the module list gains what Hyper-V needs. How each launch's values reach
   the relay is decision 5; how the harness reaches a Hyper-V VM is q1.
2. **It is a variant, x86_64 alone** (relay-minimal-vm, decision 9): built on Linux by
   `cargo xtask appliance build -platform hyperv` to `target/appliance/x86_64-hyperv/`,
   with its own manifest, from the same pinned kernel, the same `relay-init` and the same
   `relay` binary as the common image. Its `vmlinuz` is the common image's byte for byte
   (on x86_64 it is Alpine's bzImage, `unpacked: false`, which carries the kernel's EFI stub).
3. **Its initramfs is the common one plus three modules**, listed in
   `appliance/modules-hyperv`: `hv_storvsc` (the SCSI controller the seed CD is on),
   `sr_mod` and `isofs`, with what they need (`cdrom`). `hv_vmbus` and `hv_netvsc` are
   built in. Why a list of its own and not the one list: `hv_storvsc` registers on VMBus
   and its load fails (`ENODEV`) where there is no VMBus, so in the common list it would
   stop every qemu, vz and firecracker boot, and the init does not skip a failed load.
4. **The UKI's stub is Alpine's `systemd-efistub`** of the pinned release's branch, pinned
   in `pins.toml` `[appliance.x86_64]` by URL and sha256 like the netboot tarball, and
   moved by `appliance update` with it. Why: the kernel's own EFI stub takes its command
   line and initrd from the firmware's load options, which a Hyper-V generation 2 VM's
   default boot entry does not give; systemd's stub reads them from the file's own
   sections, as the driver's disk does today with Ubuntu's stub. Taking it from the same
   distribution keeps every input from one place, pinned.
5. **Each launch's values reach the relay on the relay seed, the driver's channel 2,
   unchanged**: an ISO 9660 CD with volume label `WARDENRELAY`, attached before the VM
   starts, holding `warden-relay.conf`, one `warden.<key>=<value>` per line, among them
   `warden.seed=1`. Why: a generation 2 VM's firmware gives the host no per-boot command
   line, so the UKI's is fixed; the seed is the per-launch channel the hyperv driver
   already writes for every build (`relayseed.go`), so its M6 adoption changes the disk it
   boots and not how it boots one. Turned down: a disk per launch (the driver would build
   FAT and PE files on Windows), Key-Value Pair Exchange (a daemon protocol in PID 1, and
   only once the VM runs), the stub's load-option override (no host control of a
   generation 2 boot entry).
6. **The variant's command line says where its keys are**: `console=ttyS0 quiet
   warden.keys=seed`. With `warden.keys=seed` the init reads the boot keys from the seed
   alone, and any other `warden.` word on the command line stops the boot; without it, as
   in every other image, from the command line alone. Why: the image states its one
   channel; the init does not guess it from the hardware it finds.
7. **No `panic=` on the variant's command line**, where the qemu targets give `panic=-1`:
   a panic halts the VM. Why: a generation 2 VM that resets is started again, and the
   second boot, with the same seed, would offer a fresh claimable relay with the same
   token, which "no respawn" forbids. A halted VM is the driver's timeout, with the
   console as the evidence.
8. **The seed's keys are the command line's keys**, read and refused by the same code,
   plus `warden.seed`, which must be `1` and is known only in the seed. The CD must be
   `/dev/sr0` within 10 s of the modules' load, with the volume label `WARDENRELAY` in
   its primary volume descriptor; it is mounted read-only, `warden-relay.conf` is read
   (at most 4 KiB), and it is unmounted before any link is up. `warden.net=dhcp` stays
   allowed in a seed, and the default, as on the command line.
9. **The disk is GPT with one FAT32 EFI system partition of 64 MiB holding one file,
   `\EFI\BOOT\BOOTX64.EFI`, the UKI, as a fixed VHDX**: the driver's layout. It carries no
   time and no random identifier, so the same UKI gives the same disk. How the UKI, the
   FAT, the GPT and the VHDX are written is the builder's; a tool the build needs and
   lacks is refused with the command that installs it, as `unsquashfs` is.
10. **CI builds it once, on Linux, and that output is what windows-hyperv boots**: the
    `appliance` job's x86_64 leg builds the variant after the common image, checks it and
    uploads `appliance-x86_64-hyperv`. Windows builds no image.
11. **`appliance check -platform hyperv` holds the variant to its manifest and boots it
    under UEFI**: on Linux it reads the disk back (one GPT partition, one file in its FAT,
    the UKI's `.linux`, `.initrd` and `.cmdline` the manifest's), then boots the VHDX
    under qemu with OVMF and no CD, and requires the console's
    `init: stopped: no relay seed (WARDENRELAY): no CD after 10 s` and power-off. Why:
    that is the firmware, the stub, the command line, the kernel and the init's seed path,
    everything of the variant that a Linux runner can reach; the rest is Hyper-V's (q1).
12. **Secure Boot stays off, and the UKI is not signed**, as the driver's disk is today
    (`Set-VMFirmware -EnableSecureBoot Off`). A signature would need a key of
    BuildWarden's, and trust in the image is its operator's (GLOBAL-12).

## How it works

```
appliance build -platform hyperv (Linux; x86_64):
    build the common x86_64 image, as `appliance build` does
    modules = appliance/modules, then appliance/modules-hyperv, and all they need, in
              load order
    initramfs = the common one's files, those modules and that load order
    fetch pins.toml [appliance.x86_64] efistub, check its sha256; take
              usr/lib/systemd/boot/efi/linuxx64.efi.stub from it, and nothing else
    uki  = the stub with .osrel, .cmdline ("console=ttyS0 quiet warden.keys=seed"),
           .linux (the common vmlinuz) and .initrd (this initramfs)
    disk = GPT, one 64 MiB FAT32 ESP holding \EFI\BOOT\BOOTX64.EFI = uki; a fixed VHDX
    write target/appliance/x86_64-hyperv/{initramfs, BOOTX64.EFI, appliance.vhdx,
          manifest.json}
```

The init, where it reads the keys (the rest of its flow is unchanged):

```
load the modules in order
cmdline = /proc/cmdline
if cmdline has warden.keys=seed:
    any other warden. word on cmdline: stop
    wait up to 10 s for /dev/sr0, or stop
    its volume label is WARDENRELAY, or stop
    mount it read-only (iso9660); read warden-relay.conf, at most 4 KiB; unmount
    keys = its words; warden.seed=1 among them, or stop
else:
    keys = cmdline's words; warden.seed or warden.keys among them: stop
read and settle the keys as today
```

**Update.** `appliance update` moves `efistub` with the release, to the newest build of
`systemd-efistub` in the branch's index; `check-update` treats it as part of the release:
a point release that moves both is still simple. Alpine keeps only a package's newest
build, so a locked stub URL can stop resolving; `appliance build -platform hyperv` then
stops and names `cargo xtask appliance update`.

**relay-shape-linux-vm** publishes the variant's files too; the manifest says nothing of
releases or shapes.

**The harness and windows-hyperv**: waiting on q1.

**Merge order**: waiting on q1.

## What a user sees

- **`cargo xtask appliance build -platform hyperv`**, on Linux; it builds x86_64 and
  refuses `-arch aarch64` with `appliance build: -platform hyperv is for x86_64 alone`.
  Its tools are those of `appliance build` and those decision 9 leaves to the builder,
  each named in `CONTRIBUTING.md`; a missing one is refused with its install command.
- **`cargo xtask appliance check -platform hyperv`**, on Linux, needing qemu and OVMF
  (`ovmf` on Ubuntu; refused with that command when missing). It exits 0 after
  ```
  appliance check: ok: the files are the ones manifest.json describes; its sha256 is <sum>
  appliance check: ok: appliance.vhdx holds BOOTX64.EFI alone, and its sections are the manifest's
  appliance check: ok: under UEFI with no seed: `init: stopped: no relay seed (WARDENRELAY): no CD after 10 s`, then power-off
  ```
  and 1 otherwise, with what was awaited and the console.
- **`target/appliance/x86_64-hyperv/`**: `initramfs`, `BOOTX64.EFI`, `appliance.vhdx`
  and `manifest.json`. The manifest has the common manifest's keys, `arch` `x86_64`,
  `kernel` the common one's entry, `initramfs` this initramfs's, and two more:
  - `uki`: `file` (`BOOTX64.EFI`), `size`, `sha256`, `cmdline`, and `stub`: `package`
    (`systemd-efistub`), `version`, `source` (`url`, `sha256`, `path`, `path_sha256`);
  - `disk`: `file` (`appliance.vhdx`), `size`, `sha256`, `format` (`vhdx-fixed`),
    `esp_mib` (64).
- **`appliance/modules-hyperv`**: the variant's further modules, one to a line, in
  `appliance/modules`' form.
- **`pins.toml` `[appliance.x86_64]`** gains `efistub = { url = "...", sha256 = "..." }`;
  `[appliance.aarch64]` keeps exactly `alpine` and `netboot`.
- **Boot keys** (`docs/running.md`): `warden.keys=seed`, on the command line alone, and
  `warden.seed=1`, in the seed alone. **The relay seed** is described there as the
  driver's README describes it: the CD, its label, its file, its keys.
- **Console**, new lines (the variant's console is COM1, `ttyS0`):
  - `init: keys from the relay seed: <names>`;
  - `init: stopped: no relay seed (WARDENRELAY): no CD after 10 s`;
  - `init: stopped: no relay seed (WARDENRELAY): the CD's label is <label>`;
  - `init: stopped: no relay seed (WARDENRELAY): the CD does not mount: <error>`;
  - `init: stopped: no relay seed (WARDENRELAY): the CD holds no warden-relay.conf`;
  - `init: stopped: no relay seed (WARDENRELAY): warden-relay.conf is over 4 KiB`;
  - `init: stopped: no relay seed (WARDENRELAY): no warden.seed=1`;
  - `init: stopped: warden.seed=<v> from the relay seed: want 1`;
  - `init: stopped: <key> on the kernel command line: with warden.keys=seed the relay seed alone carries the boot keys`;
  - `init: stopped: warden.keys=<v>: want seed` and
    `init: stopped: <key> is a key of the relay seed, not of the kernel command line`.
- **CI**: the artifact `appliance-x86_64-hyperv`, the four files above.
- No exit code changes.
- **Docs in the same change**: `docs/running.md` ("The appliance": the variant, its
  disk, its command line, the seed, its keys and console lines, that it needs Secure Boot
  off, that Hyper-V's NAT has no DHCP server so a seed names a static upstream there),
  `docs/invariants.md` (the init also mounts the seed CD read-only and reads one file of
  it), `CONTRIBUTING.md`, xtask's usage text, `conformance/README.md` and
  `conformance/targets/README.md` once q1 is answered.

## Defaults and fallbacks

- Without `warden.keys`, the keys are the command line's, as today; `seed` is its one
  value. No image but the hyperv variant carries it.
- `warden.net` defaults to `dhcp` in a seed, as on the command line.
- `-platform` has no default: without it `appliance build` and `check` are today's.
- No fallback: a variant with no seed, or a seed with no `warden.seed=1`, stops; the
  init never reads the command line's keys when it was told the seed.

## Security

The init stays the trust boundary, and nothing in the build environment reaches it.

- **New parsing, from the host**: the CD's volume descriptor and one file of at most
  4 KiB, read before any link is up, in safe Rust, by the same key code as the command
  line. The kernel's `isofs` parses the image, which the host made; the host, which
  starts the VM, is trusted with more than that already (it holds the token).
- **Read once, mounted briefly**: the CD is mounted read-only and unmounted before the
  network comes up; nothing of it stays but the keys.
- **No respawn on Hyper-V**: no `panic=-1`, so a panic halts rather than restarts a VM
  that would offer its claim again (decision 7).
- **The token** is in the seed, visible to whoever can read the host's file and to the
  guest's init and relay; never on the console. The command line holds none.
- **Secure Boot off**, as today's disk: the firmware does not check the UKI; the host's
  file is trusted as the operator's (GLOBAL-12).
- **Supply chain**: one more download, the stub's package, pinned by sha256.
- The harness's side on windows-hyperv: waiting on q1.

## Tests

- **Unit** (`appliance/init`): the seed's keys as a table, every refusal above; a label
  other than `WARDENRELAY`; a file over 4 KiB; `warden.keys=seed` with another `warden.`
  word on the command line; `warden.seed` or `warden.keys=<other>` on the command line;
  the order: the seed is unmounted before any link is up.
- **Unit** (xtask): the pins' `efistub` read, refused on aarch64, moved by `update` and
  judged by `check-update`; the variant's load order; its manifest against the files read
  back; the disk read back: one partition, one file, the UKI's sections; the same UKI
  gives the same disk; and a seed in the form the hyperv driver's `relayseed.go` renders
  (its six lines, as text) is read and settled.
- **CI**: the `appliance` job's x86_64 leg runs `appliance build -platform hyperv` and
  `appliance check -platform hyperv` after the common image's, and uploads the artifact
  last; the `images` job runs the same check on the merge with the trunk.
- **The common images**: CI's `appliance check` and `check-firewall` of both
  architectures, unchanged, hold that the init's command-line path is as it was.
- **windows-hyperv**: waiting on q1.
