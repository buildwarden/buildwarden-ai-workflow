# vm-image-by-prepared-name: validate/macos-qemu at driver-qemu bd972ce3652b, buildwarden 0ddebbaccae3

Session `macbook.attended-20261228T061317Z`, 2026-12-28, 06:32 to 06:39Z and 16:31 to 16:37Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1, darwin/arm64. Worktrees detached and clean at the pushed heads,
which had not moved at the end: buildwarden-driver-qemu `bd972ce3652b271f6866c4e1af5b75e8ca5a7b43` (PR 9) and buildwarden
`0ddebbaccae3c264d62fac6207787e02f4723dff` (PR 222), the kit pin too. No sudo, no install. QEMU from Homebrew with HVF; no
other `warden-driver-qemu` on PATH. This is the separate driver, not the old copy, except where the old copy is named.

## Result: pass

Cases 1 to 9 and 11 of AGENTS.md pass. **Not run**: 10 (PR 9 has no label `release`); in 11's tools part, the firmware
(the case asks for it or `qemu-img`; `qemu-img` was used); Windows guests.

**Two sittings, one gap.** The session's own script stopped at 06:39Z, near the end of case 11: it waited on its own process
sampler, which never ends. No build was stuck. It was found at 16:30Z; meanwhile the nightly run had removed the worktrees.
They were made again at the same heads and rebuilt, and only what was left was run: the end of 11, 4 and 6. The rebuilt
driver's SHA-256 differs from the first (ef39d1dc... and 0abe8902...), so 4, 6 and the end of 11 ran on another build of
the same commit.

1. **Host.** doctor ends `ok`; qemu `beside warden`; setup prints its one line.
2. **Builds.** Direct boot (7 signatures valid); alpine:3.21 and ubuntu:24.04 by file (disk `[ok]`, 13 valid each); image list
   and image verify exit 0; driver.json `beside-warden`. Both refusals: exit 1, no QEMU, no output directory.
3. **Ends.** SIGINT 130, SIGTERM 1, warden killed, driver killed: nothing left. Driver stopped and warden killed: clean
   removes 6, a second nothing. `--keep-vms` leaves its directory, which clean leaves too.
4. **The suite**, `--guest linux`: exit 0, 38 ok; skipped as not declared: ext, clean, shell, exited.
5. **Comparison** with the old copy at the pin: doctor, setup and image verify identical; image list differs by two vz rows
   (a vz binary is beside that warden); the direct build by two `hashing ... (first use or changed)` lines, for that copy's own
   VM files, just built.
6. **`make build-link`**: exit 0, 308 s: 793 pass, 0 fail, 3 not applicable.
7. **The relay's release**: `Downloading` in the first build only; no token in relay.log; a wrong digest refused with no QEMU;
   the empty initramfs ends in under 1 s.
8. **Size**: 512 MiB and 4 CPUs by default; 1024 and 2 when set; 32 CPUs builds; 256 MiB, 33 CPUs and 0 refused.
9. **One file**: every part as AGENTS.md has it.
11. **Images by name**, in a new `HOME`:
   - `ubuntu:24.04` from warden.toml: downloaded, then `already prepared` with no download; both pass and inspect `[ok]`.
   - `alpine:3.21` with `--no-auto-prepare`: refused, nothing made; the fix's command as printed exits 0; then it builds.
   - `debian:bookworm` and `ubuntu:22.04` build. **Debian redirects to https**, which the https-only rule allows:
     `https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-generic-arm64.qcow2` answers 302 to
     `https://laotzu.ftp.acc.umu.se/images/cloud/bookworm/latest/debian-12-generic-arm64.qcow2` (read with curl just before the
     build; the mirror can differ between requests).
   - `ubuntu`, `ubuntu:24.40` and a name with `--guest windows`: refused, no QEMU, no download. A file by path: no `image:` line.
   - `--auto-update`: `is the newest`, and builds; with a dead proxy it stops, naming curl's error.
   - Two first builds at once: one download, the other waits and says so, both pass.
   - `qemu-img` out of reach, image not prepared: refused before any download.
   - No separate driver: the refusal names the old copy compiled into `warden` and gives the ways on.

**The proxy part, as on linux-kvm.** With the proxy set for everything, the build without `--auto-update` fails too, on the
relay and not the image: `relay-release.json` is fetched from GitHub in every build. With GitHub's hosts in `NO_PROXY`, the
`--auto-update` build still stops and the one without it passes. Both runs are below. The case's text in AGENTS.md does not
say that GitHub has to stay reachable.

First sitting:

```
build: exit 0 in 5s
help: exit 0 in 0s
conf: exit 0 in 8s
live: exit 0 in 17s
test: exit 0 in 59s
driver-qemu-build: exit 0 in 5s
driver-qemu-test: exit 0 in 5s
driver-qemu-test.log: ok 6, fail 0, cached 0
test.log: ok 40, fail 0, cached 0
test-assets 0
~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist:
total 114768
-rwxr-xr-x@ 1 jeff  staff  19234066 Dec 27 22:32 warden
-rwxr-xr-x@ 1 jeff  staff  39525778 Dec 27 22:32 warden-driver-qemu

~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/internal/qemu/guestfiles:
total 48632
-rw-r--r--@ 1 jeff  staff      533 Dec 27 22:20 embedded.go
-rw-r--r--@ 1 jeff  staff     1767 Dec 27 22:20 embedded_test.go
-rw-r--r--@ 1 jeff  staff     1467 Dec 27 22:20 guestfiles.go
-rw-r--r--@ 1 jeff  staff  3365190 Dec 27 22:32 initramfs.cpio.gz
-rw-r--r--@ 1 jeff  staff       22 Dec 27 22:32 link-channel
-rw-r--r--@ 1 jeff  staff      211 Dec 27 22:20 stub.go
-rw-r--r--@ 1 jeff  staff      421 Dec 27 22:20 stub_test.go
-rwxr-xr-x@ 1 jeff  staff  9695744 Dec 27 22:32 vmlinuz
-rwxr-xr-x@ 1 jeff  staff  5898402 Dec 27 22:32 warden-io-linux
-rwxr-xr-x@ 1 jeff  staff  5903872 Dec 27 22:32 warden-io-windows.exe
Mon Dec 28 06:32:55 UTC 2026
######## a
## 1
== doctor: exit 0 in 0s; qemu command lines seen: 0
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
== list: exit 0 in 0s; qemu command lines seen: 0
qemu           dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden-driver-qemu  beside warden
== setup: exit 0 in 0s; qemu command lines seen: 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
## 7
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 9s; qemu command lines seen: 2
== dl2: exit 0 in 7s; qemu command lines seen: 2
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
== dl1-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 908 B audited
  SIGNATURES: ✅ All 7 signatures valid
relay 1.0.0-dev.1 started: mode vm
claim token placeholder: 1
token=<claim token
== dl2-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 908 B audited
  SIGNATURES: ✅ All 7 signatures valid
relay 1.0.0-dev.1 started: mode vm
claim token placeholder: 1
token=<claim token
-m 4096 -m 512 -smp 4
== local: exit 0 in 7s; qemu command lines seen: 2
== right: exit 0 in 7s; qemu command lines seen: 2
== wrong: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-qemu/vip/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
== empty: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (QEMU exit status 1): qemu-system-aarch64: could not load initrd '$TMPDIR/warden-qemu-amip45o7-2484357019/relay-initramfs'; its console is in ~/buildwarden-loop/.scratch/c-macos-qemu/vip/out/empty/relay.log
## 8
== size: exit 0 in 7s; qemu command lines seen: 2
-m 1024 -m 4096 -smp 2 -smp 4
sized build ok
== lowmem: exit 1 in 1s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/vip/cfg/lowmem.toml [driver.qemu] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
== cpu33: exit 1 in 0s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/vip/cfg/cpu33.toml [driver.qemu] relay_cpus: 33 is more than the 32 CPUs that the qemu driver gives a relay VM
  To fix: set it to 32 or less
== cpu32: exit 0 in 13s; qemu command lines seen: 2
-m 4096 -m 512 -smp 32 -smp 4
sized build ok
== cpu0: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/vip/cfg/cpu0.toml [driver.qemu] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
## 2
== w-direct: exit 0 in 1s; qemu command lines seen: 2
[warden] input: script cases/direct/build.sh (--script)
direct-boot build ok
== w-direct-i: exit 0 in 0s; qemu command lines seen: 0
  SIGNATURES: ✅ All 7 signatures valid
{
  "name": "qemu",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden-driver-qemu",
  "sha256": "0abe89027a15e34e9b1aaa1d79160bf9693602bf12787eeb0c62acd5f9cb139e",
  "found": "beside-warden",
  "shadowed": [
    {
      "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden",
      "found": "linked"
    }
  ]
}
== w-prep: exit 0 in 0s; qemu command lines seen: 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Base image ready: ~/Library/Caches/warden/images/alpine_3_21.qcow2
== w-alpine: exit 0 in 14s; qemu command lines seen: 2
[warden] input: script cases/cf/build.sh in ~/Library/Caches/warden/images/alpine_3_21.qcow2 (--script, --image)
hello from the COPY
image build ok in Alpine Linux v3.21
== w-alpine-i: exit 0 in 0s; qemu command lines seen: 0
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
✅ CONTEXT GET /hello.txt (20 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: ✅ All 13 signatures valid
== prepu: exit 0 in 0s; qemu command lines seen: 0
Base image ready: ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
== w-ubuntu: exit 0 in 12s; qemu command lines seen: 2
[warden] input: script cases/cf/build.sh in ~/Library/Caches/warden/images/ubuntu_24_04.qcow2 (--script, --image)
hello from the COPY
image build ok in Ubuntu 24.04.5 LTS
== ubuntu-i: exit 0 in 0s; qemu command lines seen: 0
    disk     ubuntu_24_04.qcow2  588.0 MB  sha256:50e24e1fb79e  url https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img  [ok]
  SIGNATURES: ✅ All 13 signatures valid
== ilist: exit 0 in 0s; qemu command lines seen: 0
qemu    linux    ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    linux    ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    windows  ~/Library/Caches/warden/images/windows-arm64.qcow2
== iver: exit 0 in 6s; qemu command lines seen: 0
## refusals
== w-df: exit 1 in 0s; qemu command lines seen: 0
== ../../w-none: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: cases/noinput/Dockerfile (--dockerfile) is a Containerfile, which builds only in a container, and this build runs in vm:linux/arm64 (the driver's first)
  To fix: use --guest container:linux and drop --driver, or name a script with --script or in [build.driver.qemu] of warden.toml
no output directory
[warden] ERROR: nothing names what to build in vm:linux/arm64
  To fix: name a script with --script, WARDEN_SCRIPT, or script in [build], [build.guest.linux] or [build.driver.qemu] of warden.toml; to build a Dockerfile, use --guest container:linux --dockerfile Dockerfile and drop --driver
no output directory
## 5
== cmp-w-list: exit 0 in 0s; qemu command lines seen: 0
qemu           dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden-driver-qemu  beside warden
== cmp-w-doctor: exit 0 in 1s; qemu command lines seen: 0
== cmp-w-setup: exit 0 in 0s; qemu command lines seen: 0
== cmp-w-ilist: exit 0 in 0s; qemu command lines seen: 0
== cmp-w-iver: exit 0 in 6s; qemu command lines seen: 0
== cmp-w-direct: exit 0 in 1s; qemu command lines seen: 2
== cmp-k-list: exit 0 in 0s; qemu command lines seen: 0
qemu           dev      (the old copy compiled into warden)                                                                                   linked
== cmp-k-doctor: exit 0 in 0s; qemu command lines seen: 0
== cmp-k-setup: exit 0 in 0s; qemu command lines seen: 0
== cmp-k-ilist: exit 0 in 0s; qemu command lines seen: 0
== cmp-k-iver: exit 0 in 6s; qemu command lines seen: 0
== cmp-k-direct: exit 0 in 9s; qemu command lines seen: 2
--- diff doctor
--- diff setup
--- diff ilist
0a1,2
> vz      macos    ~/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
> vz      macos    ~/.cache/warden/images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
--- diff iver
--- diff direct
4a5,6
Mon Dec 28 06:34:42 UTC 2026
######## ends2
there before: warden-qemu-kbwtfc7j-656871907 warden-qemu-t4uk4u58-3312742022 warden-qemu-u2h1gtgj-2286854504
== int: warden 32347 driver 32355 work dir warden-qemu-ey7cjfq1-4090323613 qemu before 32356 32359
   warden exit 130
   +3 s: driver | qemu | temp
warden: build interrupted
== term: warden 32401 driver 32420 work dir warden-qemu-fvzrr9un-297601355 qemu before 32446 32537
   warden exit 1
   +3 s: driver | qemu | temp
warden: build terminated (SIGTERM)
== kill9warden: warden 32976 driver 32984 work dir warden-qemu-t8vzreqe-278615306 qemu before 32985 32988
   warden exit 137
   +3 s: driver | qemu | temp
== kill9driver: warden 33029 driver 33037 work dir warden-qemu-kqgh26pg-3756306605 qemu before 33038 33041
   warden exit 1
   +3 s: driver | qemu | temp
Removing the build's QEMU, process 33038 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-kqgh26pg-3756306605
warden: build FAILED
[warden] ERROR: driver defect: the driver "qemu" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden-driver-qemu) ended with neither stoppe
== stophold: warden 33077 driver 33085 work dir warden-qemu-5t5nivuu-1408089070 qemu before 33086 33089
   driver group 33085, holder 33108 in group 33085
   warden exit 137
   +3 s: driver 33085 TN  | qemu 33086 33089 | temp warden-qemu-5t5nivuu-1408089070
   clean 1 exit 0
Removing the build's driver, process 33085 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden-driver-qemu)
Removing the build's QEMU, process 33089 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 33086 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-5t5nivuu-1408089070
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp
== keep: warden exit 0
[warden] --keep-vms: left $TMPDIR/warden-qemu-vo91lh1h-2027828209
   after: driver | qemu | temp warden-qemu-vo91lh1h-2027828209
   clean exit 0: Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-vo91lh1h-2027828209
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel
Mon Dec 28 06:35:05 UTC 2026
######## onefile
source tree above: none listed before this line
guest files:
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  vmlinuz
966a382a40076173db9cacfcdae5ceaae82278edead039afd1517b9d1ff2c12b  initramfs.cpio.gz
6e2ba818ab3e9b06e035303d5daf852ec0f9dd13af6ad8fb5a8db2e90535ea0b  warden-io-linux
0abe89027a15e34e9b1aaa1d79160bf9693602bf12787eeb0c62acd5f9cb139e  $SCRATCH/qone.NFyG/d/warden-driver-qemu
doctor 0: ok
## 9a
go on PATH: none; driver: $SCRATCH/qone.NFyG/d/warden-driver-qemu
== direct1: exit 0 in 1s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:966a382a4007  local
  "path": "$SCRATCH/qone.NFyG/d/warden-driver-qemu",  "sha256": "0abe89027a15e34e9b1aaa1d79160bf9693602bf12787eeb0c62acd5f9cb139e",  "found": "PATH",      "path": "$SCRATCH/qone.NFyG/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel
966a382a40076173db9cacfcdae5ceaae82278edead039afd1517b9d1ff2c12b  build-vm-initramfs.cpio.gz
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  build-vm-vmlinuz
== from1: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "$SCRATCH/qone.NFyG/d/warden-driver-qemu",  "sha256": "0abe89027a15e34e9b1aaa1d79160bf9693602bf12787eeb0c62acd5f9cb139e",  "found": "PATH",      "path": "$SCRATCH/qone.NFyG/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso
   seed seed.iso
   seed seed.iso
6e2ba818ab3e9b06e035303d5daf852ec0f9dd13af6ad8fb5a8db2e90535ea0b  x-from1/warden-io
driver dir: warden-driver-qemu
## 9b
$SCRATCH/qone.NFyG/junk:
d
go.mod

$SCRATCH/qone.NFyG/junk/d:
build-vm-initramfs.cpio.gz
build-vm-initramfs.cpio.gz.link-channel
build-vm-vmlinuz
warden-driver-qemu
warden-io-linux-arm64
go on PATH: none; driver: $SCRATCH/qone.NFyG/junk/d/warden-driver-qemu
== junk-direct: exit 0 in 2s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:966a382a4007  local
  "path": "$SCRATCH/qone.NFyG/junk/d/warden-driver-qemu",  "sha256": "0abe89027a15e34e9b1aaa1d79160bf9693602bf12787eeb0c62acd5f9cb139e",  "found": "PATH",      "path": "$SCRATCH/qone.NFyG/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel
== junk-from: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "$SCRATCH/qone.NFyG/junk/d/warden-driver-qemu",  "sha256": "0abe89027a15e34e9b1aaa1d79160bf9693602bf12787eeb0c62acd5f9cb139e",  "found": "PATH",      "path": "$SCRATCH/qone.NFyG/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso
   seed seed.iso
   seed seed.iso
6e2ba818ab3e9b06e035303d5daf852ec0f9dd13af6ad8fb5a8db2e90535ea0b  x-junk-from/warden-io
## 9c
PATH has no driver here: exit 0
image verify 0; lines naming a work directory: 0
## 9d
plain go build 0
doctor 1
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: not found
[warden] driver qemu: this warden-driver-qemu was built without its guest files
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
build direct 1
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
build cf 1
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
qemu processes seen: 0
work dirs left: warden-qemu-kbwtfc7j-656871907 warden-qemu-t4uk4u58-3312742022 warden-qemu-u2h1gtgj-2286854504 warden-qemu-vo91lh1h-2027828209
copies in $SCRATCH/qone.NFyG
Mon Dec 28 06:35:50 UTC 2026
######## names
Mon Dec 28 06:35:50 UTC 2026
## ubuntu:24.04 from warden.toml, twice
== u24-1: exit 0 in 37s
curl --proto-redir =https -fSL --progress-bar -D $SCRATCH/home11/Library/Caches/warden/images/ubuntu_24_04.qcow2.headers https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img
[warden] image: ubuntu:24.04 is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
[warden] image: ubuntu:24.04, prepared: $SCRATCH/home11/Library/Caches/warden/images/ubuntu_24_04.qcow2
image build ok in Ubuntu 24.04.5 LTS
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     ubuntu_24_04.qcow2  576.6 MB  sha256:988fa609ca90  url https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img  [ok]
   cache: layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
== u24-2: exit 0 in 12s
[warden] image: ubuntu:24.04, already prepared: $SCRATCH/home11/Library/Caches/warden/images/ubuntu_24_04.qcow2
image build ok in Ubuntu 24.04.5 LTS
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     ubuntu_24_04.qcow2  576.6 MB  sha256:988fa609ca90  url https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img  [ok]
   cache: layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
## alpine:3.21, not prepared
== a-no: exit 1 in 0s; qemu 0, curl 0
   [warden] ERROR: the image alpine:3.21 (--image) is not prepared on this machine, and --no-auto-prepare is set
     To fix: run warden image prepare --driver qemu alpine:3.21, or drop --no-auto-prepare
   no output directory
   cache: layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
   fix: run warden image prepare --driver qemu alpine:3.21, or drop --no-auto-prepare
   run: warden image prepare --driver qemu alpine:3.21
== a-fix: exit 0 in 6s; qemu 0, curl 1
Base image ready: $SCRATCH/home11/Library/Caches/warden/images/alpine_3_21.qcow2
== a-yes: exit 0 in 15s; qemu 2, curl 0
   [warden] image: alpine:3.21, already prepared: $SCRATCH/home11/Library/Caches/warden/images/alpine_3_21.qcow2
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/a-yes)
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  url https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2  [ok]
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
## debian:bookworm, ubuntu:22.04
HTTP/1.1 302 Found
Location: https://laotzu.ftp.acc.umu.se/images/cloud/bookworm/latest/debian-12-generic-arm64.qcow2
HTTP/1.1 200 OK
== debian_bookworm: exit 0 in 47s; qemu 2, curl 1
   [warden] image: debian:bookworm is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
   [warden] image: debian:bookworm, prepared: $SCRATCH/home11/Library/Caches/warden/images/debian_bookworm.qcow2
   image build ok in Debian GNU/Linux 12 (bookworm)
   warden: build SUCCEEDED (output: out/debian_bookworm)
curl --proto-redir =https -fSL --progress-bar -D $SCRATCH/home11/Library/Caches/warden/images/debian_bookworm.qcow2.headers https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-generic-arm64.qcow2
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     debian_bookworm.qcow2  415.2 MB  sha256:26c74b21de72  url https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-generic-arm64.qcow2  [ok]
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
== ubuntu_22_04: exit 0 in 53s; qemu 2, curl 1
   [warden] image: ubuntu:22.04 is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
   [warden] image: ubuntu:22.04, prepared: $SCRATCH/home11/Library/Caches/warden/images/ubuntu_22_04.qcow2
   image build ok in Ubuntu 22.04.5 LTS
   warden: build SUCCEEDED (output: out/ubuntu_22_04)
curl --proto-redir =https -fSL --progress-bar -D $SCRATCH/home11/Library/Caches/warden/images/ubuntu_22_04.qcow2.headers https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-arm64.img
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     ubuntu_22_04.qcow2  645.4 MB  sha256:ae4344fefc17  url https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-arm64.img  [ok]
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
## refused names
== r-ubuntu: exit 1 in 0s; qemu 0, curl 0
   [warden] ERROR: the image "ubuntu" (--image) is not specific enough
     To fix: name ubuntu:22.04 or ubuntu:24.04
   no output directory
== r-typo: exit 1 in 0s; qemu 0, curl 0
   [warden] ERROR: the image "ubuntu:24.40" (--image) is not one the qemu driver prepares, and there is no such file
     To fix: name alpine:3.21, debian:bookworm, ubuntu:22.04 or ubuntu:24.04, or correct the path
   no output directory
== r-win: exit 1 in 0s; qemu 0, curl 0
   [warden] ERROR: the image "ubuntu:24.04" (--image) is not one the qemu driver prepares for a windows guest, and there is no such file
     To fix: name a file, or leave the image out to use the one prepared with warden image prepare --driver qemu --os windows
   no output directory
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
## a file by path
== f-path: exit 0 in 14s; qemu 2, curl 0
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/f-path)
   image: lines 0
## --auto-update
== up-ok: exit 0 in 14s; qemu 2, curl 1
   [warden] image: alpine:3.21: looking for a newer one (--auto-update)
   [warden] alpine:3.21 is the newest
   [warden] image: alpine:3.21, prepared: $SCRATCH/home11/Library/Caches/warden/images/alpine_3_21.qcow2
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/up-ok)
== up-proxy: exit 1 in 0s; qemu 0, curl 0
   [warden] image: alpine:3.21: looking for a newer one (--auto-update)
   [warden] driver qemu: could not look for a newer alpine:3.21 at https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2: curl: (7) Failed to connect to 127.0.0.1 port 9 after 0 ms: Couldn't connect to server
   [warden] ERROR: could not look for a newer alpine:3.21 at https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2: curl: (7) Failed to connect to 127.0.0.1 port 9 after 0 ms: Couldn't connect to server
     To fix: drop --auto-update, or auto_update in [vm], to build in the copy already prepared
   no output directory
== up-proxy-no: exit 1 in 7s; qemu 0, curl 0
   [warden] image: alpine:3.21, already prepared: $SCRATCH/home11/Library/Caches/warden/images/alpine_3_21.qcow2
   [warden] ERROR: cannot download relay-release.json of the relay release https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ (relay_source by the driver's default): proxyconnect tcp: dial tcp 127.0.0.1:9: connect: connection refused
     To fix: check the network and the proxy settings (HTTPS_PROXY, NO_PROXY), or set relay_source to a mirror or to a directory that holds the release
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
## tools out of reach
alpine_3_21.qcow2
alpine_3_21.qcow2.sha256
   cache: debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
== t-noimg: exit 1 in 0s; qemu 0, curl 0
   [warden] ERROR: driver "qemu": qemu-img is not on PATH
     To fix: see https://github.com/buildwarden/buildwarden-driver-qemu/blob/main/docs/installation.md
   no output directory
   cache: debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
## two first builds at once
== two-2: exit 0 in 19s
== two-1: exit 0 in 19s
```

Second sitting:

```
Mon Dec 28 16:31:37 UTC 2026
build 0
test-assets 0
1872a8c029faa791b57631b02407e692642a5619679c6cf75669b3f97c20ad3d  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden
ef39d1dcad6bd9729601c402ad5a73014d1060060a241059d50f7304c2b1967c  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/vm-image-by-prepared-name/dist/warden-driver-qemu
first run's driver: 0abe89027a15e34e9b1aaa1d79160bf9693602bf12787eeb0c62acd5f9cb139e
Mon Dec 28 16:31:42 UTC 2026
## two first builds at once: what the run left
curl --proto-redir =https -fSL --progress-bar -D $SCRATCH/home11/Library/Caches/warden/images/alpine_3_21.qcow2.headers https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2
   1: downloading lines 0
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  url https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2  [ok]
   2: downloading lines 1
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  url https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2  [ok]
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
## a proxy that leads nowhere, GitHub's hosts in NO_PROXY (the relay's manifest is fetched each build)
== np-up: exit 1 in 0s; qemu 0, curl 0
   [warden] image: alpine:3.21: looking for a newer one (--auto-update)
   [warden] driver qemu: could not look for a newer alpine:3.21 at https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2: curl: (7) Failed to connect to 127.0.0.1 port 9 after 0 ms: Couldn't connect to server
   [warden] ERROR: could not look for a newer alpine:3.21 at https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2: curl: (7) Failed to connect to 127.0.0.1 port 9 after 0 ms: Couldn't connect to server
     To fix: drop --auto-update, or auto_update in [vm], to build in the copy already prepared
   no output directory
== np-no: exit 0 in 15s; qemu 2, curl 0
   [warden] image: alpine:3.21, already prepared: $SCRATCH/home11/Library/Caches/warden/images/alpine_3_21.qcow2
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/np-no)
## the old copy: no warden-driver-qemu found
== old-list: exit 0 in 0s; qemu 0, curl 0
qemu           dev      (the old copy compiled into warden)  linked
== old: exit 1 in 0s; qemu 0, curl 0
   [warden] ERROR: the qemu driver compiled into warden, an old copy, takes an image as a file only, and there is no file alpine:3.21 (--image)
     To fix: install the separate qemu driver, which takes names, with `warden driver install qemu` or from https://github.com/buildwarden/buildwarden-driver-qemu; or run warden image prepare --driver qemu alpine:3.21, and name the file it prints; or correct the path
   no output directory
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256
warden-qemu-kbwtfc7j-656871907 warden-qemu-t4uk4u58-3312742022 warden-qemu-u2h1gtgj-2286854504 warden-qemu-vo91lh1h-2027828209
Mon Dec 28 16:31:58 UTC 2026
conformance 0
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[linux]: exited (DRV-48): capabilities.exited is false
guest linux: pass
guest windows: not selected
ok 38
Mon Dec 28 16:32:14 UTC 2026
build-link 0 in 308s
   3 not applicable
 793 pass
### net before 06:32:55Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 8 bridge: 1
### net before rest 16:31:42Z
lo0 inet: 13
real	0m0.016s
HTTP/2 200 
utun: 8 bridge: 1
### net after 16:37:22Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 8 bridge: 1
Mon Dec 28 16:37:22 UTC 2026
```
