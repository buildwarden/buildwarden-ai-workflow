# kit-lookups-outside-warden-tree: validate/macos-qemu at driver-qemu 4d74824f1bc6, buildwarden 201d23564238

Session `macbook.attended-20261226T234135Z`, 2026-12-26 23:41Z to 2026-12-27 00:10Z, in the Claude desktop app over Remote
Control; nothing needed Jeff. Mac, Apple M5 Max (18 CPUs), macOS 27.2.1, darwin/arm64.
Worktrees detached and clean at the pushed heads, which had not moved at the end:

- buildwarden `201d23564238e0aae80d07d376c1ed095d034d3d` (PR 216)
- buildwarden-driver-qemu `4d74824f1bc6eae46d11657743893b92219dcb60` (PR 6), kit pin `v0.7.0-dev.9.0.20261226224741-bd4a0daf625b`

No sudo, no install.

QEMU from Homebrew with HVF; no other `warden-driver-qemu` on PATH; builds one at a time.

## Result: **pass**; build-link failed once and passed on its second run

Every case of AGENTS.md, "Tests", was run; none was left out.

1. **Host.** doctor ends `ok`; qemu `beside warden`; setup prints its one line.
2. **Builds.** Direct boot, `FROM alpine:3.21` with COPY and HTTPS fetch (disk `[ok]`, 13
   signatures valid), ubuntu:24.04 prepared and built on with `--image`; image list exit 0;
   driver.json `beside-warden`. The first `image verify` exited 1, below; later ones exit 0.
3. **Ends**, below: nothing left after any.
4. **The suite**, `--guest linux`: exit 0, 35 ok, `guest linux: pass`; skipped as not declared:
   ext, clean, shell, exited.
5. **Comparison** with the linked copy at the pin: doctor and setup identical; image list
   differs by two vz rows, a vz binary being beside the pin's warden; image verify by the
   four lines below; the direct build in the output path and in hashing the kernel and
   initramfs, which this driver no longer puts in the layer cache.
6. **`make build-link`: exit 2, then exit 0**, below.
7. **The relay's release**, with none in the cache before: `Downloading` in the first build
   only; no token in relay.log; a local copy builds with `manifest` and with its right
   `sha256:`; a wrong one is refused with no QEMU; the empty initramfs ends in under 1 s.
8. **Size**: 512 MiB and 4 CPUs by default; 1024 and 2 when set; 32 CPUs builds; 256 MiB and 33
   CPUs refused with no QEMU; 0 refused by doctor.
9. **One file**, below: every part as AGENTS.md has it. `make test-assets` exit 0. The driver
   is 39,521,090 bytes.

### Case 6: the failure

First run, 23:47:44Z, 427 s: 1019 pass, 19 fail, 4 not applicable (case 4). All 19 are one
event in `from-path` build A:

```
2 from-path link build B guest 100.127.255.250 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 10.0.0.27 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.201 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.53 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.54 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.55 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.70 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.71 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.80 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 192.0.2.9 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 198.51.100.53 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 198.51.100.77 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 203.0.113.10 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link host 203.0.113.99 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link metadata 169.254.169.254 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link public 1.1.1.1 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link qemu dns 10.0.2.3 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link qemu host 10.0.2.2 udp/53 : fail: reply, where 192.0.2.1: no reply
2 from-path link router 10.0.0.1 udp/53 : fail: reply, where 192.0.2.1: no reply
```

In that build two of the 21 DNS probes over UDP got no answer in the probe's 2 s:
`192.0.2.1:53`, the reference every other address is judged against, and
`100.127.255.249:53`, which then passed as equal to it. The 19 that answered fail for being
unlike the reference. The other three configurations had 21 answers of 21. The probe sends
each query once. Why the two went unanswered is not known; relay.log says nothing of them.
The change does not touch how the relay or the link carries traffic.

```
second run, this head, 23:55:23Z    exit 0, 423 s: 1038 pass, 0 fail, 4 not applicable
the trunk, 4093ffa21444, 00:02:29Z  exit 0, 429 s: 1038 pass, 0 fail, 4 not applicable
```

One run of the trunk does not show whether it can fail the same way.

### Case 2: the first image verify

It named four files `missing`, all from worktrees of an earlier item (qemu-relay-vm) that
have been removed from this Mac: two of the driver's `dist/build-vm-*` and two of its kit
pin's. The guide's "Upgrading" says each is named once. No later verify named them.

### Case 9, one file

```
source tree above: none listed before this line
guest files: 
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  vmlinuz
ad5c2bd0cd6dc3cbec3ea5f7439e915fb388386ce44bf6684d4ee8c9b8b1aca1  initramfs.cpio.gz
afe7ee3bbd32eaaa7b597442f46b2418429fa1641aaf5159c78ddd4b095fe9b0  warden-io-linux
0b3075612e2b9319555bbbacdfe5656c5a78dc3c547e545dad826b2b6f3de66b  <scratch>/onefile.gsZs/d/warden-driver-qemu
doctor 0: ok
## 9a
go on PATH: none; driver: <scratch>/onefile.gsZs/d/warden-driver-qemu
== direct1: exit 0 in 1s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:ad5c2bd0cd6d  local
  "path": "<scratch>/onefile.gsZs/d/warden-driver-qemu",  "sha256": "0b3075612e2b9319555bbbacdfe5656c5a78dc3c547e545dad826b2b6f3de66b",  "found": "PATH",      "path": "<scratch>/onefile.gsZs/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
ad5c2bd0cd6dc3cbec3ea5f7439e915fb388386ce44bf6684d4ee8c9b8b1aca1  build-vm-initramfs.cpio.gz
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  build-vm-vmlinuz
== from1: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/onefile.gsZs/d/warden-driver-qemu",  "sha256": "0b3075612e2b9319555bbbacdfe5656c5a78dc3c547e545dad826b2b6f3de66b",  "found": "PATH",      "path": "<scratch>/onefile.gsZs/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
afe7ee3bbd32eaaa7b597442f46b2418429fa1641aaf5159c78ddd4b095fe9b0  x-from1/warden-io
driver dir: warden-driver-qemu 
## 9b
<scratch>/onefile.gsZs/junk:
d
go.mod

<scratch>/onefile.gsZs/junk/d:
build-vm-initramfs.cpio.gz
build-vm-initramfs.cpio.gz.link-channel
build-vm-vmlinuz
warden-driver-qemu
warden-io-linux-arm64
go on PATH: none; driver: <scratch>/onefile.gsZs/junk/d/warden-driver-qemu
== junk-direct: exit 0 in 2s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.2 MB  sha256:ad5c2bd0cd6d  local
  "path": "<scratch>/onefile.gsZs/junk/d/warden-driver-qemu",  "sha256": "0b3075612e2b9319555bbbacdfe5656c5a78dc3c547e545dad826b2b6f3de66b",  "found": "PATH",      "path": "<scratch>/onefile.gsZs/w/warden",      "found": "linked"
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
== junk-from: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/onefile.gsZs/junk/d/warden-driver-qemu",  "sha256": "0b3075612e2b9319555bbbacdfe5656c5a78dc3c547e545dad826b2b6f3de66b",  "found": "PATH",      "path": "<scratch>/onefile.gsZs/w/warden",      "found": "linked"
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
afe7ee3bbd32eaaa7b597442f46b2418429fa1641aaf5159c78ddd4b095fe9b0  x-junk-from/warden-io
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
[warden] hashing build-vm-initramfs.cpio.gz (3.2 MiB)...
[warden] hashing build-vm-vmlinuz (9.2 MiB)...
[warden] hashing initramfs.cpio.gz (3.2 MiB)...
[warden] hashing vmlinuz (9.2 MiB)...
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
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-statement/dist/build-vm-initramfs.cpio.gz
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/driver-statement/dist/build-vm-vmlinuz
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden/kit-lookups-pin/tools/build-vm/output/initramfs.cpio.gz
qemu    ok       ~/buildwarden-loop/.scratch/buildwarden/buildwarden/kit-lookups-pin/tools/relay-vm/output/vmlinuz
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
work dirs left: warden-qemu-ndnylkui-4184364420 
copies in <scratch>/onefile.gsZs
```

### Case 3, the ends

```
== int: warden 24276 driver 24284 work dir warden-qemu-jeyyy8nf-4210199081 qemu before 24285 24288 
   warden exit 130
   +3 s: driver | qemu | temp 
warden: build interrupted
== term: warden 24321 driver 24334 work dir warden-qemu-cfwfk1gt-2144129531 qemu before 24335 24338 
   warden exit 1
   +3 s: driver | qemu | temp 
warden: build terminated (SIGTERM)
== kill9warden: warden 24372 driver 24380 work dir warden-qemu-vbk82hal-2402336082 qemu before 24381 24384 
   warden exit 137
   +3 s: driver | qemu | temp 
== kill9driver: warden 24417 driver 24425 work dir warden-qemu-ngxu8yy8-561848231 qemu before 24426 24429 
   warden exit 1
   +3 s: driver | qemu | temp 
Removing the build's QEMU, process 24426 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-ngxu8yy8-561848231
warden: build FAILED
[warden] ERROR: build failed: lost the connection to the relay
== stophold: warden 24466 driver 24474 work dir warden-qemu-rg4203ed-2403672680 qemu before 24475 24478 
   driver group 24474, holder 24495 in group 24474
   warden exit 137
   +3 s: driver 24474 TN  | qemu 24475 24478 | temp warden-qemu-rg4203ed-2403672680 
   clean 1 exit 0
Removing the build's driver, process 24474 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/kit-lookups-outside-warden-tree/dist/warden-driver-qemu)
Removing the build's QEMU, process 24478 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 24475 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-rg4203ed-2403672680
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp 
== keep: warden exit 0
[warden] --keep-vms: left $TMPDIR/warden-qemu-ndnylkui-4184364420
   after: driver | qemu | temp warden-qemu-ndnylkui-4184364420 
   clean exit 0: Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-ndnylkui-4184364420 
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
```

The kept directory was removed by hand afterwards.

### Cases 1, 2, 5, 7 and 8

```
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
qemu            ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/kit-lookups-outside-warden-tree/dist/warden-driver-qemu  beside warden
== setup: exit 0 in 0s; qemu command lines seen: 0
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
## 7
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 8s; qemu command lines seen: 2
== dl2: exit 0 in 8s; qemu command lines seen: 2
[warden] Downloading relay 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/
== dl1-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 908 B audited
  SIGNATURES: ✅ All 7 signatures valid
claim token placeholder: 1
token=<claim token
== dl2-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 908 B audited
  SIGNATURES: ✅ All 7 signatures valid
claim token placeholder: 1
token=<claim token
-m 4096 -m 512 -smp 4 
== local: exit 0 in 7s; qemu command lines seen: 2
== right: exit 0 in 7s; qemu command lines seen: 2
== wrong: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed, not the 0000000000000000000000000000000000000000000000000000000000000000 that relay_verify = sha256:0000000000000000000000000000000000000000000000000000000000000000 in ~/buildwarden-loop/.scratch/c-macos-qemu/klo/cfg/wrong.toml expects
  To fix: check the source, or change the digest relay_verify names
== empty: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (QEMU exit status 1): qemu-system-aarch64: could not load initrd '$TMPDIR/warden-qemu-ch1mn5bu-1842692749/relay-initramfs'; its console is in ~/buildwarden-loop/.scratch/c-macos-qemu/klo/out/empty/relay.log
## 8
== size: exit 0 in 7s; qemu command lines seen: 2
-m 1024 -m 4096 -smp 2 -smp 4 
sized build ok
== lowmem: exit 1 in 0s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/klo/cfg/lowmem.toml [driver.qemu] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ states for linux-vm/v1
  To fix: set it to 512 or more, or remove it to use 512
== cpu33: exit 1 in 0s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/klo/cfg/cpu33.toml [driver.qemu] relay_cpus: 33 is more than the 32 CPUs that the qemu driver gives a relay VM
  To fix: set it to 32 or less
== cpu32: exit 0 in 14s; qemu command lines seen: 2
-m 4096 -m 512 -smp 32 -smp 4 
sized build ok
== cpu0: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/klo/cfg/cpu0.toml [driver.qemu] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/kit-lookups-outside-warden-tree/dist/warden-driver-qemu",
  "sha256": "0b3075612e2b9319555bbbacdfe5656c5a78dc3c547e545dad826b2b6f3de66b",
  "found": "beside-warden",
  "shadowed": [
    {
      "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/kit-lookups-outside-warden-tree/dist/warden",
      "found": "linked"
    }
  ]
}
== cf: exit 0 in 13s; qemu command lines seen: 2
== cf-i: exit 0 in 1s; qemu command lines seen: 0
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
✅ CONTEXT GET /hello.txt (20 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: ✅ All 13 signatures valid
== prep: exit 0 in 0s; qemu command lines seen: 0
Base image ready: ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
== image: exit 0 in 12s; qemu command lines seen: 2
direct-boot build ok
== ilist: exit 0 in 0s; qemu command lines seen: 0
qemu    linux    ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    linux    ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    windows  ~/Library/Caches/warden/images/windows-arm64.qcow2
== iver: exit 1 in 6s; qemu command lines seen: 0
25
  If this is unexpected, please file a bug:
  https://github.com/buildwarden/buildwarden/issues/new?title=Bug%3A+4+cached+layer%28s%29+changed+or+missing&body=%23%23+Environment%0A-+OS%3A+darwin%2Farm64%0A-+Version%3A+dev%0A%0A%23%23+Error%0A%60%60%60%0A4+cached+layer%28s%29+changed+or+missing%0A%60%60%60%0A%0A%23%23+Steps+to+reproduce%0A1.+%0A

## 5
== k-list: exit 0 in 0s; qemu command lines seen: 0
qemu            (linked into warden)                                                                                        linked
== k-doctor: exit 0 in 0s; qemu command lines seen: 0
== k-setup: exit 0 in 0s; qemu command lines seen: 0
== k-ilist: exit 0 in 1s; qemu command lines seen: 0
== k-iver: exit 0 in 6s; qemu command lines seen: 0
== k-direct: exit 0 in 8s; qemu command lines seen: 2
--- diff doctor
--- diff setup
--- diff ilist
0a1,2
> vz      macos    ~/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
> vz      macos    ~/.cache/warden/images/macos-a139c218a2010753  older   UniversalMac_27.2_26B123_Restore.ipsw
--- diff iver
27,30d26
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/qemu-relay-vm/dist/build-vm-initramfs.cpio.gz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/qemu-relay-vm/dist/build-vm-vmlinuz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/qemu-relay-vm-pin/tools/build-vm/output/initramfs.cpio.gz
< qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/qemu-relay-vm-pin/tools/relay-vm/output/vmlinuz
37,41d32
< [warden] ERROR: 4 cached layer(s) changed or missing
< 
<   If this is unexpected, please file a bug:
<   https://github.com/buildwarden/buildwarden/issues/new?title=Bug%3A+4+cached+layer%28s%29+changed+or+missing&body=%23%23+Environment%0A-+OS%3A+darwin%2Farm64%0A-+Version%3A+dev%0A%0A%23%23+Error%0A%60%60%60%0A4+cached+layer%28s%29+changed+or+missing%0A%60%60%60%0A%0A%23%23+Steps+to+reproduce%0A1.+%0A
< 
--- diff direct
2a3,4
> [warden] hashing vmlinuz (9.2 MiB, first use or changed)...
> [warden] hashing initramfs.cpio.gz (3.2 MiB, first use or changed)...
7c9
< warden: build SUCCEEDED (output: out/direct)
---
> warden: build SUCCEEDED (output: out/k-direct)
```

## Network state

```
### net before 23:44:40Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
### net after 23:54:52Z
lo0 inet: 13
real	0m0.004s
HTTP/2 200 
utun: 6 bridge: 1
```

Kept on the Mac: `~/buildwarden-loop/.scratch/c-macos-qemu/klo` (logs; build-link's evidence in `bl`, the failed run,
`bl2` and `blt`).
