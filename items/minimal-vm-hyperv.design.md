# minimal-vm-hyperv: design

Refs: relay = buildwarden-relay@2303fb9 (`origin/program/componentization`); the hyperv
driver's `tools/relay-disk/`, `tools/build-link/` and
`internal/hyperv/{provision,relaydisk,relayseed}.go` at driver@395504a
(`origin/program/componentization`); Alpine 3.25.0's x86_64 netboot (`linux-virt
7.3.7-1-virt`) and v3.25/main's `systemd-efistub 262.2-r0`.

## Decisions

1. **The brief's approach, unchanged.** The kernel, the initramfs and the command line go
   into one UEFI file on a small VHDX, as the hyperv driver's `tools/relay-disk` builds its
   own today, and the module list gains what Hyper-V needs. How each launch's values reach
   the relay is decision 5. The proof on Hyper-V is real builds through the hyperv driver,
   not the conformance harness (decision 13).
2. **It is a variant, x86_64 alone** (relay-minimal-vm, decision 9): built on Linux by
   `cargo xtask appliance build -platform hyperv` to `target/appliance/x86_64-hyperv/`,
   with its own manifest, from the same pinned kernel, the same `relay-init` and the same
   `relay` binary as the common image. Its `vmlinuz` is the common image's byte for byte
   (on x86_64 it is Alpine's bzImage, `unpacked: false`, which carries the kernel's EFI stub).
3. **Its initramfs is the common one plus four modules**, listed in
   `appliance/modules-hyperv` in this order: `hv_utils` (time synchronization from the
   host), `hv_storvsc` (the SCSI controller the seed CD is on), `sr_mod` and `isofs`, with
   what they need (`cdrom`). `hv_vmbus` and `hv_netvsc` are built in. `hv_utils` comes
   first so that the clock is the host's before the relay starts: without it the guest's
   clock was 8 h behind UTC on windows-hyperv, from the firmware's local-time clock. Why a
   list of its own and not the one list: `hv_utils` and `hv_storvsc` register on VMBus and
   their load fails (`ENODEV`) where there is no VMBus, so in the common list they would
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
    `init: stopped: loading hv_utils: ` line and power-off. Why: with no VMBus the first
    module of `appliance/modules-hyperv` cannot load (decision 3), so that line is as far
    as qemu reaches, and it shows the firmware, the stub, the command line, the kernel and
    the init's start on the variant's own initramfs. The seed path is the unit tests' and
    windows-hyperv's.
12. **Secure Boot stays off, and the UKI is not signed**, as the driver's disk is today
    (`Set-VMFirmware -EnableSecureBoot Off`). A signature would need a key of
    BuildWarden's, and trust in the image is its operator's (GLOBAL-12).
13. **No relay suites run on Hyper-V, and the harness gains nothing** (Jeff, q1). The
    proof on windows-hyperv is real builds through the hyperv driver as it stands on its
    trunk but for a newer kit (Jeff, q2) and the build VM's clock corrected (Jeff, by card), both in the round's worktree only, with this disk put beside it under the driver's name and stamp in place of its
    own, and the same builds timed with each disk on the same machine (Tests). The relay
    and its init are held by their suites on qemu, unchanged.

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

**On windows-hyperv**, nothing of the relay's runs but the disk: the round takes CI's
`appliance-x86_64-hyperv` of the pushed head, puts `appliance.vhdx` beside a copy of the
driver built from its trunk as `hyperv-relay-boot.vhdx` with the one-line stamp
`hyperv-relay-boot.link-channel` (`WARDEN_LINK_CHANNEL=2`), and runs builds through it
and through a second copy beside the driver's own disk (Tests). The relay repository
gains no script, stamp or file of the driver's; the stamp is the round's.

**Merge order**: one pull request, `buildwarden-relay` `feat/minimal-vm-hyperv` into
`program/componentization`. Before the windows-hyperv round, relay-vm-announce-address
is merged into the relay's trunk and the trunk into this branch (both change the init),
and hyperv-rounds-keep-service is merged into the driver's trunk, so that the round can
run unattended and its claim waits are not the 60 s ARP stall.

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
  appliance check: ok: under UEFI with no VMBus: `init: stopped: loading hv_utils: <error>`, then power-off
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
  `appliance/modules`' form, each with its comment of why.
- **`pins.toml` `[appliance.x86_64]`** gains `efistub = { url = "...", sha256 = "..." }`;
  `[appliance.aarch64]` keeps exactly `alpine` and `netboot`.
- **Boot keys** (`docs/running.md`): `warden.keys=seed`, on the command line alone, and
  `warden.seed=1`, in the seed alone. **The relay seed** is described there as the
  driver's README describes it: the CD, its label, its file, its keys. On the variant
  the token is in the seed, not on the command line.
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
  disk, its modules, its command line, the seed, its keys and console lines, that it
  needs Secure Boot off and the Time Synchronization integration service on, that
  Hyper-V's NAT has no DHCP server so a seed names a static upstream there),
  `docs/invariants.md` (the init also mounts the seed CD read-only and reads one file of
  it), `CONTRIBUTING.md` and xtask's usage text.

## Defaults and fallbacks

- Without `warden.keys`, the keys are the command line's, as today; `seed` is its one
  value. No image but the hyperv variant carries it.
- `warden.net` defaults to `dhcp` in a seed, as on the command line.
- `-platform` has no default: without it `appliance build` and `check` are today's.
- No fallback: a variant with no seed, or a seed with no `warden.seed=1`, stops; the
  init never reads the command line's keys when it was told the seed. A host with Time
  Synchronization off gives the guest the firmware's clock: nothing corrects it, and the
  round's clock case shows it.

## Security

The init stays the trust boundary, and nothing in the build environment reaches it.

- **New parsing, from the host**: the CD's volume descriptor and one file of at most
  4 KiB, read before any link is up, in safe Rust, by the same key code as the command
  line. The kernel's `isofs` parses the image, which the host made; the host, which
  starts the VM, is trusted with more than that already (it holds the token).
- **Read once, mounted briefly**: the CD is mounted read-only and unmounted before the
  network comes up; nothing of it stays but the keys.
- **`hv_utils`** gives the host the guest's clock, its heartbeat and an orderly
  shutdown, over VMBus, which only the host reaches; its key-value and backup ends
  answer nothing without their daemons, which the image has not. The host is trusted
  with the VM already. The build VM reaches none of it: it is another VM, on another
  switch.
- **No respawn on Hyper-V**: no `panic=-1`, so a panic halts rather than restarts a VM
  that would offer its claim again (decision 7).
- **The token** is in the seed, visible to whoever can read the host's file and to the
  guest's init and relay; never on the console. The command line holds none.
- **Secure Boot off**, as today's disk: the firmware does not check the UKI; the host's
  file is trusted as the operator's (GLOBAL-12).
- **Supply chain**: one more download, the stub's package, pinned by sha256.
- **The round** runs the driver's existing builds unelevated, the network service
  installed as hyperv-rounds-keep-service leaves it, and changes no firewall rule,
  switch or address on the host.

## Tests

- **Unit** (`appliance/init`): the seed's keys as a table, every refusal above; a label
  other than `WARDENRELAY`; a file over 4 KiB; `warden.keys=seed` with another `warden.`
  word on the command line; `warden.seed` or `warden.keys=<other>` on the command line;
  the order: the seed is unmounted before any link is up.
- **Unit** (xtask): the pins' `efistub` read, refused on aarch64, moved by `update` and
  judged by `check-update`; the variant's load order, `hv_utils` first of the variant's;
  its manifest against the files read back; the disk read back: one partition, one file,
  the UKI's sections; the same UKI gives the same disk; and a seed in the form the
  hyperv driver's `relayseed.go` renders (its six lines, as text) is read and settled.
- **CI**: the `appliance` job's x86_64 leg runs `appliance build -platform hyperv` and
  `appliance check -platform hyperv` after the common image's, and uploads the artifact
  last; the `images` job runs the same check on the merge with the trunk.
- **The common images**: CI's `appliance check` and `check-firewall` of both
  architectures, and the five relay suites on qemu, unchanged, hold that the init's
  command-line path is as it was.
- **windows-hyperv**, at the pushed head, the driver at its trunk's head in a clean
  worktree of its own (both named in the evidence), its `make build`, `make warden` and
  `make relay-disk` run there, after two changes made in that worktree only, never
  committed or pushed. First (Jeff, 2026-12-24, by card) `git apply` of
  `evidence/minimal-vm-hyperv/guest-clock.patch`, taken with `git show
  origin/queue:evidence/minimal-vm-hyperv/guest-clock.patch` as a Windows checkout's CRLF copy
  does not apply: the first line of the build VM's
  `warden-run.ps1` moves its clock by the host's offset from UTC, because the VM reads the
  host's local time as UTC and its integration services stay off. With it two unit tests
  fail as expected, `TestStageSeedDir` and `TestStageSeedDirConfiguredLink`: they hold the
  script unchanged, and the driver's own change updates them. Second (Jeff, q2): `go get github.com/buildwarden/buildwarden@84a205622f79`
  and `go mod tidy`, so that both A and B are built on the kit whose claim always carries
  `upstream_ca_certs`, which the relay requires. The evidence keeps the whole diff. The disk is CI's `appliance-x86_64-hyperv` of the pushed
  head's run, its files checked against its manifest; with no such artifact the round
  could not run. Two directories, each with a copy of `warden.exe` and
  `warden-driver-hyperv.exe`: **A** with the driver's own disk and stamps, **B** with
  this `appliance.vhdx` as `hyperv-relay-boot.vhdx` and the stamp
  `WARDEN_LINK_CHANNEL=2`. The relay VM's COM1 pipe (`\\.\pipe\warden-relay-<id>`) is
  read in each build with the host's UTC time on each line.
  1. **Adoption, first**: one one-line build through B exits 0, and its console shows
     `init: keys from the relay seed: ` with the six keys and the relay claimed. If the
     driver, with those two changes and no other, cannot run it, the round fails here with what was seen: a fix
     beyond this disk is a driver change, outside the brief, and goes to Jeff.
  2. **Real builds and ledgers**: the driver's `make build-link` with `-dist` B, on the
     host's durable network, `-network warden-dev` (Jeff, q2; the disk takes its address from the seed
     whichever NAT it is behind, and the service's own NAT needs an elevated swap): every line passes (its fetches, name lookup, control plane,
     the ledgers verify, the link lines), exit 0.
  3. **Clock**: in each build of B, every relay log line's own RFC 3339 time is within
     2 s of the host's UTC time at which the pipe gave it. And the build VM's: a one-line
     build of B that prints the guest's UTC time is within 5 s of the host's.
  4. **Timing, side by side**, A and B alternated, five builds each: the claim wait
     (the relay's first console line to its claim, by the pipe's times) and the whole
     build's time (the `warden` command, start to exit), of a one-line build.
  5. **Throughput, side by side**, A and B alternated, five builds each: a build that
     fetches, through its relay, a 256 MiB body from an HTTP origin on the host's NAT
     address, over one connection and over 8 at once, and a public HTTPS file of the
     pins (Alpine's netboot tarball) over one and over 8; MiB/s from the guest's
     fetch times, and each build's ledger verifies. This relay refuses private addresses,
     so B's throughput project, and no other project of the round, sets in its
     `warden.toml` `[vm] upstream_allow` to the origin's one address (the host's on
     `warden-dev`, 192.168.250.1). A's sets none: its relay refuses the key and does not
     refuse the address. The origin runs only while case 5 does. If the host's firewall
     keeps a relay from it, no rule is changed: the evidence says so, and it goes to Jeff.
  The evidence gives cases 4 and 5 as medians and ranges, A beside B, with the machine,
  the driver's commit and both disks' sources. No figure has a limit: a result of B
  clearly slower than A's is a question to Jeff with the figures, not a fail. The
  round's own scripts and the throughput build's project are kept in the evidence,
  verbatim, so that a later round runs the same.
