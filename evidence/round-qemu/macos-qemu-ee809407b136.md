# round-qemu: validate/macos-qemu at driver-qemu ee809407b136

Session `macbook.attended-20270101T145302Z`, 2027-01-01 14:53 to 15:33Z, in the Claude desktop app over Remote Control; nothing needed Jeff. Mac, Apple
M5 Max, macOS 27.2.1. Worktree detached and clean at the pushed head `ee809407b136e1e5b11f062abfe3cc4931efd85d` (PR 12), which
had not moved at the end. The release's file is the artifact `release` of dry run 53152913540. No sudo, no install, no
setting changed.

## Result: **pass**

All ten cases of AGENTS.md were run. warden in the tree is built from module v0.7.0-dev.11 and calls itself `dev`.

| Case | Seen |
|---|---|
| before | `make build`, `test-assets`, `test` exit 0 |
| 1 host | doctor `ok`; qemu beside warden; setup prints its one line |
| 2 builds | direct boot, `alpine:3.21` and `ubuntu:24.04` pass, signatures valid; driver.json `beside-warden`; `--dockerfile` and a build that names nothing refused, no QEMU. `image verify`: below |
| 3 ends | SIGINT 130, SIGTERM 1, warden killed 137, driver killed 1, driver stopped and warden killed: nothing left; the second clean removes nothing; `--keep-vms`: clean leaves the kept directory |
| 4 the suite | `--guest linux`: exit 0, 38 ok, `guest linux: pass` |
| 5 build link | exit 0, 307 s: 793 pass, 0 fail, 3 not applicable; no other QEMU build ran |
| 6 the relay's release | `Downloading relay 1.0.0-dev.2` in the first build only; `mode vm`, `<claim token>`, no token; `manifest` and the right `sha256:` build; a wrong one refused, no QEMU; an empty initramfs ends the build in under 1 s, as QEMU does not load it, naming relay.log |
| 7 size | 512 and 4 with nothing set; 1024 and 2 when set; 256 MiB and 33 CPUs refused, no QEMU; 0 by doctor; 32 CPUs passes |
| 8 one file | both builds alone and with junk files beside the driver: same digests, those of `guestfiles/`; no work directory in `image verify`; the plain `go build` driver refused by doctor and builds, no QEMU |
| 9 a release's file | the check passes with `describe was run`; static tier exit 0, 24 ok; alone on PATH without `go`: doctor `ok`, both builds pass with `0.0.0-dryrun`; the same image build also passes with the released warden 0.7.0-dev.11 |
| 10 names | as asked, in a cache of its own: four images download and build, the second builds say `already prepared`, the refusals start no QEMU and download nothing, `--auto-update` with and without a dead proxy, two first builds at once download once |

**`image verify` exited 1 in case 2**, naming two files of `vm-image-by-prepared-name`, an earlier round's checkout that had been
removed from this machine. It reports such a file once; the next run, in case 8, exits 0. No image of this round was named.

For about three minutes of cases 2 to 4 the vz round's builds ran beside these.

```
## 1
== doctor: exit 0 in 0s; qemu command lines seen: 0
host CA certificates: 150 to send (150 from macOS's system roots); 1 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
qemu direct-boot initramfs: link-channel stamp current
relay resolvers: 8.8.8.8, 8.8.4.4, 1.1.1.1 (from /etc/resolv.conf)
ok
== list: exit 0 in 1s; qemu command lines seen: 0
qemu           dev      ~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/round-qemu/dist/warden-driver-qemu  beside warden
== setup: exit 0 in 0s; qemu command lines seen: 0
--driver qemu needs no host setup; prepare a base image with 'warden image prepare'
## 7
ls: ~/Library/Caches/warden/relay: No such file or directory
== dl1: exit 0 in 9s; qemu command lines seen: 2
== dl2: exit 0 in 7s; qemu command lines seen: 2
[warden] Downloading relay 1.0.0-dev.2 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.2/
== dl1-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 906 B audited
  SIGNATURES: ✅ All 7 signatures valid
relay 1.0.0-dev.2 started: mode vm
claim token placeholder: 1
token=<claim token
== dl2-i: exit 0 in 0s; qemu command lines seen: 0
  SUMMARY: 6 records, 3 requests, 908 B audited
  SIGNATURES: ✅ All 7 signatures valid
relay 1.0.0-dev.2 started: mode vm
claim token placeholder: 1
token=<claim token
-m 4096 -m 512 -smp 4 
== local: exit 0 in 7s; qemu command lines seen: 2
== right: exit 0 in 7s; qemu command lines seen: 2
== wrong: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay's manifest from ~/buildwarden-loop/.scratch/c-macos-vz/rvz/rest/rel has SHA-256 6b330e53998330d5fd0bde7296279b5e48edd31072dd8f938992c3ebdac2bac3, not the 00000000000000000000000000000000000000000000000000
  To fix: check the source, or change the digest relay_verify names
== empty: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: the relay exited before it was claimed: the relay VM stopped (QEMU exit status 1): qemu-system-aarch64: could not load initrd '$TMPDIR/warden-qemu-qio4mssd-2584771440/relay-initramfs'
## 8
== size: exit 0 in 7s; qemu command lines seen: 2
-m 1024 -m 4096 -smp 2 -smp 4 
sized build ok
== lowmem: exit 1 in 0s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/rq/cfg/lowmem.toml [driver.qemu] relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the relay release 1.0.0-dev.2 from https://github.com/buildwarden/buildwarden-
  To fix: set it to 512 or more, or remove it to use 512
== cpu33: exit 1 in 1s; qemu command lines seen: 0

[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/rq/cfg/cpu33.toml [driver.qemu] relay_cpus: 33 is more than the 32 CPUs that the qemu driver gives a relay VM
  To fix: set it to 32 or less
== cpu32: exit 0 in 13s; qemu command lines seen: 2
-m 4096 -m 512 -smp 32 -smp 4 
sized build ok
== cpu0: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: ~/buildwarden-loop/.scratch/c-macos-qemu/rq/cfg/cpu0.toml [driver.qemu] relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with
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
  "path": "~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/round-qemu/dist/warden-driver-qemu",
  "sha256": "e24add5ba13c46f90a32f37d9839294ec2de303b65bc7e1d7e1c4fed9a9711b1",
  "found": "beside-warden",
  "shadowed": []
}
== w-prep: exit 0 in 0s; qemu command lines seen: 0
Base image ready: ~/Library/Caches/warden/images/alpine_3_21.qcow2
== w-alpine: exit 0 in 15s; qemu command lines seen: 2
[warden] input: script cases/cf/build.sh in ~/Library/Caches/warden/images/alpine_3_21.qcow2 (--script, --image)
hello from the COPY
image build ok in Alpine Linux v3.21
== w-alpine-i: exit 0 in 0s; qemu command lines seen: 0
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local  [ok]
✅ CONTEXT GET /hello.txt (20 bytes)
✅ GET https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/aarch64/latest-releases.yaml (4191 bytes)
  SIGNATURES: ✅ All 13 signatures valid
== prepu: exit 0 in 1s; qemu command lines seen: 0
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
== iver: exit 1 in 7s; qemu command lines seen: 0
qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/vm-image-by-prepared-name/tools/build-vm/output/initramfs.cpio.gz
qemu    missing  ~/buildwarden-loop/.scratch/buildwarden/buildwarden/vm-image-by-prepared-name/tools/relay-vm/output/vmlinuz
[warden] ERROR: 2 cached layer(s) changed or missing

  If this is unexpected, please file a bug:

## refusals
== w-df: exit 1 in 0s; qemu command lines seen: 0
== ../../w-none: exit 1 in 0s; qemu command lines seen: 0
[warden] ERROR: cases/noinput/Dockerfile (--dockerfile) is a Containerfile, which builds only in a container, and this build runs in vm:linux/arm64 (the driver's first)
  To fix: use --guest container:linux and drop --driver, or name a script with --script or in [build.driver.qemu] of warden.toml
no output directory
[warden] ERROR: nothing names what to build in vm:linux/arm64
  To fix: name a script with --script, WARDEN_SCRIPT, or script in [build], [build.guest.linux] or [build.driver.qemu] of warden.toml; to build a Dockerfile, use --guest container:linux --dockerfile Dockerfile and drop --driver
no output directory

######## ends2
there before: warden-qemu-67h5mzxf-2675797737 warden-qemu-kbwtfc7j-656871907 warden-qemu-t4uk4u58-3312742022 warden-qemu-u2h1gtgj-2286854504 warden-qemu-vo91lh1h-2027828209 
== int: warden 89109 driver 89119 work dir warden-qemu-dayvb4sy-1470024822 qemu before 89130 89143 
   warden exit 130
   +3 s: driver | qemu | temp 
warden: build interrupted
== term: warden 89550 driver 89570 work dir warden-qemu-2c9radg2-1163623545 qemu before 89590 89623 
   warden exit 1
   +3 s: driver | qemu | temp 
warden: build terminated (SIGTERM)
== kill9warden: warden 89883 driver 89891 work dir warden-qemu-bwrswrlh-1220140410 qemu before 89902 89915 
   warden exit 137
   +3 s: driver | qemu | temp 
== kill9driver: warden 90107 driver 90115 work dir warden-qemu-5h6wroxm-1728569278 qemu before 90126 90139 
   warden exit 1
   +3 s: driver | qemu | temp 
Removing the build's QEMU, process 90126 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-5h6wroxm-1728569278
warden: build FAILED
[warden] ERROR: driver defect: the driver "qemu" (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/round-qemu/dist/warden-driver-qemu) ended with neither stopped nor failed
== stophold: warden 90441 driver 90451 work dir warden-qemu-cn1yna8d-94517809 qemu before 90455 90487 
   driver group 90451, holder 90544 in group 90451
   warden exit 137
   +3 s: driver 90451 TN  | qemu 90455 90487 | temp warden-qemu-cn1yna8d-94517809 
   clean 1 exit 0
Removing the build's driver, process 90451 (~/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-qemu/round-qemu/dist/warden-driver-qemu)
Removing the build's QEMU, process 90487 (/opt/homebrew/bin/qemu-system-aarch64)
Removing the build's QEMU, process 90455 (/opt/homebrew/bin/qemu-system-aarch64)
Removing $TMPDIR/warden-qemu-cn1yna8d-94517809
Removed 6 resource(s).
   clean 2 exit 0
Nothing to clean.
   after clean: driver | qemu | temp 
== keep: warden exit 0
[warden] --keep-vms: left $TMPDIR/warden-qemu-dt9gfj7d-2107658699
   after: driver | qemu | temp warden-qemu-dt9gfj7d-2107658699 
   clean exit 0: Nothing to clean.
   after clean: driver | qemu | temp warden-qemu-dt9gfj7d-2107658699 
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
Fri Jan  1 15:21:33 UTC 2027
######## conformance 0
skip static: ext with no request (DRV-34): ext is not listed
skip lifecycle[linux]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
skip lifecycle[linux]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[linux]: exited (DRV-48): capabilities.exited is false
guest linux: pass
guest windows: not selected
ok 38
Fri Jan  1 15:21:49 UTC 2027
######## names
Fri Jan  1 15:21:49 UTC 2027
## ubuntu:24.04 from warden.toml, twice
== u24-1: exit 0 in 53s
curl --proto-redir =https -fSL --progress-bar -D <scratch>/home11c/Library/Caches/warden/images/ubuntu_24_04.qcow2.headers https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img
[warden] image: ubuntu:24.04 is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
[warden] image: ubuntu:24.04, prepared: <scratch>/home11c/Library/Caches/warden/images/ubuntu_24_04.qcow2
image build ok in Ubuntu 24.04.5 LTS
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     ubuntu_24_04.qcow2  576.6 MB  sha256:988fa609ca90  url https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-arm64.img  [ok]
   cache: layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256 
== u24-2: exit 0 in 12s
[warden] image: ubuntu:24.04, already prepared: <scratch>/home11c/Library/Caches/warden/images/ubuntu_24_04.qcow2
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
== a-fix: exit 0 in 11s; qemu 0, curl 1
Base image ready: <scratch>/home11c/Library/Caches/warden/images/alpine_3_21.qcow2
== a-yes: exit 0 in 15s; qemu 2, curl 0
   [warden] image: alpine:3.21, already prepared: <scratch>/home11c/Library/Caches/warden/images/alpine_3_21.qcow2
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/a-yes)
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  url https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2  [ok]
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256 
## debian:bookworm, ubuntu:22.04
HTTP/1.1 302 Found
Location: https://saimei.ftp.acc.umu.se/images/cloud/bookworm/latest/debian-12-generic-arm64.qcow2
HTTP/1.1 200 OK
== debian_bookworm: exit 0 in 50s; qemu 2, curl 1
   [warden] image: debian:bookworm is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
   [warden] image: debian:bookworm, prepared: <scratch>/home11c/Library/Caches/warden/images/debian_bookworm.qcow2
   image build ok in Debian GNU/Linux 12 (bookworm)
   warden: build SUCCEEDED (output: out/debian_bookworm)
curl --proto-redir =https -fSL --progress-bar -D <scratch>/home11c/Library/Caches/warden/images/debian_bookworm.qcow2.headers https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-generic-ar
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     debian_bookworm.qcow2  415.6 MB  sha256:02adc2a464d3  url https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-generic-arm64.qcow2  [ok]
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256 
== ubuntu_22_04: exit 0 in 66s; qemu 2, curl 1
   [warden] image: ubuntu:22.04 is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
   [warden] image: ubuntu:22.04, prepared: <scratch>/home11c/Library/Caches/warden/images/ubuntu_22_04.qcow2
   image build ok in Ubuntu 22.04.5 LTS
   warden: build SUCCEEDED (output: out/ubuntu_22_04)
curl --proto-redir =https -fSL --progress-bar -D <scratch>/home11c/Library/Caches/warden/images/ubuntu_22_04.qcow2.headers https://cloud-images.ubuntu.com/jammy/current/jammy-server-cloudimg-arm64.img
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
== f-path: exit 0 in 15s; qemu 2, curl 0
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/f-path)
   image: lines 0
## --auto-update
== up-ok: exit 0 in 14s; qemu 2, curl 1
   [warden] image: alpine:3.21: looking for a newer one (--auto-update)
   [warden] alpine:3.21 is the newest
   [warden] image: alpine:3.21, prepared: <scratch>/home11c/Library/Caches/warden/images/alpine_3_21.qcow2
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/up-ok)
== up-proxy: exit 1 in 1s; qemu 0, curl 0
   [warden] image: alpine:3.21: looking for a newer one (--auto-update)
   [warden] driver qemu: could not look for a newer alpine:3.21 at https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2: curl: (7) Failed to connect to 127.0.0.1 port 9 after 0 ms:
   [warden] ERROR: could not look for a newer alpine:3.21 at https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2: curl: (7) Failed to connect to 127.0.0.1 port 9 after 0 ms: Could
     To fix: drop --auto-update, or auto_update in [vm], to build in the copy already prepared
   no output directory
== up-proxy-no: exit 0 in 14s; qemu 2, curl 0
   [warden] image: alpine:3.21, already prepared: <scratch>/home11c/Library/Caches/warden/images/alpine_3_21.qcow2
   image build ok in Alpine Linux v3.21
   warden: build SUCCEEDED (output: out/up-proxy-no)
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
== two-2: exit 0 in 25s
== two-1: exit 0 in 25s
curl --proto-redir =https -fSL --progress-bar -D <scratch>/home11c/Library/Caches/warden/images/alpine_3_21.qcow2.headers https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21
   1: [warden] image: alpine:3.21 is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
   1: [warden] image: alpine:3.21, prepared: <scratch>/home11c/Library/Caches/warden/images/alpine_3_21.qcow2
   1: image build ok in Alpine Linux v3.21
   1: downloading lines 1
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  url https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2  [ok]
   2: [warden] image: alpine:3.21 is not prepared on this machine; preparing it now (--no-auto-prepare turns this off)
   2: [warden] another build or image prepare is preparing alpine:3.21; waiting for it
   2: [warden] image: alpine:3.21, prepared: <scratch>/home11c/Library/Caches/warden/images/alpine_3_21.qcow2
   2: image build ok in Alpine Linux v3.21
   2: downloading lines 0
   inspect --verify-disks 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  url https://dl-cdn.alpinelinux.org/alpine/v3.21/releases/cloud/generic_alpine-3.21.0-aarch64-uefi-cloudinit-r0.qcow2  [ok]
   cache: alpine_3_21.qcow2 alpine_3_21.qcow2.sha256 debian_bookworm.qcow2 debian_bookworm.qcow2.sha256 layers.json ubuntu_22_04.qcow2 ubuntu_22_04.qcow2.sha256 ubuntu_24_04.qcow2 ubuntu_24_04.qcow2.sha256 
warden-qemu-67h5mzxf-2675797737 warden-qemu-dt9gfj7d-2107658699 warden-qemu-kbwtfc7j-656871907 warden-qemu-t4uk4u58-3312742022 warden-qemu-u2h1gtgj-2286854504 warden-qemu-vo91lh1h-2027828209 Fri Jan  1 15:26:29 UTC 2027
Fri Jan  1 15:26:29 UTC 2027
######## onefile
source tree above: none listed before this line
guest files: 
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  vmlinuz
e8dd1525ce7cef20c45c522750a05e2edbf2268bd62070738f09a4bc2d5babe7  initramfs.cpio.gz
74cb8973b2211c8bc82953eaec2896913aba4c1c2e290637532dbfc18726d497  warden-io-linux
e24add5ba13c46f90a32f37d9839294ec2de303b65bc7e1d7e1c4fed9a9711b1  <scratch>/qone.ASEc/d/warden-driver-qemu
doctor 0: ok
## 9a
go on PATH: none; driver: <scratch>/qone.ASEc/d/warden-driver-qemu
== direct1: exit 0 in 1s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.3 MB  sha256:e8dd1525ce7c  local
  "path": "<scratch>/qone.ASEc/d/warden-driver-qemu",  "sha256": "e24add5ba13c46f90a32f37d9839294ec2de303b65bc7e1d7e1c4fed9a9711b1",  "found": "PATH",
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
e8dd1525ce7cef20c45c522750a05e2edbf2268bd62070738f09a4bc2d5babe7  build-vm-initramfs.cpio.gz
2d96f1894ff9f9147cf9d408c5fa3eaed9568ed78d4218076b5fb613dfd132c4  build-vm-vmlinuz
== from1: exit 0 in 14s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/qone.ASEc/d/warden-driver-qemu",  "sha256": "e24add5ba13c46f90a32f37d9839294ec2de303b65bc7e1d7e1c4fed9a9711b1",  "found": "PATH",
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
74cb8973b2211c8bc82953eaec2896913aba4c1c2e290637532dbfc18726d497  x-from1/warden-io
driver dir: warden-driver-qemu 
## 9b
<scratch>/qone.ASEc/junk:
d
go.mod

<scratch>/qone.ASEc/junk/d:
build-vm-initramfs.cpio.gz
build-vm-initramfs.cpio.gz.link-channel
build-vm-vmlinuz
warden-driver-qemu
warden-io-linux-arm64
go on PATH: none; driver: <scratch>/qone.ASEc/junk/d/warden-driver-qemu
== junk-direct: exit 0 in 2s
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
    kernel   build-vm-vmlinuz  9.2 MB  sha256:2d96f1894ff9  local
    initrd   build-vm-initramfs.cpio.gz  3.3 MB  sha256:e8dd1525ce7c  local
  "path": "<scratch>/qone.ASEc/junk/d/warden-driver-qemu",  "sha256": "e24add5ba13c46f90a32f37d9839294ec2de303b65bc7e1d7e1c4fed9a9711b1",  "found": "PATH",
   kept: build-vm-initramfs.cpio.gz build-vm-vmlinuz relay-contents relay-initramfs relay-kernel 
== junk-from: exit 0 in 15s
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
    disk     alpine_3_21.qcow2  197.5 MB  sha256:ebaef97d702d  local
  "path": "<scratch>/qone.ASEc/junk/d/warden-driver-qemu",  "sha256": "e24add5ba13c46f90a32f37d9839294ec2de303b65bc7e1d7e1c4fed9a9711b1",  "found": "PATH",
   kept: build-overlay.qcow2 cidata relay-contents relay-initramfs relay-kernel seed.iso 
   seed seed.iso
   seed seed.iso
74cb8973b2211c8bc82953eaec2896913aba4c1c2e290637532dbfc18726d497  x-junk-from/warden-io
## 9c
PATH has no driver here: exit 1
image verify 0; lines naming a work directory: 0
qemu    ok       ~/Library/Caches/warden/images/alpine_3_21.qcow2
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T160921Z-vars.fd
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T160921Z.qcow2
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T224235Z-vars.fd
qemu    ok       ~/Library/Caches/warden/images/prepared/windows-arm64-20261120T224235Z.qcow2
qemu    ok       ~/Library/Caches/warden/images/ubuntu_24_04.qcow2
qemu    ok       ~/Library/Caches/warden/images/windows-arm64-vars.fd
qemu    ok       ~/Library/Caches/warden/images/windows-arm64.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/drl/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/drl2/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/ebi/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/bl2/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/klo/blt/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/qrv/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/r60cf92f/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/vip/bl/images/image.qcow2
qemu    ok       ~/buildwarden-loop/.scratch/c-macos-qemu/vip2/bl/images/image.qcow2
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
build cf 1
[warden] ERROR: this warden-driver-qemu was built without its guest files
  To fix: build it with 'make build' in buildwarden-driver-qemu, which embeds them
qemu processes seen: 0
work dirs left: warden-qemu-67h5mzxf-2675797737 warden-qemu-dt9gfj7d-2107658699 warden-qemu-kbwtfc7j-656871907 warden-qemu-t4uk4u58-3312742022 warden-qemu-u2h1gtgj-2286854504 warden-qemu-vo91lh1h-2027828209 
copies in <scratch>/qone.ASEc
Fri Jan  1 15:27:09 UTC 2027
######## ten
total 555968
-rw-r--r--@ 1 jeff  staff        591 Jan  1 07:01 registry-entry-qemu-darwin-arm64.json
-rw-r--r--@ 1 jeff  staff        588 Jan  1 07:01 registry-entry-qemu-linux-amd64.json
-rw-r--r--@ 1 jeff  staff        589 Jan  1 07:01 registry-entry-qemu-linux-arm64.json
-rw-r--r--@ 1 jeff  staff     109656 Jan  1 07:01 third-party-licenses.txt
-rwxr-xr-x@ 1 jeff  staff   39988514 Jan  1 07:01 warden-driver-qemu-darwin-arm64
-rwxr-xr-x@ 1 jeff  staff   43888175 Jan  1 07:01 warden-driver-qemu-linux-amd64
-rwxr-xr-x@ 1 jeff  staff   39485071 Jan  1 07:01 warden-driver-qemu-linux-arm64
-rw-r--r--@ 1 jeff  staff  161167360 Jan  1 07:01 warden-driver-qemu-sources.tar
db3307c6a4592d7a43ac11db91f5190086575591707aa6b5165280657380fc00  release/warden-driver-qemu-darwin-arm64
com.apple.provenance
Executable=~/buildwarden-loop/.scratch/c-macos-qemu/rq/release/warden-driver-qemu-darwin-arm64
Identifier=a.out
Format=Mach-O thin (arm64)
CodeDirectory v=20400 size=310110 flags=0x20002(adhoc,linker-signed) hashes=9688+0 location=embedded
## check
~/buildwarden-loop/.scratch/c-macos-qemu/rq/release/registry-entry-qemu-darwin-arm64.json: ok, the digest, the platform and the statement; describe was run
check exit 0
## static tier
static 0: ok 24
skip static: ext with no request (DRV-34): ext is not listed
go on PATH: none; driver <scratch>/ten.KIT5/d/warden-driver-qemu
doctor 0: ok
qemu           0.0.0-dryrun  <scratch>/ten.KIT5/d/warden-driver-qemu  PATH
image ~/Library/Caches/warden/images/alpine_3_21.qcow2
== ten-direct: exit 0 in 1s; direct-boot build ok warden: build SUCCEEDED (output: out/ten-direct) 
   inspect 0:   SIGNATURES: ✅ All 7 signatures valid
  "version": "0.0.0-dryrun",  "path": "<scratch>/ten.KIT5/d/warden-driver-qemu",  "sha256": "db3307c6a4592d7a43ac11db91f5190086575591707aa6b5165280657380fc00",
== ten-from: exit 0 in 14s; image build ok in Alpine Linux v3.21 warden: build SUCCEEDED (output: out/ten-from) 
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
  "version": "0.0.0-dryrun",  "path": "<scratch>/ten.KIT5/d/warden-driver-qemu",  "sha256": "db3307c6a4592d7a43ac11db91f5190086575591707aa6b5165280657380fc00",
warden version 0.7.0-dev.11
== ten-relboth: exit 0 in 14s; image build ok in Alpine Linux v3.21 warden: build SUCCEEDED (output: out/ten-relboth) 
   inspect 0:   SIGNATURES: ✅ All 13 signatures valid
  "version": "0.0.0-dryrun",  "path": "<scratch>/ten.KIT5/d/warden-driver-qemu",  "sha256": "db3307c6a4592d7a43ac11db91f5190086575591707aa6b5165280657380fc00",
driver dir: warden-driver-qemu
work dirs left: warden-qemu-67h5mzxf-2675797737 warden-qemu-dt9gfj7d-2107658699 warden-qemu-kbwtfc7j-656871907 warden-qemu-t4uk4u58-3312742022 warden-qemu-u2h1gtgj-2286854504 warden-qemu-vo91lh1h-2027828209 
copies in <scratch>/ten.KIT5
Fri Jan  1 15:27:41 UTC 2027
######## build-link 0 in 307s
   3 not applicable
 793 pass
warden-qemu-67h5mzxf-2675797737
warden-qemu-dt9gfj7d-2107658699
warden-qemu-kbwtfc7j-656871907
warden-qemu-t4uk4u58-3312742022
warden-qemu-u2h1gtgj-2286854504
warden-qemu-vo91lh1h-2027828209
Fri Jan  1 15:32:48 UTC 2027
```
