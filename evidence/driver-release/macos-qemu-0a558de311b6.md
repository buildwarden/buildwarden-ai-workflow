# driver-release: validate/macos-qemu at driver-qemu 0a558de311b6, buildwarden cc59c6f33d55

Session `macbook.attended-20261227T173311Z`, 2026-12-27 17:36 to 17:48Z, in the Claude desktop app over Remote Control; nothing
needed Jeff. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1, darwin/arm64. Worktrees detached and clean
at the pushed heads, which had not moved at the end: buildwarden-driver-qemu `0a558de311b625a38779f1b38f133696c3ee2840`
(PR 7) and buildwarden `cc59c6f33d551dc806005efb173471d66499f0fe` (PR 218), which is the kit pin too. No sudo, no install.
QEMU from Homebrew with HVF; no other `warden-driver-qemu` on PATH; builds one at a time.

## Result: pass

Every case of AGENTS.md, "Tests", was run, 10 included; none was left out.

1. **Host.** doctor ends `ok`; qemu `beside warden`; setup prints its one line.
2. **Builds.** Direct boot (7 signatures valid); `FROM alpine:3.21` with COPY and an HTTPS fetch (disk
   `[ok]`, 13 valid); ubuntu:24.04 prepared and built on with `--image`; image list exit 0;
   driver.json `beside-warden`. The first `image verify` exited 1, below; later ones exit 0.
3. **Ends.** SIGINT exit 130, SIGTERM 1, warden killed 137, driver killed 1, driver stopped and warden
   killed: `clean` removes the driver, both QEMUs and the directory, a second removes nothing;
   `--keep-vms` leaves its directory, which clean leaves too. Nothing else left after any.
4. **The suite**, `--guest linux`: exit 0, 35 ok, `guest linux: pass`; skipped as not declared: ext,
   clean, shell, exited.
5. **Comparison** with the linked copy at the pin, on its second run, below: doctor, setup and image
   verify identical; image list differs by two vz rows, a vz binary being beside the pin's warden;
   the direct build in hashing the kernel and initramfs, which this driver does not put in the
   layer cache; the copy leaves no `relay.log`.
6. **`make build-link`**: exit 0, 426 s: 1038 pass, 0 fail, 4 not applicable (case 4). No repeat needed.
7. **The relay's release**, none in the cache before: `Downloading` in the first build only; no token
   in relay.log; a local copy builds with `manifest` and with its right `sha256:`; a wrong one is
   refused with no QEMU; the empty initramfs ends in under 1 s.
8. **Size**: 512 MiB and 4 CPUs by default; 1024 and 2 when set; 32 CPUs builds; 256 MiB and 33 CPUs
   refused with no QEMU; 0 refused by doctor.
9. **One file**: every part as AGENTS.md has it. `make test-assets` exit 0.
10. **The release's file**, artifact `release` of dry run 52144217091, whose head is 0a558de311b6:
    `driver-release check` exit 0, `describe was run`; the static tier exit 0, 21 ok; installed alone,
    with no `go` on PATH, doctor `ok` and both builds pass (7 and 13 signatures valid), driver.json
    naming that file, version `0.0.0-dryrun`. The file is 39,488,498 bytes, SHA-256
    bda0e56583bdc4f0a723a0254d3ea09920a20a327218d36427dfdd24785f780f.

Two first results that were this Mac's or the session's, not the driver's:

- **Case 2's first `image verify`** named six files of worktrees that the nightly run had removed, and
  dropped their records, as it does for files that are gone. Later ones exit 0.
- **Case 5's first run** had the pin's copy without its VM files, so its doctor and build failed.
  AGENTS.md says buildwarden's `make build` and `make assets` make them, but buildwarden has no
  `assets` target (exit 2; the trunk's AGENTS.md says the same). They came from `make relay-vm` and
  `tools/build-vm/build-initramfs.sh`, and the case was run again whole.

```
build: exit 0 in 1s
help: exit 0 in 0s
conf: exit 0 in 5s
live: exit 0 in 18s
test: exit 0 in 57s
driver-qemu-build: exit 0 in 3s
driver-qemu-test: exit 0 in 3s
driver-qemu-test.log: ok 6, fail 0, cached 0
test.log: ok 39, fail 0, cached 0
test-assets 0
~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-release/dist:
total 113952
-rwxr-xr-x@ 1 jeff  staff  18866354 Dec 27 09:35 warden
-rwxr-xr-x@ 1 jeff  staff  39471874 Dec 27 09:35 warden-driver-qemu

~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-release/internal/qemu/guestfiles:
total 48632
-rw-r--r--@ 1 jeff  staff      533 Dec 27 08:46 embedded.go
-rw-r--r--@ 1 jeff  staff     1767 Dec 27 08:46 embedded_test.go
-rw-r--r--@ 1 jeff  staff     1467 Dec 27 08:46 guestfiles.go
-rw-r--r--@ 1 jeff  staff  3365184 Dec 27 09:35 initramfs.cpio.gz
-rw-r--r--@ 1 jeff  staff       22 Dec 27 09:35 link-channel
-rw-r--r--@ 1 jeff  staff      211 Dec 27 08:46 stub.go
-rw-r--r--@ 1 jeff  staff      421 Dec 27 08:46 stub_test.go
-rwxr-xr-x@ 1 jeff  staff  9695744 Dec 27 09:35 vmlinuz
-rwxr-xr-x@ 1 jeff  staff  5898402 Dec 27 09:35 warden-io-linux
-rwxr-xr-x@ 1 jeff  staff  5903872 Dec 27 09:35 warden-io-windows.exe
Sun Dec 27 17:36:21 UTC 2026
######## a
## 1
== doctor: exit 0 in 1s; qemu command lines seen: 0
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
== list: exit 0 in 0s; qemu command lines seen: 0
qemu           ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-release/dist/warden-driver-qemu  beside warden
== setup: exit 0 in 0s; qemu command lines seen: 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
## 7
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 8s; qemu command lines seen: 2
== dl2: exit 0 in 7s; qemu command lines seen: 2
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
== dl1-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 906 B audited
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
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-qemu/drl/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
== empty: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (QEMU exit status 1): qemu-system-aarch64: could not load initrd '$TMPDIR/warden-qemu-8cdyuxvx-1975871047/relay-initramfs'; its console is in ~/buildwarden-loop/.scratch/c-macos-qemu/drl/out/empty/relay.log
## 8
== size: exit 0 in 7s; qemu command lines seen: 2
-m 1024 -m 4096 -smp 2 -smp 4 
sized build ok
== lowmem: exit 1 in 0s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/drl/cfg/lowmem.toml [driver.qemu] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
== cpu33: exit 1 in 0s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/drl/cfg/cpu33.toml [driver.qemu] relay_cpus: 33 is more than the 32 CPUs that the qemu driver gives a relay VM
  To fix: set it to 32 or less
== cpu32: exit 0 in 13s; qemu command lines seen: 2
-m 4096 -m 512 -smp 32 -smp 4 
sized build ok
== cpu0: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/drl/cfg/cpu0.toml [driver.qemu] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
  To fix: set it to 1 or more, or remove it for the default
## 2
== direct: exit 0 in 1s; qemu command lines seen: 2
direct-boot build ok
== direct-i: exit 0 in 0s; qemu command lines seen: 0
  SIGNATURES: ✅ All 7 signatures valid
{
  "name": "qemu",
  "version": "dev",
  "contract": 1,
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-release/dist/warden-driver-qemu",
  "sha256": "cef883add64df32ddb88c0836865bd9d3e5ad123e7280a2e6b9c66068e8e71c3",
  "found": "beside-warden",
  "shadowed": [
    {
      "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-release/dist/warden",
      "found": "linked"
    }
  ]
}
== cf: exit 0 in 15s; qemu command lines seen: 2
== cf-i: exit 0 in 0s; qemu command lines seen: 0
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
✅ CONTEXT GET /hello.txt (20 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: ✅ All 13 signatures valid
== prep: exit 0 in 0s; qemu command lines seen: 0
Base image ready: ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
== image: exit 0 in 11s; qemu command lines seen: 2
direct-boot build ok
== ilist: exit 0 in 0s; qemu command lines seen: 0
qemu    linux    ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    linux    ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    windows  ~/Library/Caches/warden/images/windows-arm64.qcow2
== iver: exit 1 in 7s; qemu command lines seen: 0
28
  If this is unexpected, please file a bug:
  https://github.com/buildwarden/buildwarden/issues/new?title=Bug%3A+6+cached+layer%28s%29+changed+or+missing&body=%23%23+Environment%0A-+OS%3A+darwin%2Farm64%0A-+Version%3A+dev%0A%0A%23%23+Error%0A%60%60%60%0A6+cached+layer%28s%29+changed+or+missing%0A%60%60%60%0A%0A%23%23+Steps+to+reproduce%0A1.+%0A

## 5
== k-list: exit 0 in 0s; qemu command lines seen: 0
qemu           (linked into warden)                                                                                       linked
== k-doctor: exit 1 in 0s; qemu command lines seen: 0
== k-setup: exit 0 in 0s; qemu command lines seen: 0
== k-ilist: exit 0 in 0s; qemu command lines seen: 0
== k-iver: exit 0 in 6s; qemu command lines seen: 0
== k-direct: exit 1 in 0s; qemu command lines seen: 0
--- diff doctor
5,7c5,7
< qemu direct-boot initramfs: link-channel stamp current
< relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
< ok
---
> qemu direct-boot initramfs: not found
> [warden] ERROR: qemu relay VM assets (kernel + initramfs) not found
>   To fix: build them from the source tree: tools/relay-vm/build-initramfs.sh
--- diff setup
--- diff ilist
0a1,2
> vz      macos    ~/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
> vz      macos    ~/.cache/warden/images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
--- diff iver
26,31d25
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-statement/dist/build-vm-initramfs.cpio.gz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-statement/dist/build-vm-vmlinuz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/trunk-klo/dist/build-vm-initramfs.cpio.gz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/trunk-klo/dist/build-vm-vmlinuz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/kit-lookups-pin/tools/build-vm/output/initramfs.cpio.gz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/kit-lookups-pin/tools/relay-vm/output/vmlinuz
41,45d34
< [warden] ERROR: 6 cached layer(s) changed or missing
< 
<   If this is unexpected, please file a bug:
<   https://github.com/buildwarden/buildwarden/issues/new?title=Bug%3A+6+cached+layer%28s%29+changed+or+missing&body=%23%23+Environment%0A-+OS%3A+darwin%2Farm64%0A-+Version%3A+dev%0A%0A%23%23+Error%0A%60%60%60%0A6+cached+layer%28s%29+changed+or+missing%0A%60%60%60%0A%0A%23%23+Steps+to+reproduce%0A1.+%0A
< 
--- diff direct
4,8c4,6
< [warden] starting relay...
< [warden] starting build...
< [warden] running...
< direct-boot build ok
< warden: build SUCCEEDED (output: out/direct)
---
> warden: build FAILED
> [warden] ERROR: resolving build assets: qemu build VM boot assets (kernel + initramfs) not found
>   To fix: build them from the source tree: tools/relay-vm/build-initramfs.sh && tools/build-vm/build-initramfs.sh, or pass --image <qcow2> (warden image prepare --driver qemu)
Sun Dec 27 17:37:52 UTC 2026
######## ends
== int: warden 73885 driver 73893 work dir warden-qemu-8yzrf0it-2886897251 qemu before 73894 73897 
   warden exit 130
   +3 s: driver | qemu | temp 
warden: build interrupted
== term: warden 73939 driver 73947 work dir warden-qemu-2xldc139-2568280908 qemu before 73948 73952 
   warden exit 1
   +3 s: driver | qemu | temp 
warden: build terminated (SIGTERM)
== kill9warden: warden 73983 driver 73991 work dir warden-qemu-0milw3qg-2367217756 qemu before 73992 73995 
   warden exit 137
   +3 s: driver | qemu | temp 
== kill9driver: warden 74033 driver 74041 work dir warden-qemu-ubykuibv-2087046328 qemu before 74042 74045 
   warden exit 1
   +3 s: driver | qemu | temp 
Removing the build's QEMU, process 74042 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-ubykuibv-2087046328
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
== stophold: warden 74079 driver 74087 work dir warden-qemu-08mviww0-3011951220 qemu before 74088 74091 
   driver group 74087, holder 74108 in group 74087
   warden exit 137
   +3 s: driver 74087 TN  | qemu 74088 74091 | temp warden-qemu-08mviww0-3011951220 
   clean 1 exit 0
Removing the build's driver, process 74087 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-release/dist/warden-driver-qemu)
Removing the build's QEMU, process 74091 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 74088 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-08mviww0-3011951220
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp 
== keep: warden exit 0
[warden] --keep-vms: left $TMPDIR/warden-qemu-x2t07pfj-622564635
   after: driver | qemu | temp warden-qemu-x2t07pfj-622564635 
   clean exit 0: Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-x2t07pfj-622564635 
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
Sun Dec 27 17:38:17 UTC 2026
######## onefile
source tree above: none listed before this line
guest files: 
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  vmlinuz
cddb743e8de3e2bd821f6d5ee18b814d8dba2e74ef7112ea0b6955b56de52f12  initramfs.cpio.gz
46393c45f980824acd60230dd0dd4a81daf3086da4608d0c3978189041648b81  warden-io-linux
cef883add64df32ddb88c0836865bd9d3e5ad123e7280a2e6b9c66068e8e71c3  <scratch>/onefile.GufC/d/warden-driver-qemu
doctor 0: ok
## 9a
go on PATH: none; driver: <scratch>/onefile.GufC/d/warden-driver-qemu
== direct1: exit 0 in 1s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:cddb743e8de3  local
  "path": "<scratch>/onefile.GufC/d/warden-driver-qemu",  "sha256": "cef883add64df32ddb88c0836865bd9d3e5ad123e7280a2e6b9c66068e8e71c3",  "found": "PATH",      "path": "<scratch>/onefile.GufC/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
cddb743e8de3e2bd821f6d5ee18b814d8dba2e74ef7112ea0b6955b56de52f12  build-vm-initramfs.cpio.gz
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  build-vm-vmlinuz
== from1: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/onefile.GufC/d/warden-driver-qemu",  "sha256": "cef883add64df32ddb88c0836865bd9d3e5ad123e7280a2e6b9c66068e8e71c3",  "found": "PATH",      "path": "<scratch>/onefile.GufC/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
46393c45f980824acd60230dd0dd4a81daf3086da4608d0c3978189041648b81  x-from1/warden-io
driver dir: warden-driver-qemu 
## 9b
<scratch>/onefile.GufC/junk:
d
go.mod

<scratch>/onefile.GufC/junk/d:
build-vm-initramfs.cpio.gz
build-vm-initramfs.cpio.gz.link-channel
build-vm-vmlinuz
warden-driver-qemu
warden-io-linux-arm64
go on PATH: none; driver: <scratch>/onefile.GufC/junk/d/warden-driver-qemu
== junk-direct: exit 0 in 2s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:cddb743e8de3  local
  "path": "<scratch>/onefile.GufC/junk/d/warden-driver-qemu",  "sha256": "cef883add64df32ddb88c0836865bd9d3e5ad123e7280a2e6b9c66068e8e71c3",  "found": "PATH",      "path": "<scratch>/onefile.GufC/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
== junk-from: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/onefile.GufC/junk/d/warden-driver-qemu",  "sha256": "cef883add64df32ddb88c0836865bd9d3e5ad123e7280a2e6b9c66068e8e71c3",  "found": "PATH",      "path": "<scratch>/onefile.GufC/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
46393c45f980824acd60230dd0dd4a81daf3086da4608d0c3978189041648b81  x-junk-from/warden-io
## 9c
PATH has no driver here: exit 0
image verify 0; lines naming a work directory: 0
[warden] hashing alpine_3_21.qcow2 (197.5 MiB)...
[warden] hashing windows-arm64-20261120T160921Z-vars.fd (64.0 MiB)...
[warden] hashing windows-arm64-20261120T160921Z.qcow2 (2.2 GiB)...
[warden] hashing windows-arm64-20261120T224235Z-vars.fd (64.0 MiB)...
[warden] hashing windows-arm64-20261120T224235Z.qcow2 (1.9 GiB)...
[warden] hashing ubuntu_24_04.qcow2 (588.0 MiB)...
[warden] hashing windows-arm64-vars.fd (64.0 MiB)...
[warden] hashing windows-arm64.qcow2 (11.9 GiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing image.qcow2 (192.0 KiB)...
[warden] hashing build-vm-initramfs.cpio.gz (3.2 MiB)...
[warden] hashing build-vm-vmlinuz (9.2 MiB)...
[warden] hashing initramfs.cpio.gz (3.2 MiB)...
[warden] hashing vmlinuz (9.2 MiB)...
qemu    ok       ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T160921Z-vars.fd
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T160921Z.qcow2
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T224235Z-vars.fd
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T224235Z.qcow2
qemu    ok       ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    ok       ~/Library/Caches/warden/images/windows-arm64-vars.fd
qemu    ok       ~/Library/Caches/warden/images/windows-arm64.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/bl2/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/blt/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/cases/extract-qemu/linked/dist/build-vm-initramfs.cpio.gz
qemu    ok       ~/buildwarden-loop/.scratch/cases/extract-qemu/linked/dist/build-vm-vmlinuz
qemu    ok       ~/src/buildwarden-native/tools/build-vm/output/initramfs.cpio.gz
qemu    ok       ~/src/buildwarden-native/tools/relay-vm/output/vmlinuz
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
build cf/Containerfile 1
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
qemu processes seen: 0
work dirs left: warden-qemu-x2t07pfj-622564635 
copies in <scratch>/onefile.GufC
Sun Dec 27 17:39:02 UTC 2026
######## ten
total 237864
-rw-r--r--@ 1 jeff  staff       591 Dec 27 09:34 registry-entry-qemu-darwin-arm64.json
-rw-r--r--@ 1 jeff  staff       588 Dec 27 09:34 registry-entry-qemu-linux-amd64.json
-rw-r--r--@ 1 jeff  staff       589 Dec 27 09:34 registry-entry-qemu-linux-arm64.json
-rw-r--r--@ 1 jeff  staff    109624 Dec 27 09:34 third-party-licenses.txt
-rwxr-xr-x@ 1 jeff  staff  39488498 Dec 27 09:34 warden-driver-qemu-darwin-arm64
-rwxr-xr-x@ 1 jeff  staff  43359675 Dec 27 09:34 warden-driver-qemu-linux-amd64
-rwxr-xr-x@ 1 jeff  staff  38812523 Dec 27 09:34 warden-driver-qemu-linux-arm64
bda0e56583bdc4f0a723a0254d3ea09920a20a327218d36427dfdd24785f780f  release/warden-driver-qemu-darwin-arm64
com.apple.provenance
Executable=~/buildwarden-loop/.scratch/c-macos-qemu/drl/release/warden-driver-qemu-darwin-arm64
Identifier=a.out
Format=Mach-O thin (arm64)
CodeDirectory v=20400 size=306206 flags=0x20002(adhoc,linker-signed) hashes=9566+0 location=embedded
## check
~/buildwarden-loop/.scratch/c-macos-qemu/drl/release/registry-entry-qemu-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
check exit 0
## static tier
static 0: ok 21
skip static: ext with no request (DRV-34): ext is not listed
go on PATH: none; driver <scratch>/ten.UqYS/d/warden-driver-qemu
doctor 0: ok
qemu           <scratch>/ten.UqYS/d/warden-driver-qemu  PATH
== ten-direct: exit 0 in 1s; direct-boot build ok warden: build SUCCEEDED (output: out/ten-direct) 
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
  "version": "0.0.0-dryrun",  "path": "<scratch>/ten.UqYS/d/warden-driver-qemu",  "sha256": "bda0e56583bdc4f0a723a0254d3ea09920a20a327218d36427dfdd24785f780f",      "path": "<scratch>/ten.UqYS/w/warden",
== ten-from: exit 0 in 14s; warden: build SUCCEEDED (output: out/ten-from) 
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
  "version": "0.0.0-dryrun",  "path": "<scratch>/ten.UqYS/d/warden-driver-qemu",  "sha256": "bda0e56583bdc4f0a723a0254d3ea09920a20a327218d36427dfdd24785f780f",      "path": "<scratch>/ten.UqYS/w/warden",
driver dir: warden-driver-qemu
work dirs left: warden-qemu-x2t07pfj-622564635 
copies in <scratch>/ten.UqYS
Sun Dec 27 17:39:20 UTC 2026
conformance 0
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[linux]: exited (DRV-48): capabilities.exited is false
guest linux: pass
guest windows: not selected
ok 35
Sun Dec 27 17:39:35 UTC 2026
build-link 0 in 426s
   4 not applicable
1038 pass
### net before 17:36:21Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 17:46:41Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
Sun Dec 27 17:46:41 UTC 2026
```

Case 5, second run:

```
Sun Dec 27 17:47:10 UTC 2026
w doctor: exit 0
w setup: exit 0
w ilist: exit 0
w iver: exit 0
w direct: exit 0
k doctor: exit 0
k setup: exit 0
k ilist: exit 0
k iver: exit 0
k direct: exit 0
--- diff doctor
--- diff setup
--- diff ilist
0a1,2
> vz      macos    ~/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
> vz      macos    ~/.cache/warden/images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
--- diff iver
--- diff direct
3a4,5
> [warden] hashing vmlinuz (9.2 MiB, first use or changed)...
> [warden] hashing initramfs.cpio.gz (3.2 MiB, first use or changed)...
--- w relay.log
2026-12-27T17:47:17.520Z INFO relay 1.0.0-dev.1 started: mode vm, claim address 10.0.2.15:8301, build interface eth0
2026-12-27T17:47:17.723Z INFO relay address 100.127.255.253, build link 100.127.255.252/30
--- k relay.log
grep: out/5k-direct/relay.log: No such file or directory
  SIGNATURES: ✅ All 7 signatures valid
Sun Dec 27 17:47:33 UTC 2026
```
